package parser

import (
	"os"
	"path/filepath"
	"testing"
)

func validateFixture(t *testing.T, name string) []ParseError {
	t.Helper()
	path := filepath.Join("..", "..", "tests", "testdata", "invalid", name)
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	return Validate(path, src)
}

func hasRule(errs []ParseError, rule string) bool {
	for _, e := range errs {
		if e.Rule == rule {
			return true
		}
	}
	return false
}

func TestValidateMissingH1(t *testing.T) {
	errs := validateFixture(t, "missing-h1.md")
	if !hasRule(errs, "missing-h1") {
		t.Fatalf("expected missing-h1 error, got %+v", errs)
	}
}

func TestValidateBadNumbering(t *testing.T) {
	errs := validateFixture(t, "bad-numbering.md")
	if !hasRule(errs, "scenario-numbering") {
		t.Fatalf("expected scenario-numbering error, got %+v", errs)
	}
}

func TestValidateMissingLabel(t *testing.T) {
	errs := validateFixture(t, "missing-label.md")
	if !hasRule(errs, "missing-label") {
		t.Fatalf("expected missing-label error, got %+v", errs)
	}
	// The diagnostic must locate the offending scenario section.
	var located bool
	for _, e := range errs {
		if e.Rule == "missing-label" && e.Section == "Scenario 1" {
			located = true
		}
	}
	if !located {
		t.Fatalf("missing-label error must name the scenario section, got %+v", errs)
	}
}

func TestValidateInvalidJSON(t *testing.T) {
	errs := validateFixture(t, "invalid-json-headers.md")
	if !hasRule(errs, "invalid-json") {
		t.Fatalf("expected invalid-json error, got %+v", errs)
	}
}

func TestValidateConformantFilePasses(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("..", "..", "tests", "testdata", "valid", "POST-widgets.md"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	if errs := Validate("POST-widgets.md", src); len(errs) != 0 {
		t.Fatalf("conformant file should pass strict validation, got %+v", errs)
	}
}
