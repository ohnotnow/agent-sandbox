package config

import (
	"path/filepath"
	"testing"
)

func TestWriteAndLoadProject(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, FileName)

	want := Project{
		Name:  "demo",
		Type:  "node",
		Agent: "codex",
	}

	if err := Write(path, want); err != nil {
		t.Fatalf("Write returned error: %v", err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if got != want {
		t.Fatalf("Load returned %+v, want %+v", got, want)
	}
}
