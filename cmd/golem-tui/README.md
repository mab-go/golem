# golem-tui

Bubble Tea mission control TUI for the golem agent. Provides a
real-time view of the agent's thoughts, tool execution, game events,
and chat -- plus optional Docker-managed Minecraft server lifecycle.

## Overview

The TUI renders a three-pane layout: the agent's mind (thoughts and
decisions) on the left, tabbed log panes (agent log, sidecar log,
events, and optionally server log) on the upper right, and Minecraft
chat on the lower right. An orchestrator manages subprocess lifecycle
-- it can start a Docker Minecraft server, launch the sidecar with
auto-restart (up to 5 attempts), and run the agent, all from a single
binary.

A demo mode (`--demo`) simulates the full startup sequence and agent
behavior without any external dependencies, useful for UI development
and screenshots.

## CLI Usage

```
golem-tui [flags]    Launch the TUI mission control
```

### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--demo` | `false` | Run with simulated data (no sidecar or server needed) |
| `--no-agent` | `false` | Start the server and sidecar but skip the Claude agent (dev mode) |
| `--sidecar-dir` | `./sidecar` | Sidecar working directory |
| `--sidecar-port` | `50051` | Port for the sidecar to listen on |
| `--sidecar-restart` | `true` | Auto-restart the sidecar on crash (max 5 attempts) |
| `--log-dir` | none | Write agent, sidecar, and server logs to files in this directory |
| `--log-level` | `info` | Agent log level: `debug`, `info`, `warn`, `error` |
| `--server` | `false` | Manage a Minecraft server via Docker |
| `--server-image` | `itzg/minecraft-server` | Docker image for the managed server |
| `--server-port` | `25565` | Minecraft server port |
| `--server-name` | `golem-mc-server` | Docker container name |
| `--server-remove` | `false` | Remove the server container on exit |
| `--server-volume` | `<server-name>-data` | Docker volume for world data |
| `--server-remove-data` | `false` | Remove the world data volume on exit (requires `--server-remove`) |
| `--bot-username` | `claude` | Bot login name, passed to the sidecar |
| `--mc-host` | `localhost` | Minecraft server host, passed to the sidecar |
| `--mc-port` | `25565` | Minecraft server port, passed to the sidecar |
| `--mc-version` | `1.21.9` | Minecraft version, passed to the sidecar |

The agent flags from `golem serve` are also accepted: `--sidecar-address`,
`--anthropic-api-key`, `--memory-dir`, `--perception-format`,
`--perception-radius`, `--history-messages`, `--perception-tick`,
`--heartbeat`, `--gatekeeper-timeout`, `--task-timeout`, `--max-tokens`, and
`--metrics-summary-interval`. Model overrides use the `GOLEM_MODEL_*`
environment variables.

### Key Bindings

| Key | Action |
|-----|--------|
| `Tab` / `Shift+Tab` | Cycle through panes |
| `1`-`4` | Switch log tabs |
| `↑` / `↓` | Scroll active pane |
| `q` / `Ctrl+C` | Quit |

## Dependencies

<!-- BEGIN:generated:dependencies -->

- [`agent`](../../internal/agent/)
- [`claude`](../../internal/claude/)
- [`grpc`](../../internal/grpc/)
- [`pb`](../../internal/grpc/pb/)
- [`memory`](../../internal/memory/)
- [`perception`](../../internal/perception/)
- [`publisher`](../../internal/publisher/)
- [`version`](../../internal/version/)

<!-- END:generated:dependencies -->

## Key Files

| File | Purpose |
|------|---------|
| main.go | CLI entry point, config builders, demo/real mode dispatch |
| model.go | Top-level Bubble Tea model, resize/key handling, message routing |
| layout.go | Three-slot grid layout (mind 45%, tabbed logs 65%, chat 35%) |
| orchestrator.go | Subprocess management: Docker server, sidecar restart, agent launch |
| docker.go | Docker container lifecycle: inspect, create, stop, cleanup |
| mindpane.go | Agent thought stream and reasoning display |
| chatpane.go | Minecraft chat message display |
| tabbedpane.go | Tab switcher for the right-side log panes |
| bridge.go | gRPC message bridge from publisher events to TUI messages |
| demo.go | Simulated startup sequence and agent actions for demo mode |
| theme.go | Lipgloss color theme and styling constants |
| msgs.go | Bubble Tea message type definitions |

## See Also

- [golem](../golem/) -- headless agent binary (same agent, no UI)
- [publisher](../../internal/publisher/) -- event interface that feeds the TUI
