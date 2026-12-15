package sigvard

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/sigvard-ai/sigvard-go/internal/websocket"
)

var (
	// liveLimitClose is the hubs' close message when the organization's key connections are all taken.
	liveLimitClose = regexp.MustCompile(`(?i)live connections by API key`)
	// topicRefused is a hub's refusal of a topic the key may not read.
	topicRefused = regexp.MustCompile(`Not allowed to subscribe to '[^']*'\.`)
)

// hubConnection is one connection to one hub over the SignalR JSON protocol:
// negotiate with the access token in the Authorization header, open the WebSocket with it as access_token (as the
// SignalR clients send it), the JSON handshake, Subscribe and Unsubscribe invocations awaited to their completion, the
// event(topic, payload) callback, pings both ways and the close message.
//
// It opens on the first subscription and closes with the last. When the hub closes it (at the access token's end, at
// most every 60 minutes) or the network drops it, it reconnects with a fresh token, waiting 1 s, then twice as long
// each time up to 30 s, and subscribes again to every topic it holds. The organization's connection limit and a key
// that can no longer get a token end it for good, with *LiveConnectionLimitError and *AuthenticationError.
type hubConnection struct {
	config hubConnectionConfig
	// ctx ends with close(): it stops a negotiate, a dial or a backoff in flight.
	ctx    context.Context
	cancel context.CancelFunc

	mu      sync.Mutex
	topics  map[string]*heldTopic
	pending map[string]chan invocationResult
	conn    *websocket.Conn
	open    bool
	closed  bool
	running bool
	runDone chan struct{}
	wake    chan struct{}
	nextID  int
}

func newHubConnection(config hubConnectionConfig) *hubConnection {
	config.timings = config.timings.withDefaults()
	if config.httpClient == nil {
		config.httpClient = &http.Client{}
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &hubConnection{config: config, ctx: ctx, cancel: cancel, topics: map[string]*heldTopic{},
		pending: map[string]chan invocationResult{}, wake: make(chan struct{}, 1)}
}

// connected reports whether the connection is open now.
func (h *hubConnection) connected() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.open
}

// heldTopics answers the topics held, as sent to the hub.
func (h *hubConnection) heldTopics() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	topics := make([]string, 0, len(h.topics))
	for topic := range h.topics {
		topics = append(topics, topic)
	}
	return topics
}

// subscribe adds listener to topic, opening the connection when it is the first, and waits until the hub confirmed the
// subscription; it answers how to leave it. It answers a *PermissionDeniedError when the hub refuses the topic, the
// channel's final error when it cannot connect for good, and the context's error when ctx ends first.
func (h *hubConnection) subscribe(ctx context.Context, topic string, listener *hubListener) (func() error, error) {
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return nil, liveClosedError()
	}
	held := h.topics[topic]
	if held == nil {
		held = newHeldTopic()
		h.topics[topic] = held
		if h.open {
			go h.subscribeOnHub(topic, false)
		} else {
			h.ensureRunning()
		}
	}
	held.listeners[listener] = struct{}{}
	h.mu.Unlock()

	select {
	case <-held.confirm:
	case <-ctx.Done():
		h.unsubscribe(topic, listener)
		return nil, contextError(ctx, "", "Subscribing to "+topic)
	}
	if held.err != nil {
		h.mu.Lock()
		delete(held.listeners, listener)
		h.mu.Unlock()
		return nil, held.err
	}
	var once sync.Once
	return func() error {
		once.Do(func() { h.unsubscribe(topic, listener) })
		return nil
	}, nil
}

// close closes the connection for good: every subscription ends, and no reconnect follows.
func (h *hubConnection) close() {
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return
	}
	h.closed = true
	var listeners []*hubListener
	for topic, held := range h.topics {
		held.settle(liveClosedError())
		for listener := range held.listeners {
			listeners = append(listeners, listener)
		}
		delete(h.topics, topic)
	}
	h.dropSocketLocked()
	done := h.runDone
	h.mu.Unlock()
	h.cancel()
	for _, listener := range listeners {
		if listener.ended != nil {
			listener.ended()
		}
	}
	if done != nil {
		timer := time.NewTimer(h.config.timings.connectTimeout)
		select {
		case <-done:
		case <-timer.C:
		}
		timer.Stop()
	}
}

func (h *hubConnection) unsubscribe(topic string, listener *hubListener) {
	h.mu.Lock()
	held := h.topics[topic]
	if held == nil {
		h.mu.Unlock()
		return
	}
	if _, ok := held.listeners[listener]; !ok {
		h.mu.Unlock()
		return
	}
	delete(held.listeners, listener)
	if len(held.listeners) > 0 {
		h.mu.Unlock()
		return
	}
	delete(h.topics, topic)
	held.settle(&CanceledError{&ErrorInfo{Message: "The subscription was closed.", Cause: context.Canceled}})
	open := h.open
	h.mu.Unlock()

	if open {
		ctx, cancel := context.WithTimeout(h.ctx, h.config.timings.connectTimeout)
		_, err := h.invoke(ctx, "Unsubscribe", topic)
		cancel()
		if err != nil {
			h.debug("live unsubscribe failed", "topic", topic, "error", err.Error())
		}
		// Leaving the organization's events leaves the organization's topics they bundle: hold again those still wanted.
		if strings.HasSuffix(topic, ":events") {
			h.mu.Lock()
			for other := range h.topics {
				if strings.HasPrefix(other, "org:") && h.open {
					go h.subscribeOnHub(other, true)
				}
			}
			h.mu.Unlock()
		}
	}
	h.mu.Lock()
	if len(h.topics) == 0 {
		h.dropSocketLocked()
	}
	h.mu.Unlock()
}

// ensureRunning starts the connection loop, or wakes it from a backoff; h.mu is held.
func (h *hubConnection) ensureRunning() {
	if h.running {
		h.wakeLocked()
		return
	}
	h.running = true
	h.runDone = make(chan struct{})
	go h.run(h.runDone)
}

func (h *hubConnection) wakeLocked() {
	select {
	case h.wake <- struct{}{}:
	default:
	}
}

// run connects, serves the connection until it ends, and reconnects while topics are held.
func (h *hubConnection) run(done chan struct{}) {
	defer close(done)
	timings := h.config.timings
	delay := timings.backoffFirst
	reconnect := false
	for {
		if !h.wanted() {
			return
		}
		select {
		case <-h.wake:
		default:
		}
		opened, final, reason := h.connectAndServe(reconnect)
		if final != nil {
			// Every subscription ends with it; one made afterwards starts afresh.
			h.fail(final)
			delay, reconnect = timings.backoffFirst, false
			continue
		}
		if opened {
			reconnect = true
			delay = timings.backoffFirst
		}
		if !h.wanted() {
			return
		}
		h.debug("live connection lost, reconnecting", "delay", delay.String(), "reason", reason)
		timer := time.NewTimer(delay)
		select {
		case <-timer.C:
		case <-h.wake:
		case <-h.ctx.Done():
		}
		timer.Stop()
		delay = min(timings.backoffMax, delay*2)
	}
}

// wanted reports whether the loop goes on: the connection is not closed and holds topics. When it does not, the loop
// is marked stopped under the same lock, so a subscription made next starts a new one.
func (h *hubConnection) wanted() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed || len(h.topics) == 0 {
		h.running = false
		return false
	}
	return true
}

// connectAndServe makes one connection: negotiate, open, handshake, subscribe the held topics, then read until it
// ends. It answers whether the handshake was made, the final error that ends the channel (nil to reconnect) and why
// it ended.
func (h *hubConnection) connectAndServe(reconnect bool) (bool, error, string) {
	timings := h.config.timings
	token, connectionToken, err := h.negotiate()
	if err != nil {
		if liveErrorIsFinal(err) {
			return false, err, err.Error()
		}
		return false, nil, err.Error()
	}
	if !h.stillWanted() {
		return false, nil, ""
	}
	address, err := socketURL(h.config.url, connectionToken, token)
	if err != nil {
		return false, err, err.Error()
	}
	dialCtx, cancel := context.WithTimeout(h.ctx, timings.connectTimeout)
	conn, err := websocket.Dial(dialCtx, address, h.dialOptions())
	cancel()
	if err != nil {
		return false, nil, "The hub's socket could not be opened."
	}
	h.mu.Lock()
	if h.closed || len(h.topics) == 0 {
		h.mu.Unlock()
		_ = conn.CloseNow()
		return false, nil, ""
	}
	h.conn = conn
	h.mu.Unlock()

	// The handshake: the protocol's name and version, then the hub's empty answer or its error.
	var buffer []byte
	var rest []hubMessage
	handshaken := false
	handshakeErr := ""
	if err := conn.WriteMessage(websocket.TextMessage, writeHubFrame(map[string]any{"protocol": "json", "version": 1})); err == nil {
		_ = conn.SetReadDeadline(time.Now().Add(timings.connectTimeout))
		for !handshaken {
			_, data, err := conn.ReadMessage()
			if err != nil {
				break
			}
			var messages []hubMessage
			messages, buffer = readHubFrames(append(buffer, data...))
			if len(messages) > 0 {
				handshaken = true
				handshakeErr = messages[0].Error
				rest = messages[1:]
			}
		}
	}
	if !handshaken || handshakeErr != "" {
		h.mu.Lock()
		if h.conn == conn {
			h.conn = nil
		}
		h.mu.Unlock()
		_ = conn.CloseNow()
		if handshakeErr != "" {
			refused := &ConnectionError{&ErrorInfo{Message: "The hub refused the handshake: " + handshakeErr}}
			return false, refused, refused.Message
		}
		return false, nil, "The hub did not answer the handshake in time."
	}

	h.mu.Lock()
	if h.closed || h.conn != conn {
		h.mu.Unlock()
		_ = conn.CloseNow()
		return true, nil, ""
	}
	h.open = true
	topics := make([]string, 0, len(h.topics))
	for topic := range h.topics {
		topics = append(topics, topic)
	}
	h.mu.Unlock()

	stopPings := make(chan struct{})
	go h.ping(conn, stopPings)
	for _, topic := range topics {
		go h.subscribeOnHub(topic, reconnect)
	}

	var closeMessage *hubMessage
	reason := ""
	for _, message := range rest {
		if closing := h.dispatch(message); closing != nil {
			closeMessage = closing
			break
		}
	}
	for closeMessage == nil {
		_ = conn.SetReadDeadline(time.Now().Add(timings.serverTimeout))
		_, data, err := conn.ReadMessage()
		if err != nil {
			var timeout net.Error
			switch {
			case errors.As(err, &timeout) && timeout.Timeout():
				h.debug("live connection silent past its timeout")
				reason = "The hub was silent past its timeout."
			case errors.Is(err, io.EOF):
				reason = "The hub closed the socket."
			default:
				reason = "The socket closed: " + err.Error()
			}
			break
		}
		var messages []hubMessage
		messages, buffer = readHubFrames(append(buffer, data...))
		for _, message := range messages {
			if closing := h.dispatch(message); closing != nil {
				closeMessage = closing
				break
			}
		}
	}
	close(stopPings)
	h.mu.Lock()
	if h.conn == conn {
		h.conn = nil
		h.open = false
	}
	h.mu.Unlock()
	h.rejectPending(&ConnectionError{&ErrorInfo{Message: "The live connection was lost."}})
	_ = conn.Close(websocket.CloseNormal, "")
	if closeMessage != nil {
		if liveLimitClose.MatchString(closeMessage.Error) {
			return true, &LiveConnectionLimitError{&ErrorInfo{Message: hubSentence(closeMessage.Error)}}, ""
		}
		reason = "The hub closed the connection."
		if closeMessage.Error != "" {
			reason = closeMessage.Error
		}
	}
	return true, nil, reason
}

// stillWanted reports whether a connection is still wanted, without stopping the loop.
func (h *hubConnection) stillWanted() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return !h.closed && len(h.topics) > 0
}

// negotiate gets a token and the connection's token; a refused token is renewed once.
func (h *hubConnection) negotiate() (string, string, error) {
	for renewed := false; ; renewed = true {
		ctx, cancel := context.WithTimeout(h.ctx, h.config.timings.connectTimeout)
		token, connectionToken, retry, err := h.negotiateOnce(ctx, renewed)
		cancel()
		if retry {
			continue
		}
		return token, connectionToken, err
	}
}

func (h *hubConnection) negotiateOnce(ctx context.Context, renewed bool) (string, string, bool, error) {
	token, err := h.config.token(ctx)
	if err != nil {
		return "", "", false, liveTokenError(err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, h.config.url+"/negotiate?negotiateVersion=1", nil)
	if err != nil {
		return "", "", false, &InvalidRequestError{&ErrorInfo{Message: "The hub's address is not a URL.", Cause: err}}
	}
	for name, value := range h.config.headers {
		request.Header.Set(name, value)
	}
	request.Header.Set("Authorization", "Bearer "+token)
	response, err := h.config.httpClient.Do(request)
	if err != nil {
		return "", "", false, &ConnectionError{&ErrorInfo{Message: "The hub could not be reached.", Cause: err}}
	}
	body, _ := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	_ = response.Body.Close()
	switch {
	case response.StatusCode == http.StatusUnauthorized:
		if !renewed && h.config.invalidate(token) {
			return "", "", true, nil
		}
		return "", "", false, &AuthenticationError{&ErrorInfo{Status: http.StatusUnauthorized,
			Message: "The hub refused the access token, and no fresh one could be had."}}
	case response.StatusCode == http.StatusForbidden:
		return "", "", false, &PermissionDeniedError{ErrorInfo: &ErrorInfo{Status: http.StatusForbidden,
			Message: "The key may not connect to this hub."}}
	case response.StatusCode < 200 || response.StatusCode > 299:
		return "", "", false, &ConnectionError{&ErrorInfo{Status: response.StatusCode,
			Message: "The hub's negotiate answered HTTP " + strconv.Itoa(response.StatusCode) + "."}}
	}
	var answer struct {
		ConnectionToken     string `json:"connectionToken"`
		ConnectionID        string `json:"connectionId"`
		Error               string `json:"error"`
		AvailableTransports []struct {
			Transport string `json:"transport"`
		} `json:"availableTransports"`
	}
	if err := json.Unmarshal(body, &answer); err != nil {
		return "", "", false, &ConnectionError{&ErrorInfo{Message: "The hub's negotiate answer was not JSON.", Cause: err}}
	}
	if answer.Error != "" {
		return "", "", false, &ConnectionError{&ErrorInfo{Message: "The hub refused the connection: " + answer.Error}}
	}
	if answer.AvailableTransports != nil {
		webSockets := false
		for _, transport := range answer.AvailableTransports {
			webSockets = webSockets || transport.Transport == "WebSockets"
		}
		if !webSockets {
			return "", "", false, &RefusedError{&ErrorInfo{Message: "The hub offers no WebSocket transport."}}
		}
	}
	connectionToken := answer.ConnectionToken
	if connectionToken == "" {
		connectionToken = answer.ConnectionID
	}
	return token, connectionToken, false, nil
}

// dialOptions answers the socket's settings: the client's headers, and the TLS settings and dialer of its HTTP
// client's transport when it has them.
func (h *hubConnection) dialOptions() *websocket.DialOptions {
	header := http.Header{}
	for name, value := range h.config.headers {
		header.Set(name, value)
	}
	opts := &websocket.DialOptions{Header: header}
	if transport, ok := h.config.httpClient.Transport.(*http.Transport); ok {
		opts.TLSConfig = transport.TLSClientConfig
		opts.NetDialContext = transport.DialContext
	}
	return opts
}

// ping sends the protocol's ping every keep-alive until stop closes.
func (h *hubConnection) ping(conn *websocket.Conn, stop chan struct{}) {
	ticker := time.NewTicker(h.config.timings.keepAlive)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			_ = conn.WriteMessage(websocket.TextMessage, writeHubFrame(map[string]int{"type": 6}))
		}
	}
}

// dispatch handles one message; it answers the close message when the hub sent one.
func (h *hubConnection) dispatch(message hubMessage) *hubMessage {
	switch message.Type {
	case 1:
		if !strings.EqualFold(message.Target, "event") || len(message.Arguments) < 1 {
			return nil
		}
		var topic string
		if json.Unmarshal(message.Arguments[0], &topic) != nil {
			return nil
		}
		var payload json.RawMessage
		if len(message.Arguments) > 1 {
			payload = message.Arguments[1]
		}
		h.mu.Lock()
		told := map[*hubListener]struct{}{}
		var listeners []*hubListener
		add := func(listener *hubListener) {
			if _, ok := told[listener]; !ok {
				told[listener] = struct{}{}
				listeners = append(listeners, listener)
			}
		}
		if held := h.topics[topic]; held != nil {
			for listener := range held.listeners {
				add(listener)
			}
		}
		for _, held := range h.topics {
			for listener := range held.listeners {
				if listener.all {
					add(listener)
				}
			}
		}
		h.mu.Unlock()
		for _, listener := range listeners {
			h.tell(topic, func() { listener.frame(payload, topic) })
		}
	case 3:
		h.mu.Lock()
		call := h.pending[message.InvocationID]
		delete(h.pending, message.InvocationID)
		h.mu.Unlock()
		if call == nil {
			return nil
		}
		if message.Error != "" {
			call <- invocationResult{err: invocationError(message.Error)}
		} else {
			call <- invocationResult{result: message.Result}
		}
	case 7:
		closing := message
		return &closing
	}
	return nil
}

// tell calls a listener; a listener that panics is logged, and the connection goes on.
func (h *hubConnection) tell(topic string, call func()) {
	defer func() {
		if failure := recover(); failure != nil {
			if h.config.logger != nil {
				h.config.logger.Warn("a live listener failed", "topic", topic, "panic", failure)
			}
		}
	}()
	call()
}

// subscribeOnHub subscribes a held topic on the open connection; it settles the topic's confirmation, or tells its
// listeners it was refused.
func (h *hubConnection) subscribeOnHub(topic string, reconnected bool) {
	_, err := h.invoke(h.ctx, "Subscribe", topic)
	h.mu.Lock()
	held := h.topics[topic]
	if held == nil {
		h.mu.Unlock()
		return
	}
	if err == nil {
		held.confirmed = true
		held.settle(nil)
		var listeners []*hubListener
		if reconnected {
			for listener := range held.listeners {
				listeners = append(listeners, listener)
			}
		}
		h.mu.Unlock()
		for _, listener := range listeners {
			if listener.reconnected != nil {
				h.tell(topic, listener.reconnected)
			}
		}
		return
	}
	// A lost connection leaves the topic held: the next connection subscribes it again.
	var lost *ConnectionError
	var canceled *CanceledError
	if errors.As(err, &lost) || errors.As(err, &canceled) {
		h.mu.Unlock()
		return
	}
	delete(h.topics, topic)
	held.settle(err)
	var listeners []*hubListener
	if held.confirmed {
		for listener := range held.listeners {
			listeners = append(listeners, listener)
		}
	}
	if len(h.topics) == 0 {
		h.dropSocketLocked()
	}
	h.mu.Unlock()
	for _, listener := range listeners {
		if listener.fail != nil {
			h.tell(topic, func() { listener.fail(err) })
		}
	}
}

// invoke calls a hub method and waits for its completion.
func (h *hubConnection) invoke(ctx context.Context, target string, args ...any) (json.RawMessage, error) {
	h.mu.Lock()
	conn := h.conn
	if !h.open || conn == nil {
		h.mu.Unlock()
		return nil, &ConnectionError{&ErrorInfo{Message: "The live connection is not open."}}
	}
	h.nextID++
	id := strconv.Itoa(h.nextID)
	call := make(chan invocationResult, 1)
	h.pending[id] = call
	h.mu.Unlock()
	message := map[string]any{"type": 1, "invocationId": id, "target": target, "arguments": args}
	if err := conn.WriteMessage(websocket.TextMessage, writeHubFrame(message)); err != nil {
		h.mu.Lock()
		delete(h.pending, id)
		h.mu.Unlock()
		return nil, &ConnectionError{&ErrorInfo{Message: "The live connection is not open.", Cause: err}}
	}
	select {
	case result := <-call:
		return result.result, result.err
	case <-ctx.Done():
		h.mu.Lock()
		delete(h.pending, id)
		h.mu.Unlock()
		return nil, contextError(ctx, "", "The hub's "+target)
	}
}

// fail ends every subscription with a final error; the next subscription starts afresh.
func (h *hubConnection) fail(err error) {
	if h.config.logger != nil {
		h.config.logger.Warn("the live channel ended", "error", err.Error())
	}
	h.mu.Lock()
	var listeners []*hubListener
	for topic, held := range h.topics {
		held.settle(err)
		if held.confirmed {
			for listener := range held.listeners {
				listeners = append(listeners, listener)
			}
		}
		delete(h.topics, topic)
	}
	h.mu.Unlock()
	for _, listener := range listeners {
		if listener.fail != nil {
			h.tell("", func() { listener.fail(err) })
		}
	}
}

// dropSocketLocked sends the close message and closes the socket, and wakes the loop so it sees there is nothing left
// to hold; h.mu is held.
func (h *hubConnection) dropSocketLocked() {
	h.wakeLocked()
	conn := h.conn
	if conn == nil {
		return
	}
	open := h.open
	go func() {
		if open {
			_ = conn.WriteMessage(websocket.TextMessage, writeHubFrame(map[string]int{"type": 7}))
		}
		_ = conn.Close(websocket.CloseNormal, "")
	}()
}

func (h *hubConnection) rejectPending(err error) {
	h.mu.Lock()
	calls := h.pending
	h.pending = map[string]chan invocationResult{}
	h.mu.Unlock()
	for _, call := range calls {
		call <- invocationResult{err: err}
	}
}

func (h *hubConnection) debug(message string, args ...any) {
	if h.config.logger != nil {
		h.config.logger.Debug(message, args...)
	}
}

// socketURL answers the socket's address: the hub's with ws or wss, the connection's id and the access token.
func socketURL(hub, connectionToken, token string) (string, error) {
	address, err := url.Parse(hub)
	if err != nil {
		return "", &InvalidRequestError{&ErrorInfo{Message: "The hub's address is not a URL.", Cause: err}}
	}
	switch address.Scheme {
	case "https":
		address.Scheme = "wss"
	case "http":
		address.Scheme = "ws"
	}
	query := address.Query()
	if connectionToken != "" {
		query.Set("id", connectionToken)
	}
	query.Set("access_token", token)
	address.RawQuery = query.Encode()
	return address.String(), nil
}

// liveErrorIsFinal reports whether an error ends the channel rather than calling for a reconnect: anything but a
// passing failure (a lost or unreachable connection, a timeout, a rate limit, a server's failure, a cancellation).
func liveErrorIsFinal(err error) bool {
	var connection *ConnectionError
	var timeout *TimeoutError
	var rate *RateLimitError
	var server *ServerError
	var canceled *CanceledError
	return !(errors.As(err, &connection) || errors.As(err, &timeout) || errors.As(err, &rate) ||
		errors.As(err, &server) || errors.As(err, &canceled))
}

// liveTokenError answers why no token could be had: a passing failure as it is (the channel reconnects), anything
// else as an *AuthenticationError that ends it.
func liveTokenError(err error) error {
	var authentication *AuthenticationError
	if errors.As(err, &authentication) || !liveErrorIsFinal(err) {
		return err
	}
	return &AuthenticationError{&ErrorInfo{Message: "No access token could be had for the live channel.", Cause: err}}
}

// liveClosedError is how a subscription ends when the client closed its live connections.
func liveClosedError() error {
	return &ConnectionError{&ErrorInfo{Message: "The live channel was closed."}}
}

// hubSentence answers the hub's own sentence from a SignalR error text ("... HubException: <sentence>").
func hubSentence(text string) string {
	if at := strings.LastIndex(text, "HubException: "); at >= 0 {
		return text[at+len("HubException: "):]
	}
	return text
}

// invocationError answers the error of a refused invocation: a refused topic is a *PermissionDeniedError.
func invocationError(text string) error {
	if refused := topicRefused.FindString(text); refused != "" {
		return &PermissionDeniedError{ErrorInfo: &ErrorInfo{Message: refused}}
	}
	return &RefusedError{&ErrorInfo{Message: hubSentence(text)}}
}
