<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of a server installed from the ISO, 2026-12-26

- Budget: 3000 words (the session `manager-sessioni-claude`, which the user delegated, 2026-12-26)
- Skill: /progetta
- Commit: `ead5b7b0`

A *set* is the disks that hold one copy of the data between them; the *partner* is the larger disk
that mirrors a lone fast one; the *ESP* is the partition a disk starts from; the *stick* holds the
key of the system.

## Summary

- `installer install <host>` installs a server as it does a workstation: it asks everything before
  the erase, one screen a step, works out the layout of the disks, writes the key on a stick, and
  writes the start last.
- It lives in `installer/`; `modules/disks/server.nix`, `modules/boot/seal.sh` and
  `contracts/person/` change little.
- Level: full: one-way doors, and `installer/` is a critical part of `claude_docs/overview.md`.

## Goals

The installer refuses the role server (`notYet` of `schema.nix`), so the owner has no way to build
their homelab. They install once, at home, offline, with no second PC on. It answers increment 6 of
`claude_docs/reports/plans/2026-12-25-the-server-and-cloud-roles.md`, and its 9.

| Goal | Met when |
| --- | --- |
| Any number, size and kind of disks, no identifier or size to work out (H4) | each shape of a table passes the real `refuse`, and `sgdisk` cuts it on empty files of the real sizes |
| Each missing fact named at once, beside what was found (H14) | a Go test for each fact |
| Nothing erased but what the last screen names, after the word `erase` (H4, H5) | `installer-server`: a disk not chosen keeps its bytes |
| A cut leaves no machine that starts half made | `installer-cut`: no disk starts, the same command then ends |
| It holds only its own secrets and files (S13) | `installer-server` searches the store and `/persist` |
| The least machine: 2 threads with no AES, 4 GiB, one SATA disk, no graphics card after, and its two faults (H19) | `installer-server` is that machine; `ISO least`, from the ISO itself |

Is increment 4 of the plan closed? Its format is decided (ADRs 0113, 0119, 0123, 0126). Open: the
user's yes in person to its losses, and `fio` on the first real server before its data. They hold
back the first real erase, not this design.

## Non-goals

- BIOS (ADR 0089): the ISO starts by UEFI alone, so such a PC shows no screen of ours; the README
  says it.
- Updates (H14's last line, increment 7 of the plan), and the cloud.
- Resuming: a cut installation starts again from the first question, for resuming would trust
  half-written disks.
- Keeping data on a chosen disk: it is erased whole.

## Choices

Weights: Resilient 5, Agnostic 4, Minimal 3, Verified 3, Private 2. The first three choices, with
their options, are ADR 0130; here is what it leaves out.

### 1. The layout is worked out

- The screen says in plain words the room, what the loss of one disk costs, what stays unused, and
  the time.
- Two disks of one size and two kinds, as an NVMe and a SATA SSD of 1 TB, cannot be a pair today:
  the partner keeps a partition of its own, and `sgdisk` stops after the wipe (trial). The data of a
  lone `md` disk will end 64 MiB sooner, which cuts them all (trial). No real server exists: the
  change is free now, one-way later.
- Before the erase the installer works out each partition of each disk, and refuses with the size
  that lacks.

### 2. Everything is asked before the erase

- The installer draws the recovery passphrase, shows it, clears the screen and asks two groups. The
  hook of `server.nix`, which shows it in the middle of the format and waits for Enter, does neither
  when that is done.
- Runner-up: keep that hook, and ask there. Less code, but who has not written it finds out with the
  disks erased.

### 3. The start is written last

Order: stick, wipe, format, files, password, keys, identity, then `nixos-install`, whose last act
writes the start; then each ESP is read back. A workstation has its store on the disk only after its
start (`switch-to-configuration-ng`): `seal.sh` will sync it before, as `mirror.sh` does. Rejected:
`--no-bootloader` and a step of ours, more code for the same order.

| Cut while | What starts | What the owner does |
| --- | --- | --- |
| before `erase` | what was there | the same command again |
| the stick is written | what was there; an old server asks its recovery passphrase | the same; the disks are whole |
| the disks are wiped (seconds) | nothing, or the old system of a disk not yet reached | the same |
| format, files, copy | nothing: the firmware finds no start | the same |
| the starts are written | the whole system; its next start writes the other disks | nothing |

Any failure says which step, what the disks hold now, and the one command to run, as `stateError`
does today.

### 4. The stick

The installer draws its PARTUUID, so `host.nix` is whole before the build. After `erase`, before any
disk, it writes the partition, reads it back past the cache, and stops with the disks whole when it
differs. It offers USB disks alone, never the ISO's (by its mount and its label, since "Copy to RAM"
frees the mount) nor a chosen one. Rejected: a stick made on the PC (H5); TPM (ADR 0037).

### 5. The kind of a disk (K7)

`ROTA` of Linux is wrong for virtio, and for a SCSI disk that says nothing. Chosen: the rotation
rate the disk states (`vpd_pgb1`, bytes 4 and 5): 1 is `ssd`, 0x401 or more `hdd`; virtio is `ssd`;
for a disk that states nothing the owner says whether it spins. Rejected: `ROTA`; timing the disk,
which varies.

### 6. What the ISO holds

One ISO (the user decided), with a second reference system, a server, beside the workstation: 546
MiB more, 460 of them firmware, which the ISO uses too, so a card that needs it shows its disks.
`boot.swraid` with `AUTO -all`: no old array is assembled. Rejected: an ISO per role; building the
server on the machine, which needs a network.

### 7. How it is proved

| Option | Before the merge | Cost |
| --- | --- | --- |
| Status quo: `test:iso` | no, after it | 18 minutes to build the ISO |
| `test:host` | no: it formats by disko images, never by the installer | none |
| **Entries of `test:slice`: the modules of the ISO and the real program, no image, only the closure of the ISO registered** | yes | 12 minutes each at most, or split (the plan) |

That machine starts in 12 seconds with 4 GiB, and holds the reference system as valid (trial). The
entries run side by side in VM (slices) when their derivation changes: at any change of the modules,
never of docs and reports.

### 8. What the server keeps

`/persist/monad` holds `monados/hosts/<name>/` alone (S13); the owner takes it from their PC with
`scp`, and opens a pull request. Rejected: the whole repository, with other people and hosts; a push
from the server, which needs a key of the forge there.

## What the owner sees

One screen each: 1 the machine, with every missing fact; 2 the keyboard of this session, since a
password typed on another layout is another password; 3 time zone; 4 repository; 5 who gets in; 6
the disks; 7 their layout, yes or again; 8 the stick; 9 the password, twice; 10 the recovery
passphrase, two groups back; 11 this one:

```text
ERASED, with every file on it:
  Samsung SSD 870 EVO 1TB   serial S5Y1NX0R   1.0 TB   SSD
     holds now: ntfs "Windows", vfat "EFI"
     becomes:   system and data
BECOMES THE KEY, erased too:
  SanDisk Ultra             serial 4C530001   32 GB    USB   holds now: vfat "PHOTOS"
NOT TOUCHED:
  WDC WD40EFRX              serial WD-WCC4E   4.0 TB   hard disk
  the stick of this ISO
If this one disk dies, everything on it is lost: keep a copy elsewhere.
About 40 minutes, with no more questions.
Type erase to go on; anything else stops here, and nothing has changed:
```

- Screen 5 offers the people of the ISO with a real SSH key, and shows its fingerprint to compare
  with the PC's. An invented person says so in its contract (`placeholder`, as a host by ADR 0079):
  it is not offered, nor taken from a `host.nix` already written. With nobody left it stops, and
  gives the steps: the key in `person.nix`, a new ISO.
- Before screen 11 both ends of each disk and of the stick are read (ADR 0118). A disk that shares a
  set (md, LVM, btrfs, ZFS) with one not chosen is refused, naming both: disko would remove the
  whole group.
- After it, each step says that it moves. The last screen gives the identity, the address and the
  MAC to write down, then: take out the stick of the ISO, leave the key.

## Conflicts

- Resilient against easy: the two groups typed back stay.
- Resilient against quick: dm-integrity writes every byte of the system and of `md` data, about 35
  minutes for an SSD of 1 TB, hours for a hard disk (inferred). Screen 11 says the time.
- Private against no second PC: serials, PARTUUID and the public SSH key are in a public repo.

## Pre-mortem

1. The owner loses the stick and never wrote the passphrase: two groups are asked back; increment 6
   opens a server with it.
2. No disk shows, for a card whose firmware the ISO lacks: it takes the server's, and screen 1 names
   each storage card with no driver.
3. The neighbours change the same files (the spare, the halves, the way back; #347, #365): the
   installer writes only `monad.disks.server`, and each increment starts from the latest `main`.

## Doors and blast radius

One-way; each is the user's, in person:

| Door | Choice, and why | Migration, backup, test |
| --- | --- | --- |
| The first erase of a real server | only after the home gate: 1 to 9 of the plan, with the spare, the halves and the way back, `/security-analizza` and `/sre-analizza prr`. The ISO refuses the role until 8, after it | the data copied elsewhere; every test below green |
| The layout, fixed at the format | worked out and shown; another one is a new installation | the table of shapes |
| The recovery passphrase, shown once | the owner's paper: nothing else opens the disks without the stick | two groups back; `installer-repair` |
| The real SSH key, public for good | a key made for the servers alone, after `/security-analizza` | none: Git keeps it |
| Serials and PARTUUID, public for good | ADR 0109; the PARTUUID opens nothing | none |

Two-way: the rest. Blast radius: increment 1 changes the installation and each update of
workstations, 5 a server.

## Surface

| What | Need, threat | Test |
| --- | --- | --- |
| The key on the stick, clear | a start with nobody there (ADR 0037); who takes machine and stick opens it | the ISO's stick is never offered |
| `/tmp/recovery`, in the RAM of the ISO | the format; gone at power off, never in the log | `installer-server` searches the log |
| The host key, made by the installer | `identity.nix` refuses a system without it | its mode and owner |

Nothing new listens.

## Data and code

Data of the host: disks, sizes, stick, repository, person, time zone. Code: the rule, the screens,
the order.

## Tests

| Test | Level, where | Confirms |
| --- | --- | --- |
| Shapes, 1 to 12 disks of each kind; two of one nominal size, NVMe and SATA, some MiB apart, in both orders: `refuse`, then `sgdisk` on empty files; one that does not fit stops before the erase | Go, nix-unit; PC, PR | 1, 5 |
| Each fact of H14, each failed step, the order, a set shared with a disk not chosen, screen 11 word for word | Go; PC, PR | 2 to 4 |
| `answers.py`, the real interview; an invented person refused, in a copy of `r2d2` too | `test:unit`; PC, PR | 2 |
| `installer-workstation`, `installer-server`, `installer-cut`, `installer-repair` | VM (slices), in the PR | 2 to 4, 6, 8, H13 |
| `vader` (increment 1), `r2d2` (3, 5) | VM (hosts), in the PR; installed by disko images, so it proves the system, never the installer | `seal.sh`, the hook, the login |
| ISO, `ISO least` | after the merge | 6, H19 |

## Plan

| # | What | Lines | In the PR |
| --- | --- | --- | --- |
| 1 | For every role: order of the writes, password before the erase, store synced, ESPs read back; the harness, with a workstation installed and cut; ADR 0130 in `code/installer.md` | 650 | `installer-workstation`, `vader` |
| 2 | After the three PRs of the spare: `prepare` for a server: lists and integers of the schema, rule, K7, H14, invented people; the 64 MiB | 950 | Go, nix-unit, `installer-server` up to a `host.nix` that evaluates, `disks-partner` |
| 3 | `install` of a server: references and firmware of the ISO, stick, screen 11, recovery, identity, files, S13 | 950 | `installer-server`, `r2d2` |
| 4 | Cuts of the stick, format, copy and starts; memory that runs out; a disk that does not open; two disks of one size | 500 | `installer-cut`, `installer-server` |
| 5 | H6, H7, H10: identity, address, disks at login, files in a pull request | 450 | `installer-server`, `r2d2` |
| 6 | H13, H11: repair with the ISO and the passphrase, one disk dead; a new key in, the lost one out; Secure Boot keys enrolled again | 800 | `installer-repair` |
| 7 | After 7 of the plan: H9 and H20 in `installer/README.md`, with the update and the lost PC | 300 | `test:unit` holds the commands |
| 8 | After the home gate and the user's yes: the role leaves `notYet`; `ISO least` | 200 | `test:unit` |

1, then 2, then 3. After 3, the numbers 4, 5 and 6 go side by side. Until 8 the harness alone sees
the role.

## Rollout

The owner builds the ISO from the repo (ADR 0066): a wrong increment is reverted, and the ISO built
again. 1 reaches workstations by `nh os switch`, and 5 servers; the check is the next start, the way
back `nh os rollback`.

## To decide

One-way, for the user in person, through the manager session; none holds back 1 to 7, which touch no
real disk or key.

1. The first erase of a real server only after the home gate, with the confirmations that wait: ADRs
   0095 (the start), 0108 (the halves), 0109 (serials in public), 0113, 0119, 0123 and 0126 (the
   losses of the format), and a server that keeps no repository (S13). Recommended: yes. Answer:
   waits for the user.
2. The real SSH key: one made for the servers alone, public in the repo (recommended); an authority
   that signs the keys, one more to keep; or a key typed at the installation, never in Git, which S2
   cannot check. Answer: built for the first, by the manager session; waits for the user.
3. The layout is the rule's, shown and accepted, and the passphrase lives on paper alone.
   Recommended: yes. Answer: the same.

## Independent design

- `Plan` chose the same rule but for the pair, the same order, harness and references, and found the
  sets that disko removes whole, the ISO's stick freed by "Copy to RAM", and the time of
  dm-integrity.
- It kept the passphrase in the hook, one group asked back: choice 2 says why not. It put the host's
  files in the home: here `/persist/monad`, the place the project has.

## Independent critique

- Level: full, because of the one-way doors and of `installer/`, a critical part of
  `claude_docs/overview.md`.
- Critic: `.claude/agents/critic.md`, two, A and B, each with one half of the checklist.
- Count A: 8 findings, one in the rebuttal: 8 accepted, 0 rejected, 0 to decide; 2 withdrawn after
  it. Cost: 225367 tokens, 3 minutes.
- Count B: 9 findings: 9 accepted, 0 rejected, 0 to decide; 1 withdrawn after the rebuttal; B1 kept
  for one line, now there. Cost: 197432 tokens, 4 minutes.
- Plan: 142668 tokens, 9 minutes; what it changed is in "Independent design".
- Trials: A3 and A4 by `sgdisk` on empty files, which also found the two disks of one size.

| # | Gravity | Verdict and fix | Lesson |
| --- | --- | --- | --- |
| A1, B3 | blocking, important | Accepted: the role was opened before the repair and the audits. The gate is the plan's, whole | `held:` `claude_docs/reports/plans/2026-12-25-the-server-and-cloud-roles.md`, "home gate" |
| A2, B4 | blocking, important | Accepted: the SSH key rested on ADR 0109, which is of disks. It is the user's question, with the three options of the spec, and the confirmations that wait are listed | `held:` `.claude/skills/progetta/SKILL.md`: every one-way door is in "To decide" |
| B1 | blocking | Accepted: an invented key was the only one offered. Such a person is marked, and refused in a `host.nix` already written too | `held:` `claude_docs/decisions/0079-a-placeholder-host-says-it-is-one-and-the-installer-refuses-it.md`, for hosts |
| B2, A4, A5 | blocking, important | Accepted: the rule refused an NVMe with a smaller SSD, and did not count the rest of the partner | `held:` `.claude/skills/progetta/SKILL.md`: a rule is read on each case |
| A3 | important | Accepted: `refuse` sees no size. `sgdisk` cuts each shape, and the installer checks before the erase | `held:` `.claude/skills/implementa/SKILL.md`: each check before a step with no way back |
| A6, B7 | important | Accepted: Secure Boot was a non-goal, and in increment 6. It is in scope, as the start of a server has it | `work:` this scope |
| A7 | important | Accepted: the two faults of H19 were missing. Increment 4 | `work:` this spec |
| A8 | important | Accepted: the role left `notYet` before the audits. Increment 8, after them | `held:` the same row of the plan |
| B5 | important | Accepted, read in the source: a workstation has its store on the disk after its start. Synced before, and cut there, in increment 1 | `held:` `modules/boot/mirror.sh`, for servers |
| B6 | important | Accepted: the new order of a workstation had no test in its pull request. `installer-workstation` | `held:` `.claude/skills/revisiona/checklist.md`, "Tests" |
| B8 | important | Accepted: ZFS was missing from the shared sets | `work:` disko removes them too |
| B9 | important | Accepted: one entry would pass 12 minutes. Four, side by side, each measured in its increment | `held:` `claude_docs/reports/plans/2026-12-25-the-server-and-cloud-roles.md`, "Conflicts" 4 |

## Sources

- Trials on 2026-12-26, in a VM, on the `diskoScript` of a server with one disk:
  - run again with everything open: exit 0, new file systems;
  - killed after 14 seconds, a mapping of cryptsetup left open, then run again: exit 0;
  - the power cut after 9 and 16 seconds: at the restart nothing is assembled, and no start was
    written; the second, run again: exit 0. With `/tmp` on a disk it stopped, on a `/tmp/recovery`
    left empty; that of the ISO is in RAM;
  - `sgdisk` on empty files, six pairs of sizes; the machine of choice 7, whose
    `register-nix-paths` failed, for increment 1 to mend.
- disko (pinned): `lib/default.nix`, `_legacyDestroy` then `_create`; `disk-deactivate.jq`;
  `lib/types/luks.nix`.
- nixpkgs (pinned): `iso-image.nix`, `nixos-install.sh`, `switch-to-configuration-ng`,
  `nixos/tests/installer.nix`.
- Linux 6.18.68: `virtio_blk.c`, `sd.c`, `scsi_sysfs.c`, `libata-scsi.c`. cryptsetup 2.8.8:
  `integritysetup.c`.
- The branches `worktree-spare-cut-copy`, `worktree-server-halves-rule`,
  `worktree-confirm-or-go-back`; #347, #365, #399.
- Not verified: a real disk, card, stick or firmware; the times; a cut with two disks or more; the speed of an NVMe as partner of
  a slower disk.
