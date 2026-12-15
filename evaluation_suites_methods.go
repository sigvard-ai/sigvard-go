package sigvard

import "context"

// The methods of client.Evaluation.Suites, the Go form of the TypeScript SDK's
// EvaluationSuitesResource: the organization's evaluation suites, which flows' evaluation stages and scorings run.

// List answers the suites, built-in and the organization's.
func (s *EvaluationSuitesService) List(ctx context.Context, opts ...RequestOption) ([]EvaluationSuiteView, error) {
	return s.client.Raw.ListEvaluationSuites(ctx, opts...)
}

// Define defines a suite.
func (s *EvaluationSuitesService) Define(ctx context.Context, suite EvaluationSuiteRequest, opts ...RequestOption) (*EvaluationSuiteView, error) {
	return s.client.Raw.DefineEvaluationSuite(ctx, DefineEvaluationSuiteParams{Body: &suite}, opts...)
}

// Revise writes a suite's next version.
func (s *EvaluationSuitesService) Revise(ctx context.Context, id string, suite EvaluationSuiteRequest, opts ...RequestOption) (*EvaluationSuiteView, error) {
	return s.client.Raw.ReviseEvaluationSuite(ctx, ReviseEvaluationSuiteParams{ID: id, Body: &suite}, opts...)
}

// Delete deletes a suite.
func (s *EvaluationSuitesService) Delete(ctx context.Context, id string, opts ...RequestOption) error {
	return s.client.Raw.DeleteEvaluationSuite(ctx, DeleteEvaluationSuiteParams{ID: id}, opts...)
}
