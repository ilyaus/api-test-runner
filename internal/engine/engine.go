// Package engine orchestrates a run: it gathers scenario files, parses them,
// builds an execution plan from preconditions, executes scenarios (bounded
// concurrency honoring the DAG), and assembles the structured JSON report. It is
// the shared seam consumed by both the CLI and the Lambda entry points.
package engine

import (
	"context"
	"crypto/tls"
	"net/http"
	"time"

	"github.com/ilyaus/api-test-runner/internal/auth"
	"github.com/ilyaus/api-test-runner/internal/model"
	"github.com/ilyaus/api-test-runner/internal/report"
	"github.com/ilyaus/api-test-runner/internal/tokenprovider"
)

// FileInput is an in-memory scenario file (path + raw Markdown content). When
// non-empty, Inputs bypasses filesystem discovery so the Lambda handler can run
// without disk access (constitution: io.Reader-based input).
type FileInput struct {
	Path    string
	Content string
}

// RunInput is the complete, validated input to Run.
type RunInput struct {
	ScenariosPath   string
	Inputs          []FileInput
	BaseURL         string
	Auth            auth.AuthConfig
	TokenProvider   tokenprovider.Config
	MaxParallelism  int
	Timeout         time.Duration
	DryRun          bool
	UseEntitlements bool
	// UseTestHeader adds X-Cat-Development: True to every API request.
	UseTestHeader bool
	// UseSessionId requests a session ID from the token provider and forwards it
	// in the x-cat-session-id header. Requires TokenProvider to be configured.
	UseSessionId bool
	// Domain is sent to the token provider when UseEntitlements is set.
	// Required when UseEntitlements is true.
	Domain string
}

const maxAllowedParallelism = 1000

func (in RunInput) normalized() RunInput {
	if in.MaxParallelism < 1 {
		in.MaxParallelism = 1
	}
	if in.MaxParallelism > maxAllowedParallelism {
		in.MaxParallelism = maxAllowedParallelism
	}
	if in.Timeout <= 0 {
		in.Timeout = 30 * time.Second
	}
	if !in.TokenProvider.IsZero() {
		in.TokenProvider = in.TokenProvider.WithDefaults()
	}
	return in
}

// Run executes the scenarios described by in and returns a structured report. A
// returned error is reserved for unexpected internal faults; expected failure
// modes (input/parse/precondition errors, scenario failures) are captured in the
// report itself (FR-022, FR-023).
func Run(ctx context.Context, in RunInput) (report.RunReport, error) {
	in = in.normalized()
	rep := report.RunReport{BaseURL: in.BaseURL, DryRun: in.DryRun}

	if gerrs := validateInputs(in); len(gerrs) > 0 {
		rep.GlobalErrors = gerrs
		rep.Finalize()
		return rep, nil
	}

	files, gerrs := gatherFiles(in)
	if len(gerrs) > 0 {
		rep.GlobalErrors = gerrs
		rep.Finalize()
		return rep, nil
	}

	if !in.DryRun {
		if gerrs := validateUserTypePlaceholders(files, in.Auth, in.TokenProvider); len(gerrs) > 0 {
			rep.GlobalErrors = gerrs
			rep.Finalize()
			return rep, nil
		}

		if gerrs := validateAuthPlaceholders(files, in.Auth); len(gerrs) > 0 {
			rep.GlobalErrors = gerrs
			rep.Finalize()
			return rep, nil
		}
	}

	if gerrs := validateRequestSubstitutionPlaceholders(files); len(gerrs) > 0 {
		rep.GlobalErrors = gerrs
		rep.Finalize()
		return rep, nil
	}

	// Build the execution plan from declared preconditions (resolvability +
	// acyclicity validated here). Stateless files yield a single level.
	plan, gerrs := buildPlan(files)
	if len(gerrs) > 0 {
		rep.GlobalErrors = gerrs
		rep.Finalize()
		return rep, nil
	}
	if in.DryRun {
		rep.Results = dryRunResults(plan)
		rep.Finalize()
		return rep, nil
	}

	client := &http.Client{
		Timeout:   in.Timeout,
		Transport: insecureSkipVerifyTransport(),
	}
	exec := newExecutor(in, client)
	rep.Results = exec.run(ctx, plan)

	rep.Finalize()
	return rep, nil
}

// dryRunResults returns one validation-only success result per scenario in
// planned execution order. No request details are populated because dry-run mode
// stops before any HTTP execution occurs.
func dryRunResults(plan execPlan) []report.ScenarioResult {
	var results []report.ScenarioResult
	for _, level := range plan.Levels {
		for _, ref := range level {
			results = append(results, report.ScenarioResult{
				File:     ref.file.Path,
				Scenario: ref.scenario.Number,
				Title:    ref.scenario.Title,
				Status:   report.StatusPassed,
			})
		}
	}
	return results
}

// scenarioRef pairs a scenario with its owning file for execution and reporting.
type scenarioRef struct {
	file     *model.ScenarioFile
	scenario *model.Scenario
}

func insecureSkipVerifyTransport() *http.Transport {
	base, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec // test runner explicitly permits internal cert mismatch
		}
	}
	transport := base.Clone()
	transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} //nolint:gosec // test runner explicitly permits internal cert mismatch
	return transport
}
