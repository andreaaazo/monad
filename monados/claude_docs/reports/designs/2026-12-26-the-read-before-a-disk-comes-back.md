<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the read before a disk comes back, 2026-12-26

- Budget: 2900 words without the critique (the manager session, delegated by the user, 2026-12-26)
- Skill: /progetta
- Commit: `fe3b83dd`

An *old* disk was out while the other ran: it holds nothing of its own, and its return copies the disk *in use* over
it. A *latent* block no longer reads, and nobody knows yet. A *scrub* is btrfs reading all it holds, against its
checksums. A *leg* is the part of an array on one disk.

## Summary

- Before an old disk comes back, a unit of `modules/disks` scrubs the disk in use, 16 GiB at a time.
- Clean, the old disk is judged again, comes back, and the fast data open. A block that does not read leaves the old
  disk as it is.
- Logins, the network and the system do not wait. After a restart only what was not read clean is read. Level: full.

## Goals

The problem: today the copy erases, on the old disk, the last good copy of a latent block, and `degraded` says 0 (VM).

| Goal | Met when, in the new slice `disks-read` unless said |
| --- | --- |
| G1. A latent block in a file keeps the old disk out, not written | the checksum of the old leg, before and after |
| G2. The owner knows the file, and what to do | the journal names it; `go test`: the literal words of `status` |
| G3. Nothing else waits | a login while the read runs |
| G4. A restart goes on with the read, and forgets no bad block | a power cut and a `reboot`, after the block was met: the old disk stays out |
| G5. The fast data and their services open alone at the end | a service that needs them |
| G6. The owner knows how long is left | `go test`, literal; whoever enters reads it |

Parts of the request that do not hold:

- **An 8 TB disk is seldom read.** Only md needs it: the system, and the fast data with `fastStack = "md"`. The large
  data are btrfs, which copies nothing over a disk.
- `r2d2` has its fast data on btrfs: it reads its 64 GiB system, open meanwhile, and closes nothing.
- **"The whole disk" becomes what holds data.**

## Non-goals

- Mending the block from the old disk by itself: a file with no checksum would take a stale piece unseen.
- A read after the data open: nothing is built for it, nothing prevents it.

## Choices

Weights: Resilient 3, Essential 2 (principle 10), Native 1 (principle 8), Fast 1.

### 1. What is read

| Option | Finds | Names the file | Time |
| --- | --- | --- | --- |
| Status quo; `check` of md | nothing: with one disk it reads 0 KiB, and says 0 differences (VM) | | |
| `dd` of the whole leg; runner-up, `Plan`'s | what does not read | no | the whole disk |
| **The LUKS header, then a scrub** | that, and what reads but is wrong | yes (VM) | what is used |
| `btrfs check --check-data-csum`; the disk's own long test | the same; not a wrong checksum | no | what is used; the whole disk |
| No read: `bbl=no` in `mdadm.conf`, the copy stops at the block (VM) | it, as it copies | no | none |

- Before the scrub, 17 MiB by `dd`: the LUKS header, whose recovery key nothing else reads, and the first MiB of btrfs,
  which a scrub skips and without which it does not mount (VM).
- **Not read**: free space. A latent block there holds nothing: the copy marks it on both disks, and the next write
  there takes the mark away (VM).
- **The unit opens the closed fast data for itself, and writes nothing on them**, so ADR 0035 stands: another LUKS name,
  read-only; over it a snapshot in memory (`dm-snapshot`), where btrfs replays its log, and so reads it.
- The checksum of the disk is the same after a power cut with writes in that log (VM).
- The other ways to open it, tried: `ro` alone does not mount; with `rescue=nologreplay` the scrub refuses (`EROFS`);
  over a LUKS that can write, `ro` **changes the disk**.
- A snapshot that fills up is a fault of the unit, never a clean read.
- **For the runner-up**: no mount, no key, free space too. It loses hours on a large disk, and the name of the file.
- **For `bbl=no`**: no wait, and no window. It leaves the old disk half copied, no longer a file system to take the file
  from; and a latent block in free space stops every copy.

### 2. How it goes on after a restart

| Option | After a cut |
| --- | --- |
| `btrfs scrub resume` | its saved place can be ahead of the errors counted (`scrub.c:2305`, then `:2531`): a bad block is skipped; its exit code forgets those met (VM) |
| **The same call of the kernel, `BTRFS_IOC_SCRUB`, on 16 GiB at a time** | a part counts once its call has ended with nothing lost: what is not clean is read again, and only that (VM) |

- A record for each array in `/var/lib/monad-disks`: the disks in use, the day it began, the parts read clean.
- The disks are compared before and after each part, and again just before `--add-spare`: with two in use, md reads from
  either.
- Any change, 7 days or a day in the future void it; the return, `join` and `replace` delete it.
- The 17 MiB are read at each run, past the cache.
- A stop cancels the call, which ends in 0.14 seconds (VM). A kill waits for the end of its part: 80 seconds on a hard
  disk, worked out, not tried.

### 3. When, and in which unit

- `monad-disks-return` keeps its place and its 50 seconds, and adds the spares, which hold nothing. A disk that had a
  place waits for `monad-disks-read`, which it starts.
- No read with two whole disks in use and no bad block: md takes a block from the other (`fix_sync_read_error`).
- `monad-disks-read`: a oneshot with no time limit, that no target wants. The system first, minutes, as it starts the
  server; then the fast data, also when the system did not read clean.
- For each: read; judge the old disk again, from its superblock; `--add-spare`; wait until it has a place or the array
  is whole.
- If the fast data were closed, `systemctl start --no-block default.target` mounts them and starts what needed them
  (VM).
- **Three fast disks, one old**: the unit waits for the place, where the start gives up after 5 seconds.
- `join` and `replace` stop it first. Its end, and its next start, close a LUKS left open by a kill.
- The monthly scrub waits for it (`After=`); one that runs is stopped, as `replace` does.
- Runner-up, `Plan`'s: one unit, `Type=notify`. It gives the mount and the key to the unit that holds the logins.

### 4. What the owner sees, and does

- The screen and the journal, as it begins: `reading <disk>, the only whole copy of the fast data, before <old> comes
  back: about 12 minutes. The data open by themselves.`
- `status`, and whoever enters (`users.motdFile`): `41% read, until about 14:20`.
- A latent block: `the fast data hold blocks that do not read. <leg> of <old> stays out, as it was the day it went out:
  it may be the only one that holds them. What else that disk holds may be in use: leave it connected.` Then:
  1. `sudo journalctl --grep='scrub.*path'` names files, not all when they are many: the next read names more.
  2. `sudo monad-disks look <old>` opens a shell that sees the old disk, and the fast data when closed, both read-only.
     A file of the system is copied back from there; one of `/nix/store`: `sudo nix-store --repair-path <path>`.
  3. `sudo monad-disks look --write <old>` opens the fast data to write, once the owner types `write` under: `From now
     on <old> is further behind: what you write is on one disk`. Copy each file back, or delete it.
  4. `sudo systemctl restart monad-disks-return` reads again.
- With no file named, the block is of btrfs itself or of the LUKS header: `copy the files out of both disks, with look;
  disconnect <old>; then install again`, as an installation erases every disk it is given.
- `look` opens as the read does, and the old disk does not change (VM). It is a unit with a terminal, whose end closes
  all, also with the shell, the client or the terminal killed (VM). It stops the read.
- `--write` voids the record: all is read again, hours on an 8 TB disk.
- **A rule that changes**: a mark of md on a block of the disk in use no longer keeps the other out by itself.
- After a clean read it lies in free space, or on one of two copies of a block of btrfs, which the monthly scrub mends.

### 5. The guard

- Its times stay. When it restarts a version not confirmed, the read stops and goes on after.
- An update while the fast data are closed keeps its version, once `792b13be` is in `main`.

## The time

| Disk | All of it | Half full |
| --- | --- | --- |
| NVMe, 1 TB: 0.9 GB/s (VM, busy PC), 1.2 (`disks-server`), 2.2 (btrfs's authors) | 8 to 19 minutes | 4 to 10 |
| SATA SSD, 960 GB, 540 MB/s | 30 minutes | 15 |
| Hard disk, 8 TB, 215 MB/s at best | 10 to 20 hours | 5 to 10 |
| The system of `r2d2`, 64 GiB on NVMe, open meanwhile | 1 minute | |

- Then md copies, with the data open, at 200 MB/s at most (`md.c`): 83 minutes for 1 TB, as today.

## The exception to ADR 0035, for the user

To open the fast data on one disk while the read runs, then copy: the services come back at once, not after 4 minutes to
20 hours. Its cost: what they write meanwhile is on one disk, lost if it dies before the copy ends; and a slower read.
The copy already takes that risk. ADR 0035 refused it as nobody would know: `status` now says it. Not adopted.

## Conflicts

Resilient beats Fast: the fast data stay closed as long as the read.

## Pre-mortem

1. *It said clean and had read nothing*, as md does, or forgot a block. Choice 2; a test for each way a call ends.
2. *The read never ended*: a disk mute under it. `status` says when it last moved.
3. *The owner went back to an older version, which copied with no read.* No server runs one: the first version
   installed holds the whole gate (ADR 0132).

## Doors and blast radius

- **One-way: the return erases the old disk**, as today, in fewer cases. The test before the release: `disks-read`.
- **For the user to sign before the first server, not signed yet**: a block read at 14:00 that breaks at 15:00, before
  its copy at 15:20, is lost, also when the old disk had it.
- That window: at most 6 minutes for the system of `r2d2`, 83 for 1 TB, 80 for 960 GB, 20 hours for 8 TB; after a
  restart 7 days more.
- **Why not copy each part as soon as it is read**: md can (`sync_max`), but the first part holds the start of btrfs. A
  bad block found later would find the old disk no longer a file system, and its file gone.
- **An older version copies over an old disk with no read**. No server runs one (ADR 0132), and no message tells the
  owner to disconnect the old disk: another leg of it may be in use, and its loss closes the fast data (ADR 0035).
- The rest is two-way. Reach: servers with two disks, none in use. Wrong: an old disk stays out, `status` exits 1.

## Surface

| Entry | Need | Threat | Test |
| --- | --- | --- | --- |
| `monad-disks-read`, root: may mount, and open the fast data | the scrub | a btrfs made on purpose: the one the start mounts | nix-unit: its sandbox, whole |
| the greeting, for whoever enters | G6 | names of files: it gives none | `go test`, literal |
| what `look` opens, for root | G2 | another account reads it: only its shell sees it | `disks-read` |
| `dm-snapshot`, `loop`: two modules of the kernel | nothing written | none new: root alone uses them | `disks-read` |

## Data and code

Nothing new in the data of a server.

## Tests

| Test | Level | Holds |
| --- | --- | --- |
| each end of a call: clean, lost, a super block, cancelled, busy; two whole disks, one with a mark; the second judgement refuses | `go test` | 1, 3 |
| the record: other disks, one that drops out in a part or after the last, 8 days, tomorrow, a part not clean, `--write` | `go test` | 2, 4 |
| the words: a file, `/nix/store`, no file and an installation | `go test`, literal | 4 |
| the units, whole; `After=` of the monthly scrub; `users.motdFile`; a server with a swapfile is refused, as a scrub skips it | nix-unit | 1, 3, 4 |
| `disks-read`: `latent.sh`, red today; the checksum of the disk in use, with a log to replay; md's `check` reads 0 sectors | VM, only CI | 1 |
| the same: a power cut, a `reboot`, a kill and a `replace` in the read; the data and a service open; `look`, its terminal killed | VM, only CI | 2, 3, 4 |
| `disks-spares`: a third disk with no place yet; a spare that took the place | VM, only CI | 3 |

## Plan

After increment 1 of the mute disk (ADR 0133), which changes the same files.

| # | What | Files, in `modules/disks/`, with their tests | Lines |
| --- | --- | --- | --- |
| 1 | the read of the system: unit, record, second judgement, stop, plain words; ADR 0139. The fast data come back as today | `program/internal/sets/{read,scrubbing}.go`, new; `{return,join,replace}.go`, `main.go`; `server.nix`, `tests.nix`; `vm-test/read.nix`, new, `server.py`; `return.md`, `program.md` | 750 |
| 2 | the read of the closed fast data: the snapshot, the opening at the end, three disks | `sets/opening.go`, new; `read.go`, `return.go`; `server.nix`; `vm-test/spares.nix`; `return.md`, `halves.md` | 500 |
| 3 | `look`, and `look --write` | `sets/look.go`, new; `main.go`; `server.py`; `program.md` | 450 |
| 4 | the time left, the greeting, the steps for a latent block | `read.go`, `health.go`; `server.nix`; `server.py`; `program.md` | 400 |

- The gate of ADR 0132, "no server goes into use before", ends with increment 4: the first version installed on a server
  already holds all four.

## Rollout

- A deployment, then the next start with an old disk. To look: `systemctl status monad-disks-read`, `monad-disks
  status`. An old disk that comes back with no read in the journal is a fault: go back.

## To decide

Answered by the manager session, delegated by the user, on 2026-12-26:

1. **One-way: the old disk is erased after the read, with the window of "Doors" left.** Recommended: accept. Answer:
   yes; the user signs it before the first server.
2. **The unit opens the closed fast data for itself (ADR 0035).** Recommended: ADR 0035 stands, as no service gets them.
   Answer: yes, if nothing is written on them, proved by the checksum. Hence the snapshot.
3. **`look` (ADR 0035: the owner acts).** Recommended: yes. Answer: yes, read-only; writing is a step apart, with a word
   to type; it voids what was clean; its end closes all.

## Independent design

`Plan` chose otherwise on three points:

- It reads the whole leg with `dd`, 1 GiB at a time. Its record of parts is taken (choice 2), the read refused (choice
  1).
- One unit, `Type=notify`: refused in choice 3.
- A block is mended by hand, by `dd` from the old disk to md. Refused: a stale block goes in unseen.

## Independent critique

- Level: full, because the return of a disk is a one-way door.
- Critic: `.claude/agents/critic.md`, two at once, each with one half of the checklist.
- Count A: 10 findings: 10 accepted, one in part, 0 rejected, 0 to decide; the half refused withdrawn after the
  rebuttal. Cost: 177651 tokens, 4.1 minutes.
- Count B: 10 findings: 10 accepted, 0 rejected, 0 to decide. Cost: 166917 tokens, 3.8 minutes.

| # | Gravity | The finding | The fix | Lesson |
| --- | --- | --- | --- | --- |
| A1 | blocking | going back to an older version erases the last good copy | "Doors": no server runs one; its words went in increment 1, as they told to pull a live copy | `held:` `checklist.md`, "Deployment and update" |
| B1 | blocking | the place that btrfs saves can be ahead of the errors it counted | our own call, in parts (choice 2) | `bar:` below |
| B2 | blocking | that place may be of the monthly scrub, with other disks | a record of ours, 7 days | `work:` |
| A2, B3 | important | a stop during the read hangs | the program cancels its call; `disks-read` restarts in it | `held:` `.claude/skills/progetta/SKILL.md`, the best practice underneath |
| B4 | important | a kill leaves the LUKS open, and the data closed | closed at its end and at its start | `held:` `.claude/skills/implementa/SKILL.md`, a program that starts a helper |
| A3, B6 | important | the guard, asked for, was missing | choice 5 | `held:` `.claude/skills/progetta/SKILL.md`, each part of the request |
| A4 | important | a spare in the place makes the wait endless | it ends when the array is whole; the system stays first | `work:` |
| A5 | important | a file of `/nix/store` cannot be copied back | its own step | `work:` |
| A6, B5 | important | the journal does not name every file, nor a block of btrfs | the words of choice 4 | `work:` |
| A7, B8 | important | the ADR did not say that a mark no longer keeps a disk out | its Decision | `held:` `claude_docs/README.md`, what an ADR says |
| B7 | important | increment 2 named a command of increment 3 | the order of the plan | `held:` `checklist.md`, a message names a step that exists |
| B10, after the rebuttal | important | with three disks, one in use drops out in the read, and its reads proved nothing of the other | the disks compared around each part, and before the return | `work:` |
| A, after the rebuttal | important | "install again" erases the old disk too | its words | as A1 |

- Minor, accepted: A8, A9, B9, and four of the rebuttals.
- `bar:` for the bar of `.claude/skills/progetta/SKILL.md`: "A saved state that a later run trusts: read at its source
  what it counts at the moment it is written." In the list of the user, not written.

## Sources

Read on 2026-12-26, at the versions of `flake.lock`: Linux 6.18.68 (`md.c`, `raid1.c`, `dm-snap.c`,
`btrfs/{scrub,disk-io,block-group}.c`); mdadm 4.6; btrfs-progs 7.3; systemd 262.2; nixpkgs (`btrfs.nix`, `pam.nix`,
`switch-to-configuration-ng`); Linux-PAM 1.7.1, where 1.7.3 is pinned.

Speeds: Linux commit `ae76d8e3e135` (2.2 GB/s); `docs/benchmarks/disks-server.md` (1174 MiB/s); the datasheets of the
Micron 5400 (540 MB/s) and of the WD80EFPX (215 MB/s, one block lost in 10^14 bits at most); 20 hours is what an HGST
HUH728080ALE600 says of its own long test.

Trials in virtual machines: each "(VM)" above. Not verified: a real disk; how many files the journal names on a large
bad area; a kill in the middle of a part.
