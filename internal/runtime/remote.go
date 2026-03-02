package runtime

import (
	"fmt"
	"os"

	"github.com/billy/php-sandbox/internal/remote"
)

func runRemote(plan Plan) error {
	host, err := remote.ParseHost(plan.Remote)
	if err != nil {
		return err
	}

	session := remote.NewSession(host, plan.ProjectName)

	fmt.Printf("remote: %s\n", host)
	fmt.Printf("project: %s\n", plan.ProjectName)
	fmt.Printf("tmux session: %s\n", session.TmuxSession)

	// Check for existing tmux session — reattach if found.
	fmt.Println("checking for existing remote session...")
	exists, err := session.ExistingSession()
	if err != nil {
		return err
	}
	if exists {
		fmt.Println("found existing tmux session, reattaching...")
		return session.Attach()
	}

	// Preflight checks.
	fmt.Println("running preflight checks on remote host...")
	if err := session.Preflight(); err != nil {
		return err
	}

	// Build image remotely by pointing DOCKER_HOST at the remote.
	fmt.Println("building image on remote host...")
	dockerHost := "ssh://" + host
	os.Setenv("DOCKER_HOST", dockerHost)
	if err := ensureImage(plan); err != nil {
		os.Unsetenv("DOCKER_HOST")
		return err
	}
	os.Unsetenv("DOCKER_HOST")

	// Sync files to the remote.
	fmt.Println("syncing project files to remote host...")
	if err := session.SyncUp(plan.ProjectDir, plan.AgentGlobalConfig); err != nil {
		return err
	}

	// Build docker args and start the tmux session.
	dockerArgs := buildRemoteDockerArgs(plan, session)

	fmt.Println("starting remote tmux session...")
	return session.Start(dockerArgs, plan.GithubToken)
}

// buildRemoteDockerArgs returns the arguments to pass after `docker run`
// (the Session.Start method prepends `docker run --name <container>`).
func buildRemoteDockerArgs(plan Plan, session remote.Session) []string {
	args := []string{
		"--init",
		"--user", "1000:1000",
		"-e", "HOME=/home/dev",
		"-e", "USER=dev",
		"-e", "SANDBOX_PROJECT_NAME=" + plan.ProjectName,
		"-e", "SANDBOX_PROJECT_TYPE=" + plan.ProjectType,
	}

	if plan.GithubToken != "" {
		args = append(args, "-e", "GITHUB_TOKEN="+plan.GithubToken)
	}

	args = append(args,
		"-w", workspaceDir,
		"-v", session.RemoteBase+"/workspace:"+workspaceDir,
		"-v", session.RemoteBase+"/agent-config:"+plan.ContainerGlobalConfig,
		"-it",
		imageTag(plan),
	)
	args = append(args, plan.Command...)

	return args
}
