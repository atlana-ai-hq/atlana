# ADR 0023: Cursor native hooks

- Status: accepted
- Date: 2026-12-08

## Context

Cursor (Agents Window) has native hooks in `~/.cursor/hooks.json` / `.cursor/hooks.json` with `"version": 1`, camelCase events (`sessionStart`, `beforeSubmitPrompt`, `preToolUse`, `postToolUse`, …) and flat `{command}` items. Until now Atlana treated Cursor hooks as `fallback` (ADR 0005). Basalto US-6 needs Station to wire those hooks so the pack never writes `hooks.json` itself (Basalto ADR 13).

## Decision

Cursor implements `HooksAdapter`:

- Config: `~/.cursor/hooks.json` (user) or `<project>/.cursor/hooks.json` (project), section `hooks`.
- Always keep top-level `"version": 1` when Atlana writes the file.
- Event map: `session_start`→`sessionStart`, `prompt_submit`→`beforeSubmitPrompt`, `pre_tool`→`preToolUse`, `post_tool`→`postToolUse`, `post_tool_failure`→`postToolUseFailure`, `stop`→`stop`, `session_end`→`sessionEnd`.
- Hook entries are flat `{command: …}` (not Claude's nested `hooks` array). The dispatcher matcher recognizes both shapes.
- Normalize reads `conversation_id`, top-level `command` / `file_path`, and `workspace_roots[0]` when `cwd` is missing. Cursor often sends no timestamp; hooks that need a clock stamp it themselves.

Specialized Cursor events (`afterShellExecution`, `afterFileEdit`, `afterAgentResponse`) are not separate Atlana events: `postToolUse` already covers tools, and packs record decisions from the normalized path.

## Alternatives

- Writing Cursor `hooks.json` from a consumer pack (e.g. Basalto): bypasses the lock and uninstall.
- Mapping every Cursor-specific event as its own Atlana event: packs would need Cursor-only hooks; the normalized path would fragment.

## Consequences

- `station install --only hooks --agent cursor` wires the dispatcher like Claude and Codex.
- Basalto can add `cursor` to the pack targets once this ships (US-6).
