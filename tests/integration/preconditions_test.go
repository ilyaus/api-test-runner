package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/ilyaus/api-test-runner/internal/auth"
	"github.com/ilyaus/api-test-runner/internal/engine"
	"github.com/ilyaus/api-test-runner/internal/report"
)

const postNotes = "# POST /notes - Test Scenarios\n\n" +
	"Base URL: `http://documentary`\n\n---\n\n" +
	"## Scenario 1: Create a note\n\n" +
	"**Purpose:** Creates a note and returns its id.\n\n" +
	"**Endpoint:** `POST /notes`\n\n" +
	"**Payload:**\n\n```json\n{ \"content\": \"hello\" }\n```\n\n" +
	"**Headers:**\n\n```json\n{ \"Authorization\": \"Bearer <valid_oauth2_token>\" }\n```\n\n" +
	"**Expected Result:**\n\n- **Status Code:** 201 Created\n- **Response Body:**\n\n" +
	"```json\n{ \"noteId\": \"<present_string>\" }\n```\n"

const getNote = "# GET /notes/{noteId} - Test Scenarios\n\n" +
	"Base URL: `http://documentary`\n\n" +
	"## Runtime Preconditions\n\n" +
	"| Variable | Source | Required By | Runner Behavior |\n" +
	"|---|---|---|---|\n" +
	"| `CREATED_NOTE_ID_1` | `POST /notes` Scenario 1 response `.noteId` | Scenario 1 | Skip dependent scenarios if unavailable |\n\n---\n\n" +
	"## Scenario 1: Retrieve the created note\n\n" +
	"**Purpose:** Reads the note created by the producer.\n\n" +
	"**Endpoint:** `GET /notes/{CREATED_NOTE_ID_1}`\n\n" +
	"**Payload:** N/A\n\n" +
	"**Headers:**\n\n```json\n{ \"Authorization\": \"Bearer <valid_oauth2_token>\" }\n```\n\n" +
	"**Expected Result:**\n\n- **Status Code:** 200 OK\n- **Response Body:**\n\n" +
	"```json\n{ \"noteId\": \"<present_string>\" }\n```\n"

// notesServer creates notes on POST and serves them on GET by id.
func notesServer(t *testing.T, failCreate bool) *httptest.Server {
	t.Helper()
	var mu sync.Mutex
	notes := map[string]bool{}
	id := "11111111-1111-1111-1111-111111111111"
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch {
		case r.Method == "POST" && r.URL.Path == "/notes":
			if failCreate {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			notes[id] = true
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]string{"noteId": id})
		case r.Method == "GET" && r.URL.Path == "/notes/"+id:
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]string{"noteId": id})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

func notesAuth() auth.AuthConfig {
	return auth.AuthConfig{Values: map[string]string{"valid_oauth2_token": "t"}}
}

func TestPreconditionProducerThenConsumer(t *testing.T) {
	srv := notesServer(t, false)
	defer srv.Close()

	rep, err := engine.Run(context.Background(), engine.RunInput{
		Inputs: []engine.FileInput{
			{Path: "GET-notes-noteId.md", Content: getNote},
			{Path: "POST-notes.md", Content: postNotes},
		},
		BaseURL:        srv.URL,
		Auth:           notesAuth(),
		MaxParallelism: 4,
	})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Outcome != report.OutcomeSuccess {
		t.Fatalf("outcome = %s, errors=%+v, results=%+v", rep.Outcome, rep.GlobalErrors, rep.Results)
	}
	if rep.Summary.Passed != 2 {
		t.Fatalf("expected 2 passed, got %+v", rep.Summary)
	}
	// The consumer's URL must contain the injected, captured note id.
	for _, res := range rep.Results {
		if res.File == "GET-notes-noteId.md" {
			if res.Request == nil || res.Request.URL == "" {
				t.Fatalf("consumer request not sent: %+v", res)
			}
			if want := "/notes/11111111-1111-1111-1111-111111111111"; !contains(res.Request.URL, want) {
				t.Fatalf("consumer URL %q does not contain injected id %q", res.Request.URL, want)
			}
		}
	}
}

func TestPreconditionProducerFailureSkipsDependent(t *testing.T) {
	srv := notesServer(t, true) // POST /notes returns 500 → no value captured
	defer srv.Close()

	rep, _ := engine.Run(context.Background(), engine.RunInput{
		Inputs: []engine.FileInput{
			{Path: "GET-notes-noteId.md", Content: getNote},
			{Path: "POST-notes.md", Content: postNotes},
		},
		BaseURL: srv.URL,
		Auth:    notesAuth(),
	})
	var skipped, failed int
	for _, res := range rep.Results {
		switch res.Status {
		case report.StatusSkipped:
			skipped++
			if res.Request != nil {
				t.Fatalf("skipped scenario must not send a request: %+v", res)
			}
		case report.StatusFailed:
			failed++
		}
	}
	if failed != 1 || skipped != 1 {
		t.Fatalf("expected producer failed + dependent skipped, got %+v", rep.Summary)
	}
}

func TestPreconditionMissingProducerFailsFast(t *testing.T) {
	srv := notesServer(t, false)
	defer srv.Close()

	// Only the consumer file is provided; producer is absent.
	rep, _ := engine.Run(context.Background(), engine.RunInput{
		Inputs:  []engine.FileInput{{Path: "GET-notes-noteId.md", Content: getNote}},
		BaseURL: srv.URL,
		Auth:    notesAuth(),
	})
	if rep.Outcome != report.OutcomeFailure {
		t.Fatalf("expected failure")
	}
	if len(rep.GlobalErrors) == 0 || rep.GlobalErrors[0].Kind != report.KindPrecondition {
		t.Fatalf("expected precondition global error, got %+v", rep.GlobalErrors)
	}
	if len(rep.Results) != 0 {
		t.Fatalf("no scenarios should run when a precondition is unresolved, got %+v", rep.Results)
	}
}

func TestDryRunValidatesPreconditionsWithoutExecutingRequests(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	rep, err := engine.Run(context.Background(), engine.RunInput{
		Inputs: []engine.FileInput{
			{Path: "GET-notes-noteId.md", Content: getNote},
			{Path: "POST-notes.md", Content: postNotes},
		},
		BaseURL: srv.URL,
		Auth:    notesAuth(),
		DryRun:  true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !rep.DryRun {
		t.Fatal("expected dryRun report")
	}
	if rep.Outcome != report.OutcomeSuccess {
		t.Fatalf("outcome = %s, want success", rep.Outcome)
	}
	if rep.Summary.Total != 2 || rep.Summary.Passed != 2 || rep.Summary.Failed != 0 || rep.Summary.Skipped != 0 {
		t.Fatalf("unexpected summary: %+v", rep.Summary)
	}
	if hits.Load() != 0 {
		t.Fatalf("dry-run sent %d HTTP requests", hits.Load())
	}
	for _, res := range rep.Results {
		if res.Status != report.StatusPassed {
			t.Fatalf("result status = %s, want passed: %+v", res.Status, res)
		}
		if res.Request != nil || res.Actual != nil || res.TransportError != "" {
			t.Fatalf("dry-run result included execution details: %+v", res)
		}
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
