package sigvard

// StartExportParams is what Checkpoints.Exports.Start needs: the format, and the machine it converts on, named by the
// caller. Every export rents a card and spends money (read Quote first), so the machine is required: OfferID, the
// offer the caller picked, or CheapestOffer, the cheapest card that runs the export when it starts.
type StartExportParams struct {
	// Format is the format, such as gguf, as the save's export choices name it (Exports.List). Required.
	Format string
	// Quantization is the format's quantization, such as q4_k_m. Optional.
	Quantization *string
	// OfferID is the offer the export rents, as Quote priced it.
	OfferID *string
	// CheapestOffer leaves the machine to the platform: the cheapest card that runs the export when it starts. Give
	// it or OfferID.
	CheapestOffer bool
}
