package inference

import "encoding/json"

// Completion is the answer of POST /completions; a streamed answer comes as chunks of the same shape. Raw is the
// answer as it came.
type Completion struct {
	ID      string             `json:"id"`
	Object  string             `json:"object"`
	Created int64              `json:"created"`
	Model   string             `json:"model"`
	Choices []CompletionChoice `json:"choices"`
	Usage   *CompletionUsage   `json:"usage,omitempty"`
	Raw     json.RawMessage    `json:"-"`
}

// UnmarshalJSON reads the answer and keeps it whole in Raw.
func (c *Completion) UnmarshalJSON(data []byte) error {
	type plain Completion
	if err := json.Unmarshal(data, (*plain)(c)); err != nil {
		return err
	}
	c.Raw = append(json.RawMessage(nil), data...)
	return nil
}
