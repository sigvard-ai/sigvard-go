package sigvard

// UploadProgress is how far an upload got: the bytes the platform took so far, of all.
type UploadProgress struct {
	SentBytes  int64
	TotalBytes int64
}
