package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/billy/php-sandbox/internal/assets"
	"github.com/billy/php-sandbox/internal/config"
	"github.com/billy/php-sandbox/internal/profile"
	"github.com/billy/php-sandbox/internal/runtime"
	"github.com/billy/php-sandbox/internal/templates"
)

// defaultAssetBaseURL is the raw GitHub URL used to download stubs and
// dockerfiles when they are not found locally. If you fork this project,
// change this to point at your own repository.
const defaultAssetBaseURL = "https://raw.githubusercontent.com/ohnotnow/agent-sandbox/master"

func main() {
	if err := run(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		printUsage()
		return nil
	}

	switch args[0] {
	case "setup":
		return runSetup(args[1:])
	case "init":
		return runInit(args[1:])
	case "start":
		return runLaunch(args[1:], false)
	case "shell":
		return runLaunch(args[1:], true)
	case "help", "-h", "--help":
		printUsage()
		return nil
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func runSetup(args []string) error {
	fs := flag.NewFlagSet("setup", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	force := fs.Bool("force", false, "overwrite existing profile files")

	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("this command does not accept positional arguments")
	}

	if err := assets.EnsureAssets(defaultAssetBaseURL); err != nil {
		return err
	}
	assetsDir, err := assets.Directory()
	if err != nil {
		return err
	}
	stubsDir := filepath.Join(assetsDir, "stubs")

	profilesDir, err := profile.Directory()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(profilesDir, 0o755); err != nil {
		return fmt.Errorf("create profiles directory %s: %w", profilesDir, err)
	}

	fmt.Printf("using stubs from %s\n", stubsDir)
	fmt.Printf("installing profiles into %s\n", profilesDir)

	for _, name := range profile.DefaultNames() {
		src := filepath.Join(stubsDir, name+".yaml")
		dst := filepath.Join(profilesDir, name+".yaml")

		if !*force {
			if _, err := os.Stat(dst); err == nil {
				fmt.Printf("skipped existing profile: %s\n", dst)
				continue
			} else if !errors.Is(err, os.ErrNotExist) {
				return fmt.Errorf("check existing profile %s: %w", dst, err)
			}
		}

		content, err := os.ReadFile(src)
		if err != nil {
			return fmt.Errorf("read stub %s: %w", src, err)
		}
		if err := os.WriteFile(dst, content, 0o644); err != nil {
			return fmt.Errorf("write profile %s: %w", dst, err)
		}
		fmt.Printf("installed profile: %s\n", dst)
	}

	return nil
}

func runInit(args []string) error {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	projectType := fs.String("type", "", "project type: php, python, go, node, bun")
	agent := fs.String("agent", "", "agent profile name")
	name := fs.String("name", "", "stable project name (defaults to current directory name)")
	force := fs.Bool("force", false, "overwrite an existing sandbox.yaml")

	if err := fs.Parse(args); err != nil {
		return err
	}

	globalCfg, err := config.LoadGlobal()
	if err != nil {
		return err
	}

	if *agent == "" {
		*agent = globalCfg.DefaultAgent
	}
	if *agent == "" {
		return errors.New("missing required flag: --agent (or set default_agent in ~/.config/sandbox/config.yaml)")
	}

	if *projectType == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("determine current directory: %w", err)
		}
		detectedType, err := templates.Detect(cwd)
		if err != nil {
			// auto-detect failed; fall back to global default
			if globalCfg.DefaultType != "" {
				*projectType = globalCfg.DefaultType
				fmt.Printf("using default project type from global config: %s\n", *projectType)
			} else {
				return err
			}
		} else {
			*projectType = detectedType
			fmt.Printf("detected project type: %s\n", *projectType)
		}
	}
	if err := templates.Validate(*projectType); err != nil {
		return err
	}

	prof, err := profile.Load(*agent)
	if err != nil {
		return err
	}
	if prof.BuiltIn {
		fmt.Printf("using built-in agent profile: %s\n", prof.Name)
	}

	projectName := *name
	if projectName == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("determine current directory: %w", err)
		}
		projectName = filepath.Base(cwd)
	}
	if strings.TrimSpace(projectName) == "" {
		return errors.New("project name cannot be empty")
	}

	cfg := config.Project{
		Name:  projectName,
		Type:  *projectType,
		Agent: prof.Name,
	}

	configPath, err := config.DefaultPath()
	if err != nil {
		return err
	}

	if !*force {
		if _, err := os.Stat(configPath); err == nil {
			return fmt.Errorf("%s already exists (use --force to overwrite)", configPath)
		} else if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("check existing %s: %w", configPath, err)
		}
	}

	if err := config.Write(configPath, cfg); err != nil {
		return err
	}

	fmt.Printf("created %s\n", configPath)
	fmt.Printf("project: %s\n", cfg.Name)
	fmt.Printf("type: %s\n", cfg.Type)
	fmt.Printf("agent: %s\n", cfg.Agent)
	return nil
}

func runLaunch(args []string, shell bool) error {
	fs := flag.NewFlagSet("start", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	rebuild := fs.Bool("rebuild", false, "force rebuilding the Docker image")
	remoteURI := fs.String("remote", "", "remote host URI (ssh://user@host)")

	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("this command does not accept positional arguments")
	}

	if err := assets.EnsureAssets(defaultAssetBaseURL); err != nil {
		return err
	}

	configPath, err := config.DefaultPath()
	if err != nil {
		return err
	}

	projectCfg, err := config.Load(configPath)
	if err != nil {
		return err
	}
	if err := templates.Validate(projectCfg.Type); err != nil {
		return err
	}

	prof, err := profile.Load(projectCfg.Agent)
	if err != nil {
		return err
	}
	if prof.BuiltIn {
		fmt.Printf("using built-in agent profile: %s\n", prof.Name)
	}

	globalConfigPath, err := profile.ExpandHome(prof.GlobalConfig)
	if err != nil {
		return err
	}
	if _, err := os.Stat(globalConfigPath); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("agent global config does not exist: %s", globalConfigPath)
		}
		return fmt.Errorf("check agent global config: %w", err)
	}

	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("determine current directory: %w", err)
	}

	template, _ := templates.Get(projectCfg.Type)
	command := prof.Command
	if shell {
		command = []string{"bash"}
	}

	containerGlobalConfig, err := profile.ContainerPath(prof.GlobalConfig)
	if err != nil {
		return err
	}

	globalCfg, err := config.LoadGlobal()
	if err != nil {
		return err
	}

	plan := runtime.Plan{
		ProjectName:           projectCfg.Name,
		ProjectType:           projectCfg.Type,
		ProjectDir:            cwd,
		AgentName:             prof.Name,
		AgentGlobalConfig:     globalConfigPath,
		ContainerGlobalConfig: containerGlobalConfig,
		Command:               command,
		Template:              template,
		ForceRebuild:          *rebuild,
		Remote:                *remoteURI,
		GithubToken:           globalCfg.ResolveGithubToken(),
	}

	return runtime.Run(plan)
}

func printUsage() {
	fmt.Println("sandbox is a simple Docker-backed launcher for coding agents")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  sandbox setup [--force]")
	fmt.Println("  sandbox init [--type <type>] --agent <profile> [--name <project-name>] [--force]")
	fmt.Println("  sandbox start [--rebuild] [--remote ssh://user@host]")
	fmt.Println("  sandbox shell [--rebuild] [--remote ssh://user@host]")
}

