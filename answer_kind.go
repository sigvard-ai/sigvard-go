package sigvard

// AnswerKind is what an operation answers.
type AnswerKind string

const (
	// AnswerEnvelope is the platform's envelope {isSuccess, resultCode, message, data}; a call answers its data.
	AnswerEnvelope AnswerKind = "envelope"
	// AnswerJSON is JSON without the envelope.
	AnswerJSON AnswerKind = "json"
	// AnswerFile is a file (a statement, a receipt), answered as an io.ReadCloser.
	AnswerFile AnswerKind = "file"
	// AnswerNone is an answer the reference does not describe.
	AnswerNone AnswerKind = "none"
)
