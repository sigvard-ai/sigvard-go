package sigvard

// Topic is a published topic typed by its payload: the catalogue's variables (TopicRunStatus, TopicRunMetrics, ...)
// give it to Subscribe and On, which answer frames of type T.
//
//	statuses, err := sigvard.Subscribe(ctx, client.Events, sigvard.TopicRunStatus, runID)
type Topic[T any] struct {
	// Pattern is the topic's pattern in the catalogue.
	Pattern TopicPattern
}
