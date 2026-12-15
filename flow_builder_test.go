package sigvard

import (
	"reflect"
	"strings"
	"testing"
)

// The Go form of the flow() part of the TypeScript SDK's test/flowsAndRecipes.test.ts (roadmap item F50.5).

func TestFlowBuilderWritesTheStagesWithTheirInputsLaidOutByDepthAndTheSettings(t *testing.T) {
	settings := FlowSettings{BudgetUsd: Ptr(50.0), DeadlineHours: Ptr(24.0), Concurrency: 1}
	evaluation := &FlowEvaluation{Suites: []string{"mmlu"}}
	request, err := NewFlow().
		Name("sft then dpo").
		BaseModel("Qwen/Qwen3-1.7B").
		Stage("sft", FlowStageSpec{Kind: FlowStageKindTrain}).
		Stage("dpo", FlowStageSpec{Kind: FlowStageKindTrain, After: []string{"sft"}, Name: "Preference"}).
		Stage("eval", FlowStageSpec{Kind: FlowStageKindEvaluate, After: []string{"sft", "dpo"}, Evaluation: evaluation}).
		Stage("gen", FlowStageSpec{Kind: FlowStageKindGenerate, Inputs: []FlowInput{{Role: FlowInputRoleRewardModel, Stage: Ptr("sft")}}}).
		Settings(settings).
		Build()
	if err != nil {
		t.Fatal(err)
	}
	mustEqual(t, *request.Name, "sft then dpo", "name")
	mustEqual(t, *request.BaseModelRepoID, "Qwen/Qwen3-1.7B", "base model")
	if !reflect.DeepEqual(*request.Settings, settings) {
		t.Fatalf("settings %+v", *request.Settings)
	}
	stages := request.Graph.Stages
	var got []string
	for _, stage := range stages {
		got = append(got, *stage.Key+"/"+*stage.Name+"/"+string(stage.Kind))
	}
	mustLines(t, got, []string{"sft/sft/train", "dpo/Preference/train", "eval/eval/evaluate", "gen/gen/generate"})
	inputs := func(stage FlowStage) []string {
		var out []string
		for _, input := range stage.Inputs {
			out = append(out, string(input.Role)+":"+*input.Stage)
		}
		return out
	}
	mustLines(t, inputs(stages[0]), nil)
	mustLines(t, inputs(stages[1]), []string{"start_from:sft"})
	mustLines(t, inputs(stages[2]), []string{"model:sft", "model:dpo"})
	mustLines(t, inputs(stages[3]), []string{"reward_model:sft"})
	var positions []FlowPosition
	for _, stage := range stages {
		positions = append(positions, *stage.Position)
	}
	if !reflect.DeepEqual(positions, []FlowPosition{{X: 0, Y: 0}, {X: 280, Y: 0}, {X: 560, Y: 0}, {X: 0, Y: 160}}) {
		t.Fatalf("positions %v", positions)
	}
	if stages[2].Evaluation != evaluation || stages[0].Training != nil {
		t.Fatal("the stages' parts")
	}
	mustEqual(t, *request.Graph.BasePosition, FlowPosition{X: -280, Y: 0}, "base position")
}

func TestFlowBuilderRefusesAnUnknownOrLaterStageAKeyTwiceAndAnEmptyFlow(t *testing.T) {
	_, err := NewFlow().Stage("dpo", FlowStageSpec{Kind: FlowStageKindTrain, After: []string{"sft"}}).Build()
	mustRefuse(t, err, "not an earlier stage")
	builder := NewFlow().Stage("a", FlowStageSpec{Kind: FlowStageKindTrain}).Stage("a", FlowStageSpec{Kind: FlowStageKindTrain})
	if builder.Err() == nil || !strings.Contains(builder.Err().Error(), "already") {
		t.Fatalf("a key twice: %v", builder.Err())
	}
	_, err = NewFlow().Build()
	mustRefuse(t, err, "at least one stage")
	_, err = NewFlow().Stage("", FlowStageSpec{Kind: FlowStageKindTrain}).Build()
	mustRefuse(t, err, "needs a key")
}
