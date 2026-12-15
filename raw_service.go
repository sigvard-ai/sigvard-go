package sigvard

// RawService holds a typed call of every published operation, named by its operationId
// (`client.Raw.ListRuns(ctx)`, `client.Raw.GetRun(ctx, sigvard.GetRunParams{ID: id})`): the operation as the reference
// publishes it, with the client's session, retries and errors, and the envelope's data as the answer. The calls are
// generated in zz_generated_operations.go; an endpoint's own calls are made by the inference client instead.
type RawService struct {
	client *Client
}
