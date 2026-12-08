# ADR 0022: Session context in the normalized hook input

- Status: accepted
- Date: 2026-12-08

## Context

ADR 0021 gave recorders the agent's raw payload, and turned down adding fields to the normalized JSON because recorders "want the whole payload anyway". That held while Basalto recorded only Claude Code. Now it should record every agent atlana wires hooks for (Antigravity today; Codex and Cursor next). With raw input, each recorder needs one parser per agent, which is the work atlana's adapters already do.

A recorder needs only a few things beyond what's normalized: which session, when, the agent's tool name, and whether the call failed and why. Those exist, under different names, in every agent we support.

## Decision

The normalized JSON gains optional fields, filled by `Normalize` from the native payload:

- `session_id` (`session_id`, `sessionId`, `conversation_id`, `conversationId`, `trajectoryId`)
- `ts`: the agent's timestamp, as sent
- `tool_name`: the agent's own tool name, next to the `tool` category
- `outcome`: `ok` on `post_tool`, `error` on `post_tool_failure`. Codex is the exception: it has no failure event and sends no exit code, so its `post_tool` is `unknown` (added 08/12, checked with codex-cli 0.174.0)
- `exit_code`: from the payload, or from "exit code N" in the error text
- `error`: the error text on `post_tool_failure`, capped at 2 KB

A field is left out when the agent doesn't send it; atlana never guesses. Tool output is still never part of the normalized JSON. `input: raw` stays for hooks that need more.

## Alternatives

- **Keep raw only (ADR 0021):** every recorder reimplements every agent's payload format.
- **Pass tool output too:** big, and where secrets leak. Raw input remains for hooks that really need it.

## Consequences

- Recorders can target every agent with hooks through one format. Basalto's `record --input atlana` uses it (basalto US-7).
- Each new hooks adapter should map these fields and add a captured-payload test.
- The added fields are optional, so existing hooks are unaffected.
