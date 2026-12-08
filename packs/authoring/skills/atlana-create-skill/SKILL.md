---
name: atlana-create-skill
description: Creates an agent skill (skills/<name>/SKILL.md) inside an atlana pack and can save a copy in the user's packs repo. Use when the user asks to create, write or add a skill.
license: MIT
metadata:
  pack: authoring
  version: "0.1.0"
---

# Create a skill

## Steps

1. Ask for the skill name (lowercase letters, digits and dashes), a one-line description that says when to use it, and the instructions.
2. Find the pack it belongs to:
   - If the project has an `atlana.yaml`, use that pack.
   - Otherwise ask the user to pick a pack, or offer to create one first (the **atlana-create-pack** steps: write `<pack>/atlana.yaml` with `apiVersion: atlana/v1`, `kind: Pack`, `name`, `version: 0.1.0`, `description`, `visibility`).
3. Write `<pack>/skills/<name>/SKILL.md` with frontmatter `name` and `description`, then the instructions. Add `<name>` to `modules.skills` in `<pack>/atlana.yaml`.
4. Run `station validate <pack>` and fix any error.
5. Offer to save a copy (below), with the destination `packs/<pack>/skills/<name>/`. If `packs/<pack>/` does not exist in the home repo, offer to copy the whole pack instead (destination `packs/<pack>/`).

## Save a copy

Do these steps after the files are created and valid.

1. **Ask:** "Save a copy in your packs repo too?" Do nothing more without a clear yes.
2. **Choose the repo:** run `station registry list --json`. It prints `[{name, origin, visibility, access, path}]`. Keep only the entries with a `path`.
   - None: tell the user to add one with `station registry add <name> github:you/packs --path <dir>`, then stop.
   - One: confirm it with the user.
   - Several: ask which one.
   Below, `<path>` is that entry's `path` and `<dest>` is `packs/<pack>/skills/<name>/`.
3. **Check the repo** before writing:
   - `git -C <path> status --porcelain` must print nothing. Otherwise stop and say why. Never stash or commit someone else's changes.
   - `<path>/<dest>` must not exist. Otherwise ask the user. Never overwrite.
4. **Branch:** note the current branch (`git -C <path> branch --show-current`), then run `git -C <path> switch -c atlana/skill-<name>`. If the branch exists, ask for another name.
5. **Copy** only the files you created into `<path>/<dest>`, and add `<name>` to `modules.skills` in `<path>/packs/<pack>/atlana.yaml`. Run `station validate <path>/packs/<pack>` too. Then run `station validate <path>/<dest>`. If it fails: delete the copy, switch back to the previous branch (`git -C <path> switch <previous>`), delete the new branch (`git -C <path> branch -D atlana/skill-<name>`) and report the error.
6. **Scan:** if the entry's `visibility` is `public`, run `station scan <path>/<dest>` before the commit. If it reports a match, show it to the user, then undo as in step 5 (delete the copy, switch back, delete the branch). Do not commit.
7. **Commit:** `git -C <path> add <dest>` (that folder only, plus `packs/<pack>/atlana.yaml`), then `git -C <path> commit -m "feat: add skill <name>"`. Use the user's own git identity. No co-author lines.
8. **Report** the branch, the files, and the push command for the user to run: `git -C <path> push -u origin atlana/skill-<name>`. Never push.

## Rules

- Use atlana commands to write moon files. Never write a moon.yaml by hand.
- Never read or print credentials, and never run `moons login` for the user.
- Every command goes through your normal approval. Ask for no extra permissions.
- Run `station scan` before the commit when the home repo is public, and stop on a match.
- Never push and never open pull requests.
