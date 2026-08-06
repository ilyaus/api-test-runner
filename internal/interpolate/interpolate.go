// Package interpolate substitutes the two scenario token namespaces:
//
//   - <PLACEHOLDER> tokens in headers, resolved verbatim from the auth config
//     (FR-009/FR-010); and
//   - {VARIABLE} tokens in paths/payloads, resolved from captured runtime state
//     (FR-017).
package interpolate

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/ilyaus/api-test-runner/internal/auth"
)

var placeholderRe = regexp.MustCompile(`<([A-Za-z0-9_]+)>`)

// Placeholders returns the distinct <NAME> token names referenced in s.
func Placeholders(s string) []string {
	var names []string
	seen := map[string]bool{}
	for _, m := range placeholderRe.FindAllStringSubmatch(s, -1) {
		if !seen[m[1]] {
			seen[m[1]] = true
			names = append(names, m[1])
		}
	}
	return names
}

// MissingPlaceholders returns the placeholder names in headers that are not
// defined in cfg (FR-010). Names are returned sorted for deterministic errors.
func MissingPlaceholders(headers map[string]string, cfg auth.AuthConfig) []string {
	missing := map[string]bool{}
	for _, v := range headers {
		for _, name := range Placeholders(v) {
			if _, ok := cfg.Get(name); !ok {
				missing[name] = true
			}
		}
	}
	out := make([]string, 0, len(missing))
	for k := range missing {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// AuthHeaders returns a copy of headers with every <NAME> placeholder replaced
// by its literal value from cfg (verbatim). A referenced name absent from cfg is
// an error (FR-010); callers should validate up front to fail fast.
func AuthHeaders(headers map[string]string, cfg auth.AuthConfig) (map[string]string, error) {
	out := make(map[string]string, len(headers))
	for k, v := range headers {
		resolved, err := AuthValue(v, cfg)
		if err != nil {
			return nil, fmt.Errorf("header %q: %w", k, err)
		}
		out[k] = resolved
	}
	return out, nil
}

// AuthValue replaces every <NAME> token in v with cfg[NAME] verbatim.
func AuthValue(v string, cfg auth.AuthConfig) (string, error) {
	var missing string
	result := placeholderRe.ReplaceAllStringFunc(v, func(tok string) string {
		name := strings.Trim(tok, "<>")
		val, ok := cfg.Get(name)
		if !ok {
			if missing == "" {
				missing = name
			}
			return tok
		}
		return val
	})
	if missing != "" {
		return "", fmt.Errorf("undefined auth placeholder <%s>", missing)
	}
	return result, nil
}
