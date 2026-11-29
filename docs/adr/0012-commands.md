# ADR 0012: The commands module

## Context

The spec already accepted `commands/<name>.md`, but nothing was installed. Each agent has its own format: Claude Code and OpenCode use Markdown with frontmatter and `$ARGUMENTS`; Gemini CLI uses TOML with `{{args}}`; Cursor uses plain Markdown and appends the typed text; Codex deprecated custom prompts in favor of skills.

## Decision

- Canonical format: frontmatter with `description` (required) and `argument-hint` (optional), a body with `$ARGUMENTS`. Unknown fields are an error (`allowed-tools` and `model` aren't portable).
- `CommandsAdapter` (`CommandsRoot`, `Command`) in Claude Code, Gemini CLI, Cursor and OpenCode. The generated file belongs to the pack and follows the lock, like subagents.
- Gemini: `$ARGUMENTS` becomes `{{args}}`; the TOML string uses JSON's escapes, which are valid in TOML.
- Cursor: plain Markdown, with a warning when the body uses placeholders.
- `$1`…`$9` produce a warning in `validate`, because only Claude Code and OpenCode expand them.
- Codex, Crush and Grok don't install commands; Codex gets a note suggesting a skill.
- `atlana build` generates commands in the Claude plugin and in the Gemini extension.

## Consequences

A command written once runs in the four agents. Cursor loses the argument's position in the prompt, because the text always goes at the end.
