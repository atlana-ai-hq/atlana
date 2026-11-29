# ADR 0013: The Antigravity adapter

## Context

Google Antigravity (the `agy` CLI) also uses `~/.gemini`, but doesn't read Gemini CLI's files (`settings.json`, `skills/`, `commands/`). Its customization root is `~/.gemini/config/` (user) or `<project>/.agents/` (project), with `skills/<n>/SKILL.md`, `rules/*.md`, `mcp_config.json` and `hooks.json`. The Gemini CLI detector only checked the `~/.gemini` folder and reported Gemini CLI for anyone who had Antigravity.

Sources: the documentation bundled with `agy` 1.5.18 and tests with `agy mcp list` in a temporary HOME.

## Decision

- Gemini CLI is now detected by the `gemini` binary or by `~/.gemini/settings.json`. Antigravity, by the `agy` binary or by `~/.gemini/antigravity-cli`/`antigravity`.
- Skills in the root's `skills/`. In the project, `.agents/skills` is the same folder as Codex's; the lock already handles a file with two owners (uninstalling one agent keeps the other's file).
- Rules become flat files `rules/atlana-<pack>-<slug>.md` with `trigger: always_on`.
- MCP by merge into `~/.gemini/config/mcp_config.json`, user scope only (the docs show no project MCP outside plugins). Antigravity doesn't expand `${VAR}`: a pass-through `"NAME": "${NAME}"` in `env` is dropped from the entry, and the server inherits the variable from the environment; any other `${VAR}` refuses the server, because atlana never writes a secret's value. SSE is refused.
- Commands become skills, because in Antigravity the skill is the slash command and workflows are deprecated. `$ARGUMENTS` becomes an instruction in the text.
- Hooks and subagents are left for later. Antigravity hooks answer with JSON on stdout (`decision: deny`), not with exit 2, and need a new mode in the dispatcher; until then, the fallbacks apply.
- Antigravity plugins (`plugins/<name>/` with `plugin.json`) would be the natural fit for a pack, but the adapter interfaces don't get the pack's name. Left as a future improvement.

## Consequences

People with Antigravity no longer get Gemini CLI files that nothing reads. MCP servers with a token in a header don't install in Antigravity until it expands variables or atlana uses plugins.
