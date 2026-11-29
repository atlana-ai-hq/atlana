# ADR 0011: Rules and hooks in OpenCode

- Status: accepted
- Date: 2026-11-27
- Complements ADRs 0003, 0005 and 0010

## Context

OpenCode has no rules folder it reads on its own (only `AGENTS.md`, which Atlana doesn't edit, per ADR 0003) and no shell hooks: hooks are JS plugins. Checked against the 1.18.31 binary:

- **`instructions`:** an absolute item expands the glob **only in the last segment** (`glob(basename, {cwd: dirname})`), so `…/atlana-pack/**/*.md` loads nothing. A relative item is looked up from the current directory, walking up to the project root.
- **Plugins:** those in `~/.config/opencode/plugins/` (and `.opencode/plugins/`) load when a session starts. 1.18 uses the V1 API: `tool.execute.before(input, output)`, with `input = {tool, sessionID, callID}` and `output = {args}`. A `throw` denies the tool.
- **Arguments:** `bash` gets `command`; `edit` and `write` get `filePath`.

## Decision

- **Rules:** each rule becomes a **flat** file in `atlana/atlana-<pack>/`. `docs/x.md` becomes `docs-x.md`, and a repeated name is an error.
  - **One item per pack** goes into `instructions`: the absolute path `…/atlana-<pack>/*.md` in the user scope, or `.opencode/atlana/atlana-<pack>/*.md` in the project, so the repo stays portable.
  - The item is owned in the lock (the `keys`, as in ADR 0004). The merge (`configmerge.ParseStringList`) only touches that item; the rest of the list and of the config stays as it was.
- **Hooks:** one generated plugin per pack (`plugins/atlana-<pack>.js`), recorded in the lock as a file of the pack. It calls `atlana hook dispatch --agent opencode --event … --dir … --pack <pack>`, and `--pack` makes the dispatcher run only that pack's hooks.
  - The hook scripts stay in Atlana's hooks directory (ADR 0005).
  - **Events:** `pre_tool` (exit 2 denies), `post_tool`, `session_start` (`session.created`) and `stop` (`session.idle`).
  - `prompt_submit` is left out, because the `chat.message` format wasn't verified.
- **Tools:** `bash` → shell; `edit`, `multiedit`, `patch` and `apply_patch` → edit; `write` → write; `read`, `glob`, `grep` and `list` → read.
  - Names with `_` that aren't native (`<server>_<tool>`) → mcp.

## Consequences

- The plugin depends on `atlana` at the recorded path. Reinstalling updates the plugin, and OpenCode must be restarted to load the change.
- `apply_patch` carries no `filePath`, so hooks with `match.path` don't match it, only `match.tool`.
- **Verified:**
  - The real OpenCode loads the generated plugins.
  - Called the way OpenCode calls it, the plugin denies `git push --force` and edits in `.plan/`, and allows the rest.
- **Not verified:**
  - An end-to-end tool call in a session with a model (it would need a paid call to the provider).
  - That the rules reach the prompt: OpenCode's `debug` doesn't show the loaded `instructions`.
