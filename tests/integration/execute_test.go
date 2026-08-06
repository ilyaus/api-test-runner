package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ilyaus/api-test-runner/internal/auth"
	"github.com/ilyaus/api-test-runner/internal/engine"
	"github.com/ilyaus/api-test-runner/internal/report"
)

const widgetsFile = `# POST /widgets - Test Scenarios

Source: ` + "`spec.yaml`" + `

Base URL: ` + "`http://documentary.example`" + `

---

## Scenario 1: Create a widget

**Purpose:** Happy path.

**Endpoint:** ` + "`POST /widgets`" + `

**Payload:**

` + "```json" + `
{ "name": "example" }
` + "```" + `

**Headers:**

` + "```json" + `
{ "Content-Type": "application/json" }
` + "```" + `

**Expected Result:**

- **Status Code:** 201 Created
- **Response Body:**

` + "```json" + `
{ "widgetId": "<uuid>", "name": "example" }
` + "```" + `

---

## Scenario 2: List widgets returns wrong status

**Purpose:** Demonstrates a failing assertion.

**Endpoint:** ` + "`GET /widgets`" + `

**Payload:** N/A

**Headers:**

` + "```json" + `
{ "Accept": "application/json" }
` + "```" + `

**Expected Result:**

- **Status Code:** 200 OK
- **Response Body:** Empty (no content schema defined)
`

func mockServer() *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/widgets", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"widgetId":"3b0f8d2a-1c4e-4f7a-9b2d-5e6f70819a2b","name":"example"}`))
			return
		}
		// GET returns 500 to force a failing assertion (expected 200).
		w.WriteHeader(http.StatusInternalServerError)
	})
	return httptest.NewServer(mux)
}

func TestEngineRunStatelessFolder(t *testing.T) {
	srv := mockServer()
	defer srv.Close()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "POST-widgets.md"), []byte(widgetsFile), 0o644); err != nil {
		t.Fatal(err)
	}

	rep, err := engine.Run(context.Background(), engine.RunInput{
		ScenariosPath:  dir,
		BaseURL:        srv.URL,
		Auth:           auth.AuthConfig{Values: map[string]string{"ENTITLEMENTS_USER_1": "notes:read"}},
		MaxParallelism: 4,
		Timeout:        5 * time.Second,
	})
	if err != nil {
		t.Fatalf("Run error: %v", err)
	}

	if rep.Summary.Total != 2 {
		t.Fatalf("total = %d, want 2", rep.Summary.Total)
	}
	if rep.Summary.Passed != 1 || rep.Summary.Failed != 1 {
		t.Fatalf("passed/failed = %d/%d, want 1/1", rep.Summary.Passed, rep.Summary.Failed)
	}
	if rep.Outcome != report.OutcomeFailure {
		t.Fatalf("outcome = %q, want failure", rep.Outcome)
	}
	if rep.BaseURL != srv.URL {
		t.Fatalf("baseURL = %q, want %q (runtime authoritative)", rep.BaseURL, srv.URL)
	}

	// Ensure the report serializes to JSON.
	if _, err := json.Marshal(rep); err != nil {
		t.Fatalf("marshal report: %v", err)
	}
}

func TestEngineRunInvalidInputs(t *testing.T) {
	rep, err := engine.Run(context.Background(), engine.RunInput{ScenariosPath: "", BaseURL: ""})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Outcome != report.OutcomeFailure || len(rep.GlobalErrors) == 0 {
		t.Fatalf("expected input global errors, got %+v", rep)
	}
}

func TestEngineRunEmptyDir(t *testing.T) {
	srv := mockServer()
	defer srv.Close()
	rep, _ := engine.Run(context.Background(), engine.RunInput{
		ScenariosPath: t.TempDir(),
		BaseURL:       srv.URL,
		Auth:          auth.AuthConfig{Values: map[string]string{"k": "v"}},
	})
	if len(rep.GlobalErrors) == 0 || rep.GlobalErrors[0].Kind != report.KindInput {
		t.Fatalf("expected input error for empty dir, got %+v", rep.GlobalErrors)
	}
}
