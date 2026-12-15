package sigvard

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
)

// The methods of client.Functions, the Go form of the TypeScript SDK's FunctionsResource.

// functionCheckVerdicts holds the verdicts a version's check ends with; pending is none.
var functionCheckVerdicts = []FunctionCheckStatus{FunctionCheckStatusApproved, FunctionCheckStatusRejected,
	FunctionCheckStatusFailed}

// List answers the organization's functions, of one kind (FunctionKindLoss or FunctionKindReward) or, with an empty
// kind, all.
func (s *FunctionsService) List(ctx context.Context, kind FunctionKind, opts ...RequestOption) ([]FunctionSummaryView, error) {
	var params ListFunctionsParams
	if kind != "" {
		value := string(kind)
		params.Kind = &value
	}
	return s.client.Raw.ListFunctions(ctx, params, opts...)
}

// Get answers one function with its versions and their checks.
func (s *FunctionsService) Get(ctx context.Context, functionID string, opts ...RequestOption) (*FunctionView, error) {
	return s.client.Raw.GetFunction(ctx, GetFunctionParams{FunctionID: functionID}, opts...)
}

// Search is the unified search over the organization's functions.
func (s *FunctionsService) Search(ctx context.Context, params SearchFunctionsParams, opts ...RequestOption) (*FunctionsServiceSearchResults, error) {
	return s.client.Raw.SearchFunctions(ctx, params, opts...)
}

// Duplicates answers the organization's functions that already hold the same code.
func (s *FunctionsService) Duplicates(ctx context.Context, request FindFunctionDuplicatesRequest, opts ...RequestOption) ([]FunctionDuplicateView, error) {
	return s.client.Raw.FindFunctionDuplicates(ctx, FindFunctionDuplicatesParams{Body: &request}, opts...)
}

// Create creates a function and its version 1 and answers its id. A copy of existing code needs AllowDuplicate.
func (s *FunctionsService) Create(ctx context.Context, request CreateFunctionRequest, opts ...RequestOption) (FunctionId, error) {
	return s.client.Raw.CreateFunction(ctx, CreateFunctionParams{Body: &request}, opts...)
}

// Update changes a function's name and description; its versions never change.
func (s *FunctionsService) Update(ctx context.Context, functionID string, request DescribeFunctionRequest, opts ...RequestOption) error {
	return s.client.Raw.DescribeFunction(ctx, DescribeFunctionParams{FunctionID: functionID, Body: &request}, opts...)
}

// Version adds a version with new code and answers its number. Every version is checked before a run may use it:
// WaitForCheck follows the check.
func (s *FunctionsService) Version(ctx context.Context, functionID string, request AddFunctionVersionRequest, opts ...RequestOption) (int, error) {
	return s.client.Raw.AddFunctionVersion(ctx, AddFunctionVersionParams{FunctionID: functionID, Body: &request}, opts...)
}

// Check asks for a version's check again (after a failed check); WaitForCheck follows it.
func (s *FunctionsService) Check(ctx context.Context, functionID string, number int, opts ...RequestOption) error {
	return s.client.Raw.RequestFunctionCheck(ctx, RequestFunctionCheckParams{FunctionID: functionID, Number: number}, opts...)
}

// Project answers what a version answers on sample prompts and completions, without a run; request may be nil.
func (s *FunctionsService) Project(ctx context.Context, functionID string, number int, request *ProjectFunctionRequest, opts ...RequestOption) (json.RawMessage, error) {
	return s.client.Raw.ProjectFunctionVersion(ctx, ProjectFunctionVersionParams{FunctionID: functionID, Number: number,
		Body: request}, opts...)
}

// WaitForCheck waits until a version's check is approved (or what options.Until names) and answers the version; it
// answers an *UnexpectedStatusError carrying the version, with its Check.Findings and Check.Note, when the check ends
// rejected or failed, and a *NotFoundError when the function has no such version. It follows the live topic
// function:{id}:detail, reading at its longest interval where that cannot be followed; ending the wait stops the
// waiting only. options may be nil.
func (s *FunctionsService) WaitForCheck(ctx context.Context, functionID string, number int, options *FunctionCheckWaitOptions) (*FunctionVersionView, error) {
	var o FunctionCheckWaitOptions
	if options != nil {
		o = *options
	}
	until := o.Until
	if len(until) == 0 {
		until = []FunctionCheckStatus{FunctionCheckStatusApproved}
	}
	statusOf := func(version *FunctionVersionView) FunctionCheckStatus {
		if version == nil || version.Check == nil {
			return ""
		}
		return version.Check.Status
	}
	ended := func(version *FunctionVersionView) bool {
		return slices.Contains(functionCheckVerdicts, statusOf(version))
	}
	describe := "the check of version " + strconv.Itoa(number) + " of function " + functionID
	spec := WaitSpec[*FunctionVersionView]{
		Read: func(ctx context.Context) (*FunctionVersionView, error) {
			function, err := s.Get(ctx, functionID)
			if err != nil {
				return nil, err
			}
			if function != nil {
				for i := range function.Versions {
					if function.Versions[i].Number == number {
						return &function.Versions[i], nil
					}
				}
			}
			return nil, &NotFoundError{&ErrorInfo{Message: "No version " + strconv.Itoa(number) + " of function " +
				functionID + "."}}
		},
		Done: func(version *FunctionVersionView) bool {
			if o.UntilFunc != nil {
				return o.UntilFunc(version)
			}
			status := statusOf(version)
			return slices.Contains(until, status) || (slices.Contains(until, FunctionCheckTerminal) && ended(version))
		},
		Ended:           ended,
		Status:          func(version *FunctionVersionView) string { return string(statusOf(version)) },
		Describe:        describe,
		OnUpdate:        o.OnUpdate,
		Subscribe:       s.client.topicChanges(TopicFunctionDetail.Pattern, functionID),
		PollInterval:    o.PollInterval,
		MaxPollInterval: o.MaxPollInterval,
	}
	return WaitFor(ctx, spec)
}

// Delete deletes a function.
func (s *FunctionsService) Delete(ctx context.Context, functionID string, opts ...RequestOption) error {
	return s.client.Raw.DeleteFunction(ctx, DeleteFunctionParams{FunctionID: functionID}, opts...)
}
