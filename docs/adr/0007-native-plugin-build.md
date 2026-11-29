# ADR 0007: `atlana build` generates native plugins by reusing the adapters

- Status: accepted
- Date: 2026-11-27

## Context

The PRD's F12 asks for native plugins for people who don't want to install the CLI: `claude-plugin`, `cursor-plugin`, `gemini-extension` and the open `agent-plugin` standard. Each format accepts different modules and has its own variable for the plugin root.

## Decision

- **The same translation as `install`.** `internal/build` calls the adapters (`Subagent`, `MCPServer`, `HookEntry`, `CursorRule`) with each format's root variable (`${CLAUDE_PLUGIN_ROOT}`, `${extensionPath}`). That way an installed pack and a packaged pack give the same result.
- **Compute in memory, write at the end.** `Build` returns the list of files and the warnings; only `Write` writes, into a temporary folder renamed at the end. It only replaces a directory that has the `.atlana-build.json` marker.
- **Each format only carries what it supports.** The rest becomes a warning, never a silent approximation:
  - The Claude plugin doesn't carry rules.
  - The Cursor plugin doesn't carry subagents, and hooks use the `fallback`.
  - `agent-plugin` follows the 1.0.0 spec to the letter: closed fields and exact `$schema` values. MCP servers that depend on `${VAR}` are left out, because the spec doesn't expand environment variables and forbids secrets.
- **Hooks stay opt-in** (`--only hooks`) and call `atlana hook dispatch` from the PATH.
- **A generated README** when the pack has none, because plugin directories ask for a README to list and review the plugin.

## Alternatives

- **Hook scripts directly, without the dispatcher:** the plugin wouldn't depend on atlana, but the script would get each agent's native payload, and the canonical `match` would stop working.
- **One generator per format, without the adapters:** more freedom, but it would duplicate the tool, event and MCP tables, which already change fast.

## Consequences

- `claude plugin validate` accepts the Claude plugin generated from `templates/pack`, including with `--profile directory`.
- The `.cursor-plugin/plugin.json` format and Cursor's plugin variables aren't fully documented yet. So servers that use `${PLUGIN_ROOT}` don't go into the Cursor plugin.
- Publishing to marketplaces (Claude's `marketplace.json`, Gemini's extension gallery) is left for later.
