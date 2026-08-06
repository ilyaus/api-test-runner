package engine

import (
	"path/filepath"
	"testing"
)

func TestResolveScenariosPathAbsolute(t *testing.T) {
	dir := t.TempDir()

	got, err := resolveScenariosPath(dir)
	if err != nil {
		t.Fatalf("resolveScenariosPath error: %v", err)
	}
	if got != dir {
		t.Fatalf("got %q, want %q", got, dir)
	}
}

func TestResolveScenariosPathRelative(t *testing.T) {
	dir := t.TempDir()
	rel := filepath.Join(".", filepath.Base(dir))

	cwd, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(cwd, filepath.Base(dir))

	got, err := resolveScenariosPath(rel)
	if err != nil {
		t.Fatalf("resolveScenariosPath error: %v", err)
	}
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestResolveScenariosPathEmpty(t *testing.T) {
	if _, err := resolveScenariosPath(""); err == nil {
		t.Fatal("expected error for empty path")
	}
}
