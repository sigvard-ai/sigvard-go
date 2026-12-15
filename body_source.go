package sigvard

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

// bodySource gives a request's body afresh for every attempt, so a retry sends the same bytes.
type bodySource struct {
	contentType string
	data        []byte
	seeker      io.ReadSeeker
	start       int64
	size        int64
}

// newBodySource reads a body once: JSON is encoded, bytes are kept, a seekable reader is read again from where it
// stood, any other reader is read into memory.
func newBodySource(body any, kind BodyKind) (*bodySource, error) {
	if body == nil {
		return nil, nil
	}
	if kind != BodyBinary {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("the body cannot be written as JSON: %w", err)
		}
		return &bodySource{contentType: "application/json", data: data}, nil
	}
	source := &bodySource{contentType: "application/octet-stream"}
	switch value := body.(type) {
	case []byte:
		source.data = value
	case io.ReadSeeker:
		start, err := value.Seek(0, io.SeekCurrent)
		if err != nil {
			return nil, fmt.Errorf("the body cannot be read: %w", err)
		}
		end, err := value.Seek(0, io.SeekEnd)
		if err != nil {
			return nil, fmt.Errorf("the body cannot be read: %w", err)
		}
		source.seeker, source.start, source.size = value, start, end-start
	case io.Reader:
		data, err := io.ReadAll(value)
		if err != nil {
			return nil, fmt.Errorf("the body cannot be read: %w", err)
		}
		source.data = data
	default:
		return nil, fmt.Errorf("a binary body is an io.Reader or a []byte, not %T", body)
	}
	return source, nil
}

// open answers the body for one attempt and its length.
func (b *bodySource) open() (io.Reader, int64, error) {
	if b.seeker == nil {
		return bytes.NewReader(b.data), int64(len(b.data)), nil
	}
	if _, err := b.seeker.Seek(b.start, io.SeekStart); err != nil {
		return nil, 0, err
	}
	return io.LimitReader(b.seeker, b.size), b.size, nil
}
