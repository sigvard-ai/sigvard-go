package sigvard

import "io"

// File is what an upload sends: its name with its extension, which tells its format, its content and its
// size in bytes. FileFromPath makes one from a file on disk.
//
// The content is read as follows: a Reader that is an io.ReaderAt (an *os.File, a *bytes.Reader, FileFromPath's) is
// read part by part, several parts at a time; any other reader of a known size is cut into parts as it arrives; a
// reader whose size is neither given nor can be found (an io.Seeker, or a Len method, tells it) is read in full first,
// since the upload starts by naming its size.
type File struct {
	// Name is the file name with its extension. Default: the base name of an *os.File's own name.
	Name string
	// Reader holds the content, read from where it stands.
	Reader io.Reader
	// Size is the content's size in bytes; 0 lets the upload find it.
	Size int64
}
