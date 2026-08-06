package engine

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ilyaus/api-test-runner/internal/auth"
	"github.com/ilyaus/api-test-runner/internal/model"
	"github.com/ilyaus/api-test-runner/internal/report"
	"github.com/ilyaus/api-test-runner/internal/tokenprovider"
)

func rawJSON(t *testing.T, s string) *json.RawMessage {
	t.Helper()
	r := json.RawMessage(s)
	return &r
}

func TestValidateRequestSubstitutionPlaceholdersAcceptsSupportedTokens(t *testing.T) {
	t.Parallel()

	files := []*parsedFile{{
		File: model.ScenarioFile{
			Path: "samples/POST-notes.md",
			Scenarios: []model.Scenario{{
				Number:       1,
				Method:       "POST",
				PathAndQuery: "/notes?seed=<string_of_8_characters>",
				Payload:      rawJSON(t, `{"items":"<array_of_2_CreateNoteRequest_objects>"}`),
			}},
		},
	}}

	if errs := validateRequestSubstitutionPlaceholders(files); len(errs) != 0 {
		t.Fatalf("unexpected errors: %+v", errs)
	}
}

func TestValidateRequestSubstitutionPlaceholdersFailsUnsupportedInEndpoint(t *testing.T) {
	t.Parallel()

	files := []*parsedFile{{
		File: model.ScenarioFile{
			Path: "samples/GET-notes.md",
			Scenarios: []model.Scenario{{
				Number:       2,
				Method:       "GET",
				PathAndQuery: "/notes/<valid_oauth2_token>",
			}},
		},
	}}

	errs := validateRequestSubstitutionPlaceholders(files)
	if len(errs) != 1 {
		t.Fatalf("expected 1 error, got %+v", errs)
	}
	if !strings.Contains(errs[0].Detail, "scenario 2 endpoint") ||
		!strings.Contains(errs[0].Detail, "<valid_oauth2_token>") {
		t.Fatalf("unexpected detail: %q", errs[0].Detail)
	}
}

func TestValidateRequestSubstitutionPlaceholdersFailsMalformedInPayload(t *testing.T) {
	t.Parallel()

	files := []*parsedFile{{
		File: model.ScenarioFile{
			Path: "samples/POST-bulk.md",
			Scenarios: []model.Scenario{{
				Number:       3,
				Method:       "POST",
				PathAndQuery: "/notes/bulk",
				Payload:      rawJSON(t, `{"items":"<array_of_2__objects>"}`),
			}},
		},
	}}

	errs := validateRequestSubstitutionPlaceholders(files)
	if len(errs) != 1 {
		t.Fatalf("expected 1 error, got %+v", errs)
	}
	if !strings.Contains(errs[0].Detail, "scenario 3 payload") ||
		!strings.Contains(errs[0].Detail, "<array_of_2__objects>") {
		t.Fatalf("unexpected detail: %q", errs[0].Detail)
	}
}

func TestRunReturnsGlobalErrorForMalformedRequestSubstitution(t *testing.T) {
	t.Parallel()

	input := scenarioWithAuthorization("<valid_oauth2_token>")
	input.Content = strings.Replace(input.Content, "`GET /secure`", "`GET /widgets/<array_of_2__objects>`", 1)
	rep, err := Run(context.Background(), RunInput{
		Inputs:  []FileInput{input},
		BaseURL: "http://localhost:8080",
		Auth:    auth.AuthConfig{Values: map[string]string{"valid_oauth2_token": "token"}},
	})
	if err != nil {
		t.Fatalf("Run error = %v", err)
	}
	if rep.Outcome != report.OutcomeFailure || len(rep.GlobalErrors) != 1 {
		t.Fatalf("report = %+v", rep)
	}
	if rep.GlobalErrors[0].Kind != report.KindInput ||
		!strings.Contains(rep.GlobalErrors[0].Detail, "<array_of_2__objects>") {
		t.Fatalf("global error = %+v", rep.GlobalErrors[0])
	}
}

func TestValidateUserTypePlaceholdersFailsForMalformedAndMissingValues(t *testing.T) {
	t.Parallel()

	files := []*parsedFile{{
		File: model.ScenarioFile{
			Path: "docs/samples/GET-notes.md",
			Scenarios: []model.Scenario{
				{Number: 1, Headers: map[string]string{"Authorization": "<USERTYPE|>"}},
				{Number: 2, Headers: map[string]string{"Authorization": "<USERTYPE|readwrite:TD00>"}},
			},
		},
	}}

	errs := validateUserTypePlaceholders(files, auth.AuthConfig{Values: map[string]string{}}, tokenprovider.Config{})
	if len(errs) != 2 {
		t.Fatalf("errors = %+v", errs)
	}
	if !strings.Contains(errs[0].Detail, "empty value") ||
		!strings.Contains(errs[1].Detail, "readwrite:TD00") {
		t.Fatalf("unexpected errors = %+v", errs)
	}
}

func TestResolveHeadersUsesAuthConfigForUserType(t *testing.T) {
	t.Parallel()

	exec := newExecutor(RunInput{
		Auth: auth.AuthConfig{Values: map[string]string{"readwrite:TD00": "literal-token"}},
	}, &http.Client{})

	headers, tokenErr, gerr := exec.resolveHeaders(context.Background(), &model.Scenario{
		Headers: map[string]string{"Authorization": "<USERTYPE|readwrite:TD00>"},
	})
	if gerr != nil || tokenErr != "" {
		t.Fatalf("tokenErr=%q gerr=%+v", tokenErr, gerr)
	}
	if got := headers["Authorization"]; got != "literal-token" {
		t.Fatalf("authorization = %q", got)
	}
}

func TestResolveHeadersUsesEntitlementsFromAuthConfig(t *testing.T) {
	t.Parallel()

	exec := newExecutor(RunInput{
		Auth:            auth.AuthConfig{Values: map[string]string{"readwrite:TD00": "notes:read"}},
		UseEntitlements: true,
	}, &http.Client{})

	headers, tokenErr, gerr := exec.resolveHeaders(context.Background(), &model.Scenario{
		Headers: map[string]string{"Authorization": "<USERTYPE|readwrite:TD00>"},
	})
	if gerr != nil || tokenErr != "" {
		t.Fatalf("tokenErr=%q gerr=%+v", tokenErr, gerr)
	}
	if got := headers[entitlementsHeader]; got != "notes:read" {
		t.Fatalf("%s = %q", entitlementsHeader, got)
	}
	if got := headers["Authorization"]; got != "" {
		t.Fatalf("Authorization = %q", got)
	}
}

func TestResolveHeadersUsesTokenProviderUserTypePayload(t *testing.T) {
	t.Parallel()

	var gotRequestBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		gotRequestBody = string(body)
		_ = json.NewEncoder(w).Encode(map[string]string{"token": "live-token"})
	}))
	defer srv.Close()

	exec := newExecutor(RunInput{
		TokenProvider: tokenprovider.Config{
			URL:  srv.URL,
			Auth: tokenprovider.AuthConfig{Type: tokenprovider.AuthTypeNone},
		}.WithDefaults(),
	}, &http.Client{})

	headers, tokenErr, gerr := exec.resolveHeaders(context.Background(), &model.Scenario{
		Headers: map[string]string{"Authorization": "<USERTYPE|readwrite:TD00>"},
	})
	if gerr != nil || tokenErr != "" {
		t.Fatalf("tokenErr=%q gerr=%+v", tokenErr, gerr)
	}
	if got := headers["Authorization"]; got != "live-token" {
		t.Fatalf("authorization = %q", got)
	}
	if gotRequestBody != `{"userType":"readwrite:TD00"}` {
		t.Fatalf("request body = %s", gotRequestBody)
	}
}

func TestResolveHeadersUsesTokenProviderEntitlementsWhenAvailable(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{
			"token":        "live-token",
			"entitlements": "notes:read notes:write",
		})
	}))
	defer srv.Close()

	exec := newExecutor(RunInput{
		TokenProvider: tokenprovider.Config{
			URL:  srv.URL,
			Auth: tokenprovider.AuthConfig{Type: tokenprovider.AuthTypeNone},
		}.WithDefaults(),
		UseEntitlements: true,
	}, &http.Client{})

	headers, tokenErr, gerr := exec.resolveHeaders(context.Background(), &model.Scenario{
		Headers: map[string]string{"Authorization": "<USERTYPE|readwrite:TD00>"},
	})
	if gerr != nil || tokenErr != "" {
		t.Fatalf("tokenErr=%q gerr=%+v", tokenErr, gerr)
	}
	if got := headers[entitlementsHeader]; got != "notes:read notes:write" {
		t.Fatalf("%s = %q", entitlementsHeader, got)
	}
	if got := headers["Authorization"]; got != "" {
		t.Fatalf("Authorization = %q", got)
	}
}

func TestResolveHeadersFallsBackToProviderTokenWithoutEntitlements(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"token": "live-token"})
	}))
	defer srv.Close()

	exec := newExecutor(RunInput{
		TokenProvider: tokenprovider.Config{
			URL:  srv.URL,
			Auth: tokenprovider.AuthConfig{Type: tokenprovider.AuthTypeNone},
		}.WithDefaults(),
		UseEntitlements: true,
	}, &http.Client{})

	headers, tokenErr, gerr := exec.resolveHeaders(context.Background(), &model.Scenario{
		Headers: map[string]string{"Authorization": "<USERTYPE|readwrite:TD00>"},
	})
	if gerr != nil || tokenErr != "" {
		t.Fatalf("tokenErr=%q gerr=%+v", tokenErr, gerr)
	}
	if got := headers["Authorization"]; got != "live-token" {
		t.Fatalf("Authorization = %q", got)
	}
	if got := headers[entitlementsHeader]; got != "" {
		t.Fatalf("%s = %q", entitlementsHeader, got)
	}
}

func TestResolveHeadersLeavesUserTypeOutsideAuthorizationUnchanged(t *testing.T) {
	t.Parallel()

	exec := newExecutor(RunInput{
		Auth: auth.AuthConfig{Values: map[string]string{"readwrite:TD00": "literal-token"}},
	}, &http.Client{})

	headers, tokenErr, gerr := exec.resolveHeaders(context.Background(), &model.Scenario{
		Headers: map[string]string{"X-User-Type": "<USERTYPE|readwrite:TD00>"},
	})
	if gerr != nil || tokenErr != "" {
		t.Fatalf("tokenErr=%q gerr=%+v", tokenErr, gerr)
	}
	if got := headers["X-User-Type"]; got != "<USERTYPE|readwrite:TD00>" {
		t.Fatalf("X-User-Type = %q", got)
	}
}

func TestResolveHeadersSendsProvideSessionIdToTokenProvider(t *testing.T) {
	t.Parallel()

	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotBody, _ = io.ReadAll(r.Body)
		_ = json.NewEncoder(w).Encode(map[string]string{"token": "tok", "sessionId": "sess-123"})
	}))
	defer srv.Close()

	exec := newExecutor(RunInput{
		TokenProvider: tokenprovider.Config{
			URL:  srv.URL,
			Auth: tokenprovider.AuthConfig{Type: tokenprovider.AuthTypeNone},
		}.WithDefaults(),
		UseSessionId: true,
	}, &http.Client{})

	headers, tokenErr, gerr := exec.resolveHeaders(context.Background(), &model.Scenario{
		Headers: map[string]string{"Authorization": "<USERTYPE|readwrite:TD00>"},
	})
	if gerr != nil || tokenErr != "" {
		t.Fatalf("tokenErr=%q gerr=%+v", tokenErr, gerr)
	}
	if got := headers[sessionIDHeader]; got != "sess-123" {
		t.Fatalf("%s = %q", sessionIDHeader, got)
	}

	var reqMap map[string]interface{}
	if err := json.Unmarshal(gotBody, &reqMap); err != nil {
		t.Fatalf("unmarshal request: %v", err)
	}
	if reqMap["provideSessionId"] != true {
		t.Fatalf("provideSessionId = %v, want true", reqMap["provideSessionId"])
	}
}

func TestResolveHeadersOmitsSessionIdHeaderWhenFlagNotSet(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"token": "tok", "sessionId": "sess-123"})
	}))
	defer srv.Close()

	exec := newExecutor(RunInput{
		TokenProvider: tokenprovider.Config{
			URL:  srv.URL,
			Auth: tokenprovider.AuthConfig{Type: tokenprovider.AuthTypeNone},
		}.WithDefaults(),
	}, &http.Client{})

	headers, tokenErr, gerr := exec.resolveHeaders(context.Background(), &model.Scenario{
		Headers: map[string]string{"Authorization": "<USERTYPE|readwrite:TD00>"},
	})
	if gerr != nil || tokenErr != "" {
		t.Fatalf("tokenErr=%q gerr=%+v", tokenErr, gerr)
	}
	if got := headers[sessionIDHeader]; got != "" {
		t.Fatalf("%s unexpectedly set to %q", sessionIDHeader, got)
	}
}

func TestResolveHeadersSendsDomainToTokenProvider(t *testing.T) {
	t.Parallel()

	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotBody, _ = io.ReadAll(r.Body)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"token":        "tok",
			"entitlements": "notes:read",
		})
	}))
	defer srv.Close()

	exec := newExecutor(RunInput{
		TokenProvider: tokenprovider.Config{
			URL:  srv.URL,
			Auth: tokenprovider.AuthConfig{Type: tokenprovider.AuthTypeNone},
		}.WithDefaults(),
		UseEntitlements: true,
		Domain:          "notes",
	}, &http.Client{})

	headers, tokenErr, gerr := exec.resolveHeaders(context.Background(), &model.Scenario{
		Headers: map[string]string{"Authorization": "<USERTYPE|readwrite:TD00>"},
	})
	if gerr != nil || tokenErr != "" {
		t.Fatalf("tokenErr=%q gerr=%+v", tokenErr, gerr)
	}
	if got := headers[entitlementsHeader]; got != "notes:read" {
		t.Fatalf("%s = %q", entitlementsHeader, got)
	}

	var reqMap map[string]interface{}
	if err := json.Unmarshal(gotBody, &reqMap); err != nil {
		t.Fatalf("unmarshal request: %v", err)
	}
	if reqMap["domain"] != "notes" {
		t.Fatalf("domain = %v, want 'notes'", reqMap["domain"])
	}
}

func TestResolveHeadersAddsApiKeyHeaderFromEnvVar(t *testing.T) {
	// t.Setenv is not compatible with t.Parallel
	t.Setenv("X_CAT_API_KEY", "my-api-key-value")

	exec := newExecutor(RunInput{
		Auth: auth.AuthConfig{Values: map[string]string{"readwrite:TD00": "tok"}},
	}, &http.Client{})

	headers, tokenErr, gerr := exec.resolveHeaders(context.Background(), &model.Scenario{
		Headers: map[string]string{"Authorization": "<USERTYPE|readwrite:TD00>"},
	})
	if gerr != nil || tokenErr != "" {
		t.Fatalf("tokenErr=%q gerr=%+v", tokenErr, gerr)
	}
	if got := headers[apiKeyHeader]; got != "my-api-key-value" {
		t.Fatalf("%s = %q", apiKeyHeader, got)
	}
}

func TestResolveHeadersAddsTestHeaderWhenEnabled(t *testing.T) {
	t.Parallel()

	exec := newExecutor(RunInput{
		Auth:          auth.AuthConfig{Values: map[string]string{"readwrite:TD00": "tok"}},
		UseTestHeader: true,
	}, &http.Client{})

	headers, tokenErr, gerr := exec.resolveHeaders(context.Background(), &model.Scenario{
		Headers: map[string]string{"Authorization": "<USERTYPE|readwrite:TD00>"},
	})
	if gerr != nil || tokenErr != "" {
		t.Fatalf("tokenErr=%q gerr=%+v", tokenErr, gerr)
	}
	if got := headers[testHeader]; got != testHeaderValue {
		t.Fatalf("%s = %q", testHeader, got)
	}
}

func TestResolveHeadersAddsApiKeyHeaderWhenNoScenarioHeaders(t *testing.T) {
	// t.Setenv is not compatible with t.Parallel
	t.Setenv("X_CAT_API_KEY", "key-for-all-calls")

	exec := newExecutor(RunInput{
		Auth: auth.AuthConfig{Values: map[string]string{}},
	}, &http.Client{})

	headers, tokenErr, gerr := exec.resolveHeaders(context.Background(), &model.Scenario{
		Headers: nil,
	})
	if gerr != nil || tokenErr != "" {
		t.Fatalf("tokenErr=%q gerr=%+v", tokenErr, gerr)
	}
	if got := headers[apiKeyHeader]; got != "key-for-all-calls" {
		t.Fatalf("%s = %q", apiKeyHeader, got)
	}
}

func TestResolveHeadersSkipsApiKeyHeaderWhenEnvVarAbsent(t *testing.T) {
	t.Parallel()

	// Ensure env var is not set — t.Setenv with empty string still sets it, so
	// we rely on it not being present in a parallel test environment.
	exec := newExecutor(RunInput{
		Auth: auth.AuthConfig{Values: map[string]string{"readwrite:TD00": "tok"}},
	}, &http.Client{})

	headers, tokenErr, gerr := exec.resolveHeaders(context.Background(), &model.Scenario{
		Headers: map[string]string{"Authorization": "<USERTYPE|readwrite:TD00>"},
	})
	if gerr != nil || tokenErr != "" {
		t.Fatalf("tokenErr=%q gerr=%+v", tokenErr, gerr)
	}
	if got, ok := headers[apiKeyHeader]; ok {
		t.Fatalf("%s unexpectedly present: %q", apiKeyHeader, got)
	}
}

func TestValidateInputsFailsForSessionIdWithoutTokenProvider(t *testing.T) {
	t.Parallel()

	errs := validateInputs(RunInput{
		ScenariosPath: "scenarios/",
		BaseURL:       "http://localhost:8080",
		Auth:          auth.AuthConfig{Values: map[string]string{"u": "v"}},
		UseSessionId:  true,
	})

	found := false
	for _, e := range errs {
		if strings.Contains(e.Detail, "--use-session-id") && strings.Contains(e.Detail, "token provider") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected session-id validation error, got: %+v", errs)
	}
}

func TestValidateInputsFailsForEntitlementsWithoutDomain(t *testing.T) {
	t.Parallel()

	errs := validateInputs(RunInput{
		ScenariosPath: "scenarios/",
		BaseURL:       "http://localhost:8080",
		TokenProvider: tokenprovider.Config{
			URL:  "http://tp.example.com",
			Auth: tokenprovider.AuthConfig{Type: tokenprovider.AuthTypeNone},
		}.WithDefaults(),
		UseEntitlements: true,
		Domain:          "",
	})

	found := false
	for _, e := range errs {
		if strings.Contains(e.Detail, "--domain") && strings.Contains(e.Detail, "--use-entitlements") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected domain validation error, got: %+v", errs)
	}
}
