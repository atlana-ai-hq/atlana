# ADR 0005: Translated subagents, and hooks through an atlana dispatcher

- Status: accepted
- Date: 2026-11-27

## Context

The PRD's F7 (subagents) and F8 (hooks) need formats of their own, because there's no common standard. Today Claude Code and Gemini CLI have both features: subagents in `.claude/agents` and `.gemini/agents`, and hooks in `settings.json`, where `exit 2` blocks. Event names, tool names and the payload format differ in each.

## Decision

**Subagents.** The canonical `agents/<name>.md` has abstract tools (`read`, `search`, `edit`, `write`, `shell`, `shell:readonly`, `web`, `mcp`) and `model: inherit | fast | smart`. Each adapter generates the native file (the `AgentsAdapter` interface). A tool with no safe equivalent is left out, with a warning. If the whole list vanishes, the subagent isn't installed, because in the agents an empty list gives access to every tool.

**Hooks.**
- Scripts are copied to an atlana folder per agent (`…/atlana/hooks/<agent>/<pack>/<hook>/`) and recorded in the lock as files.
- The agent's config gets **one item per event**, which calls `atlana hook dispatch --agent <id> --event <event> --dir <folder>`. The item is edited with the same `keys` mechanism as ADR 0004, but inside an array (`configmerge.ParseArrayItems`), and it's recognized by its command. Packs that use the same event share the item, and uninstall only takes it out when nobody else uses it.
- The dispatcher (`internal/hookrun`) normalizes the payload, applies `match` (tool and path glob), runs each script with a timeout and passes on `exit 2` with its stderr. Other errors only warn, so a broken hook doesn't block the agent.
- **Never silently:** hooks are installed only with `--only hooks`, and the plan lists what each hook runs.
- **Fallback** for agents without hooks: `rule` installs `rule.md` as a rule (ADR 0003), `skip` warns, `fail` becomes a conflict.

**Chained plan.** Gemini keeps MCP and hooks in the same `settings.json`. The planner opens the config from the pending content of earlier actions, and `Apply` writes the most complete version, so one merge doesn't erase the other.

## Alternatives

- **One hook item per pack hook**, with the script directly in the config. There'd be no payload normalization, so every script would have to understand every agent's format, and the canonical `match` wouldn't work.
- **A shell shim** instead of the binary. It would need `jq` or similar to read the JSON, and would duplicate the match logic per agent.

## Consequences

- The binary's path is written into the agent's config. If it changes, reinstalling updates the item. `go run` builds a temporary binary, and the plan warns.
- `fast` and `smart` have no stable alias in Gemini yet, so they use the session's model (with a warning). In Claude they become `haiku` and `opus`.
- With hooks and subagents implemented in two agents, ADR 0001's condition for `apiVersion: atlana/v1` is met. The promotion is a format change and is left to a separate decision.
- Cursor and Codex now have native hooks (Cursor: `.cursor/hooks.json` with `version: 1`; Codex: `.codex/hooks.json`, trust once). Subagents for both landed earlier (ADR 0016).
