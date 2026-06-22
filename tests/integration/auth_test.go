package integration

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ilyaus/api-test-runner/internal/auth"
	"github.com/ilyaus/api-test-runner/internal/engine"
	"github.com/ilyaus/api-test-runner/internal/report"
)

const authFile = `# GET /secure - Test Scenarios

Base URL: ` + "`http://documentary`" + `

---

## Scenario 1: Authorized caller

**Purpose:** Valid entitlements are accepted.

**Endpoint:** ` + "`GET /secure`" + `

**Payload:** N/A

**Headers:**

` + "```json" + `
{ "Authorization": "Bearer <valid_oauth2_token>", "x-cat-entitlements": "<ENTITLEMENTS_USER_1>" }
` + "```" + `

**Expected Result:**

- **Status Code:** 200 OK
- **Response Body:** Empty (no content schema defined)

---

## Scenario 2: Read-only caller forbidden

**Purpose:** Negative authorization.

**Endpoint:** ` + "`GET /secure`" + `

**Payload:** N/A

**Headers:**

` + "```json" + `
{ "Authorization": "Bearer <valid_oauth2_token>", "x-cat-entitlements": "<ENTITLEMENTS_INVALID>" }
` + "```" + `

**Expected Result:**

- **Status Code:** 403 Forbidden
- **Response Body:** Empty (no content schema defined)

---

## Scenario 3: No auth

**Purpose:** Missing auth is rejected.

**Endpoint:** ` + "`GET /secure`" + `

**Payload:** N/A

**Headers:**

` + "```json" + `
{ "Accept": "application/json" }
` + "```" + `

**Expected Result:**

- **Status Code:** 401 Unauthorized
- **Response Body:** Empty (no content schema defined)
`

func secureServer() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		ent := r.Header.Get("x-cat-entitlements")
		switch {
		case auth == "":
			w.WriteHeader(http.StatusUnauthorized)
		case ent == "notes:read notes:write":
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusForbidden)
		}
	}))
}

func authConfig() auth.AuthConfig {
	return auth.AuthConfig{Values: map[string]string{
		"valid_oauth2_token":   "token-123",
		"ENTITLEMENTS_USER_1":  "notes:read notes:write",
		"ENTITLEMENTS_INVALID": "notes:read",
	}}
}

func TestAuthResolutionPositiveAndNegative(t *testing.T) {
	srv := secureServer()
	defer srv.Close()

	rep, err := engine.Run(context.Background(), engine.RunInput{
		Inputs:         []engine.FileInput{{Path: "GET-secure.md", Content: authFile}},
		BaseURL:        srv.URL,
		Auth:           authConfig(),
		MaxParallelism: 3,
	})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Summary.Total != 3 || rep.Summary.Passed != 3 {
		t.Fatalf("summary = %+v", rep.Summary)
	}
	// Resolved entitlement value must appear verbatim in the report (no redaction).
	got := rep.Results[0].Request.Headers["x-cat-entitlements"]
	if got != "notes:read notes:write" {
		t.Fatalf("entitlements header in report = %q", got)
	}
	if rep.Results[0].Request.Headers["Authorization"] != "Bearer token-123" {
		t.Fatalf("authorization header in report = %q", rep.Results[0].Request.Headers["Authorization"])
	}
}

func TestUndefinedPlaceholderAbortsBeforeRequest(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.WriteHeader(200)
	}))
	defer srv.Close()

	// Auth config is missing ENTITLEMENTS_USER_1 / ENTITLEMENTS_INVALID.
	rep, _ := engine.Run(context.Background(), engine.RunInput{
		Inputs:  []engine.FileInput{{Path: "GET-secure.md", Content: authFile}},
		BaseURL: srv.URL,
		Auth:    auth.AuthConfig{Values: map[string]string{"valid_oauth2_token": "t"}},
	})
	if rep.Outcome != report.OutcomeFailure {
		t.Fatalf("expected failure outcome")
	}
	if len(rep.GlobalErrors) == 0 || rep.GlobalErrors[0].Kind != report.KindInput {
		t.Fatalf("expected input global error, got %+v", rep.GlobalErrors)
	}
	if hits != 0 {
		t.Fatalf("expected no HTTP requests, got %d", hits)
	}
}
