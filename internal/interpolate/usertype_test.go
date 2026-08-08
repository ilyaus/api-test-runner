package interpolate

import "testing"

func TestParseUserTypePlaceholder(t *testing.T) {
	t.Parallel()

	got, err := ParseUserTypePlaceholder("<USERTYPE|readwrite:TD00>")
	if err != nil {
		t.Fatalf("ParseUserTypePlaceholder error = %v", err)
	}
	if got.UserType != "readwrite:TD00" {
		t.Fatalf("user type = %q", got.UserType)
	}
}

func TestParseUserTypePlaceholderMalformed(t *testing.T) {
	t.Parallel()

	tests := []string{
		"<USERTYPE>",
		"<USERTYPE|>",
		"<USERTYPE|readwrite:TD00|extra>",
		"<USERTYPE|readwrite:TD00",
	}

	for _, token := range tests {
		t.Run(token, func(t *testing.T) {
			if _, err := UserTypePlaceholders(token); err == nil {
				t.Fatalf("expected parse error for %q", token)
			}
		})
	}
}

func TestReplaceUserTypePlaceholdersPreservesSurroundingText(t *testing.T) {
	t.Parallel()

	value := "Bearer <USERTYPE|readwrite:TD00>"
	got, err := ReplaceUserTypePlaceholders(value, func(p UserTypePlaceholder) (string, error) {
		if p.UserType != "readwrite:TD00" {
			t.Fatalf("user type = %q", p.UserType)
		}
		return "token-123", nil
	})
	if err != nil {
		t.Fatalf("ReplaceUserTypePlaceholders error = %v", err)
	}
	if got != "Bearer token-123" {
		t.Fatalf("got %q", got)
	}
}
