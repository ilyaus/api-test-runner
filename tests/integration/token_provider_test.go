package integration

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

const tokenProviderScenario = `# GET /secure - Test Scenarios

Base URL: ` + "`http://documentary`" + `

---

## Scenario 1: resolve user type token

**Purpose:** Resolve a user type before request execution.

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

func TestCLIResolvesUserTypeWithTokenProvider(t *testing.T) {
	var gotUserType string
	tokenProvider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			UserType string `json:"userType"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode token provider request: %v", err)
		}
		gotUserType = req.UserType
		_ = json.NewEncoder(w).Encode(map[string]string{"token": "live-token"})
	}))
	defer tokenProvider.Close()

	var gotAuthorization string
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuthorization = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
	}))
	defer target.Close()

	workdir, scenarioDir, _, runner := setupRunnerFixture(t)
	writeScenarioFile(t, scenarioDir, "GET-secure.md", tokenProviderScenario)
	tokenConfigPath := filepath.Join(workdir, "token-provider.json")
	if err := os.WriteFile(
		tokenConfigPath,
		[]byte(`{"tokenProviderUrl":"`+tokenProvider.URL+`","tokenProviderAuth":{"type":"None"}}`),
		0o644,
	); err != nil {
		t.Fatal(err)
	}

	stdout, stderr, exitCode := runRunner(
		t,
		runner,
		workdir,
		scenarioDir,
		target.URL,
		"",
		"--token-provider-config",
		tokenConfigPath,
	)
	if exitCode != 0 {
		t.Fatalf("exit = %d\nstderr=%s\nstdout=%s", exitCode, stderr, stdout)
	}
	out := decodeStructuredOutput(t, stdout)
	if out.Outcome != "success" || out.Summary.Passed != 1 {
		t.Fatalf("output = %+v", out)
	}
	if gotAuthorization != "live-token" {
		t.Fatalf("Authorization = %q", gotAuthorization)
	}
	if gotUserType != "readwrite:TD00" {
		t.Fatalf("userType = %q", gotUserType)
	}
}

func TestCLIUsesEntitlementsFromTokenProvider(t *testing.T) {
	tokenProvider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{
			"token":        "live-token",
			"entitlements": "notes:read notes:write",
		})
	}))
	defer tokenProvider.Close()

	var gotAuthorization string
	var gotEntitlements string
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuthorization = r.Header.Get("Authorization")
		gotEntitlements = r.Header.Get("x-cat-entitlements")
		w.WriteHeader(http.StatusOK)
	}))
	defer target.Close()

	workdir, scenarioDir, _, runner := setupRunnerFixture(t)
	writeScenarioFile(t, scenarioDir, "GET-secure.md", tokenProviderScenario)
	tokenConfigPath := filepath.Join(workdir, "token-provider.json")
	if err := os.WriteFile(
		tokenConfigPath,
		[]byte(`{"tokenProviderUrl":"`+tokenProvider.URL+`","tokenProviderAuth":{"type":"None"}}`),
		0o644,
	); err != nil {
		t.Fatal(err)
	}

	stdout, stderr, exitCode := runRunner(
		t,
		runner,
		workdir,
		scenarioDir,
		target.URL,
		"",
		"--token-provider-config",
		tokenConfigPath,
		"--use-entitlements",
		"--domain",
		"notes",
	)
	if exitCode != 0 {
		t.Fatalf("exit = %d\nstderr=%s\nstdout=%s", exitCode, stderr, stdout)
	}
	if gotEntitlements != "notes:read notes:write" {
		t.Fatalf("x-cat-entitlements = %q", gotEntitlements)
	}
	if gotAuthorization != "" {
		t.Fatalf("Authorization = %q", gotAuthorization)
	}
}

func TestCLIFailsFastWhenUserTypeIsMissingFromAuthConfig(t *testing.T) {
	var targetCalls atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		targetCalls.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer target.Close()

	workdir, scenarioDir, authPath, runner := setupRunnerFixture(t)
	writeScenarioFile(t, scenarioDir, "GET-secure.md", tokenProviderScenario)
	if err := os.WriteFile(authPath, []byte(`{"OTHER_USER":"fallback"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	stdout, stderr, exitCode := runRunner(t, runner, workdir, scenarioDir, target.URL, authPath)
	if exitCode != 2 {
		t.Fatalf("exit = %d\nstderr=%s\nstdout=%s", exitCode, stderr, stdout)
	}
	out := decodeStructuredOutput(t, stdout)
	if len(out.GlobalErrors) == 0 || !strings.Contains(out.GlobalErrors[0].Detail, "readwrite:TD00") {
		t.Fatalf("output = %+v", out)
	}
	if targetCalls.Load() != 0 {
		t.Fatalf("target API should not be called, got %d calls", targetCalls.Load())
	}
}

func TestCLIResolvesUserTypeFromAuthConfig(t *testing.T) {
	var gotAuthorization string
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuthorization = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
	}))
	defer target.Close()

	workdir, scenarioDir, authPath, runner := setupRunnerFixture(t)
	writeScenarioFile(t, scenarioDir, "GET-secure.md", tokenProviderScenario)
	if err := os.WriteFile(authPath, []byte(`{"readwrite:TD00":"literal-token"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	stdout, stderr, exitCode := runRunner(t, runner, workdir, scenarioDir, target.URL, authPath)
	if exitCode != 0 {
		t.Fatalf("exit = %d\nstderr=%s\nstdout=%s", exitCode, stderr, stdout)
	}
	if out := decodeStructuredOutput(t, stdout); out.Outcome != "success" {
		t.Fatalf("output = %+v", out)
	}
	if gotAuthorization != "literal-token" {
		t.Fatalf("Authorization = %q", gotAuthorization)
	}
}

func TestCLIUsesEntitlementsFromAuthConfig(t *testing.T) {
	var gotAuthorization string
	var gotEntitlements string
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuthorization = r.Header.Get("Authorization")
		gotEntitlements = r.Header.Get("x-cat-entitlements")
		w.WriteHeader(http.StatusOK)
	}))
	defer target.Close()

	workdir, scenarioDir, authPath, runner := setupRunnerFixture(t)
	writeScenarioFile(t, scenarioDir, "GET-secure.md", tokenProviderScenario)
	if err := os.WriteFile(authPath, []byte(`{"readwrite:TD00":"notes:read"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	stdout, stderr, exitCode := runRunner(
		t,
		runner,
		workdir,
		scenarioDir,
		target.URL,
		authPath,
		"--use-entitlements",
	)
	if exitCode != 0 {
		t.Fatalf("exit = %d\nstderr=%s\nstdout=%s", exitCode, stderr, stdout)
	}
	if gotEntitlements != "notes:read" {
		t.Fatalf("x-cat-entitlements = %q", gotEntitlements)
	}
	if gotAuthorization != "" {
		t.Fatalf("Authorization = %q", gotAuthorization)
	}
}

func TestCLIAddsTestHeaderWhenFlagEnabled(t *testing.T) {
	var gotTestHeader string
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotTestHeader = r.Header.Get("X-Cat-Development")
		w.WriteHeader(http.StatusOK)
	}))
	defer target.Close()

	workdir, scenarioDir, authPath, runner := setupRunnerFixture(t)
	writeScenarioFile(t, scenarioDir, "GET-secure.md", tokenProviderScenario)
	if err := os.WriteFile(authPath, []byte(`{"readwrite:TD00":"literal-token"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	stdout, stderr, exitCode := runRunner(
		t,
		runner,
		workdir,
		scenarioDir,
		target.URL,
		authPath,
		"--use-test-header",
	)
	if exitCode != 0 {
		t.Fatalf("exit = %d\nstderr=%s\nstdout=%s", exitCode, stderr, stdout)
	}
	if gotTestHeader != "True" {
		t.Fatalf("X-Cat-Development = %q", gotTestHeader)
	}
}

func TestCLITokenProviderRuntimeFailureSetsTokenError(t *testing.T) {
	tokenProvider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "provider down", http.StatusServiceUnavailable)
	}))
	defer tokenProvider.Close()

	var targetCalls atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		targetCalls.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer target.Close()

	workdir, scenarioDir, _, runner := setupRunnerFixture(t)
	writeScenarioFile(t, scenarioDir, "GET-secure.md", tokenProviderScenario)
	tokenConfigPath := filepath.Join(workdir, "token-provider.json")
	if err := os.WriteFile(
		tokenConfigPath,
		[]byte(`{"tokenProviderUrl":"`+tokenProvider.URL+`","tokenProviderAuth":{"type":"None"}}`),
		0o644,
	); err != nil {
		t.Fatal(err)
	}

	stdout, stderr, exitCode := runRunner(
		t,
		runner,
		workdir,
		scenarioDir,
		target.URL,
		"",
		"--token-provider-config",
		tokenConfigPath,
	)
	if exitCode != 1 {
		t.Fatalf("exit = %d\nstderr=%s\nstdout=%s", exitCode, stderr, stdout)
	}
	out := decodeStructuredOutput(t, stdout)
	if len(out.Results) != 1 || out.Results[0].TokenError == "" {
		t.Fatalf("output = %+v", out)
	}
	if out.Results[0].TransportError != "" {
		t.Fatalf("transportError should be empty: %+v", out.Results[0])
	}
	if targetCalls.Load() != 0 {
		t.Fatalf("target API should not be called, got %d calls", targetCalls.Load())
	}
}
