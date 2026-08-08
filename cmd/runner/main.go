// Command runner is the CLI entry point for the API Test Runner. It parses
// flags, builds an engine.RunInput, executes the run, conditionally persists
// report artifacts, writes the structured run report to stdout, and sets the
// process exit code per contracts/cli.md.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/ilyaus/api-test-runner/internal/auth"
	"github.com/ilyaus/api-test-runner/internal/engine"
	"github.com/ilyaus/api-test-runner/internal/report"
	"github.com/ilyaus/api-test-runner/internal/tokenprovider"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("api-test-runner", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var (
		scenarios    = fs.String("scenarios", "", "required: path to a scenario file or directory (recursively discovered)")
		baseURL      = fs.String("base-url", "", "required unless --dry-run: target REST API base URL (authoritative)")
		authConfig   = fs.String("auth-config", "", "required unless --dry-run or --token-provider-config is used: path to auth config JSON")
		tokenConfig  = fs.String("token-provider-config", "", "required unless --dry-run or --auth-config is used: path to token provider config JSON")
		maxParallel  = fs.Int("max-parallelism", 8, "bound for concurrent independent scenarios (min 1)")
		timeout      = fs.Duration("timeout", 30*time.Second, "per-request timeout (Go duration syntax)")
		dryRun       = fs.Bool("dry-run", false, "validate parsing and execution planning without sending HTTP requests")
		entitlements = fs.Bool("use-entitlements", false, "send resolved entitlements in x-cat-entitlements instead of Authorization")
		useTestHdr   = fs.Bool("use-test-header", false, "add X-Cat-Development: True to every API request")
		useSessionId = fs.Bool("use-session-id", false, "request session ID from token provider and include in x-cat-session-id header; requires --token-provider-config")
		domain       = fs.String("domain", "", "domain sent to token provider for entitlements; required when --use-entitlements is used")
	)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if !*dryRun && (*authConfig == "") == (*tokenConfig == "") {
		return emit(stdout, report.RunReport{
			Outcome: report.OutcomeFailure,
			GlobalErrors: []report.GlobalError{{
				Kind:   report.KindInput,
				Detail: "exactly one of --auth-config or --token-provider-config is required",
			}},
		})
	}

	in := engine.RunInput{
		ScenariosPath:   *scenarios,
		BaseURL:         *baseURL,
		MaxParallelism:  *maxParallel,
		Timeout:         *timeout,
		DryRun:          *dryRun,
		UseEntitlements: *entitlements,
		UseTestHeader:   *useTestHdr,
		UseSessionId:    *useSessionId,
		Domain:          *domain,
	}

	if !*dryRun && *authConfig != "" {
		cfg, err := auth.LoadFile(*authConfig)
		if err != nil {
			return emit(stdout, report.RunReport{
				Outcome: report.OutcomeFailure,
				DryRun:  *dryRun,
				Summary: report.RunSummary{},
				Results: []report.ScenarioResult{},
				GlobalErrors: []report.GlobalError{{
					Kind:   report.KindInput,
					File:   *authConfig,
					Detail: "cannot load auth config: " + err.Error(),
				}},
			})
		}
		in.Auth = cfg
	}
	if !*dryRun && *tokenConfig != "" {
		cfg, err := tokenprovider.LoadFile(*tokenConfig)
		if err != nil {
			return emit(stdout, report.RunReport{
				Outcome: report.OutcomeFailure,
				DryRun:  *dryRun,
				Summary: report.RunSummary{},
				Results: []report.ScenarioResult{},
				GlobalErrors: []report.GlobalError{{
					Kind:   report.KindInput,
					File:   *tokenConfig,
					Detail: "cannot load token provider config: " + err.Error(),
				}},
			})
		}
		in.TokenProvider = cfg
	}

	rep, err := engine.Run(context.Background(), in)
	if err != nil {
		fmt.Fprintln(stderr, "internal error:", err)
		return 2
	}
	return emit(stdout, rep)
}

// emit writes the structured CLI run report to stdout and returns the process
// exit code: 0 success, 1 scenario failure, 2 global or report-persistence
// failure.
func emit(stdout io.Writer, rep report.RunReport) int {
	return emitAt(stdout, rep, time.Now().UTC())
}

func emitAt(stdout io.Writer, rep report.RunReport, now time.Time) int {
	if len(rep.GlobalErrors) > 0 {
		_ = report.EncodeJSON(stdout, report.PrintableASCIIReport(rep), true)
		return 2
	}
	if rep.DryRun {
		_ = report.EncodeJSON(stdout, report.PrintableASCIIReport(rep), true)
		if rep.Outcome == report.OutcomeSuccess {
			return 0
		}
		return 1
	}

	artifacts, err := report.WriteArtifacts(report.ReportRoot, now, rep)
	if err != nil {
		rep = rep.WithReportError(err)
		_ = report.EncodeJSON(stdout, report.PrintableASCIIReport(rep), true)
		return 2
	}

	rep = rep.WithArtifacts(artifacts)
	_ = report.EncodeJSON(stdout, report.PrintableASCIIReport(rep), true)
	switch {
	case rep.Outcome == report.OutcomeSuccess:
		return 0
	default:
		return 1
	}
}
