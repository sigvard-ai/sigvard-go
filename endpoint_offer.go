package sigvard

import "encoding/json"

// EndpointOffer is a machine an endpoint may start on, as its offers rank it. Raw holds the offer as it came, with the
// fields the platform adds later.
type EndpointOffer struct {
	// ID is the id Inference.Endpoints.Start takes.
	ID string `json:"id"`
	// Availability is Ready when it can be rented now.
	Availability string `json:"availability"`
	// PricePerHour is its price in dollars an hour.
	PricePerHour float64 `json:"pricePerHour"`
	// Raw is the offer as it came.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON reads the offer and keeps it whole in Raw.
func (o *EndpointOffer) UnmarshalJSON(data []byte) error {
	type plain EndpointOffer
	if err := json.Unmarshal(data, (*plain)(o)); err != nil {
		return err
	}
	o.Raw = append(json.RawMessage(nil), data...)
	return nil
}
