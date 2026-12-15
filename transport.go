package sigvard

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

const (
	// maxBackoff is the longest wait a retry takes on a passing failure.
	maxBackoff = 8 * time.Second
	// maxRetryAfter caps the wait a 429's Retry-After asks for.
	maxRetryAfter = 60 * time.Second
)

var startsJSON = regexp.MustCompile(`^\s*[\[{]`)

// transport sends calls to the API: it builds the address, carries the access token, times each attempt, retries what
// may be retried, renews a refused token once, and turns every answer into its data or a typed error
// (5.3).
type transport struct {
	config transportConfig
}

// send makes the call and reads its answer into out (a pointer; nil to drop the answer). A file answer goes into an
// *io.ReadCloser, which the caller closes.
func (t *transport) send(ctx context.Context, request transportRequest, call requestConfig, out any) error {
	maxRetries := t.config.maxRetries
	if call.maxRetries != nil {
		maxRetries = *call.maxRetries
	}
	body, err := newBodySource(request.body, request.bodyKind)
	if err != nil {
		return &InvalidRequestError{&ErrorInfo{Message: err.Error(), OperationID: request.operationID, Cause: err}}
	}
	renewed := false
	for attempt := 0; ; attempt++ {
		if ctx.Err() != nil {
			return contextError(ctx, request.operationID, "The call")
		}
		token := request.bearer
		if request.auth == authAccessToken {
			token, err = t.config.session.token(ctx)
			if err != nil {
				return err
			}
		}
		response, cancel, err := t.attempt(ctx, request, call, body, token)
		if err != nil {
			var stopped *CanceledError
			var deadline *TimeoutError
			if errors.As(err, &stopped) || (errors.As(err, &deadline) && ctx.Err() != nil) {
				return err
			}
			if request.retry != retryOnce && attempt < maxRetries {
				if err := t.backoff(ctx, attempt, request, err.Error()); err != nil {
					return err
				}
				continue
			}
			return err
		}

		if response.StatusCode == http.StatusUnauthorized && request.auth == authAccessToken && !renewed && token != "" &&
			t.config.session.invalidate(token) {
			drain(response, cancel)
			renewed = true
			attempt--
			continue
		}
		if response.StatusCode >= 200 && response.StatusCode < 300 {
			return t.read(response, cancel, request, out)
		}

		refusal := t.refusal(response, request)
		cancel()
		retryable := response.StatusCode == http.StatusTooManyRequests ||
			(response.StatusCode >= 500 && request.retry != retryOnce)
		if retryable && attempt < maxRetries {
			if response.StatusCode == http.StatusTooManyRequests {
				wait := refusal.retryAfter
				if wait <= 0 {
					wait = time.Second
				}
				t.debug("rate limited, waiting", request, "seconds", wait.Seconds())
				if err := t.config.sleep(ctx, wait); err != nil {
					return contextError(ctx, request.operationID, "The call")
				}
			} else if err := t.backoff(ctx, attempt, request, fmt.Sprintf("HTTP %d", response.StatusCode)); err != nil {
				return err
			}
			continue
		}
		return errorFromAnswer(refusal)
	}
}

// url answers the address of a route: the base URL takes the place of the reference's /api.
func (t *transport) url(path string, query map[string]any) string {
	base := strings.TrimRight(t.config.baseURL, "/")
	relative := path
	if strings.HasPrefix(path, "/api/") {
		relative = path[4:]
	} else if path == "/api" {
		relative = ""
	}
	values := url.Values{}
	for name, value := range query {
		for _, text := range paramValues(value) {
			values.Add(name, text)
		}
	}
	if encoded := values.Encode(); encoded != "" {
		return base + relative + "?" + encoded
	}
	return base + relative
}

// attempt sends the call once. It answers the response and the function that ends the attempt (called once the
// answer is read), or the typed error of no answer.
func (t *transport) attempt(ctx context.Context, request transportRequest, call requestConfig, body *bodySource,
	token string) (*http.Response, context.CancelFunc, error) {
	timeout := t.config.timeout
	if call.timeout != nil {
		timeout = *call.timeout
	}
	attemptCtx, cancel := context.WithCancel(ctx)
	// The timeout bounds the wait for the answer's head, as TypeScript's does; reading a file answered is not timed.
	var timedOut atomic.Bool
	timer := time.AfterFunc(timeout, func() {
		timedOut.Store(true)
		cancel()
	})

	var reader io.Reader
	var length int64
	if body != nil {
		var err error
		if reader, length, err = body.open(); err != nil {
			timer.Stop()
			cancel()
			return nil, nil, &InvalidRequestError{&ErrorInfo{Message: "The body cannot be read again: " + err.Error(),
				OperationID: request.operationID, Cause: err}}
		}
	}
	httpRequest, err := http.NewRequestWithContext(attemptCtx, request.method, t.url(request.path, request.query), reader)
	if err != nil {
		timer.Stop()
		cancel()
		return nil, nil, &InvalidRequestError{&ErrorInfo{Message: "The request cannot be made: " + err.Error(),
			OperationID: request.operationID, Cause: err}}
	}
	if body != nil {
		httpRequest.ContentLength = length
		httpRequest.Header.Set("Content-Type", body.contentType)
	}
	httpRequest.Header.Set("Accept", "application/json")
	for name, value := range t.config.headers {
		httpRequest.Header.Set(name, value)
	}
	for name, value := range request.header {
		httpRequest.Header.Set(name, value)
	}
	for name, value := range call.headers {
		httpRequest.Header.Set(name, value)
	}
	if token != "" {
		httpRequest.Header.Set("Authorization", "Bearer "+token)
	}

	response, err := t.config.httpClient.Do(httpRequest)
	timer.Stop()
	if err == nil {
		return response, cancel, nil
	}
	cancel()
	if ctx.Err() != nil {
		return nil, nil, contextError(ctx, request.operationID, "The call")
	}
	mayHaveApplied := request.method != http.MethodGet
	if timedOut.Load() {
		return nil, nil, &TimeoutError{&ErrorInfo{Message: fmt.Sprintf("No answer within %s.", timeout),
			OperationID: request.operationID, MayHaveApplied: mayHaveApplied, Cause: err}}
	}
	return nil, nil, &ConnectionError{&ErrorInfo{Message: "The connection to the API failed.",
		OperationID: request.operationID, MayHaveApplied: mayHaveApplied, Cause: err}}
}

// read reads a successful answer into out: a file as it is, the envelope's data, raw JSON, or text.
func (t *transport) read(response *http.Response, cancel context.CancelFunc, request transportRequest, out any) error {
	if request.answer == AnswerFile {
		if target, ok := out.(*io.ReadCloser); ok && target != nil {
			*target = &cancelOnClose{ReadCloser: response.Body, cancel: cancel}
			return nil
		}
		drain(response, cancel)
		return nil
	}
	text, err := io.ReadAll(response.Body)
	response.Body.Close()
	cancel()
	if err != nil {
		return &ConnectionError{&ErrorInfo{Message: "The answer was cut off.", Status: response.StatusCode,
			OperationID: request.operationID, RequestID: requestIDOf(response), Cause: err}}
	}
	if response.StatusCode == http.StatusNoContent || len(bytes.TrimSpace(text)) == 0 {
		return nil
	}
	if !strings.Contains(response.Header.Get("Content-Type"), "json") && !startsJSON.Match(text) {
		if target, ok := out.(*string); ok && target != nil {
			*target = string(text)
		}
		return nil
	}
	if envelope, ok := readEnvelope(text); ok {
		if !envelope.IsSuccess {
			return errorFromAnswer(answerRefusal{status: response.StatusCode, resultCode: envelope.ResultCode,
				message: envelope.message(), operationID: request.operationID, requestID: requestIDOf(response)})
		}
		return t.decode(envelope.Data, out, response, request)
	}
	return t.decode(text, out, response, request)
}

func (t *transport) decode(data []byte, out any, response *http.Response, request transportRequest) error {
	if out == nil || len(data) == 0 {
		return nil
	}
	if err := json.Unmarshal(data, out); err != nil {
		return &ErrorInfo{Message: "The answer could not be read: " + err.Error(), Status: response.StatusCode,
			OperationID: request.operationID, RequestID: requestIDOf(response), Cause: err}
	}
	return nil
}

// refusal reads a failed answer: the envelope's code and sentence, or the message of a problem document.
func (t *transport) refusal(response *http.Response, request transportRequest) answerRefusal {
	refusal := answerRefusal{status: response.StatusCode, operationID: request.operationID,
		requestID: requestIDOf(response)}
	text, _ := io.ReadAll(response.Body)
	response.Body.Close()
	if envelope, ok := readEnvelope(text); ok {
		refusal.resultCode = envelope.ResultCode
		refusal.message = envelope.message()
	} else {
		var record map[string]any
		if json.Unmarshal(text, &record) == nil {
			for _, name := range []string{"message", "title", "detail"} {
				if value, ok := record[name].(string); ok {
					refusal.message = value
					break
				}
				if record[name] != nil {
					break
				}
			}
		}
	}
	if seconds, err := strconv.ParseFloat(strings.TrimSpace(response.Header.Get("Retry-After")), 64); err == nil &&
		seconds > 0 && !math.IsInf(seconds, 0) {
		refusal.retryAfter = min(time.Duration(seconds*float64(time.Second)), maxRetryAfter)
	}
	return refusal
}

// backoff waits before a retry: exponential from 0.5 s to 8 s, the second half of each step at random.
func (t *transport) backoff(ctx context.Context, attempt int, request transportRequest, reason string) error {
	base := min(maxBackoff, time.Duration(500*math.Pow(2, float64(attempt)))*time.Millisecond)
	wait := time.Duration(math.Round(float64(base)/2/float64(time.Millisecond)+t.config.random()*float64(base)/2/float64(time.Millisecond))) * time.Millisecond
	t.debug("retrying", request, "attempt", attempt+1, "waitMs", wait.Milliseconds(), "reason", reason)
	if err := t.config.sleep(ctx, wait); err != nil {
		return contextError(ctx, request.operationID, "The call")
	}
	return nil
}

func (t *transport) debug(message string, request transportRequest, args ...any) {
	if t.config.logger != nil {
		t.config.logger.Debug(message, append([]any{"operationId", request.operationID}, args...)...)
	}
}

// drain closes an answer that is not read and ends its attempt.
func drain(response *http.Response, cancel context.CancelFunc) {
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 1<<16))
	response.Body.Close()
	cancel()
}

func requestIDOf(response *http.Response) string {
	if id := response.Header.Get("Request-Id"); id != "" {
		return id
	}
	return response.Header.Get("X-Request-Id")
}
