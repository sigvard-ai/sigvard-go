// Package inference is a small OpenAI-compatible client of one Sigvard inference endpoint,
// authorized by the endpoint's own key, never by a personal access key (sgvpat_). It has no dependency beyond the
// standard library; a program that prefers another OpenAI client gives it Client.OpenAIOptions instead.
//
//	client, err := inference.NewClient(os.Getenv("ENDPOINT_KEY"))
//	if err != nil {
//		return err
//	}
//	answer, err := client.Chat.Completions.Create(ctx, inference.ChatCompletionCreateParams{
//		Model:    "support-bot",
//		Messages: []inference.ChatMessage{{Role: "user", Content: "Hi"}},
//	})
//
// A streamed answer is read chunk by chunk and closed:
//
//	stream, err := client.Chat.Completions.CreateStream(ctx, params)
//	if err != nil {
//		return err
//	}
//	defer stream.Close()
//	for chunk, err := range stream.All() {
//		if err != nil {
//			return err
//		}
//		fmt.Print(chunk.Choices[0].Delta.Content)
//	}
//
// Made through the Sigvard client (client.Inference.Client(endpointKey)), the calls answer the SDK's error classes
// (*sigvard.RateLimitError, *sigvard.NotFoundError, ...); made with NewClient alone they answer an *Error whose Kind
// names the same class. errors.As(err, &failure) with failure an *inference.Error holds in both cases.
//
// The endpoint's key is sent only as the bearer of these calls: it is never logged, printed or put in an error.
package inference
