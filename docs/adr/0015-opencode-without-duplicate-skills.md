# ADR 0015: OpenCode without duplicate skills

## Context

OpenCode 1.18.31 loads skills from `~/.claude/skills` and `~/.agents/skills` (and, in the project, from `.claude/skills` and `.agents/skills` walking up to the root), besides `skills/` in its own config. Installing a pack into Claude Code, Codex and OpenCode wrote three copies of each skill, and OpenCode logged `duplicate skill name` for each one. The external scans only turn off with `OPENCODE_DISABLE_EXTERNAL_SKILLS` or `OPENCODE_DISABLE_CLAUDE_CODE(_SKILLS)`.

## Decision

- If the pack also goes to Claude Code or Codex in the same scope, in the same plan or already recorded in the lock, atlana doesn't write skills to OpenCode's `skills/`. The plan shows a note and removes the copies atlana itself wrote there before (lock files with the same hash).
- OpenCode's environment variables are honored: with the external scan turned off, its own copy comes back.
- OpenCode's commands, rules, MCP, subagents and hooks don't change.

## Consequences

With Claude Code and Codex together, OpenCode still sees two copies (the folders belong to those agents), so the warning drops from two duplicates to one per skill. If the user uninstalls the pack from Claude Code and Codex, they need to reinstall with `--agent opencode` for OpenCode to get the skills back.
