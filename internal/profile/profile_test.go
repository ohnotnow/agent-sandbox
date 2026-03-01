package profile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExpandHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	got, err := ExpandHome("~/.codex")
	if err != nil {
		t.Fatalf("ExpandHome returned error: %v", err)
	}

	want := filepath.Join(home, ".codex")
	if got != want {
		t.Fatalf("ExpandHome returned %q, want %q", got, want)
	}
}

func TestContainerPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	hostPath := filepath.Join(home, ".codex")
	if err := os.MkdirAll(hostPath, 0o755); err != nil {
		t.Fatalf("create test config directory: %v", err)
	}

	got, err := ContainerPath(hostPath)
	if err != nil {
		t.Fatalf("ContainerPath returned error: %v", err)
	}

	if got != "/home/dev/.codex" {
		t.Fatalf("ContainerPath returned %q, want %q", got, "/home/dev/.codex")
	}
}

func TestLoadFallsBackToBuiltInProfile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	got, err := Load("codex")
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if !got.BuiltIn {
		t.Fatal("Load returned a non-built-in profile, want built-in fallback")
	}
	if got.Name != "codex" {
		t.Fatalf("Load returned name %q, want %q", got.Name, "codex")
	}
	if got.GlobalConfig != "~/.codex" {
		t.Fatalf("Load returned global config %q, want %q", got.GlobalConfig, "~/.codex")
	}
	if len(got.Command) != 1 || got.Command[0] != "codex" {
		t.Fatalf("Load returned command %v, want [codex]", got.Command)
	}
}
