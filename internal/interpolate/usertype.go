package interpolate

import (
	"fmt"
	"regexp"
	"strings"
)

var userTypePlaceholderRe = regexp.MustCompile(`<USERTYPE[^<>]*>`)

// UserTypePlaceholder captures one parsed <USERTYPE|value> token.
type UserTypePlaceholder struct {
	Raw      string
	UserType string
}

// ParseUserTypePlaceholder parses and validates one user-type placeholder token.
func ParseUserTypePlaceholder(token string) (UserTypePlaceholder, error) {
	if !strings.HasPrefix(token, "<USERTYPE|") || !strings.HasSuffix(token, ">") {
		return UserTypePlaceholder{}, fmt.Errorf("malformed user type placeholder %q", token)
	}

	userType := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(token, "<USERTYPE|"), ">"))
	if userType == "" {
		return UserTypePlaceholder{}, fmt.Errorf("user type placeholder %q has empty value", token)
	}
	if strings.Contains(userType, "|") {
		return UserTypePlaceholder{}, fmt.Errorf("malformed user type placeholder %q", token)
	}
	return UserTypePlaceholder{Raw: token, UserType: userType}, nil
}

// UserTypePlaceholders extracts parsed user-type placeholders from a value.
func UserTypePlaceholders(value string) ([]UserTypePlaceholder, error) {
	tokens := userTypePlaceholderRe.FindAllString(value, -1)
	out := make([]UserTypePlaceholder, 0, len(tokens))
	for _, tok := range tokens {
		placeholder, err := ParseUserTypePlaceholder(tok)
		if err != nil {
			return nil, err
		}
		out = append(out, placeholder)
	}
	if strings.Contains(userTypePlaceholderRe.ReplaceAllString(value, ""), "<USERTYPE") {
		return nil, fmt.Errorf("malformed user type placeholder in %q", value)
	}
	return out, nil
}

// ReplaceUserTypePlaceholders resolves and replaces all <USERTYPE|value> tokens.
func ReplaceUserTypePlaceholders(
	value string,
	resolve func(UserTypePlaceholder) (string, error),
) (string, error) {
	if _, err := UserTypePlaceholders(value); err != nil {
		return "", err
	}
	matches := userTypePlaceholderRe.FindAllStringIndex(value, -1)
	if len(matches) == 0 {
		return value, nil
	}

	var b strings.Builder
	last := 0
	for _, match := range matches {
		start, end := match[0], match[1]
		b.WriteString(value[last:start])
		token := value[start:end]
		placeholder, err := ParseUserTypePlaceholder(token)
		if err != nil {
			return "", err
		}
		resolved, err := resolve(placeholder)
		if err != nil {
			return "", fmt.Errorf("user type placeholder %q: %w", token, err)
		}
		b.WriteString(resolved)
		last = end
	}
	b.WriteString(value[last:])
	return b.String(), nil
}
