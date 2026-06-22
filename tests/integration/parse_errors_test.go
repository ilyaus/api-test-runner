package integration

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/ilyaus/api-test-runner/internal/auth"
	"github.com/ilyaus/api-test-runner/internal/engine"
	"github.com/ilyaus/api-test-runner/internal/report"
)

// TestMalformedFileAbortsRun verifies that a single malformed file within a
// scenarios folder aborts the entire run with a parse-kind global error that
// names the file, before any scenario executes (FR-008, SC-006).
func TestMalformedFileAbortsRun(t *testing.T) {
	dir := t.TempDir()
	good := "# GET /ok - Test Scenarios\n\nBase URL: `http://x`\n\n---\n\n" +
		"## Scenario 1: ok\n\n**Purpose:** ok.\n\n**Endpoint:** `GET /ok`\n\n" +
		"**Payload:** N/A\n\n**Headers:**\n\n```json\n{ \"Accept\": \"application/json\" }\n```\n\n" +
		"**Expected Result:**\n\n- **Status Code:** 200 OK\n- **Response Body:** Empty (no content schema defined)\n"
	bad := "## Scenario 1: no title\n\n**Purpose:** missing the H1 heading.\n\n" +
		"**Endpoint:** `GET /bad`\n\n**Payload:** N/A\n\n**Expected Result:**\n\n- **Status Code:** 200 OK\n"

	if err := os.WriteFile(filepath.Join(dir, "GET-ok.md"), []byte(good), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "GET-bad.md"), []byte(bad), 0o644); err != nil {
		t.Fatal(err)
	}

	rep, err := engine.Run(context.Background(), engine.RunInput{
		ScenariosPath: dir,
		BaseURL:       "http://localhost:9",
		Auth:          auth.AuthConfig{Values: map[string]string{"k": "v"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Outcome != report.OutcomeFailure {
		t.Fatalf("expected failure outcome, got %s", rep.Outcome)
	}
	if len(rep.GlobalErrors) == 0 {
		t.Fatalf("expected parse global errors")
	}
	var found bool
	for _, ge := range rep.GlobalErrors {
		if ge.Kind == report.KindParse && filepath.Base(ge.File) == "GET-bad.md" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected a parse error naming GET-bad.md, got %+v", rep.GlobalErrors)
	}
	// Run must abort before any scenario executes.
	if len(rep.Results) != 0 {
		t.Fatalf("no scenarios should run when a file fails validation, got %+v", rep.Results)
	}
}
