# ADR 0001: Initial decisions for the Atlana CLI

- Status: accepted
- Date: 2026-11-24

## Context

The first version of Atlana was a ~1,000-line Bash 3.2 script, with the agents hard-coded in `case` blocks, personal and public content in the same repository, no tests, no reliable way to uninstall, and hooks that were copied but never wired up. Each agent (Cursor, Claude Code, Codex, Gemini CLI…) keeps skills, hooks and MCP in different places and formats, and those formats change fast.

This repository restarts the project with four decisions.

## Decisions

### 1. A CLI in Go

**Choice:** Go, with the standard library for the CLI (`flag`) and only three dependencies (`yaml.v3`, `jsonschema/v6`, `x/text`).

**Why:**
- A single binary with no runtime: easy to distribute through `go install`, releases and `brew tap`, including for people who don't use Node.
- Trivial cross-compilation for macOS, Linux and Windows (the agents run on all three).
- A strong standard library for what the CLI does: files, hashes, JSON, embedding the schema.
- `flag` instead of cobra: the CLI has few commands; fewer dependencies, less surface.

**Alternative considered:** TypeScript/Node (easier JSON merging and schemas, publishing on npm). Rejected because it requires Node and makes distribution heavier. JSON/TOML merging will get its own tests when the MCP module lands.

### 2. Open standards first

**Choice:** use what already has a standard unchanged (Agent Skills `SKILL.md`, `AGENTS.md`, Agent Plugins `mcp.json`) and only define our own format for what doesn't (hooks with generic events, subagents, commands), in a small `atlana.yaml` per pack.

**Why:** an Atlana pack stays useful without the CLI (the skills work in any compatible tool), avoids lock-in and reduces what we have to maintain. The schema is JSON Schema 2020-12 and is embedded in the binary, so the published schema and the validated one are the same file.

**Consequence:** `apiVersion: atlana/v1alpha1` signals that our own format may still change. It becomes `atlana/v1` once hooks and subagents are implemented in at least two agents.

### 3. Lockfile

**Choice:** an `atlana.lock` in JSON (`~/.config/atlana/` in the user scope, the project root in the project scope) with pack, version, source, agent, module and the `sha256` of each generated file.

**Why:** it's what makes `status` (ok/edited/missing) and `uninstall` exact. With the hash, Atlana knows what's its own **and** whether someone edited it later: it only updates or removes its own untouched files; the rest becomes a conflict or a warning.

**Alternatives:** marking files with comments (doesn't work in every format and pollutes the content) or scanning directories and comparing with the pack (can't tell a user's file from ours).

### 4. Plan before applying

**Choice:** `install` and `uninstall` first compute a pure plan (create, update, unchanged, remove, conflicts, notes) without touching the disk, print it, and only then apply it: with a confirmation in the terminal, `--yes` in CI, or nothing with `--dry-run`. A conflict blocks the whole apply.

**Why:** the CLI writes into other tools' config directories; the user needs to see exactly what will change. Separating the plan from its execution also makes adapters easy to test (the plan is data, not a side effect) and paves the way for `diff`/`update`.

## Consequences

- Adding an agent = one file in `internal/adapter/` + tests with a fake HOME.
- The next modules (rules, MCP, hooks) come in as new kinds of action in the same planner (e.g. JSON merge with an ownership marker), without changing the plan → apply → lock flow.
- Atomic writes (temporary file + rename) for files and for the lock.
