package sigvard

import (
	"bytes"
	"context"
	"errors"
	"io"
	"path/filepath"
	"sync"
	"time"
)

// uploadDataset is the upload engine: it starts the upload with the file's name and size, sends its parts
// of the PartBytes the start answered with Concurrency at a time, each sent again alone after a passing failure, then
// completes it and answers the dataset. A cancelled context or a final failure before the completion abandons the
// started upload.
func uploadDataset(ctx context.Context, c *Client, target uploadTarget, params DatasetUploadParams, opts []RequestOption) (*DatasetView, error) {
	name := uploadName(params.File)
	if name == "" {
		return nil, invalid("Give the upload a name: the file name with its extension.")
	}
	if params.File.Reader == nil {
		return nil, invalid("Give the upload a file: FileFromPath, or a reader with its size.")
	}
	if ctx.Err() != nil {
		return nil, contextError(ctx, "", "The upload")
	}
	reader, base, size, err := uploadContent(params.File)
	if err != nil {
		return nil, err
	}

	started, err := target.start(ctx, name, size)
	if err != nil {
		return nil, err
	}
	if err := sendParts(ctx, c, started, name, reader, base, size, params, opts); err != nil {
		abandonUpload(ctx, c, started, name)
		return nil, err
	}
	return target.complete(ctx, started, name, size)
}

// sendParts sends every part with Concurrency workers; the first failure stops the others.
func sendParts(ctx context.Context, c *Client, started *DatasetUploadView, name string, reader io.Reader, base, size int64,
	params DatasetUploadParams, opts []RequestOption) error {
	if started == nil || started.PartBytes <= 0 {
		return invalid("The upload's start answered no part size.")
	}
	parts := newUploadParts(reader, base, size, started.PartBytes)
	workCtx, stop := context.WithCancel(ctx)
	defer stop()

	var (
		failure     error
		failureOnce sync.Once
		progressMu  sync.Mutex
		sentBytes   int64
		workers     sync.WaitGroup
	)
	fail := func(err error) {
		failureOnce.Do(func() { failure = err })
		stop()
	}
	count := params.Concurrency
	if count <= 0 {
		count = 4
	}
	for range count {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for workCtx.Err() == nil {
				number, body, err := parts.next()
				if err != nil {
					fail(err)
					return
				}
				if number == 0 {
					return
				}
				if err := sendPart(workCtx, c, started, name, number, body, params, opts); err != nil {
					fail(err)
					return
				}
				progressMu.Lock()
				sentBytes += int64(len(body))
				if params.OnProgress != nil {
					params.OnProgress(UploadProgress{SentBytes: sentBytes, TotalBytes: size})
				}
				progressMu.Unlock()
			}
		}()
	}
	workers.Wait()
	if ctx.Err() != nil {
		return contextError(ctx, "UploadDatasetPart", "The upload")
	}
	return failure
}

// sendPart sends one part, again after a passing failure, up to PartRetries times, waiting 0.5 s doubling (or what
// the rate limit asked) between the attempts.
func sendPart(ctx context.Context, c *Client, started *DatasetUploadView, name string, number int, body []byte,
	params DatasetUploadParams, opts []RequestOption) error {
	retries := 3
	if params.PartRetries != nil {
		retries = *params.PartRetries
	}
	call := append(append([]RequestOption(nil), opts...), WithRequestMaxRetries(0))
	if params.PartTimeout > 0 {
		call = append(call, WithRequestTimeout(params.PartTimeout))
	}
	part := UploadDatasetPartParams{ID: started.DatasetID, PartNumber: number, FileName: &name}
	if started.UploadID != "" {
		part.UploadID = &started.UploadID
	}
	if started.Revision != "" {
		part.Revision = &started.Revision
	}
	for attempt := 0; ; attempt++ {
		part.Body = bytes.NewReader(body)
		err := c.Raw.UploadDatasetPart(ctx, part, call...)
		if err == nil {
			return nil
		}
		if !isPassingFailure(err) || attempt >= retries || ctx.Err() != nil {
			return err
		}
		pause := 500 * time.Millisecond << attempt
		var limited *RateLimitError
		if errors.As(err, &limited) && limited.RetryAfter > 0 {
			pause = limited.RetryAfter
		}
		if sleepContext(ctx, pause) != nil {
			return err
		}
	}
}

// abandonUpload abandons a started upload; a failure here leaves the first error to the caller, and the upload expires
// on its own.
func abandonUpload(ctx context.Context, c *Client, started *DatasetUploadView, name string) {
	abandonCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	params := AbortDatasetUploadParams{ID: started.DatasetID, FileName: &name}
	if started.UploadID != "" {
		params.UploadID = &started.UploadID
	}
	if started.Revision != "" {
		params.Revision = &started.Revision
	}
	_ = c.Raw.AbortDatasetUpload(abandonCtx, params)
}

// isPassingFailure is true for a failure a part may be sent again after.
func isPassingFailure(err error) bool {
	var connection *ConnectionError
	var timeout *TimeoutError
	var server *ServerError
	var limited *RateLimitError
	return errors.As(err, &connection) || errors.As(err, &timeout) || errors.As(err, &server) || errors.As(err, &limited)
}

// uploadName answers the file's name, or the base name of the file a reader names.
func uploadName(file File) string {
	if file.Name != "" {
		return file.Name
	}
	if named, ok := file.Reader.(interface{ Name() string }); ok && named.Name() != "" {
		return filepath.Base(named.Name())
	}
	return ""
}

// uploadContent answers the reader to send, the offset an io.ReaderAt is read from, and the size: given, found by
// seeking or by a Len method, or, for a reader that tells neither, by reading it in full.
func uploadContent(file File) (io.Reader, int64, int64, error) {
	reader := file.Reader
	var base int64
	seeker, seekable := reader.(io.Seeker)
	if seekable {
		at, err := seeker.Seek(0, io.SeekCurrent)
		if err != nil {
			return nil, 0, 0, err
		}
		base = at
	}
	if file.Size > 0 {
		return reader, base, file.Size, nil
	}
	if file.Size < 0 {
		return nil, 0, 0, invalid("The upload's size cannot be negative.")
	}
	if seekable {
		end, err := seeker.Seek(0, io.SeekEnd)
		if err != nil {
			return nil, 0, 0, err
		}
		if _, err := seeker.Seek(base, io.SeekStart); err != nil {
			return nil, 0, 0, err
		}
		return reader, base, end - base, nil
	}
	if sized, ok := reader.(interface{ Len() int }); ok {
		return reader, 0, int64(sized.Len()), nil
	}
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, 0, 0, err
	}
	return bytes.NewReader(data), 0, int64(len(data)), nil
}
