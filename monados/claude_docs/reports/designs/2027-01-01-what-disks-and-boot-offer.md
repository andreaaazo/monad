<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of what disks and boot offer, 2027-01-01

- Skill: /progetta
- Commit read: `91ac2d14`; its lines again at `eda84fd7`. `I/` is `installer/program/internal/installation/`

## Summary

- Three read-only options, one word of `monad-boot`, and unit tests for the rest, in `boot`, `disks` and `installer/`.
- Level: full.

## Goals

The three type what the others own (S4, R15 of today's studies): one side changes, and the PC's tests stay green.

- G1: each row, changed on one side, is red in `task test:unit`.
- G2: `monad-disks status` advises no restart that drops a version its owner can still keep. Today it does, after a `nh os switch` refused at its last step (trial). The cure comes before, alone: `fix/no-restart-while-an-update-is-open`.
- G3: an absent program is never "nothing to say".

## Non-goals

- What adds more lines than it takes: one writer of the key stick (90 for 30), one reader of md's superblocks (100 for 77).
- One maker of the boot's keys (`I/install.go:440`, `core/vm.nix:49`), 35 for 45: again once `sbsign` is in.
- A start read back by the slice: the Go stays, a second reader, by GRUB's key.

## Choices

Drivers, by weight: 1, red on the PC; 2, one owner (principle 1); 3, no new one-way door (17); 4, the fewest parts (10).

### The rule

A judgement is asked of its owner's program. A value that never changes, as another version wrote or reads it, stays typed, and tested. One that may change goes by an option where a wire exists, else is tested.

**V**: writer and reader of one version. **P**: another version's, so published.

| Fact, owner | Typed again in | Kind | Becomes |
| --- | --- | --- | --- |
| 1 an update open, boot | `sets/restart.go:25,93,203`; `disks/greeting.nix:68` | V, on P files | `monad-boot left-to-type`, in place of that cure |
| 2 path of `monad-boot`, boot | `cmd/monad-disks/main.go:39`; `disks/greeting.nix:7` | V | `monad.boot.program` |
| 3 path of `monad-disks`, disks | `cmd/monad-boot/disks.go:82` | V | `monad.disks.program` |
| 4 `monad-boot-align-<n>`, boot | `sets/keep.go:33`; `sets/start.go:48` | V | `monad.boot.alignUnits` |
| 5 `monad.disks=`, `monad.disk=`, boot, whose menu starts other versions | `disks/arrays.nix:266` | P | test |
| 6 the roots, boot | `I/repair.go:26` | P | test |
| 7 `/run/monad-boot/*` and the lock, boot | `running.go:25`; `guard.go:39` | P | test, recorded |
| 8 `layout.json`, disks | `sets/missing.go:42` | P | test, recorded |
| 9 exits of `stays` and `missing-from`, each | `cmd/monad-disks/main.go:495`; `disks.go:90` | P | test |
| 10 files of a slot, boot | `I/starts.go:25,140` | V | test |
| 11 files of the boot's keys, boot | `I/install.go:36`; `I/enroll.go:58,218` | P | test |
| 12 table, size, `dd` of the stick, disks | `I/stick.go:20,23,121` | P | test |
| 13 the passphrase's letters; `MONAD_RECOVERY_KEPT`, disks | `I/passphrase.go:20`; `I/install.go:304` | P; V | test |
| 14 label, name, mounts of a server, disks | `iso/program.nix:52` | P | test |
| 15 `--newest`, 65; a mapper in `-<n>`, disks | `I/opened.go:31,35`; `I/causes.go:152` | V | test |

| Option | 1 | 2 | 3 | 4 |
| --- | --- | --- | --- | --- |
| Status quo | 24 facts of 54 held by nothing | no | yes | – |
| Options for all | yes | yes | yes | 12 options |
| Runner-up: tested names, no word | yes | `disks` judges by `boot`'s roots | yes | fewest |
| **The rule** | yes | yes | yes | 3 options, 1 word |

The runner-up is the cure that comes before, 20 lines. The word wins on 2: a copy must know the roots' names, their order and when they lie. It loses if `boot` never changes them.

Risk: a test reads the other side as text: it fails when it finds no value. Confirmation: each test, seen red.

### Who is asked, and what it says

`left-to-type`: one word, exit 0, `nothing`, `restart` or `command`; 70 when it does not read. Root gets what `stays` says. `status` runs as nobody, and `/run/monad-boot` is root's: to it, `nothing` when the version that runs is the last one written and a slot holds it, or started and not on trial; else `command`, and `status` sends to `sudo monad-boot status`.

- Each asks its own version's program, by store path. Runner-up: the one that started, which wrote what it reads; the word is then published, and an older one answers 64. Ours loses after a rollback by hand, when an older program reads a newer guard's files, as the greetings do: row 7.
- Rejected: a file of what waits, for all: 3.

## Conflicts

- Orthogonal against Essential: what cannot change stays typed.

## Pre-mortem

- Someone changes both sides of a P row: 7, 8 are recorded.
- `left-to-type` and `stays` part: one function gives both.
- A role hands no program over: with sets declared, the build fails.

## Doors and blast radius

- Two-way, on servers: if wrong, `status` and the login advise badly. P rows are published already: a change adds a form, and keeps the first for good.

## Surface

- None: the word needs no right.

## Data and code

- None.

## Tests

- Go, as root and as nobody:
  - `command`: tested; refused once the profile moved; the version before the last, tested; one that no disk took; on trial.
  - `nothing`: gone back, by a restart or with none; an older entry of the menu; kept while another waits (root: `restart`).
  - Root `restart`, nobody `command`: waits on trial; its guard dead.
- nix-unit: 2 to 4 in each slice; 5, 9 in `tests/`, as the greetings; 6, 10 to 15 in `installer/`. 10 reads what `seal.sh` writes: red on one more.
- CI alone: `update-restarted`, `installer-server`, `installer-repair`.

## Plan

| | Rows | Lines |
| --- | --- | --- |
| 1 | 1 to 3, 7, after that cure: `next.go`, `menu.nix`, both `options.nix`, `roles/base.nix`, `restart.go`, `disks/greeting.nix`, `layout-file.nix` | 300 |
| 2 | 4, 5, 8, 9; `start.go:48` names the units | 200 |
| 3 | 6, 10 to 15: `installer/program/tests.nix`, `iso/tests.nix` | 200 |

- Each green and reverted alone. An older version ignores new fields of `layout.json`, and is asked what it was.
- 1 and 2 wait for the works open in `boot` and `roles/base.nix`, 2 for `fix/steps-outlive-a-closed-pipe`, 3 for `fix/installer-fails-closed`. An ADR of the rule, with 1.

## Rollout

- `nh os test`, then `nh os switch`. Check: `left-to-type` says `nothing` once confirmed. Back: `nh os rollback`.

## To decide

- None: the manager session approved the rule.

## Independent design

- It took five options away: what cannot change needs a test, no wire. It wanted no word, and one writer of the stick.

## Independent critique

- Level: full, because the change is in critical parts.
- Critic: `.claude/agents/critic.md`.
- Count A: 6 findings: 6 accepted, 0 rejected, 0 to decide. Count B: 9 findings: 9 accepted, 0 rejected, 0 to decide.
- A1, blocking, and B1: to nobody, the older slot tested by hand read `nothing`. Now only the last version written counts; a state of its own.
- A2: the boot names a version before a disk takes it. A slot must hold it too; a state of its own.
- A3, B2: "never" was broken by three states. G2 names what it forbids, and the word's readings are said.
- A4, B3, B4, B5: one word for three writes of the stick, with no words, no refusals, and more lines than it took. Dropped: row 12 is a test, and the fourth increment is gone.
- B6: who types `stays` and its exits was denied. Row 9 names it, with a test.
- B7: no owner, no promise. In the table, and in "Doors and blast radius".
- B8: no place for a test of two slices. `tests/`, as the one of the greetings.
- B9: 1367 words. Cut.

## Sources

- nh 4.5.2, `nixos.rs:249-322`; a Go trial of `status` on a false server, 16 states.
- ADRs 0142, 0147, 0151, 0156, 0170, 0245.
- Not verified: the lines of each increment.
