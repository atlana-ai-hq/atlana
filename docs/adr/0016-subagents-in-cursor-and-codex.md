# ADR 0016: Subagents in Cursor and Codex

## Context

Cursor reads subagents in `.cursor/agents/<name>.md` (frontmatter `name`, `description`, `model`, `readonly`, `is_background`) and also in `.claude/agents/`, with `.cursor/` winning on a repeated name. There's no tool list: the only control is `readonly`, which blocks edits and state-changing shell commands.

Codex reads `.codex/agents/<name>.toml` with `name`, `description` and `developer_instructions`. The sandbox and approvals always come from the parent session; the file can only turn features off, like `features.shell_tool`.

Neither has a stable alias for `fast`/`smart`.

## Decision

- **Cursor:** `model: inherit`. With `tools` in the pack and no `edit`, `write` or `shell`, the subagent gets `readonly: true`. In any other case it gets the session's tools, and the plan warns.
- **Cursor without duplicates:** if the pack goes to Claude Code in the same scope (in the plan or in the lock), Cursor already reads `.claude/agents`; nothing is written to `.cursor/agents`, and old atlana copies there are removed (as in ADR 0015).
- **Codex:** without `edit`/`write`, the prompt starts with an instruction not to edit or create files, and the plan warns that this isn't a block. Without `shell` or `shell:readonly`, `[features] shell_tool = false`.
- `fast`/`smart` use the session's model in both, with a warning.
- `atlana build` doesn't generate subagents in the Cursor plugin yet.

## Consequences

In Codex, a "read-only" subagent depends on the model following the instruction, or on the session's sandbox. Anyone who needs a guarantee should run Codex with a read-only sandbox.

The instruction was first written in Portuguese and is now in English ("Don't edit or create files."), like every file atlana writes into agents.
