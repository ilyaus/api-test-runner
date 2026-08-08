package integration

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/ilyaus/api-test-runner/internal/report"
)

type compactCLIOutput struct {
	Outcome          string                   `json:"outcome"`
	DryRun           bool                     `json:"dryRun"`
	Summary          report.RunSummary        `json:"summary"`
	ReportDirectory  string                   `json:"reportDirectory"`
	SummaryCSVPath   string                   `json:"summaryCsvPath"`
	DetailedJSONPath string                   `json:"detailedJsonPath"`
	GlobalErrors     []report.GlobalError     `json:"globalErrors"`
	ReportError      *report.ReportWriteError `json:"reportError"`
	Results          []report.ScenarioResult  `json:"results"`
}

func TestCLIReportOutputsForScenarioFailure(t *testing.T) {
	srv := mockServer()
	defer srv.Close()

	workdir, scenarioDir, authPath, runner := setupRunnerFixture(t)
	writeScenarioFile(t, scenarioDir, "POST-widgets.md", widgetsFile)

	stdout, stderr, exitCode := runRunner(t, runner, workdir, scenarioDir, srv.URL, authPath)
	if exitCode != 1 {
		t.Fatalf("exit = %d, want 1\nstderr=%s\nstdout=%s", exitCode, stderr, stdout)
	}
	out := decodeStructuredOutput(t, stdout)
	if out.ReportDirectory == "" || out.SummaryCSVPath == "" || out.DetailedJSONPath == "" {
		t.Fatalf("missing report paths: %+v", out)
	}
	assertFileExists(t, filepath.Join(workdir, out.ReportDirectory))
	assertFileExists(t, filepath.Join(workdir, out.SummaryCSVPath))
	assertFileExists(t, filepath.Join(workdir, out.DetailedJSONPath))

	detailed := readDetailedReport(t, filepath.Join(workdir, out.DetailedJSONPath))
	if detailed.Outcome != out.Outcome || detailed.Summary != out.Summary {
		t.Fatalf("stdout summary/outcome %+v do not match detailed report %+v", out, detailed)
	}
	if len(detailed.Results) != len(out.Results) {
		t.Fatalf("detailed results = %d, stdout results = %d", len(detailed.Results), len(out.Results))
	}

	rows := readReportCSV(t, filepath.Join(workdir, out.SummaryCSVPath))
	if len(rows) != 1+out.Summary.Total {
		t.Fatalf("CSV rows = %d, want %d", len(rows), 1+out.Summary.Total)
	}
	assertCSVPrintableASCII(t, rows)
}

func TestCLIReportOutputsForSkippedScenario(t *testing.T) {
	srv := notesServer(t, true)
	defer srv.Close()

	workdir, scenarioDir, authPath, runner := setupRunnerFixture(t)
	writeScenarioFile(t, scenarioDir, "POST-notes.md", postNotes)
	writeScenarioFile(t, scenarioDir, "GET-notes-noteId.md", getNote)

	stdout, stderr, exitCode := runRunner(t, runner, workdir, scenarioDir, srv.URL, authPath)
	if exitCode != 1 {
		t.Fatalf("exit = %d, want 1\nstderr=%s\nstdout=%s", exitCode, stderr, stdout)
	}
	out := decodeStructuredOutput(t, stdout)
	if out.Summary.Skipped != 1 {
		t.Fatalf("skipped count = %d, want 1; output=%+v", out.Summary.Skipped, out)
	}
	rows := readReportCSV(t, filepath.Join(workdir, out.SummaryCSVPath))
	var foundSkipped bool
	for _, row := range rows[1:] {
		if row[3] == report.StatusSkipped && row[8] != "" {
			foundSkipped = true
		}
	}
	if !foundSkipped {
		t.Fatalf("CSV did not include skipped row with reason: %#v", rows)
	}
	assertCSVPrintableASCII(t, rows)
}

func TestCLIStructuredOutputConformsToSchemaAndIncludesDetails(t *testing.T) {
	srv := mockServer()
	defer srv.Close()

	workdir, scenarioDir, authPath, runner := setupRunnerFixture(t)
	writeScenarioFile(t, scenarioDir, "POST-widgets.md", widgetsFile)

	stdout, stderr, exitCode := runRunner(t, runner, workdir, scenarioDir, srv.URL, authPath)
	if exitCode != 1 {
		t.Fatalf("exit = %d, want 1\nstderr=%s\nstdout=%s", exitCode, stderr, stdout)
	}
	validatePayloadAgainstSchema(t, compileReportOutputSchema(t), []byte(stdout))

	var top map[string]interface{}
	if err := json.Unmarshal([]byte(stdout), &top); err != nil {
		t.Fatal(err)
	}
	if _, ok := top["results"]; !ok {
		t.Fatalf("stdout is missing results: %s", stdout)
	}
	if _, ok := top["reportDirectory"]; !ok {
		t.Fatalf("stdout is missing reportDirectory: %s", stdout)
	}
}

func TestCLIGlobalErrorProducesNoReports(t *testing.T) {
	srv := httptest.NewServer(nil)
	defer srv.Close()

	workdir, scenarioDir, authPath, runner := setupRunnerFixture(t)
	writeScenarioFile(t, scenarioDir, "POST-widgets.md", widgetsFile)

	stdout, stderr, exitCode := runRunner(t, runner, workdir, scenarioDir, "", authPath)
	if exitCode != 2 {
		t.Fatalf("exit = %d, want 2\nstderr=%s\nstdout=%s", exitCode, stderr, stdout)
	}
	out := decodeStructuredOutput(t, stdout)
	if len(out.GlobalErrors) == 0 {
		t.Fatalf("missing global errors: %+v", out)
	}
	if out.ReportDirectory != "" || out.SummaryCSVPath != "" || out.DetailedJSONPath != "" {
		t.Fatalf("global output advertised report paths: %+v", out)
	}
	if _, err := os.Stat(filepath.Join(workdir, "reports")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("reports path exists after global error, err=%v", err)
	}
}

func TestCLIDryRunValidatesWithoutExecutingRequests(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	workdir, scenarioDir, authPath, runner := setupRunnerFixture(t)
	writeScenarioFile(t, scenarioDir, "POST-notes.md", postNotes)
	writeScenarioFile(t, scenarioDir, "GET-notes-noteId.md", getNote)

	stdout, stderr, exitCode := runRunner(t, runner, workdir, scenarioDir, srv.URL, authPath, "--dry-run")
	if exitCode != 0 {
		t.Fatalf("exit = %d, want 0\nstderr=%s\nstdout=%s", exitCode, stderr, stdout)
	}
	validatePayloadAgainstSchema(t, compileReportOutputSchema(t), []byte(stdout))

	out := decodeStructuredOutput(t, stdout)
	if !out.DryRun {
		t.Fatalf("expected dryRun output: %+v", out)
	}
	if out.Summary.Total != 2 || out.Summary.Passed != 2 {
		t.Fatalf("unexpected dry-run summary: %+v", out)
	}
	if out.ReportDirectory != "" || out.SummaryCSVPath != "" || out.DetailedJSONPath != "" {
		t.Fatalf("dry-run output advertised report paths: %+v", out)
	}
	if hits.Load() != 0 {
		t.Fatalf("dry-run sent %d HTTP requests", hits.Load())
	}
	if _, err := os.Stat(filepath.Join(workdir, "reports")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("reports path exists after dry-run, err=%v", err)
	}
	for _, result := range out.Results {
		if result.Request != nil || result.Actual != nil || result.TransportError != "" {
			t.Fatalf("dry-run output included execution details: %+v", result)
		}
	}
}

func setupRunnerFixture(t *testing.T) (string, string, string, string) {
	t.Helper()
	workdir := t.TempDir()
	scenarioDir := filepath.Join(workdir, "scenarios")
	if err := os.MkdirAll(scenarioDir, 0o755); err != nil {
		t.Fatal(err)
	}
	authPath := filepath.Join(workdir, "auth.json")
	if err := os.WriteFile(authPath, []byte(`{"valid_oauth2_token":"t","ENTITLEMENTS_USER_1":"notes:read"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	runner := filepath.Join(workdir, "api-test-runner")
	cmd := exec.Command("go", "build", "-o", runner, "./cmd/runner")
	cmd.Dir = repoRoot(t)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build runner: %v\n%s", err, out)
	}
	return workdir, scenarioDir, authPath, runner
}

func runRunner(t *testing.T, runner, workdir, scenarios, baseURL, authPath string, extraArgs ...string) (string, string, int) {
	t.Helper()
	args := []string{"--scenarios", scenarios, "--base-url", baseURL}
	if authPath != "" {
		args = append(args, "--auth-config", authPath)
	}
	args = append(args, extraArgs...)
	cmd := exec.Command(runner, args...)
	cmd.Dir = workdir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err == nil {
		return stdout.String(), stderr.String(), 0
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return stdout.String(), stderr.String(), exitErr.ExitCode()
	}
	t.Fatalf("run runner: %v\nstderr=%s", err, stderr.String())
	return "", "", -1
}

func writeScenarioFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func decodeStructuredOutput(t *testing.T, stdout string) compactCLIOutput {
	t.Helper()
	var out compactCLIOutput
	if err := json.Unmarshal([]byte(stdout), &out); err != nil {
		t.Fatalf("decode structured output: %v\n%s", err, stdout)
	}
	return out
}

func readDetailedReport(t *testing.T, path string) report.RunReport {
	t.Helper()
	payload, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(payload), `\u003c`) || strings.Contains(string(payload), `\u003e`) {
		t.Fatalf("detailed report escaped angle brackets: %s", payload)
	}
	var rep report.RunReport
	if err := json.Unmarshal(payload, &rep); err != nil {
		t.Fatalf("decode detailed report: %v", err)
	}
	return rep
}

func readReportCSV(t *testing.T, path string) [][]string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	records, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatalf("read report CSV: %v", err)
	}
	return records
}

func assertCSVPrintableASCII(t *testing.T, rows [][]string) {
	t.Helper()
	for _, row := range rows {
		for _, field := range row {
			for _, r := range field {
				if r < 0x20 || r > 0x7e {
					t.Fatalf("CSV field %q contains non-printable/non-ASCII rune %q", field, r)
				}
			}
		}
	}
}

func assertFileExists(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("expected %s to exist: %v", path, err)
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func compileReportOutputSchema(t *testing.T) *jsonschema.Schema {
	t.Helper()
	path := filepath.Join(repoRoot(t), "specs", "001-api-test-runner", "contracts", "report.schema.json")
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open schema: %v", err)
	}
	defer f.Close()
	doc, err := jsonschema.UnmarshalJSON(f)
	if err != nil {
		t.Fatalf("unmarshal schema: %v", err)
	}
	c := jsonschema.NewCompiler()
	if err := c.AddResource("cli-output.schema.json", doc); err != nil {
		t.Fatalf("add resource: %v", err)
	}
	sch, err := c.Compile("cli-output.schema.json")
	if err != nil {
		t.Fatalf("compile schema: %v", err)
	}
	return sch
}

func validatePayloadAgainstSchema(t *testing.T, sch *jsonschema.Schema, payload []byte) {
	t.Helper()
	var v interface{}
	if err := json.Unmarshal(payload, &v); err != nil {
		t.Fatalf("unmarshal payload: %v", err)
	}
	if err := sch.Validate(v); err != nil {
		t.Fatalf("schema validation failed: %v\npayload: %s", err, payload)
	}
}
