# golem

Headless agent binary. Connects to a Mineflayer sidecar and runs the
Perceive -> Think -> Act -> Remember loop powered by Claude.

## Overview

The CLI uses Cobra with two subcommands: `serve` for the main agent
loop and `test-actions` for exercising sidecar RPCs in an integration
test sequence. All configuration flows through Viper with the `GOLEM_`
environment variable prefix.

## CLI Usage

```
golem serve [flags]        # Run the autonomous agent loop
golem test-actions [flags] # Exercise Tier 0/1 action RPCs against the sidecar
```

### Connection Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--sidecar-address` | `localhost:50051` | gRPC address of the Mineflayer sidecar |

`golem serve` connects to a sidecar that is already running, so the Minecraft
server, login and version are the sidecar's settings (`MINECRAFT_HOST`,
`MINECRAFT_PORT`, `MINECRAFT_USERNAME`, `MINECRAFT_VERSION`; see the root
README's Configuration section). The agent learns the bot's in-game name from
the sidecar when it connects.

### Agent Tuning Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--memory-dir` | `./memory` | On-disk memory directory |
| `--perception-format` | `prose` | Perception output format (`prose` or `structured`) |
| `--perception-radius` | `16` | Block radius for surroundings queries |
| `--history-messages` | `80` | Conversation history depth |
| `--perception-tick` | `3s` | Interval between perception snapshots |
| `--heartbeat` | `45s` | Max idle time before forced wake |
| `--gatekeeper-timeout` | `5s` | Timeout for gatekeeper classification |
| `--task-timeout` | `10m` | Max duration for Tier 2 streaming tasks |
| `--log-level` | `info` | Log level: `debug`, `info`, `warn`, `error` (also applies to `test-actions`) |

### Model Flags

| Flag | Env Override | Description |
|------|-------------|-------------|
| `--model` | `GOLEM_MODEL_PLAYER` | Player tier model (conscious mind) |
| `--model-writer` | `GOLEM_MODEL_WRITER` | Writer tier model (journal/knowledge) |
| `--model-workhorse` | `GOLEM_MODEL_WORKHORSE` | Workhorse tier model (gatekeeper/reflexes) |
| `--model-deep` | `GOLEM_MODEL_DEEP` | Deep tier model (strategic advisor) |
| `--anthropic-api-key` | `GOLEM_ANTHROPIC_API_KEY` | Anthropic API key |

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
