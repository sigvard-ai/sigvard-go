package sigvard

import (
	"bytes"
	"encoding/json"
)

// recordSeparator ends every message of the SignalR JSON protocol, the handshake included.
const recordSeparator = 0x1E

// writeHubFrame answers one message as the protocol sends it: JSON followed by the record separator.
func writeHubFrame(message any) []byte {
	data, err := json.Marshal(message)
	if err != nil {
		data = []byte("{}")
	}
	return append(data, recordSeparator)
}

// readHubFrames splits what arrived into whole messages; it answers them and the rest that has no separator yet, which
// waits for the next piece. A message that is not JSON is skipped.
func readHubFrames(buffer []byte) ([]hubMessage, []byte) {
	var messages []hubMessage
	for {
		end := bytes.IndexByte(buffer, recordSeparator)
		if end < 0 {
			break
		}
		part := buffer[:end]
		buffer = buffer[end+1:]
		if len(bytes.TrimSpace(part)) == 0 {
			continue
		}
		var message hubMessage
		if json.Unmarshal(part, &message) == nil {
			messages = append(messages, message)
		}
	}
	return messages, append([]byte(nil), buffer...)
}
