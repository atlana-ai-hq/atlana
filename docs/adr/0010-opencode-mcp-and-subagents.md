# ADR 0010: MCP and subagents in OpenCode, in the shape the binary normalizes to

- Status: accepted
- Date: 2026-11-27
- Complements ADR 0009

## Context

ADR 0009 left OpenCode's MCP and subagents out because the documentation describes two formats (V1 and V2). Testing the binary itself (OpenCode 1.18.31, `opencode debug config`), we saw:

- **MCP:** the binary reads `mcp.<name>` (V1) and `mcp.servers.<name>` (V2), and normalizes both to `mcp.<name>`. `{env:VAR}` is expanded.
- **Subagents:** it reads `agents/` and `agent/`, and an old `tools` becomes a `permission` map (`edit`, `bash`, `webfetch` with `allow | ask | deny`).

## Decision

- **MCP:** merge into the `mcp` section of `opencode.json`, or of `opencode.jsonc` if that already exists. Each server's ownership is kept in the lock, as in ADR 0004.
  - stdio becomes `type: local`, with `command` as an array and `environment`.
  - HTTP and SSE become `type: remote`, with `url` and `headers`.
  - `${VAR}` becomes `{env:VAR}`.
  - `cwd` is refused, because it has no documented equivalent.
- **Subagents:** `agents/<name>.md` with `mode: subagent`, `description` and `permission`.
  - **edit / write:** `edit` is `allow` if `edit` or `write` was requested.
  - **shell:** `bash` is `allow` with `shell`, `ask` with `shell:readonly` (with a warning), and `deny` with neither.
  - **web:** `webfetch` is `allow` with `web`.
  - **no tools:** no `permission`, that is, everything allowed, as in the other agents.
  - **model:** `fast` and `smart` use the session's model, with a warning.

## Consequences

- **Limits that produce warnings:**
  - Read and search are always allowed.
  - MCP tools aren't restricted per subagent.
  - `edit` and `write` are a single permission in OpenCode.
- An `opencode.jsonc` with comments is refused by the merge (a conflict), without touching the file.
- Rules (OpenCode's `instructions`) and hooks (JS plugins only) are left for later.
