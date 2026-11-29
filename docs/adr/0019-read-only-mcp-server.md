# ADR 0019: A read-only MCP server in the CLI

- Status: accepted
- Date: 2026-11-29

## Context

Agents can't call atlana today except through a shell. An MCP server lets them detect agents, validate a pack or preview an install plan as structured tool calls. The risk is that an agent installs or removes files on its own, which goes against "the user sees the plan before anything is written".

## Decision

- **`atlana mcp`, in the same binary.** stdio transport, JSON-RPC 2.0, one message per line. Implemented by hand in `internal/mcpserver` with `encoding/json`: the subset we need (`initialize`, `ping`, `tools/list`, `tools/call`) is small, so no new dependency.
- **Read-only tools only:** `doctor`, `validate`, `status`, `plan_install`, `plan_uninstall`, `registry_list`, `scan`. The `plan_*` tools always pass `--dry-run`. There is no tool that applies; the agent shows the plan and the user runs `atlana install` themselves.
- **Tools run the real commands.** Each call runs `cli.App` with its own buffers, an empty stdin and `Interactive: false`, so a command can never prompt or write into the protocol stream, and the output is exactly what the CLI prints.
- **Arguments are checked before becoming flags:** only declared string arguments, and no value starting with `-`, so `--yes` can't be smuggled in.
- **Protocol text is English and not translated.** Tool names, descriptions and JSON-RPC errors are read by agents, like the files atlana writes into agents. The command output inside a result follows `ATLANA_LANG` as in the terminal.

## Alternatives

- **An MCP SDK for Go:** less code, but a dependency for four methods.
- **A tool that applies with `--yes`:** convenient, but it would let an agent change the user's agents without the user seeing the plan.

## Consequences

- `plan_install` with a `github:` source still fills `~/.cache/atlana`, as `--dry-run` does in the terminal.
- New commands need an explicit tool here; nothing is exposed by default.
