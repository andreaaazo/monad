---
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
name: progetta
description: Design a slice or a change of monados, with every option weighed, chosen or rejected, before any code is written.
argument-hint: "[what to design]"
disable-model-invocation: true
---

Design this, following `monados/CLAUDE.md` and the list under "Design
Characteristics" in `monados/README.md`:
$ARGUMENTS

Do not modify the repo. Run any trial in a scratch copy. Answer in Italian.

First read both of them, and the existing slice closest to this one.

Start from the complete list of the options NixOS offers for this topic, read
in the nixpkgs of `flake.lock`, and of the options of the program underneath.
Weigh all of them now: the user must not have to ask whether there is more.

Answer with:

1. The proposal in three lines, and where it goes in the structure.
2. The chosen options, in a table: option and value, what changes in practice,
   design characteristic it serves, source.
3. The rejected options, in a table: option, why not here, when it is usually
   the right choice.
4. The characteristics that conflict (for example Fast against Private), and
   which one wins.
5. What the host chooses in `host.nix`, and what stays fixed in the slice.
6. At most three decisions left to the user, each with your recommendation.
