# ADR 0018: English first, with Brazilian Portuguese messages by locale

- Status: accepted
- Date: 2026-11-28

## Context

Atlana started as a personal project written in Portuguese: CLI messages, code comments, tests, the spec, the guides and the ADRs. With the public launch, most people who find the repository read English, and a plan that prints `Plano: Instalar hello@0.1.0 (escopo user)` looks like a tool that isn't for them.

## Decision

- **English is the source language.** Code, comments, tests, the spec, the guides, the ADRs and `AGENTS.md` are in English. The README, the spec and the authoring and migration guides keep Brazilian Portuguese copies (`*.pt-BR.md`) that point to the English version as the reference.
- **CLI messages in English by default, in Portuguese by locale.** `internal/i18n` translates each message: the English text written in the code is the key of the pt-BR catalog (`internal/i18n/pt_br_*.go`), and a missing entry falls back to English. The language comes from `ATLANA_LANG`, then `LC_ALL`, `LC_MESSAGES` and `LANG`, like most Unix tools; a value starting with `pt` means Portuguese.
- **No new dependency.** A map and `fmt` are enough for one extra language; `x/text/message` would need its own catalog generation.
- **Files written into agents are always in English** (generated rules, the OpenCode plugin, the Codex prompt prefix, the generated plugin README). Their hashes go into the lock, so they can't depend on the locale of whoever ran `install`.
- **Tests keep the catalog honest.** `TestCatalogCoversCode` scans the source for messages passed to `i18n.T`, `Sprintf`, `Errorf`, `New`, `Sentinel` and the helpers that wrap them, and fails if one has no translation. `TestCatalogKeepsVerbs` checks that both texts have the same format verbs in the same order.

## Alternatives

- **English only:** simpler, but drops the people the project started with.
- **gettext-style `.po` files:** standard, but needs tooling to extract and compile, and a dependency to read them.

## Consequences

- Reinstalling a pack shows `update` for the generated files whose text changed (e.g. the Codex prefix and the Cursor `.mdc` description). They're atlana's own files in the lock, so the update is safe.
- A new message needs a catalog entry in the same PR; the test says which one is missing.
