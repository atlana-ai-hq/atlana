# ADR 0021: Raw hook input and the session_end and post_tool_failure events

- Status: accepted
- Date: 2026-12-08

## Context

The dispatcher (ADR 0005) gives scripts a normalized `{"event","agent","tool","path","command","prompt","cwd"}`. That is enough to guard actions, but not to record them: a session recorder such as Basalto needs the session id, the tool call id, the prompt id and the error text, which the normalized JSON drops. It also needs to know when a tool call failed and when a session ended, and Claude Code has events for both (`PostToolUseFailure`, `SessionEnd`) that atlana had no canonical name for.

## Decision

- **`input: raw` in `hook.yaml`.** The default stays `normalized`. With `raw`, the dispatcher passes the agent's payload to the script byte for byte. `match` still filters on the normalized fields, and exit codes keep their meaning.
- **Two new canonical events:** `post_tool_failure` (Claude Code `PostToolUseFailure`, a tool event, so `match` applies) and `session_end` (`SessionEnd`). Agents without them skip the hook with a note in the plan, as for any event an agent lacks.
- **Created configs go away on uninstall.** Installing a recorder pack into a fresh HOME created `settings.json` and `.claude.json`, and uninstall left them behind as `{"hooks": {}}`. The lock now lists configs atlana created (`created`), and uninstall deletes one when only empty containers are left. A file the user put settings of their own into stays.
- **Never silently:** the install plan marks raw hooks ("raw payload") next to what they run.

## Alternatives

- **More fields in the normalized JSON.** Every agent names sessions, tool ids and errors differently, and recorders want the whole payload anyway; the normalized shape would grow without becoming portable.
- **Recorders registering their own hooks** in the agent's settings, outside atlana. Install and uninstall would no longer be in the lock, which is what packs are for.

## Consequences

- A raw hook depends on the agent's payload format; packs using it should target the agents they understand (`targets.include`).
- The raw payload can hold anything the agent sends, including tool output. The script is responsible for what it keeps.
