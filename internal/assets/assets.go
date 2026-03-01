package assets

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// knownFile is checked to determine whether assets are present in a directory.
const knownFile = "stubs/claude.yaml"

// manifest is the full list of asset files to download from the remote repository.
var manifest = []string{
	"stubs/claude.yaml",
	"stubs/codex.yaml",
	"stubs/opencode.yaml",
	"dockerfiles/base/php.Dockerfile",
	"dockerfiles/base/python.Dockerfile",
	"dockerfiles/base/go.Dockerfile",
	"dockerfiles/base/node.Dockerfile",
	"dockerfiles/base/bun.Dockerfile",
	"dockerfiles/agent/claude.Dockerfile",
	"dockerfiles/agent/codex.Dockerfile",
	"dockerfiles/agent/opencode.Dockerfile",
}

// EnsureAssets checks whether local asset files (stubs and dockerfiles) are
// available. If they are not found in any of the search locations, the user is
// prompted to download them from the given base URL.
func EnsureAssets(baseURL string) error {
	if _, err := Directory(); err == nil {
		return nil
	}

	fmt.Println("No sandbox asset files found (stubs/ and dockerfiles/).")
	fmt.Print("Download default assets from GitHub? [Y/n] ")

	reader := bufio.NewReader(os.Stdin)
	answer, _ := reader.ReadString('\n')
	answer = strings.TrimSpace(strings.ToLower(answer))

	if answer != "" && answer != "y" && answer != "yes" {
		return fmt.Errorf("asset files are required — run this command from the repo directory or allow the download")
	}

	return download(baseURL)
}

// Directory returns the root directory containing asset files. It searches in
// order: current working directory, next to the executable, then the global
// config directory (~/.config/sandbox/).
func Directory() (string, error) {
	cwd, err := os.Getwd()
	if err == nil && hasAssets(cwd) {
		return cwd, nil
	}

	executablePath, err := os.Executable()
	if err == nil {
		executableDir := filepath.Dir(executablePath)
		if hasAssets(executableDir) {
			return executableDir, nil
		}
	}

	configDir, err := globalConfigDir()
	if err == nil && hasAssets(configDir) {
		return configDir, nil
	}

	return "", fmt.Errorf("asset files not found in any search location")
}

func hasAssets(root string) bool {
	_, err := os.Stat(filepath.Join(root, knownFile))
	return err == nil
}

func globalConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, ".config", "sandbox"), nil
}

func download(baseURL string) error {
	baseURL = strings.TrimRight(baseURL, "/")

	targetDir, err := globalConfigDir()
	if err != nil {
		return err
	}

	fmt.Printf("downloading assets to %s\n", targetDir)

	for _, path := range manifest {
		url := baseURL + "/" + path
		dest := filepath.Join(targetDir, path)

		if err := downloadFile(url, dest); err != nil {
			return fmt.Errorf("download %s: %w", path, err)
		}
		fmt.Printf("  fetched %s\n", path)
	}

	fmt.Println("done")
	return nil
}

func downloadFile(url, dest string) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return fmt.Errorf("create directory: %w", err)
	}

	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("fetch %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("fetch %s: HTTP %d", url, resp.StatusCode)
	}

	out, err := os.Create(dest)
	if err != nil {
		return fmt.Errorf("create %s: %w", dest, err)
	}
	defer out.Close()

	if _, err := io.Copy(out, resp.Body); err != nil {
		return fmt.Errorf("write %s: %w", dest, err)
	}

	return nil
}
