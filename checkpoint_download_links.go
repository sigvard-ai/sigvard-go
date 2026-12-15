package sigvard

import (
	"context"
	"sync"
	"time"
)

// linkExpiryMargin is how long before their end the part links are read again before use.
const linkExpiryMargin = time.Minute

// downloadLinks holds a download's part links and reads them again, once for all the goroutines that ask at the same
// time, when they expire or a link no longer opens.
type downloadLinks struct {
	read func(ctx context.Context) (*CheckpointDownloadView, error)

	mu         sync.Mutex
	download   *CheckpointDownloadView
	links      map[int]string
	refreshing chan struct{}
	refreshErr error
}

func newDownloadLinks(download *CheckpointDownloadView, read func(ctx context.Context) (*CheckpointDownloadView, error)) *downloadLinks {
	return &downloadLinks{read: read, download: download, links: linksOf(download)}
}

// current answers the download view as last read.
func (l *downloadLinks) current() *CheckpointDownloadView {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.download
}

// link answers a part's link, read again first when the links end within the margin.
func (l *downloadLinks) link(ctx context.Context, part int) (string, error) {
	l.mu.Lock()
	expiresAt := l.download.ExpiresAt
	l.mu.Unlock()
	if ends, err := time.Parse(time.RFC3339Nano, expiresAt); err == nil && time.Until(ends) < linkExpiryMargin {
		if err := l.refresh(ctx); err != nil {
			return "", err
		}
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.links[part], nil
}

// refresh reads the links again; a goroutine that asks while another reads waits for that reading.
func (l *downloadLinks) refresh(ctx context.Context) error {
	l.mu.Lock()
	if waiting := l.refreshing; waiting != nil {
		l.mu.Unlock()
		select {
		case <-waiting:
		case <-ctx.Done():
			return ctx.Err()
		}
		l.mu.Lock()
		defer l.mu.Unlock()
		return l.refreshErr
	}
	done := make(chan struct{})
	l.refreshing = done
	l.mu.Unlock()

	fresh, err := l.read(ctx)
	l.mu.Lock()
	if err == nil && fresh != nil {
		l.download = fresh
		l.links = linksOf(fresh)
	}
	l.refreshErr = err
	l.refreshing = nil
	close(done)
	l.mu.Unlock()
	return err
}

// linksOf answers the links of a download's parts by their index.
func linksOf(download *CheckpointDownloadView) map[int]string {
	links := map[int]string{}
	for _, part := range download.Parts {
		if part.URL != "" {
			links[part.Index] = part.URL
		}
	}
	return links
}
