package interpolate

import (
	"testing"

	"github.com/ilyaus/api-test-runner/internal/auth"
)

func cfg() auth.AuthConfig {
	return auth.AuthConfig{Values: map[string]string{
		"ENTITLEMENTS_USER_1": "notes:read notes:write",
		"valid_oauth2_token":  "eyJhbGciOi.token",
	}}
}

func TestAuthValueSubstitutesVerbatim(t *testing.T) {
	got, err := AuthValue("Bearer <valid_oauth2_token>", cfg())
	if err != nil {
		t.Fatal(err)
	}
	if got != "Bearer eyJhbGciOi.token" {
		t.Fatalf("got %q", got)
	}
}

func TestAuthValueEntitlements(t *testing.T) {
	got, err := AuthValue("<ENTITLEMENTS_USER_1>", cfg())
	if err != nil || got != "notes:read notes:write" {
		t.Fatalf("got %q err %v", got, err)
	}
}

func TestAuthValueUndefinedErrors(t *testing.T) {
	if _, err := AuthValue("<ENTITLEMENTS_MISSING>", cfg()); err == nil {
		t.Fatal("expected error for undefined placeholder")
	}
}

func TestAuthHeaders(t *testing.T) {
	headers := map[string]string{
		"Authorization":      "Bearer <valid_oauth2_token>",
		"x-cat-entitlements": "<ENTITLEMENTS_USER_1>",
		"Accept":             "application/json",
	}
	out, err := AuthHeaders(headers, cfg())
	if err != nil {
		t.Fatal(err)
	}
	if out["Authorization"] != "Bearer eyJhbGciOi.token" {
		t.Errorf("authorization = %q", out["Authorization"])
	}
	if out["x-cat-entitlements"] != "notes:read notes:write" {
		t.Errorf("entitlements = %q", out["x-cat-entitlements"])
	}
	if out["Accept"] != "application/json" {
		t.Errorf("accept mutated = %q", out["Accept"])
	}
}

func TestMissingPlaceholders(t *testing.T) {
	headers := map[string]string{
		"a": "<ENTITLEMENTS_USER_1>",
		"b": "<ENTITLEMENTS_INVALID> <valid_oauth2_token>",
		"c": "<ENTITLEMENTS_OTHER>",
	}
	missing := MissingPlaceholders(headers, cfg())
	if len(missing) != 2 || missing[0] != "ENTITLEMENTS_INVALID" || missing[1] != "ENTITLEMENTS_OTHER" {
		t.Fatalf("missing = %v", missing)
	}
}
