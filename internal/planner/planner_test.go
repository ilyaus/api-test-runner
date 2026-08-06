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
			RequiredBy: []model.ScenarioRef{{Number: 1}},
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
			RequiredBy: []model.ScenarioRef{{Number: 1}},
		}},
		Scenarios: []model.Scenario{{Number: 1, Method: "POST", PathAndQuery: "/a", Consumes: []string{"VB"}}},
	}
	b := &model.ScenarioFile{
		Path: "B.md",
		Preconditions: []model.Precondition{{
			Variable:   "VA",
			Source:     model.PreconditionSource{ProducerOp: "POST /a", Raw: "`POST /a` Scenario 1"},
			RequiredBy: []model.ScenarioRef{{Number: 1}},
		}},
		Scenarios: []model.Scenario{{Number: 1, Method: "POST", PathAndQuery: "/b", Consumes: []string{"VA"}}},
	}
	_, errs := Build([]*model.ScenarioFile{a, b})
	if len(errs) != 1 || errs[0].Kind != report.KindCycle {
		t.Fatalf("expected one cycle error, got %+v", errs)
	}
}

// levelOf finds the execution level index for the named file/scenario, or -1.
func levelOf(plan Plan, file string, scenario int) int {
	for li, lvl := range plan.Levels {
		for _, n := range lvl {
			if n.File.Path == file && n.Scenario.Number == scenario {
				return li
			}
		}
	}
	return -1
}

// TestBuildOrdersConsumerOmittedFromRequiredBy reproduces the reported bug: a
// scenario references {CREATED_NOTE_ID_1} in its endpoint, but the Required By
// cell for that precondition only lists other scenario numbers. The consumer
// must still be scheduled after the producer instead of racing it in the same
// level.
func TestBuildOrdersConsumerOmittedFromRequiredBy(t *testing.T) {
	prod := producerFile()
	cons := &model.ScenarioFile{
		Path: "PUT-notes-id.md",
		Preconditions: []model.Precondition{{
			Variable: "CREATED_NOTE_ID_1",
			Source: model.PreconditionSource{
				ProducerOp: "POST /notes",
				Raw:        "`POST /notes` Scenario 1 response `.id`",
			},
			// Deliberately omits Scenario 2, mirroring the buggy fixture.
			RequiredBy: []model.ScenarioRef{{Number: 1}, {Number: 3}},
		}},
		Scenarios: []model.Scenario{
			{Number: 1, Method: "PUT", PathAndQuery: "/notes/{CREATED_NOTE_ID_1}", Consumes: []string{"CREATED_NOTE_ID_1"}},
			{Number: 2, Method: "PUT", PathAndQuery: "/notes/{CREATED_NOTE_ID_1}", Consumes: []string{"CREATED_NOTE_ID_1"}},
			{Number: 3, Method: "PUT", PathAndQuery: "/notes/{CREATED_NOTE_ID_1}", Consumes: []string{"CREATED_NOTE_ID_1"}},
		},
	}

	plan, errs := Build([]*model.ScenarioFile{prod, cons})
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %+v", errs)
	}

	prodLevel := levelOf(plan, "POST-notes.md", 1)
	for _, num := range []int{1, 2, 3} {
		consLevel := levelOf(plan, "PUT-notes-id.md", num)
		if consLevel < 0 || prodLevel >= consLevel {
			t.Fatalf("scenario %d (level %d) must run after producer (level %d), even though Required By omitted it", num, consLevel, prodLevel)
		}
	}
}

// TestBuildUnresolvedConsumedVariableWithoutPrecondition verifies a {VARIABLE}
// reference with no matching precondition declaration anywhere fails the plan
// instead of silently running and skipping at execution time.
func TestBuildUnresolvedConsumedVariableWithoutPrecondition(t *testing.T) {
	f := &model.ScenarioFile{
		Path: "GET-notes-id.md",
		Scenarios: []model.Scenario{
			{Number: 1, Method: "GET", PathAndQuery: "/notes/{UNDECLARED_ID}", Consumes: []string{"UNDECLARED_ID"}},
		},
	}
	_, errs := Build([]*model.ScenarioFile{f})
	if len(errs) != 1 || errs[0].Kind != report.KindPrecondition {
		t.Fatalf("expected one precondition error, got %+v", errs)
	}
}

// TestBuildCleanupOwnerRunsAfterPeerConsumers verifies a scenario marked
// "(cleanup owner)" for a variable is ordered after every other consumer of
// that variable, even when declared in a different file with no direct
// Required By relationship to the peer consumer.
func TestBuildCleanupOwnerRunsAfterPeerConsumers(t *testing.T) {
	prod := producerFile()
	update := &model.ScenarioFile{
		Path: "PUT-notes-id.md",
		Preconditions: []model.Precondition{{
			Variable:   "CREATED_NOTE_ID_1",
			Source:     model.PreconditionSource{ProducerOp: "POST /notes", Raw: "`POST /notes` Scenario 1 response `.id`"},
			RequiredBy: []model.ScenarioRef{{Number: 1}},
		}},
		Scenarios: []model.Scenario{
			{Number: 1, Method: "PUT", PathAndQuery: "/notes/{CREATED_NOTE_ID_1}", Consumes: []string{"CREATED_NOTE_ID_1"}},
		},
	}
	cleanup := &model.ScenarioFile{
		Path: "DELETE-notes-id.md",
		Preconditions: []model.Precondition{{
			Variable:      "CREATED_NOTE_ID_1",
			Source:        model.PreconditionSource{ProducerOp: "POST /notes", Raw: "`POST /notes` Scenario 1 response `.id`"},
			RequiredBy:    []model.ScenarioRef{{Number: 1}},
			CleanupOwners: []model.ScenarioRef{{Number: 1}},
		}},
		Scenarios: []model.Scenario{
			{Number: 1, Method: "DELETE", PathAndQuery: "/notes/{CREATED_NOTE_ID_1}", Consumes: []string{"CREATED_NOTE_ID_1"}},
		},
	}

	plan, errs := Build([]*model.ScenarioFile{prod, update, cleanup})
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %+v", errs)
	}

	updateLevel := levelOf(plan, "PUT-notes-id.md", 1)
	cleanupLevel := levelOf(plan, "DELETE-notes-id.md", 1)
	if updateLevel < 0 || cleanupLevel < 0 || updateLevel >= cleanupLevel {
		t.Fatalf("cleanup owner (level %d) must run after peer consumer (level %d)", cleanupLevel, updateLevel)
	}
}

// TestBuildCleanupOwnerScenarioMustExist validates cleanup-owner metadata that
// names a scenario absent from its own file.
func TestBuildCleanupOwnerScenarioMustExist(t *testing.T) {
	prod := producerFile()
	cleanup := &model.ScenarioFile{
		Path: "DELETE-notes-id.md",
		Preconditions: []model.Precondition{{
			Variable:      "CREATED_NOTE_ID_1",
			Source:        model.PreconditionSource{ProducerOp: "POST /notes", Raw: "`POST /notes` Scenario 1 response `.id`"},
			RequiredBy:    []model.ScenarioRef{{Number: 1}},
			CleanupOwners: []model.ScenarioRef{{Number: 2}}, // scenario 2 does not exist
		}},
		Scenarios: []model.Scenario{
			{Number: 1, Method: "DELETE", PathAndQuery: "/notes/{CREATED_NOTE_ID_1}", Consumes: []string{"CREATED_NOTE_ID_1"}},
		},
	}
	_, errs := Build([]*model.ScenarioFile{prod, cleanup})
	if len(errs) != 1 || errs[0].Kind != report.KindPrecondition {
		t.Fatalf("expected one precondition error, got %+v", errs)
	}
}

// TestBuildCleanupOwnerMustConsumeVariable validates cleanup-owner metadata
// naming a real scenario that does not actually reference the variable.
func TestBuildCleanupOwnerMustConsumeVariable(t *testing.T) {
	prod := producerFile()
	cleanup := &model.ScenarioFile{
		Path: "DELETE-notes-id.md",
		Preconditions: []model.Precondition{{
			Variable:      "CREATED_NOTE_ID_1",
			Source:        model.PreconditionSource{ProducerOp: "POST /notes", Raw: "`POST /notes` Scenario 1 response `.id`"},
			RequiredBy:    []model.ScenarioRef{{Number: 1}},
			CleanupOwners: []model.ScenarioRef{{Number: 1}},
		}},
		Scenarios: []model.Scenario{
			// Scenario 1 does not reference {CREATED_NOTE_ID_1} anywhere.
			{Number: 1, Method: "DELETE", PathAndQuery: "/notes/00000000-0000-0000-0000-000000000000"},
		},
	}
	_, errs := Build([]*model.ScenarioFile{prod, cleanup})
	if len(errs) != 1 || errs[0].Kind != report.KindPrecondition {
		t.Fatalf("expected one precondition error, got %+v", errs)
	}
}

// TestBuildCleanupOwnerQualifiedCrossFileReference reproduces the real
// documentation convention where the producer's own file declares a single
// Required By cell naming consumers/owners in other files via a
// "`METHOD /path` Scenario N" qualifier (see
// specs/003-legacy-notes-alignment fixtures under .local/tests/0714). The
// qualified DELETE reference must resolve to the DELETE file's own scenario,
// not the producer's own same-numbered scenario, and must still be ordered
// after the PUT/PATCH peer consumers.
func TestBuildCleanupOwnerQualifiedCrossFileReference(t *testing.T) {
	prod := &model.ScenarioFile{
		Path: "POST-notes.md",
		Preconditions: []model.Precondition{{
			Variable: "CREATED_NOTE_ID_1",
			Source:   model.PreconditionSource{ProducerOp: "POST /notes", Raw: "Scenario 1 response `.id` from `POST /notes`"},
			RequiredBy: []model.ScenarioRef{
				{Op: "PUT /notes/{id}", Number: 1},
				{Op: "PATCH /notes/{id}", Number: 1},
				{Op: "DELETE /notes/{id}", Number: 1},
			},
			CleanupOwners: []model.ScenarioRef{{Op: "DELETE /notes/{id}", Number: 1}},
		}},
		Scenarios: []model.Scenario{
			{Number: 1, Method: "POST", PathAndQuery: "/notes"},
		},
	}
	put := &model.ScenarioFile{
		Path: "PUT-notes-id.md",
		Scenarios: []model.Scenario{
			{Number: 1, Method: "PUT", PathAndQuery: "/notes/{CREATED_NOTE_ID_1}", Consumes: []string{"CREATED_NOTE_ID_1"}},
		},
	}
	patch := &model.ScenarioFile{
		Path: "PATCH-notes-id.md",
		Scenarios: []model.Scenario{
			{Number: 1, Method: "PATCH", PathAndQuery: "/notes/{CREATED_NOTE_ID_1}", Consumes: []string{"CREATED_NOTE_ID_1"}},
		},
	}
	del := &model.ScenarioFile{
		Path: "DELETE-notes-id.md",
		Scenarios: []model.Scenario{
			{Number: 1, Method: "DELETE", PathAndQuery: "/notes/{CREATED_NOTE_ID_1}", Consumes: []string{"CREATED_NOTE_ID_1"}},
		},
	}

	plan, errs := Build([]*model.ScenarioFile{prod, put, patch, del})
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %+v", errs)
	}

	prodLevel := levelOf(plan, "POST-notes.md", 1)
	putLevel := levelOf(plan, "PUT-notes-id.md", 1)
	patchLevel := levelOf(plan, "PATCH-notes-id.md", 1)
	delLevel := levelOf(plan, "DELETE-notes-id.md", 1)

	if prodLevel < 0 || putLevel < 0 || patchLevel < 0 || delLevel < 0 {
		t.Fatalf("expected all scenarios scheduled: prod=%d put=%d patch=%d del=%d", prodLevel, putLevel, patchLevel, delLevel)
	}
	if prodLevel >= putLevel || prodLevel >= patchLevel {
		t.Fatalf("producer (level %d) must precede PUT (level %d) and PATCH (level %d)", prodLevel, putLevel, patchLevel)
	}
	if putLevel >= delLevel || patchLevel >= delLevel {
		t.Fatalf("cleanup owner DELETE (level %d) must run after PUT (level %d) and PATCH (level %d)", delLevel, putLevel, patchLevel)
	}
}
