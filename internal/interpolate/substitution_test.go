package interpolate

import (
	"reflect"
	"strings"
	"testing"
)

func TestAngleTokensDistinctInOrder(t *testing.T) {
	t.Parallel()

	input := `{"a":"<string_of_2_characters>","b":"<array_of_1_X_objects>","c":"<string_of_2_characters>"}`
	got := AngleTokens(input)
	want := []string{"<string_of_2_characters>", "<array_of_1_X_objects>"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("AngleTokens = %v, want %v", got, want)
	}
}

func TestParseStringOfCharactersPlaceholder(t *testing.T) {
	t.Parallel()

	got, err := ParseStringOfCharactersPlaceholder("<string_of_100_characters>")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Count != 100 {
		t.Fatalf("Count = %d, want 100", got.Count)
	}
}

func TestParseStringOfCharactersPlaceholderInvalid(t *testing.T) {
	t.Parallel()

	bad := []string{
		"<string_of__characters>",
		"<string_of_-1_characters>",
		"<string_of_10_character>",
		"<string_of_x_characters>",
	}
	for _, tok := range bad {
		tok := tok
		t.Run(tok, func(t *testing.T) {
			t.Parallel()
			if _, err := ParseStringOfCharactersPlaceholder(tok); err == nil {
				t.Fatalf("expected error for %q", tok)
			}
		})
	}
}

func TestParseArrayObjectsPlaceholderValid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		token      string
		wantCount  int
		wantSchema string
	}{
		{
			name:       "standard token",
			token:      "<array_of_101_CreateNoteRequest_objects>",
			wantCount:  101,
			wantSchema: "CreateNoteRequest",
		},
		{
			name:       "count zero",
			token:      "<array_of_0_AnySchema_objects>",
			wantCount:  0,
			wantSchema: "AnySchema",
		},
		{
			name:       "schema preserves case and underscores",
			token:      "<array_of_12_Create_Note_Request_V2_objects>",
			wantCount:  12,
			wantSchema: "Create_Note_Request_V2",
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := ParseArrayObjectsPlaceholder(tc.token)
			if err != nil {
				t.Fatalf("ParseArrayObjectsPlaceholder(%q) error = %v", tc.token, err)
			}
			if got.Count != tc.wantCount {
				t.Fatalf("Count = %d, want %d", got.Count, tc.wantCount)
			}
			if got.SchemaName != tc.wantSchema {
				t.Fatalf("SchemaName = %q, want %q", got.SchemaName, tc.wantSchema)
			}
		})
	}
}

func TestParseArrayObjectsPlaceholderInvalid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		token string
	}{
		{name: "missing angle brackets", token: "array_of_2_CreateNoteRequest_objects"},
		{name: "missing N", token: "<array_of__CreateNoteRequest_objects>"},
		{name: "invalid N", token: "<array_of_1O1_CreateNoteRequest_objects>"},
		{name: "negative N", token: "<array_of_-1_CreateNoteRequest_objects>"},
		{name: "missing schema", token: "<array_of_2__objects>"},
		{name: "wrong suffix", token: "<array_of_2_CreateNoteRequest_object>"},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if _, err := ParseArrayObjectsPlaceholder(tc.token); err == nil {
				t.Fatalf("ParseArrayObjectsPlaceholder(%q) expected error", tc.token)
			}
		})
	}
}

func TestApplyRequestSubstitutionsStringOfNCharacters(t *testing.T) {
	t.Parallel()

	in := `{"seed":"<string_of_8_characters>","note":"<array_of_2_CreateNoteRequest_objects>"}`
	out := ApplyRequestSubstitutions(in)

	if !strings.Contains(out, `"seed":"aaaaaaaa"`) {
		t.Fatalf("seed placeholder not substituted as expected: %s", out)
	}
	if !strings.Contains(out, `<array_of_2_CreateNoteRequest_objects>`) {
		t.Fatalf("array placeholder should remain unchanged for now: %s", out)
	}
}

func TestApplyRequestSubstitutionsLargeStringPlaceholder(t *testing.T) {
	t.Parallel()

	const n = 10001
	const tok = "<string_of_10001_characters>"
	out := ApplyRequestSubstitutions(tok)
	if len(out) != n {
		t.Fatalf("substituted length = %d, want %d", len(out), n)
	}
	if out != strings.Repeat("a", n) {
		t.Fatalf("unexpected substitution output")
	}
}
