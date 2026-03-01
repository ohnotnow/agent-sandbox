package templates

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Template struct {
	Name string
}

var supported = map[string]Template{
	"php": {
		Name: "php",
	},
	"python": {
		Name: "python",
	},
	"go": {
		Name: "go",
	},
	"node": {
		Name: "node",
	},
	"bun": {
		Name: "bun",
	},
}

func Validate(name string) error {
	if _, ok := supported[name]; !ok {
		return fmt.Errorf("unsupported project type %q", name)
	}
	return nil
}

func Get(name string) (Template, bool) {
	t, ok := supported[name]
	return t, ok
}

func Detect(projectDir string) (string, error) {
	type detection struct {
		name    string
		markers []string
	}

	checks := []detection{
		{name: "php", markers: []string{"composer.json", "artisan"}},
		{name: "python", markers: []string{"pyproject.toml", "requirements.txt", ".python-version"}},
		{name: "go", markers: []string{"go.mod"}},
		{name: "bun", markers: []string{"bun.lock", "bun.lockb", "bunfig.toml"}},
		{name: "node", markers: []string{"package.json"}},
	}

	var matches []string
	for _, check := range checks {
		if hasAnyMarker(projectDir, check.markers) {
			matches = append(matches, check.name)
		}
	}

	// If Bun markers are present, the project is very likely Bun even though package.json may also exist.
	if contains(matches, "bun") && contains(matches, "node") {
		matches = remove(matches, "node")
	}

	switch len(matches) {
	case 0:
		return "", fmt.Errorf("could not detect project type; pass --type explicitly")
	case 1:
		return matches[0], nil
	default:
		return "", fmt.Errorf("detected multiple possible project types (%s); pass --type explicitly", strings.Join(matches, ", "))
	}
}

func hasAnyMarker(projectDir string, markers []string) bool {
	for _, marker := range markers {
		if _, err := os.Stat(filepath.Join(projectDir, marker)); err == nil {
			return true
		}
	}
	return false
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func remove(values []string, target string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		if value != target {
			out = append(out, value)
		}
	}
	return out
}
