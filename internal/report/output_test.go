package report

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestNewReportArtifactsUsesRunIDForDirectoryAndFiles(t *testing.T) {
	artifacts := NewReportArtifacts("reports", "20260623-111500")

	if artifacts.Directory != filepath.Join("reports", "20260623-111500") {
		t.Fatalf("directory = %q", artifacts.Directory)
	}
	if artifacts.SummaryCSVPath != filepath.Join("reports", "20260623-111500", "20260623-111500_summary.csv") {
		t.Fatalf("summary path = %q", artifacts.SummaryCSVPath)
	}
	if artifacts.DetailedJSONPath != filepath.Join("reports", "20260623-111500", "20260623-111500_run.json") {
		t.Fatalf("json path = %q", artifacts.DetailedJSONPath)
	}
}

func TestCreateReportArtifactsAvoidsTimestampCollision(t *testing.T) {
	root := t.TempDir()
	at := time.Date(2026, 6, 23, 11, 15, 0, 0, time.UTC)
	first := filepath.Join(root, "20260623-111500")
	if err := os.Mkdir(first, 0o755); err != nil {
		t.Fatal(err)
	}

	artifacts, err := CreateReportArtifacts(root, at)
	if err != nil {
		t.Fatalf("CreateReportArtifacts: %v", err)
	}
	if artifacts.RunID != "20260623-111500-001" {
		t.Fatalf("runID = %q, want collision suffix", artifacts.RunID)
	}
	if _, err := os.Stat(artifacts.Directory); err != nil {
		t.Fatalf("stat collision directory: %v", err)
	}
}

func TestRunReportHelpers(t *testing.T) {
	rep := RunReport{Outcome: OutcomeSuccess, DryRun: true, Summary: RunSummary{Total: 2, Passed: 2}}
	artifacts := NewReportArtifacts("reports", "20260623-111500")
	withArtifacts := rep.WithArtifacts(artifacts)
	if withArtifacts.Outcome != OutcomeSuccess || !withArtifacts.DryRun || withArtifacts.Summary.Total != 2 {
		t.Fatalf("unexpected report with artifacts: %+v", withArtifacts)
	}
	if withArtifacts.ReportDirectory == "" || withArtifacts.SummaryCSVPath == "" || withArtifacts.DetailedJSONPath == "" {
		t.Fatalf("artifact paths missing: %+v", withArtifacts)
	}

	writeErr := &ReportWriteError{Operation: OperationWriteCSV, Path: artifacts.SummaryCSVPath, Detail: "permission denied"}
	withError := withArtifacts.WithReportError(writeErr)
	if withError.Outcome != OutcomeFailure || !withError.DryRun || withError.ReportError == nil {
		t.Fatalf("unexpected report with write error: %+v", withError)
	}
	if withError.ReportError.Operation != writeErr.Operation || withError.ReportError.Path != writeErr.Path || withError.ReportError.Detail != writeErr.Detail {
		t.Fatalf("unexpected report error fields: %+v", withError.ReportError)
	}
	if withError.ReportDirectory != "" || withError.SummaryCSVPath != "" || withError.DetailedJSONPath != "" {
		t.Fatalf("write-error paths = %+v", withError)
	}
}

func TestEncodeJSONPreservesAngleBrackets(t *testing.T) {
	var buf bytes.Buffer
	err := EncodeJSON(&buf, map[string]string{"expected": "<string>"}, false)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(buf.String(), `\u003c`) || strings.Contains(buf.String(), `\u003e`) {
		t.Fatalf("JSON escaped angle brackets: %s", buf.String())
	}
	if !strings.Contains(buf.String(), `"<string>"`) {
		t.Fatalf("JSON missing readable token: %s", buf.String())
	}
}

func TestWriteDetailedJSONPreservesRunReport(t *testing.T) {
	path := filepath.Join(t.TempDir(), "20260623-111500_run.json")
	rep := sampleRunReport()
	rep.Results[0].Title = "create — note"
	rep.Results[0].Expected.Body = map[string]interface{}{"createdBy": "test — user"}

	if err := WriteDetailedJSON(path, rep); err != nil {
		t.Fatalf("WriteDetailedJSON: %v", err)
	}
	payload, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(payload, []byte(`\u003c`)) || bytes.Contains(payload, []byte(`\u003e`)) {
		t.Fatalf("JSON escaped angle brackets: %s", payload)
	}
	var got RunReport
	if err := json.Unmarshal(payload, &got); err != nil {
		t.Fatalf("unmarshal detailed JSON: %v", err)
	}
	if got.Summary.Total != rep.Summary.Total || got.Outcome != rep.Outcome || len(got.Results) != len(rep.Results) {
		t.Fatalf("detailed JSON mismatch: %+v", got)
	}
	if got.Results[0].Title != "create - note" {
		t.Fatalf("title = %q", got.Results[0].Title)
	}
	body, ok := got.Results[0].Expected.Body.(map[string]interface{})
	if !ok || body["createdBy"] != "test - user" {
		t.Fatalf("body was not normalized: %#v", got.Results[0].Expected.Body)
	}
}

func TestWriteSummaryCSVHeaderAndRows(t *testing.T) {
	path := filepath.Join(t.TempDir(), "20260623-111500_summary.csv")
	rep := sampleRunReport()

	if err := WriteSummaryCSV(path, rep); err != nil {
		t.Fatalf("WriteSummaryCSV: %v", err)
	}
	records := readCSVFile(t, path)
	if len(records) != 1+len(rep.Results) {
		t.Fatalf("records = %d, want %d", len(records), 1+len(rep.Results))
	}
	if !reflect.DeepEqual(records[0], CSVSummaryHeader) {
		t.Fatalf("header = %#v", records[0])
	}
	if got := records[1]; got[0] != "POST-notes.md" || got[1] != "1" || got[3] != StatusFailed || got[4] != "201" || got[5] != "400" || got[6] != "1" {
		t.Fatalf("unexpected failed row: %#v", got)
	}
	if got := records[2]; got[3] != StatusSkipped || got[5] != "" || got[8] != "producer failed" {
		t.Fatalf("unexpected skipped row: %#v", got)
	}
}

func TestWriteSummaryCSVSpecialCharacters(t *testing.T) {
	path := filepath.Join(t.TempDir(), "summary.csv")
	rep := RunReport{Results: []ScenarioResult{{
		File:           "docs/samples/GET,notes.md",
		Scenario:       7,
		Title:          "quoted \"title\" with break",
		Status:         StatusSkipped,
		TransportError: "transport, \"down\"",
		SkipReason:     "missing value <string>",
	}}}

	if err := WriteSummaryCSV(path, rep); err != nil {
		t.Fatalf("WriteSummaryCSV: %v", err)
	}
	records := readCSVFile(t, path)
	if got := records[1]; got[0] != rep.Results[0].File || got[2] != rep.Results[0].Title || got[7] != rep.Results[0].TransportError || got[8] != rep.Results[0].SkipReason {
		t.Fatalf("CSV special characters did not round trip: %#v", got)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(raw, []byte("<string>")) {
		t.Fatalf("CSV did not preserve readable token: %s", raw)
	}
}

func TestWriteSummaryCSVNormalizesToPrintableASCII(t *testing.T) {
	path := filepath.Join(t.TempDir(), "summary.csv")
	rep := RunReport{Results: []ScenarioResult{{
		File:           "docs/samples/POST-notes.md",
		Scenario:       1,
		Title:          "Happy path — create “note”…",
		Status:         StatusFailed,
		TransportError: "bad\ttransport",
		SkipReason:     "snowman ☃",
	}}}

	if err := WriteSummaryCSV(path, rep); err != nil {
		t.Fatalf("WriteSummaryCSV: %v", err)
	}
	records := readCSVFile(t, path)
	row := records[1]
	if row[2] != "Happy path - create \"note\"..." {
		t.Fatalf("title = %q", row[2])
	}
	if row[7] != "bad transport" {
		t.Fatalf("transportError = %q", row[7])
	}
	if row[8] != "snowman ?" {
		t.Fatalf("skipReason = %q", row[8])
	}
	for _, field := range row {
		for _, r := range field {
			if r < 0x20 || r > 0x7e {
				t.Fatalf("field %q contains non-printable/non-ASCII rune %q", field, r)
			}
		}
	}
}

func TestWithReportErrorWrapsWriteErrors(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "summary.csv")
	if err := os.WriteFile(path, []byte("exists"), 0o644); err != nil {
		t.Fatal(err)
	}

	err := WriteSummaryCSV(path, sampleRunReport())
	if err == nil {
		t.Fatal("expected direct CSV overwrite error")
	}

	wrapped := sampleRunReport().WithReportError(&ReportWriteError{Operation: OperationWriteCSV, Path: path, Detail: err.Error()})
	if wrapped.ReportError.Operation != OperationWriteCSV || wrapped.ReportError.Path != path {
		t.Fatalf("unexpected wrapped write error: %+v", wrapped.ReportError)
	}
	if wrapped.ReportDirectory != "" || wrapped.SummaryCSVPath != "" || wrapped.DetailedJSONPath != "" {
		t.Fatalf("unexpected report error paths: %+v", wrapped)
	}
}

func TestCreateReportArtifactsWrapsDirectoryError(t *testing.T) {
	root := filepath.Join(t.TempDir(), "reports")
	if err := os.WriteFile(root, []byte("not a directory"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := CreateReportArtifacts(root, time.Date(2026, 6, 23, 11, 15, 0, 0, time.UTC))
	var writeErr *ReportWriteError
	if !errors.As(err, &writeErr) {
		t.Fatalf("expected ReportWriteError, got %T %v", err, err)
	}
	if writeErr.Operation != OperationCreateDirectory || writeErr.Path == "" {
		t.Fatalf("unexpected directory error: %+v", writeErr)
	}
}

func sampleRunReport() RunReport {
	return RunReport{
		Outcome: OutcomeFailure,
		BaseURL: "http://example.test",
		Summary: RunSummary{Total: 2, Failed: 1, Skipped: 1},
		Results: []ScenarioResult{
			{
				File:     "POST-notes.md",
				Scenario: 1,
				Title:    "create note",
				Status:   StatusFailed,
				Expected: &ResponseEcho{StatusCode: 201, Body: map[string]interface{}{"createdBy": "<string>"}},
				Actual:   &ResponseEcho{StatusCode: 400},
				Diffs:    []AssertionDiff{{Kind: DiffBody, Path: "createdBy", Expected: "<string>", Actual: "123"}},
			},
			{
				File:       "GET-notes.md",
				Scenario:   1,
				Title:      "get note",
				Status:     StatusSkipped,
				Expected:   &ResponseEcho{StatusCode: 200},
				SkipReason: "producer failed",
			},
		},
	}
}

func readCSVFile(t *testing.T, path string) [][]string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	records, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatalf("read CSV: %v", err)
	}
	return records
}
