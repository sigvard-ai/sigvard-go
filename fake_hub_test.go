package sigvard

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sigvard-ai/sigvard-go/internal/websocket"
	"github.com/sigvard-ai/sigvard-go/internal/websocket/websockettest"
)

// fakeHub is a scripted SignalR hub: negotiate, the WebSocket at /hub, the JSON handshake, Subscribe and Unsubscribe
// invocations, pings, events and the close message. Everything it receives is recorded.
type fakeHub struct {
	t      *testing.T
	server *httptest.Server

	mu sync.Mutex
	// negotiateStatus answers the status of the n-th negotiate (from 1); nil answers 200.
	negotiateStatus func(n int) int
	negotiations    []string
	socketQueries   []string
	conns           []*fakeHubConn
	subscribes      []string
	unsubscribes    []string
	pings           int
	refused         map[string]bool
	silent          bool
}

// fakeHubConn is one socket the fake hub serves.
type fakeHubConn struct {
	conn   *websocket.Conn
	mu     sync.Mutex
	closed chan struct{}
}

func newFakeHub(t *testing.T) *fakeHub {
	t.Helper()
	hub := &fakeHub{t: t, refused: map[string]bool{}}
	hub.server = httptest.NewServer(http.HandlerFunc(hub.serve))
	t.Cleanup(func() {
		hub.mu.Lock()
		conns := hub.conns
		hub.mu.Unlock()
		for _, conn := range conns {
			_ = conn.conn.CloseNow()
		}
		hub.server.Close()
	})
	return hub
}

// url is the hub's address as WithHubURLs takes it.
func (h *fakeHub) url() string {
	return h.server.URL + "/hub"
}

func (h *fakeHub) serve(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == http.MethodPost && r.URL.Path == "/hub/negotiate":
		h.mu.Lock()
		h.negotiations = append(h.negotiations, strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
		n := len(h.negotiations)
		status := http.StatusOK
		if h.negotiateStatus != nil {
			status = h.negotiateStatus(n)
		}
		h.mu.Unlock()
		if status != http.StatusOK {
			w.WriteHeader(status)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"negotiateVersion":1,"connectionId":"c-%d","connectionToken":"ct-%d","availableTransports":[{"transport":"WebSockets","transferFormats":["Text","Binary"]}]}`, n, n)
	case r.Method == http.MethodGet && r.URL.Path == "/hub":
		conn, err := websockettest.Upgrade(w, r)
		if err != nil {
			return
		}
		served := &fakeHubConn{conn: conn, closed: make(chan struct{})}
		h.mu.Lock()
		h.socketQueries = append(h.socketQueries, r.URL.RawQuery)
		h.conns = append(h.conns, served)
		h.mu.Unlock()
		h.run(served)
	default:
		http.NotFound(w, r)
	}
}

// run serves one socket: the handshake, then each message, while it pings the client.
func (h *fakeHub) run(served *fakeHubConn) {
	defer close(served.closed)
	stop := make(chan struct{})
	defer close(stop)
	var buffer []byte
	handshaken := false
	for {
		_, data, err := served.conn.ReadMessage()
		if err != nil {
			return
		}
		var messages []hubMessage
		messages, buffer = readHubFrames(append(buffer, data...))
		for _, message := range messages {
			if !handshaken {
				handshaken = true
				served.send(map[string]any{})
				go h.pingLoop(served, stop)
				continue
			}
			switch message.Type {
			case 1:
				var topic string
				_ = json.Unmarshal(message.Arguments[0], &topic)
				h.mu.Lock()
				refused := h.refused[topic]
				if message.Target == "Subscribe" {
					h.subscribes = append(h.subscribes, topic)
				} else {
					h.unsubscribes = append(h.unsubscribes, topic)
				}
				h.mu.Unlock()
				if refused && message.Target == "Subscribe" {
					served.send(map[string]any{"type": 3, "invocationId": message.InvocationID,
						"error": "An unexpected error occurred invoking 'Subscribe' on the server. HubException: Not allowed to subscribe to '" + topic + "'."})
				} else {
					served.send(map[string]any{"type": 3, "invocationId": message.InvocationID, "result": nil})
				}
			case 6:
				h.mu.Lock()
				h.pings++
				h.mu.Unlock()
			case 7:
				_ = served.conn.Close(websocket.CloseNormal, "")
				return
			}
		}
	}
}

func (h *fakeHub) pingLoop(served *fakeHubConn, stop chan struct{}) {
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			h.mu.Lock()
			silent := h.silent
			h.mu.Unlock()
			if !silent {
				served.send(map[string]any{"type": 6})
			}
		}
	}
}

func (c *fakeHubConn) send(message any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	_ = c.conn.WriteMessage(websocket.TextMessage, writeHubFrame(message))
}

// push sends an event of topic with payload to every open socket.
func (h *fakeHub) push(topic string, payload any) {
	for _, conn := range h.openConns() {
		conn.send(map[string]any{"type": 1, "target": "event", "arguments": []any{topic, payload}})
	}
}

// closeWith sends the close message to every open socket, then closes it.
func (h *fakeHub) closeWith(text string, allowReconnect bool) {
	for _, conn := range h.openConns() {
		conn.send(map[string]any{"type": 7, "error": text, "allowReconnect": allowReconnect})
		_ = conn.conn.Close(websocket.CloseNormal, "")
	}
}

func (h *fakeHub) openConns() []*fakeHubConn {
	h.mu.Lock()
	defer h.mu.Unlock()
	var open []*fakeHubConn
	for _, conn := range h.conns {
		select {
		case <-conn.closed:
		default:
			open = append(open, conn)
		}
	}
	return open
}

// count answers a recorded number under the lock.
func (h *fakeHub) count(read func() int) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return read()
}

func (h *fakeHub) set(change func()) {
	h.mu.Lock()
	defer h.mu.Unlock()
	change()
}

// eventually waits up to 5 seconds for cond.
func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// testLiveTimings are short timings for the tests.
var testLiveTimings = liveTimings{
	backoffFirst:   20 * time.Millisecond,
	backoffMax:     100 * time.Millisecond,
	keepAlive:      50 * time.Millisecond,
	serverTimeout:  400 * time.Millisecond,
	connectTimeout: 2 * time.Second,
}

// newLiveClient answers a client whose hubs are the fake hubs given, by name, with the tests' timings; it is closed
// when the test ends.
func newLiveClient(t *testing.T, hubs map[LiveHub]*fakeHub, opts ...Option) *Client {
	t.Helper()
	urls := map[string]string{}
	for name, hub := range hubs {
		urls[string(name)] = hub.url()
	}
	all := append([]Option{WithAccessToken(fakeJWT(map[string]any{"orgId": "org1"})), WithHubURLs(urls),
		WithBaseURL("http://127.0.0.1:1/api")}, opts...)
	client, err := NewClient(all...)
	if err != nil {
		t.Fatal(err)
	}
	client.Events.timings = testLiveTimings
	t.Cleanup(func() { _ = client.Close() })
	return client
}
