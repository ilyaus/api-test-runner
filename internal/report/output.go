package report

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	ReportRoot      = "reports"
	runIDTimeLayout = "20060102-150405"

	OperationCreateDirectory = "create_directory"
	OperationWriteCSV        = "write_csv"
	OperationWriteJSON       = "write_json"
)

var CSVSummaryHeader = []string{
	"file",
	"scenario",
	"title",
	"status",
	"expectedStatusCode",
	"actualStatusCode",
	"diffCount",
	"transportError",
	"skipReason",
}

type ReportArtifacts struct {
	RunID            string
	Directory        string
	SummaryCSVPath   string
	DetailedJSONPath string
}

type ReportWriteError struct {
	Operation string `json:"operation"`
	Path      string `json:"path"`
	Detail    string `json:"detail"`
}

func (e *ReportWriteError) Error() string {
	if e == nil {
		return ""
	}
	return fmt.Sprintf("%s %s: %s", e.Operation, e.Path, e.Detail)
}

func FormatRunID(t time.Time) string {
	return t.UTC().Format(runIDTimeLayout)
}

func NewReportArtifacts(root, runID string) ReportArtifacts {
	dir := filepath.Join(root, runID)
	return ReportArtifacts{
		RunID:            runID,
		Directory:        dir,
		SummaryCSVPath:   filepath.Join(dir, runID+"_summary.csv"),
		DetailedJSONPath: filepath.Join(dir, runID+"_run.json"),
	}
}

func CreateReportArtifacts(root string, at time.Time) (ReportArtifacts, error) {
	if root == "" {
		root = ReportRoot
	}
	baseRunID := FormatRunID(at)
	artifacts := NewReportArtifacts(root, baseRunID)
	if err := os.MkdirAll(root, 0o755); err != nil {
		return artifacts, wrapReportWriteError(OperationCreateDirectory, artifacts.Directory, err)
	}

	for suffix := 0; suffix < 1000; suffix++ {
		runID := baseRunID
		if suffix > 0 {
			runID = fmt.Sprintf("%s-%03d", baseRunID, suffix)
		}
		artifacts = NewReportArtifacts(root, runID)
		if err := os.Mkdir(artifacts.Directory, 0o755); err != nil {
			if errors.Is(err, os.ErrExist) {
				continue
			}
			return artifacts, wrapReportWriteError(OperationCreateDirectory, artifacts.Directory, err)
		}
		return artifacts, nil
	}

	return artifacts, &ReportWriteError{
		Operation: OperationCreateDirectory,
		Path:      artifacts.Directory,
		Detail:    "could not allocate unique report directory after 1000 attempts",
	}
}

func WriteArtifacts(root string, at time.Time, rep RunReport) (ReportArtifacts, error) {
	artifacts, err := CreateReportArtifacts(root, at)
	if err != nil {
		return artifacts, err
	}
	rep = rep.WithArtifacts(artifacts)
	if err := WriteDetailedJSON(artifacts.DetailedJSONPath, rep); err != nil {
		cleanupArtifacts(artifacts)
		return artifacts, wrapReportWriteError(OperationWriteJSON, artifacts.DetailedJSONPath, err)
	}
	if err := WriteSummaryCSV(artifacts.SummaryCSVPath, rep); err != nil {
		cleanupArtifacts(artifacts)
		return artifacts, wrapReportWriteError(OperationWriteCSV, artifacts.SummaryCSVPath, err)
	}
	return artifacts, nil
}

func (rep RunReport) WithArtifacts(artifacts ReportArtifacts) RunReport {
	rep.ReportError = nil
	rep.ReportDirectory = artifacts.Directory
	rep.SummaryCSVPath = artifacts.SummaryCSVPath
	rep.DetailedJSONPath = artifacts.DetailedJSONPath
	return rep
}

func (rep RunReport) WithReportError(err error) RunReport {
	rep.Outcome = OutcomeFailure
	rep.ReportDirectory = ""
	rep.SummaryCSVPath = ""
	rep.DetailedJSONPath = ""
	rep.ReportError = reportWriteError(err)
	return rep
}

func WriteDetailedJSON(path string, rep RunReport) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	return EncodeJSON(f, PrintableASCIIReport(rep), true)
}

func WriteSummaryCSV(path string, rep RunReport) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	if err := w.Write(CSVSummaryHeader); err != nil {
		return err
	}
	for _, result := range rep.Results {
		if err := w.Write(CSVSummaryRecord(result)); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}

func CSVSummaryRecord(result ScenarioResult) []string {
	expectedStatus := ""
	if result.Expected != nil && result.Expected.StatusCode != 0 {
		expectedStatus = strconv.Itoa(result.Expected.StatusCode)
	}
	actualStatus := ""
	if result.Actual != nil && result.Actual.StatusCode != 0 {
		actualStatus = strconv.Itoa(result.Actual.StatusCode)
	}

	return []string{
		printableASCII(result.File),
		strconv.Itoa(result.Scenario),
		printableASCII(result.Title),
		printableASCII(result.Status),
		expectedStatus,
		actualStatus,
		strconv.Itoa(len(result.Diffs)),
		printableASCII(result.TransportError),
		printableASCII(result.SkipReason),
	}
}

func printableASCII(value string) string {
	var b strings.Builder
	b.Grow(len(value))
	for _, r := range value {
		switch r {
		case '\r', '\n', '\t':
			b.WriteByte(' ')
		case '—', '–', '−':
			b.WriteByte('-')
		case '“', '”':
			b.WriteByte('"')
		case '‘', '’':
			b.WriteByte('\'')
		case '…':
			b.WriteString("...")
		default:
			if r >= 0x20 && r <= 0x7e {
				b.WriteRune(r)
			} else {
				b.WriteByte('?')
			}
		}
	}
	return b.String()
}

func EncodeJSON(w io.Writer, v interface{}, indent bool) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	if indent {
		enc.SetIndent("", "  ")
	}
	return enc.Encode(v)
}

func reportWriteError(err error) *ReportWriteError {
	var writeErr *ReportWriteError
	if errors.As(err, &writeErr) {
		return &ReportWriteError{
			Operation: printableASCII(writeErr.Operation),
			Path:      printableASCII(writeErr.Path),
			Detail:    printableASCII(writeErr.Detail),
		}
	}
	return &ReportWriteError{Detail: printableASCII(err.Error())}
}

func wrapReportWriteError(operation, path string, err error) *ReportWriteError {
	if err == nil {
		return nil
	}
	return &ReportWriteError{Operation: printableASCII(operation), Path: printableASCII(path), Detail: printableASCII(err.Error())}
}

func cleanupArtifacts(artifacts ReportArtifacts) {
	removeIfExists(artifacts.SummaryCSVPath)
	removeIfExists(artifacts.DetailedJSONPath)
	removeIfExists(artifacts.Directory)
}

func removeIfExists(path string) {
	if path == "" {
		return
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return
	}
}

func PrintableASCIIReport(rep RunReport) RunReport {
	rep.Outcome = printableASCII(rep.Outcome)
	rep.BaseURL = printableASCII(rep.BaseURL)
	rep.ReportDirectory = printableASCII(rep.ReportDirectory)
	rep.SummaryCSVPath = printableASCII(rep.SummaryCSVPath)
	rep.DetailedJSONPath = printableASCII(rep.DetailedJSONPath)
	rep.Results = append([]ScenarioResult(nil), rep.Results...)
	for i := range rep.Results {
		rep.Results[i] = printableASCIIScenarioResult(rep.Results[i])
	}
	rep.GlobalErrors = append([]GlobalError(nil), rep.GlobalErrors...)
	for i := range rep.GlobalErrors {
		rep.GlobalErrors[i] = GlobalError{
			Kind:   printableASCII(rep.GlobalErrors[i].Kind),
			File:   printableASCII(rep.GlobalErrors[i].File),
			Detail: printableASCII(rep.GlobalErrors[i].Detail),
		}
	}
	if rep.ReportError != nil {
		rep.ReportError = reportWriteError(rep.ReportError)
	}
	return rep
}

func printableASCIIScenarioResult(result ScenarioResult) ScenarioResult {
	result.File = printableASCII(result.File)
	result.Title = printableASCII(result.Title)
	result.Status = printableASCII(result.Status)
	result.SkipReason = printableASCII(result.SkipReason)
	result.TransportError = printableASCII(result.TransportError)
	result.TokenError = printableASCII(result.TokenError)
	if result.Request != nil {
		request := *result.Request
		request.Method = printableASCII(request.Method)
		request.URL = printableASCII(request.URL)
		request.Headers = printableASCIIStringMap(request.Headers)
		request.Body = printableASCIIValue(request.Body)
		result.Request = &request
	}
	if result.Expected != nil {
		expected := printableASCIIResponseEcho(*result.Expected)
		result.Expected = &expected
	}
	if result.Actual != nil {
		actual := printableASCIIResponseEcho(*result.Actual)
		result.Actual = &actual
	}
	result.Diffs = append([]AssertionDiff(nil), result.Diffs...)
	for i := range result.Diffs {
		result.Diffs[i] = AssertionDiff{
			Kind:     printableASCII(result.Diffs[i].Kind),
			Path:     printableASCII(result.Diffs[i].Path),
			Expected: printableASCII(result.Diffs[i].Expected),
			Actual:   printableASCII(result.Diffs[i].Actual),
		}
	}
	return result
}

func printableASCIIResponseEcho(response ResponseEcho) ResponseEcho {
	response.Headers = printableASCIIStringMap(response.Headers)
	response.Body = printableASCIIValue(response.Body)
	return response
}

func printableASCIIStringMap(values map[string]string) map[string]string {
	if values == nil {
		return nil
	}
	out := make(map[string]string, len(values))
	for key, value := range values {
		out[printableASCII(key)] = printableASCII(value)
	}
	return out
}

func printableASCIIValue(value interface{}) interface{} {
	switch typed := value.(type) {
	case string:
		return printableASCII(typed)
	case []interface{}:
		out := make([]interface{}, len(typed))
		for i, item := range typed {
			out[i] = printableASCIIValue(item)
		}
		return out
	case map[string]interface{}:
		out := make(map[string]interface{}, len(typed))
		for key, item := range typed {
			out[printableASCII(key)] = printableASCIIValue(item)
		}
		return out
	case map[string]string:
		return printableASCIIStringMap(typed)
	default:
		return value
	}
}
