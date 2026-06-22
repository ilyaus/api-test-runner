package engine

import (
	"os"
	"path/filepath"
	"sort"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDiscoverSingleFile(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "GET-x.md")
	writeFile(t, p, "# x")
	got, err := discover(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != p {
		t.Fatalf("got %v", got)
	}
}

func TestDiscoverRecursiveAndFilter(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a.md"), "# a")
	writeFile(t, filepath.Join(dir, "sub", "b.md"), "# b")
	writeFile(t, filepath.Join(dir, "sub", "notes.txt"), "ignore")
	writeFile(t, filepath.Join(dir, "README"), "ignore")
	got, err := discover(dir)
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(got)
	if len(got) != 2 {
		t.Fatalf("want 2 md files, got %v", got)
	}
}

func TestDiscoverEmptyDir(t *testing.T) {
	dir := t.TempDir()
	got, err := discover(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("want 0, got %v", got)
	}
}

func TestDiscoverMissingPath(t *testing.T) {
	if _, err := discover(filepath.Join(t.TempDir(), "nope")); err == nil {
		t.Fatal("expected error for missing path")
	}
}
