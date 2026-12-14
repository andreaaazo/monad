---
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
name: implementa
description: Implement what was agreed in this conversation, and nothing else, then check it.
argument-hint: "[changes to what was agreed]"
disable-model-invocation: true
---

Implement what was agreed in this conversation, following `monados/CLAUDE.md` and
the list under "Design Characteristics" in `monados/README.md`. This is the
explicit request to edit the files of monados. Answer in Italian.

Changes to what was agreed, if any: $ARGUMENTS

- List the files you will touch, then go on without waiting.
- Do only what was agreed. Report anything else you find at the end, without
  touching it.
- If an agreed point does not hold, or breaks a principle or a design
  characteristic, stop on that point and say why. Finish the others.
- Include the tests of the slice, the generated documentation, and
  `monados/CLAUDE.md` when a decision changes.
- Run virtual machines headless only. Do not commit.
- Finish with `task check` and `task test:unit`. Report their real result, what
  you verified, and what you did not.
