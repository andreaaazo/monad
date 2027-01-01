<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0245. The structure stays but for two tests, and a test holds the imports between the parts

- Status: Accepted
- Date: 2027-01-01
- Area: `monados`
- Decided by: the session `manager-monados`, by delegation of the user

## Context

- Three slices hold a program each, `scripts/` holds tasks and commands of an owner, some test machines serve two slices. Is each
  file in its place?
- The measures: `claude_docs/reports/designs/2027-01-01-the-place-of-each-file.md`.

## Drivers

1. Modular (principle 1): the areas, slices or top folders, a change touches.
2. Orthogonal (principle 1): one owner for each capability.
3. Transparent: a file is found by its name.
4. Essential (principle 10): the paths to change.

## Options

| Option | 1, on 467 commits | 2 | 3 | 4 |
| --- | --- | --- | --- | --- |
| Status quo | 1235 areas | no production import between slices | an area of 50 changes of 50 | nothing |
| **Two tests move** | 4 fewer | the same | the same | 6 paths |
| The moves below | from 6 fewer to 113 more | better in four | the same | from 14 to 171 |

## Decision

- Chosen: `scripts/test_folder.py` goes to `tests/`, `scripts/test_lost_pc.py` to `installer/`, and nothing else moves. A unit test refuses
  an import between parts in production files; a test may use the machines of another slice.
- Why it wins: 1 and 4. It loses on 2 in four places, where no move makes a change touch fewer areas.
- Details: `claude_docs/overview.md`, "The layers"; `claude_docs/code/modules.md`.

## Rejected

| Move | Loses on | Would win if |
| --- | --- | --- |
| Tests and benchmarks in layers apart | 1 | never: principle 4 |
| `layout` and `machine` of the installer in `disks` | 1 | they changed mostly with it |
| The programs of the slices in one folder | 1, 4 | two shared a package |
| `disks` in two slices | 1 | the files that serve both became options |
| The Nix of `installer/program` in `iso/` | 1 | `cloud` used none of it |
| `server-nodes.nix` of `disks` in `tests/` | 1, 4 | a third slice used it |
| `wide.*` of `boot` in `roles/` | 4 | the steps of `boot` were shared |
| `core/vm*` in a folder of its own | 1, 4 | a second part of `core/` read a slice |
| `scripts/copy`, `secrets/`, `clocks/` in their slices | 4, and 1 for `secrets/` | the copy became a command of `monad-folder` |
| `installer/memory` as `installer/cloud` | 4 | readers missed it |
| The tests of `internal/sets` beside it | 4 | they drove no command |
| Scripts of `../scripts/ci/`, for monados alone, here | 4 | a task called them |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Six weeks of history say little | the last column | a hope |
| The test reads paths, not options or commands | the review | a hope |

## Confirmation

- The unit test of the imports; until its work, none.

## Critique

- Two critics, 18 findings, all accepted. The strongest: no move could win on driver 1, then the files of a change; areas took their
  place, and the replay moved two tests.

## Revisit when

- The copy of the folder gets its design.
