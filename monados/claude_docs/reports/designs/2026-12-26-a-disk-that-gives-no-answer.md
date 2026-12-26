<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of a disk that opens and gives no answer, 2026-12-26

- Budget: 3600 words without the critique (the manager session, delegated by the user, 2026-12-26)
- Skill: /progetta
- Commit: `df9ec20d`

A *leg* is the part of an array on one disk; its *superblock* says its place. A disk is *mute* when it takes a request
and never answers; a process that waits for it is *stuck*: no signal ends it. The *initrd* is the first half of a
start: it opens the disks, then switches to the real system.

## Summary

- Each start asks every leg, all at once: reads along it, a write that changes nothing, its superblock. A disk with a
  leg silent for **90 seconds from the start of the unit** is not named to mdadm: the server starts from the others,
  changes nothing on it, and says which one it is. An error is an answer; only silence is not.
- One word on the kernel's line, `module.async_probe=1`, keeps a mute disk from hiding the good ones; three units no
  longer wait for a process that no signal ends.
- It lives in `modules/disks`: `arrays.nix`, `server.nix`, and the program `monad-disks`. Level: full.

## Goals

The problem, in the words of the user: a home server starts all the same when one of its disks opens but does not
answer; today the start stops.

Tried in a VM of four disks. Today a disk mute once opened (T2), that answers every other read (T5), or no write (T6),
stops the start: 124 s, then a restart, for ever. The same when it is mute, or half mute, as the kernel reads its
partitions (T3), and then **no disk opens, the good ones too**. Mute as udev reads them (T4), the start goes on, 70 s
late.

| Goal | Met when |
| --- | --- |
| G1. The server starts alone with its good disks: arrays in 95 s, logins at most 2 minutes later than with every disk well | the new slice `disks-mute`: the real start, one disk made mute |
| G2. Nothing on the mute disk changes, and it is never called broken | the same slice: the checksum of its legs, the same after two such starts; the literal message, in `test-disks-arrays` |
| G3. The owner knows which disk, and one step puts it back or changes it | `go test` of `status`; the same slice: the disk answers again, one command. Always with `keep` alone (choice 4) |
| G4. With too few disks the server never starts by half, and says why | `test-disks-arrays`: no leg answers, no array, its own message |
| G5. Every number and kind of disks | the legs are asked at once, so the time does not grow; T3 on NVMe and SCSI, T16 on a spare |
| G6. A slow, sound disk stays in | the same slice: a disk asleep for 70 s; the 90 s come from the kernel (choice 2) |
| G7. A longer start never takes the server back a version, nor cuts the mount of the fast data | the guard counts only after the switch, never against the version that started (`guard.go`, `watch`); the 180 s of the mount (ADR 0132) begin there too. Together, T15 |

Each part of the request holds, but "the server stops" when the disks are too few ("To decide", 3). The data of a set
that misses a disk stay closed, the server reachable (ADR 0035, the user decided).

## Non-goals

- A disk mute to the firmware or to GRUB: nothing of ours runs yet. In the VM the firmware waited for ever.
- A disk mute only between two of the places read, 1 GiB of the system of `r2d2`, or once its array runs. On a
  real disk the kernel ends the request with an error after its own limits and retries, minutes for each block, and md
  reads the other copy; a virtual disk waits for ever (T11). A switch waits on its start partition, until the guard
  restarts the server: after 10 minutes, by force after 31 more (`guard.go`). An open point.
- A restart while the disk is still mute: it does not end, with a watchdog too (T12), so it is not the step (choice 4).
- `lando`, one virtual disk: nothing to leave out. It restarts, or waits, until the disk answers.

## Choices

Weights: Resilient 3, Deterministic 2, Essential 2 (principle 10), Native 1 (principle 8). What ADR 0133 holds is not
repeated here.

### 1. Who gives up on a mute disk

A reader for each leg, `timeout --signal=KILL`, in the unit that is there, as `readable.nix` does. ADR 0133 weighs it
against the status quo, shorter limits of the kernel, and the runner-up, a systemd unit for each leg.

- **What it asks**, past the cache: 8 MiB at both ends, as ADR 0118; 4 KiB at 63 places between them, for a disk mute
  in the middle (T5b); the first 4 KiB written back as they are, for T6; `mdadm --examine`. One block is not enough: a
  disk that answers half its reads passes one time in two. A flush proves nothing, since dm-integrity answers it alone
  (tried).
- One program asks, `answers.nix` beside `readable.nix`, in the start and in the return.
- Only a reader killed at the limit is silence. A leg with a bad sector stays in, and md mends it (T10); one with no
  superblock is said unread, as today.
- **The disk fails, not the leg**: with one leg silent its other legs stay out too, unless no other disk holds that
  array (T9b).
- **Why it wins** over a unit for each leg: the pattern is in the repo and tried (ADR 0118), and one script holds the
  answers. For the runner-up: systemd itself tells a timeout from an exit code; the number 137 does too.

| Risk, beside those of ADR 0133 | Mitigation | Proof |
| --- | --- | --- |
| The disk goes mute as `md_fast` starts | `TimeoutStartSec=120`: the server starts, the data closed | T9 |
| The mute disk ran alone last: the server starts from older data | as with a dead disk: neither half is written over (ADR 0108) | `disks-halves` |
| A SAS card whose recovery stops every disk on it | the good ones answer in the first 30 s, before it begins (`sd.h`, `SD_TIMEOUT`) | none: it needs the hardware |

### 2. How long

| Option | A sound disk that wakes | The start |
| --- | --- | --- |
| 15 s, as the return | out: "most drives spin up by 10sec", not all (`libata-eh.c`) | the shortest |
| 60 s, as the wait for a disk that does not appear (ADR 0124) | out, when its command first waits its own 30 s | 30 s less |
| **90 s, one clock; opening still 60** | in: a command waits 30 s (`SD_TIMEOUT`), then libata resets the disk for 10, 10, 35 and 5 s and gives up on it (`ata_eh_reset_timeouts`) | T2 |
| 100 s, a SAS disk that spins up (`sd_spinup_disk`) | the same: that wait comes before the disk appears (ADR 0124) | 10 s more |

- An NVMe disk, reset at 60 s (`nvme_timeout`), has 30 to answer.
- The LUKS device waits **150 s**, not 120: ADR 0124 keeps 60 between the two, for slower hardware (T19).
- Wrong if a card wakes its disks in turns for longer: the return then takes the disk back (T15).

### 3. What else waits for a mute disk

| What waits | Why | The choice | Runner-up |
| --- | --- | --- | --- |
| every module, so the good disks, the stick and the network (T3) | at its end a module waits for every probe under way: `async_synchronize_full`, `module/main.c` | `module.async_probe=1`, the kernel's own switch (`kernel-parameters.txt`) | dm-integrity loaded first: the stick and the network still wait |
| the switch, for `systemd-udevd` (T4) | its worker is stuck, and the stop waits 70 s | `TimeoutStopSec=5` in the initrd: twice, 10 s. The next udevd asks every device again | `udev.event_timeout`: it cuts a slow, sound disk |
| the switch, for `monad-arrays` | systemd tries four times to end the reader left behind: 21 s with a limit of 5 (tried) | `KillMode=process`: it is left alone | a shorter `TimeoutStopSec` |
| logins and the fast data, for `monad-disks-return` | the same; and it asks a superblock alone, so it adds a disk mute farther in, 60 s more (tried) | the same, and the whole question, for every leg of the disk, in its 15 s | to skip the disks named mute: one that woke late would stay out |

### 4. What the owner sees, and the one step

- The screen and the journal, after 5 s: which disks they wait for, now one that opened too. At 90, for each mute one:
  that this start leaves it out, changes nothing on it, and the command below; or, when no other disk holds its array,
  that it is in use. With too few: that the server does not start, and tries again by itself.
- `monad-disks status` names the disk already today (tried). It will say why, and the step: `<disk>: gave no answer at
  the last start. Run sudo systemctl restart monad-disks-return.service: if the disk answers, it comes back. If not,
  change it: monad-disks replace.` The unit leaves the names in `/run`.
- With the disk back (T13), `status` asks for one restart, which opens the fast data.
- **It does not always come back.** Once one disk of a mirror has come back, the other no longer does (ADR 0132): the
  journal says why, and the ways are a new disk or `keep`.
- With a spare in the server, md can give it the place first; the disk then comes back as a spare, and `status` stays
  at 1 with no step (T13). So the return also gives the place back, by md's own `--replace … --with`: both copies stay
  until the new one is whole.

### 5. The two other points, and what is worth most

| The point | Today | Worth |
| --- | --- | --- |
| **The mute disk** | one sick disk stops a server, and nobody afar can help | the most |
| The disk that wrote alone stays out | the server runs, nothing is lost; that disk does not come back, nor a sound one left out twice: a new one works | second |
| `replace` cut as it begins | the server runs; the journal gives the command by hand, then `replace` | third |

- **`replace` runs again over its own unfinished disk**, when its leg is a spare or a copy that was cut. ADR 0129
  keeps such a leg because it can hold the only copy of the last writes. So `erase` is offered only when the copy in
  use is whole **and not older than that leg**, by its event counter and its bitmap, as the return reads them; in
  doubt it refuses. Before the word it says when that disk last wrote (`Update Time`), and what is lost. A leg that
  had a place and wrote is refused, and `keep` named. Runner-up, of `Plan`: a record of the copy under way in
  `/var/lib`, state to keep in line.
- **`keep`** stays as ADR 0108 and choice 5 of `2026-12-25-the-halves-of-the-disks-of-a-server.md` say.

## Conflicts

Resilient against fast: 90 s more with a mute disk, 0.2 s when all is well (T17).

## Pre-mortem

1. *A sound disk was left out at each start.* It wakes past 90 s: the return takes it back, and a second report raises
   the limit, with the LUKS wait.
2. *A driver broke with the asynchronous probe.* The word is on servers alone, and a revert of one line.
3. *The test was green, and the server stopped.* It muted the disk in one place. So `disks-mute` mutes it at the
   partitions, after the opening and to writes.

## Doors and blast radius

- Increments 1 to 3: two-way. A rollback brings back the start of today; no data on the disks change.
- Increments 4 and 5: **one-way** for the disk they erase: a typed word, only on a leg out of an array that runs
  whole. No backup by the program: the message says to copy first. The test before the release: `disks-partner` and
  `disks-halves`.
- It reaches `r2d2` alone, not in use yet. If it is wrong a start stops, as today.

## Surface

None: nothing listens, no privilege, no key. The names in `/run` are in `/etc/monad-disks/layout.json` too.

## Data and code

None: every limit is in the code.

## Tests

| Test | Level, where | Confirms |
| --- | --- | --- |
| `test-disks-arrays`: a leg whose read ignores SIGTERM, its disk's other leg well; one that never appears; one whose read fails; one with no superblock; all mute; none | build, here and CI | choices 1 and 4, G4 |
| `modules/disks/tests.nix`: the unit, `udevd`, the kernel's line, the mount, whole and literal | unit | choices 2 and 3 |
| `go test`: the words of `status`; the return, each leg silent; each refusal of `replace` | unit | choices 3, 4, 5 |
| `disks-mute`, new: installed once, each start with one disk made mute by QEMU's own `block_set_io_throttle` (1 byte a second, its answer asserted): after the opening, at the partitions, to writes alone, asleep for 70 s; then it answers, and one command | VM, only CI | G1, G2, G3, G6 |
| `disks-partner`: `replace` cut as it begins, then run again; and the worst story, the copy in use whole but older than the disk that was cut: refused, nothing written | VM, only CI | choice 5 |

- A changed value: 90 fails `test-disks-arrays`; 150, 120, 5, each `KillMode` and the kernel's word fail `tests.nix`.
  Without the write, the start of `disks-mute` with a disk mute to writes fails.

## Plan

In this order (the manager session): the pull request of ADR 0132, in delivery; 1, 2 and 3; then 5, before the first
server; 4 last.

| # | What | Files | Lines |
| --- | --- | --- | --- |
| 1 | the question and its limit, the wait of the LUKS device, the kernel's word, the limits of the units, the messages, the question of the return; `disks-mute` | `modules/disks/{arrays,arrays-test,answers,server,tests}.nix`, `program/internal/sets/{return,replace}.go` and test, `program/default.nix`, `vm-test/{mute,spares}.nix`, `vm-test/server.py`, `flake-modules/vm-tests.nix`; docs `disks/mute.md`, new, `halves.md` (its open point closes); before it, alone, this design and ADR 0133 | 760 |
| 2 | `status` says why the disk is out, and its step | `program/internal/sets/health.go` and tests, `server.nix`; `program.md` | 250 |
| 3 | the disk that comes back takes its place again from the spare | `program/internal/sets/{return,replace}.go` and tests, `vm-test/server.py`; `return.md` | 250 |
| 4 | `replace` again over its own unfinished disk; ADR 0135 | `program/internal/sets/{replace,return}.go` and tests, `cmd/monad-disks/main.go`, `vm-test/server.py`; `program.md`, `halves.md` | 450 |
| 5 | `keep`: increment 5 of the design of the halves, after its increment 4 | as that design says | 450 |

## Rollout

- A deployment and a restart: the initrd and the kernel's line change.
- To look: `journalctl --boot --unit=monad-arrays`, `cat /proc/cmdline`, `monad-disks status`. The signal to go back,
  in the menu of GRUB: a sound disk named mute.

## To decide

Answered on 2026-12-26 by the session `manager-sessioni-claude`, which the user delegated:

1. **One-way: may `replace` erase its own unfinished disk, after `erase` typed?** Recommended: yes. Yes, with the
   condition of choice 5: a copy in use whole, and not older.
2. **One-way: does `keep` stay as ADR 0108 says?** Recommended: yes, from the design of the halves. The order: yes,
   before the first server. **The user has yet to confirm ADR 0108 in person.**
3. **Too few disks: the restart without end of ADR 0112**, where the request says "stops"? Recommended: yes, since a
   disk that answers later starts the server. Yes.

It chose the 90 seconds too. A line for `/progetta` waits for the user: "A trial of a fault names, from its own log,
the step it reached: two trials that stop at the same step are one, and the fault that was asked for is still
untried."

## Independent design

- `Plan` chose the same road: a killed reader for each leg, one clock, of 60 s, `module.async_probe=1`, which it
  found, a list in `/run`. T3 proves its claim, and worse than it said.
- It gave udev a stop of 10 s, the unit no `KillMode` (tried: 20 and 21 s lost), and asked no write (T6). It limited
  each step of a switch on a start partition, which the guard ends; for the disk that wrote alone it chose two new
  commands, where ADR 0108 holds `keep`.

## Trials

A VM of the layout of `disks-partner`, one CPU, on a shared PC. A small NBD server of the trial serves
each disk to QEMU, and holds the requests a rule names. Seconds of the kernel's clock. "The design" is a scratch copy
with increment 1 and ADR 0132; (60) marks its first form, with a limit of 60 s.

| # | The rule on disk `b`, in `md_system`, `md_fast` and the btrfs `large` | Today | The design |
| --- | --- | --- | --- |
| T1 | none | arrays 4.9, switch 10.3, logins 17.2 | 5.4, 11.3, 20.4 |
| T2 | nothing answered once its legs are open | no array; panic at 123.9 | left out at 92.7, switch 99.4, logins 121.8 |
| T3 | nothing, or every other read, from the kernel's first line | no leg of any disk open at 63; panic at 123.7 | the others open at 5; logins 79.5 (NVMe), 78.4 (SCSI) (60) |
| T4 | nothing from the first read inside a partition | arrays 63.4, switch 139.3 | switch 82.4, logins 94.5 (60) |
| T5 | every other read, once open | no array; panic at 123.2 | left out at 93.2, switch 112.8, logins 135.7 |
| T5b | reads in the middle of its system leg end in an error after 60 s | | left out at 93.3, switch 98.7, logins 124.8; asked only at its ends, no logins in 160 s |
| T6 | no write, no flush | `mdadm` stuck; panic at 123.3 | left out at 94.0, logins 127.8; asked by a flush, as today |
| T7 | one second each | arrays 63.5, switch 74.1, logins 96.3 | 62.7, 74.3, 80.4 |
| T8 | asleep for 75 s once open | | both arrays whole at 81.7, logins 98.6 |
| T9 | its fast leg mute once asked | | `md_system` whole; the unit ends at its limit; logins 104.9, the data closed (60) |
| T9b | its fast leg mute once open, its system leg well | | both left out at 93.9, logins 138.8 |
| T10 | one read of the last 8 MiB of a leg fails | | stays in, "2 out of 2 mirrors" |
| T11 | nothing from the switch on | `systemd`, `md_system_raid1` stuck for 90 s and more | not run |
| T12 | T2, then a restart | | not ended after 65 s, nor after 40 with a watchdog of 20 |
| T13 | T2, then the disk answers, then the step | | back in `md_system`: in its place, or as a spare when a spare had taken it |
| T14 | T2 by QEMU's `block_set_io_throttle`, the last form | | left out at 92.6, switch 100.8, logins 121.2 |
| T15 | asleep for 72 s, with main `8ac85f63`, ADR 0132, a guard of 1 minute | | (60) the guard begins at 68.9, after the switch, and has not restarted at 150; the return takes the disk back; the mount still waits |
| T16 | a mute spare, disk `c` | | arrays whole at 63.1, logins 86.5 |
| T17 | none, three starts of each in turn, the last form | arrays 3.8 to 4.1, logins 14.8 to 14.9 | 4.2 to 4.3, 14.3 to 16.2 |
| T18 | T14, the mount's wait cut to 30 s | | the mount alone fails, the server stays up; nothing written on the disk |
| T19 | T14, and the good disk silent too from 63 to 129 s | | with 150 s for LUKS: `md_system` at 128.6, switch 137.0; with 120: panic at 123.7 |

## Independent critique

- Level: full, because two increments are one-way doors.
- Critic: `.claude/agents/critic.md`, two at once, each with one half of the checklist.
- Count A: 7 findings: 7 accepted, 0 rejected, 0 to decide; the blocking one withdrawn after the rebuttal. Cost:
  129414 tokens, 2.4 minutes.
- Count B: 10 findings: 10 accepted, 0 rejected, 0 to decide; the blocking one withdrawn after the rebuttal. Cost:
  142116 tokens, 3.2 minutes.

| # | Gravity | The finding | The fix | Lesson |
| --- | --- | --- | --- | --- |
| A1 | blocking | half of the reads was never tried once open; a disk mute in the middle passes the questions; one leg in and the other out | T5, on both; places read between the ends (T5b); the disk is left out, not the leg (T9b) | `bar:` the line of "To decide", for the user |
| A2, B5 | important | any failure of the question was called "no answer" | only 137 is silence | `work:` |
| A3, B1 | important, blocking | a sound disk can answer up to 90 s, not 60 | 90 s; T8 | `work:` the 30 s of a command come before the 60 of the resets |
| A4 | important | every trial muted disk `b` | `b` is in the btrfs `large` too; T16, a mute spare; a btrfs `fast` stays untried | `work:` |
| A5, B8 | important | mute to writes, no logins with increment 1 alone | the return asks the whole question, in increment 1; T6 | `work:` |
| A6 | important | two rows did not match their logs | run again: T4, T14 | `work:` a later run had replaced the log |
| A7, B6 | important | a restart does not end while the disk is mute | the step is the command of the return; T12 | `work:` |
| B2 | important | "it comes back alone" is false after an earlier return (ADR 0132) | choice 4 says it; `keep` before the first server | `held:` `.claude/skills/progetta/SKILL.md`, the search of the ADRs of the area |
| B3 | important | increment 1 leans on ADR 0132 | the order of the plan | `work:` |
| B4 | important | with every disk mute, no message said it | its own message, G4 | `work:` |
| B7 | important | no test held the write | `disks-mute`, a disk mute to writes | `held:` `.claude/skills/progetta/SKILL.md`, a test for each value |
| B9 | important | T5 repeated T3; T7 not run on the design | T5, T7 | as A1 |
| B, after the rebuttal | important | with 90 s, the wait of the LUKS device leaves 27 s, where ADR 0124 wants 60 | 150 s (choice 2) | `held:` `.claude/skills/progetta/SKILL.md`, each part that shares a limit |

- Plan: it found `module.async_probe=1` and the one clock from the start of the unit, both taken.
- Trials: rerun after the critics with 90 s, but the ones marked (60); T5b and T10 with 15 places of 1 MiB between the
  ends, T14 and T17 to T19 with the 63 of 4 KiB.

## Sources

Read on 2026-12-26, at the versions of `flake.lock`: Linux 6.18.68 (`libata-eh.c`, `sd.c`, `sd.h`, `virtio_scsi.c`,
`nvme/host/pci.c`, `base/dd.c`, `module/main.c`, `raid1.c`, `dm-integrity.c`, `kernel-parameters.txt`); systemd 262.2
(`service.c`, `udev-manager.c`); mdadm 4.6 (`super1.c`, `Examine.c`).

Not verified: a real disk that goes mute, whose requests the kernel ends after minutes; a SAS card; a restart to its
end.
