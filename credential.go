package sigvard

// Credential is what an operation is authorized with.
type Credential string

const (
	// CredentialAccessToken is the access token the client gets for its key (most operations).
	CredentialAccessToken Credential = "accessToken"
	// CredentialPersonalAccessToken is the personal access key itself (the key exchange only).
	CredentialPersonalAccessToken Credential = "personalAccessToken"
	// CredentialEndpointKey is an inference endpoint's own key, on the inference host; this client does not call these.
	CredentialEndpointKey Credential = "endpointKey"
	// CredentialNone is a public operation.
	CredentialNone Credential = "none"
)
