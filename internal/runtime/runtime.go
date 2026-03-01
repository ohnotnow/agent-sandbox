package runtime

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/billy/php-sandbox/internal/templates"
)

const workspaceDir = "/workspace"

type Plan struct {
	ProjectName           string
	ProjectType           string
	ProjectDir            string
	AgentName             string
	AgentGlobalConfig     string
	ContainerGlobalConfig string
	Command               []string
	Template              templates.Template
	ForceRebuild          bool
}

func Run(plan Plan) error {
	if _, err := exec.LookPath("docker"); err != nil {
		return fmt.Errorf("docker is not installed or not on PATH")
	}

	fmt.Println("launch plan resolved")
	fmt.Printf("project: %s\n", plan.ProjectName)
	fmt.Printf("type: %s\n", plan.ProjectType)
	fmt.Printf("image-tag: %s\n", imageTag(plan))
	fmt.Printf("project-dir: %s\n", plan.ProjectDir)
	fmt.Printf("agent: %s\n", plan.AgentName)
	fmt.Printf("agent-global-config: %s\n", plan.AgentGlobalConfig)
	fmt.Printf("container-global-config: %s\n", plan.ContainerGlobalConfig)
	fmt.Printf("command: %s\n", strings.Join(plan.Command, " "))

	if err := ensureImage(plan); err != nil {
		return err
	}
	if err := runContainer(plan); err != nil {
		return err
	}
	return nil
}

func ensureImage(plan Plan) error {
	if !plan.ForceRebuild {
		cmd := exec.Command("docker", "image", "inspect", imageTag(plan))
		if err := cmd.Run(); err == nil {
			return nil
		}
	}

	buildDir, err := os.MkdirTemp("", "sandbox-build-*")
	if err != nil {
		return fmt.Errorf("create build directory: %w", err)
	}
	defer os.RemoveAll(buildDir)

	dockerfile, err := buildDockerfile(plan)
	if err != nil {
		return err
	}

	dockerfilePath := filepath.Join(buildDir, "Dockerfile")
	if err := os.WriteFile(dockerfilePath, []byte(dockerfile), 0o644); err != nil {
		return fmt.Errorf("write Dockerfile: %w", err)
	}

	fmt.Printf("building image %s\n", imageTag(plan))
	cmd := exec.Command("docker", "build", "-t", imageTag(plan), buildDir)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("docker build failed: %w", err)
	}
	return nil
}

func buildDockerfile(plan Plan) (string, error) {
	assetsDir, err := assetDirectory()
	if err != nil {
		return "", err
	}

	basePath := filepath.Join(assetsDir, "dockerfiles", "base", strings.ToLower(strings.TrimSpace(plan.ProjectType))+".Dockerfile")
	agentPath := filepath.Join(assetsDir, "dockerfiles", "agent", strings.ToLower(strings.TrimSpace(plan.AgentName))+".Dockerfile")

	baseContent, err := os.ReadFile(basePath)
	if err != nil {
		return "", fmt.Errorf("read base Dockerfile %s: %w", basePath, err)
	}
	agentContent, err := os.ReadFile(agentPath)
	if err != nil {
		return "", fmt.Errorf("read agent Dockerfile %s: %w", agentPath, err)
	}

	return string(baseContent) + "\n\n" + string(agentContent) + "\n", nil
}

func runContainer(plan Plan) error {
	tempHome, err := os.MkdirTemp("", "sandbox-home-*")
	if err != nil {
		return fmt.Errorf("create temporary home directory: %w", err)
	}
	defer os.RemoveAll(tempHome)

	uid := strconv.Itoa(os.Getuid())
	gid := strconv.Itoa(os.Getgid())

	args := []string{
		"run",
		"--rm",
		"--user", uid + ":" + gid,
		"-e", "HOME=/home/dev",
		"-e", "USER=dev",
		"-e", "SANDBOX_PROJECT_NAME=" + plan.ProjectName,
		"-e", "SANDBOX_PROJECT_TYPE=" + plan.ProjectType,
		"-w", workspaceDir,
		"-v", tempHome + ":/home/dev",
		"-v", plan.ProjectDir + ":" + workspaceDir,
		"-v", plan.AgentGlobalConfig + ":" + plan.ContainerGlobalConfig,
	}
	args = append(args, interactiveFlags()...)
	args = append(args, imageTag(plan))
	args = append(args, plan.Command...)

	cmd := exec.Command("docker", args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("docker run failed: %w", err)
	}
	return nil
}

func interactiveFlags() []string {
	var flags []string
	if isCharDevice(os.Stdin) {
		flags = append(flags, "-i")
	}
	if isCharDevice(os.Stdout) {
		flags = append(flags, "-t")
	}
	return flags
}

func isCharDevice(file *os.File) bool {
	info, err := file.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

func imageTag(plan Plan) string {
	return "sandbox/" + sanitize(plan.ProjectName) + ":" + sanitize(plan.ProjectType) + "-" + sanitize(plan.AgentName)
}

func sanitize(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	var b strings.Builder
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(r)
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '.', r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteRune('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "project"
	}
	return out
}

func assetDirectory() (string, error) {
	executablePath, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("determine executable path: %w", err)
	}

	executableDir := filepath.Dir(executablePath)
	if hasDockerfileAssets(executableDir) {
		return executableDir, nil
	}

	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("determine current directory: %w", err)
	}
	if hasDockerfileAssets(cwd) {
		return cwd, nil
	}

	return "", fmt.Errorf("could not find dockerfiles assets next to the binary or in the current directory")
}

func hasDockerfileAssets(root string) bool {
	info, err := os.Stat(filepath.Join(root, "dockerfiles"))
	if err != nil {
		return false
	}
	return info.IsDir()
}
