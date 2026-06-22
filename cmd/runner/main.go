// Command runner is the CLI entry point for the API Test Runner. It parses
// flags, builds an engine.RunInput, executes the run, writes the JSON report to
// stdout, and sets the process exit code per contracts/cli.md.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/ilyaus/api-test-runner/internal/auth"
	"github.com/ilyaus/api-test-runner/internal/engine"
	"github.com/ilyaus/api-test-runner/internal/report"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr *os.File) int {
	fs := flag.NewFlagSet("api-test-runner", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var (
		scenarios   = fs.String("scenarios", "", "required: path to a scenario file or directory (recursively discovered)")
		baseURL     = fs.String("base-url", "", "required: target REST API base URL (authoritative)")
		authConfig  = fs.String("auth-config", "", "required: path to auth config JSON")
		maxParallel = fs.Int("max-parallelism", 8, "bound for concurrent independent scenarios (min 1)")
		timeout     = fs.Duration("timeout", 30*time.Second, "per-request timeout (Go duration syntax)")
	)
	if err := fs.Parse(args); err != nil {
		return 2
	}

	in := engine.RunInput{
		ScenariosPath:  *scenarios,
		BaseURL:        *baseURL,
		MaxParallelism: *maxParallel,
		Timeout:        *timeout,
	}

	if *authConfig != "" {
		cfg, err := auth.LoadFile(*authConfig)
		if err != nil {
			return emit(stdout, report.RunReport{
				Outcome:      report.OutcomeFailure,
				Summary:      report.RunSummary{},
				Results:      []report.ScenarioResult{},
				GlobalErrors: []report.GlobalError{{Kind: report.KindInput, File: *authConfig, Detail: "cannot load auth config: " + err.Error()}},
			})
		}
		in.Auth = cfg
	}

	rep, err := engine.Run(context.Background(), in)
	if err != nil {
		fmt.Fprintln(stderr, "internal error:", err)
		return 2
	}
	return emit(stdout, rep)
}

// emit writes the report as a single JSON document to stdout and returns the
// process exit code: 0 success, 1 scenario failure, 2 aborted with global errors.
func emit(stdout *os.File, rep report.RunReport) int {
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(rep)
	switch {
	case len(rep.GlobalErrors) > 0:
		return 2
	case rep.Outcome == report.OutcomeSuccess:
		return 0
	default:
		return 1
	}
}
