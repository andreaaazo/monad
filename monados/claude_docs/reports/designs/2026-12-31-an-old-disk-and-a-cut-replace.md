<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of an old disk and a cut replace, 2026-12-31

- Budget: 2400 words (the manager session, delegated by the user, 2026-12-31)
- Skill: /progetta
- Commit: `1b4debf2`; its code of the disks is that of `35a16b94`

A *leg* is the part of an array on one disk. Its *superblock* holds the number md gave it, the place of each number, and
a counter of its updates (`Events`); its *bitmap*, that counter at the last write of a whole mirror (`Events Cleared`):
here, its *last whole moment*. A *spare* has no place yet. A *half* wrote alone.

## Summary

- An old disk comes back by itself beside a disk with any number, by a fact that md writes and the rule never read, how
  far it went past its last whole moment, and by a record, in the system, of who was in the array. A spare cut before
  its place comes back too.
- A `replace` cut by a power cut is taken up by a unit at the next start. The other commands by hand of the two docs go.
- It lives in `modules/disks`. Level: full, a critical part. No one-way door.

## Goals

Once each disk of a mirror was put in later, or came back once, none comes back alone (ADR 0132). A `replace` that is cut
waits for someone.

| Goal | Met when |
| --- | --- |
| G1. An old disk comes back alone, whatever the numbers | `disks-spares`: a second return, beside number 2 |
| G2. No disk with the only copy of a write is written over | `go test`: random stories; `disks-spares`: the disk that went on alone and gave the number again |
| G3. A new disk cut before its place comes back alone | `disks-spares`: a cut there |
| G4. A cut `replace` ends with nothing typed | `disks-grown`, which cuts the power in the btrfs copy, and types the command again today |
| G5. No command by hand is left in `return.md` and `halves.md`, or its reason is there | "The points" |

The parts of the request:

- "The proof": holds. "Once all the others are back" proves nothing: the disk that shared the writes may be dead.
- "A disk still out wants a new one": no longer, since `keep`.
- "A replace that runs again by itself": holds, but for a cut while it formats: the passphrase is typed.

## Non-goals

- Which half is wanted: both wrote. `keep` stays.
- A disk that nothing proves: `status` names `keep`.
- A cut `join`, whose server stays whole; the losses that ADR 0129 accepts.

## Choices

Weights: Resilient 3 ("never lose data" is a constraint of the user), Essential 2 (principle 10), Native 1 (principle 8).
The matrices and the risks are in the ADRs.

### 1. What proves that a disk is merely old

It comes back when all of these hold:

1. **the record names it.** `/var/lib/monad-disks` keeps, for each array, the `Device UUID` of each leg it has: written
   by a start that finds the array whole, or with a leg that it lacks, and around each add, the legs that are out gone
   before it, the new one named after it. Missing, or with a leg in use that it does not name, it names nobody;
2. it lists a disk in use as active, by the number that this one has;
3. its counter is at most 1 past its last whole moment, and the last whole moment of that disk lies between the two.

- **Why it holds.** mdadm draws the UUID at each add (`write_init_super1`; VM): the array that runs had this very leg, and
  has added none since, so the number of the disk in use is still its own. The old disk could lose that one and give its
  number away only in three updates: a disk leaves, or a start writes without it; one is added; it takes a place
  (`md_update_sb`, `md_run`). At most two can merge, so at 1 it did not. Whole again with another, its moment would be
  past that of the disk in use (`bitmap_end_write`).
- ADR 0132 never compared the two counters of the old disk. On real md they stand 0 or 1 apart in 16 of 20 disks merely
  old, and 5 to 10 after a number was given again; the other 4, pulled within two seconds of a start or a copy, stay out.
- **Each fact has its stories.** With the three, none of 2000000 loses a write by such a disk, replaced disks declared
  again included; of 500000, 18 do without the record, 2111 without the limit, 2081 without 2, 319 without the moment
  between (`source/2026-12-31-an-old-disk-and-a-cut-replace/`).
- **Why it wins** over a list of ours on each leg: no format, so no one-way door. It loses on how many come back. Disks
  with nothing of their own that stay out, in 40000 stories of a server that writes:

| Disks, places | Today | This | The list |
| --- | --- | --- | --- |
| 2, 2 | 5638 | 2887 | 2547 |
| 3, 2 | 37406 | 33895 | 27827 |
| 3, 3 | 32392 | 30366 | 17307 |

- With two disks, as `r2d2`, it gives 89% of the list. ADR 0204.

### 2. What proves that a spare was never copied on

A spare that lists an empty place stays out, as a copy on it may have been cut (ADR 0129): so does the new disk of a
`replace` cut before its place. It comes back, with no look at those signs, when a disk in use

- has the number 0 or 1, and the spare lists it: the argument of ADR 0123; or
- was last written, before this start, at the same time and count: one update wrote both, so they were in one array to
  the end (VM, beside number 2 too). `/run/monad-disks-ran` holds it. Not when the start says that a clock was lost.

Neither lets back a spare with a write of its own in 280000 stories; of those left out for nothing, 90694 become 25961.
Left by hand: a spare that misses the first start after the cut, beside numbers above 1. ADR 0226, by which the second
fact went: once the stories had clocks that restart, it lost a write.

### 3. Who takes up a cut replace

- **The record**, in `/var/lib/monad-disks`: the old disk, the new one, and the PARTUUID of its start partition, random
  at each table. `replace` writes it once the disk is formatted and the passphrase is in, before any set takes the disk;
  it goes when the `replace` ends well.
- **The unit**, `monad-disks-replace`, `Type=exec`: with a record only, after the return; nothing waits for it. It runs
  `replace` without the table, the format and the questions: with the disk in no set yet, it opens first what the format
  would have opened.
  - A refusal (an update on trial, the turn of another, "right after a start"), or one of these that does not read: it
    stays up, and tries again each minute. Systemd never starts it again: a unit in `auto-restart` fails a version on
    trial (`faults.go`).
  - A step that fails, no room, one copy left: the unit fails, the record says so, no start takes it up again, and
    `status` gives the command.
- **ADR 0035** keeps the data unmounted until the owner acts: typing `replace` is that act. The `degraded` mount is
  private, under `/run/monad-disks`: no unit of the data starts before each copy is there.
- A record whose disk is gone, is not declared, or has another PARTUUID does nothing: `status` names it, with the `rm`.
- ADR 0205.

### 4. The start, and the place

- **A used disk of another server**, declared and not wiped, meets a restart before `join` can refuse it. When its
  counter is higher, the check of the unit calls our disks old, and the next rule takes the other array (read in
  `arrays.nix`). So the check looks at one array, by its UUID, and leaves out the fast legs of such a disk; `join` and
  `replace` name the `wipefs`, not a restart.
- **`md_fast` stopped by a cut**, between the update of one disk and of the other: "need all 2 to start it" (VM; none of
  30 cuts at random). With every fast disk here and answering, the start adds `--run`; the guard of the data still counts
  the places.
- **A disk back as a spare**, its place taken, asks for it itself: the return writes the record with no old
  disk, and the unit does what `--help` says to type today. Both copies stay until the new one is whole.

## The points

| Point of `return.md`, `halves.md` | How it ends |
| --- | --- |
| A disk still out once all the others are back | increment 1; else `keep`: nothing can prove more |
| A disk back becomes a spare until a `replace` | increment 4 |
| The start names no spare | a rule, held by `test-disks-arrays` |
| Two halves, one version, no turn | closed: neither is written over, `keep` |
| A `replace` cut before a spare is added again | that spare had a place: back beside number 0 or 1, else `keep` |
| A `replace` cut as its copy begins | increments 1 and 2 |
| A used disk declared; a cut as a disk enters `md_fast` | increment 3 |
| The ISO needs `AUTO -all`, and no spare | done: `installer/iso/hardware.nix`, `--newest` |

## Conflicts

Resilient beats the return: with three disks, most still wait for `keep`.

## Pre-mortem

1. *A half was written over*, by a story nobody told. So real md repeats the false history at each kernel.
2. *An update went back alone*, for the unit counted as failed. So a refusal waits inside it.
3. *The start took our array for a stranger.* So it compares the UUID of the legs chosen.

## Doors and blast radius

- Every increment is two-way: no format changes. A version from before leaves the disk out, and ignores both records.
- What a wrong proof erases does not come back: hence a record beside the counters.
- Reach: servers with two disks or more, none real.

## Surface

| Entry | Need | Threat | Test |
| --- | --- | --- | --- |
| `monad-disks-replace`, root: `CAP_SYS_ADMIN`, md and the mapper, its own mounts, no network | G4 | a false record: only root writes it | nix-unit, `replace_test.go` |

## Data and code

None.

## Tests

| Test | Level | Confirms |
| --- | --- | --- |
| `halves_test.go`: each fact at its edge, 2 past refused, which no story tells from 1; `stories_test.go`, `cut_test.go`: updates that merge, replaced disks that return, a seed that loses without each fact | unit | 1, 2 |
| `roll_test.go`: the record at a start and around each add, a cut between, missing, old; the two facts, a lost clock | unit | 1, 2 |
| `replace_test.go`: a cut after each command, then the record; each refusal, fault and record that does nothing; no unit of the data before each copy | unit | 3 |
| `test-disks-arrays`: a higher counter of another array; the fast disks all here, and one missing | build | 4 |
| nix-unit: the unit, whole, with no `Restart=` | unit | 3 |
| `disks-spares`, `disks-grown`, `disks-partner` | VM, CI alone | G1 to G4, 4 |

## Plan

| # | What | Files, in `modules/disks/` | Lines |
| --- | --- | --- | --- |
| 1 | choices 1 and 2; ADR 0204 | `program/internal/halves/`, `program/internal/sets/{return,join}.go`, tests, `layout-file.nix`, `vm-test/spares.py`, the help in `main.go`; docs `return.md`, `halves.md` | 850 |
| 2 | choice 3; ADR 0205 | `program/internal/sets/{replace,health}.go`, `main.go`, tests, `legs.nix`, `upkeep.nix`, `layout-file.nix`, `options.nix`, `tests/upkeep.nix`, `vm-test/grown.py`; docs `resume.md`, new, `status.md`, `program.md` | 450 |
| 3 | the start | `arrays.nix`, `arrays-test.nix`, `apart` of `program/internal/sets/join.go` and test, `vm-test/spares.py`; docs `choice.md`, `halves.md` | 200 |
| 4 | the place | `return.go` and test, `vm-test/partner.py`, the help; docs `return.md` | 150 |

- **Side by side**: 1, 2 and 3. 1 and 3 meet in `join.go`, `spares.py` and `halves.md`, 1 and 2 in `main.go` and
  `layout-file.nix`, each in lines of its own. 4 comes after 1 and 2.
- Other works: `main.go` and `options.nix` with the older key sticks; nothing in `modules/boot` or `modules/health`.

## Rollout

- A deployment. 1, 2 and 4 act at the next start; 3 changes the initrd: a restart.
- To look: `monad-disks status`; `journalctl --unit=monad-disks-return --unit=monad-disks-replace`.
- The signal to go back: a disk that `status` had set aside is copied over with no `keep`.

## To decide

Answered on 2026-12-31 by the manager session, which the user delegated:

1. The proof by the counters, or the list? Recommended: the counters. Yes, with no loss in any story; not the list.
2. A unit takes up the replace? Recommended: yes. Yes, never a format; a stale record does nothing and is named.
3. Increments 3 and 4? Recommended: yes. Yes.
4. The first rule, counters with every other disk back, lost a write in one story of 2000000: accept it? Recommended: yes.
   Answer: try a record of who was in the array first. It holds, and took the place of that condition.
5. Does the unit fit ADR 0035? Recommended: yes. Yes, with a test that no unit of the data starts before.

## Independent design

- `Plan` chose the list on each leg, for both parts, dismissing the counters by the words of ADR 0132, which the VM
  refutes. Taken from it: number 0 or 1 proves a spare; the record and the unit, with the PARTUUID.

## Independent critique

- Level: full, because it changes the disks, a critical part of `claude_docs/overview.md`.
- Critic: `.claude/agents/critic.md`, two at once, each with one half of the checklist.
- Count A: 7 findings: 7 accepted, 0 rejected, 0 to decide; the blocking one withdrawn after the rebuttal. Cost: 221146 tokens, 8.2 minutes.
- Count B: 7 findings: 7 accepted, 0 rejected, 0 to decide; the blocking one withdrawn after the rebuttal. Cost: 202186 tokens, 6.9 minutes.
- Plan: 348533 tokens, 13.1 minutes.

| # | Gravity | The finding | The fix | Lesson |
| --- | --- | --- | --- | --- |
| A1 | blocking | md can merge two updates, so a disk 2 past its moment may hold the only copy | the limit is 1, beside a record | `work:` the steps of one kernel path |
| A2 | important | no story lost a write without the limit | stories with merged updates and replaced disks that come back: 2111 of 500000 lose without it | `held:` `.claude/skills/progetta/SKILL.md`, the test that fails when a value is changed; a case to seed, yes |
| A3, B7 | important | "no loss" hid the 137 losses by spares | said, with their rate today | `work:` |
| A4 | important | a known loss accepted with no yes | "To decide" 4: the record removes it | `held:` `.claude/skills/progetta/SKILL.md`, a non-goal that gives less |
| A5, B2 | important | the unit mounts `degraded` with nobody there, the reason btrfs alone was refused | argued on ADR 0035, "To decide" 5 | `held:` `.claude/skills/progetta/SKILL.md`, precedence |
| A6 | important | a record with the disk in no set would format | the unit opens, and never formats | `held:` `.claude/skills/revisiona/checklist.md`, a program cut between its steps |
| B1 | blocking | a refusal fails a version on trial: `auto-restart` counts | the refusal waits inside the unit | `held:` `.claude/skills/revisiona/checklist.md`, each way a service ends |
| B3, B4 | important | the other exits, the rights and the limits of the unit were not written | choice 3 | the same |
| B5 | important | `disks-grown` types the command that the unit will hold | it is the test of G4 now | `held:` `.claude/skills/revisiona/checklist.md`, every reader of a change |
| B6 | important | the second fact rests on the clock | not when a clock was lost | `held:` `.claude/skills/revisiona/checklist.md`, every state of the real one |

## Sources

Read on 2026-12-31 in the store of Nix: Linux 6.18.71 (`md.c`, `md-bitmap.c`, `raid1.c`), mdadm 4.6 (`Manage.c`,
`super1.c`, `Assemble.c`), systemd 262.2 (`systemd.service.5`). The trials: `trials.md`.

Not verified: a real disk; the unit; the array of another server taken by a start; dm-integrity under these cuts; that
an add and its place never share one update, for `disks-spares` to try.
