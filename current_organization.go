package sigvard

import "context"

// currentOrganization answers the organization a call names: the one given, or else the key's own, read from its
// access token (getting one first if the client holds none).
func (c *Client) currentOrganization(ctx context.Context, given string) (string, error) {
	if given != "" {
		return given, nil
	}
	if own := c.OrganizationID(); own != "" {
		return own, nil
	}
	claims, err := c.WhoAmI(ctx)
	if err != nil {
		return "", err
	}
	if claims.OrganizationID == "" {
		return "", invalid("Give the organization: the access token names none.")
	}
	return claims.OrganizationID, nil
}
