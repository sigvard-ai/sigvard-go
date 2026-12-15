package sigvard

import "os"

// downloadPiece is one byte range of one part of a save, written at its place in one file.
type downloadPiece struct {
	file  *os.File
	at    int64
	part  int
	first int64
	last  int64
}

// length answers the piece's size in bytes.
func (p downloadPiece) length() int64 {
	return p.last - p.first + 1
}
