package websocket

import (
	"bufio"
	"bytes"
	"errors"
	"net"
	"strings"
	"testing"
	"time"
)

// pipePair answers a client and a server connection joined by an in-memory pipe.
func pipePair(t *testing.T, opts *DialOptions) (*Conn, *Conn) {
	t.Helper()
	a, b := net.Pipe()
	t.Cleanup(func() { _ = a.Close(); _ = b.Close() })
	return newConn(a, bufio.NewReader(a), true, opts), ServerConn(b, bufio.NewReader(b))
}

// rawFrame builds a frame with the FIN bit as given, masked or not.
func rawFrame(opcode byte, fin bool, payload []byte, mask bool) []byte {
	buf := appendFrame(nil, opcode, payload, mask)
	if !fin {
		buf[0] &^= 0x80
	}
	return buf
}

func TestReadsAFragmentedMessageAndAnswersAPingBetweenItsFragments(t *testing.T) {
	client, server := pipePair(t, nil)
	go func() {
		var stream []byte
		stream = append(stream, rawFrame(opText, false, []byte("hel"), false)...)
		stream = append(stream, rawFrame(opPing, true, []byte("p1"), false)...)
		stream = append(stream, rawFrame(opContinuation, true, []byte("lo"), false)...)
		_, _ = server.netConn.Write(stream)
	}()
	pong := make(chan frame, 1)
	go func() {
		f, err := readFrame(server.reader, false, 1<<20)
		if err == nil {
			pong <- f
		}
	}()
	kind, data, err := client.ReadMessage()
	if err != nil || kind != TextMessage || string(data) != "hello" {
		t.Fatalf("got %v %q %v", kind, data, err)
	}
	select {
	case f := <-pong:
		if f.opcode != opPong || string(f.payload) != "p1" {
			t.Fatalf("pong %x %q", f.opcode, f.payload)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no pong")
	}
}

func TestWritesMaskedFramesOfEveryLengthEncoding(t *testing.T) {
	client, server := pipePair(t, nil)
	for _, size := range []int{0, 125, 126, 300, 70000} {
		payload := bytes.Repeat([]byte{'x'}, size)
		go func() { _ = client.WriteMessage(BinaryMessage, payload) }()
		kind, data, err := server.ReadMessage()
		if err != nil || kind != BinaryMessage || len(data) != size {
			t.Fatalf("size %d: got %v %d %v", size, kind, len(data), err)
		}
		go func() { _ = server.WriteMessage(TextMessage, payload) }()
		kind, data, err = client.ReadMessage()
		if err != nil || kind != TextMessage || len(data) != size {
			t.Fatalf("size %d back: got %v %d %v", size, kind, len(data), err)
		}
	}
}

func TestAnswersThePeersCloseAndEndsWithItsCodeAndReason(t *testing.T) {
	client, server := pipePair(t, nil)
	done := make(chan error, 1)
	go func() {
		_, _, err := client.ReadMessage()
		done <- err
	}()
	closed := make(chan error, 1)
	go func() { closed <- server.Close(CloseGoingAway, "token ended") }()
	var closeErr *CloseError
	if err := <-done; !errors.As(err, &closeErr) || closeErr.Code != CloseGoingAway || closeErr.Reason != "token ended" {
		t.Fatalf("client got %v", err)
	}
	if err := <-closed; err != nil {
		t.Fatalf("server close: %v", err)
	}
	if _, _, err := client.ReadMessage(); !errors.As(err, &closeErr) {
		t.Fatalf("a later read answers %v", err)
	}
	if err := client.WriteMessage(TextMessage, []byte("late")); !errors.Is(err, ErrClosed) {
		t.Fatalf("a write after the close answers %v", err)
	}
}

func TestCloseWaitsForThePeersCloseThatItsReaderTakesIn(t *testing.T) {
	client, server := pipePair(t, &DialOptions{CloseTimeout: 2 * time.Second})
	got := make(chan error, 1)
	go func() {
		_, _, err := server.ReadMessage()
		got <- err
	}()
	read := make(chan error, 1)
	go func() {
		_, _, err := client.ReadMessage()
		read <- err
	}()
	for !client.reading.Load() {
		time.Sleep(time.Millisecond)
	}
	start := time.Now()
	if err := client.Close(CloseNormal, "bye"); err != nil {
		t.Fatal(err)
	}
	if time.Since(start) > time.Second {
		t.Fatalf("Close waited %v: the server's echo was not read", time.Since(start))
	}
	var closeErr *CloseError
	if err := <-got; !errors.As(err, &closeErr) || closeErr.Code != CloseNormal || closeErr.Reason != "bye" {
		t.Fatalf("server got %v", err)
	}
	if err := <-read; !errors.As(err, &closeErr) || closeErr.Code != CloseNormal {
		t.Fatalf("the client's reader got %v", err)
	}
}

func TestRefusesFramesThatBreakTheProtocol(t *testing.T) {
	cases := map[string][]byte{
		"masked frame to a client":      rawFrame(opText, true, []byte("x"), true),
		"continuation without a start":  rawFrame(opContinuation, true, []byte("x"), false),
		"fragmented control frame":      rawFrame(opPing, false, []byte("x"), false),
		"reserved bits":                 append([]byte{0xC1, 0x01}, 'x'),
		"unknown opcode":                rawFrame(0x3, true, []byte("x"), false),
		"text that is not UTF-8":        rawFrame(opText, true, []byte{0xFF, 0xFE}, false),
		"new message inside a fragment": append(rawFrame(opText, false, []byte("a"), false), rawFrame(opText, true, []byte("b"), false)...),
	}
	for name, stream := range cases {
		t.Run(name, func(t *testing.T) {
			client, server := pipePair(t, nil)
			go func() { _, _ = server.netConn.Write(stream) }()
			go func() { _, _ = readFrame(server.reader, false, 1<<20) }()
			if _, _, err := client.ReadMessage(); err == nil {
				t.Fatal("no error")
			}
		})
	}
}

func TestRefusesAMessageOverTheLimit(t *testing.T) {
	client, server := pipePair(t, &DialOptions{MaxMessageSize: 10})
	go func() {
		_, _ = server.netConn.Write(append(rawFrame(opText, false, []byte("123456"), false), rawFrame(opContinuation, true, []byte("789012"), false)...))
	}()
	closing := make(chan frame, 1)
	go func() {
		f, err := readFrame(server.reader, false, 1<<20)
		if err == nil {
			closing <- f
		}
	}()
	if _, _, err := client.ReadMessage(); !errors.Is(err, errTooBig) {
		t.Fatalf("got %v", err)
	}
	f := <-closing
	if f.opcode != opClose || f.payload[0] != 0x03 || f.payload[1] != 0xF1 {
		t.Fatalf("close frame %x %v", f.opcode, f.payload)
	}
}

func TestErrorsSayWhatHappened(t *testing.T) {
	if text := (&CloseError{Code: 1008, Reason: "policy"}).Error(); !strings.Contains(text, "1008") || !strings.Contains(text, "policy") {
		t.Fatal(text)
	}
	if text := (&HandshakeError{Status: 401, Reason: "no"}).Error(); !strings.Contains(text, "401") {
		t.Fatal(text)
	}
	if AcceptKey("dGhlIHNhbXBsZSBub25jZQ==") != "s3pPLMBiTxaQ9kYGzzhZRbK+xOo=" {
		t.Fatal("the accept key of RFC 6455's example is wrong")
	}
}
