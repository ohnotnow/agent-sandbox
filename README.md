# sandbox

A CLI tool that runs coding agents (Claude Code, OpenAI Codex, OpenCode, and others) inside Docker containers so they don't have full access to your host machine. Zero-friction setup, works with your existing agent authentication.

Your agent still works the way it already does, but it runs inside Docker with access to only your project and its own config directory.

## Quick start

Download a binary from [releases](https://github.com/ohnotnow/agent-sandbox/releases), or install with Go:

```bash
go install github.com/ohnotnow/agent-sandbox@latest
```

Then, in your project directory:

```bash
sandbox init --agent claude --type node
sandbox start
```

That's it. Your agent is now running inside a container with your project mounted in.

## How it works

1. `sandbox init` writes a small `sandbox.yaml` config into your project.
2. `sandbox start` assembles a Dockerfile from two fragments — a base runtime (e.g. Node, Python) and an agent layer (e.g. Claude) — then builds and caches a Docker image.
3. The tool mounts your project directory and your agent's global config directory (e.g. `~/.claude`) into the container, so existing auth and tokens just work.
4. The container runs as a non-root user, with no access to the rest of your home directory.
5. Containers are ephemeral (removed on exit), but images are cached for fast restarts.

## CLI reference

### `sandbox setup [--force]`

Creates editable default agent profiles in `~/.config/sandbox/profiles/`. Existing profiles are left untouched unless `--force` is used. This is optional — built-in defaults work without running setup.

### `sandbox init --agent <name> [--type <type>] [--name <name>] [--force]`

Creates a `sandbox.yaml` in the current directory.

- `--agent` (required): agent profile name (e.g. `claude`, `codex`, `opencode`)
- `--type`: project runtime — `php`, `python`, `go`, `node`, or `bun`. Auto-detected if omitted.
- `--name`: stable project name. Defaults to the current directory name.
- `--force`: overwrite an existing `sandbox.yaml`.

### `sandbox start [--rebuild] [--remote ssh://user@host]`

Reads `sandbox.yaml`, builds or reuses the Docker image, and starts the agent inside the container.

- `--rebuild`: force a fresh image build, ignoring the cache.
- `--remote`: run the sandbox on a remote host (see [Remote mode](#remote-mode-experimental) below).

### `sandbox shell [--rebuild] [--remote ssh://user@host]`

Same as `start`, but opens an interactive shell instead of running the agent command. Useful for debugging the container environment.

## Global config

You can create an optional global config at `~/.config/sandbox/config.yaml` to set defaults:

```yaml
# All fields are optional.
default_agent: claude
default_type: python
github_token: ghp_xxxx
github_token_env: SANDBOX_GITHUB_TOKEN
```

| Field              | Description                                                                                  |
|--------------------|----------------------------------------------------------------------------------------------|
| `default_agent`    | Used by `sandbox init` when `--agent` is omitted                                             |
| `default_type`     | Fallback when `--type` is omitted and auto-detection fails                                   |
| `github_token`     | GitHub personal access token for remote mode git push                                        |
| `github_token_env` | Name of an env var containing the token (if both are set, the env var wins)                  |

With `default_agent` set, you can initialise a project with just:

```bash
sandbox init
```

## Agent profiles

Built-in profiles are provided for `claude`, `codex`, and `opencode`. These work out of the box without any configuration.

To customise a profile, run `sandbox setup` to materialise editable copies in `~/.config/sandbox/profiles/`, or create your own YAML file there:

```yaml
name: my-agent
command:
  - my-agent-binary
  - --some-flag
global-config: ~/.my-agent
```

| Field           | Description                                                  |
|-----------------|--------------------------------------------------------------|
| `name`          | Profile name (used by `--agent`)                             |
| `command`       | Command and arguments to run inside the container (as a list)|
| `global-config` | Host directory to mount read/write for agent auth and state  |

## Asset auto-download

When running a standalone binary (no `stubs/` or `dockerfiles/` nearby), the tool will prompt you to download them from GitHub automatically. Downloaded assets are stored in `~/.config/sandbox/`.

The search order for assets is:

1. Current working directory (you cloned the repo)
2. Next to the executable binary
3. `~/.config/sandbox/` (previously downloaded)

## Project config

`sandbox.yaml` is intentionally minimal:

```yaml
name: my-project
type: node
agent: claude
```

| Field   | Description                              |
|---------|------------------------------------------|
| `name`  | Stable project name (used in image tags) |
| `type`  | Runtime: php, python, go, node, bun      |
| `agent` | Agent profile name                       |

## Building from source

```bash
git clone https://github.com/ohnotnow/agent-sandbox.git
cd agent-sandbox
go build -o sandbox .
```

When running from the cloned repo, `stubs/` and `dockerfiles/` are found in the current working directory automatically.

Requires Go 1.23 or later.

## Forking for your team

If you fork this project for your organisation, change the `defaultAssetBaseURL` constant in `main.go` to point at your fork:

```go
const defaultAssetBaseURL = "https://raw.githubusercontent.com/your-org/agent-sandbox/master"
```

Rebuild the binary, and your team's `sandbox setup` and `sandbox start` will pull assets from your fork instead. This lets you maintain custom Dockerfile fragments and agent profiles without requiring every developer to clone the repository.

## Remote mode (experimental)

> **This is a work in progress. Use at your own risk.** Remote mode has been implemented but has not yet been tested extensively against real remote hosts. Expect rough edges. If something breaks, you get to keep both pieces.

Remote mode lets you run the sandbox on a different machine — a beefy cloud VM, a spare server on the network, whatever you have SSH access to. Your terminal stays local, the container runs remotely.

### Prerequisites on the remote host

- Docker
- tmux
- rsync

Your local machine also needs `rsync` and `ssh` (you almost certainly have both already).

### Setup

1. Add a GitHub personal access token to your global config so the container can push changes back:

```yaml
# ~/.config/sandbox/config.yaml
github_token_env: GITHUB_TOKEN
```

Then set `GITHUB_TOKEN` in your shell environment, or use `github_token: ghp_xxxx` directly in the config (the env var approach is preferred — fewer places a secret is written down).

2. Make sure you can SSH to the remote host without a password prompt (key-based auth).

### Usage

```bash
sandbox start --remote ssh://user@host
```

### What happens

1. The tool checks for an existing session on the remote. If one is found from a previous run, it reattaches immediately.
2. Preflight checks verify that tmux and docker are installed on the remote host.
3. The Docker image is built on the remote host (the build context is sent over SSH).
4. Your project directory is rsynced to the remote host. The sync respects your `.gitignore`, so `node_modules`, `vendor`, etc. are not transferred.
5. Your agent's global config directory (e.g. `~/.claude`) is also synced.
6. A tmux session is created on the remote host, and the container runs inside it.
7. Your terminal attaches to the tmux session.

### When the agent finishes

When the agent exits normally, the cleanup chain runs automatically:

1. `git push origin HEAD` pushes the agent's changes to GitHub.
2. The container is removed.
3. The tmux session and temporary remote directories are cleaned up.

You then pull the changes locally with `git fetch` / `git pull`.

### If your connection drops

This is the main reason remote mode uses tmux. If your laptop sleeps, your Wi-Fi drops, or SSH times out:

- The tmux session and container **keep running** on the remote host.
- Run `sandbox start --remote ssh://user@host` again and it **reattaches** to the existing session. No re-sync, no re-build.

### Limitations

- The project must be a git repository with a remote configured, otherwise the auto-push on exit will fail.
- The remote host uses a fixed UID (1000) inside the container, not your local user's UID.
- `sandbox shell --remote` is not yet tested.
- There is no `sandbox stop --remote` command yet. If you need to manually kill a remote session, SSH in and run `tmux kill-session -t sandbox-<project-name>`.

## Requirements

- **Docker** — that's basically it.
- **Go 1.23+** — only if building from source.
- **For remote mode:** rsync and SSH locally, plus Docker and tmux on the remote host.
