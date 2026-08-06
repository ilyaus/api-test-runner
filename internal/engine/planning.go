package engine

import (
	"github.com/ilyaus/api-test-runner/internal/model"
	"github.com/ilyaus/api-test-runner/internal/planner"
	"github.com/ilyaus/api-test-runner/internal/report"
)

// planFromDAG builds execution levels from declared preconditions using the
// planner: it validates single-producer resolvability (FR-019), detects cycles
// (FR-020), and emits topologically ordered levels (FR-018). Stateless files
// collapse to a single level. As a side effect, producer scenarios are annotated
// with the values they Produce, which the executor captures at runtime.
func planFromDAG(files []*parsedFile) (execPlan, []report.GlobalError) {
	modelFiles := make([]*model.ScenarioFile, len(files))
	for i := range files {
		modelFiles[i] = &files[i].File
	}

	plan, gerrs := planner.Build(modelFiles)
	if len(gerrs) > 0 {
		return execPlan{}, gerrs
	}

	levels := make([][]scenarioRef, len(plan.Levels))
	for li, lvl := range plan.Levels {
		refs := make([]scenarioRef, len(lvl))
		for i, n := range lvl {
			refs[i] = scenarioRef{file: n.File, scenario: n.Scenario}
		}
		levels[li] = refs
	}
	return execPlan{Levels: levels}, nil
}
