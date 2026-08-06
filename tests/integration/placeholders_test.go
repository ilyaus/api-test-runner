package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/ilyaus/api-test-runner/internal/auth"
	"github.com/ilyaus/api-test-runner/internal/engine"
	"github.com/ilyaus/api-test-runner/internal/report"
)

const (
	sampleNoteID      = "11111111-1111-4111-8111-111111111111"
	sampleNoteGroupID = "22222222-2222-4222-8222-222222222222"
)

func TestSamplePlaceholdersEndToEnd(t *testing.T) {
	srv := sampleNotesServer(t)
	defer srv.Close()

	rep, err := engine.Run(context.Background(), engine.RunInput{
		Inputs: []engine.FileInput{
			sampleScenario(t, "docs/samples/POST-notes.md"),
			sampleScenario(t, "docs/samples/GET-notes-noteId.md"),
		},
		BaseURL:        srv.URL,
		Auth:           sampleAuthConfig(),
		MaxParallelism: 4,
	})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Outcome != report.OutcomeSuccess {
		t.Fatalf("outcome = %q, summary=%+v, globalErrors=%+v, results=%+v", rep.Outcome, rep.Summary, rep.GlobalErrors, rep.Results)
	}
	if rep.Summary.Total != 7 || rep.Summary.Passed != 7 {
		t.Fatalf("summary = %+v, want 7 passed scenarios", rep.Summary)
	}

	postHappy := scenarioResult(t, rep, "docs/samples/POST-notes.md", 1)
	if got := postHappy.Request.Headers["Authorization"]; got != "Bearer token-123" {
		t.Fatalf("authorization header = %q", got)
	}
	if got := postHappy.Request.Headers["x-cat-entitlements"]; got != "notes:read notes:write" {
		t.Fatalf("entitlements header = %q", got)
	}

	getHappy := scenarioResult(t, rep, "docs/samples/GET-notes-noteId.md", 1)
	if getHappy.Request == nil || !strings.Contains(getHappy.Request.URL, "/notes/"+sampleNoteID) {
		t.Fatalf("GET happy path URL did not contain captured note id: %+v", getHappy.Request)
	}
}

func TestStringOfNCharactersPlaceholderIsMaterialized(t *testing.T) {
	const wantLen = 10001

	var receivedLen int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/seed" {
			writeJSON(w, http.StatusNotFound, errorResponse())
			return
		}
		var payload struct {
			Seed string `json:"seed"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse())
			return
		}
		receivedLen = len(payload.Seed)
		writeJSON(w, http.StatusCreated, map[string]int{"seedLength": receivedLen})
	}))
	defer srv.Close()

	scenario := `# POST /seed - Test Scenarios

Base URL: ` + "`http://documentary`" + `

---

## Scenario 1: materialize string placeholder

**Purpose:** Ensure <string_of_N_characters> is replaced before request execution.

**Endpoint:** ` + "`POST /seed`" + `

**Payload:**

` + "```json" + `
{ "seed": "<string_of_10001_characters>" }
` + "```" + `

**Headers:**

` + "```json" + `
{ "Authorization": "Bearer <valid_oauth2_token>", "x-cat-entitlements": "<ENTITLEMENTS_USER_1>" }
` + "```" + `

**Expected Result:**

- **Status Code:** 201 Created
- **Response Body:**

` + "```json" + `
{ "seedLength": 10001 }
` + "```" + `
`

	rep, err := engine.Run(context.Background(), engine.RunInput{
		Inputs:  []engine.FileInput{{Path: "POST-seed.md", Content: scenario}},
		BaseURL: srv.URL,
		Auth: auth.AuthConfig{Values: map[string]string{
			"valid_oauth2_token":  "token-123",
			"ENTITLEMENTS_USER_1": "notes:read notes:write",
		}},
		MaxParallelism: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Outcome != report.OutcomeSuccess {
		t.Fatalf("outcome = %q, summary=%+v, globalErrors=%+v, results=%+v", rep.Outcome, rep.Summary, rep.GlobalErrors, rep.Results)
	}
	if receivedLen != wantLen {
		t.Fatalf("received length = %d, want %d", receivedLen, wantLen)
	}
}

func TestNumberPlaceholderMatchesJSONNumericBodyFields(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/metrics" {
			writeJSON(w, http.StatusNotFound, errorResponse())
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"count":  2,
			"ratio":  45.67,
			"label":  "stable",
			"active": true,
		})
	}))
	defer srv.Close()

	scenario := `# GET /metrics - Test Scenarios

Base URL: ` + "`http://documentary`" + `

---

## Scenario 1: numeric placeholder in body

**Purpose:** Ensure <number> matches JSON numeric fields only.

**Endpoint:** ` + "`GET /metrics`" + `

**Payload:** N/A

**Headers:**

` + "```json" + `
{ "Authorization": "Bearer <valid_oauth2_token>", "x-cat-entitlements": "<ENTITLEMENTS_USER_1>" }
` + "```" + `

**Expected Result:**

- **Status Code:** 200 OK
- **Response Body:**

` + "```json" + `
{ "count": "<number>", "ratio": "<number>", "label": "stable", "active": true }
` + "```" + `
`

	rep, err := engine.Run(context.Background(), engine.RunInput{
		Inputs:  []engine.FileInput{{Path: "GET-metrics.md", Content: scenario}},
		BaseURL: srv.URL,
		Auth: auth.AuthConfig{Values: map[string]string{
			"valid_oauth2_token":  "token-123",
			"ENTITLEMENTS_USER_1": "notes:read notes:write",
		}},
		MaxParallelism: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Outcome != report.OutcomeSuccess {
		t.Fatalf("outcome = %q, summary=%+v, globalErrors=%+v, results=%+v", rep.Outcome, rep.Summary, rep.GlobalErrors, rep.Results)
	}
	if rep.Summary.Total != 1 || rep.Summary.Passed != 1 {
		t.Fatalf("summary = %+v, want 1 passed scenario", rep.Summary)
	}
}

func sampleScenario(t *testing.T, path string) engine.FileInput {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("..", "..", path))
	if err != nil {
		t.Fatalf("read sample %s: %v", path, err)
	}
	return engine.FileInput{Path: path, Content: string(content)}
}

func sampleAuthConfig() auth.AuthConfig {
	return auth.AuthConfig{Values: map[string]string{
		"valid_oauth2_token":   "token-123",
		"ENTITLEMENTS_USER_1":  "notes:read notes:write",
		"ENTITLEMENTS_INVALID": "notes:read",
	}}
}

func sampleNotesServer(t *testing.T) *httptest.Server {
	t.Helper()
	var mu sync.Mutex
	notes := map[string]noteResponse{}

	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Cat-API-Tracking-Id", r.Header.Get("X-Cat-API-Tracking-Id"))

		authorization := r.Header.Get("Authorization")
		entitlements := r.Header.Get("x-cat-entitlements")
		if authorization == "" {
			writeJSON(w, http.StatusUnauthorized, errorResponse())
			return
		}

		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/notes":
			if entitlements != "notes:read notes:write" {
				writeJSON(w, http.StatusForbidden, errorResponse())
				return
			}
			var payload struct {
				Content string `json:"content"`
			}
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || payload.Content == "" {
				writeJSON(w, http.StatusBadRequest, errorResponse())
				return
			}
			note := noteResponse{
				NoteID:      sampleNoteID,
				NoteGroupID: sampleNoteGroupID,
				Content:     payload.Content,
			}
			mu.Lock()
			notes[sampleNoteID] = note
			mu.Unlock()
			w.Header().Set("Location", "/notes/"+sampleNoteID)
			writeJSON(w, http.StatusCreated, note.body())
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/notes/"):
			if entitlements != "notes:read notes:write" {
				writeJSON(w, http.StatusForbidden, errorResponse())
				return
			}
			id := strings.TrimPrefix(r.URL.Path, "/notes/")
			mu.Lock()
			note, ok := notes[id]
			mu.Unlock()
			if !ok {
				writeJSON(w, http.StatusNotFound, errorResponse())
				return
			}
			writeJSON(w, http.StatusOK, note.body())
		default:
			writeJSON(w, http.StatusNotFound, errorResponse())
		}
	}))
}

type noteResponse struct {
	NoteID      string
	NoteGroupID string
	Content     string
}

func (n noteResponse) body() map[string]interface{} {
	return map[string]interface{}{
		"noteId":       n.NoteID,
		"noteGroupId":  n.NoteGroupID,
		"parentNoteId": nil,
		"depth":        0,
		"content":      n.Content,
		"status":       "ACTIVE",
		"tags": []map[string]string{
			{"tagKey": "category", "tagValue": "qa-test"},
		},
		"createdBy":  "test-standard-user-1",
		"createdAt":  "2026-06-15T12:00:01Z",
		"updatedAt":  "2026-06-15T12:00:02Z",
		"replyCount": 0,
	}
}

func errorResponse() map[string]string {
	return map[string]string{"errorCode": "ERR_TEST", "description": "sample error"}
}

func writeJSON(w http.ResponseWriter, status int, body interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func scenarioResult(t *testing.T, rep report.RunReport, file string, scenario int) report.ScenarioResult {
	t.Helper()
	for _, res := range rep.Results {
		if res.File == file && res.Scenario == scenario {
			return res
		}
	}
	t.Fatalf("missing result for %s scenario %d: %+v", file, scenario, rep.Results)
	return report.ScenarioResult{}
}
