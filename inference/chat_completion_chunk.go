package inference

import "encoding/json"

// ChatCompletionChunk is one chunk of a streamed chat answer: the next piece of each choice's message. Usage comes
// only on the last chunk, when StreamOptions.IncludeUsage asked for it. Raw is the chunk as it came.
type ChatCompletionChunk struct {
	ID      string                      `json:"id"`
	Object  string                      `json:"object"`
	Created int64                       `json:"created"`
	Model   string                      `json:"model"`
	Choices []ChatCompletionChunkChoice `json:"choices"`
	Usage   *CompletionUsage            `json:"usage,omitempty"`
	Raw     json.RawMessage             `json:"-"`
}

// UnmarshalJSON reads the chunk and keeps it whole in Raw.
func (c *ChatCompletionChunk) UnmarshalJSON(data []byte) error {
	type plain ChatCompletionChunk
	if err := json.Unmarshal(data, (*plain)(c)); err != nil {
		return err
	}
	c.Raw = append(json.RawMessage(nil), data...)
	return nil
}
