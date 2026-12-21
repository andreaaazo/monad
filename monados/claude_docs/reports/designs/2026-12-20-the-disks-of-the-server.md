<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the disks of the server, 2026-12-20

- Budget: 2600 words (the user decided, 2026-12-20)
- Skill: /progetta
- Commit read: `a2a46b1`, with the specs, the first design, its review and ADRs 0035 to
  0039, not yet committed, in the worktree `server-disks-spec`.

## Summary

Every disk holds an ESP, a system member and a data member. The system is md RAID1 over
every disk, slower kinds write-mostly, under LUKS and btrfs DUP, so it boots with any disk
gone. Each data set is pinned in the host: btrfs RAID1 over two or more disks of a kind,
or, for a lone fast disk, an LVM raid1 with integrity and a write-mostly partner.
It lives in `modules/disks/`; the server role waits (ADR 0039). Level: full, a one-way
door of a critical part.

## Goals

- R1 to R10 of `claude_docs/reports/specs/2026-12-19-the-disks-of-the-server-2.md`, each
  with its test in "Tests"; the eleven findings of
  `claude_docs/reports/reviews/2026-12-20-design-the-disks-of-the-server.md`:

| Finding | Answered by |
| --- | --- |
| 1, lone fast disk, tiers moving | choices 2 and 3; sets pinned in the host |
| 2, a leg never read | choice 3, the monthly sequence |
| 3, `mdcheck` missing | choice 6, a timer of the slice |
| 4, increment 2 | increments A and C apart; readers listed |
| 5, root for R7 and R9 | choice 6, a state file |
| 6, the benchmark | choice 7 and increment B |
| 7, NOCOW | choice 3, refused |
| 8, the saved copy | "Tests": the workstation's tests as they are |
| 9, unread claims | each read again, in "Sources" |
| 10, `PROGRAM` | choice 6 |
| 11, services | choice 6, `RequiresMountsFor` |

- X, set now: against the same disks bare, reads within 10% (the noise of the benchmark);
  writes within 10% of the bare speed divided by the copies a set writes on each disk:
  at least 45% with DUP, 90% with btrfs RAID1; a write-mostly mirror against its slower
  disk.
- Asked: with one fast disk, "Specchio md con HDD write-mostly (Recommended)", then, told
  that DUP takes half of it, "LVM raid1 con integrità (Recommended)" (ADR 0040). The new
  shape: "Sì, questa forma (Recommended)" (ADR 0040, which replaces 0038).
- Weights, once: never lose data, a constraint; then Resilient, Fast, Optimized,
  Verifiable; principles 8 and 10 break ties.

## Non-goals

- Remote access, network, boot from every ESP, users, the server role, the installer:
  their specs first (ADR 0039). Alerts, the offsite copy, the services.
- The machine stolen with its stick: `/security-analizza`.
- Parity for the system or the fast data: their sets are small, mirrors serve them.

## Choices

Critique of every choice: PENDING, the two critics of `/revisiona`.

### 1. Where it lives

- `monad.disks.layout`, an `attrTag` of `workstation` (`main`, `bulk`, `hibernation`,
  `battery`) and `server`; `reservedSize` stays, read-only, computed by the layout.
- Rejected: a new slice, which copies LUKS and `reset-root` (principle 9); a `nullOr`,
  where both layouts could be set.
- Readers of the old paths, all in increment A: `modules/disks/` (`options.nix`,
  `layout.nix`, `home.nix`, `root.nix`, `initrd.nix`, `crypttab.nix`, `tests.nix`),
  `roles/workstation.nix:25-32`, `installer/program/internal/installation/nix/plan.nix:16,20`,
  `installer/program/tests.nix:56`, `modules/persistence/tests.nix:48`.

### 2. Partitions and sets

- Each disk: an ESP of 4 GiB, a system member of `systemSize` GiB, a data member with the
  rest; a partner disk adds a member as large as the lone fast disk's data.
- The host states for each disk its `device`, `type` and `set` (`fast` or `large`), and
  `partner` when the fast set has one disk: written once, never derived again, so a disk
  added later moves no other (R5, A1).
- Refused, each naming its fact: a set of one disk on a machine of two or more, unless it
  is the fast set with a `partner` of a slower kind; a partner of the fast set's kind; a
  `systemSize` past a disk; a disk twice; one disk without `alone`.

| Option | Resilient (R2) | Fast (R6) | Formats again (R5) |
| --- | --- | --- | --- |
| Status quo | no server | none | none |
| Tiers derived from the kinds (first design) | a lone fast disk unmirrored | yes | when a faster disk joins |
| One pool of every disk | yes | no: btrfs reads by `pid` only (`fs/btrfs/sysfs.c:1320-1324`, v6.18) | no |
| Pinned sets, a write-mostly partner | yes | reads from the fast disk | no |

- Chosen: pinned sets with a partner, the owner's answer. It loses on Minimal: three
  stacks in all.

### 3. Stacks

| Set | Stack | Repair (R3, R10) | With a disk gone at boot |
| --- | --- | --- | --- |
| System | md RAID1 on every disk, slower kinds write-mostly; LUKS; btrfs DUP | see below | starts after 30 s (`mdadm-last-resort@.timer`) |
| Fast, two or more disks | btrfs RAID1, metadata RAID1C3 from three | native, every copy (`ch-scrub-intro.rst:13-18`) | waits (`64-btrfs.rules.in`) |
| Fast, one disk | LVM raid1 `--raidintegrity y`, the partner write-mostly; LUKS; btrfs | integrity, every leg (`lvmraid.7`, "DATA INTEGRITY") | waits: only a complete VG activates (`lvmautoactivation.7`) |
| Large | btrfs RAID1, or md RAID5/6 over dm-integrity if the benchmark picks it (ADR 0036) | native | waits |

- md repairs a read error from the other leg, `check` counts mismatches, `repair` copies
  one leg over the others (`md.4:748-792`, mdadm 4.6). So, each month: `check`; when
  `mismatch_cnt` is above 0, `repair`; then a btrfs scrub, where DUP restores a copy that
  `repair` spread. A block is lost only when both its DUP copies are bad on every leg.
- Write-mostly, one member at a time: disko puts its `extraArgs` before every member
  (`lib/types/mdadm.nix:66-73`), so its `postCreateHook` writes `writemostly` to the
  member's `state` in sysfs (`Documentation/admin-guide/md.rst:539`, v6.18).
- The LVM raid is md's RAID1 through dm-raid; disko declares it (`lvm_vg.nix`, `lvm_type`,
  `extraArgs`), and `lvchange --writemostly` marks the partner in its hook (Plan, lvm2
  2.03.41, not reread). Rejected for it: md with DUP, which takes half the fast disk.
- NOCOW refused on every server set: it turns off checksums (`ch-scrub-intro.rst:20-24`).
- Rejected: dm-integrity under the system md, as the initrd of NixOS carries six
  generators, not `integritysetup` (`initrd.nix:626-632`), a workaround; its journal
  writes twice as DUP does (`integritytab.xml:81-86`, v262.2). btrfs RAID1 for the
  system, which waits at boot. LUKS2 `--integrity`, "EXPERIMENTAL"
  (`cryptsetup.8.adoc:556`).

### 4. ESPs

- One plain ESP per disk, `nofail`, their mount points a read-only option; GRUB on each
  is the boot slice's spec (ADR 0039).

### 5. Unlock and keys

- As ADR 0037: the stick's raw partition by PARTUUID, `keyFileTimeout`, then the
  passphrase (`luksroot.nix:168-196`); data sets through crypttab from `/persist/keys`.
- One recovery passphrase on every device, typed once: `password-cache=yes` by default
  (`crypttab.xml:684-688`, v262.2).

### 6. Checks, state, events, joining, services

- R10: a monthly timer of the slice runs the sequence of choice 3 on the system md through
  `md/sync_action` (`md.4:748`), and `lvchange --syncaction check` on the LVM raid (Plan);
  `services.btrfs.autoScrub` (`btrfs.nix:55-56`) on every btrfs. `mdcheck_start` of mdadm is not used: its script is not in the package
  (`Makefile:165`; `package.nix:31-49`).
- R7 and R9: a root oneshot, on a timer of 10 minutes and on each md event, writes
  `/run/monad-disks/state`, 0644: the disks of the host missing, the repair under way, the
  last check, an ESP not mounted. `monad-disks status` prints it with no privilege and
  exits 1 when a set is not whole; the login prints it.
- md events: mdmonitor needs `MAILADDR` or `PROGRAM` (`swraid.nix:59-63`); `PROGRAM` is a
  handler that only starts the oneshot.
- R5: `monad-disks join` and `replace`, through `sudo`, refuse a disk with any signature
  unless the person types its path and `erase`; they partition, open LUKS with the
  system's key, `mdadm --add` (and `--write-mostly`), `btrfs device add` and balance, or
  `btrfs replace`, and print the lines `host.nix` needs. disko adds no member
  (`lib/types/btrfs.nix:154`, `lib/types/mdadm.nix:64`).
- R8 and ADR 0035: the data mount points are a read-only option; a service of a data set
  takes `RequiresMountsFor` on it, so it stays stopped while the data wait.

### 7. The benchmark

- `modules/disks/benchmark/` gains server scenarios on disks that cost their writes:
  `null_blk` with its `mbps` and `completion_nsec` limits for the NVMe (Plan), QEMU's
  throttling for the others: bare disks of each kind; the system stack; the two fast
  stacks; btrfs RAID1 against md RAID5 over dm-integrity for the large set.
- Its result, against X, goes to an ADR; the losing scenarios leave the benchmark in the
  same pull request. Cost: 6 to 40 more minutes of CI after each merge (inferred by Plan
  and by me), measured by increment B.

## Conflicts

- Resilient against Fast: a lone fast disk writes at its partner's speed; Resilient wins.
- Resilient against Optimized: the system on every disk, DUP; Resilient wins.
- Native against Fast: DUP over dm-integrity; a tie on writes, so native wins.
- Agnostic against Minimal: md, LVM and btrfs; the owner's answers.

## Pre-mortem

1. A write-mostly flag or LVM's integrity does not hold: the superblock keeps the flag
   (`md.c:2181`, Plan), lvm2's build is not read; the VM test of increment D reboots and
   corrupts a leg. If one fails, the shape goes back to the owner.
2. btrfs RAID1 keeps reading a disk that vanished (`ch-scrub-intro.rst:26-28`): R2's VM
   test, in increment C, before any server.
3. DUP slows `/nix` below X: increment B measures it first; dm-integrity then needs its
   initrd generator, in an ADR.

## Doors and blast radius

- One-way: the partitions, sets and stacks of a formatted server; none exists, so no
  migration and no backup; the tests before the release are the VM tests and, later,
  `test:iso`; the owner's yes is To decide 1.
- Two-way: increment A changes no value of vader (its unit tests unchanged, `flake:check`,
  `test:iso`); every other increment until the first install.
- Blast radius of A: vader's evaluation and the installer of the ISO.

## Surface

- The stick's key unlocks the system: ADR 0037, `/security-analizza`.
- mdmonitor runs as root, as mdadm ships it; its `PROGRAM` only starts the oneshot.
- The oneshot runs as root and writes one file readable by all, with paths by id and
  states, no serial: test, its content in the VM test.
- `monad-disks join` runs through `sudo` and erases a disk: test, it refuses a disk with
  a signature.
- No port, no new source of code.

## Data and code

- One deployment per host: `host.nix` holds each disk's `device`, `type`, `set`,
  `partner`, `systemSize`, `alone` and the stick's PARTUUID; the code derives the rest.

## Tests

| Test | Level | Where | Confirms |
| --- | --- | --- | --- |
| Each refusal of choice 2, each at its edge; NOCOW absent | unit | PC, CI | R1, choice 3 |
| The derived members, write-mostly, crypttab lines, timers, `PROGRAM`, mount points | unit | PC, CI | choices 2, 3, 6 |
| The workstation's unit tests, unchanged but for the path | unit | PC, CI | increment A |
| 2 NVMe and 1 HDD with a stick: R2 under synced writes, R3 on each leg, R4 with and without the stick, R8 with a service stopped | VM | CI | C |
| 1 NVMe and 2 HDD: R2, R3 on each LVM leg, R6, write-mostly after a reboot | VM | CI | D |
| R7, R9, R10 forced | VM | CI | E |
| An HDD hot-added, then a faster disk: no reformat, no set moved (A1) | VM | CI | F |
| Server scenarios against X | benchmark | CI | B |

## Plan

- A. `monad.disks.layout`, the workstation only, no value changed: the readers of choice 1,
  with `modules/disks/vm-test/machines.nix:74-79` and `benchmark/machines.nix:82-90`;
  `task docs`; `claude_docs/code/modules/disks.md`, `roles.md`, `installer.md`.
- B. The benchmark of choice 7; its ADR; the losers removed.
- C. `layout.server` for one kind and one disk: the system, btrfs RAID1 sets, ESPs, the
  stick, crypttab, NOCOW refused, mount points; unit and VM tests; `disks.md`.
- D. Mixed kinds: write-mostly system members, the LVM partner mirror; its VM test.
- E. The monthly sequence, the oneshot, `monad-disks status`, the login, `PROGRAM`.
- F. `join` and `replace`; their VM test with A1.
- After ADR 0039's specs: the role, GRUB on every ESP, the installer, `test:iso`.

## Rollout

- A reaches vader at its next update, with nothing to do; the signal back: vader's
  `flake:check` or `test:iso` red, then revert. B to F run only in CI until the installer
  and the owner's first install; then `monad-disks status` exits 0.
- After the first install a revert changes code only: a formatted layout changes only by a
  fix forward.

## To decide

| # | Choice | Recommendation | Answer |
| --- | --- | --- | --- |
| 1 | The one-way shape: every disk with an ESP, a system member and a data member, sets pinned | this shape | "Sì, questa forma (Recommended)": ADR 0040; the yes on the format waits for the first server |
| 2 | A lone fast disk: md with DUP, or LVM raid1 with integrity | LVM | "LVM raid1 con integrità (Recommended)": ADR 0040 |

## Independent design

- Plan gave every disk a large member and the fast disks a fast member of `fastSize`;
  this design pins a set per disk, which needs one size fewer. Plan's wins only where a
  disk should serve both sets.
- Plan put the benchmark last, measuring the chosen stacks; here it comes first, as ADR
  0036 asks it to weigh parity for the large set.
- Plan's X allows writes twice as slow on every set; here the bound follows the copies
  each set writes, which is tighter for btrfs RAID1.
- Taken from Plan: LVM raid1 with integrity (the owner's answer), `null_blk` with limits,
  the readers its search found and mine missed.

## Independent critique

- Level: full. The two critics of `/revisiona` read this design; no critic ran here.

## Sources

- nixpkgs `23bf3288`: `initrd.nix:626-632`, `systemd-unit-options.nix:65-68`,
  `luksroot.nix:168-196`, `tasks/filesystems/btrfs.nix:55-56`, `swraid.nix:59-63`,
  `pkgs/by-name/md/mdadm4/package.nix:31-49`, `pkgs/by-name/lv/lvm2/package.nix:42`.
- disko `a4a30114`: `lib/types/mdadm.nix:64-73`, `lib/types/btrfs.nix:154`.
- Linux `v6.18`: `fs/btrfs/sysfs.c:1320-1324`, `Documentation/admin-guide/md.rst:539`.
- mdadm `4.6`: `md.4:248,748-792`, `mdadm.8.in:756-760`, `Makefile:165`.
- btrfs-progs `v7.3`: `ch-scrub-intro.rst:13-28`. systemd `v262.2`: `crypttab.xml:684-688`,
  `integritytab.xml:81-86`. cryptsetup `v2.8.8`: `cryptsetup.8.adoc:556`.
- Tools: nix of the machine, `gh` 2.107.0, `curl`, `wc -w`; read 2026-12-20.
- From Plan, not reread: `lvmraid.7`, `lvmautoactivation.7`, `lvm_vg.nix`, `md.c:2181`,
  `null_blk/main.c`; whether lvm2 is built with integrity.
