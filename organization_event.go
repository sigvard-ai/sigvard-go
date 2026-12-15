package sigvard

import "encoding/json"

// OrganizationEvent is one frame of the organization's events (Events.Organization): the topic it came on, the
// catalogue pattern that topic belongs to, and the payload decoded into that pattern's type (TopicEntry.Payload), as
// the topic's own subscription gets it.
//
//	for event, err := range events.All() {
//		if err != nil {
//			return err
//		}
//		if status, ok := event.Payload.(sigvard.RunStatusFrame); ok {
//			fmt.Println(event.Topic, status.Status)
//		}
//	}
type OrganizationEvent struct {
	// Pattern is the catalogue pattern of the topic, such as "run:{id}:status".
	Pattern TopicPattern
	// Topic is the topic as the hub sent it, such as "run:3f2a...:status".
	Topic string
	// Payload is the frame decoded into the pattern's payload type (a value, not a pointer).
	Payload any
	// Raw is the frame as it came.
	Raw json.RawMessage
}
