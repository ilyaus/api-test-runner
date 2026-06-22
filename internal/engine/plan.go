package engine

import (
	"github.com/ilyaus/api-test-runner/internal/model"
	"github.com/ilyaus/api-test-runner/internal/report"
)

// parsedFile wraps a parsed scenario file with any planner-computed metadata.
type parsedFile struct {
	File model.ScenarioFile
}

// execPlan is the ordered set of execution levels. Scenarios within a level are
// independent and may run concurrently; levels run in order so a consumer always
// runs after its producers.
type execPlan struct {
	Levels [][]scenarioRef
}

// buildPlan constructs the execution plan from parsed files using the
// precondition DAG (resolvability + cycle detection + topological levels).
func buildPlan(files []*parsedFile) (execPlan, []report.GlobalError) {
	return planFromDAG(files)
}
