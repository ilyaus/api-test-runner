package engine

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ilyaus/api-test-runner/internal/auth"
	"github.com/ilyaus/api-test-runner/internal/report"
	"github.com/ilyaus/api-test-runner/internal/tokenprovider"
)

func TestRunFailsFastWhenUserTypeIsMissingFromAuthConfig(t *testing.T) {
	t.Parallel()

	rep, err := Run(context.Background(), RunInput{
		Inputs:  []FileInput{scenarioWithAuthorization("<USERTYPE|readwrite:TD00>")},
		BaseURL: "http://localhost:8080",
		Auth:    auth.AuthConfig{Values: map[string]string{"known": "value"}},
	})
	if err != nil {
		t.Fatalf("Run error = %v", err)
	}
	if rep.Outcome != report.OutcomeFailure || len(rep.GlobalErrors) == 0 {
		t.Fatalf("report = %+v", rep)
	}
	if !strings.Contains(rep.GlobalErrors[0].Detail, "readwrite:TD00") {
		t.Fatalf("global error detail = %q", rep.GlobalErrors[0].Detail)
	}
}

func TestRunFailsFastWhenUserTypePlaceholderIsMalformed(t *testing.T) {
	t.Parallel()

	rep, err := Run(context.Background(), RunInput{
		Inputs:  []FileInput{scenarioWithAuthorization("<USERTYPE|>")},
		BaseURL: "http://localhost:8080",
		Auth:    auth.AuthConfig{Values: map[string]string{"known": "value"}},
	})
	if err != nil {
		t.Fatalf("Run error = %v", err)
	}
	if rep.Outcome != report.OutcomeFailure || len(rep.GlobalErrors) == 0 {
		t.Fatalf("report = %+v", rep)
	}
	if !strings.Contains(rep.GlobalErrors[0].Detail, "empty value") {
		t.Fatalf("global error detail = %q", rep.GlobalErrors[0].Detail)
	}
}

func TestRunFailsFastWhenTokenProviderConfigInvalid(t *testing.T) {
	t.Parallel()

	rep, err := Run(context.Background(), RunInput{
		Inputs:        []FileInput{scenarioWithAuthorization("<USERTYPE|readwrite:TD00>")},
		BaseURL:       "http://localhost:8080",
		TokenProvider: tokenprovider.Config{Timeout: time.Second},
	})
	if err != nil {
		t.Fatalf("Run error = %v", err)
	}
	if rep.Outcome != report.OutcomeFailure || len(rep.GlobalErrors) == 0 {
		t.Fatalf("report = %+v", rep)
	}
	if !strings.Contains(rep.GlobalErrors[0].Detail, "invalid token provider config") {
		t.Fatalf("global error detail = %q", rep.GlobalErrors[0].Detail)
	}
}

func TestDryRunDoesNotRequireRuntimeConfiguration(t *testing.T) {
	t.Parallel()

	rep, err := Run(context.Background(), RunInput{
		Inputs: []FileInput{scenarioWithAuthorization("<missing_token>")},
		DryRun: true,
	})
	if err != nil {
		t.Fatalf("Run error = %v", err)
	}
	if rep.Outcome != report.OutcomeSuccess {
		t.Fatalf("report = %+v", rep)
	}
	if rep.BaseURL != "" || rep.Summary.Total != 1 || rep.Summary.Passed != 1 {
		t.Fatalf("unexpected dry-run report: %+v", rep)
	}
}

func scenarioWithAuthorization(authorization string) FileInput {
	return FileInput{
		Path: "GET-secure.md",
		Content: `# GET /secure - Test Scenarios

Base URL: ` + "`http://documentary`" + `

---

## Scenario 1: authorization

**Purpose:** Verify authorization resolution.

**Endpoint:** ` + "`GET /secure`" + `

**Payload:** N/A

**Headers:**

` + "```json" + `
{ "Authorization": "` + authorization + `" }
` + "```" + `

**Expected Result:**

- **Status Code:** 200 OK
- **Response Body:** Empty (no content schema defined)
`,
	}
}
