// Package report defines the structured JSON report emitted by the runner and
// the helpers for computing the overall run outcome. JSON tags mirror
// contracts/report.schema.json.
package report

// Outcome values for a run.
const (
	OutcomeSuccess = "success"
	OutcomeFailure = "failure"
)

// Scenario status values.
const (
	StatusPassed  = "passed"
	StatusFailed  = "failed"
	StatusSkipped = "skipped"
)

// GlobalError kinds.
const (
	KindInput        = "input"
	KindParse        = "parse"
	KindPrecondition = "precondition"
	KindCycle        = "cycle"
)

// AssertionDiff kinds.
const (
	DiffStatus = "status"
	DiffHeader = "header"
	DiffBody   = "body"
)

// RunReport is the top-level structured JSON output.
type RunReport struct {
	Outcome          string            `json:"outcome"`
	DryRun           bool              `json:"dryRun,omitempty"`
	BaseURL          string            `json:"baseUrl,omitempty"`
	Summary          RunSummary        `json:"summary"`
	Results          []ScenarioResult  `json:"results"`
	GlobalErrors     []GlobalError     `json:"globalErrors,omitempty"`
	ReportDirectory  string            `json:"reportDirectory,omitempty"`
	SummaryCSVPath   string            `json:"summaryCsvPath,omitempty"`
	DetailedJSONPath string            `json:"detailedJsonPath,omitempty"`
	ReportError      *ReportWriteError `json:"reportError,omitempty"`
}

// RunSummary holds the aggregate counts across all scenarios.
type RunSummary struct {
	Total   int `json:"total"`
	Passed  int `json:"passed"`
	Failed  int `json:"failed"`
	Skipped int `json:"skipped"`
}

// ScenarioResult is the outcome of executing a single scenario.
type ScenarioResult struct {
	File           string          `json:"file"`
	Scenario       int             `json:"scenario"`
	Title          string          `json:"title,omitempty"`
	Status         string          `json:"status"`
	SkipReason     string          `json:"skipReason,omitempty"`
	Request        *RequestEcho    `json:"request,omitempty"`
	Expected       *ResponseEcho   `json:"expected,omitempty"`
	Actual         *ResponseEcho   `json:"actual,omitempty"`
	Diffs          []AssertionDiff `json:"diffs,omitempty"`
	TransportError string          `json:"transportError,omitempty"`
	TokenError     string          `json:"tokenError,omitempty"`
}

// RequestEcho echoes the request as sent (full header values; v1 does not redact).
type RequestEcho struct {
	Method  string            `json:"method,omitempty"`
	URL     string            `json:"url,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    interface{}       `json:"body,omitempty"`
}

// ResponseEcho summarizes a response (expected or actual).
type ResponseEcho struct {
	StatusCode int               `json:"statusCode,omitempty"`
	Headers    map[string]string `json:"headers,omitempty"`
	Body       interface{}       `json:"body,omitempty"`
}

// AssertionDiff records a single assertion mismatch.
type AssertionDiff struct {
	Kind     string `json:"kind"`
	Path     string `json:"path,omitempty"`
	Expected string `json:"expected"`
	Actual   string `json:"actual"`
}

// GlobalError records a run-aborting error.
type GlobalError struct {
	Kind   string `json:"kind"`
	File   string `json:"file,omitempty"`
	Detail string `json:"detail"`
}

// Outcome computes the overall run outcome: success only if there are no global
// errors and no scenario failed (FR-023).
func (r *RunReport) ComputeOutcome() string {
	if len(r.GlobalErrors) > 0 || r.Summary.Failed > 0 {
		return OutcomeFailure
	}
	return OutcomeSuccess
}

// Finalize recomputes Summary counts from Results and sets Outcome accordingly.
func (r *RunReport) Finalize() {
	if r.Results == nil {
		r.Results = []ScenarioResult{}
	}
	r.Summary = RunSummary{}
	for _, res := range r.Results {
		r.Summary.Total++
		switch res.Status {
		case StatusPassed:
			r.Summary.Passed++
		case StatusFailed:
			r.Summary.Failed++
		case StatusSkipped:
			r.Summary.Skipped++
		}
	}
	r.Outcome = r.ComputeOutcome()
}
