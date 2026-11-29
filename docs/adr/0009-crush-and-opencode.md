# ADR 0009: Crush and OpenCode start with skills only

- Status: accepted
- Date: 2026-11-27

## Context

The old CLI (Bash) supported Crush and OpenCode, and the migrated personal packs need to install into them. Both read Agent Skills, but the rest of their configuration is changing:

- **Crush** (v0.98): the config became `crushrc`, a shell script, and `crush.json` is deprecated. The docs still call hooks "preliminary".
- **OpenCode**: the V1 and V2 formats differ exactly in what Atlana needs to write. MCP servers go in `mcp.<name>` or in `mcp.servers.<name>`, and agents use a `tools` map or a `permissions` list. JS plugins play the role of hooks.

## Decision

- Both adapters install **skills** only, in the paths both versions document:
  - **Crush:** `$CRUSH_SKILLS_DIR` or `$XDG_CONFIG_HOME/crush/skills` (default `~/.config/...`), and `.crush/skills` in the project.
  - **OpenCode:** `$XDG_CONFIG_HOME/opencode/skills` and `.opencode/skills`.
- **Detection:** by the binary or by the config directories. For OpenCode, `~/.opencode` (from the official installer) also counts.
- **What's left out:** rules, MCP, subagents and hooks are refused with the unsupported-module message. Atlana doesn't edit the user's shell script, or a config whose format depends on the installed version.

## Consequences

- The lock, `status` and `uninstall` work as for the other agents.
- Next steps:
  - **OpenCode:** detect the format version and write MCP and agents in the right shape, merged with ownership in the lock, as in ADR 0004.
  - **Crush:** generated `crushrc` lines to paste, or an included file, if Crush starts accepting `source` of a file of its own.
