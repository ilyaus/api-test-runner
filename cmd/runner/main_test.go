package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ilyaus/api-test-runner/internal/report"
)

func TestEmitPreservesExitCodesAndStructuredOutput(t *testing.T) {
	now := time.Date(2026, 6, 23, 11, 15, 0, 0, time.UTC)
	oldwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	workdir := t.TempDir()
	if err := os.Chdir(workdir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldwd) })

	cases := []struct {
		name string
		rep  report.RunReport
		want int
	}{
		{
			name: "success",
			rep:  report.RunReport{Outcome: report.OutcomeSuccess, Summary: report.RunSummary{Total: 1, Passed: 1}, Results: []report.ScenarioResult{{Status: report.StatusPassed}}},
			want: 0,
		},
		{
			name: "scenario failure",
			rep:  report.RunReport{Outcome: report.OutcomeFailure, Summary: report.RunSummary{Total: 1, Failed: 1}, Results: []report.ScenarioResult{{Status: report.StatusFailed}}},
			want: 1,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var stdout bytes.Buffer
			if got := emitAt(&stdout, tc.rep, now); got != tc.want {
				t.Fatalf("exit = %d, want %d", got, tc.want)
			}
			var out report.RunReport
			if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
				t.Fatalf("stdout is not JSON: %v\n%s", err, stdout.String())
			}
			if out.DryRun != tc.rep.DryRun {
				t.Fatalf("dryRun = %v, want %v", out.DryRun, tc.rep.DryRun)
			}
			if out.ReportDirectory == "" || out.SummaryCSVPath == "" || out.DetailedJSONPath == "" {
				t.Fatalf("structured output missing report paths: %+v", out)
			}
			if len(out.Results) != len(tc.rep.Results) {
				t.Fatalf("results length = %d, want %d", len(out.Results), len(tc.rep.Results))
			}
		})
	}
}

func TestEmitGlobalErrorIsStructuredAndDoesNotEscapeAngles(t *testing.T) {
	var stdout bytes.Buffer
	rep := report.RunReport{
		Outcome:      report.OutcomeFailure,
		GlobalErrors: []report.GlobalError{{Kind: report.KindInput, Detail: "expected <string>"}},
	}

	if got := emitAt(&stdout, rep, time.Date(2026, 6, 23, 11, 15, 0, 0, time.UTC)); got != 2 {
		t.Fatalf("exit = %d, want 2", got)
	}
	if strings.Contains(stdout.String(), `\u003c`) || strings.Contains(stdout.String(), `\u003e`) {
		t.Fatalf("stdout escaped angle brackets: %s", stdout.String())
	}
	var out report.RunReport
	if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
		t.Fatalf("stdout is not JSON: %v", err)
	}
	if len(out.GlobalErrors) != 1 {
		t.Fatalf("missing global errors: %+v", out)
	}
	if out.ReportDirectory != "" || out.SummaryCSVPath != "" || out.DetailedJSONPath != "" {
		t.Fatalf("global-error output advertised report paths: %+v", out)
	}
	if _, err := os.Stat("reports"); !os.IsNotExist(err) {
		t.Fatalf("global-error emit created reports directory, err=%v", err)
	}
}

func TestEmitReportDirectoryCreationFailure(t *testing.T) {
	oldwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	workdir := t.TempDir()
	if err := os.Chdir(workdir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldwd) })

	if err := os.WriteFile(filepath.Join(workdir, "reports"), []byte("blocking file"), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout bytes.Buffer
	rep := report.RunReport{Outcome: report.OutcomeSuccess, Summary: report.RunSummary{Total: 1, Passed: 1}, Results: []report.ScenarioResult{{Status: report.StatusPassed}}}
	if got := emitAt(&stdout, rep, time.Date(2026, 6, 23, 11, 15, 0, 0, time.UTC)); got != 2 {
		t.Fatalf("exit = %d, want 2", got)
	}
	var out report.RunReport
	if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, stdout.String())
	}
	if out.ReportError == nil || out.ReportError.Operation != report.OperationCreateDirectory {
		t.Fatalf("missing report directory error: %+v", out)
	}
	if out.ReportDirectory != "" || out.SummaryCSVPath != "" || out.DetailedJSONPath != "" {
		t.Fatalf("unexpected report paths for write error: %+v", out)
	}
}
