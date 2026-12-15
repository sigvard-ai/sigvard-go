package websocket

import (
	"bufio"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"io"
)

// The opcodes of RFC 6455, section 5.2.
const (
	opContinuation = 0x0
	opText         = 0x1
	opBinary       = 0x2
	opClose        = 0x8
	opPing         = 0x9
	opPong         = 0xA
)

// errProtocol marks a frame that breaks RFC 6455; the connection is closed with code 1002.
var errProtocol = errors.New("websocket: protocol error")

// errTooBig marks a message over the size limit; the connection is closed with code 1009.
var errTooBig = errors.New("websocket: message too big")

// frame is one frame as read: its opcode, whether it ends its message, and its payload, unmasked.
type frame struct {
	opcode  byte
	fin     bool
	payload []byte
}

// readFrame reads one frame. A client reads unmasked frames, a server masked ones (RFC 6455, section 5.1); limit
// bounds the payload.
func readFrame(r *bufio.Reader, client bool, limit int64) (frame, error) {
	var head [2]byte
	if _, err := io.ReadFull(r, head[:]); err != nil {
		return frame{}, err
	}
	f := frame{fin: head[0]&0x80 != 0, opcode: head[0] & 0x0F}
	if head[0]&0x70 != 0 {
		return frame{}, errProtocol
	}
	masked := head[1]&0x80 != 0
	if masked == client {
		return frame{}, errProtocol
	}
	length := int64(head[1] & 0x7F)
	switch length {
	case 126:
		var ext [2]byte
		if _, err := io.ReadFull(r, ext[:]); err != nil {
			return frame{}, err
		}
		length = int64(binary.BigEndian.Uint16(ext[:]))
	case 127:
		var ext [8]byte
		if _, err := io.ReadFull(r, ext[:]); err != nil {
			return frame{}, err
		}
		size := binary.BigEndian.Uint64(ext[:])
		if size>>63 != 0 {
			return frame{}, errProtocol
		}
		length = int64(size)
	}
	if f.opcode >= opClose && (length > 125 || !f.fin) {
		return frame{}, errProtocol
	}
	if length > limit {
		return frame{}, errTooBig
	}
	var key [4]byte
	if masked {
		if _, err := io.ReadFull(r, key[:]); err != nil {
			return frame{}, err
		}
	}
	f.payload = make([]byte, length)
	if _, err := io.ReadFull(r, f.payload); err != nil {
		return frame{}, err
	}
	if masked {
		maskBytes(key, f.payload)
	}
	return f, nil
}

// appendFrame appends one whole frame (FIN set) to buf; a client masks it with a fresh key.
func appendFrame(buf []byte, opcode byte, payload []byte, mask bool) []byte {
	buf = append(buf, 0x80|opcode)
	maskBit := byte(0)
	if mask {
		maskBit = 0x80
	}
	switch n := len(payload); {
	case n <= 125:
		buf = append(buf, maskBit|byte(n))
	case n <= 0xFFFF:
		buf = append(buf, maskBit|126)
		buf = binary.BigEndian.AppendUint16(buf, uint16(n))
	default:
		buf = append(buf, maskBit|127)
		buf = binary.BigEndian.AppendUint64(buf, uint64(n))
	}
	if !mask {
		return append(buf, payload...)
	}
	var key [4]byte
	_, _ = rand.Read(key[:])
	buf = append(buf, key[:]...)
	start := len(buf)
	buf = append(buf, payload...)
	maskBytes(key, buf[start:])
	return buf
}

// maskBytes masks or unmasks data in place with key (RFC 6455, section 5.3).
func maskBytes(key [4]byte, data []byte) {
	for i := range data {
		data[i] ^= key[i&3]
	}
}
