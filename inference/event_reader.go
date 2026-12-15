package inference

import (
	"bufio"
	"io"
	"strings"
)

// eventReader reads a server-sent events body and answers the data of each event (its data lines joined by a
// newline), as the events arrive. Lines may end in LF, CRLF or CR, and may be split anywhere across the body's reads;
// comments (lines starting with ':') and other fields are skipped. A last event without its blank line still counts.
type eventReader struct {
	in *bufio.Reader
	// skipLF drops the LF of a CRLF whose CR ended the previous line.
	skipLF bool
	line   []byte
	ended  bool
}

func newEventReader(body io.Reader) *eventReader {
	return &eventReader{in: bufio.NewReader(body)}
}

// next answers the next event's data; io.EOF once the body ended with no event left.
func (r *eventReader) next() (string, error) {
	var data []string
	for {
		line, err := r.readLine()
		if err != nil {
			if err == io.EOF && len(data) > 0 {
				return strings.Join(data, "\n"), nil
			}
			return "", err
		}
		if line == "" {
			if len(data) > 0 {
				return strings.Join(data, "\n"), nil
			}
			continue
		}
		if strings.HasPrefix(line, ":") {
			continue
		}
		field, value, found := strings.Cut(line, ":")
		if !found {
			value = ""
		}
		value = strings.TrimPrefix(value, " ")
		if field == "data" {
			data = append(data, value)
		}
	}
}

// readLine answers the next line without its end; io.EOF once the body ended (a last line without its end is
// answered first).
func (r *eventReader) readLine() (string, error) {
	if r.ended {
		return "", io.EOF
	}
	r.line = r.line[:0]
	for {
		b, err := r.in.ReadByte()
		if err != nil {
			if err == io.EOF {
				r.ended = true
				if len(r.line) > 0 {
					return string(r.line), nil
				}
			}
			return "", err
		}
		if r.skipLF {
			r.skipLF = false
			if b == '\n' {
				continue
			}
		}
		switch b {
		case '\n':
			return string(r.line), nil
		case '\r':
			r.skipLF = true
			return string(r.line), nil
		}
		r.line = append(r.line, b)
	}
}
