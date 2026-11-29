<p align="center"><img src="docs/assets/logo.png" alt="Atlana logo" width="128" height="128"></p>

<h1 align="center">Atlana</h1>

**One format, every agent.** Write skills, subagents, hooks and MCP servers once, in the Atlana format, and install only what you want into Cursor, Claude Code, Codex, Antigravity, OpenCode and other AI coding agents.

> Status: **v0.1**, format `atlana/v1`. See what each agent gets in [Supported agents](#supported-agents).

[Website](https://atlana-ai-hq.github.io/) · [Português](README.pt-BR.md)

## Why

Every AI agent keeps the same things in different places and formats (`.cursor/`, `.claude/`, `.codex/`, `.opencode/`…). If you maintain a set of skills, you end up copying files by hand, with no record of what you installed where and no safe way to remove it.

Atlana fixes that with three pieces:

1. **Open format.** It uses the standards that already exist ([Agent Skills](https://agentskills.io), `AGENTS.md`, Agent Plugins `mcp.json`) and only defines what's missing (portable hooks and subagents) in a small `atlana.yaml` per pack. See the [spec](spec/README.md) (in Portuguese).
2. **One adapter per agent.** Each agent is a Go file that knows how to detect the agent and translate a pack into its paths and formats. Supporting a new agent means writing one adapter.
3. **Safe installs.** Every install shows a plan before applying it, never overwrites a file it didn't write, and records everything in an `atlana.lock`, so `status` and `uninstall` are exact.

## Install

| System | How |
|---|---|
| macOS | `go install` (below). The release binary isn't signed by Apple yet, so Gatekeeper blocks it. Don't remove the quarantine flag to work around it. |
| Linux and Windows | `go install`, or the binary from the [latest release](https://github.com/atlana-ai-hq/atlana/releases/latest) (check it against `checksums.txt`) |

With Go 1.24+:

```bash
go install github.com/atlana-ai-hq/atlana/cmd/atlana@latest
```

`brew install --cask atlana-ai-hq/tap/atlana` will be the recommended way on macOS once the binary is signed and notarized.

## Usage

```bash
atlana doctor                         # which agents are installed and what each adapter supports
atlana validate packs                 # validate atlana.yaml + SKILL.md for every pack

# see the plan without touching anything
atlana install packs/hello --only skills --agent cursor,claude --dry-run

# apply it (asks first; use --yes in CI)
atlana install packs/hello --only skills --agent cursor,claude

atlana status                         # what is installed and whether someone edited it
atlana uninstall hello                # remove exactly what the lock recorded
```

`install` and `uninstall` flags:

| Flag | What it does |
|---|---|
| `--agent cursor,claude` | target agents (default: the ones `doctor` detects) |
| `--only skills` | modules: `rules`, `skills`, `agents`, `hooks`, `commands`, `mcp` |
| `--scope user\|project` | `~` (default) or the current directory |
| `--dry-run` | only show the plan |
| `--yes` | apply without asking |

Example plan (the CLI's messages are in Portuguese for now):

```text
Plano: Instalar hello@0.1.0 (escopo user)
  criar     [cursor/skills] ~/.cursor/skills/conventional-commit-message/SKILL.md
  criar     [claude/skills] ~/.claude/skills/conventional-commit-message/SKILL.md
Resumo: 2 criar · lock: ~/.config/atlana/atlana.lock
```

## Writing a pack

```
packs/hello/
├── atlana.yaml
└── skills/conventional-commit-message/SKILL.md
```

```yaml
apiVersion: atlana/v1
kind: Pack
name: hello
version: 0.1.0
description: Example pack with one generic skill.
license: MIT
modules:
  skills: [conventional-commit-message]
```

To create your own, start from [`templates/pack`](templates/pack) and follow the [authoring guide](docs/autoria.md). Already have skills and rules scattered across agents? See the [migration guide](docs/migracao.md). Both guides are in Portuguese.

Run `atlana validate packs/hello` before opening a PR. The full schema is in [`spec/schemas/atlana.schema.json`](spec/schemas/atlana.schema.json).

## Supported agents

| Agent | Detection | Skills | Rules | Subagents | Hooks | MCP | Commands |
|---|---|---|---|---|---|---|---|
| Cursor | ✅ | ✅ | ✅ (project) | ✅ | fallback | ✅ | ✅ |
| Claude Code | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| Codex CLI | ✅ | ✅ | ✅ (manual) | ✅ (TOML) | fallback | ✅ | ➖ (use skills) |
| Antigravity (`agy`) | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ (user) | ✅ (as a skill) |
| OpenCode | ✅ | ✅ | ✅ (`instructions`) | ✅ | ✅ (plugin) | ✅ | ✅ |
| Crush | ✅ | ✅ | ➖ | ➖ | ➖ | ➖ | ➖ |
| Grok Bot | ✅ | ✅ (export) | ➖ | ➖ | ➖ | ➖ | ➖ |

➖ means Atlana doesn't install that module for that agent; the plan says so when it skips one.

- **Grok Bot:** `install --agent grok` exports the `SKILL.md` folders to `~/.config/atlana/exports/grok/skills/` (or `.atlana/exports/grok/skills/` with `--scope project`), and you upload each folder in Grok. Lock, `status` and `uninstall` work the same ([ADR 0002](docs/adr/0002-grok-exporta-skills.md)).
- **Rules** never touch your `CLAUDE.md` or `AGENTS.md`: Atlana writes only its own files. Claude Code, Cursor, Antigravity and OpenCode load them automatically; for Codex you reference the file from your `AGENTS.md` ([ADR 0003](docs/adr/0003-rules-em-arquivos-proprios.md)).
- **MCP servers** are merged into the agent's config (`~/.claude.json`/`.mcp.json`, `.cursor/mcp.json`, `.codex/config.toml`, `opencode.json`, `~/.gemini/config/mcp_config.json`): the rest of the file stays as it was, and the lock stores a hash per server, not per file. In `env` and `headers` a pack can only use `${VAR}` (or `Bearer ${VAR}`); literal values fail `validate`, so secrets never end up in a pack ([ADR 0004](docs/adr/0004-mcp-merge-com-posse-no-lock.md)).
- **Hooks** are installed only with `--only hooks`. The scripts go to an Atlana folder, and the agent's config gets one entry per event that calls `atlana hook dispatch`. The dispatcher normalizes each agent's payload, applies `match` and passes `exit 2` (deny) through. Install the CLI with `go install`, because the binary's path is recorded in the config. Agents without hooks follow the hook's `fallback` (`rule`, `skip` or `fail`) ([ADR 0005](docs/adr/0005-subagents-e-hooks-com-dispatcher.md)).

## Remote packs and native plugins

- **Remote packs:** `atlana install github:owner/repo//path@ref` fetches with your own `git` (private repos work with `gh auth login` or SSH), caches it, and records the exact commit in the lock. The local registry (`atlana registry add|list|remove`, in `~/.config/atlana/hub.yaml`) gives short names to sources (`atlana install my-packs//packs/work`) and hides private ones you can't access ([ADR 0006](docs/adr/0006-origens-remotas-e-registry.md)).
- **Native plugins:** if you don't want the CLI, `atlana build my-pack --target claude-plugin,cursor-plugin,agent-plugin` generates each plugin in `dist/` ([ADR 0007](docs/adr/0007-build-de-plugins-nativos.md)).

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Architecture decisions live in [`docs/adr/`](docs/adr/), and instructions for coding agents in [`AGENTS.md`](AGENTS.md). To report a vulnerability, see [SECURITY.md](SECURITY.md). Everyone taking part follows the [Code of Conduct](CODE_OF_CONDUCT.md).

## License

[MIT](LICENSE)
