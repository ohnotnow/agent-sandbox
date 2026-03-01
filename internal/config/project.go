package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const FileName = "sandbox.yaml"

type Project struct {
	Name  string
	Type  string
	Agent string
}

func DefaultPath() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("determine current directory: %w", err)
	}
	return filepath.Join(cwd, FileName), nil
}

func Load(path string) (Project, error) {
	f, err := os.Open(path)
	if err != nil {
		return Project{}, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	var cfg Project
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := splitKeyValue(line)
		if !ok {
			return Project{}, fmt.Errorf("%s: invalid line %q", path, line)
		}

		switch key {
		case "name":
			cfg.Name = value
		case "type":
			cfg.Type = value
		case "agent":
			cfg.Agent = value
		default:
			return Project{}, fmt.Errorf("%s: unknown key %q", path, key)
		}
	}
	if err := scanner.Err(); err != nil {
		return Project{}, fmt.Errorf("read %s: %w", path, err)
	}

	if strings.TrimSpace(cfg.Name) == "" {
		return Project{}, fmt.Errorf("%s: missing required key %q", path, "name")
	}
	if strings.TrimSpace(cfg.Type) == "" {
		return Project{}, fmt.Errorf("%s: missing required key %q", path, "type")
	}
	if strings.TrimSpace(cfg.Agent) == "" {
		return Project{}, fmt.Errorf("%s: missing required key %q", path, "agent")
	}

	return cfg, nil
}

func Write(path string, cfg Project) error {
	var b strings.Builder
	fmt.Fprintf(&b, "name: %s\n", cfg.Name)
	fmt.Fprintf(&b, "type: %s\n", cfg.Type)
	fmt.Fprintf(&b, "agent: %s\n", cfg.Agent)

	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

func splitKeyValue(line string) (key string, value string, ok bool) {
	before, after, found := strings.Cut(line, ":")
	if !found {
		return "", "", false
	}
	key = strings.TrimSpace(before)
	value = strings.TrimSpace(after)
	if key == "" || value == "" {
		return "", "", false
	}
	return key, trimQuotes(value), true
}

func trimQuotes(value string) string {
	value = strings.TrimSpace(value)
	if len(value) >= 2 {
		if (value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'') {
			return value[1 : len(value)-1]
		}
	}
	return value
}
