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
	// Consumes lists the precondition variable names referenced by {VARIABLE}
	// tokens anywhere in this scenario: the endpoint path/query, the request
	// payload, and the expected response body. This drives dependency edges in
	// the execution plan independent of what the Runtime Preconditions table's
	// Required By column happens to list (FR-017, FR-018).
	Consumes []string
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
	Variable string
	Source   PreconditionSource
	// RequiredBy lists the scenarios the Required By cell names as consumers.
	// It is a supplement to (not a substitute for) the runner's inference of
	// consumption from actual {VARIABLE} references (Scenario.Consumes).
	RequiredBy []ScenarioRef
	// CleanupOwners is the subset of RequiredBy references annotated
	// "(cleanup owner)" within their own ";"-separated Required By segment. A
	// cleanup-owner scenario is ordered after every other consumer of
	// Variable (in any file), so destructive cleanup never races an
	// in-progress consumer.
	CleanupOwners []ScenarioRef
	Behavior      RunnerBehavior
}

// ScenarioRef identifies a scenario named in a Required By cell. Op is an
// optional "METHOD /path" qualifier (e.g. from "`DELETE /notes/{id}` Scenario
// 1") used to resolve a reference to a scenario in a different file than the
// one declaring the precondition. Op is empty for a bare "Scenario N" (or
// "Scenarios N, M") reference, which resolves within the declaring file, as
// it always has.
type ScenarioRef struct {
	Op     string
	Number int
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
