package sigvard

// ExportQuoteQuery is the export Checkpoints.Exports.Quote prices.
type ExportQuoteQuery struct {
	// Format is the format, such as gguf, as the save's export choices name it (Exports.List). Required.
	Format string
	// Quantization is the format's quantization, such as q4_k_m. Optional.
	Quantization *string
	// OfferID is the offer to price; nil: the one the platform would price.
	OfferID *string
}
