// Package model defines the core domain structures produced by the Markdown
// compilation layer. These types intentionally contain no net/http imports,
// preserving the compile-layer vs. network-layer decoupling mandated by the
// project constitution.
package model

import "encoding/json"

// RunnerBehavior describes what the runner does with a dependent scenario when a
// declared precondition value is unavailable.
type RunnerBehavior int

const (
	// SkipIfUnavailable skips dependent scenarios if the value is unavailable.
	SkipIfUnavailable RunnerBehavior = iota
	// UseSetupResource creates a setup resource (create then mutate).
	UseSetupResource
	// FetchLive fetches the value live before the request.
	FetchLive
	// UseNullUUID uses a null UUID for intentional not-found scenarios.
	UseNullUUID
)

// String renders a RunnerBehavior for diagnostics.
func (b RunnerBehavior) String() string {
	switch b {
	case SkipIfUnavailable:
		return "SkipIfUnavailable"
	case UseSetupResource:
		return "UseSetupResource"
	case FetchLive:
		return "FetchLive"
	case UseNullUUID:
		return "UseNullUUID"
	default:
		return "Unknown"
	}
}

// ScenarioFile is a single Markdown document conforming to the API scenario
// template.
type ScenarioFile struct {
	Path               string
	Title              string
	Source             string
	DocumentaryBaseURL string
	Preconditions      []Precondition
	Scenarios          []Scenario
}

// Scenario is an individual test case parsed from a ScenarioFile.
type Scenario struct {
	Number       int
	Title        string
	Purpose      string
	Method       string
	PathAndQuery string
	Payload      *json.RawMessage
	Headers      map[string]string
	Expected     ExpectedResult
	Produces     []ProducedValue
	Consumes     []string
}

// ExpectedResult captures the expected response assertions for a scenario.
type ExpectedResult struct {
	StatusCode   int
	ReasonPhrase string
	Headers      map[string]string
	Body         *json.RawMessage
	BodyIsEmpty  bool
}

// Precondition is a declared cross-scenario dependency parsed from the optional
// runtime-preconditions table.
type Precondition struct {
	Variable   string
	Source     PreconditionSource
	RequiredBy []int
	Behavior   RunnerBehavior
}

// PreconditionSource describes where a precondition value comes from.
type PreconditionSource struct {
	ProducerOp    string
	ResponseField string
	IsHeader      bool
	SetupOnly     bool
	Raw           string
}

// ProducedValue is a runtime value a scenario emits for consumption by
// dependent scenarios.
type ProducedValue struct {
	Variable      string
	ResponseField string
	IsHeader      bool
}
