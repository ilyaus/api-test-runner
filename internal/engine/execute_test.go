package engine

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/ilyaus/api-test-runner/internal/auth"
	"github.com/ilyaus/api-test-runner/internal/report"
	"github.com/ilyaus/api-test-runner/internal/tokenprovider"
)

func TestRunTokenProviderRuntimeFailureSetsTokenError(t *testing.T) {
	t.Parallel()

	tokenProvider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "provider down", http.StatusServiceUnavailable)
	}))
	defer tokenProvider.Close()

	var targetCalls atomic.Int32
	targetAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		targetCalls.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer targetAPI.Close()

	content := `# GET /secure - Test Scenarios

Base URL: ` + "`http://documentary`" + `

---

## Scenario 1: token provider failure

**Purpose:** Ensure token provider failures are attributed as tokenError.

**Endpoint:** ` + "`GET /secure`" + `

**Payload:** N/A

**Headers:**

` + "```json" + `
{ "Authorization": "<USERTYPE|readwrite:TD00>" }
` + "```" + `

**Expected Result:**

- **Status Code:** 200 OK
- **Response Body:** Empty (no content schema defined)
`

	rep, err := Run(context.Background(), RunInput{
		Inputs:  []FileInput{{Path: "GET-secure.md", Content: content}},
		BaseURL: targetAPI.URL,
		TokenProvider: tokenprovider.Config{
			URL:  tokenProvider.URL,
			Auth: tokenprovider.AuthConfig{Type: tokenprovider.AuthTypeNone},
		},
	})
	if err != nil {
		t.Fatalf("Run error = %v", err)
	}
	if len(rep.Results) != 1 {
		t.Fatalf("results = %+v", rep.Results)
	}

	res := rep.Results[0]
	if res.Status != report.StatusFailed {
		t.Fatalf("status = %q", res.Status)
	}
	if res.TokenError == "" || !strings.Contains(res.TokenError, "status 503") {
		t.Fatalf("tokenError = %q", res.TokenError)
	}
	if res.TransportError != "" {
		t.Fatalf("transportError = %q", res.TransportError)
	}
	if targetCalls.Load() != 0 {
		t.Fatalf("target API should not be called, got %d calls", targetCalls.Load())
	}
}

// TestRunReportsRequestBody verifies the scenario's sent request body is
// echoed in the report's Request field (not just method/url/headers).
func TestRunReportsRequestBody(t *testing.T) {
	t.Parallel()

	targetAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
	}))
	defer targetAPI.Close()

	content := `# POST /notes - Test Scenarios

Base URL: ` + "`http://documentary`" + `

---

## Scenario 1: create a note

**Purpose:** Ensure the sent request body is echoed in the report.

**Endpoint:** ` + "`POST /notes`" + `

**Payload:**

` + "```json" + `
{ "title": "Sample note" }
` + "```" + `

**Headers:**

` + "```json" + `
{ "Accept": "application/json" }
` + "```" + `

**Expected Result:**

- **Status Code:** 201 Created
- **Response Body:** Empty (no content schema defined)
`

	rep, err := Run(context.Background(), RunInput{
		Inputs:  []FileInput{{Path: "POST-notes.md", Content: content}},
		BaseURL: targetAPI.URL,
		Auth:    auth.AuthConfig{Values: map[string]string{"unused": "value"}},
	})
	if err != nil {
		t.Fatalf("Run error = %v", err)
	}
	if len(rep.Results) != 1 {
		t.Fatalf("results = %+v", rep.Results)
	}

	res := rep.Results[0]
	if res.Status != report.StatusPassed {
		t.Fatalf("status = %q, diffs = %+v", res.Status, res.Diffs)
	}
	if res.Request == nil {
		t.Fatalf("request = nil")
	}
	body, ok := res.Request.Body.(map[string]interface{})
	if !ok {
		t.Fatalf("request.Body = %#v, want map[string]interface{}", res.Request.Body)
	}
	if body["title"] != "Sample note" {
		t.Fatalf("request.Body[title] = %v", body["title"])
	}
}
