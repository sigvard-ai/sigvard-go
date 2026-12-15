package sigvard

import "encoding/json"

// EndpointOffers is the priced catalogue an endpoint may start on (GET /api/inference/deploys/{id}/offers). Raw holds
// the answer as it came.
type EndpointOffers struct {
	Offers []EndpointOfferRow `json:"offers"`
	// Raw is the answer as it came.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON reads the catalogue and keeps it whole in Raw.
func (o *EndpointOffers) UnmarshalJSON(data []byte) error {
	type plain EndpointOffers
	if err := json.Unmarshal(data, (*plain)(o)); err != nil {
		return err
	}
	o.Raw = append(json.RawMessage(nil), data...)
	return nil
}
