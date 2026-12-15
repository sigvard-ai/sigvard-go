package inference

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestClientAnswersAWholeChatCompletionSentWithTheEndpointKey(t *testing.T) {
	host := newFakeHost(t, map[string][]hostAnswer{"POST /api/v1/chat/completions": {jsonReply(200, chatAnswer("Hello"))}})
	maxTokens := 16

	completion, err := host.client(t).Chat.Completions.Create(testContext(t),
		ChatCompletionCreateParams{Model: "support-bot", Messages: hi(), MaxTokens: &maxTokens})

	if err != nil {
		t.Fatal(err)
	}
	if completion.Choices[0].Message.Content != "Hello" || completion.Usage.TotalTokens != 4 || len(completion.Raw) == 0 {
		t.Fatalf("completion %+v", completion)
	}
	call := host.allCalls()[0]
	if call.header.Get("Authorization") != "Bearer "+testKey || call.header.Get("Content-Type") != "application/json" ||
		call.header.Get("Accept") != "application/json" || !strings.HasPrefix(call.header.Get("X-Sigvard-Client"), "sigvard-go/") {
		t.Fatalf("headers %v", call.header)
	}
	if string(call.body) != `{"model":"support-bot","messages":[{"role":"user","content":"Hi"}],"max_tokens":16}` {
		t.Fatalf("body %s", call.body)
	}
}

func TestClientAnswersCompletionsAndTheModelListAndTakesAnotherBaseURL(t *testing.T) {
	host := newFakeHost(t, map[string][]hostAnswer{
		"POST /v1/completions": {jsonReply(200, map[string]any{"id": "cmpl-1", "object": "text_completion", "created": 1, "model": "m",
			"choices": []any{map[string]any{"index": 0, "text": " world", "finish_reason": "stop"}}})},
		"GET /v1/models": {jsonReply(200, map[string]any{"object": "list",
			"data": []any{map[string]any{"id": "support-bot", "object": "model", "created": 1, "owned_by": "sigvard"}}})},
	})
	client, err := NewClient(testKey, WithBaseURL(host.server.URL+"/v1/"))
	if err != nil {
		t.Fatal(err)
	}

	completion, err := client.Completions.Create(testContext(t), CompletionCreateParams{Model: "m", Prompt: "Hello"})
	if err != nil || completion.Choices[0].Text != " world" {
		t.Fatalf("completion %+v, err %v", completion, err)
	}
	models, err := client.Models.List(testContext(t))
	if err != nil || len(models.Data) != 1 || models.Data[0].ID != "support-bot" || models.Data[0].OwnedBy != "sigvard" {
		t.Fatalf("models %+v, err %v", models, err)
	}
	calls := host.allCalls()
	if calls[0].method+" "+calls[0].path != "POST /v1/completions" || calls[1].method+" "+calls[1].path != "GET /v1/models" {
		t.Fatalf("calls %v", calls)
	}
	if string(calls[0].body) != `{"model":"m","prompt":"Hello"}` || len(calls[1].body) != 0 || calls[1].header.Get("Content-Type") != "" {
		t.Fatalf("bodies %s / %s", calls[0].body, calls[1].body)
	}
	if client.BaseURL() != host.server.URL+"/v1" {
		t.Fatalf("base URL %s", client.BaseURL())
	}
}

func TestClientSendsPromptListsAndExtraFieldsButNeverAStreamFieldOnAWholeCall(t *testing.T) {
	host := newFakeHost(t, map[string][]hostAnswer{
		"POST /api/v1/completions":      {jsonReply(200, map[string]any{"choices": []any{}})},
		"POST /api/v1/chat/completions": {jsonReply(200, chatAnswer("x"))},
	})
	client := host.client(t)
	if _, err := client.Completions.Create(testContext(t), CompletionCreateParams{Model: "m", Prompts: []string{"a", "b"},
		Extra: map[string]any{"best_of": 2, "stream": true, "model": "other"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Chat.Completions.Create(testContext(t), ChatCompletionCreateParams{Model: "m", Messages: []ChatMessage{
		{Role: "user", Parts: []ContentPart{{Type: "text", Text: "Hi"}}},
		{Role: "assistant", ToolCalls: []ToolCall{{ID: "t1", Type: "function", Function: FunctionCall{Name: "f", Arguments: "{}"}}}},
		{Role: "tool", ToolCallID: "t1", Content: "42"},
	}, StreamOptions: &StreamOptions{IncludeUsage: true}}); err != nil {
		t.Fatal(err)
	}
	calls := host.allCalls()
	var completion, chat map[string]any
	_ = json.Unmarshal(calls[0].body, &completion)
	_ = json.Unmarshal(calls[1].body, &chat)
	if completion["model"] != "m" || completion["best_of"] != float64(2) || completion["stream"] != nil ||
		fmt.Sprint(completion["prompt"]) != "[a b]" {
		t.Fatalf("completion body %s", calls[0].body)
	}
	if chat["stream"] != nil || chat["stream_options"] != nil {
		t.Fatalf("chat body %s", calls[1].body)
	}
	want := `"messages":[{"role":"user","content":[{"type":"text","text":"Hi"}]},{"role":"assistant","content":null,` +
		`"tool_calls":[{"id":"t1","type":"function","function":{"name":"f","arguments":"{}"}}]},{"role":"tool","content":"42","tool_call_id":"t1"}]`
	if !contains(string(calls[1].body), want) {
		t.Fatalf("chat body %s", calls[1].body)
	}
}

func TestClientStreamsChunksParsedFromEventsSplitAnywhereAndStopsAtDone(t *testing.T) {
	hel := chunk("Hel")
	accented := "data: " + chunk("é") + "\n\n"
	at := strings.IndexByte(accented, 0xc3) + 1 // splits the two bytes of the accented letter
	host := newFakeHost(t, map[string][]hostAnswer{"POST /api/v1/chat/completions": {eventStream(
		"data: "+hel[:20],
		hel[20:]+"\r",
		"\n\r\n: keep-alive\n\ndata: "+chunk("lo")+"\n\n",
		accented[:at],
		accented[at:],
		"data: "+chunk("", `"usage":{"prompt_tokens":3,"completion_tokens":3,"total_tokens":6}`)+"\n\n",
		"data: [DONE]\n\n",
		"data: "+chunk("after done")+"\n\n",
	)}})

	stream, err := host.client(t).Chat.Completions.CreateStream(testContext(t), ChatCompletionCreateParams{Model: "support-bot",
		Messages: hi(), StreamOptions: &StreamOptions{IncludeUsage: true}})
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	var contents []string
	var last ChatCompletionChunk
	for c, err := range stream.All() {
		if err != nil {
			t.Fatal(err)
		}
		contents = append(contents, c.Choices[0].Delta.Content)
		last = c
	}

	if !slices.Equal(contents, []string{"Hel", "lo", "é", ""}) || last.Usage == nil || last.Usage.TotalTokens != 6 {
		t.Fatalf("contents %q, last %+v", contents, last)
	}
	if stream.RequestID() != "req-9" || stream.Err() != nil {
		t.Fatalf("request id %q, err %v", stream.RequestID(), stream.Err())
	}
	call := host.allCalls()[0]
	if call.header.Get("Accept") != "text/event-stream" || !contains(string(call.body), `"stream":true`) ||
		!contains(string(call.body), `"stream_options":{"include_usage":true}`) {
		t.Fatalf("call %v %s", call.header, call.body)
	}
}

func TestClientStreamsPlainCompletionsTheSameWay(t *testing.T) {
	piece := func(text string) string {
		return `{"id":"x","object":"text_completion","created":1,"model":"m","choices":[{"index":0,"text":"` + text + `","finish_reason":null}]}`
	}
	host := newFakeHost(t, map[string][]hostAnswer{"POST /api/v1/completions": {eventStream(
		"data: " + piece("a") + "\n\ndata: " + piece("b") + "\n\ndata: [DONE]\n\n")}})

	stream, err := host.client(t).Completions.CreateStream(testContext(t), CompletionCreateParams{Model: "m", Prompt: "x"})
	if err != nil {
		t.Fatal(err)
	}
	var texts []string
	for stream.Next() {
		texts = append(texts, stream.Current().Choices[0].Text)
	}
	if stream.Err() != nil || !slices.Equal(texts, []string{"a", "b"}) {
		t.Fatalf("texts %q, err %v", texts, stream.Err())
	}
}

func TestEventReaderJoinsDataLinesAndKeepsALastEventWithoutItsBlankLine(t *testing.T) {
	reader := newEventReader(strings.NewReader("event: message\ndata: first\ndata: second\nid: 1\n\ndata:no-space\rdata: tail"))
	var events []string
	for {
		data, err := reader.next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		events = append(events, data)
	}
	if !slices.Equal(events, []string{"first\nsecond", "no-space\ntail"}) {
		t.Fatalf("events %q", events)
	}
}

func TestClientEndsAStreamWithTheErrorWrittenInsideItAsItsKind(t *testing.T) {
	host := newFakeHost(t, map[string][]hostAnswer{"POST /api/v1/chat/completions": {eventStream(
		"data: "+chunk("Hi")+"\n\n",
		`data: {"error":{"message":"The prompt is too long.","type":"invalid_request_error","code":"context_length_exceeded"}}`+"\n\n")}})

	stream, err := host.client(t).Chat.Completions.CreateStream(testContext(t), ChatCompletionCreateParams{Model: "m", Messages: hi()})
	if err != nil {
		t.Fatal(err)
	}
	var seen []string
	for stream.Next() {
		seen = append(seen, stream.Current().Choices[0].Delta.Content)
	}
	var failure *Error
	if !errors.As(stream.Err(), &failure) || failure.Kind != KindInvalidRequest || failure.Code != "context_length_exceeded" ||
		failure.Message != "The prompt is too long." || failure.RequestID != "req-9" || failure.Status != 400 {
		t.Fatalf("err %#v", stream.Err())
	}
	if !slices.Equal(seen, []string{"Hi"}) {
		t.Fatalf("seen %q", seen)
	}
}

func TestClientClosesTheConnectionWhenTheLoopStopsEarly(t *testing.T) {
	closed := make(chan struct{})
	host := newFakeHost(t, map[string][]hostAnswer{"POST /api/v1/chat/completions": {func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: "+chunk("a")+"\n\ndata: "+chunk("b")+"\n\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
		close(closed)
	}}})

	stream, err := host.client(t).Chat.Completions.CreateStream(testContext(t), ChatCompletionCreateParams{Model: "m", Messages: hi()})
	if err != nil {
		t.Fatal(err)
	}
	for c, err := range stream.All() {
		if err != nil || c.Choices[0].Delta.Content != "a" {
			t.Fatalf("chunk %+v, err %v", c, err)
		}
		break
	}
	select {
	case <-closed:
	case <-time.After(5 * time.Second):
		t.Fatal("the connection stayed open")
	}
	if stream.Next() || stream.Err() != nil {
		t.Fatalf("a closed stream read on: %v", stream.Err())
	}
}

func TestClientEndsAStreamWithCanceledWhenItsContextEndsAndQuietlyWhenClosed(t *testing.T) {
	hold := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: "+chunk("a")+"\n\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}
	host := newFakeHost(t, map[string][]hostAnswer{"POST /api/v1/chat/completions": {hold}})
	client := host.client(t)

	ctx, cancel := context.WithCancel(testContext(t))
	stream, err := client.Chat.Completions.CreateStream(ctx, ChatCompletionCreateParams{Model: "m", Messages: hi()})
	if err != nil || !stream.Next() {
		t.Fatalf("start: %v", err)
	}
	time.AfterFunc(20*time.Millisecond, cancel)
	if stream.Next() || !errors.Is(stream.Err(), context.Canceled) {
		t.Fatalf("err %v", stream.Err())
	}

	other, err := client.Chat.Completions.CreateStream(testContext(t), ChatCompletionCreateParams{Model: "m", Messages: hi()})
	if err != nil || !other.Next() {
		t.Fatalf("start: %v", err)
	}
	time.AfterFunc(20*time.Millisecond, func() { _ = other.Close() })
	if other.Next() || other.Err() != nil {
		t.Fatalf("err %v", other.Err())
	}
}

func TestClientMapsTheOpenAIErrorShapeToItsKindsWithoutTheKey(t *testing.T) {
	cases := []struct {
		status        int
		typ, code     string
		kind          ErrorKind
		message       string
		retryAfterSet bool
	}{
		{401, "authentication_error", "invalid_api_key", KindAuthentication, "Invalid or missing API key.", false},
		{403, "permission_error", "insufficient_scope", KindPermissionDenied, "This API key does not allow 'chat'.", false},
		{404, "invalid_request_error", "model_not_found", KindNotFound, "The model 'x' is not served by this endpoint.", false},
		{400, "invalid_request_error", "invalid_json", KindInvalidRequest, "The body is not JSON.", false},
		{413, "invalid_request_error", "request_too_large", KindInvalidRequest, "Too large.", false},
		{503, "server_error", "endpoint_not_running", KindServer, "The endpoint is not running: start it to serve calls.", false},
		{502, "server_error", "bad_gateway", KindServer, "The endpoint's model did not answer.", false},
		{409, "conflict", "", KindRefused, "", false},
	}
	for _, c := range cases {
		host := newFakeHost(t, map[string][]hostAnswer{"POST /api/v1/chat/completions": {openAIError(c.status, c.typ, c.code, c.message)}})
		_, err := host.client(t).Chat.Completions.Create(testContext(t), ChatCompletionCreateParams{Model: "x", Messages: hi()})
		var failure *Error
		if !errors.As(err, &failure) || failure.Kind != c.kind || failure.Status != c.status || failure.RequestID != "req-1" ||
			failure.OperationID != "ChatCompletions" {
			t.Fatalf("%d: %#v", c.status, err)
		}
		wantCode := c.code
		wantMessage := c.message
		if wantMessage == "" {
			wantMessage = "The endpoint answered 409."
		}
		if failure.Code != wantCode || failure.Message != wantMessage {
			t.Fatalf("%d: code %q message %q", c.status, failure.Code, failure.Message)
		}
		printed, _ := json.Marshal(failure)
		if contains(fmt.Sprintf("%v %+v %#v %s", err, err, err, printed), testKey) {
			t.Fatalf("%d: the key is in the error", c.status)
		}
		if len(host.allCalls()) != 1 {
			t.Fatalf("%d: tried again", c.status)
		}
	}
}

func TestClientRetriesAWholeCallOnARateLimitOrABusyEndpointWaitingRetryAfter(t *testing.T) {
	host := newFakeHost(t, map[string][]hostAnswer{"POST /api/v1/chat/completions": {
		openAIError(429, "rate_limit_error", "rate_limited", "Too many calls.", "Retry-After", "0.01"),
		openAIError(503, "server_error", "endpoint_busy", "The endpoint is loading its model.", "Retry-After", "0.01"),
		jsonReply(200, chatAnswer("Hello")),
	}})
	client, err := NewClient(testKey, WithBaseURL(host.server.URL+"/api/v1"))
	if err != nil {
		t.Fatal(err)
	}

	completion, err := client.Chat.Completions.Create(testContext(t), ChatCompletionCreateParams{Model: "m", Messages: hi()})

	if err != nil || completion.Choices[0].Message.Content != "Hello" || len(host.allCalls()) != 3 {
		t.Fatalf("completion %+v, err %v, calls %d", completion, err, len(host.allCalls()))
	}
}

func TestClientAnswersARateLimitWithRetryAfterOnceTheRetriesAreUsedUp(t *testing.T) {
	host := newFakeHost(t, map[string][]hostAnswer{"POST /api/v1/chat/completions": {
		openAIError(429, "rate_limit_error", "rate_limited", "Too many calls.", "Retry-After", "0.01")}})

	_, err := host.client(t, WithMaxRetries(1)).Chat.Completions.Create(testContext(t), ChatCompletionCreateParams{Model: "m", Messages: hi()})

	var failure *Error
	if !errors.As(err, &failure) || failure.Kind != KindRateLimit || failure.RetryAfter != 10*time.Millisecond ||
		failure.Code != "rate_limited" || len(host.allCalls()) != 2 {
		t.Fatalf("err %#v, calls %d", err, len(host.allCalls()))
	}
}

func TestClientNeverRetriesAStreamNorACompletionWhoseConnectionBroke(t *testing.T) {
	limited := newFakeHost(t, map[string][]hostAnswer{"POST /api/v1/chat/completions": {
		openAIError(429, "rate_limit_error", "rate_limited", "Too many calls.", "Retry-After", "0.01")}})
	_, err := limited.client(t).Chat.Completions.CreateStream(testContext(t), ChatCompletionCreateParams{Model: "m", Messages: hi()})
	var failure *Error
	if !errors.As(err, &failure) || failure.Kind != KindRateLimit || len(limited.allCalls()) != 1 {
		t.Fatalf("err %v, calls %d", err, len(limited.allCalls()))
	}

	broken := newFakeHost(t, map[string][]hostAnswer{"POST /api/v1/chat/completions": {dropReply()}})
	_, err = broken.client(t).Chat.Completions.Create(testContext(t), ChatCompletionCreateParams{Model: "m", Messages: hi()})
	if !errors.As(err, &failure) || failure.Kind != KindConnection || !failure.MayHaveApplied || len(broken.allCalls()) != 1 {
		t.Fatalf("err %#v, calls %d", err, len(broken.allCalls()))
	}
	if contains(err.Error(), broken.server.URL) {
		t.Fatalf("the error names the address: %v", err)
	}
}

func TestClientRetriesTheModelListOnA5xxAndALostConnection(t *testing.T) {
	host := newFakeHost(t, map[string][]hostAnswer{"GET /api/v1/models": {
		openAIError(500, "server_error", "internal_error", "The call could not be served.", "Retry-After", "0.01"),
		dropReply(),
		jsonReply(200, map[string]any{"object": "list", "data": []any{}}),
	}})

	models, err := host.client(t).Models.List(testContext(t))

	if err != nil || models.Object != "list" || len(models.Data) != 0 || len(host.allCalls()) != 3 {
		t.Fatalf("models %+v, err %v, calls %d", models, err, len(host.allCalls()))
	}
}

func TestClientTimesAnAttemptOutAndStopsAtTheCallersContext(t *testing.T) {
	slow := func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(5 * time.Second):
		}
	}
	host := newFakeHost(t, map[string][]hostAnswer{"POST /api/v1/chat/completions": {slow}})
	client := host.client(t, WithTimeout(30*time.Millisecond))

	_, err := client.Chat.Completions.Create(testContext(t), ChatCompletionCreateParams{Model: "m", Messages: hi()})
	var failure *Error
	if !errors.As(err, &failure) || failure.Kind != KindTimeout || !failure.MayHaveApplied || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err %#v", err)
	}
	_, err = client.Chat.Completions.CreateStream(testContext(t), ChatCompletionCreateParams{Model: "m", Messages: hi()})
	if !errors.As(err, &failure) || failure.Kind != KindTimeout {
		t.Fatalf("stream err %#v", err)
	}

	ctx, cancel := context.WithCancel(testContext(t))
	time.AfterFunc(20*time.Millisecond, cancel)
	_, err = host.client(t).Chat.Completions.Create(ctx, ChatCompletionCreateParams{Model: "m", Messages: hi()}, WithRequestTimeout(time.Minute))
	if !errors.As(err, &failure) || failure.Kind != KindCanceled || !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled err %#v", err)
	}
}

func TestClientGivesOtherOpenAIClientsTheirOptionsAndNeverPrintsTheKey(t *testing.T) {
	client, err := NewClient(testKey)
	if err != nil {
		t.Fatal(err)
	}
	options := client.OpenAIOptions()
	if options.BaseURL != DefaultBaseURL || options.APIKey != testKey {
		t.Fatalf("options %s", options)
	}
	printed, _ := json.Marshal(client)
	all := fmt.Sprintf("%v %+v %#v %s %v %#v %+v %v", client, client, client, printed, options, options, *client, client.Chat.Completions)
	if contains(all, testKey) {
		t.Fatalf("the key is printed: %s", all)
	}
	if string(printed) != `{"baseUrl":"https://inference.sigvard.ai/api/v1"}` {
		t.Fatalf("json %s", printed)
	}
}

func TestClientRefusesAPersonalAccessKeyAndAMissingKeyThroughItsMapper(t *testing.T) {
	for _, key := range []string{"sgvpat_abc_secret", ""} {
		_, err := NewClient(key)
		var failure *Error
		if !errors.As(err, &failure) || failure.Kind != KindInvalidRequest || contains(err.Error(), "abc_secret") {
			t.Fatalf("%q: %v", key, err)
		}
	}
	mapped := errors.New("mapped")
	if _, err := NewClient("sgvpat_x", WithErrorMapper(func(*Error) error { return mapped })); err != mapped {
		t.Fatalf("err %v", err)
	}
}

func TestClientSendsItsHeadersAndTheCallersButTheKeyAlwaysWins(t *testing.T) {
	host := newFakeHost(t, map[string][]hostAnswer{"GET /api/v1/models": {jsonReply(200, map[string]any{"object": "list", "data": []any{}})}})
	client := host.client(t, WithHeader("X-Trace", "a"), WithHeader("Authorization", "Bearer other"))

	if _, err := client.Models.List(testContext(t), WithRequestHeader("X-Call", "b"), WithRequestHeader("Authorization", "x")); err != nil {
		t.Fatal(err)
	}
	header := host.allCalls()[0].header
	if header.Get("X-Trace") != "a" || header.Get("X-Call") != "b" || header.Get("Authorization") != "Bearer "+testKey {
		t.Fatalf("headers %v", header)
	}
}
