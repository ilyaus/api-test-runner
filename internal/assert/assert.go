// Package assert performs semantic/structural comparison of an actual HTTP
// response against a scenario's expected result. Body comparison follows
// FR-015a: every expected field must be present; concrete values compare by
// equality; semantic tokens (<present_string>, <string>, <number>, <uuid>,
// <datetime>) assert type/presence; extra fields in the actual response are
// ignored.
package assert

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/ilyaus/api-test-runner/internal/httpexec"
	"github.com/ilyaus/api-test-runner/internal/model"
	"github.com/ilyaus/api-test-runner/internal/report"
)

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// Assert compares resp against exp and returns one AssertionDiff per mismatch.
// An empty slice means the scenario passed.
func Assert(exp model.ExpectedResult, resp httpexec.Response) []report.AssertionDiff {
	var diffs []report.AssertionDiff

	if exp.StatusCode != 0 && exp.StatusCode != resp.StatusCode {
		diffs = append(diffs, report.AssertionDiff{
			Kind:     report.DiffStatus,
			Expected: fmt.Sprintf("%d", exp.StatusCode),
			Actual:   fmt.Sprintf("%d", resp.StatusCode),
		})
	}

	for name, want := range exp.Headers {
		got := resp.Headers[http.CanonicalHeaderKey(name)]
		if !matchString(want, got) {
			diffs = append(diffs, report.AssertionDiff{
				Kind:     report.DiffHeader,
				Path:     name,
				Expected: want,
				Actual:   got,
			})
		}
	}

	diffs = append(diffs, assertBody(exp, resp.Body)...)
	return diffs
}

func assertBody(exp model.ExpectedResult, actualBody []byte) []report.AssertionDiff {
	if exp.Body == nil {
		return nil
	}
	var expected interface{}
	if err := json.Unmarshal(*exp.Body, &expected); err != nil {
		return nil // malformed expected body is a parse-time concern
	}
	var actual interface{}
	if err := json.Unmarshal(actualBody, &actual); err != nil {
		return []report.AssertionDiff{{
			Kind:     report.DiffBody,
			Path:     "",
			Expected: "valid JSON body",
			Actual:   truncate(string(actualBody)),
		}}
	}
	var diffs []report.AssertionDiff
	matchValue("", expected, actual, &diffs)
	return diffs
}

func matchValue(path string, expected, actual interface{}, diffs *[]report.AssertionDiff) {
	switch exp := expected.(type) {
	case string:
		if isToken(exp) {
			if ok, want := matchTokenValue(exp, actual); !ok {
				*diffs = append(*diffs, bodyDiff(path, want, actual))
			}
			return
		}
		if s, ok := actual.(string); !ok || !matchString(exp, s) {
			*diffs = append(*diffs, bodyDiff(path, exp, actual))
		}
	case float64:
		if n, ok := actual.(float64); !ok || n != exp {
			*diffs = append(*diffs, bodyDiff(path, fmt.Sprintf("%v", exp), actual))
		}
	case bool:
		if b, ok := actual.(bool); !ok || b != exp {
			*diffs = append(*diffs, bodyDiff(path, fmt.Sprintf("%v", exp), actual))
		}
	case nil:
		if actual != nil {
			*diffs = append(*diffs, bodyDiff(path, "null", actual))
		}
	case map[string]interface{}:
		am, ok := actual.(map[string]interface{})
		if !ok {
			*diffs = append(*diffs, bodyDiff(path, "object", actual))
			return
		}
		for k, ev := range exp {
			av, present := am[k]
			child := joinPath(path, k)
			if !present {
				*diffs = append(*diffs, report.AssertionDiff{Kind: report.DiffBody, Path: child, Expected: describe(ev), Actual: "<absent>"})
				continue
			}
			matchValue(child, ev, av, diffs)
		}
	case []interface{}:
		as, ok := actual.([]interface{})
		if !ok {
			*diffs = append(*diffs, bodyDiff(path, "array", actual))
			return
		}
		for i, ev := range exp {
			child := fmt.Sprintf("%s[%d]", path, i)
			if i >= len(as) {
				*diffs = append(*diffs, report.AssertionDiff{Kind: report.DiffBody, Path: child, Expected: describe(ev), Actual: "<absent>"})
				continue
			}
			matchValue(child, ev, as[i], diffs)
		}
	}
}

// matchString applies token-or-equality matching to a header value. A value may
// be a single token (e.g. "<uuid>"), a literal, or a literal with embedded
// tokens (e.g. "/notes/<uuid>"), in which case it is matched as a pattern.
func matchString(want, got string) bool {
	if isToken(want) {
		ok, _ := matchTokenValue(want, got)
		return ok
	}
	if !embeddedTokenRe.MatchString(want) {
		return want == got
	}
	return matchEmbeddedTokens(want, got)
}

var embeddedTokenRe = regexp.MustCompile(`<[^>]+>`)

// matchEmbeddedTokens compiles want into an anchored regex, replacing each
// embedded <token> with its pattern fragment and escaping the surrounding
// literal text, then matches got against it.
func matchEmbeddedTokens(want, got string) bool {
	var b strings.Builder
	b.WriteString("^")
	last := 0
	for _, loc := range embeddedTokenRe.FindAllStringIndex(want, -1) {
		b.WriteString(regexp.QuoteMeta(want[last:loc[0]]))
		b.WriteString(tokenFragment(want[loc[0]:loc[1]]))
		last = loc[1]
	}
	b.WriteString(regexp.QuoteMeta(want[last:]))
	b.WriteString("$")
	re, err := regexp.Compile(b.String())
	if err != nil {
		return want == got
	}
	return re.MatchString(got)
}

// tokenFragment returns the regex fragment a semantic token expands to within an
// embedded-token pattern.
func tokenFragment(token string) string {
	switch strings.ToLower(token) {
	case "<uuid>":
		return `[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`
	case "<datetime>":
		return `\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:\d{2})`
	case "<string>":
		return `.*`
	case "<number>":
		return `<number>`
	case "<present_string>":
		return `.+`
	default:
		// <present>, <any>, and unknown tokens: any non-empty run.
		return `.+`
	}
}

// matchTokenValue evaluates a semantic placeholder token against an actual value
// and returns whether it satisfied the assertion plus a human description.
func matchTokenValue(token string, actual interface{}) (bool, string) {
	switch strings.ToLower(token) {
	case "<uuid>":
		s, ok := actual.(string)
		return ok && uuidRe.MatchString(s), "<uuid>"
	case "<string>":
		_, ok := actual.(string)
		return ok, "<string>"
	case "<number>":
		_, ok := actual.(float64)
		return ok, "<number>"
	case "<datetime>":
		s, ok := actual.(string)
		if !ok {
			return false, "<datetime>"
		}
		_, err := time.Parse(time.RFC3339, s)
		return err == nil, "<datetime>"
	case "<present_string>":
		s, ok := actual.(string)
		return ok && s != "", "<present_string>"
	case "<present>", "<any>":
		return actual != nil, token
	default:
		// Unknown token: assert presence (non-null).
		return actual != nil, token
	}
}

func isToken(s string) bool {
	return strings.HasPrefix(s, "<") && strings.HasSuffix(s, ">") && len(s) >= 2
}

func bodyDiff(path, expected string, actual interface{}) report.AssertionDiff {
	return report.AssertionDiff{Kind: report.DiffBody, Path: path, Expected: expected, Actual: describe(actual)}
}

func describe(v interface{}) string {
	switch t := v.(type) {
	case nil:
		return "null"
	case string:
		return t
	case float64:
		return fmt.Sprintf("%v", t)
	case bool:
		return fmt.Sprintf("%v", t)
	default:
		b, _ := json.Marshal(v)
		return truncate(string(b))
	}
}

func joinPath(parent, key string) string {
	if parent == "" {
		return key
	}
	return parent + "." + key
}

func truncate(s string) string {
	const max = 200
	if len(s) > max {
		return s[:max] + "…"
	}
	return s
}
