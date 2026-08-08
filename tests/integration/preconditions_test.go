package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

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

// --- Regression coverage: inferred consumers omitted from Required By, and
// cleanup-owner ordering (reported bug: CREATED_NOTE_ID_1 unavailable in a
// consumer scenario the Required By cell didn't list, and expected-body
// {VARIABLE} tokens not resolved before assertion/reporting). ---

const postNotesForID = "# POST /notes - Test Scenarios\n\n" +
	"Base URL: `http://documentary`\n\n---\n\n" +
	"## Scenario 1: Create a note\n\n" +
	"**Purpose:** Creates a note and returns its id.\n\n" +
	"**Endpoint:** `POST /notes`\n\n" +
	"**Payload:**\n\n```json\n{ \"content\": \"hello\" }\n```\n\n" +
	"**Headers:**\n\n```json\n{ \"Authorization\": \"Bearer <valid_oauth2_token>\" }\n```\n\n" +
	"**Expected Result:**\n\n- **Status Code:** 201 Created\n- **Response Body:**\n\n" +
	"```json\n{ \"id\": \"<present_string>\" }\n```\n"

// putNotesOmittedConsumer mirrors the reported PUT-notes-id.md: the Required
// By cell only names Scenario 1, but Scenario 2 also references
// {CREATED_NOTE_ID_1} in its endpoint and expected body.
const putNotesOmittedConsumer = "# PUT /notes/{id} - Test Scenarios\n\n" +
	"Base URL: `http://documentary`\n\n" +
	"## Runtime Preconditions\n\n" +
	"| Variable | Source | Required By | Runner Behavior |\n" +
	"|---|---|---|---|\n" +
	"| `CREATED_NOTE_ID_1` | `POST /notes` Scenario 1 response `.id` | Scenario 1 | Skip dependent scenarios if unavailable |\n\n---\n\n" +
	"## Scenario 1: Update note content\n\n" +
	"**Purpose:** Updates the note created by the producer.\n\n" +
	"**Endpoint:** `PUT /notes/{CREATED_NOTE_ID_1}`\n\n" +
	"**Payload:**\n\n```json\n{ \"content\": \"updated\" }\n```\n\n" +
	"**Headers:**\n\n```json\n{ \"Authorization\": \"Bearer <valid_oauth2_token>\" }\n```\n\n" +
	"**Expected Result:**\n\n- **Status Code:** 200 OK\n- **Response Body:**\n\n" +
	"```json\n{ \"id\": \"{CREATED_NOTE_ID_1}\", \"content\": \"updated\" }\n```\n\n---\n\n" +
	"## Scenario 2: Update note content again\n\n" +
	"**Purpose:** Also updates the note but is NOT listed in the Required By cell above.\n\n" +
	"**Endpoint:** `PUT /notes/{CREATED_NOTE_ID_1}`\n\n" +
	"**Payload:**\n\n```json\n{ \"content\": \"updated again\" }\n```\n\n" +
	"**Headers:**\n\n```json\n{ \"Authorization\": \"Bearer <valid_oauth2_token>\" }\n```\n\n" +
	"**Expected Result:**\n\n- **Status Code:** 200 OK\n- **Response Body:**\n\n" +
	"```json\n{ \"id\": \"{CREATED_NOTE_ID_1}\", \"content\": \"updated again\" }\n```\n"

// notesUpdateServer creates a note on POST and only accepts PUT requests
// addressed to that exact created id, returning 404 otherwise so a raced or
// unresolved {CREATED_NOTE_ID_1} token is immediately observable as a failure.
func notesUpdateServer(t *testing.T) (srv *httptest.Server, putCalls *int32) {
	t.Helper()
	var mu sync.Mutex
	var createdID string
	var calls int32
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/notes":
			mu.Lock()
			createdID = "22222222-2222-2222-2222-222222222222"
			mu.Unlock()
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]string{"id": createdID})
		case r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/notes/"):
			id := strings.TrimPrefix(r.URL.Path, "/notes/")
			mu.Lock()
			match := createdID != "" && id == createdID
			mu.Unlock()
			if !match {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			var body map[string]string
			_ = json.NewDecoder(r.Body).Decode(&body)
			atomic.AddInt32(&calls, 1)
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]string{"id": id, "content": body["content"]})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	return srv, &calls
}

func TestPreconditionConsumerOmittedFromRequiredByStillWaitsAndResolves(t *testing.T) {
	srv, putCalls := notesUpdateServer(t)
	defer srv.Close()

	rep, err := engine.Run(context.Background(), engine.RunInput{
		Inputs: []engine.FileInput{
			{Path: "PUT-notes-id.md", Content: putNotesOmittedConsumer},
			{Path: "POST-notes.md", Content: postNotesForID},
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
	if rep.Summary.Passed != 3 {
		t.Fatalf("expected 3 passed (POST + PUT#1 + PUT#2), got %+v", rep.Summary)
	}
	if got := atomic.LoadInt32(putCalls); got != 2 {
		t.Fatalf("expected both PUT scenarios to reach the server with the real id, got %d calls", got)
	}

	for _, res := range rep.Results {
		if res.File != "PUT-notes-id.md" {
			continue
		}
		if res.Status != report.StatusPassed {
			t.Fatalf("scenario %d status = %s, want passed: %+v", res.Scenario, res.Status, res)
		}
		body, ok := res.Expected.Body.(map[string]interface{})
		if !ok {
			t.Fatalf("scenario %d expected body not decoded: %+v", res.Scenario, res.Expected)
		}
		// This is the reported bug: the expected id must be the captured
		// runtime value, not the literal "{CREATED_NOTE_ID_1}" token.
		if id, _ := body["id"].(string); id == "" || id == "{CREATED_NOTE_ID_1}" {
			t.Fatalf("scenario %d expected id not resolved: %v", res.Scenario, body["id"])
		}
	}
}

// putNotesPeerConsumer is an ordinary (non-cleanup) consumer of
// CREATED_NOTE_ID_1.
const putNotesPeerConsumer = "# PUT /notes/{id} - Test Scenarios\n\n" +
	"Base URL: `http://documentary`\n\n" +
	"## Runtime Preconditions\n\n" +
	"| Variable | Source | Required By | Runner Behavior |\n" +
	"|---|---|---|---|\n" +
	"| `CREATED_NOTE_ID_1` | `POST /notes` Scenario 1 response `.id` | Scenario 1 | Skip dependent scenarios if unavailable |\n\n---\n\n" +
	"## Scenario 1: Update note content\n\n" +
	"**Purpose:** Updates the note created by the producer.\n\n" +
	"**Endpoint:** `PUT /notes/{CREATED_NOTE_ID_1}`\n\n" +
	"**Payload:**\n\n```json\n{ \"content\": \"updated\" }\n```\n\n" +
	"**Headers:**\n\n```json\n{ \"Authorization\": \"Bearer <valid_oauth2_token>\" }\n```\n\n" +
	"**Expected Result:**\n\n- **Status Code:** 200 OK\n"

// deleteNotesCleanupOwner declares Scenario 1 as the cleanup owner of
// CREATED_NOTE_ID_1.
const deleteNotesCleanupOwner = "# DELETE /notes/{id} - Test Scenarios\n\n" +
	"Base URL: `http://documentary`\n\n" +
	"## Runtime Preconditions\n\n" +
	"| Variable | Source | Required By | Runner Behavior |\n" +
	"|---|---|---|---|\n" +
	"| `CREATED_NOTE_ID_1` | `POST /notes` Scenario 1 response `.id` | Scenario 1 (cleanup owner) | Skip dependent scenarios if unavailable |\n\n---\n\n" +
	"## Scenario 1: Delete note\n\n" +
	"**Purpose:** Cleans up the note created by the producer.\n\n" +
	"**Endpoint:** `DELETE /notes/{CREATED_NOTE_ID_1}`\n\n" +
	"**Payload:** N/A\n\n" +
	"**Headers:**\n\n```json\n{ \"Authorization\": \"Bearer <valid_oauth2_token>\" }\n```\n\n" +
	"**Expected Result:**\n\n- **Status Code:** 200 OK\n"

// notesOrderServer records the call order of PUT vs DELETE requests. PUT
// responses are deliberately delayed so an incorrectly concurrent cleanup
// scenario would very likely complete first, making a scheduling bug visible
// even under goroutine-timing luck.
func notesOrderServer(t *testing.T) (srv *httptest.Server, getOrder func() []string) {
	t.Helper()
	var mu sync.Mutex
	var order []string
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/notes":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]string{"id": "33333333-3333-3333-3333-333333333333"})
		case r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/notes/"):
			time.Sleep(50 * time.Millisecond)
			mu.Lock()
			order = append(order, "PUT")
			mu.Unlock()
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/notes/"):
			mu.Lock()
			order = append(order, "DELETE")
			mu.Unlock()
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	getOrder = func() []string {
		mu.Lock()
		defer mu.Unlock()
		out := make([]string, len(order))
		copy(out, order)
		return out
	}
	return srv, getOrder
}

// notesFailingProducerServer always fails POST /notes and fails the test if
// any other request reaches it, since a failed producer must cause every
// consumer (including inferred ones and the cleanup owner) to skip rather
// than send a request with an unresolved/missing value.
func notesFailingProducerServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == "/notes" {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		t.Fatalf("unexpected request reached server after producer failure: %s %s", r.Method, r.URL.Path)
	}))
}

func TestPreconditionProducerFailureSkipsInferredConsumerAndCleanupOwner(t *testing.T) {
	srv := notesFailingProducerServer(t)
	defer srv.Close()

	rep, err := engine.Run(context.Background(), engine.RunInput{
		Inputs: []engine.FileInput{
			{Path: "DELETE-notes-id.md", Content: deleteNotesCleanupOwner},
			{Path: "PUT-notes-id.md", Content: putNotesOmittedConsumer},
			{Path: "POST-notes.md", Content: postNotesForID},
		},
		BaseURL:        srv.URL,
		Auth:           notesAuth(),
		MaxParallelism: 8,
	})
	if err != nil {
		t.Fatal(err)
	}

	var failed, skipped int
	for _, res := range rep.Results {
		switch res.Status {
		case report.StatusFailed:
			failed++
			if res.File != "POST-notes.md" {
				t.Fatalf("unexpected failure outside producer: %+v", res)
			}
		case report.StatusSkipped:
			skipped++
			if res.Request != nil {
				t.Fatalf("skipped scenario must not send a request: %+v", res)
			}
			if !strings.Contains(res.SkipReason, "CREATED_NOTE_ID_1") {
				t.Fatalf("scenario %s#%d skip reason %q does not mention the unavailable value", res.File, res.Scenario, res.SkipReason)
			}
		}
	}
	// Producer (POST) fails; PUT Scenario 1 (declared), PUT Scenario 2
	// (inferred, omitted from Required By), and DELETE Scenario 1 (cleanup
	// owner) must all skip rather than issue a request.
	if failed != 1 || skipped != 3 {
		t.Fatalf("expected producer failed + 3 dependents skipped, got failed=%d skipped=%d summary=%+v", failed, skipped, rep.Summary)
	}
}

func TestCleanupOwnerRunsAfterPeerConsumerEvenWithParallelism(t *testing.T) {
	srv, getOrder := notesOrderServer(t)
	defer srv.Close()

	rep, err := engine.Run(context.Background(), engine.RunInput{
		Inputs: []engine.FileInput{
			{Path: "DELETE-notes-id.md", Content: deleteNotesCleanupOwner},
			{Path: "PUT-notes-id.md", Content: putNotesPeerConsumer},
			{Path: "POST-notes.md", Content: postNotesForID},
		},
		BaseURL:        srv.URL,
		Auth:           notesAuth(),
		MaxParallelism: 8,
	})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Outcome != report.OutcomeSuccess {
		t.Fatalf("outcome = %s, errors=%+v, results=%+v", rep.Outcome, rep.GlobalErrors, rep.Results)
	}
	order := getOrder()
	if len(order) != 2 || order[0] != "PUT" || order[1] != "DELETE" {
		t.Fatalf("expected PUT strictly before DELETE (cleanup owner), got %v", order)
	}
}
