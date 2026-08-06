package interpolate

import (
	"reflect"
	"testing"
)

func TestVariables(t *testing.T) {
	got := Variables("/notes/{CREATED_NOTE_ID_1}/replies/{REPLY_ID}?x={CREATED_NOTE_ID_1}")
	want := []string{"CREATED_NOTE_ID_1", "REPLY_ID"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Variables = %v, want %v", got, want)
	}
}

func TestVarsSubstitutes(t *testing.T) {
	state := map[string]string{"CREATED_NOTE_ID_1": "abc-123"}
	get := func(n string) (string, bool) { v, ok := state[n]; return v, ok }

	out, missing := Vars("/notes/{CREATED_NOTE_ID_1}", get)
	if out != "/notes/abc-123" {
		t.Fatalf("out = %q", out)
	}
	if len(missing) != 0 {
		t.Fatalf("missing = %v", missing)
	}
}

func TestVarsReportsMissing(t *testing.T) {
	get := func(n string) (string, bool) { return "", false }

	out, missing := Vars("/notes/{CREATED_NOTE_ID_1}/{OTHER}", get)
	if out != "/notes/{CREATED_NOTE_ID_1}/{OTHER}" {
		t.Fatalf("unresolved tokens should remain intact, got %q", out)
	}
	want := []string{"CREATED_NOTE_ID_1", "OTHER"}
	if !reflect.DeepEqual(missing, want) {
		t.Fatalf("missing = %v, want %v", missing, want)
	}
}
