package parser

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ilyaus/api-test-runner/internal/model"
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

func TestConsumesFromPayloadAndExpectedBody(t *testing.T) {
	src := []byte("# PUT /x/{id} - Test Scenarios\n\nBase URL: `http://h`\n\n---\n\n" +
		"## Scenario 1: t\n\n**Purpose:** p\n\n**Endpoint:** `PUT /x/{CREATED_ID_1}`\n\n" +
		"**Payload:**\n\n```json\n{\"parentId\": \"{PARENT_ID_1}\"}\n```\n\n" +
		"**Headers:**\n\n```json\n{\"Accept\":\"application/json\"}\n```\n\n" +
		"**Expected Result:**\n\n- **Status Code:** 200 OK\n- **Response Body:**\n\n" +
		"```json\n{\"id\": \"{CREATED_ID_1}\", \"parentId\": \"{PARENT_ID_1}\"}\n```\n")
	f, _ := Parse("put.md", src)
	if len(f.Scenarios) != 1 {
		t.Fatalf("want 1 scenario")
	}
	c := f.Scenarios[0].Consumes
	want := []string{"CREATED_ID_1", "PARENT_ID_1"}
	if len(c) != len(want) || c[0] != want[0] || c[1] != want[1] {
		t.Errorf("consumes = %v, want %v (dedup across endpoint/payload/body, first-seen order)", c, want)
	}
}

func TestParsePreconditionsCleanupOwner(t *testing.T) {
	src := []byte("# DELETE /x/{id} - Test Scenarios\n\nBase URL: `http://h`\n\n" +
		"## Runtime Preconditions\n\n" +
		"| Variable | Source | Required By | Runner Behavior |\n" +
		"|---|---|---|---|\n" +
		"| `CREATED_ID_1` | `POST /x` Scenario 1 response `.id` | Scenario 1 (cleanup owner) | Skip dependent scenarios if unavailable |\n\n---\n\n" +
		"## Scenario 1: t\n\n**Purpose:** p\n\n**Endpoint:** `DELETE /x/{CREATED_ID_1}`\n\n**Payload:** N/A\n\n" +
		"**Headers:**\n\n```json\n{\"Accept\":\"application/json\"}\n```\n\n" +
		"**Expected Result:**\n\n- **Status Code:** 200 OK\n")
	f, _ := Parse("delete.md", src)
	if len(f.Preconditions) != 1 {
		t.Fatalf("want 1 precondition, got %d", len(f.Preconditions))
	}
	pc := f.Preconditions[0]
	if len(pc.RequiredBy) != 1 || pc.RequiredBy[0].Number != 1 || pc.RequiredBy[0].Op != "" {
		t.Errorf("requiredBy = %+v", pc.RequiredBy)
	}
	if len(pc.CleanupOwners) != 1 || pc.CleanupOwners[0].Number != 1 || pc.CleanupOwners[0].Op != "" {
		t.Errorf("cleanupOwners = %+v, want [{Number:1}]", pc.CleanupOwners)
	}
}

func TestParsePreconditionsWithoutCleanupOwnerMarker(t *testing.T) {
	src := []byte("# PUT /x/{id} - Test Scenarios\n\nBase URL: `http://h`\n\n" +
		"## Runtime Preconditions\n\n" +
		"| Variable | Source | Required By | Runner Behavior |\n" +
		"|---|---|---|---|\n" +
		"| `CREATED_ID_1` | `POST /x` Scenario 1 response `.id` | Scenarios 1, 3 | Skip dependent scenarios if unavailable |\n\n---\n\n" +
		"## Scenario 1: t\n\n**Purpose:** p\n\n**Endpoint:** `PUT /x/{CREATED_ID_1}`\n\n**Payload:** N/A\n\n" +
		"**Headers:**\n\n```json\n{\"Accept\":\"application/json\"}\n```\n\n" +
		"**Expected Result:**\n\n- **Status Code:** 200 OK\n")
	f, _ := Parse("put.md", src)
	if len(f.Preconditions) != 1 {
		t.Fatalf("want 1 precondition, got %d", len(f.Preconditions))
	}
	pc := f.Preconditions[0]
	if len(pc.RequiredBy) != 2 || pc.RequiredBy[0].Number != 1 || pc.RequiredBy[1].Number != 3 {
		t.Errorf("requiredBy = %+v", pc.RequiredBy)
	}
	if len(pc.CleanupOwners) != 0 {
		t.Errorf("cleanupOwners = %+v, want none", pc.CleanupOwners)
	}
}

// TestParsePreconditionsQualifiedCrossFileSegments reproduces the real-world
// documentation convention (e.g. specs/003-legacy-notes-alignment fixtures)
// where a producer's own Required By cell names consumers/owners in other
// files using a "`METHOD /path` Scenario N" qualifier per ";"-separated
// segment, with the "(cleanup owner)" marker scoped to only the segment it
// appears in.
func TestParsePreconditionsQualifiedCrossFileSegments(t *testing.T) {
	src := []byte("# POST /notes - Test Scenarios\n\nBase URL: `http://h`\n\n" +
		"## Runtime Preconditions\n\n" +
		"| Variable | Source | Required By | Runner Behavior |\n" +
		"|---|---|---|---|\n" +
		"| `CREATED_NOTE_ID_1` | Scenario 1 response `.id` from `POST /notes` | `PUT /notes/{id}` Scenario 1; `PATCH /notes/{id}` Scenario 1; `DELETE /notes/{id}` Scenario 1 (cleanup owner) | Skip dependent scenarios if unavailable |\n\n---\n\n" +
		"## Scenario 1: t\n\n**Purpose:** p\n\n**Endpoint:** `POST /notes`\n\n**Payload:** N/A\n\n" +
		"**Headers:**\n\n```json\n{\"Accept\":\"application/json\"}\n```\n\n" +
		"**Expected Result:**\n\n- **Status Code:** 201 Created\n")
	f, _ := Parse("post.md", src)
	if len(f.Preconditions) != 1 {
		t.Fatalf("want 1 precondition, got %d", len(f.Preconditions))
	}
	pc := f.Preconditions[0]
	want := []model.ScenarioRef{
		{Op: "PUT /notes/{id}", Number: 1},
		{Op: "PATCH /notes/{id}", Number: 1},
		{Op: "DELETE /notes/{id}", Number: 1},
	}
	if len(pc.RequiredBy) != len(want) {
		t.Fatalf("requiredBy = %+v, want %+v", pc.RequiredBy, want)
	}
	for i, w := range want {
		if pc.RequiredBy[i] != w {
			t.Errorf("requiredBy[%d] = %+v, want %+v", i, pc.RequiredBy[i], w)
		}
	}
	// Only the DELETE segment is marked (cleanup owner); PUT/PATCH must not be.
	if len(pc.CleanupOwners) != 1 || pc.CleanupOwners[0] != (model.ScenarioRef{Op: "DELETE /notes/{id}", Number: 1}) {
		t.Errorf("cleanupOwners = %+v, want [{DELETE /notes/{id} 1}]", pc.CleanupOwners)
	}
}
