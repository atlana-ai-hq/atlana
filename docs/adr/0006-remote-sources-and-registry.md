# ADR 0006: Remote sources through the user's git, and a local registry

- Status: accepted
- Date: 2026-11-27

## Context

The PRD's F10 (registry, the first slice of the Hub) asks to install packs from `github:owner/repo//path`, including private repos (dotfiles, personal packs), with no hosted service and no token in the repository. The Hub PRD also asks for a local registry that only shows private projects when the user has access.

## Decision

- **The user's git is the transport.** `internal/source` runs the `git` binary: HTTPS first, then SSH. If `gh` is on the PATH, `gh auth git-credential` is **added** to the existing credential helpers (it doesn't replace them). `GIT_TERMINAL_PROMPT=0` and `ssh -o BatchMode=yes` ensure the CLI never hangs asking for a password.
- **A cache, not loose copies.** Each repo is cloned once into `~/.cache/atlana/sources/github/<owner>/<repo>`, updated with `fetch` and set to the requested commit (`checkout --detach`). The lock records the source with the exact commit, so `status` and audits know where each file came from.
- **The cache is the only write before the plan.** Fetching the source writes to the cache even with `--dry-run`, because the pack has to be read to become a plan. The agents' folders stay untouched until `Apply`.
- **Registry = a local `hub.yaml`** (`kind: HubRegistry`): name, source (just the repo) and `visibility`. `list` tests private projects with `git ls-remote` and hides the unreachable ones. Unknown fields are an error, so there's nowhere to store a token.
- **Resolution in `install`:** `github:` source → local path → registry name.

## Alternatives

- **GitHub API and tarball:** avoids depending on the `git` binary, but needs its own token for private repos, against "no token".
- **A Go git library (go-git):** a big dependency, and it would still have to reproduce the `gh` and SSH authentication the user already has set up.

## Consequences

- `git` must be installed for remote sources (local paths keep working without it).
- `${PLUGIN_ROOT}` for MCP servers of remote packs points to the cache. Updating the cache (another `install` of the same repo at another commit) changes the files the server uses; reinstalling the pack makes everything consistent again.
- GitHub only for now. Other hosts come as another prefix (`gitlab:`…) in the same `Fetcher`.
