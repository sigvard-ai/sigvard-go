package sigvard

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"sync"
	"testing"
	"time"
)

// The Go form of the TypeScript SDK's test/node.test.ts for downloadSave (roadmap item F50.5, design G10).

// fakeStorage answers the byte range a part link is asked for, as storage does; the links in refused answer 403.
type fakeStorage struct {
	server  *httptest.Server
	mu      sync.Mutex
	parts   map[string]string
	refused map[string]bool
	seen    []string
}

var rangeHeader = regexp.MustCompile(`bytes=(\d+)-(\d+)`)

func newFakeStorage(t *testing.T, parts map[string]string, refused ...string) *fakeStorage {
	t.Helper()
	s := &fakeStorage{parts: parts, refused: map[string]bool{}}
	for _, link := range refused {
		s.refused[link] = true
	}
	s.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		link := r.URL.RequestURI()
		s.mu.Lock()
		s.seen = append(s.seen, link)
		refused, text := s.refused[link], s.parts[link]
		s.mu.Unlock()
		if r.Header.Get("Authorization") != "" {
			t.Errorf("a part link was sent the client's token")
		}
		if refused {
			http.Error(w, "expired", http.StatusForbidden)
			return
		}
		match := rangeHeader.FindStringSubmatch(r.Header.Get("Range"))
		first, _ := strconv.Atoi(match[1])
		last, _ := strconv.Atoi(match[2])
		w.WriteHeader(http.StatusPartialContent)
		_, _ = w.Write([]byte(text[first : last+1]))
	}))
	t.Cleanup(s.server.Close)
	return s
}

func (s *fakeStorage) saw(link string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return containsString(s.seen, link)
}

// downloadView answers a save's download view whose part links are on the storage, each ending with suffix.
func downloadView(storage *fakeStorage, suffix string) map[string]any {
	return map[string]any{
		"runId": "r1", "name": "step-100", "expiresAt": time.Now().Add(time.Hour).UTC().Format(time.RFC3339),
		"parts": []any{
			map[string]any{"index": 1, "url": storage.server.URL + "/p1" + suffix, "bytes": 10},
			map[string]any{"index": 2, "url": storage.server.URL + "/p2" + suffix, "bytes": 6},
		},
		"files": []any{
			map[string]any{"path": "adapter/config.json", "bytes": 4, "ranges": []any{map[string]any{"part": 1, "first": 0, "last": 3}}},
			map[string]any{"path": "adapter/model.bin", "bytes": 12, "ranges": []any{
				map[string]any{"part": 1, "first": 4, "last": 9}, map[string]any{"part": 2, "first": 0, "last": 5}}},
		},
	}
}

func mustFile(t *testing.T, path, want string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	mustEqual(t, string(data), want, path)
}

func TestDownloadToWritesEachFileFromItsPartsByteRanges(t *testing.T) {
	storage := newFakeStorage(t, map[string]string{"/p1": "{}\n\nABCDEF", "/p2": "GHIJKL"})
	api, client := resultsClient(t, map[string][]fakeAnswer{
		"GET /api/checkpoints/r1/saves/step-100/download": {okAnswer(downloadView(storage, ""))},
	})
	folder := filepath.Join(t.TempDir(), "save")
	var mu sync.Mutex
	most := int64(0)
	result, err := client.Checkpoints.DownloadTo(context.Background(), "r1", "step-100", folder, &SaveDownloadOptions{
		Variant: "adapter",
		OnProgress: func(p DownloadProgress) {
			mu.Lock()
			most = max(most, p.ReceivedBytes)
			mu.Unlock()
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	mustLines(t, resultsRoutes(resultsSeen(api)), []string{"GET /checkpoints/r1/saves/step-100/download?variant=adapter"})
	mustLen(t, result.Files, 2, "files written")
	mustFile(t, filepath.Join(folder, "adapter", "config.json"), "{}\n\n")
	mustFile(t, filepath.Join(folder, "adapter", "model.bin"), "ABCDEFGHIJKL")
	mustEqual(t, most, int64(16), "progress at the end")
}

func TestDownloadToReadsTheLinksAgainWhenOneExpired(t *testing.T) {
	storage := newFakeStorage(t, map[string]string{
		"/p1": "{}\n\nABCDEF", "/p2": "GHIJKL", "/p1?fresh": "{}\n\nABCDEF", "/p2?fresh": "GHIJKL",
	}, "/p2")
	api, client := resultsClient(t, map[string][]fakeAnswer{
		"GET /api/checkpoints/r1/saves/step-100/download": {okAnswer(downloadView(storage, "")), okAnswer(downloadView(storage, "?fresh"))},
	})
	folder := filepath.Join(t.TempDir(), "again")
	if _, err := client.Checkpoints.DownloadTo(context.Background(), "r1", "step-100", folder, &SaveDownloadOptions{Concurrency: 1}); err != nil {
		t.Fatal(err)
	}
	mustLen(t, resultsSeen(api), 2, "the links read again once")
	if !storage.saw("/p2?fresh") {
		t.Fatal("the fresh link was not used")
	}
	mustFile(t, filepath.Join(folder, "adapter", "model.bin"), "ABCDEFGHIJKL")
}

func TestDownloadToReadsAnExportAndRefusesAFileOutsideTheFolder(t *testing.T) {
	storage := newFakeStorage(t, map[string]string{"/p1": "{}\n\nABCDEF", "/p2": "GHIJKL"})
	bad := downloadView(storage, "")
	bad["files"] = []any{map[string]any{"path": "../escape.bin", "bytes": 1, "ranges": []any{map[string]any{"part": 1, "first": 0, "last": 0}}}}
	api, client := resultsClient(t, map[string][]fakeAnswer{
		"GET /api/checkpoints/r1/saves/step-100/exports/x1/download": {okAnswer(downloadView(storage, ""))},
		"GET /api/checkpoints/r1/saves/step-100/download":            {okAnswer(bad)},
	})
	root := t.TempDir()
	if _, err := client.Checkpoints.DownloadTo(context.Background(), "r1", "step-100", filepath.Join(root, "export"), &SaveDownloadOptions{ExportID: "x1"}); err != nil {
		t.Fatal(err)
	}
	mustFile(t, filepath.Join(root, "export", "adapter", "model.bin"), "ABCDEFGHIJKL")
	_, err := client.Checkpoints.DownloadTo(context.Background(), "r1", "step-100", filepath.Join(root, "safe"), nil)
	mustRefuse(t, err, "outside")
	if _, statErr := os.Stat(filepath.Join(root, "escape.bin")); !os.IsNotExist(statErr) {
		t.Fatal("a file was written outside the folder")
	}
	mustLines(t, resultsRoutes(resultsSeen(api)), []string{
		"GET /checkpoints/r1/saves/step-100/exports/x1/download",
		"GET /checkpoints/r1/saves/step-100/download",
	})
}

func TestDownloadToStopsWithItsContext(t *testing.T) {
	storage := newFakeStorage(t, map[string]string{"/p1": "{}\n\nABCDEF", "/p2": "GHIJKL"})
	_, client := resultsClient(t, map[string][]fakeAnswer{
		"GET /api/checkpoints/r1/saves/step-100/download": {okAnswer(downloadView(storage, ""))},
	})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := client.Checkpoints.DownloadTo(ctx, "r1", "step-100", t.TempDir(), nil)
	var canceled *CanceledError
	if !errors.As(err, &canceled) {
		t.Fatalf("a cancelled download: %T %v", err, err)
	}
}
