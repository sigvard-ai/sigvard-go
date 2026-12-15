package webhooks

// The headers every webhook post carries, as the platform names them.
const (
	// HeaderSignature is t=<unix seconds>,v1=<hex>: the signed time and the signature together.
	HeaderSignature = "Sigvard-Signature"
	// HeaderLegacySignature is the older form of the signature, v1=<hex>, beside HeaderLegacyTimestamp.
	HeaderLegacySignature = "X-Sigvard-Signature"
	// HeaderLegacyTimestamp is the signed time of the older form, in Unix seconds.
	HeaderLegacyTimestamp = "X-Sigvard-Timestamp"
	// HeaderEvent is the event's type, the same as the body's type.
	HeaderEvent = "X-Sigvard-Event"
	// HeaderDelivery is the delivery's id, the same on every try of one post.
	HeaderDelivery = "X-Sigvard-Delivery"
)
