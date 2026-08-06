package parser

import (
	"os"
	"path/filepath"
	"testing"
)

func loadValid(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "tests", "testdata", "valid", "POST-widgets.md"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	return b
}

func TestParseHeaderAndScenarios(t *testing.T) {
	f, err := Parse("POST-widgets.md", loadValid(t))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if f.Title != "POST /widgets - Test Scenarios" {
		t.Errorf("title = %q", f.Title)
	}
	if f.Source != "specs/contracts/widgets-api.yaml" {
		t.Errorf("source = %q", f.Source)
	}
	if f.DocumentaryBaseURL != "http://localhost:8080" {
		t.Errorf("base url = %q", f.DocumentaryBaseURL)
	}
	if len(f.Scenarios) != 2 {
		t.Fatalf("want 2 scenarios, got %d", len(f.Scenarios))
	}
}

func TestParseScenarioOne(t *testing.T) {
	f, _ := Parse("POST-widgets.md", loadValid(t))
	s := f.Scenarios[0]
	if s.Number != 1 || s.Title != "Happy path — create a widget" {
		t.Errorf("scenario1 number/title = %d/%q", s.Number, s.Title)
	}
	if s.Method != "POST" || s.PathAndQuery != "/widgets" {
		t.Errorf("endpoint = %q %q", s.Method, s.PathAndQuery)
	}
	if s.Payload == nil {
		t.Errorf("expected payload present")
	}
	if got := s.Headers["x-cat-entitlements"]; got != "<ENTITLEMENTS_USER_1>" {
		t.Errorf("entitlements header = %q", got)
	}
	if s.Expected.StatusCode != 201 || s.Expected.ReasonPhrase != "Created" {
		t.Errorf("expected status = %d %q", s.Expected.StatusCode, s.Expected.ReasonPhrase)
	}
	if got := s.Expected.Headers["X-Request-Id"]; got != "<present_string>" {
		t.Errorf("expected header = %q", got)
	}
	if s.Expected.Body == nil {
		t.Errorf("expected response body present")
	}
}

func TestParseScenarioTwoStatelessAndEmptyBody(t *testing.T) {
	f, _ := Parse("POST-widgets.md", loadValid(t))
	s := f.Scenarios[1]
	if s.Method != "GET" || s.PathAndQuery != "/widgets" {
		t.Errorf("endpoint = %q %q", s.Method, s.PathAndQuery)
	}
	if s.Payload != nil {
		t.Errorf("expected N/A payload to be nil")
	}
	if s.Expected.StatusCode != 401 {
		t.Errorf("status = %d", s.Expected.StatusCode)
	}
	if !s.Expected.BodyIsEmpty {
		t.Errorf("expected BodyIsEmpty true")
	}
}

func TestConsumesFromPath(t *testing.T) {
	src := []byte("# GET /x - Test Scenarios\n\nBase URL: `http://h`\n\n---\n\n## Scenario 1: t\n\n**Purpose:** p\n\n**Endpoint:** `GET /x/{CREATED_ID_1}`\n\n**Payload:** N/A\n\n**Headers:**\n\n```json\n{\"Accept\":\"application/json\"}\n```\n\n**Expected Result:**\n\n- **Status Code:** 200 OK\n")
	f, _ := Parse("g.md", src)
	if len(f.Scenarios) != 1 {
		t.Fatalf("want 1 scenario")
	}
	c := f.Scenarios[0].Consumes
	if len(c) != 1 || c[0] != "CREATED_ID_1" {
		t.Errorf("consumes = %v", c)
	}
}
