package sigvard

import (
	"context"
	"encoding/json"
)

// Changes answers a WaitSpec.Subscribe that follows a topic: it calls changed on every frame of the
// topic, after every reconnect, when the subscription ends with an error, and once when the hub confirmed the
// subscription (so a change between the wait's first read and the subscription is not missed). It subscribes in the
// background and never fails: where the topic cannot be followed (refused, the connection limit, no token), it logs at
// debug level and the wait goes on reading at its longest interval. The subscription ends with stop or with ctx.
//
//	run, err := sigvard.WaitFor(ctx, sigvard.WaitSpec[*sigvard.RunDetailView]{
//		Read:      func(ctx context.Context) (*sigvard.RunDetailView, error) { return client.Runs.Get(ctx, runID) },
//		Done:      func(run *sigvard.RunDetailView) bool { return run.Status == sigvard.RunStatusCompleted },
//		Subscribe: client.Events.Changes(sigvard.TopicRunStatus.Pattern, runID),
//		Describe:  "run " + runID,
//	})
func (e *EventsService) Changes(pattern TopicPattern, ids ...string) func(ctx context.Context, changed func()) (stop func(), err error) {
	ids = append([]string(nil), ids...)
	return func(ctx context.Context, changed func()) (func(), error) {
		followCtx, stop := context.WithCancel(ctx)
		go func() {
			leave, err := e.On(followCtx, pattern, ids, func(json.RawMessage, string) { changed() }, &OnOptions{
				OnReconnect: changed,
				OnError:     func(error) { changed() },
			})
			if err != nil {
				if followCtx.Err() == nil {
					e.debug("live follow unavailable, polling", "pattern", string(pattern), "error", err.Error())
				}
				return
			}
			changed()
			<-followCtx.Done()
			_ = leave()
		}()
		return stop, nil
	}
}
