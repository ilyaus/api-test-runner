package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/ilyaus/api-test-runner/internal/auth"
	"github.com/ilyaus/api-test-runner/internal/httpexec"
	"github.com/ilyaus/api-test-runner/internal/interpolate"
	"github.com/ilyaus/api-test-runner/internal/model"
	"github.com/ilyaus/api-test-runner/internal/report"
	"github.com/ilyaus/api-test-runner/internal/state"
	"github.com/ilyaus/api-test-runner/internal/tokenprovider"
)

const (
	entitlementsHeader = "x-cat-entitlements"
	testHeader         = "X-Cat-Development"
	testHeaderValue    = "True"
	sessionIDHeader    = "x-cat-session-id"
	apiKeyHeader       = "x-cat-api-key"
	apiKeyEnvVar       = "X_CAT_API_KEY"
)

// resolveHeaders substitutes auth <PLACEHOLDER> tokens in scenario headers using
// the auth config, verbatim (FR-009). Missing placeholders are validated up
// front by validateAuthPlaceholders, so substitution here should not fail; any
// residual error is surfaced as a scenario-level failure. When X_CAT_API_KEY is
// set in the environment, x-cat-api-key is appended to every resolved header
// map.
func (e *executor) resolveHeaders(
	ctx context.Context,
	s *model.Scenario,
) (map[string]string, string, *report.GlobalError) {
	out := make(map[string]string, len(s.Headers))

	var resolvedEntitlements string
	var hasResolvedEntitlements bool
	var capturedSessionID string
	for name, value := range s.Headers {
		resolvedAuth, err := interpolate.AuthValue(value, e.in.Auth)
		if err != nil {
			return nil, "", &report.GlobalError{
				Kind:   report.KindInput,
				Detail: fmt.Sprintf("header %q: %s", name, err.Error()),
			}
		}

		resolvedValue := resolvedAuth
		if strings.EqualFold(name, "Authorization") {
			useEntitlements := e.in.UseEntitlements && !e.in.TokenProvider.Enabled()
			providerValues := 0
			providerEntitlements := 0
			resolvedValue, err = interpolate.ReplaceUserTypePlaceholders(
				resolvedAuth,
				func(placeholder interpolate.UserTypePlaceholder) (string, error) {
					resolved, isEntitlements, sid, resolveErr := e.resolveUserTypePlaceholder(ctx, placeholder)
					if sid != "" {
						capturedSessionID = sid
					}
					if e.in.TokenProvider.Enabled() {
						providerValues++
						if isEntitlements {
							providerEntitlements++
						}
					}
					return resolved, resolveErr
				},
			)
			if err != nil {
				var runtimeTokenErr *tokenRuntimeError
				if ok := asTokenRuntimeError(err, &runtimeTokenErr); ok {
					return nil, runtimeTokenErr.Detail, nil
				}
				return nil, "", &report.GlobalError{
					Kind:   report.KindInput,
					Detail: err.Error(),
				}
			}
			if e.in.TokenProvider.Enabled() {
				useEntitlements = providerValues > 0 && providerValues == providerEntitlements
			}
			if useEntitlements {
				resolvedEntitlements = resolvedValue
				hasResolvedEntitlements = true
				continue
			}
		}
		out[name] = resolvedValue
	}
	if hasResolvedEntitlements {
		out[entitlementsHeader] = resolvedEntitlements
	}
	if e.in.UseTestHeader {
		out[testHeader] = testHeaderValue
	}
	if e.in.UseSessionId && capturedSessionID != "" {
		out[sessionIDHeader] = capturedSessionID
	}
	if apiKey := os.Getenv(apiKeyEnvVar); apiKey != "" {
		out[apiKeyHeader] = apiKey
	}
	return out, "", nil
}

type tokenRuntimeError struct {
	Detail string
}

func (e *tokenRuntimeError) Error() string {
	if e == nil {
		return ""
	}
	return e.Detail
}

func asTokenRuntimeError(err error, target **tokenRuntimeError) bool {
	var runtimeErr *tokenRuntimeError
	if errors.As(err, &runtimeErr) {
		*target = runtimeErr
		return true
	}
	return false
}

func (e *executor) resolveUserTypePlaceholder(
	ctx context.Context,
	placeholder interpolate.UserTypePlaceholder,
) (value string, isEntitlements bool, sessionID string, err error) {
	if e.in.TokenProvider.Enabled() {
		if e.tokenClient == nil {
			return "", false, "", fmt.Errorf("token provider is configured but no client is available")
		}
		req := tokenprovider.TokenRequest{
			UserType:         placeholder.UserType,
			ProvideSessionId: e.in.UseSessionId,
		}
		if e.in.UseEntitlements {
			req.Domain = e.in.Domain
		}
		token, fetchErr := e.tokenClient.FetchToken(ctx, req)
		if fetchErr != nil {
			return "", false, "", &tokenRuntimeError{Detail: fetchErr.Error()}
		}
		if e.in.UseEntitlements && strings.TrimSpace(token.Entitlements) != "" {
			return token.Entitlements, true, token.SessionId, nil
		}
		return token.Token, false, token.SessionId, nil
	}
	v, ok := e.in.Auth.Get(placeholder.UserType)
	if !ok {
		return "", false, "", fmt.Errorf("user type %q is not defined in auth config", placeholder.UserType)
	}
	return v, e.in.UseEntitlements, "", nil
}

// resolveDynamic substitutes {VARIABLE} runtime tokens in the scenario path,
// payload, and expected response body using captured state (FR-017). If any
// consumed variable is unavailable — because its producer has not run or
// failed (FR-021) — the scenario is skipped with a reason naming the missing
// variables, and no request is sent. The returned ExpectedResult has its body
// resolved so both assertion and reporting compare against the captured value
// rather than the literal {VARIABLE} token (fixes expected-body assertions
// that reference a runtime precondition value).
func (e *executor) resolveDynamic(s *model.Scenario) (path string, body []byte, expected model.ExpectedResult, skipReason string, ok bool) {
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

	expected = s.Expected
	if s.Expected.Body != nil {
		resolvedBody, miss := interpolate.Vars(string(*s.Expected.Body), get)
		missing = append(missing, miss...)
		raw := json.RawMessage(resolvedBody)
		expected.Body = &raw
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
		return "", nil, model.ExpectedResult{}, fmt.Sprintf("required precondition value(s) unavailable: %s", strings.Join(names, ", ")), false
	}
	return path, body, expected, "", true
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

// validateAuthenticationMode requires exactly one runtime authorization source.
func validateAuthenticationMode(in RunInput) []report.GlobalError {
	hasAuth := in.Auth.Len() > 0
	hasTokenProvider := !in.TokenProvider.IsZero()
	if hasAuth == hasTokenProvider {
		return []report.GlobalError{{
			Kind:   report.KindInput,
			Detail: "exactly one authentication source is required: auth config or token provider config",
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

// validateUserTypePlaceholders ensures Authorization user types are well-formed
// and resolvable before execution begins.
func validateUserTypePlaceholders(
	files []*parsedFile,
	cfg auth.AuthConfig,
	tokenCfg tokenprovider.Config,
) []report.GlobalError {
	var errs []report.GlobalError
	for _, pf := range files {
		for i := range pf.File.Scenarios {
			s := &pf.File.Scenarios[i]
			seenMissing := map[string]bool{}
			for header, value := range s.Headers {
				if !strings.EqualFold(header, "Authorization") {
					continue
				}
				placeholders, err := interpolate.UserTypePlaceholders(value)
				if err != nil {
					errs = append(errs, report.GlobalError{
						Kind:   report.KindInput,
						File:   pf.File.Path,
						Detail: fmt.Sprintf("scenario %d header %q: %s", s.Number, header, err.Error()),
					})
					continue
				}
				if tokenCfg.Enabled() {
					continue
				}
				for _, placeholder := range placeholders {
					if _, ok := cfg.Get(placeholder.UserType); ok || seenMissing[placeholder.UserType] {
						continue
					}
					seenMissing[placeholder.UserType] = true
					errs = append(errs, report.GlobalError{
						Kind: report.KindInput,
						File: pf.File.Path,
						Detail: fmt.Sprintf(
							"scenario %d user type %q is not defined in auth config",
							s.Number,
							placeholder.UserType,
						),
					})
				}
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
