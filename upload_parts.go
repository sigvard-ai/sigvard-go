package sigvard

import (
	"errors"
	"io"
	"strconv"
	"sync"
)

// uploadParts hands out the parts of an upload's content, numbered from 1, one call at a time: read at their offsets
// from an io.ReaderAt, or cut in order from any other reader as its bytes arrive. A reader that holds fewer or more
// bytes than the size given fails the part where that shows.
type uploadParts struct {
	at        io.ReaderAt
	base      int64
	reader    io.Reader
	size      int64
	partBytes int64
	count     int

	mu     sync.Mutex
	number int
	err    error
}

func newUploadParts(reader io.Reader, base, size, partBytes int64) *uploadParts {
	count := 1
	if size > partBytes {
		count = int((size + partBytes - 1) / partBytes)
	}
	parts := &uploadParts{base: base, size: size, partBytes: partBytes, count: count}
	if at, ok := reader.(io.ReaderAt); ok {
		parts.at = at
	} else {
		parts.reader = reader
	}
	return parts
}

// next answers the next part's number and bytes; number 0 when every part was handed out.
func (p *uploadParts) next() (int, []byte, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.err != nil {
		return 0, nil, p.err
	}
	if p.number >= p.count {
		return 0, nil, nil
	}
	offset := int64(p.number) * p.partBytes
	body := make([]byte, min(p.partBytes, p.size-offset))
	var n int
	var err error
	if p.at != nil {
		n, err = p.at.ReadAt(body, p.base+offset)
		if n == len(body) {
			err = nil
		}
	} else {
		n, err = io.ReadFull(p.reader, body)
	}
	if err != nil {
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			err = invalid("The file held " + strconv.FormatInt(offset+int64(n), 10) + " bytes, not the " +
				strconv.FormatInt(p.size, 10) + " given.")
		}
		p.err = err
		return 0, nil, err
	}
	p.number++
	if p.reader != nil && p.number == p.count {
		var probe [1]byte
		if extra, _ := io.ReadFull(p.reader, probe[:]); extra > 0 {
			p.err = invalid("The file is longer than the size given (" + strconv.FormatInt(p.size, 10) + " bytes).")
			return 0, nil, p.err
		}
	}
	return p.number, body, nil
}
