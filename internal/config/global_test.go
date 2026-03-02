package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeGlobalConfig(t *testing.T, home, content string) {
	t.Helper()
	dir := filepath.Join(home, ".config", "sandbox")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("create config dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(content), 0o644); err != nil {
		t.Fatalf("write config file: %v", err)
	}
}

func TestLoadGlobal_MissingFile(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	got, err := LoadGlobal()
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if got != (Global{}) {
		t.Fatalf("expected zero-value Global, got: %+v", got)
	}
}

func TestLoadGlobal_RoundTrip(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	content := `default_agent: codex
default_type: node
github_token: ghp_abc123
github_token_env: GH_TOKEN
`
	writeGlobalConfig(t, home, content)

	got, err := LoadGlobal()
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	want := Global{
		DefaultAgent:   "codex",
		DefaultType:    "node",
		GithubToken:    "ghp_abc123",
		GithubTokenEnv: "GH_TOKEN",
	}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestLoadGlobal_PartialFields(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	writeGlobalConfig(t, home, "default_agent: claude\n")

	got, err := LoadGlobal()
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if got.DefaultAgent != "claude" {
		t.Fatalf("DefaultAgent = %q, want %q", got.DefaultAgent, "claude")
	}
	if got.DefaultType != "" {
		t.Fatalf("DefaultType = %q, want empty", got.DefaultType)
	}
	if got.GithubToken != "" {
		t.Fatalf("GithubToken = %q, want empty", got.GithubToken)
	}
	if got.GithubTokenEnv != "" {
		t.Fatalf("GithubTokenEnv = %q, want empty", got.GithubTokenEnv)
	}
}

func TestLoadGlobal_UnknownKey(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	writeGlobalConfig(t, home, "foo: bar\n")

	_, err := LoadGlobal()
	if err == nil {
		t.Fatal("expected error for unknown key, got nil")
	}
	if !strings.Contains(err.Error(), "foo") {
		t.Fatalf("error should mention unknown key 'foo', got: %v", err)
	}
}

func TestResolveGithubToken_EnvWins(t *testing.T) {
	t.Setenv("TEST_GH_TOKEN", "env-value")

	g := Global{
		GithubTokenEnv: "TEST_GH_TOKEN",
		GithubToken:    "direct-value",
	}

	got := g.ResolveGithubToken()
	if got != "env-value" {
		t.Fatalf("got %q, want %q", got, "env-value")
	}
}

func TestResolveGithubToken_FallbackToDirect(t *testing.T) {
	g := Global{
		GithubTokenEnv: "",
		GithubToken:    "direct-value",
	}

	got := g.ResolveGithubToken()
	if got != "direct-value" {
		t.Fatalf("got %q, want %q", got, "direct-value")
	}
}

func TestResolveGithubToken_NeitherSet(t *testing.T) {
	g := Global{}

	got := g.ResolveGithubToken()
	if got != "" {
		t.Fatalf("got %q, want empty string", got)
	}
}
