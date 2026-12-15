package sigvard

import "encoding/json"

// EndpointOfferRow is one row of an endpoint's offers: the machine and whether the endpoint fits on it. Raw holds the
// row as it came.
type EndpointOfferRow struct {
	// Feasible is true when the endpoint's model fits the machine's card.
	Feasible bool          `json:"feasible"`
	Offer    EndpointOffer `json:"offer"`
	// Raw is the row as it came.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON reads the row and keeps it whole in Raw.
func (r *EndpointOfferRow) UnmarshalJSON(data []byte) error {
	type plain EndpointOfferRow
	if err := json.Unmarshal(data, (*plain)(r)); err != nil {
		return err
	}
	r.Raw = append(json.RawMessage(nil), data...)
	return nil
}
