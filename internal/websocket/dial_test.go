package websocket_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/sigvard-ai/sigvard-go/internal/websocket"
	"github.com/sigvard-ai/sigvard-go/internal/websocket/websockettest"
)

// echoServer upgrades every request and writes back each message it reads, until the client closes.
func echoServer(t *testing.T, secure bool) *httptest.Server {
	t.Helper()
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Test") != "yes" || r.URL.Query().Get("access_token") != "t1" {
			http.Error(w, "refused", http.StatusUnauthorized)
			return
		}
		conn, err := websockettest.Upgrade(w, r)
		if err != nil {
			return
		}
		for {
			kind, data, err := conn.ReadMessage()
			if err != nil {
				return
			}
			_ = conn.WriteMessage(kind, data)
		}
	})
	var server *httptest.Server
	if secure {
		server = httptest.NewTLSServer(handler)
	} else {
		server = httptest.NewServer(handler)
	}
	t.Cleanup(server.Close)
	return server
}

func dialEcho(t *testing.T, server *httptest.Server, query string) (*websocket.Conn, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	opts := &websocket.DialOptions{Header: http.Header{"X-Test": {"yes"}}}
	if transport, ok := server.Client().Transport.(*http.Transport); ok && transport.TLSClientConfig != nil {
		opts.TLSConfig = transport.TLSClientConfig
	}
	address := strings.Replace(server.URL, "http", "ws", 1) + "/hub?" + query
	return websocket.Dial(ctx, address, opts)
}

func TestDialsShakesHandsAndEchoesOverTCPAndTLS(t *testing.T) {
	for _, secure := range []bool{false, true} {
		conn, err := dialEcho(t, echoServer(t, secure), "access_token=t1")
		if err != nil {
			t.Fatalf("secure=%v: %v", secure, err)
		}
		if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"protocol":"json"}`)); err != nil {
			t.Fatal(err)
		}
		kind, data, err := conn.ReadMessage()
		if err != nil || kind != websocket.TextMessage || string(data) != `{"protocol":"json"}` {
			t.Fatalf("secure=%v: %v %q %v", secure, kind, data, err)
		}
		if err := conn.Ping([]byte("hi")); err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		go func() {
			_, _, err := conn.ReadMessage()
			done <- err
		}()
		time.Sleep(50 * time.Millisecond)
		if err := conn.Close(websocket.CloseNormal, ""); err != nil {
			t.Fatal(err)
		}
		var closed *websocket.CloseError
		if err := <-done; !errors.As(err, &closed) || closed.Code != websocket.CloseNormal {
			t.Fatalf("secure=%v: the reader ended with %v", secure, err)
		}
	}
}

func TestAnswersTheRefusedHandshakesStatus(t *testing.T) {
	_, err := dialEcho(t, echoServer(t, false), "access_token=wrong")
	var refused *websocket.HandshakeError
	if !errors.As(err, &refused) || refused.Status != http.StatusUnauthorized {
		t.Fatalf("got %v", err)
	}
}

func TestStopsTheHandshakeWithTheContext(t *testing.T) {
	hold := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-hold }))
	defer server.Close()
	defer close(hold)
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	_, err := websocket.Dial(ctx, strings.Replace(server.URL, "http", "ws", 1), nil)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v", err)
	}
}
