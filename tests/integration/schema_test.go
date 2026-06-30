package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/ilyaus/api-test-runner/internal/auth"
	"github.com/ilyaus/api-test-runner/internal/engine"
)

func compileSchema(t *testing.T, name string) *jsonschema.Schema {
	t.Helper()
	path := filepath.Join("..", "..", "specs", "001-api-test-runner", "contracts", name)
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
	if err := c.AddResource(name, doc); err != nil {
		t.Fatalf("add resource: %v", err)
	}
	sch, err := c.Compile(name)
	if err != nil {
		t.Fatalf("compile schema: %v", err)
	}
	return sch
}

func validateAgainst(t *testing.T, sch *jsonschema.Schema, payload []byte) {
	t.Helper()
	var v interface{}
	if err := json.Unmarshal(payload, &v); err != nil {
		t.Fatalf("unmarshal payload: %v", err)
	}
	if err := sch.Validate(v); err != nil {
		t.Fatalf("schema validation failed: %v\npayload: %s", err, payload)
	}
}

// TestEmittedReportConformsToSchema runs a small mixed-outcome scenario set and
// asserts the emitted JSON report validates against contracts/report.schema.json.
func TestEmittedReportConformsToSchema(t *testing.T) {
	sch := compileSchema(t, "report.schema.json")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ok" {
			w.WriteHeader(200)
			return
		}
		w.WriteHeader(500)
	}))
	defer srv.Close()

	file := "# GET /ok - Test Scenarios\n\nBase URL: `http://x`\n\n---\n\n" +
		"## Scenario 1: ok\n\n**Purpose:** ok.\n\n**Endpoint:** `GET /ok`\n\n**Payload:** N/A\n\n" +
		"**Headers:**\n\n```json\n{ \"Authorization\": \"Bearer <valid_oauth2_token>\" }\n```\n\n" +
		"**Expected Result:**\n\n- **Status Code:** 200 OK\n- **Response Body:** Empty (no content schema defined)\n\n---\n\n" +
		"## Scenario 2: fails\n\n**Purpose:** mismatch.\n\n**Endpoint:** `GET /bad`\n\n**Payload:** N/A\n\n" +
		"**Headers:**\n\n```json\n{ \"Authorization\": \"Bearer <valid_oauth2_token>\" }\n```\n\n" +
		"**Expected Result:**\n\n- **Status Code:** 200 OK\n- **Response Body:** Empty (no content schema defined)\n"

	rep, err := engine.Run(context.Background(), engine.RunInput{
		Inputs:  []engine.FileInput{{Path: "GET-ok.md", Content: file}},
		BaseURL: srv.URL,
		Auth:    auth.AuthConfig{Values: map[string]string{"valid_oauth2_token": "t"}},
	})
	if err != nil {
		t.Fatal(err)
	}

	payload, err := json.Marshal(rep)
	if err != nil {
		t.Fatalf("marshal report: %v", err)
	}
	validateAgainst(t, sch, payload)
}

// TestAuthConfigConformsToSchema validates a sample auth config document against
// contracts/auth-config.schema.json.
func TestAuthConfigConformsToSchema(t *testing.T) {
	sch := compileSchema(t, "auth-config.schema.json")
	sample := []byte(`{
		"ENTITLEMENTS_USER_1": "notes:read notes:write",
		"ENTITLEMENTS_INVALID": "notes:read",
		"valid_oauth2_token": "eyJhbGciOi..."
	}`)
	validateAgainst(t, sch, sample)
}

func TestDryRunReportConformsToSchema(t *testing.T) {
	sch := compileSchema(t, "report.schema.json")

	rep, err := engine.Run(context.Background(), engine.RunInput{
		Inputs: []engine.FileInput{
			{Path: "GET-notes-noteId.md", Content: getNote},
			{Path: "POST-notes.md", Content: postNotes},
		},
		BaseURL: "https://api.example.com",
		Auth:    auth.AuthConfig{Values: map[string]string{"valid_oauth2_token": "t"}},
		DryRun:  true,
	})
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(rep)
	if err != nil {
		t.Fatalf("marshal report: %v", err)
	}
	validateAgainst(t, sch, payload)
}
