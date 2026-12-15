package sigvard

import (
	"context"
	"time"
)

// WaitSpec is what a wait follows: how to read the object, when the wait is done, and when the object
// ended otherwise. The namespaces' WaitFor methods fill it for their objects.
type WaitSpec[T any] struct {
	// Read reads the object as it is now.
	Read func(ctx context.Context) (T, error)
	// Done is true when the wait is over and answers the object.
	Done func(object T) bool
	// Ended is true when the object ended in another way: the wait answers an *UnexpectedStatusError. Optional.
	Ended func(object T) bool
	// Status answers the object's status, for the error's text. Optional.
	Status func(object T) string
	// Describe is what is waited for, for the error's text, such as "run 3f2a".
	Describe string
	// OnUpdate is called with every state read. Optional.
	OnUpdate func(object T)
	// Subscribe, when set, follows the object's live topic: it calls changed whenever the object may have changed and
	// answers how to stop following. The wait still reads the object itself after each push; without Subscribe it
	// polls. The live channel fills it.
	Subscribe func(ctx context.Context, changed func()) (stop func(), err error)
	// PollInterval is the first pause between reads when polling. Default 2 seconds.
	PollInterval time.Duration
	// MaxPollInterval is the longest pause between reads (and between reads while following a live topic). Default 15
	// seconds.
	MaxPollInterval time.Duration
}
