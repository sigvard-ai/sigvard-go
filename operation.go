package sigvard

import "sort"

// Operation is one published operation of the API reference: how to call it and what it needs.
type Operation struct {
	// ID is the operationId.
	ID string
	// Method is the HTTP method.
	Method string
	// Path is the route as the reference names it, starting with /api/.
	Path string
	// Tag is the reference's area of the operation.
	Tag string
	// Scope is the scope a personal access key needs for it, empty when none.
	Scope string
	// OwnerOnly says that only the organization's owner may call it.
	OwnerOnly bool
	// ReadOnly says that a POST only reads, so it is retried like a GET.
	ReadOnly bool
	// Body is how its body travels.
	Body BodyKind
	// Answer is what it answers.
	Answer AnswerKind
	// IdempotencyHeader says that it takes an Idempotency-Key, which the client generates unless one is given.
	IdempotencyHeader bool
	// Credential is what it is authorized with.
	Credential Credential
	// PathParams, QueryParams and HeaderParams name its parameters.
	PathParams, QueryParams, HeaderParams []string
}

// LookupOperation answers the published operation of an operationId.
func LookupOperation(id string) (Operation, bool) {
	op, ok := operationTable[id]
	if !ok {
		return Operation{}, false
	}
	return *op, true
}

// Operations answers the ids of every published operation, sorted.
func Operations() []string {
	ids := make([]string, 0, len(operationTable))
	for id := range operationTable {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}
