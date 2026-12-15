package inference

import "encoding/json"

// ChatCompletion is the whole answer of POST /chat/completions. Raw is the answer as it came, with the fields the
// endpoint's model adds.
type ChatCompletion struct {
	ID      string                 `json:"id"`
	Object  string                 `json:"object"`
	Created int64                  `json:"created"`
	Model   string                 `json:"model"`
	Choices []ChatCompletionChoice `json:"choices"`
	Usage   *CompletionUsage       `json:"usage,omitempty"`
	Raw     json.RawMessage        `json:"-"`
}

// UnmarshalJSON reads the answer and keeps it whole in Raw.
func (c *ChatCompletion) UnmarshalJSON(data []byte) error {
	type plain ChatCompletion
	if err := json.Unmarshal(data, (*plain)(c)); err != nil {
		return err
	}
	c.Raw = append(json.RawMessage(nil), data...)
	return nil
}
