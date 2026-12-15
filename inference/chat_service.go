package inference

// ChatService is client.Chat, as the OpenAI clients name it.
type ChatService struct {
	// Completions: POST /chat/completions.
	Completions *ChatCompletionsService
}
