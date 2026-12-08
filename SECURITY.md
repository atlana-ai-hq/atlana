# Security policy

Atlana writes into AI agents' configs and installs hooks that run commands on your machine, so we take security reports seriously.

## Reporting a vulnerability

Please **don't open a public issue**. Report it privately through GitHub: [Report a vulnerability](https://github.com/atlana-ai-hq/atlana-station/security/advisories/new).

Include what you found, how to reproduce it, and the impact you expect. We'll reply as soon as we can, keep you updated while we work on a fix, and credit you in the advisory unless you'd rather stay anonymous.

## Supported versions

Only the latest release gets security fixes while Atlana is at v0.x.

## Scope

Examples of what we want to hear about:

- An install or uninstall that writes, overwrites or deletes a file outside its plan, or a file not recorded in the lock with the same hash.
- A pack that can write outside the agent's folders (path traversal, symlinks).
- A way for a pack to put a secret value into an agent's config.
- The hook dispatcher allowing a call that an installed hook denied.
