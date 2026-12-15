package sigvard

// FlowStageSpec is one stage as FlowBuilder.Stage takes it: its kind and the parts of its kind (Training, Evaluation,
// Generation, Merge, Release, Data, Review, Gate, Policy, Card, HandOn), with After naming the stages it takes from.
// What is left nil goes as null and the server fills or refuses it.
type FlowStageSpec struct {
	// Kind is what the stage does. Required.
	Kind FlowStageKind
	// Name is the stage's name as the flow page shows it; its key when empty.
	Name string
	// After names the earlier stages this one takes from: a training stage starts from their save (start_from), any
	// other kind takes their model (model). For other roles (reward_model, dataset, teacher, reference) give Inputs.
	After []string
	// Inputs are the stage's inputs as the API takes them, besides those After names.
	Inputs []FlowInput
	// Position is where the stage stands on the canvas; laid out by its depth when nil.
	Position *FlowPosition

	Training   *FlowTraining
	Evaluation *FlowEvaluation
	Generation *FlowGeneration
	Merge      *FlowMerge
	Policy     *FlowStagePolicy
	Card       *FlowStageCard
	Gate       *FlowGate
	HandOn     *FlowHandOn
	Release    *FlowRelease
	Data       *FlowDataPrep
	Review     *FlowReview
}
