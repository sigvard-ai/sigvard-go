package sigvard

// PickOffer is the caller's choice of the machine a recipe launches on: given the ranked offers, each marked
// whether it fits (Feasible) and whether the platform recommends it (Recommended), and the whole ranking, it answers the
// ID of the offer chosen (its Offer.ID), or "" to launch nothing. An error it answers stops the recipe with nothing
// launched. The SDK never picks a machine by itself.
type PickOffer func(offers []CustomerRankedOfferView, ranking *CustomerRankedOffersView) (offerID string, err error)
