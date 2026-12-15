package inference

import (
	"encoding/json"
	"strings"
)

// ChatMessage is one message of a chat, as the OpenAI-compatible API takes and answers it. Content is its text; Parts,
// when set, is sent in its place for models that read parts. An answered message whose content came as parts has
// them in Parts and their text joined in Content.
type ChatMessage struct {
	// Role is system, developer, user, assistant or tool.
	Role string
	// Content is the message's text.
	Content string
	// Parts is the content as parts; when set it is sent instead of Content.
	Parts []ContentPart
	// Name is the speaker's name, where the model reads one.
	Name string
	// ToolCalls are an assistant's calls of the tools it was given.
	ToolCalls []ToolCall
	// ToolCallID is the call a tool message answers.
	ToolCallID string
}

// MarshalJSON writes the message in the OpenAI shape; an assistant message with tool calls and no text has a null
// content.
func (m ChatMessage) MarshalJSON() ([]byte, error) {
	wire := chatMessageWire{Role: m.Role, Name: m.Name, ToolCalls: m.ToolCalls, ToolCallID: m.ToolCallID}
	var err error
	switch {
	case m.Parts != nil:
		wire.Content, err = json.Marshal(m.Parts)
	case m.Content == "" && len(m.ToolCalls) > 0:
		wire.Content = json.RawMessage("null")
	default:
		wire.Content, err = json.Marshal(m.Content)
	}
	if err != nil {
		return nil, err
	}
	return json.Marshal(wire)
}

// UnmarshalJSON reads a message whose content is text, null or parts.
func (m *ChatMessage) UnmarshalJSON(data []byte) error {
	var wire chatMessageWire
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	*m = ChatMessage{Role: wire.Role, Name: wire.Name, ToolCalls: wire.ToolCalls, ToolCallID: wire.ToolCallID}
	content := strings.TrimSpace(string(wire.Content))
	switch {
	case content == "" || content == "null":
	case strings.HasPrefix(content, "["):
		if err := json.Unmarshal(wire.Content, &m.Parts); err != nil {
			return err
		}
		var text strings.Builder
		for _, part := range m.Parts {
			text.WriteString(part.Text)
		}
		m.Content = text.String()
	default:
		return json.Unmarshal(wire.Content, &m.Content)
	}
	return nil
}
