package sigvard

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// errLinkExpired is the cause of a part link that no longer opens (expired or refused): the links are read again.
var errLinkExpired = errors.New("sigvard: a part link no longer opens")

// downloadSave downloads what read links into dir: the files' byte ranges are fetched o.Concurrency at a
// time and written in place, each range fetched again alone after a passing failure, the links read again when they
// expired. The first failure stops the others.
func downloadSave(ctx context.Context, read func(ctx context.Context) (*CheckpointDownloadView, error), dir string, o SaveDownloadOptions) (*SaveDownloadResult, error) {
	if ctx.Err() != nil {
		return nil, contextError(ctx, "", "The download")
	}
	httpClient := o.HTTPClient
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	concurrency := o.Concurrency
	if concurrency <= 0 {
		concurrency = 4
	}
	retries := o.Retries
	if retries == 0 {
		retries = 3
	}
	retries = max(retries, 0)

	download, err := read(ctx)
	if err != nil {
		return nil, err
	}
	if download == nil {
		download = &CheckpointDownloadView{}
	}
	links := newDownloadLinks(download, read)
	root, err := filepath.Abs(dir)
	if err != nil {
		return nil, invalid("The folder " + dir + " cannot be used: " + err.Error())
	}

	var opened []*os.File
	defer func() {
		for _, file := range opened {
			_ = file.Close()
		}
	}()
	var paths []string
	var pieces []downloadPiece
	for _, file := range download.Files {
		path, err := pathInside(root, file.Path)
		if err != nil {
			return nil, err
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return nil, &ErrorInfo{Message: "The folder of " + file.Path + " could not be made.", Cause: err}
		}
		handle, err := os.Create(path)
		if err != nil {
			return nil, &ErrorInfo{Message: "The file " + file.Path + " could not be written.", Cause: err}
		}
		opened = append(opened, handle)
		paths = append(paths, path)
		var at int64
		for _, r := range file.Ranges {
			piece := downloadPiece{file: handle, at: at, part: r.Part, first: r.First, last: r.Last}
			pieces = append(pieces, piece)
			at += piece.length()
		}
	}

	var total int64
	for _, piece := range pieces {
		total += piece.length()
	}
	var progressMu sync.Mutex
	var received int64
	wrote := func(bytes int64) {
		progressMu.Lock()
		defer progressMu.Unlock()
		received += bytes
		if o.OnProgress != nil {
			o.OnProgress(DownloadProgress{ReceivedBytes: received, TotalBytes: total})
		}
	}

	inner, stop := context.WithCancel(ctx)
	defer stop()
	var next atomic.Int64
	var failOnce sync.Once
	var failure error
	var workers sync.WaitGroup
	for range concurrency {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for inner.Err() == nil {
				index := int(next.Add(1) - 1)
				if index >= len(pieces) {
					return
				}
				if err := fetchPiece(inner, httpClient, links, pieces[index], retries, wrote); err != nil {
					failOnce.Do(func() {
						failure = err
						stop()
					})
					return
				}
			}
		}()
	}
	workers.Wait()
	if ctx.Err() != nil {
		return nil, contextError(ctx, "", "The download")
	}
	if failure != nil {
		return nil, failure
	}
	return &SaveDownloadResult{Download: links.current(), Files: paths}, nil
}

// pathInside answers where a file of the save goes under root, refusing a path that would leave it.
func pathInside(root, name string) (string, error) {
	local := filepath.FromSlash(name)
	refused := invalid("The save names a file outside the folder: " + name + ".")
	if name == "" || filepath.IsAbs(local) || filepath.VolumeName(local) != "" || strings.HasPrefix(name, "/") {
		return "", refused
	}
	path := filepath.Join(root, local)
	inside, err := filepath.Rel(root, path)
	if err != nil || inside == "." || inside == ".." || strings.HasPrefix(inside, ".."+string(filepath.Separator)) || filepath.IsAbs(inside) {
		return "", refused
	}
	return path, nil
}

// fetchPiece fetches one byte range and writes it in place, again after a passing failure (at most retries times),
// with the links read again when its link no longer opens.
func fetchPiece(ctx context.Context, httpClient *http.Client, links *downloadLinks, piece downloadPiece, retries int, wrote func(int64)) error {
	for attempt := 0; ; attempt++ {
		written, err := fetchPieceOnce(ctx, httpClient, links, piece, wrote)
		if err == nil {
			return nil
		}
		wrote(-written)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		var refused *InvalidRequestError
		if errors.As(err, &refused) || attempt >= retries {
			return err
		}
		if errors.Is(err, errLinkExpired) {
			if err := links.refresh(ctx); err != nil {
				return err
			}
		} else if err := sleepContext(ctx, 500*time.Millisecond<<attempt); err != nil {
			return err
		}
	}
}

// fetchPieceOnce fetches one byte range once; it answers the bytes it wrote.
func fetchPieceOnce(ctx context.Context, httpClient *http.Client, links *downloadLinks, piece downloadPiece, wrote func(int64)) (int64, error) {
	url, err := links.link(ctx, piece.part)
	if err != nil {
		return 0, err
	}
	if url == "" {
		return 0, invalid(fmt.Sprintf("The download has no link for part %d.", piece.part))
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, invalid(fmt.Sprintf("The link of part %d cannot be read.", piece.part))
	}
	request.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", piece.first, piece.last))
	response, err := httpClient.Do(request)
	if err != nil {
		return 0, &ConnectionError{&ErrorInfo{Message: fmt.Sprintf("Part %d could not be fetched.", piece.part), Cause: err}}
	}
	defer response.Body.Close()
	switch status := response.StatusCode; {
	case status == http.StatusUnauthorized || status == http.StatusForbidden || status == http.StatusGone:
		return 0, &ErrorInfo{Message: fmt.Sprintf("The link of part %d no longer opens.", piece.part), Status: status, Cause: errLinkExpired}
	case status < 200 || status > 299:
		return 0, &ErrorInfo{Message: fmt.Sprintf("A part's link answered HTTP %d.", status), Status: status}
	}
	// A link that ignores the range answers the whole part: skip to the range's first byte.
	var skip int64
	if response.StatusCode != http.StatusPartialContent {
		skip = piece.first
	}
	length := piece.length()
	var written int64
	buffer := make([]byte, 64<<10)
	for {
		n, readErr := response.Body.Read(buffer)
		chunk := buffer[:n]
		if skip > 0 {
			dropped := min(skip, int64(len(chunk)))
			chunk = chunk[dropped:]
			skip -= dropped
		}
		if left := length - written; int64(len(chunk)) > left {
			chunk = chunk[:left]
		}
		if len(chunk) > 0 {
			if _, err := piece.file.WriteAt(chunk, piece.at+written); err != nil {
				return written, &ErrorInfo{Message: "A file of the save could not be written.", Cause: err}
			}
			written += int64(len(chunk))
			wrote(int64(len(chunk)))
		}
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			return written, &ConnectionError{&ErrorInfo{Message: fmt.Sprintf("Part %d was cut off.", piece.part), Cause: readErr}}
		}
	}
	if written != length {
		return written, &ErrorInfo{Message: fmt.Sprintf("Part %d ended after %d of %d bytes.", piece.part, written, length)}
	}
	return written, nil
}
