package interpolate

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

const (
	arrayObjectsPrefix = "<array_of_"
	arrayObjectsSuffix = "_objects>"
	stringCharsPrefix  = "<string_of_"
	stringCharsSuffix  = "_characters>"
)

var angleTokenRe = regexp.MustCompile(`<[^<>\s]+>`)

// ArrayObjectsSpec is the parsed form of <array_of_N_SchemaName_objects>.
type ArrayObjectsSpec struct {
	Count      int
	SchemaName string
}

// StringCharsSpec is the parsed form of <string_of_N_characters>.
type StringCharsSpec struct {
	Count int
}

// AngleTokens returns distinct <...> tokens in first-seen order.
func AngleTokens(s string) []string {
	seen := map[string]bool{}
	out := make([]string, 0)
	for _, tok := range angleTokenRe.FindAllString(s, -1) {
		if seen[tok] {
			continue
		}
		seen[tok] = true
		out = append(out, tok)
	}
	return out
}

// ParseStringOfCharactersPlaceholder parses placeholders in the form
// <string_of_N_characters>.
func ParseStringOfCharactersPlaceholder(token string) (StringCharsSpec, error) {
	if !strings.HasPrefix(token, stringCharsPrefix) || !strings.HasSuffix(token, stringCharsSuffix) {
		return StringCharsSpec{}, fmt.Errorf("not a string-of-characters placeholder: %q", token)
	}

	nStr := strings.TrimSuffix(strings.TrimPrefix(token, stringCharsPrefix), stringCharsSuffix)
	if nStr == "" {
		return StringCharsSpec{}, fmt.Errorf("invalid placeholder %q: invalid N %q", token, nStr)
	}

	n, err := strconv.Atoi(nStr)
	if err != nil || n < 0 {
		return StringCharsSpec{}, fmt.Errorf("invalid placeholder %q: invalid N %q", token, nStr)
	}

	return StringCharsSpec{Count: n}, nil
}

// ParseArrayObjectsPlaceholder parses placeholders in the form
// <array_of_N_SchemaName_objects>.
func ParseArrayObjectsPlaceholder(token string) (ArrayObjectsSpec, error) {
	if !strings.HasPrefix(token, arrayObjectsPrefix) || !strings.HasSuffix(token, arrayObjectsSuffix) {
		return ArrayObjectsSpec{}, fmt.Errorf("not an array objects placeholder: %q", token)
	}

	inner := strings.TrimSuffix(strings.TrimPrefix(token, arrayObjectsPrefix), arrayObjectsSuffix)
	sep := strings.Index(inner, "_")
	if sep <= 0 {
		return ArrayObjectsSpec{}, fmt.Errorf("invalid placeholder %q: expected <array_of_N_SchemaName_objects>", token)
	}

	nStr := inner[:sep]
	schemaName := inner[sep+1:]
	if schemaName == "" {
		return ArrayObjectsSpec{}, fmt.Errorf("invalid placeholder %q: schema name is empty", token)
	}

	n, err := strconv.Atoi(nStr)
	if err != nil || n < 0 {
		return ArrayObjectsSpec{}, fmt.Errorf("invalid placeholder %q: invalid N %q", token, nStr)
	}

	return ArrayObjectsSpec{Count: n, SchemaName: schemaName}, nil
}

// ApplyRequestSubstitutions replaces supported request-substitution placeholders
// in s. Currently, <string_of_N_characters> is materialized as exactly N
// repeated "a" characters.
func ApplyRequestSubstitutions(s string) string {
	out := s
	for _, tok := range AngleTokens(s) {
		spec, err := ParseStringOfCharactersPlaceholder(tok)
		if err != nil {
			continue
		}
		out = strings.ReplaceAll(out, tok, strings.Repeat("a", spec.Count))
	}
	return out
}
