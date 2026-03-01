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

### `sandbox start [--rebuild]`

Reads `sandbox.yaml`, builds or reuses the Docker image, and starts the agent inside the container.

- `--rebuild`: force a fresh image build, ignoring the cache.

### `sandbox shell [--rebuild]`

Same as `start`, but opens an interactive shell instead of running the agent command. Useful for debugging the container environment.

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

## Requirements

- **Docker** — that's basically it.
- **Go 1.23+** — only if building from source.
