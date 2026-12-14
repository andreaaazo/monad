---
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
name: consegna
description: Prepare the commit message, the pull request body and the commands to ship the uncommitted changes, without running them.
argument-hint: "[context for the pull request]"
disable-model-invocation: true
---

Prepare the uncommitted changes to be shipped. Answer in Italian.

Context, if any: $ARGUMENTS

Do not commit, push or open pull requests: the user runs the commands.

1. Read the current branch and `git status`. Report the changes that do not
   belong here.
2. Run `task check`, `task lint:commits`, `task lock:check` and
   `task test:unit`. If one fails, stop and say why.
3. Write one commit: a single header line that follows `CONTRIBUTING.md`. No
   body, no co-author and no mention of Claude, in the pull request either.
4. Fill in `.github/PULL_REQUEST_TEMPLATE.md` in a file outside the repo, and
   give its absolute path.
5. Give two blocks of commands for zsh. The first ends with the pull request
   open. The second, for when the checks are green, does the squash merge, goes
   back to `main`, pulls, and deletes the branch.

If it takes more than one pull request, say in which order they go, and what to
wait for between them.
