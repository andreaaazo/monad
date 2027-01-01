<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the place of each file, 2027-01-01

- Budget: 1500 words (the manager session, delegated by the user, 2027-01-01)
- Skill: /progetta
- Commit read: `22febc05`

## Summary

- The structure of today wins: of the moves weighed, two small tests move, and no folder.
- What costs is the wiring: a built test goes in three lists outside its slice, and will go in one. A test will hold that no slice imports another.
- Level: full.

## Goals

Is each file where the principles and the work want it? An area is a slice or a top folder.

- G1, found by name: for 50 past changes, given by title and the bare tree, three guesses hit an area in 50, a file in 41, every area in 29. The reader knew the map of `CLAUDE.md`.
- G2, few places: the median change touches 2 areas; 5 at the 90th percentile.
- G3: no production file of a slice imports another's. True, and held by nothing.
- G4: a new slice costs 3 lines elsewhere at least (`awake`), 7 with a built test and one in a machine (`health`), then 5; a new role, 8 files, and 22 that taught the slices the cloud.

## Non-goals

- Faults of code, as the interface of `boot` and `disks`, or of names inside a slice: the reviews of those parts.
- The copy of the folder, one capability in `scripts/copy`, `flake-modules/copy.nix` and `modules/folder/`: no move cures it. The next design, after the works open there, makes it a command of `monad-folder`: away go 538 lines of Bash, the 42 that rebuild them for a machine, and the names of the copies written in two languages.

## Choices

Drivers, by weight: 1, the areas that a change touches (Modular); 2, one owner for each capability (Orthogonal); 3, found by its name (Transparent); 4, the paths to change (Essential). With no gain on 1 or 3 a move is not proposed: the request.

### Where the files live

Driver 1 is each move replayed on 467 commits, 1235 areas. What would make each win: ADR 0245.

| Move | 1 | The others |
| --- | --- | --- |
| Tests in machines in a layer; benchmarks in one | +113; −1 | 2: principle 4 |
| `layout`, `machine` of the installer in `disks` | +11 | 2: the installer's own |
| The programs of `disks`, `boot`, `folder` in one folder | +58 | 4: 171; they share no function |
| `disks` in two, workstation and server | +14 | 2: three files serve both |
| Folders inside a slice | 0 | a file for each topic (the user decided) |
| The Nix of `installer/program` in `iso/` | +12 | 2: `cloud` uses it |
| `server-nodes.nix` of `disks` in `tests/` | +6 | 2 for it: 8 tests of others use it; 4: 28 |
| `wide.*` of `boot` in `roles/` | 0 | 2 for it: it tests a role; 4: 16 |
| `core/vm*` in a folder of its own | +9 | 2 for it: 280 of 366 lines, for `task run`; 4: 18 |
| `scripts/copy`; `secrets/`; `clocks/` in their slices | 0; +4; 0 | 2 for it; 4: 36, and their frame stays |
| `installer/memory` as `installer/cloud` | 0 | 3: first guess under both names; 4: 14 |
| The tests of `internal/sets` beside it | 0 | 3: 20 of 22 have the name of their file |
| Three of `../scripts/ci/`, by monados alone | −6 | 4: 34, in the pipeline |
| **`test_folder.py` in `tests/`, `test_lost_pc.py` in `installer/`** | −4 | 3: the first is named as a script it does not test; 4: 6 |

- The rest of the root stays: GitHub reads its files there, `tools/checks/` serves armorer too, `tools/maps/` writes the root `CONTRIBUTING.md`.
- Depth: the 148 files five folders deep or more are all of a Go program.
- Ten of these files, looked for by what they do: all in three guesses, in both trees.
- Three rows lose with 2 on their side: accepted, as nothing measured is gained.

Risk: six weeks of history say little; none proves otherwise. Confirmation: the third choice. Critique: A3, `wide.*` had no price.

### One list of the built tests

The 13 commits that added a `*-test.nix` wrote `flake-modules/tests.nix` 13 times, `scripts/test/unit` 12, `test_unit.py` 8. `scripts/test/unit` changes most of all, 58 times, 18 only for that. In one night the lists cost four reds before CI, each in another session (seen by the manager session).

| Option | 1, files outside the slice | 4 |
| --- | --- | --- |
| Today | 3 | – |
| `test_unit.py` reads the script | 2 | 2 files |
| **The fault beside the wiring, the names from the packages** | 1 | 5 files (trial) |
| The fault in each test | 1 | 28 files, 1649 lines |
| An index in each slice | 0 | 10 files, 113 lines more (trial) |
| A module of flake-parts in each slice | 0 | flake-parts enters `modules/` |

- It wins on 1 over the second, its runner-up; on 4 over the others.
- Trial: the same 29 builds and derivations. With a test that does not parse, the names and the others still evaluate.

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A test out of the wiring runs nowhere | each `*-test.nix` on the disk is in a list | unit test |
| A long one starts last | six by hand, as today | unit test |

Confirmation: those tests. Critique: A1, A2, B1 to B3 changed this choice.

### The imports held by a test

| Option | 2 | 4 |
| --- | --- | --- |
| Today | by reading | – |
| **Production `.nix`, in `tests/imports.nix`** | red on an import of another part, a path made of parts, a file of its own tests | 100 lines, 0.1 s (trial) |
| The tests too | the same | 12 exceptions, and each new one |

- Two exceptions, red once unused: `questions.nix` of the installer reads the contract, `modules/secrets/files.nix` the key of its trial.
- Risk: it reads paths, never options or commands; who reviews reads those.

Confirmation: itself; an import of `boot` in `disks` was named (trial). Critique: B4, B5, written in.

## Conflicts

- Orthogonal against Essential: Essential wins where nothing measured is gained.

## Pre-mortem

- A build runs nowhere, all green: the test reads the disk.
- The works open on the folder add to the old lists: the first work comes after them.
- The next audit weighs these moves again: ADR 0245.

## Doors and blast radius

- Three two-way doors, which reach the tests, never a machine.

## Surface

- None.

## Data and code

- None.

## Tests

All unit tests, on the PC and in CI.

| Test | Choice |
| --- | --- |
| `tests/builds-test.nix`: each `*-test.nix` in a list, each build with a fault, the six first; `test-host`, `test-iso`, `test-slice` started by their scripts | 2 |
| `test_unit.py`: each name is built; one that does not evaluate leaves the others | 2 |
| `tests/imports.nix`: the two crossings and no other; each fault named | 3 |

## Plan

1. **One list**, about 500 lines: `flake-modules/tests.nix` and `installer.nix` say each fault, `tests/builds.nix` gives `lib.builds`; `scripts/test/unit` and `test_unit.py` lose theirs.
2. **The imports**, about 150: `tests/imports.nix`, its line in `tests/default.nix`.
3. **Two tests**, about 20: `tests/test_template.py`, `installer/test_lost_pc.py`, a line of `ruff.toml`.

Each with its docs: `tests.md`, `flake-modules.md`, `scripts.md`.

## Rollout

- After the first, the log of `test:unit:programs` names the same 29 builds; one missing: revert.

## To decide

The manager session, on the user's delegation, said yes to each, as recommended: ADR 0245; works 1 and 2, after those of the folder; work 3.

## Independent design

- The same verdict. It found the two tests of work 3, which I had refused before the replay, and `test_ignored.py`: no area less.

## Independent critique

- Level: full, because the moves weighed are of critical parts.
- Critic: `.claude/agents/critic.md`.
- Count A: 10 findings: 10 accepted, 0 rejected, 0 to decide. Count B: 8 findings: 8 accepted, 0 rejected, 0 to decide.
- A1, B1, a build lost in silence: the test reads the disk.
- A2, B2, one broken test hid the others: only names are read.
- A3, `wide.*` had no price: given.
- A4, the root answered in part: the rest said.
- A5, G1 counted any hit: every area, 29 of 50, beside it.
- A6, names left out: `installer/memory` weighed.
- B3, the size of a prototype not formatted: measured again, and the choice changed.
- B4, an interpolated path, or the tests of the slice, hid a crossing: both refused.
- B5, exceptions denied: two, in the test.
- B6, three builds are run by scripts: today's check stays.

## Sources

- Files and history of `22febc05`, by `git` and Python; the trials by the Nix of the machine on the pinned nixpkgs, in a scratch clone; nixfmt 1.5.0.
- ADRs 0012, 0111, 0114, 0143, 0174, 0223, 0227; the reviews of today of the base, the slices and the installer.
- Not verified: the four reds; `test:unit` whole with the one list; what a reader with no map finds.
