package sigvard

// DownloadProgress is how far Checkpoints.DownloadTo got: the bytes written so far, of all.
type DownloadProgress struct {
	ReceivedBytes int64
	TotalBytes    int64
}
