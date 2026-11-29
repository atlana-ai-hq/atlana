#!/bin/sh
# Gets on stdin: {"event","agent","tool","path","command","prompt","cwd"}.
# Exiting with 2 denies the action; the message on stderr goes to the agent.
echo "Only the user edits files in .plan/. Propose the change instead of applying it." >&2
exit 2
