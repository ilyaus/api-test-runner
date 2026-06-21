# Core Data Models Spec

```go
package engine

import "time"

// SuiteConfig represents global overrides passed into the runner execution pipeline.
type SuiteConfig struct {
	BaseURLOverride string            `json:"base_url_override"`
	GlobalHeaders   map[string]string `json:"global_headers"`
	AuthTokens      map[string]string `json:"auth_tokens"`   // Key: "<valid_oauth2_token>" -> Value: "Bearer eyJ..."
	Entitlements    map[string]string `json:"entitlements"`  // Key: "<ENTITLEMENTS_USER_1>" -> Value: "encoded-string"
	Timeout         time.Duration     `json:"timeout"`
}

// Precondition represents tracking mappings derived from markdown scenario tables.
type Precondition struct {
	Variable       string `json:"variable"`
	Source         string `json:"source"`
	RequiredBy     string `json:"required_by"`
	RunnerBehavior string `json:"runner_behavior"` // e.g., "Skip dependent scenarios if unavailable"
}

// ExpectedResult maps assertions to run against raw incoming network responses.
type ExpectedResult struct {
	StatusCode      int               `json:"status_code"`
	ReasonPhrase    string            `json:"reason_phrase"`
	ExpectedHeaders map[string]string `json:"expected_headers"`
	ResponseBodyRaw string            `json:"response_body_raw"`
}

// Scenario models an actionable, individual test case context block.
type Scenario struct {
	ID             int            `json:"id"`
	Title          string         `json:"title"`
	Purpose        string         `json:"purpose"`
	Method         string         `json:"method"`
	RawEndpoint    string         `json:"raw_endpoint"`
	PayloadRaw     string         `json:"payload_raw"` // "N/A" or JSON string
	HeadersRaw     string         `json:"headers_raw"` // Raw JSON representation of Headers
	ExpectedResult ExpectedResult `json:"expected_result"`
}

// TestScenarioFile maps a parsed Markdown file's abstract data model tree.
type TestScenarioFile struct {
	FileName       string         `json:"file_name"`
	Method         string         `json:"method"`
	Path           string         `json:"path"`
	SourceContract string         `json:"source_contract"`
	BaseURL        string         `json:"base_url"`
	Preconditions  []Precondition `json:"preconditions"`
	Scenarios      []Scenario     `json:"scenarios"`
}

// AssertionResult registers validation passes/failures inside granular fields.
type AssertionResult struct {
	Target   string `json:"target"` // e.g., "Status", "Header:Content-Type", "Body:.noteId"
	Passed   bool   `json:"passed"`
	Expected string `json:"expected"`
	Actual   string `json:"actual"`
	Error    string `json:"error,omitempty"`
}

// ScenarioExecutionLog catalogs structural runtime trace outputs.
type ScenarioExecutionLog struct {
	ScenarioID     int               `json:"scenario_id"`
	Title          string            `json:"title"`
	Status         string            `json:"status"` // "PASSED", "FAILED", "SKIPPED"
	DurationMs     int64             `json:"duration_ms"`
	SentEndpoint   string            `json:"sent_endpoint"`
	SentHeaders    map[string]string `json:"sent_headers"`
	SentPayload    string            `json:"sent_payload,omitempty"`
	GotStatusCode  int               `json:"got_status_code"`
	GotHeaders     map[string]string `json:"got_headers"`
	GotBody        string            `json:"got_body,omitempty"`
	Assertions     []AssertionResult `json:"assertions"`
}

// FileExecutionReport combines logs belonging to a single markdown execution file.
type FileExecutionReport struct {
	FileName  string                 `json:"file_name"`
	Scenarios []ScenarioExecutionLog `json:"scenarios"`
}

// SuiteFinalReport marks the definitive response object returned by the framework engine.
type SuiteFinalReport struct {
	TotalScenarios int                   `json:"total_scenarios"`
	Passed          int                   `json:"passed"`
	Failed          int                   `json:"failed"`
	Skipped         int                   `json:"skipped"`
	DurationMs      int64                 `json:"duration_ms"`
	Files           []FileExecutionReport `json:"files"`
}