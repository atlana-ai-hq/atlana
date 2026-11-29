# ADR 0002: Grok Bot gets skills by export

- Status: accepted
- Date: 2026-11-27

## Context

Grok Bot is one of the main targets (PRD, F9), but it doesn't read skills from a local folder like Claude Code or Cursor: the user uploads skills through its interface. v1 won't have a hosted remote MCP or automatic sync.

## Decision

The `grok` adapter treats the export as an install with another root:

- `--scope user`: `$XDG_CONFIG_HOME/atlana/exports/grok/skills` (default `~/.config/atlana/...`).
- `--scope project`: `<project>/.atlana/exports/grok/skills`.
- Each skill comes out unchanged, in the Agent Skills format (`<skill>/SKILL.md` and files), as folders (no `.zip`).
- The adapter implements the optional `adapter.Exporter` interface; `doctor` shows "export only" and `install` prints where the folders went.

## Why

The planner, `--dry-run`, conflict refusal, `atlana.lock` with sha256, `status` and `uninstall` all apply to the export with no change to the installer. The safety rules (only `Apply` writes; nothing outside the lock is overwritten) stay the same.

## Alternatives

- A separate `atlana export` command: it would duplicate the planner and the lock, and the export would be left out of `status`.
- A `.zip` per skill: it would need a new kind of action in the lock; left for when uploading asks for it.
- `--out <dir>`: left for later; it would need a third root in the lock.

## Consequences

If Grok gets a local folder or a sync API, it's enough to change `SkillsRoot` (or add a new action) in the adapter. On a machine where Grok is detected, an `install` without `--agent` also exports to it.
