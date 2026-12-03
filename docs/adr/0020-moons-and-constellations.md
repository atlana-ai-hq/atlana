# ADR 0020: Moons and Constellations catalogues

- Status: accepted
- Date: 2026-12-03

## Context

atlana-moons runs moons (agents described by `moon.yaml`) and shares moons and packs through Constellations: catalogues in git repos (`constellations.json`), the public one being `atlana-ai-hq/constellations`. Catalogues take pull requests from forks, and GitHub gives no secrets to those, so their CI can only use public tools. atlana is public and released with checksums; atlana-moons is not.

## Decision

- **atlana validates moons.** `atlana validate` also finds `moon.yaml` folders and checks them against `spec/schemas/moon.schema.json` (moons/v1), the same file atlana-moons embeds, plus the provider rules and that the skills, scripts and pack MCP servers a moon names exist inside its folder. Whether its channels are declared depends on the project it is installed into, so that stays with moons.
- **`atlana constellations check`** validates a catalogue (`spec/schemas/constellations.schema.json`) and every entry: in-repo entries (`./path`) from the checkout, others downloaded with the normal source fetcher. It is what catalogue repos run in CI.
- **atlana installs packs from catalogues.** `atlana constellations search` and `atlana install <name>` read the catalogues in `ATLANA_CONSTELLATIONS` (default: the public one). An in-repo entry is pinned to the catalogue's commit. A moon entry is refused with a pointer to `moons add`: moons are run by moons.
- **No registry server.** Trust comes from pull requests, required checks and pinned commits; teams keep private catalogues in their own repos.

## Alternatives

- **A hosted registry:** accounts, moderation and uptime for a problem git already solves at this scale.
- **atlana installing moons too:** two tools would write the same moon folders and could disagree.

## Consequences

- The moon schema has two copies. atlana-moons' CI compares its copy with this one at the released atlana version.
- A failing catalogue stops search and install-by-name, so a lookup never silently falls back to another catalogue's entry of the same name.
