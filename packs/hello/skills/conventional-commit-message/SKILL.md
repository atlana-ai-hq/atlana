---
name: conventional-commit-message
description: Writes commit messages in the Conventional Commits format from the staged changes. Use when the user asks to commit, or to suggest or review a commit message.
license: MIT
metadata:
  pack: hello
  version: "0.1.0"
---

# Conventional Commit Message

Write the commit message following [Conventional Commits 1.0](https://www.conventionalcommits.org/en/v1.0.0/).

## Steps

1. Read what goes into the commit (`git diff --staged`). If nothing is staged, say so and stop.
2. Pick **one** type:
   - `feat`: a new feature for users
   - `fix`: a bug fix
   - `docs`, `test`, `refactor`, `perf`, `build`, `ci`, `chore`: everything else
3. Pick a short, optional scope with the name of the main module or folder (`feat(cli): ...`).
4. Write the summary:
   - in the imperative mood ("add", "fix"), with no trailing period;
   - with at most 72 characters on the first line;
   - in the language the repository already uses for commits.
5. If the reason isn't obvious from the diff, add a body after a blank line explaining **why**, not what.
6. Breaking change: put `!` after the type (`feat(api)!: ...`) and add a footer `BREAKING CHANGE: <what changes for users>`.

## Examples

```text
feat(install): add --dry-run to the install command
```

```text
fix(lock): keep files the user edited on uninstall

Uninstall only compared the path. It now compares the sha256 recorded
in atlana.lock and keeps the file if it was changed.
```

## Don't

- Don't mix unrelated changes in one commit; suggest splitting them.
- Don't invent an issue, ticket or co-author that isn't in the context.
