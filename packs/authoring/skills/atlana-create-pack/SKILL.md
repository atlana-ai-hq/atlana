---
name: atlana-create-pack
description: Creates an atlana pack (atlana.yaml plus chosen skills) and can save a copy in the user's packs repo. Use when the user asks to create, make or start a pack.
license: MIT
metadata:
  pack: authoring
  version: "0.1.0"
---

# Create a pack

## Steps

1. Ask for the pack name (lowercase, dashes), a one-line description, the visibility (`private` by default, or `public`) and which existing skills to include.
2. Write `<name>/atlana.yaml`:

   ```yaml
   apiVersion: atlana/v1
   kind: Pack
   name: <name>
   version: 0.1.0
   description: <description>
   visibility: <visibility>

   modules:
     skills: [<skill>, ...]
   ```

3. Move or copy the chosen skills to `<name>/skills/<skill>/` (ask which one the user wants).
4. Run `station validate <name>` and fix any error.
5. Offer to save a copy (below), with the destination `packs/<name>/`.

## Save a copy

Do these steps after the files are created and valid.

1. **Ask:** "Save a copy in your packs repo too?" Do nothing more without a clear yes.
2. **Choose the repo:** run `station registry list --json`. It prints `[{name, origin, visibility, access, path}]`. Keep only the entries with a `path`.
   - None: tell the user to add one with `station registry add <name> github:you/packs --path <dir>`, then stop.
   - One: confirm it with the user.
   - Several: ask which one.
   Below, `<path>` is that entry's `path` and `<dest>` is `packs/<name>/`.
3. **Check the repo** before writing:
   - `git -C <path> status --porcelain` must print nothing. Otherwise stop and say why. Never stash or commit someone else's changes.
   - `<path>/<dest>` must not exist. Otherwise ask the user. Never overwrite.
4. **Branch:** note the current branch (`git -C <path> branch --show-current`), then run `git -C <path> switch -c atlana/pack-<name>`. If the branch exists, ask for another name.
5. **Copy** only the files you created into `<path>/<dest>`. Then run `station validate <path>/<dest>`. If it fails: delete the copy, switch back to the previous branch (`git -C <path> switch <previous>`), delete the new branch (`git -C <path> branch -D atlana/pack-<name>`) and report the error.
6. **Scan:** if the entry's `visibility` is `public`, run `station scan <path>/<dest>` before the commit. If it reports a match, show it to the user, then undo as in step 5 (delete the copy, switch back, delete the branch). Do not commit.
7. **Commit:** `git -C <path> add <dest>` (that folder only), then `git -C <path> commit -m "feat: add pack <name>"`. Use the user's own git identity. No co-author lines.
8. **Report** the branch, the files, and the push command for the user to run: `git -C <path> push -u origin atlana/pack-<name>`. Never push.

## Rules

- Use atlana commands to write moon files. Never write a moon.yaml by hand.
- Never read or print credentials, and never run `moons login` for the user.
- Every command goes through your normal approval. Ask for no extra permissions.
- Run `station scan` before the commit when the home repo is public, and stop on a match.
- Never push and never open pull requests.
