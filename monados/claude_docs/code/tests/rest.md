<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The memory at rest

What a cloud server may keep in use with nobody in it: `LIMIT` of `tests/rest.py`.

## How it works

- `test:host` enters the host of 2 GiB, the least that any role supports, leaves a unit of systemd that reads the memory after
  180 seconds, and goes: no login is counted. It reads before any other step: a build would wake `nix-daemon`.
- In use: what a program could not have, by the count and the command of `task bench:server`
  (`claude_docs/code/roles/server.md`); unit tests compare both.
- Green or red, it logs the figure, the kinds of memory and the five largest programs: a growth of `Slab` or `Percpu` is the
  kernel's, of `AnonPages` a program's.
- 267 MiB is **provisional**: the 260 measured after the cures of 2027-01-01 on a machine of two processors, where this one has
  four, and a margin of 7. The figure to keep is the worst of six runs here, and 7.
- An equal NixOS of two processors read 228 to 230 on three models of processor of the runners: if this machine moves more, the
  six runs say it.
- A nixpkgs update may trip it: see what grew, then take it away or write the new limit.
- Why here: it is red before the merge, where a change of a host runs its test, and it sees what NixOS itself gains.
  `bench:server` runs after the merge, and holds the gap from a plain NixOS, 124 to 127 MiB, under 136: a growth of both
  passes.

## Open points

- The processor at rest has no limit on the cloud: `bench:server` holds it at 1% for what the servers share.
- A growth under 7 MiB passes.
- The weekly `nh-clean` may fall in the three minutes, Monday at 00:00: run it again.
- `core/vm-test/machines.nix` gives the cloud its 2048 MiB: with another number the reading is skipped, and no test says so.
