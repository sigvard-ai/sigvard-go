package sigvard

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

var uploadStart = map[string]any{"datasetId": "d1", "uploadId": "u1", "partBytes": 4, "partCount": 3, "revision": nil}

const uploadContentText = "0123456789"

func uploadStartWith(changes map[string]any) map[string]any {
	out := map[string]any{}
	for name, value := range uploadStart {
		out[name] = value
	}
	for name, value := range changes {
		out[name] = value
	}
	return out
}

// partsOf answers the PUT calls in part order.
func partsOf(api *fakeAPI) []fakeCall {
	var parts []fakeCall
	for _, call := range api.allCalls() {
		if call.method == http.MethodPut {
			parts = append(parts, call)
		}
	}
	slices.SortFunc(parts, func(a, b fakeCall) int { return strings.Compare(a.path, b.path) })
	return parts
}

func callsWith(api *fakeAPI, method string) []fakeCall {
	var out []fakeCall
	for _, call := range api.allCalls() {
		if call.method == method {
			out = append(out, call)
		}
	}
	return out
}

// chunkReader answers its chunks one Read at a time: a reader that is neither an io.ReaderAt nor an io.Seeker.
type chunkReader struct{ chunks []string }

func (r *chunkReader) Read(p []byte) (int, error) {
	if len(r.chunks) == 0 {
		return 0, io.EOF
	}
	n := copy(p, r.chunks[0])
	if n == len(r.chunks[0]) {
		r.chunks = r.chunks[1:]
	} else {
		r.chunks[0] = r.chunks[0][n:]
	}
	return n, nil
}

func TestUploadStartsSendsThePartsAndCompletesReportingProgress(t *testing.T) {
	api, client := newDataClient(t, map[string][]fakeAnswer{
		"POST /api/datasets/uploads":             {okAnswer(uploadStart)},
		"PUT /api/datasets/uploads/d1/parts/1":   {okAnswer(nil)},
		"PUT /api/datasets/uploads/d1/parts/2":   {okAnswer(nil)},
		"PUT /api/datasets/uploads/d1/parts/3":   {okAnswer(nil)},
		"POST /api/datasets/uploads/d1/complete": {okAnswer(map[string]any{"id": "d1", "status": 1})},
	})
	var mu sync.Mutex
	var progress []UploadProgress
	dataset, err := client.Datasets.Upload(testContext(t), DatasetUploadParams{
		File: File{Name: "chat.jsonl", Reader: strings.NewReader(uploadContentText)},
		OnProgress: func(p UploadProgress) {
			mu.Lock()
			progress = append(progress, p)
			mu.Unlock()
		},
	})
	mustNoError(t, err)
	mustEqual(t, dataset.ID, "d1", "the dataset")
	mustJSON(t, api.allCalls()[0].body, `{"fileName":"chat.jsonl","bytes":10}`)
	parts := partsOf(api)
	mustRoutes(t, routesOf(parts), []string{
		"PUT /datasets/uploads/d1/parts/1?FileName=chat.jsonl&UploadId=u1",
		"PUT /datasets/uploads/d1/parts/2?FileName=chat.jsonl&UploadId=u1",
		"PUT /datasets/uploads/d1/parts/3?FileName=chat.jsonl&UploadId=u1",
	})
	var content []string
	for _, part := range parts {
		content = append(content, string(part.body))
	}
	mustRoutes(t, content, []string{"0123", "4567", "89"})
	mustEqual(t, parts[0].header.Get("Content-Type"), "application/octet-stream", "the part's content type")
	calls := api.allCalls()
	mustJSON(t, calls[len(calls)-1].body, `{"uploadId":"u1","fileName":"chat.jsonl","bytes":10,"partBytes":4}`)
	mustLen(t, progress, 3, "progress reports")
	mustEqual(t, progress[2], UploadProgress{SentBytes: 10, TotalBytes: 10}, "the last progress")
}

func TestUploadSendsNoMoreThanConcurrencyPartsAtOnce(t *testing.T) {
	var open, most atomic.Int32
	part := func(w http.ResponseWriter, call fakeCall) {
		now := open.Add(1)
		for {
			seen := most.Load()
			if now <= seen || most.CompareAndSwap(seen, now) {
				break
			}
		}
		time.Sleep(5 * time.Millisecond)
		open.Add(-1)
		okAnswer(nil)(w, call)
	}
	routes := map[string][]fakeAnswer{
		"POST /api/datasets/uploads":             {okAnswer(uploadStartWith(map[string]any{"partBytes": 1, "partCount": 10}))},
		"POST /api/datasets/uploads/d1/complete": {okAnswer(map[string]any{"id": "d1"})},
	}
	for n := 1; n <= 10; n++ {
		routes["PUT /api/datasets/uploads/d1/parts/"+strconv.Itoa(n)] = []fakeAnswer{part}
	}
	_, client := newDataClient(t, routes)
	_, err := client.Datasets.Upload(testContext(t), DatasetUploadParams{
		File: File{Name: "a.jsonl", Reader: bytes.NewReader([]byte(uploadContentText))}, Concurrency: 2})
	mustNoError(t, err)
	mustEqual(t, most.Load(), int32(2), "parts at once")
}

func TestUploadSendsOneFailedPartAgainAloneAndGoesOn(t *testing.T) {
	api, client := newDataClient(t, map[string][]fakeAnswer{
		"POST /api/datasets/uploads":             {okAnswer(uploadStart)},
		"PUT /api/datasets/uploads/d1/parts/1":   {okAnswer(nil)},
		"PUT /api/datasets/uploads/d1/parts/2":   {jsonAnswer(503, map[string]any{"message": "busy"}), okAnswer(nil)},
		"PUT /api/datasets/uploads/d1/parts/3":   {okAnswer(nil)},
		"POST /api/datasets/uploads/d1/complete": {okAnswer(map[string]any{"id": "d1"})},
	})
	_, err := client.Datasets.Upload(testContext(t), DatasetUploadParams{File: File{Name: "chat.jsonl",
		Reader: strings.NewReader(uploadContentText)}})
	mustNoError(t, err)
	counts := []int{len(api.callsTo("/parts/1")), len(api.callsTo("/parts/2")), len(api.callsTo("/parts/3"))}
	if !slices.Equal(counts, []int{1, 2, 1}) {
		t.Fatalf("part calls: %v", counts)
	}
	mustLen(t, callsWith(api, http.MethodDelete), 0, "abandons")
}

func TestUploadAbandonsTheUploadWhenAPartIsRefusedAndAnswersTheRefusal(t *testing.T) {
	api, client := newDataClient(t, map[string][]fakeAnswer{
		"POST /api/datasets/uploads":           {okAnswer(uploadStart)},
		"PUT /api/datasets/uploads/d1/parts/1": {okAnswer(nil)},
		"PUT /api/datasets/uploads/d1/parts/2": {refusedAnswer("The part is too large.", 8200, 200)},
		"PUT /api/datasets/uploads/d1/parts/3": {okAnswer(nil)},
		"DELETE /api/datasets/uploads/d1":      {okAnswer(nil)},
	})
	_, err := client.Datasets.Upload(testContext(t), DatasetUploadParams{File: File{Name: "chat.jsonl",
		Reader: strings.NewReader(uploadContentText)}})
	var refused *RefusedError
	if !errors.As(err, &refused) {
		t.Fatalf("not a refusal: %v", err)
	}
	mustRoutes(t, routesOf(callsWith(api, http.MethodDelete)), []string{"DELETE /datasets/uploads/d1?fileName=chat.jsonl&uploadId=u1"})
	mustLen(t, api.callsTo("/complete"), 0, "completions")
	mustLen(t, api.callsTo("/parts/2"), 1, "calls of the refused part")
}

func TestUploadAbandonsTheUploadWhenItsContextIsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(testContext(t))
	defer cancel()
	api, client := newDataClient(t, map[string][]fakeAnswer{
		"POST /api/datasets/uploads": {okAnswer(uploadStartWith(map[string]any{"partBytes": 1, "partCount": 10}))},
		"PUT /api/datasets/uploads/d1/parts/1": {func(w http.ResponseWriter, call fakeCall) {
			cancel()
			okAnswer(nil)(w, call)
		}},
		"DELETE /api/datasets/uploads/d1": {okAnswer(nil)},
	})
	_, err := client.Datasets.Upload(ctx, DatasetUploadParams{File: File{Name: "chat.jsonl",
		Reader: strings.NewReader(uploadContentText)}, Concurrency: 1})
	var canceled *CanceledError
	if !errors.As(err, &canceled) || !errors.Is(err, context.Canceled) {
		t.Fatalf("not a cancellation: %v", err)
	}
	mustLen(t, callsWith(api, http.MethodPut), 1, "parts sent")
	mustLen(t, callsWith(api, http.MethodDelete), 1, "abandons")
	mustLen(t, api.callsTo("/complete"), 0, "completions")
}

func TestUploadCutsAReaderOfAKnownSizeIntoPartsAsItArrives(t *testing.T) {
	api, client := newDataClient(t, map[string][]fakeAnswer{
		"POST /api/datasets/uploads":             {okAnswer(uploadStart)},
		"PUT /api/datasets/uploads/d1/parts/1":   {okAnswer(nil)},
		"PUT /api/datasets/uploads/d1/parts/2":   {okAnswer(nil)},
		"PUT /api/datasets/uploads/d1/parts/3":   {okAnswer(nil)},
		"POST /api/datasets/uploads/d1/complete": {okAnswer(map[string]any{"id": "d1"})},
	})
	_, err := client.Datasets.Upload(testContext(t), DatasetUploadParams{File: File{Name: "chat.jsonl",
		Reader: &chunkReader{chunks: []string{"01", "234", "5", "6789"}}, Size: 10}})
	mustNoError(t, err)
	var content []string
	for _, part := range partsOf(api) {
		content = append(content, string(part.body))
	}
	mustRoutes(t, content, []string{"0123", "4567", "89"})
}

func TestUploadReadsAReaderOfNoKnownSizeInFullFirst(t *testing.T) {
	api, client := newDataClient(t, map[string][]fakeAnswer{
		"POST /api/datasets/uploads":             {okAnswer(uploadStart)},
		"PUT /api/datasets/uploads/d1/parts/1":   {okAnswer(nil)},
		"PUT /api/datasets/uploads/d1/parts/2":   {okAnswer(nil)},
		"PUT /api/datasets/uploads/d1/parts/3":   {okAnswer(nil)},
		"POST /api/datasets/uploads/d1/complete": {okAnswer(map[string]any{"id": "d1"})},
	})
	_, err := client.Datasets.Upload(testContext(t), DatasetUploadParams{File: File{Name: "chat.jsonl",
		Reader: &chunkReader{chunks: []string{"0123", "456789"}}}})
	mustNoError(t, err)
	mustJSON(t, api.allCalls()[0].body, `{"fileName":"chat.jsonl","bytes":10}`)
	mustLen(t, partsOf(api), 3, "parts")
}

func TestUploadRefusesAReaderThatDoesNotHoldTheSizeGivenAndAbandonsIt(t *testing.T) {
	routes := func() map[string][]fakeAnswer {
		return map[string][]fakeAnswer{
			"POST /api/datasets/uploads":           {okAnswer(uploadStart)},
			"PUT /api/datasets/uploads/d1/parts/1": {okAnswer(nil)},
			"PUT /api/datasets/uploads/d1/parts/2": {okAnswer(nil)},
			"PUT /api/datasets/uploads/d1/parts/3": {okAnswer(nil)},
			"DELETE /api/datasets/uploads/d1":      {okAnswer(nil)},
		}
	}
	api, client := newDataClient(t, routes())
	_, err := client.Datasets.Upload(testContext(t), DatasetUploadParams{File: File{Name: "chat.jsonl",
		Reader: &chunkReader{chunks: []string{"012345"}}, Size: 10}, Concurrency: 1})
	var invalid *InvalidRequestError
	if !errors.As(err, &invalid) || !strings.Contains(err.Error(), "6 bytes") {
		t.Fatalf("not the short reader: %v", err)
	}
	mustLen(t, callsWith(api, http.MethodDelete), 1, "abandons")

	api, client = newDataClient(t, routes())
	_, err = client.Datasets.Upload(testContext(t), DatasetUploadParams{File: File{Name: "chat.jsonl",
		Reader: &chunkReader{chunks: []string{uploadContentText, "extra"}}, Size: 10}})
	if !errors.As(err, &invalid) || !strings.Contains(err.Error(), "longer") {
		t.Fatalf("not the long reader: %v", err)
	}
	mustLen(t, api.callsTo("/complete"), 0, "completions")
	mustLen(t, callsWith(api, http.MethodDelete), 1, "abandons")
}

func TestUploadSendsANewRevisionWithTheSameEngine(t *testing.T) {
	api, client := newDataClient(t, map[string][]fakeAnswer{
		"POST /api/datasets/d1/revisions":            {okAnswer(uploadStartWith(map[string]any{"revision": "4", "partBytes": 8, "partCount": 2}))},
		"PUT /api/datasets/uploads/d1/parts/1":       {okAnswer(nil)},
		"PUT /api/datasets/uploads/d1/parts/2":       {okAnswer(nil)},
		"POST /api/datasets/d1/revisions/4/complete": {okAnswer(map[string]any{"id": "d1", "revision": 4})},
	})
	dataset, err := client.Datasets.Revisions.Upload(testContext(t), "d1", DatasetUploadParams{File: File{Name: "next.jsonl",
		Reader: strings.NewReader(uploadContentText)}})
	mustNoError(t, err)
	mustEqual(t, dataset.Revision, 4, "the revision")
	mustRoutes(t, routesOf(partsOf(api)), []string{
		"PUT /datasets/uploads/d1/parts/1?FileName=next.jsonl&Revision=4&UploadId=u1",
		"PUT /datasets/uploads/d1/parts/2?FileName=next.jsonl&Revision=4&UploadId=u1",
	})
	calls := api.allCalls()
	mustJSON(t, calls[len(calls)-1].body, `{"uploadId":"u1","fileName":"next.jsonl","bytes":10,"partBytes":8}`)
}

func TestUploadNeedsANameWhenTheFileCarriesNone(t *testing.T) {
	api, client := newDataClient(t, map[string][]fakeAnswer{})
	_, err := client.Datasets.Upload(testContext(t), DatasetUploadParams{File: File{Reader: strings.NewReader(uploadContentText)}})
	var invalid *InvalidRequestError
	if !errors.As(err, &invalid) || !strings.Contains(err.Error(), "name") {
		t.Fatalf("not the missing name: %v", err)
	}
	mustLen(t, api.allCalls(), 0, "calls")
}

func TestFileFromPathAnswersANamedSizedFileReadPartByPart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "chat.jsonl")
	if err := os.WriteFile(path, []byte(uploadContentText), 0o600); err != nil {
		t.Fatal(err)
	}
	file, err := FileFromPath(path)
	mustNoError(t, err)
	mustEqual(t, file.Name, "chat.jsonl", "the name")
	mustEqual(t, file.Size, int64(10), "the size")
	whole, err := io.ReadAll(file.Reader)
	mustNoError(t, err)
	mustEqual(t, string(whole), uploadContentText, "the content")
	if _, err := FileFromPath(filepath.Dir(path)); err == nil {
		t.Fatal("a folder was taken as a file")
	}
	if _, err := FileFromPath(filepath.Join(filepath.Dir(path), "missing.jsonl")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a missing file: %v", err)
	}

	api, client := newDataClient(t, map[string][]fakeAnswer{
		"POST /api/datasets/uploads":             {okAnswer(uploadStart)},
		"PUT /api/datasets/uploads/d1/parts/1":   {okAnswer(nil)},
		"PUT /api/datasets/uploads/d1/parts/2":   {okAnswer(nil)},
		"PUT /api/datasets/uploads/d1/parts/3":   {okAnswer(nil)},
		"POST /api/datasets/uploads/d1/complete": {okAnswer(map[string]any{"id": "d1"})},
	})
	_, err = client.Datasets.Upload(testContext(t), DatasetUploadParams{File: file})
	mustNoError(t, err)
	var content []string
	for _, part := range partsOf(api) {
		content = append(content, string(part.body))
	}
	mustRoutes(t, content, []string{"0123", "4567", "89"})
	mustJSON(t, api.allCalls()[0].body, `{"fileName":"chat.jsonl","bytes":10}`)
	// The file is held open by nothing: it can be removed at once (Windows refuses to remove an open file).
	if err := os.Remove(path); err != nil {
		t.Fatalf("the file is still open: %v", err)
	}
}

func TestUploadTakesTheNameAndSizeOfAnOpenFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "open.jsonl")
	if err := os.WriteFile(path, []byte("xx"+uploadContentText), 0o600); err != nil {
		t.Fatal(err)
	}
	opened, err := os.Open(path)
	mustNoError(t, err)
	defer opened.Close()
	if _, err := opened.Seek(2, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	api, client := newDataClient(t, map[string][]fakeAnswer{
		"POST /api/datasets/uploads":             {okAnswer(uploadStart)},
		"PUT /api/datasets/uploads/d1/parts/1":   {okAnswer(nil)},
		"PUT /api/datasets/uploads/d1/parts/2":   {okAnswer(nil)},
		"PUT /api/datasets/uploads/d1/parts/3":   {okAnswer(nil)},
		"POST /api/datasets/uploads/d1/complete": {okAnswer(map[string]any{"id": "d1"})},
	})
	_, err = client.Datasets.Upload(testContext(t), DatasetUploadParams{File: File{Reader: opened}})
	mustNoError(t, err)
	mustJSON(t, api.allCalls()[0].body, `{"fileName":"open.jsonl","bytes":10}`)
	var content []string
	for _, part := range partsOf(api) {
		content = append(content, string(part.body))
	}
	mustRoutes(t, content, []string{"0123", "4567", "89"})
}
