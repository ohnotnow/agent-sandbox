package profile

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Profile struct {
	Name         string
	Command      []string
	GlobalConfig string
	BuiltIn      bool
}

func Load(name string) (Profile, error) {
	path, err := pathFor(name)
	if err != nil {
		return Profile{}, err
	}

	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			if builtIn, ok := builtInProfile(name); ok {
				return builtIn, nil
			}
			return Profile{}, fmt.Errorf("agent profile %q not found at %s", name, path)
		}
		return Profile{}, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	var prof Profile
	scanner := bufio.NewScanner(f)
	inCommand := false

	for scanner.Scan() {
		rawLine := scanner.Text()
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		if inCommand {
			if strings.HasPrefix(line, "- ") {
				prof.Command = append(prof.Command, trimQuotes(strings.TrimSpace(strings.TrimPrefix(line, "- "))))
				continue
			}
			inCommand = false
		}

		key, value, ok := splitKeyValue(line)
		if !ok {
			return Profile{}, fmt.Errorf("%s: invalid line %q", path, rawLine)
		}

		switch key {
		case "name":
			prof.Name = value
		case "global-config":
			prof.GlobalConfig = value
		case "command":
			if value != "" {
				return Profile{}, fmt.Errorf("%s: command must be a YAML list", path)
			}
			inCommand = true
		default:
			return Profile{}, fmt.Errorf("%s: unknown key %q", path, key)
		}
	}
	if err := scanner.Err(); err != nil {
		return Profile{}, fmt.Errorf("read %s: %w", path, err)
	}

	if strings.TrimSpace(prof.Name) == "" {
		return Profile{}, fmt.Errorf("%s: missing required key %q", path, "name")
	}
	if strings.TrimSpace(prof.GlobalConfig) == "" {
		return Profile{}, fmt.Errorf("%s: missing required key %q", path, "global-config")
	}
	if len(prof.Command) == 0 {
		return Profile{}, fmt.Errorf("%s: missing required command entries", path)
	}

	return prof, nil
}

func builtInProfile(name string) (Profile, bool) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "codex":
		return Profile{
			Name:         "codex",
			Command:      []string{"codex"},
			GlobalConfig: "~/.codex",
			BuiltIn:      true,
		}, true
	case "claude":
		return Profile{
			Name:         "claude",
			Command:      []string{"claude"},
			GlobalConfig: "~/.claude",
			BuiltIn:      true,
		}, true
	case "opencode":
		return Profile{
			Name:         "opencode",
			Command:      []string{"opencode"},
			GlobalConfig: "~/.opencode",
			BuiltIn:      true,
		}, true
	default:
		return Profile{}, false
	}
}

func DefaultNames() []string {
	return []string{"codex", "claude", "opencode"}
}

func ExpandHome(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", fmt.Errorf("path cannot be empty")
	}
	if path == "~" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("resolve home directory: %w", err)
		}
		return home, nil
	}
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("resolve home directory: %w", err)
		}
		return filepath.Join(home, strings.TrimPrefix(path, "~/")), nil
	}
	return path, nil
}

func ContainerPath(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", fmt.Errorf("path cannot be empty")
	}

	if path == "~" {
		return "/home/dev", nil
	}
	if strings.HasPrefix(path, "~/") {
		return filepath.Join("/home/dev", strings.TrimPrefix(path, "~/")), nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	if path == home {
		return "/home/dev", nil
	}
	if strings.HasPrefix(path, home+string(filepath.Separator)) {
		rel, err := filepath.Rel(home, path)
		if err != nil {
			return "", fmt.Errorf("derive container path: %w", err)
		}
		return filepath.Join("/home/dev", rel), nil
	}

	return filepath.Join("/home/dev", filepath.Base(path)), nil
}

func pathFor(name string) (string, error) {
	dir, err := Directory()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, name+".yaml"), nil
}

func Directory() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, ".config", "sandbox", "profiles"), nil
}

func splitKeyValue(line string) (key string, value string, ok bool) {
	before, after, found := strings.Cut(line, ":")
	if !found {
		return "", "", false
	}
	key = strings.TrimSpace(before)
	value = strings.TrimSpace(after)
	if key == "" {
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
