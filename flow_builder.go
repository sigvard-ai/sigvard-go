package sigvard

import (
	"fmt"
	"slices"
)

// FlowBuilder writes a flow's document: stages in order, each naming the stages it takes from, and the
// flow's settings (its budget among them). It writes the request Flows.Create and Flows.Update take; the platform runs
// the flow, so it outlives the program.
//
//	request, err := sigvard.NewFlow().
//		Name("sft then dpo").
//		BaseModel("Qwen/Qwen3-1.7B").
//		Stage("sft", sigvard.FlowStageSpec{Kind: sigvard.FlowStageKindTrain, Training: training}).
//		Stage("dpo", sigvard.FlowStageSpec{Kind: sigvard.FlowStageKindTrain, After: []string{"sft"}, Training: preference}).
//		Stage("eval", sigvard.FlowStageSpec{Kind: sigvard.FlowStageKindEvaluate, After: []string{"dpo"}, Evaluation: evaluation}).
//		Settings(settings).
//		Build()
//	if err != nil {
//		return err
//	}
//	flow, err := client.Flows.Create(ctx, request)
//
// A step that cannot be taken (a stage key given twice, a stage that takes from one that is not earlier) is kept as
// the builder's error, which Build answers; the steps after it are ignored.
type FlowBuilder struct {
	name     *string
	base     *string
	settings *FlowSettings
	keys     []string
	specs    []FlowStageSpec
	err      error
}

// NewFlow starts a flow's document: NewFlow().Stage(...).Settings(...).Build().
func NewFlow() *FlowBuilder {
	return &FlowBuilder{}
}

// Name sets the flow's name.
func (b *FlowBuilder) Name(name string) *FlowBuilder {
	b.name = &name
	return b
}

// BaseModel sets the model the flow's first stages start from, by its Hub repository (Qwen/Qwen3-1.7B).
func (b *FlowBuilder) BaseModel(hfRepoID string) *FlowBuilder {
	b.base = &hfRepoID
	return b
}

// Stage adds a stage under its key; spec.After names earlier stages only.
func (b *FlowBuilder) Stage(key string, spec FlowStageSpec) *FlowBuilder {
	if b.err != nil {
		return b
	}
	switch {
	case key == "":
		b.err = invalid("A stage needs a key.")
	case slices.Contains(b.keys, key):
		b.err = invalid(fmt.Sprintf("The stage %s is already in the flow.", key))
	default:
		for _, from := range spec.After {
			if !slices.Contains(b.keys, from) {
				b.err = invalid(fmt.Sprintf("The stage %s takes from %s, which is not an earlier stage of the flow.", key, from))
				return b
			}
		}
		b.keys = append(b.keys, key)
		b.specs = append(b.specs, spec)
	}
	return b
}

// Settings sets the flow's settings: its budget, deadline, concurrency, cards, outputs and retention.
func (b *FlowBuilder) Settings(settings FlowSettings) *FlowBuilder {
	b.settings = &settings
	return b
}

// Err answers the first step that could not be taken, nil when none.
func (b *FlowBuilder) Err() error {
	return b.err
}

// Graph answers the flow's graph: its stages with their inputs, laid out by depth where no position was given.
func (b *FlowBuilder) Graph() FlowGraph {
	depth := map[string]int{}
	row := map[int]int{}
	stages := make([]FlowStage, 0, len(b.specs))
	for i, spec := range b.specs {
		key := b.keys[i]
		level := 0
		for _, from := range spec.After {
			level = max(level, depth[from]+1)
		}
		depth[key] = level
		place := row[level]
		row[level] = place + 1
		role := FlowInputRoleModel
		if spec.Kind == FlowStageKindTrain {
			role = FlowInputRoleStartFrom
		}
		inputs := make([]FlowInput, 0, len(spec.After)+len(spec.Inputs))
		for _, from := range spec.After {
			inputs = append(inputs, FlowInput{Role: role, Stage: Ptr(from)})
		}
		inputs = append(inputs, spec.Inputs...)
		name := spec.Name
		if name == "" {
			name = key
		}
		position := spec.Position
		if position == nil {
			position = &FlowPosition{X: float64(level * 280), Y: float64(place * 160)}
		}
		stages = append(stages, FlowStage{
			Key: Ptr(key), Name: Ptr(name), Kind: spec.Kind, Inputs: inputs, Position: position,
			Training: spec.Training, Evaluation: spec.Evaluation, Generation: spec.Generation, Merge: spec.Merge,
			Policy: spec.Policy, Card: spec.Card, Gate: spec.Gate, HandOn: spec.HandOn, Release: spec.Release,
			Data: spec.Data, Review: spec.Review,
		})
	}
	return FlowGraph{Stages: stages, BasePosition: &FlowPosition{X: -280, Y: 0}}
}

// Build answers the request Flows.Create and Flows.Update take, or the builder's error; a flow needs at least one
// stage.
func (b *FlowBuilder) Build() (FlowRequest, error) {
	if b.err != nil {
		return FlowRequest{}, b.err
	}
	if len(b.specs) == 0 {
		return FlowRequest{}, invalid("A flow needs at least one stage.")
	}
	graph := b.Graph()
	return FlowRequest{Name: b.name, BaseModelRepoID: b.base, Graph: &graph, Settings: b.settings}, nil
}
