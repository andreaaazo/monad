---
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
name: revisiona
description: Review code of monados against its principles, looking for workarounds, unverified options and drift, without changing files.
argument-hint: "[path or slice, empty for the uncommitted changes]"
disable-model-invocation: true
---

Review this against `monados/CLAUDE.md` and the list under "Design
Characteristics" in `monados/README.md`:
$ARGUMENTS

If nothing is named above, review the uncommitted changes. Do not modify files.
Answer in Italian.

First read both of them, then look for:

- a workaround where a native mechanism exists;
- an option that is deprecated, or not verified in the pinned nixpkgs;
- a principle or a design characteristic that is broken, or in conflict with
  another: name it;
- a missing test, or documentation and `CLAUDE.md` out of line with the code.

For each problem give `file:line`, what breaks in practice, the fix, and how
serious it is. If there is none, say so in one line, without filling.

Finish with "pronto" or "non pronto", and what you could not verify.
