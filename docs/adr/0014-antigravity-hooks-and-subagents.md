# ADR 0014: Hooks and subagents in Antigravity

## Context

ADR 0013 left Antigravity's hooks and subagents for later. According to the documentation bundled with `agy` 1.5.18:

- Subagents are `agents/<name>/agent.md` in the customization root, with frontmatter (`subagent`, `mainAgent`, `tools`) and the prompt after an H1 title. Without `tools`, the agent gets only a small read-only set.
- Hooks live in `hooks.json`, in an object of named hooks. Each one has events (`PreToolUse`, `PostToolUse`, `SessionStart`, `PreInvocation`, `PostInvocation`, `Stop`); tool events use `{matcher, hooks}`, the others the handler directly. The script gets `toolCall.{name,args}` and answers with JSON on stdout; `PreToolUse` accepts `decision: allow | deny | ask | force_ask`.

## Decision

- Subagents: `agents/<name>/agent.md` with `subagent: true` and `mainAgent: false`. The abstract tools become `read_file`, `edit_file`, `write_file`, `run_command`/`manage_task` and `search_web`; `shell:readonly` and `mcp` are left out with a warning. With no `tools` in the pack (= all), the file gets the full list. `model` has no equivalent and stays the session's.
- Hooks: one hook named `atlana` in `hooks.json`, edited by the same array-item merge as the other agents (the user's hooks, like `herdr`, stay untouched). `prompt_submit` isn't mapped, because `PreInvocation` runs before every call to the model.
- The dispatcher gets its own output for Antigravity: `{"decision":"deny","reason":…}` when a hook denies in `pre_tool`; `{"decision":"ask"}` when none denies, because `agy` treats no decision as a denial (tested: `{}` blocked a write outside `.plan/`), and `ask` hands the call back to the normal permission flow, honoring "Always Allow"; `{}` in the other events. Never `allow`, which would approve the tool without going through the user's permissions. The exit code is always 0.
- `Normalize` reads `toolCall.name`, `args.TargetFile | AbsolutePath | Path`, `args.CommandLine` and `lastUserInput`.
- The tool events' `matcher` is the union of the tools filtered by that event's hooks (the pack's and those already installed by other packs), translated to native names (`shell` → `run_command`, `edit` → `edit_file`…). A hook without `tool` goes back to `*`. Without this, `ask` asked for confirmation for every tool. On uninstall the matcher can stay wider than needed, which only causes extra confirmations.

## Consequences

The same pack hook denies the action in Claude Code, Gemini CLI, OpenCode and Antigravity. Tools some hook filters on now ask for confirmation when no hook denies (the effect of `ask`); the others behave as before. Not verified live: whether it finds the subagents in `~/.gemini/config/agents` (`agy agents` lists nothing outside a session).
