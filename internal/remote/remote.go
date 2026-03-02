package remote

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Session holds the details needed to manage a remote sandbox session.
type Session struct {
	Host          string // "user@host" extracted from "ssh://user@host"
	ProjectName   string
	RemoteBase    string // /tmp/sandbox-remote/<project>
	TmuxSession   string // sandbox-<project>
	ContainerName string // sandbox-<project>
}

// ParseHost extracts "user@host" from an "ssh://user@host" URI.
func ParseHost(uri string) (string, error) {
	if !strings.HasPrefix(uri, "ssh://") {
		return "", fmt.Errorf("remote URI must start with ssh:// (got %q)", uri)
	}
	host := strings.TrimPrefix(uri, "ssh://")
	host = strings.TrimRight(host, "/")
	if host == "" {
		return "", fmt.Errorf("remote URI has empty host (got %q)", uri)
	}
	return host, nil
}

// NewSession constructs a Session with derived fields from the given host and project name.
func NewSession(host, projectName string) Session {
	return Session{
		Host:          host,
		ProjectName:   projectName,
		RemoteBase:    "/tmp/sandbox-remote/" + projectName,
		TmuxSession:   "sandbox-" + projectName,
		ContainerName: "sandbox-" + projectName,
	}
}

// Preflight checks that the remote host has tmux and docker installed.
func (s Session) Preflight() error {
	cmd := exec.Command("ssh", s.Host, "which tmux && which docker")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("preflight check failed on %s: %w\n%s", s.Host, err, strings.TrimSpace(string(output)))
	}
	return nil
}

// SyncUp rsyncs the project directory and agent config to the remote host.
func (s Session) SyncUp(projectDir, agentConfigDir string) error {
	// Ensure trailing slashes so rsync copies contents, not the directory itself.
	projectDir = strings.TrimRight(projectDir, "/") + "/"
	agentConfigDir = strings.TrimRight(agentConfigDir, "/") + "/"

	// Sync project workspace, respecting .gitignore.
	rsyncProject := exec.Command(
		"rsync", "-az", "--delete",
		"--filter=:- .gitignore",
		projectDir,
		fmt.Sprintf("%s:%s/workspace/", s.Host, s.RemoteBase),
	)
	rsyncProject.Stdout = os.Stdout
	rsyncProject.Stderr = os.Stderr
	if err := rsyncProject.Run(); err != nil {
		return fmt.Errorf("rsync project to remote: %w", err)
	}

	// Sync agent config.
	rsyncConfig := exec.Command(
		"rsync", "-az",
		agentConfigDir,
		fmt.Sprintf("%s:%s/agent-config/", s.Host, s.RemoteBase),
	)
	rsyncConfig.Stdout = os.Stdout
	rsyncConfig.Stderr = os.Stderr
	if err := rsyncConfig.Run(); err != nil {
		return fmt.Errorf("rsync agent config to remote: %w", err)
	}

	// Fix permissions so the container can read everything.
	chmodCmd := exec.Command("ssh", s.Host, fmt.Sprintf("chmod -R a+rwX %s", s.RemoteBase))
	chmodCmd.Stdout = os.Stdout
	chmodCmd.Stderr = os.Stderr
	if err := chmodCmd.Run(); err != nil {
		return fmt.Errorf("fix remote permissions: %w", err)
	}

	return nil
}

// ExistingSession checks whether a tmux session with the expected name already exists on the remote.
func (s Session) ExistingSession() (bool, error) {
	cmd := exec.Command("ssh", s.Host, fmt.Sprintf("tmux has-session -t %s", s.TmuxSession))
	if err := cmd.Run(); err != nil {
		// tmux has-session exits non-zero when the session does not exist.
		if _, ok := err.(*exec.ExitError); ok {
			return false, nil
		}
		return false, fmt.Errorf("check existing tmux session: %w", err)
	}
	return true, nil
}

// Attach connects interactively to the remote tmux session.
func (s Session) Attach() error {
	cmd := exec.Command("ssh", "-t", s.Host, fmt.Sprintf("tmux attach -t %s", s.TmuxSession))
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("attach to remote tmux session: %w", err)
	}
	return nil
}

// Start creates a tmux session on the remote that runs the container, then attaches to it.
// dockerRunArgs are the full arguments to `docker run` (excluding the `docker run` prefix itself).
// githubToken is passed as the GITHUB_TOKEN environment variable if non-empty.
func (s Session) Start(dockerRunArgs []string, githubToken string) error {
	// Build the script that tmux will execute.
	// 1. Run the container
	// 2. On exit, push any git changes
	// 3. Clean up container and remote base directory
	dockerArgs := strings.Join(dockerRunArgs, " ")

	envExport := ""
	if githubToken != "" {
		envExport = fmt.Sprintf("export GITHUB_TOKEN='%s'; ", strings.ReplaceAll(githubToken, "'", "'\\''"))
	}

	script := fmt.Sprintf(
		"%sdocker run --name %s %s; "+
			"cd %s/workspace && git push origin HEAD; "+
			"docker rm %s; "+
			"rm -rf %s",
		envExport,
		s.ContainerName,
		dockerArgs,
		s.RemoteBase,
		s.ContainerName,
		s.RemoteBase,
	)

	// Create the tmux session in detached mode first.
	createCmd := exec.Command("ssh", "-t", s.Host,
		fmt.Sprintf("tmux new-session -d -s %s '%s'", s.TmuxSession, strings.ReplaceAll(script, "'", "'\\''")),
	)
	createCmd.Stdin = os.Stdin
	createCmd.Stdout = os.Stdout
	createCmd.Stderr = os.Stderr
	if err := createCmd.Run(); err != nil {
		return fmt.Errorf("create remote tmux session: %w", err)
	}

	return s.Attach()
}

// Cleanup forcefully removes the container, tmux session, and remote base directory.
func (s Session) Cleanup() error {
	script := fmt.Sprintf(
		"docker rm -f %s 2>/dev/null; "+
			"tmux kill-session -t %s 2>/dev/null; "+
			"rm -rf %s",
		s.ContainerName,
		s.TmuxSession,
		s.RemoteBase,
	)
	cmd := exec.Command("ssh", s.Host, script)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("cleanup remote session: %w", err)
	}
	return nil
}
