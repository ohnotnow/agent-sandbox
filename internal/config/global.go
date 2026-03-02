package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Global struct {
	DefaultAgent   string
	DefaultType    string
	GithubToken    string
	GithubTokenEnv string
}

// GlobalPath returns ~/.config/sandbox/config.yaml
func GlobalPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("determine home directory: %w", err)
	}
	return filepath.Join(home, ".config", "sandbox", "config.yaml"), nil
}

// LoadGlobal reads the global config file. Returns zero-value Global{} if
// the file does not exist (no error — keeps it optional).
func LoadGlobal() (Global, error) {
	path, err := GlobalPath()
	if err != nil {
		return Global{}, err
	}

	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Global{}, nil
		}
		return Global{}, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	var cfg Global
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := splitKeyValue(line)
		if !ok {
			return Global{}, fmt.Errorf("%s: invalid line %q", path, line)
		}

		switch key {
		case "default_agent":
			cfg.DefaultAgent = value
		case "default_type":
			cfg.DefaultType = value
		case "github_token":
			cfg.GithubToken = value
		case "github_token_env":
			cfg.GithubTokenEnv = value
		default:
			return Global{}, fmt.Errorf("%s: unknown key %q", path, key)
		}
	}
	if err := scanner.Err(); err != nil {
		return Global{}, fmt.Errorf("read %s: %w", path, err)
	}

	return cfg, nil
}

// ResolveGithubToken checks os.Getenv(g.GithubTokenEnv) first, falls back
// to g.GithubToken. Returns "" if neither is set.
func (g Global) ResolveGithubToken() string {
	if g.GithubTokenEnv != "" {
		if v := os.Getenv(g.GithubTokenEnv); v != "" {
			return v
		}
	}
	return g.GithubToken
}
