package templates

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetectNodeProject(t *testing.T) {
	dir := t.TempDir()
	writeMarker(t, dir, "package.json")

	got, err := Detect(dir)
	if err != nil {
		t.Fatalf("Detect returned error: %v", err)
	}
	if got != "node" {
		t.Fatalf("Detect returned %q, want %q", got, "node")
	}
}

func TestDetectBunWinsOverNode(t *testing.T) {
	dir := t.TempDir()
	writeMarker(t, dir, "package.json")
	writeMarker(t, dir, "bun.lockb")

	got, err := Detect(dir)
	if err != nil {
		t.Fatalf("Detect returned error: %v", err)
	}
	if got != "bun" {
		t.Fatalf("Detect returned %q, want %q", got, "bun")
	}
}

func TestDetectAmbiguousProject(t *testing.T) {
	dir := t.TempDir()
	writeMarker(t, dir, "go.mod")
	writeMarker(t, dir, "pyproject.toml")

	if _, err := Detect(dir); err == nil {
		t.Fatal("Detect returned nil error, want ambiguity error")
	}
}

func writeMarker(t *testing.T, dir string, name string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatalf("write marker %s: %v", name, err)
	}
}
