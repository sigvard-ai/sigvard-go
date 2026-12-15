package inference

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// maxBackoff is the longest pause a retry takes.
const maxBackoff = 8 * time.Second

// maxRetryAfter is the longest Retry-After honoured.
const maxRetryAfter = 60 * time.Second

// errAttemptTimeout is why an attempt's context ends when its time is up.
var errAttemptTimeout = errors.New("inference: the attempt's time is up")

// transport sends calls to an endpoint on the inference host with its key: it times each attempt,
// retries only what may be repeated, reads the OpenAI error shape into errors and reads streams as server-sent events.
// The key is sent only as the bearer of these calls, never logged or put in an error.
type transport struct {
	key    endpointKey
	config config
}

// json sends a call answered as a whole JSON body into out (a pointer).
func (t *transport) json(ctx context.Context, req request, retry retryMode, opts []RequestOption, out any) error {
	call := newRequestConfig(opts)
	maxRetries := t.config.maxRetries
	if call.maxRetries != nil {
		maxRetries = *call.maxRetries
	}
	if retry == retryNever {
		maxRetries = 0
	}
	for attempt := 0; ; attempt++ {
		status, body, header, failure := t.exchange(ctx, req, call)
		if failure != nil {
			lost := failure.Kind == KindConnection || failure.Kind == KindTimeout
			if retry == retryRead && lost && ctx.Err() == nil && attempt < maxRetries {
				if err := t.pause(ctx, req, t.backoff(attempt), attempt, "connection"); err != nil {
					return t.fail(err)
				}
				continue
			}
			return t.fail(failure)
		}
		if status >= 200 && status < 300 {
			if len(bytes.TrimSpace(body)) == 0 || out == nil {
				return nil
			}
			if err := json.Unmarshal(body, out); err != nil {
				return t.fail(&Error{Kind: KindServer, Message: "The endpoint answered something that is not JSON.",
					Status: status, OperationID: req.operationID, RequestID: requestIDOf(header), Cause: err})
			}
			return nil
		}
		retryAfter := retryAfterOf(header)
		refused := errorFromAnswer(status, body, retryAfter, requestIDOf(header), req.operationID)
		if wait, ok := t.retryPause(status, retryAfter, retry, attempt); ok && attempt < maxRetries {
			if err := t.pause(ctx, req, wait, attempt, strconv.Itoa(status)); err != nil {
				return t.fail(err)
			}
			continue
		}
		return t.fail(refused)
	}
}

// exchange sends one attempt and reads its whole answer within the attempt's time.
func (t *transport) exchange(ctx context.Context, req request, call requestConfig) (int, []byte, http.Header, *Error) {
	timeout := t.timeoutOf(call)
	attemptCtx, cancel := context.WithTimeoutCause(ctx, timeout, errAttemptTimeout)
	defer cancel()
	response, failure := t.send(ctx, attemptCtx, req, call, "application/json", timeout)
	if failure != nil {
		return 0, nil, nil, failure
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return 0, nil, nil, t.lost(ctx, attemptCtx, req, timeout, err)
	}
	return response.StatusCode, body, response.Header, nil
}

// stream sends a streamed call and answers once the stream has started; it is never retried. The attempt's time
// covers only the start: the stream is read afterwards until it ends, the caller's context ends or it is closed.
func stream[T any](ctx context.Context, t *transport, req request, opts []RequestOption) (*Stream[T], error) {
	call := newRequestConfig(opts)
	timeout := t.timeoutOf(call)
	streamCtx, cancel := context.WithCancelCause(ctx)
	timer := time.AfterFunc(timeout, func() { cancel(errAttemptTimeout) })
	response, failure := t.send(ctx, streamCtx, req, call, "text/event-stream", timeout)
	started := timer.Stop()
	if failure != nil {
		cancel(nil)
		return nil, t.fail(failure)
	}
	requestID := requestIDOf(response.Header)
	if !started {
		response.Body.Close()
		cancel(nil)
		return nil, t.fail(&Error{Kind: KindTimeout, Message: "The stream did not start within " + timeout.String() + ".",
			OperationID: req.operationID, RequestID: requestID, MayHaveApplied: true, Cause: context.DeadlineExceeded})
	}
	if response.StatusCode < 200 || response.StatusCode > 299 {
		defer cancel(nil)
		defer response.Body.Close()
		body, _ := io.ReadAll(response.Body)
		return nil, t.fail(errorFromAnswer(response.StatusCode, body, retryAfterOf(response.Header), requestID, req.operationID))
	}
	return newStream[T](ctx, streamCtx, cancel, response.Body, req.operationID, requestID, t.fail), nil
}

// send makes one HTTP attempt under attemptCtx (derived from the caller's ctx).
func (t *transport) send(ctx, attemptCtx context.Context, req request, call requestConfig, accept string, timeout time.Duration) (*http.Response, *Error) {
	if ctx.Err() != nil {
		return nil, contextFailure(ctx, req.operationID, "The call")
	}
	var body io.Reader
	if req.body != nil {
		data, err := json.Marshal(req.body)
		if err != nil {
			return nil, &Error{Kind: KindInvalidRequest, Message: "The call's body cannot be written as JSON.",
				OperationID: req.operationID, Cause: err}
		}
		body = bytes.NewReader(data)
	}
	httpRequest, err := http.NewRequestWithContext(attemptCtx, req.method, strings.TrimRight(t.config.baseURL, "/")+req.path, body)
	if err != nil {
		return nil, &Error{Kind: KindInvalidRequest, Message: "The inference host's address is not valid.",
			OperationID: req.operationID, Cause: err}
	}
	httpRequest.Header.Set("Accept", accept)
	for name, value := range t.config.headers {
		httpRequest.Header.Set(name, value)
	}
	for name, value := range call.headers {
		httpRequest.Header.Set(name, value)
	}
	httpRequest.Header.Set("Authorization", "Bearer "+string(t.key))
	if req.body != nil {
		httpRequest.Header.Set("Content-Type", "application/json")
	}
	response, err := t.config.httpClient.Do(httpRequest)
	if err != nil {
		return nil, t.lost(ctx, attemptCtx, req, timeout, err)
	}
	return response, nil
}

// lost answers the error of an attempt that got no (whole) answer: the caller's context, the attempt's time, or the
// connection. The cause is the context's error, never the transport's (whose text names the address).
func (t *transport) lost(ctx, attemptCtx context.Context, req request, timeout time.Duration, err error) *Error {
	if ctx.Err() != nil {
		return contextFailure(ctx, req.operationID, "The call")
	}
	mayHaveApplied := req.method != http.MethodGet
	if errors.Is(context.Cause(attemptCtx), errAttemptTimeout) {
		return &Error{Kind: KindTimeout, Message: "No answer within " + timeout.String() + ".", OperationID: req.operationID,
			MayHaveApplied: mayHaveApplied, Cause: context.DeadlineExceeded}
	}
	return &Error{Kind: KindConnection, Message: "The connection to the endpoint failed.", OperationID: req.operationID,
		MayHaveApplied: mayHaveApplied, Cause: unwrapURLError(err)}
}

// retryPause is how long to wait before trying again; false when the answer is not retried.
func (t *transport) retryPause(status int, retryAfter time.Duration, retry retryMode, attempt int) (time.Duration, bool) {
	if retry == retryNever {
		return 0, false
	}
	switch {
	case status == http.StatusTooManyRequests:
		if retryAfter > 0 {
			return retryAfter, true
		}
		return time.Second, true
	case status == http.StatusServiceUnavailable && retryAfter > 0:
		return retryAfter, true
	case retry == retryRead && status >= 500:
		if retryAfter > 0 {
			return retryAfter, true
		}
		return t.backoff(attempt), true
	}
	return 0, false
}

func (t *transport) backoff(attempt int) time.Duration {
	base := min(maxBackoff, time.Duration(float64(500*time.Millisecond)*math.Pow(2, float64(attempt))))
	return base/2 + time.Duration(t.config.random()*float64(base/2))
}

func (t *transport) pause(ctx context.Context, req request, wait time.Duration, attempt int, reason string) *Error {
	if t.config.logger != nil {
		t.config.logger.Debug("retrying", "operationId", req.operationID, "attempt", attempt+1,
			"waitMs", wait.Milliseconds(), "reason", reason)
	}
	if err := t.config.sleep(ctx, wait); err != nil {
		return contextFailure(ctx, req.operationID, "The call")
	}
	return nil
}

func (t *transport) timeoutOf(call requestConfig) time.Duration {
	if call.timeout != nil {
		return *call.timeout
	}
	return t.config.timeout
}

// fail answers the error the client answers for a failure: the mapper's, or the *Error itself.
func (t *transport) fail(failure *Error) error {
	if failure == nil {
		return nil
	}
	if t.config.errorMapper != nil {
		return t.config.errorMapper(failure)
	}
	return failure
}

// contextFailure answers the error of a caller's context that ended: KindTimeout at its deadline, KindCanceled
// otherwise.
func contextFailure(ctx context.Context, operationID, what string) *Error {
	cause := ctx.Err()
	if errors.Is(cause, context.DeadlineExceeded) {
		return &Error{Kind: KindTimeout, Message: what + " reached the context's deadline.", OperationID: operationID, Cause: cause}
	}
	return &Error{Kind: KindCanceled, Message: what + " was cancelled.", OperationID: operationID, Cause: cause}
}

// retryAfterOf reads Retry-After in seconds (fractions allowed), capped at a minute; 0 when absent or not a number.
func retryAfterOf(header http.Header) time.Duration {
	seconds, err := strconv.ParseFloat(strings.TrimSpace(header.Get("Retry-After")), 64)
	if err != nil || seconds <= 0 || math.IsInf(seconds, 0) || math.IsNaN(seconds) {
		return 0
	}
	return min(maxRetryAfter, time.Duration(seconds*float64(time.Second)))
}

func requestIDOf(header http.Header) string {
	if id := header.Get("X-Sigvard-Request"); id != "" {
		return id
	}
	return header.Get("X-Request-Id")
}

// unwrapURLError drops the *url.Error around a transport failure: its text names the address and the method, the
// failure underneath says what happened.
func unwrapURLError(err error) error {
	if inner := errors.Unwrap(err); inner != nil {
		return inner
	}
	return err
}
