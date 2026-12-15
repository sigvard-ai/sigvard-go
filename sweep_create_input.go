package sigvard

// CreateSweepInput is what Sweeps.Create needs: the run whose settings it varies and its spending limits, named by the
// caller: CapUsd, the most the whole sweep may cost, and its deadline, DeadlineHours or NoDeadline said
// explicitly. The other fields are those of the API's CreateSweepRequest, nil when not given.
type CreateSweepInput struct {
	// BaseRunID is the run whose settings the sweep varies. Required.
	BaseRunID string
	// CapUsd is the most the whole sweep may cost over every trial, in US dollars. Required.
	CapUsd *float64
	// DeadlineHours is the hours after its start by which the sweep ends. Give it or NoDeadline.
	DeadlineHours *float64
	// NoDeadline says the sweep has no deadline (sent as deadlineHours null).
	NoDeadline bool

	Name        *string
	Strategy    *SweepStrategy
	Dimensions  []SweepDimension
	Seed        *int
	Trials      *int
	Objective   *SweepObjective
	Pruning     *SweepPruning
	Concurrency *int
}
