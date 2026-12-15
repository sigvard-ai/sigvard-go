package sigvard

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync"
)

// FileFromPath answers a file on disk as a File for Datasets.Upload: named by its base name, sized by the file system,
// and read lazily, part by part, never held whole in memory. It holds no open file: each part opens the file, reads its
// range and closes it, so there is nothing to close afterwards.
//
//	file, err := sigvard.FileFromPath("train.jsonl")
//	if err != nil {
//		return err
//	}
//	dataset, err := client.Datasets.Upload(ctx, sigvard.DatasetUploadParams{File: file})
func FileFromPath(path string) (File, error) {
	info, err := os.Stat(path)
	if err != nil {
		return File{}, err
	}
	if info.IsDir() {
		return File{}, &os.PathError{Op: "open", Path: path, Err: errors.New("is a directory")}
	}
	return File{Name: filepath.Base(path), Reader: &fileAtPath{path: path}, Size: info.Size()}, nil
}

// fileAtPath reads a file on disk without holding it open: ReadAt opens it for each call; Read opens it on the first
// call and closes it at its end.
type fileAtPath struct {
	path string

	mu   sync.Mutex
	open *os.File
	done bool
}

// ReadAt reads len(p) bytes from off, opening the file for this read only.
func (f *fileAtPath) ReadAt(p []byte, off int64) (int, error) {
	file, err := os.Open(f.path)
	if err != nil {
		return 0, err
	}
	defer file.Close()
	return file.ReadAt(p, off)
}

// Read reads the file in order from its start; it is closed once its end was read.
func (f *fileAtPath) Read(p []byte) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.done {
		return 0, io.EOF
	}
	if f.open == nil {
		file, err := os.Open(f.path)
		if err != nil {
			return 0, err
		}
		f.open = file
	}
	n, err := f.open.Read(p)
	if err != nil {
		_ = f.open.Close()
		f.open = nil
		f.done = errors.Is(err, io.EOF)
	}
	return n, err
}
