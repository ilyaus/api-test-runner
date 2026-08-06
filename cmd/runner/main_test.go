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

func TestRunRejectsInvalidTokenProviderConfigFile(t *testing.T) {
	workdir := t.TempDir()
	scenariosDir := filepath.Join(workdir, "scenarios")
	if err := os.MkdirAll(scenariosDir, 0o755); err != nil {
		t.Fatal(err)
	}

	scenario := `# GET /x - Test Scenarios

Base URL: ` + "`http://documentary`" + `

---

## Scenario 1: smoke

**Purpose:** smoke.

**Endpoint:** ` + "`GET /x`" + `

**Payload:** N/A

**Headers:**

` + "```json" + `
{ "Authorization": "******" }
` + "```" + `

**Expected Result:**

- **Status Code:** 200 OK
- **Response Body:** Empty (no content schema defined)
`
	if err := os.WriteFile(filepath.Join(scenariosDir, "GET-x.md"), []byte(scenario), 0o644); err != nil {
		t.Fatal(err)
	}
	tokenProviderPath := filepath.Join(workdir, "token-provider.json")
	if err := os.WriteFile(tokenProviderPath, []byte(`{`), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exit := run([]string{
		"--scenarios", scenariosDir,
		"--base-url", "http://localhost:8080",
		"--token-provider-config", tokenProviderPath,
	}, &stdout, &stderr)
	if exit != 2 {
		t.Fatalf("exit = %d, stderr = %s, stdout = %s", exit, stderr.String(), stdout.String())
	}

	var rep report.RunReport
	if err := json.Unmarshal(stdout.Bytes(), &rep); err != nil {
		t.Fatalf("stdout is not JSON: %v", err)
	}
	if len(rep.GlobalErrors) != 1 {
		t.Fatalf("global errors = %+v", rep.GlobalErrors)
	}
	if !strings.Contains(rep.GlobalErrors[0].Detail, "cannot load token provider config") {
		t.Fatalf("global error detail = %q", rep.GlobalErrors[0].Detail)
	}
}

func TestRunRequiresExactlyOneAuthenticationConfig(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		args []string
	}{
		{
			name: "neither",
			args: []string{"--scenarios", "scenarios", "--base-url", "http://localhost:8080"},
		},
		{
			name: "both",
			args: []string{
				"--scenarios", "scenarios",
				"--base-url", "http://localhost:8080",
				"--auth-config", "auth.json",
				"--token-provider-config", "token-provider.json",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var stdout bytes.Buffer
			var stderr bytes.Buffer
			if exit := run(tc.args, &stdout, &stderr); exit != 2 {
				t.Fatalf("exit = %d, stderr = %s, stdout = %s", exit, stderr.String(), stdout.String())
			}
			var rep report.RunReport
			if err := json.Unmarshal(stdout.Bytes(), &rep); err != nil {
				t.Fatalf("stdout is not JSON: %v", err)
			}
			if len(rep.GlobalErrors) != 1 ||
				!strings.Contains(rep.GlobalErrors[0].Detail, "exactly one") {
				t.Fatalf("global errors = %+v", rep.GlobalErrors)
			}
		})
	}
}

func TestRunDryRunDoesNotRequireOrLoadRuntimeConfiguration(t *testing.T) {
	workdir := t.TempDir()
	scenariosDir := filepath.Join(workdir, "scenarios")
	if err := os.MkdirAll(scenariosDir, 0o755); err != nil {
		t.Fatal(err)
	}
	scenario := `# GET /x - Test Scenarios

Base URL: ` + "`http://documentary`" + `

---

## Scenario 1: validate only

**Purpose:** Validate the scenario without runtime configuration.

**Endpoint:** ` + "`GET /x`" + `

**Payload:** N/A

**Headers:**

` + "```json" + `
{ "Authorization": "<missing_token>" }
` + "```" + `

**Expected Result:**

- **Status Code:** 200 OK
- **Response Body:** Empty (no content schema defined)
`
	if err := os.WriteFile(filepath.Join(scenariosDir, "GET-x.md"), []byte(scenario), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exit := run([]string{
		"--scenarios", scenariosDir,
		"--auth-config", filepath.Join(workdir, "missing-auth.json"),
		"--token-provider-config", filepath.Join(workdir, "missing-token-provider.json"),
		"--dry-run",
	}, &stdout, &stderr)
	if exit != 0 {
		t.Fatalf("exit = %d, stderr = %s, stdout = %s", exit, stderr.String(), stdout.String())
	}

	var rep report.RunReport
	if err := json.Unmarshal(stdout.Bytes(), &rep); err != nil {
		t.Fatalf("stdout is not JSON: %v", err)
	}
	if !rep.DryRun || rep.Outcome != report.OutcomeSuccess || rep.Summary.Total != 1 {
		t.Fatalf("unexpected report: %+v", rep)
	}
}
