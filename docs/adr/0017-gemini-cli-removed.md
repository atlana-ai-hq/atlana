# ADR 0017: Gemini CLI removed; Antigravity takes its place

## Context

Antigravity, with its own CLI (`agy`), takes Gemini CLI's place and reads skills, rules, MCP, subagents and hooks in `~/.gemini/config` (ADRs 0013 and 0014). Keeping both adapters doubled the code and the tests, and Gemini CLI detection had to tell the two tools apart in the same `~/.gemini` folder.

## Decision

- The `gemini` adapter leaves `All()`, along with `atlana build`'s `gemini-extension` target. People who used Gemini CLI now use `--agent antigravity`.
- Packs that mention `gemini` in `targets.include`/`exclude` stay valid (the schema accepts any id), but the id installs nothing.
- Old `gemini` entries in `atlana.lock` can still be uninstalled: the files go as before, and the config items (MCP and hooks in `~/.gemini/settings.json`) become a note asking to remove them by hand, because without the adapter the file can't be edited safely.
- The older ADRs stay as they are, as a record.

## Consequences

`install --agent gemini` is now an unknown-agent error. Anyone with old entries should run `atlana uninstall <pack> --agent gemini` and reinstall with `--agent antigravity`.
