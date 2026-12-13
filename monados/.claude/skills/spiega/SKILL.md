---
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
name: spiega
description: Explain a file, an option or a concept of monados in plain words, with an example from this repo.
argument-hint: "[what to explain]"
disable-model-invocation: true
---

Explain this, in the light of `monados/CLAUDE.md` and the list under "Design
Characteristics" in `monados/README.md`:
$ARGUMENTS

Do not modify files. Answer in Italian, in 15 lines at most.

1. In one sentence: what it does, and what it is for here.
2. One complete and minimal example taken from this repo.
3. What would change without it.
4. Whether it is a best practice or a workaround, and what the usual alternative
   is.
5. Which principle or design characteristic it serves, if any.

Define every technical term the first time you use it.
