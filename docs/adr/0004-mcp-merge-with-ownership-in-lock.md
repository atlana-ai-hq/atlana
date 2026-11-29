# ADR 0004: MCP by merge, with each server's ownership in the lock

- Status: accepted
- Date: 2026-11-27

## Context

MCP servers live inside configs that belong to the user and to the agent itself (`~/.claude.json`, `settings.json`, `config.toml`). Replacing the file would erase the rest. The PRD (F6) suggested marking servers with an `_atlana` field. The format changes per agent (JSON or TOML, `${VAR}` or `${env:VAR}`, `url` or `httpUrl`), and Claude Code rewrites `~/.claude.json` all the time.

## Decision

- **Merge one server at a time** (the `internal/configmerge` package). In JSON, top-level keys keep their order and value. In TOML, atlana only edits `[mcp_servers.<name>]` tables and their subtables.
- **Ownership in the lock, not in the file.** `atlana.lock` gains `keys` (path, name, `sha256` of the normalized value). No `_atlana` in the config, because agents with a strict schema may refuse unknown fields. The usual rules still hold: the server is only updated or removed if it's ours and the hash matches; otherwise it's a conflict or a warning.
- **Protection against a stale plan.** Each action keeps the file's hash at plan time, and `Apply` refuses to write (`ErrStale`) if the file changed in between.
- **No secrets.** `validate` only accepts `${NAME}` in `env` and `headers` (and `Bearer ${NAME}` in headers). Each adapter translates the reference to the agent's syntax; Codex, which doesn't expand variables, uses `env_vars` and `bearer_token_env_var`.
- **No new dependency.** TOML is edited as text blocks, not with a full parser. Shapes the editor doesn't understand (an `[mcp_servers]` table, inline, a dotted key) become a conflict, never a duplicate key.

## Alternatives

- **An `_atlana` marker in the file:** visible to whoever reads the config, but it may break agents' schema validation and pollutes the user's file.
- **A TOML library** (e.g. `pelletier/go-toml`): it would parse fully, but rewrite the whole file (losing comments and formatting) and be a fourth dependency.

## Consequences

- Edited JSON is reindented with 2 spaces; the content and the order of top-level keys are kept.
- Turning off dangerous tools by default (PRD F6) is left for later: there's no field shared across agents. It comes per adapter when there's a use case.
- The same `keys` mechanism serves to wire `@import` into `GEMINI.md` (ADR 0003) and for hooks (F8).
