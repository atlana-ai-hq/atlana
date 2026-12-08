---
name: atlana-create-moon
description: Creates a moon (a moons agent config) with atlana and can save a copy in the user's packs repo. Use when the user asks to create, make or set up a moon.
license: MIT
metadata:
  pack: authoring
  version: "0.1.0"
---

# Create a moon

## Steps

1. Ask for the moon's name, a one-line purpose, at least one task and the provider (claude, grok, opencode, openai, gemini, openrouter or local). Optional: model, auth (`subscription` or `api_key`), endpoint (only for `local`), budget (`--budget`, max tokens per session) and context size (`--max-tokens`).
2. Run `station new moon <name> --provider <provider> --purpose "<purpose>" --task "<task>"`. Repeat `--task` for each task. Add only the flags the user gave: `--model`, `--auth`, `--endpoint` (local only), `--budget`, `--max-tokens`. Do not invent other flags; check `station new moon -h` if unsure.
3. Run `station validate .moons/moons/<name>`. If it fails, fix it with atlana (for example rerun `station new moon` with `--force`) and validate again.
4. Offer to save a copy (below), with the destination `moons/<name>/`.
5. Tell the user the next steps: `moons login <provider>`, then `station moons` (or `moons`).

## Save a copy

Do these steps after the files are created and valid.

1. **Ask:** "Save a copy in your packs repo too?" Do nothing more without a clear yes.
2. **Choose the repo:** run `station registry list --json`. It prints `[{name, origin, visibility, access, path}]`. Keep only the entries with a `path`.
   - None: tell the user to add one with `station registry add <name> github:you/packs --path <dir>`, then stop.
   - One: confirm it with the user.
   - Several: ask which one.
   Below, `<path>` is that entry's `path` and `<dest>` is `moons/<name>/`.
3. **Check the repo** before writing:
   - `git -C <path> status --porcelain` must print nothing. Otherwise stop and say why. Never stash or commit someone else's changes.
   - `<path>/<dest>` must not exist. Otherwise ask the user. Never overwrite.
4. **Branch:** note the current branch (`git -C <path> branch --show-current`), then run `git -C <path> switch -c atlana/moon-<name>`. If the branch exists, ask for another name.
5. **Copy** only the files you created into `<path>/<dest>`. Then run `station validate <path>/<dest>`. If it fails: delete the copy, switch back to the previous branch (`git -C <path> switch <previous>`), delete the new branch (`git -C <path> branch -D atlana/moon-<name>`) and report the error.
6. **Scan:** if the entry's `visibility` is `public`, run `station scan <path>/<dest>` before the commit. If it reports a match, show it to the user, then undo as in step 5 (delete the copy, switch back, delete the branch). Do not commit.
7. **Commit:** `git -C <path> add <dest>` (that folder only), then `git -C <path> commit -m "feat: add moon <name>"`. Use the user's own git identity. No co-author lines.
8. **Report** the branch, the files, and the push command for the user to run: `git -C <path> push -u origin atlana/moon-<name>`. Never push.

## Rules

- Use atlana commands to write moon files. Never write a moon.yaml by hand.
- Never read or print credentials, and never run `moons login` for the user.
- Every command goes through your normal approval. Ask for no extra permissions.
- Run `station scan` before the commit when the home repo is public, and stop on a match.
- Never push and never open pull requests.
