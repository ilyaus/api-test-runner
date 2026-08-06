package engine

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/ilyaus/api-test-runner/internal/auth"
	"github.com/ilyaus/api-test-runner/internal/httpexec"
	"github.com/ilyaus/api-test-runner/internal/interpolate"
	"github.com/ilyaus/api-test-runner/internal/model"
	"github.com/ilyaus/api-test-runner/internal/report"
	"github.com/ilyaus/api-test-runner/internal/state"
)

// resolveHeaders substitutes auth <PLACEHOLDER> tokens in scenario headers using
// the auth config, verbatim (FR-009). Missing placeholders are validated up
// front by validateAuthPlaceholders, so substitution here should not fail; any
// residual error is surfaced as a scenario-level failure.
func (e *executor) resolveHeaders(s *model.Scenario) (map[string]string, *report.GlobalError) {
	if len(s.Headers) == 0 {
		return s.Headers, nil
	}
	resolved, err := interpolate.AuthHeaders(s.Headers, e.in.Auth)
	if err != nil {
		return nil, &report.GlobalError{Kind: report.KindInput, File: "", Detail: err.Error()}
	}
	return resolved, nil
}

// resolveDynamic substitutes {VARIABLE} runtime tokens in the scenario path and
// payload using captured state (FR-017). If any consumed variable is unavailable
// — because its producer has not run or failed (FR-021) — the scenario is
// skipped with a reason naming the missing variables, and no request is sent.
func (e *executor) resolveDynamic(s *model.Scenario) (path string, body []byte, skipReason string, ok bool) {
	get := func(name string) (string, bool) {
		v, found := e.state.Get(name)
		return v.Value, found
	}

	path, missing := interpolate.Vars(s.PathAndQuery, get)
	path = interpolate.ApplyRequestSubstitutions(path)

	if s.Payload != nil {
		resolved, miss := interpolate.Vars(string(*s.Payload), get)
		resolved = interpolate.ApplyRequestSubstitutions(resolved)
		body = []byte(resolved)
		missing = append(missing, miss...)
	}

	if len(missing) > 0 {
		seen := map[string]bool{}
		var names []string
		for _, m := range missing {
			if !seen[m] {
				seen[m] = true
				names = append(names, m)
			}
		}
		return "", nil, fmt.Sprintf("required precondition value(s) unavailable: %s", strings.Join(names, ", ")), false
	}
	return path, body, "", true
}

// capture records the runtime values a scenario produces (FR-017): after a
// producer passes, each declared ProducedValue is extracted from the response
// (JSON body field or response header) and stored in the thread-safe state for
// dependent scenarios.
func (e *executor) capture(ref scenarioRef, resp httpexec.Response) {
	s := ref.scenario
	for _, pv := range s.Produces {
		value, ok := extractProduced(pv, resp)
		if !ok {
			continue
		}
		e.state.Set(state.RuntimeValue{
			Name:       pv.Variable,
			Value:      value,
			ProducedBy: fmt.Sprintf("%s#%d", ref.file.Path, s.Number),
		})
	}
}

// extractProduced reads a produced value from a response, either a header value
// or a dotted JSON body field (e.g. ".noteId", ".data.id").
func extractProduced(pv model.ProducedValue, resp httpexec.Response) (string, bool) {
	if pv.IsHeader {
		v, ok := resp.Headers[pv.ResponseField]
		return v, ok
	}
	var doc interface{}
	if err := json.Unmarshal(resp.Body, &doc); err != nil {
		return "", false
	}
	cur := doc
	for _, key := range strings.Split(strings.TrimPrefix(pv.ResponseField, "."), ".") {
		if key == "" {
			continue
		}
		obj, ok := cur.(map[string]interface{})
		if !ok {
			return "", false
		}
		cur, ok = obj[key]
		if !ok {
			return "", false
		}
	}
	switch v := cur.(type) {
	case string:
		return v, true
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64), true
	case bool:
		return strconv.FormatBool(v), true
	case nil:
		return "", false
	default:
		return fmt.Sprintf("%v", v), true
	}
}

// validateAuth validates the auth configuration itself: it is a required runtime
// input and must define at least one named value (FR-004, FR-005). Presence of
// individual placeholders is checked in validateAuthPlaceholders once files are
// parsed (FR-010).
func validateAuth(in RunInput) []report.GlobalError {
	if in.Auth.Len() == 0 {
		return []report.GlobalError{{
			Kind:   report.KindInput,
			Detail: "authentication config is required and must define at least one named value (--auth-config)",
		}}
	}
	return nil
}

// validateAuthPlaceholders verifies that every <PLACEHOLDER> referenced by a
// scenario header is defined in the auth config (FR-010). Any missing name fails
// the run before requests are sent (kind input). Errors are aggregated and
// sorted for deterministic output.
func validateAuthPlaceholders(files []*parsedFile, cfg auth.AuthConfig) []report.GlobalError {
	var errs []report.GlobalError
	for _, pf := range files {
		for i := range pf.File.Scenarios {
			s := &pf.File.Scenarios[i]
			for _, name := range interpolate.MissingPlaceholders(s.Headers, cfg) {
				errs = append(errs, report.GlobalError{
					Kind:   report.KindInput,
					File:   pf.File.Path,
					Detail: fmt.Sprintf("scenario %d references undefined auth placeholder <%s>", s.Number, name),
				})
			}
		}
	}
	return errs
}

// validateRequestSubstitutionPlaceholders verifies that every <...> token used
// in request endpoint/payload fields is a supported substitution placeholder.
// Unsupported or malformed tokens fail the run before execution (FR-013e).
func validateRequestSubstitutionPlaceholders(files []*parsedFile) []report.GlobalError {
	var errs []report.GlobalError
	for _, pf := range files {
		for i := range pf.File.Scenarios {
			s := &pf.File.Scenarios[i]
			errFor := func(section, token string) report.GlobalError {
				return report.GlobalError{
					Kind: report.KindInput,
					File: pf.File.Path,
					Detail: fmt.Sprintf(
						"scenario %d %s contains unsupported or malformed substitution placeholder %s; supported forms are <string_of_N_characters> and <array_of_N_SchemaName_objects>",
						s.Number,
						section,
						token,
					),
				}
			}

			for _, tok := range interpolate.AngleTokens(s.PathAndQuery) {
				if _, err := interpolate.ParseStringOfCharactersPlaceholder(tok); err == nil {
					continue
				}
				if _, err := interpolate.ParseArrayObjectsPlaceholder(tok); err == nil {
					continue
				}
				errs = append(errs, errFor("endpoint", tok))
			}

			if s.Payload == nil {
				continue
			}
			for _, tok := range interpolate.AngleTokens(string(*s.Payload)) {
				if _, err := interpolate.ParseStringOfCharactersPlaceholder(tok); err == nil {
					continue
				}
				if _, err := interpolate.ParseArrayObjectsPlaceholder(tok); err == nil {
					continue
				}
				errs = append(errs, errFor("payload", tok))
			}
		}
	}
	return errs
}
