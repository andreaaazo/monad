<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of a start that never joins two halves, 2026-12-31

- Budget: 1500 words (the manager session, delegated by the user, 2026-12-31)
- Skill: /progetta
- Commit: `fe9bd1bf`, not yet in `main`

A *leg* is the part of an array on one disk; two *halves* wrote apart. A leg's *superblock* holds the number md gave it, the
place of each number, the counter of its updates and the second of the last. md gives a number from 2 up again once its disk
is out.

## Summary

- **Today the fast data of a server start from two halves in 4297 of 280000 random stories, 129 with two disks; the system
  in 8. After: 0 and 0.** Each story writes, cuts the power, pulls and replaces 2 to 4 disks, and at its end each two disks
  are offered to the start; it counts once, when two start together with data that differ.
- Two legs start as one mirror only when one update of md was the last of both, by three facts that md writes: counter,
  second, places. The fast data, left to mdadm until now, follow the same rule.
- It lives in `modules/disks`. Level: full, a critical part. No one-way door.

## Goals

The start of a server never joins two halves of its disks whose data differ.

| Goal | Met when |
| --- | --- |
| G1. No start of the system, or of the fast data, joins two halves | `go test`: each two disks at the end of 175000 stories, and three seeds that joined; `disks-spares`: two halves that count alike, on real md |
| G2. Two disks that one update ended start together | the same stories; `test-disks-arrays` |
| G3. A good disk that is left out has its reason said | `status`, `main_test.go` |

The parts of the request:

- "When both numbers were given again": one is enough. A leg that missed the last update to a cut goes on from one behind.
- "By which `monad-arrays` picks the disks": the system alone. The fast data were not in the request, and are the larger hole.
- "Events Cleared" and "Device UUID": neither proves it. md writes the first late; a superblock tells its own UUID alone.
- "Two disks must lose nothing": not in full. Choice 1.

## Non-goals

- Which half is wanted: `keep`, as today.
- btrfs mounted `degraded` by hand on both halves: `status` warns.

## Choices

Weights: no data lost 3, a constraint of the user; no good disk out 2; essential 2 (principle 10); native 1 (principle 8). The
options, their counts and the risks are in ADR 0230.

### 1. What proves that two legs ran together to the end

- **The rule.** Two legs that list each other start together with numbers 0 and 1, which md gives once, as today; or with one
  counter, one second and the same places.
- **Why it holds.** `md_update_sb` sets counter and second once, and writes both, with the places, on every leg. On real md with
  dm-integrity, 258 cuts, some with updates that md merged, never showed one counter with another second or places. Two halves
  run in turn, a start of the server between them.
- **What it costs.** A cut between the two superblocks, written at the same moment, leaves a good pair 1 apart, and nothing
  tells it from two halves. One disk starts; the other is copied again. In the stories 2615 of 82214 pairs, 79 of 3866 with two
  disks; 1252, and 45, come back alone, the others wait for `keep`. Of 120 random cuts on real md none fell there; 29 did once
  one disk wrote 30 ms late. Only beside a disk that was replaced or came back.
- **The runner-up**: such a pair starts together when both bitmaps hold one counter, as md writes them first. No good pair is
  parted. Two critics broke it: a half cut after its bitmaps passes beside one that ended at that counter, 2 of 900000 stories.
  A copy costs time, two halves joined cost data.
- **The strongest case against**: a second is a clock, and ADR 0226 refused it as a proof. There it let a disk in; here it only
  refuses pairs that start together today.
- **Slower disks**: beside a hard disk about one cut in a hundred falls there (reckoned). The fast data stay closed until the
  copy begins, and the installer stops.

### 2. Who judges the fast data

- **The same program, among the legs that mdadm would get**, against mdadm (4297) and the disks of the half that the system
  started from, as the two arrays may have ended apart.
- With a leg out they stay closed, so a program that lies can close them, never open two halves of its own.

### 3. When the program fails, or mdadm refuses its choice

- **The legs that `mdadm --examine` shows written last by one update**, by counter, second and state, then each alone: 3 stories,
  against 4297 with all of them, as ADR 0144 had it.
- One leg alone would leave a good disk out at every start of a broken program.

### 4. `replace`

It starts the closed fast data from the disks left, and its unit does so with nobody there. It asks `halves.Choose`, names the
leg that stays out, and stops when a superblock does not read.

### 5. What the owner reads

The start notes each leg 1 apart from those in use, in `/run`; `status` says beside "is being rebuilt" that a power cut can
leave it so, and that this is no sign of a broken disk.

## Conflicts

No data lost against no good disk out: the first wins, for a cut between two superblocks.

## Pre-mortem

1. *A good disk was left out at each start*, as a kernel wrote otherwise. So numbers 0 and 1 keep today's rule, and
   `disks-spares` starts pairs with later numbers.
2. *The fast data stayed closed*, the program broken. So mdadm's words name the legs.
3. *The owner threw a good disk away.* So `status` says why it is copied.

## Doors and blast radius

- Each choice is two-way: the version before starts the same disks.
- Reach: servers where a disk was replaced or came back; for the fast data, two fast disks. None is in use.
- If wrong: a disk out, named by `status`; two halves joined are not undone.

## Surface

None: one more file in `/run`, which root writes.

## Data and code

None.

## Tests

| Test | Level | Confirms |
| --- | --- | --- |
| `halves_test.go`, `choose_test.go`, `stories_test.go`: each fact at its edge; a clock that restarts; three seeds | unit | 1 |
| `replace_test.go`, `main_test.go` | unit | 4, 5 |
| `test-disks-arrays`: the fast legs asked, left out, each failure of the program; mdadm's words; the note | build | 2, 3, 5 |
| `disks-spares`: two halves that count alike, of both arrays, by the real unit | VM, CI alone | 1, 2 |

## Plan

One pull request, about 650 lines, after those of the return and of the cut replace, on which it stands:

| # | What | Files, in `modules/disks/` |
| --- | --- | --- |
| 1 | choices 1, 2, 3 | `program/internal/halves/`, `arrays.nix`, `arrays-test.nix`, `vm-test/spares.{nix,py}`; ADR 0230; docs `together.md`, `choice.md` |
| 2 | choices 4, 5 | `program/internal/sets/{replace,health,start,keep}.go` and tests, `options.nix` |

## Rollout

- A deployment that changes the initrd: it acts at the next restart.
- To look: `monad-disks status`; `journalctl --boot --unit=monad-arrays`.
- The signal to go back: a disk set aside at a start after a clean stop.

## To decide

Answered on 2026-12-31 by the manager session, which the user delegated:

1. A good pair that a cut parted: copy it again, or join with 2 stories in 900000? Recommended: copy. Yes, and `status` says why.
2. `replace` here, or a work of its own? Recommended: here. Yes, after the work on the cut replace.
3. Two halves with one second, both clocks dead and no network: accept it? Recommended: yes. Yes, once the time of creation
   (`ctime`) was tried as a guard: it parts 1323 of 1931 good pairs of such a server, against 34. ADR 0230 keeps the counts.

## Independent design

`Plan` chose the bitmaps, with `Events Cleared`: the critics' story breaks it too. Taken from it: one number given again is
enough; mdadm's words when the program fails; `replace`.

## Independent critique

- Level: full, because it changes the disks, a critical part of `claude_docs/overview.md`.
- Critic: `.claude/agents/critic.md`, two at once, each with one half of the checklist, on a draft that let in the bitmaps.
- Count A: 6 findings: 6 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 158674 tokens, 9 minutes.
- Count B: 8 findings: 7 accepted, 1 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 182548 tokens, 18.7 minutes.
- Plan: 308863 tokens, 29 minutes.

| # | Gravity | The finding | The fix | Lesson |
| --- | --- | --- | --- | --- |
| A1, B1 | blocking | the bitmaps join two halves with good clocks | they went | `held:` `.claude/skills/progetta/SKILL.md`, a rule read on each case it decides |
| A2, B2 | important | the zeros hold only for the stories told, at their rate of cuts | counted at six times the rate, and said | `work:` |
| A3 | important | mdadm refuses the choice, and gets every leg | choice 3 | `held:` `.claude/skills/revisiona/checklist.md`, a claim read in each program that acts |
| A4 | important | `replace` joins what the start left out | choice 4 | `held:` `.claude/skills/revisiona/checklist.md`, every reader of a change |
| A5, B3 | important | a second block to read stops the installer, and has no use | gone with the bitmaps | `work:` |
| B4 | important | close to what ADR 0226 refused, and unsaid | said in choice 1 | `held:` `.claude/skills/progetta/SKILL.md`, precedence |
| B5 | important | halves of one second pass, with no yes | "To decide" 3 | the same |

Rejected, B6, minor: the unit trusts the program on the fast data. A wrong answer leaves a leg out, which closes them.

## Sources

Read on 2026-12-31 in the store of Nix: Linux 6.18.71 (`md.c`, `md-bitmap.c`), mdadm 4.6 (`Assemble.c`, `super1.c`). The trials:
`source/2026-12-31-a-start-that-never-joins-two-halves/trials.md`.

Not verified: a real disk; how often a cut falls between two superblocks there.
