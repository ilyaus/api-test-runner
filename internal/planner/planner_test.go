package planner

import (
	"testing"

	"github.com/ilyaus/api-test-runner/internal/model"
	"github.com/ilyaus/api-test-runner/internal/report"
)

// producerFile is a POST /notes file whose Scenario 1 produces CREATED_NOTE_ID_1.
func producerFile() *model.ScenarioFile {
	return &model.ScenarioFile{
		Path: "POST-notes.md",
		Scenarios: []model.Scenario{
			{Number: 1, Method: "POST", PathAndQuery: "/notes"},
		},
	}
}

// consumerFile is a GET /notes/{id} file declaring CREATED_NOTE_ID_1 sourced
// from POST /notes Scenario 1 and required by its Scenario 1.
func consumerFile() *model.ScenarioFile {
	return &model.ScenarioFile{
		Path: "GET-notes-noteId.md",
		Preconditions: []model.Precondition{{
			Variable: "CREATED_NOTE_ID_1",
			Source: model.PreconditionSource{
				ProducerOp:    "POST /notes",
				ResponseField: ".noteId",
				Raw:           "`POST /notes` Scenario 1 response `.noteId`",
			},
			RequiredBy: []int{1},
			Behavior:   model.SkipIfUnavailable,
		}},
		Scenarios: []model.Scenario{
			{Number: 1, Method: "GET", PathAndQuery: "/notes/{CREATED_NOTE_ID_1}", Consumes: []string{"CREATED_NOTE_ID_1"}},
			{Number: 2, Method: "GET", PathAndQuery: "/notes/00000000-0000-0000-0000-000000000000"},
		},
	}
}

func TestBuildOrdersProducerBeforeConsumer(t *testing.T) {
	prod := producerFile()
	cons := consumerFile()

	plan, errs := Build([]*model.ScenarioFile{cons, prod})
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %+v", errs)
	}
	if len(plan.Levels) < 2 {
		t.Fatalf("expected producer and consumer on different levels, got %d levels", len(plan.Levels))
	}

	prodLevel, consLevel := -1, -1
	for li, lvl := range plan.Levels {
		for _, n := range lvl {
			if n.File.Path == "POST-notes.md" && n.Scenario.Number == 1 {
				prodLevel = li
			}
			if n.File.Path == "GET-notes-noteId.md" && n.Scenario.Number == 1 {
				consLevel = li
			}
		}
	}
	if prodLevel < 0 || consLevel < 0 || prodLevel >= consLevel {
		t.Fatalf("producer (level %d) must precede consumer (level %d)", prodLevel, consLevel)
	}

	// The producer scenario should now declare what it produces.
	if len(prod.Scenarios[0].Produces) != 1 || prod.Scenarios[0].Produces[0].Variable != "CREATED_NOTE_ID_1" {
		t.Fatalf("producer Produces = %+v", prod.Scenarios[0].Produces)
	}
}

func TestBuildStatelessIsSingleLevel(t *testing.T) {
	f := &model.ScenarioFile{
		Path: "GET-health.md",
		Scenarios: []model.Scenario{
			{Number: 1, Method: "GET", PathAndQuery: "/health"},
			{Number: 2, Method: "GET", PathAndQuery: "/ready"},
		},
	}
	plan, errs := Build([]*model.ScenarioFile{f})
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %+v", errs)
	}
	if len(plan.Levels) != 1 || len(plan.Levels[0]) != 2 {
		t.Fatalf("expected one level of two scenarios, got %+v", plan.Levels)
	}
}

func TestBuildUnresolvedPrecondition(t *testing.T) {
	cons := consumerFile() // no producer file provided
	_, errs := Build([]*model.ScenarioFile{cons})
	if len(errs) != 1 || errs[0].Kind != report.KindPrecondition {
		t.Fatalf("expected one precondition error, got %+v", errs)
	}
}

func TestBuildDetectsCycle(t *testing.T) {
	// A produces VA consumed by B; B produces VB consumed by A → cycle.
	a := &model.ScenarioFile{
		Path: "A.md",
		Preconditions: []model.Precondition{{
			Variable:   "VB",
			Source:     model.PreconditionSource{ProducerOp: "POST /b", Raw: "`POST /b` Scenario 1"},
			RequiredBy: []int{1},
		}},
		Scenarios: []model.Scenario{{Number: 1, Method: "POST", PathAndQuery: "/a", Consumes: []string{"VB"}}},
	}
	b := &model.ScenarioFile{
		Path: "B.md",
		Preconditions: []model.Precondition{{
			Variable:   "VA",
			Source:     model.PreconditionSource{ProducerOp: "POST /a", Raw: "`POST /a` Scenario 1"},
			RequiredBy: []int{1},
		}},
		Scenarios: []model.Scenario{{Number: 1, Method: "POST", PathAndQuery: "/b", Consumes: []string{"VA"}}},
	}
	_, errs := Build([]*model.ScenarioFile{a, b})
	if len(errs) != 1 || errs[0].Kind != report.KindCycle {
		t.Fatalf("expected one cycle error, got %+v", errs)
	}
}
