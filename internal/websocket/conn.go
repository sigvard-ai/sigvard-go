package websocket

import (
	"bufio"
	"encoding/binary"
	"errors"
	"net"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"
)

// ErrClosed is answered by a write after the connection started closing.
var ErrClosed = errors.New("websocket: the connection is closed")

// Conn is one WebSocket connection. One goroutine reads (ReadMessage); writes and Close may come from any goroutine.
type Conn struct {
	netConn      net.Conn
	reader       *bufio.Reader
	client       bool
	maxMessage   int64
	writeTimeout time.Duration
	closeTimeout time.Duration

	writeMu   sync.Mutex
	closeSent bool

	reading    atomic.Bool
	errMu      sync.Mutex
	readErr    error
	peerClosed chan struct{}
	peerOnce   sync.Once
	netOnce    sync.Once
}

// ServerConn answers the server side of a connection an HTTP server upgraded, reading from reader (which may hold
// bytes already read past the handshake). The SDK itself never serves; the tests' fake hubs do.
func ServerConn(netConn net.Conn, reader *bufio.Reader) *Conn {
	return newConn(netConn, reader, false, nil)
}

func newConn(netConn net.Conn, reader *bufio.Reader, client bool, opts *DialOptions) *Conn {
	if opts == nil {
		opts = &DialOptions{}
	}
	c := &Conn{netConn: netConn, reader: reader, client: client, maxMessage: opts.MaxMessageSize,
		writeTimeout: opts.WriteTimeout, closeTimeout: opts.CloseTimeout, peerClosed: make(chan struct{})}
	if c.maxMessage <= 0 {
		c.maxMessage = 32 << 20
	}
	if c.writeTimeout <= 0 {
		c.writeTimeout = 10 * time.Second
	}
	if c.closeTimeout <= 0 {
		c.closeTimeout = 2 * time.Second
	}
	return c
}

// ReadMessage reads the next whole message, its fragments joined. It answers pings with pongs and the peer's close
// with its own, and then a *CloseError; once it answered an error, it answers that error again.
func (c *Conn) ReadMessage() (MessageType, []byte, error) {
	if err := c.ended(); err != nil {
		return 0, nil, err
	}
	c.reading.Store(true)
	defer c.reading.Store(false)
	var message []byte
	var kind MessageType
	started := false
	for {
		f, err := readFrame(c.reader, c.client, c.maxMessage)
		if err != nil {
			return 0, nil, c.failRead(err)
		}
		switch f.opcode {
		case opPing:
			_ = c.writeFrame(opPong, f.payload)
			continue
		case opPong:
			continue
		case opClose:
			return 0, nil, c.peerClose(f.payload)
		case opText, opBinary:
			if started {
				return 0, nil, c.failRead(errProtocol)
			}
			started = true
			kind = MessageType(f.opcode)
			message = f.payload
		case opContinuation:
			if !started {
				return 0, nil, c.failRead(errProtocol)
			}
			if int64(len(message))+int64(len(f.payload)) > c.maxMessage {
				return 0, nil, c.failRead(errTooBig)
			}
			message = append(message, f.payload...)
		default:
			return 0, nil, c.failRead(errProtocol)
		}
		if f.fin {
			if kind == TextMessage && !utf8.Valid(message) {
				return 0, nil, c.failRead(errInvalidText)
			}
			return kind, message, nil
		}
	}
}

// errInvalidText marks a text message that is not UTF-8; the connection is closed with code 1007.
var errInvalidText = errors.New("websocket: a text message is not valid UTF-8")

// WriteMessage writes one message as a single frame.
func (c *Conn) WriteMessage(kind MessageType, data []byte) error {
	if kind != TextMessage && kind != BinaryMessage {
		return errors.New("websocket: unknown message type")
	}
	return c.writeFrame(byte(kind), data)
}

// Ping sends a ping frame; the peer's pong is read and dropped by ReadMessage.
func (c *Conn) Ping(data []byte) error {
	return c.writeFrame(opPing, data)
}

// SetReadDeadline bounds the next reads: a read past it fails with a timeout and ends the connection.
func (c *Conn) SetReadDeadline(t time.Time) error {
	return c.netConn.SetReadDeadline(t)
}

// Close starts the close handshake with code and reason. While a goroutine is in ReadMessage, it waits up to the close
// timeout for the peer's close frame that reader takes in; then it closes the connection.
func (c *Conn) Close(code int, reason string) error {
	payload := binary.BigEndian.AppendUint16(nil, uint16(code))
	if len(reason) > 123 {
		reason = reason[:123]
	}
	payload = append(payload, reason...)
	if err := c.writeFrame(opClose, payload); err != nil {
		c.closeNet()
		if errors.Is(err, ErrClosed) {
			return nil
		}
		return err
	}
	if c.reading.Load() {
		timer := time.NewTimer(c.closeTimeout)
		select {
		case <-c.peerClosed:
		case <-timer.C:
		}
		timer.Stop()
	}
	c.closeNet()
	return nil
}

// CloseNow closes the connection without the close handshake.
func (c *Conn) CloseNow() error {
	c.closeNet()
	return nil
}

// writeFrame writes one whole frame; after a close frame was sent, nothing more is written.
func (c *Conn) writeFrame(opcode byte, payload []byte) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if c.closeSent {
		return ErrClosed
	}
	if opcode == opClose {
		c.closeSent = true
	}
	buf := appendFrame(make([]byte, 0, len(payload)+14), opcode, payload, c.client)
	_ = c.netConn.SetWriteDeadline(time.Now().Add(c.writeTimeout))
	_, err := c.netConn.Write(buf)
	return err
}

// peerClose answers the peer's close frame with one of the same code (unless ours went first) and ends the reads.
func (c *Conn) peerClose(payload []byte) error {
	closed := &CloseError{Code: CloseNoStatus}
	switch {
	case len(payload) == 1:
		return c.failRead(errProtocol)
	case len(payload) >= 2:
		closed.Code = int(binary.BigEndian.Uint16(payload))
		closed.Reason = string(payload[2:])
	}
	echo := []byte{}
	if closed.Code != CloseNoStatus {
		echo = payload[:2]
	}
	_ = c.writeFrame(opClose, echo)
	c.endReads(closed)
	return closed
}

// failRead ends the reads with err; a broken frame or message is answered with the close code it calls for.
func (c *Conn) failRead(err error) error {
	code := 0
	switch {
	case errors.Is(err, errProtocol):
		code = CloseProtocolError
	case errors.Is(err, errTooBig):
		code = CloseMessageTooBig
	case errors.Is(err, errInvalidText):
		code = CloseInvalidPayload
	}
	if code != 0 {
		_ = c.writeFrame(opClose, binary.BigEndian.AppendUint16(nil, uint16(code)))
	}
	c.endReads(err)
	return err
}

// ended answers the error that ended the reads, nil while they go on.
func (c *Conn) ended() error {
	c.errMu.Lock()
	defer c.errMu.Unlock()
	return c.readErr
}

// endReads records why the reads ended, tells a waiting Close and closes the connection.
func (c *Conn) endReads(err error) {
	c.errMu.Lock()
	if c.readErr == nil {
		c.readErr = err
	}
	c.errMu.Unlock()
	c.peerOnce.Do(func() { close(c.peerClosed) })
	c.closeNet()
}

func (c *Conn) closeNet() {
	c.netOnce.Do(func() { _ = c.netConn.Close() })
}
