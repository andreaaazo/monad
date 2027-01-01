<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0273. mise installs every module, and one script of the root judges each lock

- Status: Accepted
- Supersedes: 0111
- Date: 2027-01-01
- Area: `scripts`, `ci`
- Decided by: the session `manager-monados`, which the user delegated

## Context

- Twelve copies, 2,051 lines, held equal by ADR 0111, which never weighed mise's own commands. No test ran four of the
  `lock`: they could say "not in line" and end green.
- An audit of this day said that `mise lock --check` answers as the script does: it had tried a moved tool alone.
- Armorer, outside this work, keeps its two. Each module keeps its `mise.toml` (the user decided, its ADR 0026).

## Drivers

1. A lock out of line is red, and the message cures it (principle 11).
2. The native way first (principle 8).
3. One source, few lines (principles 9, 10).

## Options

On mise 2026.12.16, which CI pins, in the root and each module (trial):

| Option | 1. What stays green | 2 | 3, lines |
| --- | --- | --- | --- |
| Status quo | a version edited by hand, once `task lock` ran | no | 2,051 |
| A. `mise install --monorepo`; one `lock DIRECTORY` that locks again in a copy, and compares | nothing of these | the install | 620 |
| B. `mise lock --check` in each Taskfile | a tool taken out, a version edited, a URL missing, a tool nobody pins | yes | 490 (inferred) |
| C. `mise lock --dry-run` | all: it exits 0 | yes | as B |

None sees a changed URL, checksum or provenance; an install into an empty home, as CI's then is, refuses the first two.

## Decision

- Chosen: A. `../scripts/bootstrap --monorepo` installs the tools of each of `config_roots`. `../scripts/lock` takes the
  frame and the pinned Nix of `../tools/checks/`. `../Taskfile.mise.yml` calls both, so each module keeps its three tasks.
- It refuses a version that is not the one pinned: `mise lock` keeps it, and a locked install puts it.
- The flake too is locked again in the copy, by `--output-lock-file`: `--no-update-lock-file` is green on a node that
  nothing uses, which a plain `nix flake lock` leaves there (trials).
- It loses to B on 2 and 3, for 1. `bootstrap` of a module now installs every module.
- It wins on "`lock` stays a copy" of ADR 0174. A two-way door.

## Rejected

- Status quo: 1 and 3.
- B and C: 1.
- To lock again from nothing: the graphs of the PyPI tools differ each time (trial).
- One lock for all, `[monorepo] lockfile = true`: the user's word. mise makes it the default from 2027.6.0, so
  `lockfile = false` stays written in `../mise.toml`.

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A task judges another folder, or writes in place of checking | a rule on the shared tasks and each module's | `../tools/maps/scripts/test_docs.py` |
| The script ends green on a red | it runs whole with a false mise and Nix, as that of Armorer | `../scripts/test_mise.py` |
| A provenance taken out by hand passes, as before | accepted | none |

## Confirmation

- `docs:check` in `task check`; `test_mise.py` in `task test:unit`.

## Critique

- Two critics, 13 findings. The strongest, blocking: a `flake.lock` edited by hand was green, by `--no-update-lock-file`.
  Accepted.

## Revisit when

- `mise lock --check` refuses a version that the request does not name, and an entry that nothing asks.
