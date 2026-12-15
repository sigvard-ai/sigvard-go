package sigvard

// StartTryoutParams is what Checkpoints.Tryouts.Start needs. A try-out rents a machine to answer the prompts with the
// save, and spends money up to its time limit at the price of the card it rents (Quote reads it).
type StartTryoutParams struct {
	// Prompts are the prompts the save answers. Required.
	Prompts []string
	// OfferID is the offer the try-out rents, as Quote priced it. Empty: the platform rents the cheapest card that
	// runs the try-out when it starts; Quote without an offer prices that one.
	OfferID string
}
