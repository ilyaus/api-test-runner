package engine

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/ilyaus/api-test-runner/internal/auth"
	"github.com/ilyaus/api-test-runner/internal/model"
	"github.com/ilyaus/api-test-runner/internal/report"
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

	err := validateRequestSubstitutionPlaceholders(files)
	if len(err) != 0 {
		t.Fatalf("unexpected errors: %+v", err)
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

	err := validateRequestSubstitutionPlaceholders(files)
	if len(err) != 1 {
		t.Fatalf("expected 1 error, got %+v", err)
	}
	if !strings.Contains(err[0].Detail, "scenario 2 endpoint") || !strings.Contains(err[0].Detail, "<valid_oauth2_token>") {
		t.Fatalf("unexpected detail: %q", err[0].Detail)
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

	err := validateRequestSubstitutionPlaceholders(files)
	if len(err) != 1 {
		t.Fatalf("expected 1 error, got %+v", err)
	}
	if !strings.Contains(err[0].Detail, "scenario 3 payload") || !strings.Contains(err[0].Detail, "<array_of_2__objects>") {
		t.Fatalf("unexpected detail: %q", err[0].Detail)
	}
}

func TestRunReturnsGlobalErrorForMalformedRequestSubstitution(t *testing.T) {
	t.Parallel()

	content := `# GET /widgets - Test Scenarios

Source: ` + "`" + `specs/contracts/widgets-api.yaml` + "`" + `

Base URL: ` + "`" + `http://localhost:8080` + "`" + `

---

## Scenario 1: malformed request substitution

**Purpose:** Validate malformed substitution fails before execution.

**Endpoint:** ` + "`" + `GET /widgets/<array_of_2__objects>` + "`" + `

**Payload:** N/A

**Headers:**

` + "```json" + `
{
  "Authorization": "Bearer <valid_oauth2_token>",
  "x-cat-entitlements": "<ENTITLEMENTS_USER_1>",
  "Accept": "application/json"
}
` + "```" + `

**Expected Result:**

- **Status Code:** 200 OK
- **Response Body:** Empty (no content schema defined)
`

	rep, err := Run(context.Background(), RunInput{
		Inputs:  []FileInput{{Path: "GET-widgets.md", Content: content}},
		BaseURL: "http://localhost:8080",
		Auth: auth.AuthConfig{Values: map[string]string{
			"valid_oauth2_token":  "token",
			"ENTITLEMENTS_USER_1": "notes:read",
		}},
	})
	if err != nil {
		t.Fatalf("Run error = %v", err)
	}
	if rep.Outcome != report.OutcomeFailure {
		t.Fatalf("Outcome = %q, want %q", rep.Outcome, report.OutcomeFailure)
	}
	if len(rep.GlobalErrors) != 1 {
		t.Fatalf("GlobalErrors = %+v, want exactly 1", rep.GlobalErrors)
	}
	if rep.GlobalErrors[0].Kind != report.KindInput {
		t.Fatalf("Kind = %q, want %q", rep.GlobalErrors[0].Kind, report.KindInput)
	}
	if !strings.Contains(rep.GlobalErrors[0].Detail, "<array_of_2__objects>") {
		t.Fatalf("unexpected detail: %q", rep.GlobalErrors[0].Detail)
	}
}
