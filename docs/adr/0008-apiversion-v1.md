# ADR 0008: Promote the format to `atlana/v1`

- Status: accepted
- Date: 2026-11-27

## Context

ADR 0001 said `atlana/v1alpha1` would become `atlana/v1` once hooks and subagents were implemented in at least two agents. Since ADR 0005, both work in Claude Code and Gemini CLI, and `atlana build` (ADR 0007) uses the same format.

## Decision

- `apiVersion: atlana/v1` is the current version, in `atlana.yaml` and in `hub.yaml`.
- The format doesn't change. `atlana/v1alpha1` is still accepted, with a warning in `validate`, so existing packs don't break.
- From here on, a breaking change only in an `atlana/v2`. New optional fields can come into v1.

## Consequences

- Old packs keep installing; changing the line silences the warning.
- Support for `atlana/v1alpha1` may be dropped in a future CLI version, announced in the changelog.
