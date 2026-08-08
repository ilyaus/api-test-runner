package engine

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"

	"github.com/ilyaus/api-test-runner/internal/assert"
	"github.com/ilyaus/api-test-runner/internal/httpexec"
	"github.com/ilyaus/api-test-runner/internal/model"
	"github.com/ilyaus/api-test-runner/internal/report"
	"github.com/ilyaus/api-test-runner/internal/state"
	"github.com/ilyaus/api-test-runner/internal/tokenprovider"
)

// executor runs an execution plan, sharing one HTTP client and one runtime state
// store across all scenarios of a run.
type executor struct {
	in          RunInput
	client      *http.Client
	tokenClient *tokenprovider.Client
	state       *state.RuntimeState
}

func newExecutor(in RunInput, client *http.Client) *executor {
	var tokenClient *tokenprovider.Client
	if in.TokenProvider.Enabled() {
		tokenClient = tokenprovider.NewClient(in.TokenProvider)
	}
	return &executor{in: in, client: client, tokenClient: tokenClient, state: state.New()}
}

// run executes each level in order; scenarios within a level run concurrently,
// bounded by MaxParallelism (FR-018a). Results preserve input order.
func (e *executor) run(ctx context.Context, plan execPlan) []report.ScenarioResult {
	var results []report.ScenarioResult
	for _, level := range plan.Levels {
		results = append(results, e.runLevel(ctx, level)...)
	}
	return results
}

func (e *executor) runLevel(ctx context.Context, refs []scenarioRef) []report.ScenarioResult {
	results := make([]report.ScenarioResult, len(refs))
	sem := make(chan struct{}, e.in.MaxParallelism)
	var wg sync.WaitGroup
	for i := range refs {
		wg.Add(1)
		go func(i int, ref scenarioRef) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			results[i] = e.executeScenario(ctx, ref)
		}(i, refs[i])
	}
	wg.Wait()
	return results
}

func (e *executor) executeScenario(ctx context.Context, ref scenarioRef) report.ScenarioResult {
	s := ref.scenario
	res := report.ScenarioResult{File: ref.file.Path, Scenario: s.Number, Title: s.Title}

	// Interpolate runtime {VARIABLE} tokens in the request and expected result;
	// skip dependents whose preconditions are unavailable because a producer
	// failed or did not run (US3, FR-021).
	pathQuery, body, expected, reason, ok := e.resolveDynamic(s)
	if !ok {
		res.Status = report.StatusSkipped
		res.SkipReason = reason
		res.Expected = expectedEcho(s.Expected)
		return res
	}

	headers, tokenErr, gerr := e.resolveHeaders(ctx, s)
	if tokenErr != "" {
		res.Status = report.StatusFailed
		res.TokenError = tokenErr
		res.Expected = expectedEcho(expected)
		return res
	}
	if gerr != nil {
		res.Status = report.StatusFailed
		res.TransportError = gerr.Detail
		res.Expected = expectedEcho(expected)
		return res
	}

	url := httpexec.BuildURL(e.in.BaseURL, pathQuery)

	res.Request = &report.RequestEcho{Method: s.Method, URL: url, Headers: headers, Body: bodySummary(body)}
	res.Expected = expectedEcho(expected)

	resp, err := httpexec.Do(ctx, e.client, httpexec.Request{
		Method:  s.Method,
		URL:     url,
		Headers: headers,
		Body:    body,
	})
	if err != nil {
		res.Status = report.StatusFailed
		res.TransportError = err.Error()
		return res
	}

	res.Actual = &report.ResponseEcho{
		StatusCode: resp.StatusCode,
		Headers:    resp.Headers,
		Body:       bodySummary(resp.Body),
	}

	diffs := assert.Assert(expected, resp)
	res.Diffs = diffs
	if len(diffs) == 0 {
		res.Status = report.StatusPassed
		e.capture(ref, resp)
	} else {
		res.Status = report.StatusFailed
	}
	return res
}

// expectedEcho renders a resolved ExpectedResult for the report. Callers pass
// the runtime-resolved expectation so captured {VARIABLE} values (not literal
// tokens) appear in both the assertion and the report.
func expectedEcho(exp model.ExpectedResult) *report.ResponseEcho {
	echo := &report.ResponseEcho{StatusCode: exp.StatusCode, Headers: exp.Headers}
	if exp.Body != nil {
		echo.Body = bodySummary([]byte(*exp.Body))
	}
	return echo
}

// bodySummary decodes a JSON body for the report; non-JSON bodies are echoed as
// a (possibly truncated) string.
func bodySummary(b []byte) interface{} {
	if len(b) == 0 {
		return nil
	}
	var v interface{}
	if err := json.Unmarshal(b, &v); err != nil {
		s := string(b)
		if len(s) > 500 {
			s = s[:500] + "…"
		}
		return s
	}
	return v
}
