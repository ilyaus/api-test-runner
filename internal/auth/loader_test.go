package auth

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadFlatMap(t *testing.T) {
	cfg, err := Load([]byte(`{"ENTITLEMENTS_USER_1":"notes:read","valid_oauth2_token":"abc"}`))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Len() != 2 {
		t.Fatalf("len = %d", cfg.Len())
	}
	if v, ok := cfg.Get("ENTITLEMENTS_USER_1"); !ok || v != "notes:read" {
		t.Errorf("get = %q ok=%v", v, ok)
	}
	if _, ok := cfg.Get("nope"); ok {
		t.Errorf("expected missing key absent")
	}
}

func TestLoadEmptyErrors(t *testing.T) {
	if _, err := Load([]byte(`{}`)); err == nil {
		t.Fatal("expected error for empty config")
	}
}

func TestLoadInvalidJSONErrors(t *testing.T) {
	if _, err := Load([]byte(`{"a": 1}`)); err == nil {
		t.Fatal("expected error for non-string value")
	}
	if _, err := Load([]byte(`not json`)); err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestLoadFile(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "auth.json")
	if err := os.WriteFile(p, []byte(`{"k":"v"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if v, _ := cfg.Get("k"); v != "v" {
		t.Errorf("get = %q", v)
	}
	if _, err := LoadFile(filepath.Join(dir, "missing.json")); err == nil {
		t.Fatal("expected error for missing file")
	}
}
