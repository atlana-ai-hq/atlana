# ADR 0003: Rules in atlana's own files, without touching entry files

- Status: accepted
- Date: 2026-11-27

## Context

The PRD (F5) planned to generate `CLAUDE.md` (with `@AGENTS.md`), `GEMINI.md` and `.mdc` from the pack's `AGENTS.md`. But most projects and HOMEs already have those files. Since Atlana never overwrites what isn't in the lock, generating the entry file would be a conflict on most machines, and two packs with rules couldn't share the same agent.

## Decision

Each adapter writes only its own files, inside a rules root (the `adapter.RulesAdapter` interface):

- **Claude Code:** `.claude/rules/atlana-<pack>/`, which Claude Code loads on its own.
- **Cursor:** `.cursor/rules/atlana-<pack>-<slug>.mdc` with `alwaysApply: true`, only in the project scope (Cursor's user rules live in the app).
- **Gemini CLI:** `.gemini/atlana/atlana-<pack>/`; the CLI shows the `@...` line to import in `GEMINI.md`.
- **Codex:** `<CODEX_HOME>/atlana/atlana-<pack>/`; Codex's `AGENTS.md` doesn't import files, so the reference is manual.

The planner gained actions with generated content (`Action.Content`), and the create/update/unchanged/conflict/remove decision moved to a `filePlanner` shared by skills and rules.

## Alternatives

- **Generate the entry files:** simple, but a conflict on nearly every real machine.
- **A managed block** (`<!-- atlana:<pack> -->`) inside the user's files: works anywhere, but it's a merge into a third-party file, and the lock would have to keep a block's hash. Left for the F6 config merge.

## Consequences

In Gemini and Codex, turning rules on still takes a manual step. Once the F6 merge exists, the import in `GEMINI.md` and `AGENTS.md` can be wired automatically, without changing where the files live.
