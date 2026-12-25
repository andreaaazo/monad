<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the halves of the disks of a server, 2026-12-25

- Budget: 3300 words (the manager session, delegated by the user, 2026-12-25)
- Skill: /progetta
- Commit: `2df331e9`

A *half* is a set of disks that ran while the others were out, and wrote. A *leg* is the part of an
array on one disk; its *superblock*, at its start, holds its number in the array, the numbers that
were active at its last write, a counter and a time. The *ESP* is the partition GRUB starts from;
the *initrd* opens the disks at a start.

## Summary

- Udev stops assembling arrays, and a unit in the initrd names to mdadm the legs of one half. A program
  of ours says which: the one that holds the version GRUB loaded. When it fails, mdadm picks, and still
  writes over none.
- A disk merely old comes back once the system is open; one that wrote alone stays as it was, named by
  `monad-disks status`, until `monad-disks keep`.
- It lives in `modules/disks`, with a part in `modules/boot`. Level: full. No workstation has an
  array, `vader` included (its evaluated configuration).

## Goals

Today (T1 to T3) the leg that opens first wins; in 3 starts of 6 md wrote over the other in 3 seconds,
files of both were lost, and `status` said "whole".

| Goal | Met when |
| --- | --- |
| G1. No write lost or broken in silence: the other half stays intact until a person chooses | slice `disks-halves`: the checksum of its leg, before and after six starts |
| G2. The server starts alone, always by the same rule | the same slice, with the program failed, hung and lying |
| G3. A disk merely old comes back alone | the same slice: in the array again, 0 sectors differ |
| G4. Every array, the data's too, any number of disks | `go test`: random histories of 2 to 4 disks, spares too; choice 4 |
| G5. The half and the version agree | slice `boot-server`: two ESPs, two versions |
| G6. No message of ours advises the loss | nix-unit, the literal message |

## Non-goals

- To merge the writes of two halves: a person copies the files.
- To choose the other half from afar, and btrfs sets mounted by hand, reduced, on both sides: "To
  decide" 2 and 3.

## Choices

Weights: Resilient 3, Deterministic 3, Essential 2 (principle 10), Native 1 (principle 8). "Tried" is
a trial of this run, in "Trials".

### 1. What stops the join

| Option | Resilient | Deterministic | Essential, native |
| --- | --- | --- | --- |
| Status quo: `mdadm --incremental` by udev | 3 joins of 6 (T1) | the first leg wins | nothing |
| A guard of ours before `mdadm --incremental` | intact, 6 of 6 (T5) | no: 4 to 2; an old disk left out, 1 of 4 | hides mdadm's udev rule |
| `AUTO -all`, `mdadm --assemble` of every leg; the runner-up | intact, 6 of 6 (T6), but for the hole below | yes: the highest counter | one unit |
| **The same, with a program that says which legs** | intact, 3 of 3 (T4) | yes, and it follows GRUB | a Go command in the initrd |
| A patch of mdadm, whose lock ends before the array runs (`Incremental.c:536-593`) | yes (inferred) | no | a patch at each update |

- `AUTO -all` in `mdadm.conf` is mdadm's own switch (`mdadm.conf.5.in:438`); legs named on its
  command line skip it (`Assemble.c:311`). `mdadm --assemble` leaves out a leg that reports the
  freshest one as failed (`Assemble.c:1662`), and writes on none of those it leaves out.
- **The unit**, in the initrd, before LUKS: it waits for the declared legs, 30 seconds at most; it asks
  the program, 20 at most; then it names to mdadm, until an array runs, the legs the program said, every
  leg with a superblock, each leg alone, and stops the array between two tries. The program only prints
  names, so it can be killed at any moment.
- **So a fault of the program costs neither the start nor a half** (T6), only the choice. With halves
  of different versions too, mdadm may start the one that lacks the version: the start stops, until
  another entry of the menu is taken.
- **Why not the runner-up alone.** It ignores the version. And mdadm takes two legs as one when their
  counters differ by one at most: with 3 disks or more, 340 of 990000 random starts joined two halves.
  The program joined none in 2.9 million.
- The command is a second one of `modules/disks/program`, without the wrapper of `monad-disks`, which
  brings 96 store paths: about 3.4 MB.
- Risks:

| Risk | Mitigation | Proof |
| --- | --- | --- |
| `replace` counts on the inactive array that udev leaves (`replace.go`, `wake`) | it assembles by name, increment 1 | `disks-partner`, `go test` |
| With a declared disk dead, each start waits the 30 seconds | accepted, until `replace` | `disks-partner` |
| The ISO, once it installs servers, assembles by udev | `AUTO -all` there too | an open point until then |

### 2. Which half starts

| Option | Deterministic | Agrees with the version |
| --- | --- | --- |
| The first that opens, today | no | by chance |
| The highest counter (mdadm) | yes | by chance |
| The one used last | yes, by the clock | no |
| The disk GRUB loaded the version from | yes | yes, but at equal versions it may be the half of weeks ago |
| **Of the disks that hold the version GRUB loaded, the one used last** | yes | yes |

- GRUB shows the versions of every disk by serial, whatever disk the firmware starts. `server.cfg` adds
  to the kernel's line the PARTUUID of each partition with that serial, by `probe --part-uuid` (T7). The
  default entry of a version names all of them; one entry for each disk names it alone.
- The program takes, of those disks, the one with the latest time in its superblock; then the legs that
  it lists; of these, the one with the highest counter, and those with the same counter, time and list.
- **GRUB's disk in neither half**: every disk has a leg of `md_system`, active or spare (ADR 0041), and
  a spare's superblock lists the half it was with. No readable leg, or no word: the half used last.
- It holds only if an ESP never gets a version its half lacks. The contract, agreed with the session of
  the start: a switch, or the unit that brings an ESP in line, writes it only while the leg of
  `md_system` on its disk is `in_sync` or a spare of the array that runs.
- Risks: a clock set back picks the older of two halves with the same version, and writes over none. A
  spare that moved between halves may hold a version of the one that is out: the start stops, and the
  message says to take another entry (a hope: only its text is tested).

### 3. An old disk or a half

Nothing is written on a leg left out until the system is open. Then a unit, before the data open,
judges each. A leg **comes back** when:

- it is a spare, or a copy onto it was cut: it holds nothing of its own; or
- its superblock lists a leg of the running half whose number is below `raid_disks`, and both have
  the same `raid_disks`.

Any other is **set aside**: untouched, named by `status`.

- Why it holds: md ends a write only once the superblocks say which disk is gone (`raid1.c`, `raid1d`).
  So a leg that lists a disk has no write that this disk lacks.
- Why "below `raid_disks`": mdadm gives a leg copied again the first free number from there up
  (`Manage.c:955-971`), so two disks may have held a higher one (T9).
- Tried on 360000 random histories of 2 to 4 disks: no write lost. The trial becomes a test.
- It comes back by `--re-add`, or a full copy.
- The cost: in doubt it asks. Once every first disk was replaced, one merely old is asked about too: 1
  in 8 of those set aside in the trial with 2 disks, 4 in 10 with 4.
- Rejected: to do it in the initrd, before the unlock; to compare counters, which have no order between
  halves (T1); a record of our own, since each half has its own.

### 4. The data

| Set | What tells | What happens |
| --- | --- | --- |
| `md_fast` | its own superblocks, by the rule of choice 3; no version, so mdadm picks | never ran apart: opens as today. Apart: reduced, so closed (ADR 0035), nothing written on either |
| btrfs sets | nothing: two halves had the same generation and mounted with no error; after a scrub a file did not read (T8) | as today: never mounted reduced by a server |

- The unit of choice 3 runs before `systemd-cryptsetup@fast`, whose guard counts the disks, so an old
  disk back opens the data in the same start.
- **Accepted risk, on delegation, to be confirmed by the user**: a person mounts a btrfs set with
  `degraded` on one half, then on the other, and writes on both. Together, one half's files are lost,
  and some of the other's (T8). The line of `status` on a btrfs set that misses a disk says never to do
  it, and names `replace`; so do the help and the doc.

### 5. What the owner sees and does

```
system: not whole
  its disks ran apart, and each half wrote
  runs: <disk>, menu entry 0a1b2c3d, last write 2026-12-25 21:10
  set aside, as it was: <disk>, menu entry 9f8e7d6c, last write 2026-12-20 08:02
  to see the other half: restart, and in the menu take the entry that ends with its number
```

1. To see the other half, at the console: `sudo systemctl reboot`; when the menu shows, move with an
   arrow to the entry `monadOS <n>, 9f8e7d6c`, and Enter. `monad-disks status` then says that this half
   runs. Going back is the same.
2. Copy out of the server what only that half holds.
3. From the half to keep: `sudo monad-disks keep <a disk of it>`. It says how to see the other half,
   names each leg it erases, with its last write, and wants the word `erase` typed.
4. It empties the superblock of each leg set aside and adds it again, a full copy; it touches no other
   partition. Run again after a cut, it goes on.

- `keep` refuses, and changes nothing: a disk that does not run now; a leg of the half that runs which
  is faulty or being copied; a last write, of either half, that it cannot read; no real terminal.
- Rejected: `replace` of the whole disk, which erases good copies of the data.

## Conflicts

- Resilient beats Essential: a program, where mdadm alone would start.

## Pre-mortem

1. A fault of the program stopped a start. Changed: mdadm picks after it.
2. A switch wrote every ESP, and half and version did not agree. Changed: the contract.
3. The owner ran `--re-add`, as a message said. Changed: the first increment mends it.

## Doors and blast radius

- **One-way: `keep`** erases the other half, so it ships last and alone. That half is its own backup
  until the word is typed. Its test keeps each half in turn, cuts it between its steps, and sees each
  refusal change nothing.
- The rest is two-way: no format changes. A version from before increment 1 joins halves: 1 ships
  before the first real server.
- Reach: servers alone; none is real. When wrong: a server starts reduced, and `status` exits 1.

## Surface

| Entry | Need | Threat | Test |
| --- | --- | --- | --- |
| a program in the initrd, root, which reads and prints | G2, G5 | a superblock made on purpose: at most it picks a half that LUKS refuses | `go test`: a wrong checksum, another array, numbers out of range, a short read |
| the unit that brings a leg back, root, after the unlock | G3 | the same: only that leg is written over | `go test` |
| the word on the kernel's line; the list of what is set aside, in `/run`, read by all | G5; `status` | none | `boot-server`; nix-unit |

## Data and code

- Nothing new in the data of a server. The layout JSON goes in the initrd too.

## Tests

VM tests run in CI alone.

| Test | Level | Holds |
| --- | --- | --- |
| the literal message; `AUTO -all`; the unit, its limits and its three tries; no mask of `mdadm-last-resort` | nix-unit | 1, G6 |
| superblocks from bytes that mdadm wrote; each case of choices 2 and 3, T9 among them; random histories with a fixed seed; a leg from before a `--grow` | `go test` | 2, 3, G4 |
| `disks-halves`: two halves, six starts; an old disk; the program failed, hung, lying; `keep` of each half, and cut | VM | 1, 3, 5, G1 to G3 |
| `disks-partner`, `disks-scrubbed` | VM | a dead disk, the monthly check |
| `boot-server`: two ESPs, two versions, both orders, each entry; an ESP not written while its leg is out | VM | 2, G5 |

## Plan

| # | What | Files | Lines |
| --- | --- | --- | --- |
| 1 | the message of `systemd-cryptsetup@fast`, with no `--re-add` when each disk reports the other missing; `AUTO -all`; the unit, with every leg, then each; `wake`; the slice `disks-halves` | `modules/disks/{server,tests}.nix`, `program/internal/sets/replace.go`, `vm-test/halves.nix`, `vm-test/server.py`, `flake-modules/vm-tests.nix` | 420 |
| 2 | the rule of choice 3, its random histories, the unit that brings a leg back | `program/internal/halves/`, `program/cmd/monad-disks/`, `server.nix` | 800 |
| 3 | `status`: the halves, and the line on btrfs | `program/internal/sets/health.go`, `vm-test/server.py` | 300 |
| 4 | the program of the initrd; GRUB's word and its entries; the contract, in a switch | `program/cmd/monad-arrays/`, `modules/boot/{grub/server.cfg,image-modules.nix,mirror.sh,seal-test.nix}`, `vm-test/` | 850 |
| 5 | `keep`, and its line in `status` | `program/internal/sets/`, `program/cmd/monad-disks/`, `vm-test/server.py` | 450 |

- **From 1 on nothing is written over.** Until 2 an old disk stays out. Until 4 mdadm picks the half,
  always the same one.
- 1 waits for the work 2b of the session of the start, which writes in `replace.go` and `server.nix`.
  There a start that fails after the unlock stops, and its message names the menu.
- Docs: `claude_docs/code/modules/disks/halves.md`, since `disks.md` is full; `boot/server.md`, whose
  open point 4 closes. ADR 0108.

## Rollout

- A deployment and a restart: the initrd changes.
- To look: `journalctl --boot --unit=monad-arrays`, `monad-disks status`. The way back: the version
  before, with every disk whole.

## To decide

Answered on 2026-12-25 by the manager session, which the user delegated.

1. **One-way**: `keep` erases the half not chosen, after a typed word (recommended), or only prints the
   commands. Answer: it erases, last and alone, with the refusals of choice 5; **chosen on delegation,
   to be confirmed by the user in person before the first server**. ADR 0108.
2. The other half is seen from GRUB's menu alone (recommended: disks moved by hand mean someone is
   there), or from afar too, by a mark on an ESP: 200 lines more. Answer: the menu alone.
3. btrfs sets mounted by hand on both sides stay out (recommended), or their legs stay closed until the
   choice, sound data too. Answer: out, less than was asked; **to be confirmed by the user**.

## Independent design

- `Plan` chose the same road, and found that `replace` counts on udev, and the tie at equal serials.
- It put a mark that GRUB prefers: "To decide" 2. It guards btrfs by generations, and judges old disks
  by their list alone: T8 and T9 defeat the two.

## Trials

A VM of the server's own layout, two disks, `systemSize` 1024, `fastStack = "md"`. To make the halves:
install; start with both, write `/persist/base`; start with disk 1 alone, write 40 times with `sync`;
start the first image with disk 0 alone, write 200 MiB; attach both.

| # | What | Result |
| --- | --- | --- |
| T1 | both halves, six starts; `cat /proc/mdstat`, `ls /persist`, `mdadm --examine` | disk 0, counter 9, won 5; disk 1, 89, won 1; 3 joins: "md: recover of RAID array md_system" |
| T2 | `mdadm /dev/md/system --re-add <leg left out>` | "re-added", no warning; `status` whole; `check` counted 14848 sectors |
| T3 | half 1 deletes `base` and fills its space; both; `sha256sum /persist/base` | Input/output error. After `--fail` and `--remove` of the leg written over it reads; after `--zero-superblock` and `--add-spare`, 0 sectors differ |
| T4 | the unit and the rules in Bash: superblock at 4096, number at +160, time at +192 (40 bits), counter at +200, roles at +256 | halves: the one used last, 2 of 2; with the word, the other. An old disk: back once the system ran, 0 differ, also when the word names it |
| T5 | a udev rule before mdadm's | intact 6 of 6, but 4 to 2; an old disk back 3 of 4 |
| T6 | the program ends with 1, sleeps for ever, names a leg that is not there; then `mdadm --assemble --run /dev/md/system <every leg>` | the server starts, each time; "ignoring … as it reports … as failed"; the same half, 6 of 6 |
| T7 | GRUB in QEMU, OVMF, no Secure Boot: `regexp --set 1:device '^\(([^)]*)\)' "$1"`, `probe --set part --part-uuid ($device)` | the PARTUUID of each of two disks |
| T8 | two loop devices, `mkfs.btrfs -d raid1 -m raid1`; each alone, `mount -o degraded`, `base` deleted, 100 MiB written; both, `mount` | no error; generation 16 on both; one half's files gone; after `btrfs scrub` one of the other does not read |
| T9 | three loop devices, 2 active and a spare: 0 and 2 without 1; 0 alone, then `--re-add` of 1, refused, and `--add`; 2 alone; `od` of each superblock | disks 1 and 2 both number 2; 0 lists number 2; named with 0, mdadm leaves 2 out |

- An old disk under udev, six starts: back 2, kicked 4.
- The random trial: 2 to 16 starts, each disk in or out by chance; numbers and slots as in T9; copies cut;
  disks that die while they run. It fails when a leg written over had a write the others lack, or two
  legs that start together differ.

## Independent critique

- Level: full, because it changes the disks, a critical part of `claude_docs/overview.md`, and holds a
  one-way door.
- Critic: `.claude/agents/critic.md`, two, A and B, each with one half of the checklist.
- Count A: 4 findings: 4 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal, not
  needed. Cost: 175100 tokens, 4 minutes.
- Count B: 6 findings: 6 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 130191 tokens, 5
  minutes.
- Trials: A1 on md itself (T9); B1, B3, B5 in T4 and T6; the rules again on 360000 histories.
- Plan: 307266 tokens, 10 minutes; what it changed is in "Independent design".

| # | Gravity | Verdict and fix | Lesson |
| --- | --- | --- | --- |
| A1 | blocking | Accepted, reproduced: mdadm gives a number twice, so the rule could write over a half. Only numbers below `raid_disks` count | `held:` `.claude/skills/progetta/SKILL.md`: a fact a choice rests on is tried |
| A2, B2 | blocking | Accepted: `keep` erased btrfs copies that never ran apart. It empties the md legs alone | `held:` `.claude/skills/revisiona/checklist.md` |
| B1 | blocking | Accepted: with a spare, a merely old disk was set aside. The rule wants one leg of the half, not all | `held:` `.claude/skills/progetta/SKILL.md` |
| A3 | important | Accepted: the way after a failed program may lack the version. Said, and the message names the step | `held:` `.claude/skills/progetta/SKILL.md` |
| A4 | important | Accepted: at equal versions a half of weeks ago could come back. Of the disks with that version, the one used last | `held:` `.claude/skills/progetta/SKILL.md` |
| B3 | important | Accepted: the wait was in the program. It is in the unit | `work:` this unit |
| B4 | important | Accepted: one unreadable leg stopped mdadm. Only legs with a superblock are named, then each alone | `work:` one check of mdadm |
| B5 | important | Accepted: a program killed inside mdadm left an array half made. The program only prints, and the unit stops the array between tries | `work:` this unit |
| B6 | important | Accepted: a forged superblock made us write before the unlock. Nothing is written before it | `held:` `.claude/skills/revisiona/checklist.md` |

## Sources

- mdadm 4.6, Linux 6.18.68, systemd 262.2, GRUB 2.14, nixpkgs `23bf3288`: the files named above, read
  2026-12-25.
- Not verified: `probe` with Secure Boot; three disks of a server in a VM; a clock set back; an array
  grown between two halves; `keep`; the lines of the plan, estimated; a newer mdadm.
