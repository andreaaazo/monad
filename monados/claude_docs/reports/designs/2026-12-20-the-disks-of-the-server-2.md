<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the disks of the server, 2026-12-20

- Budget: 2600 words (the user decided, 2026-12-20)
- Skill: /progetta
- Commit read: `a2a46b1`, with the specs, the designs, their reviews and ADRs 0035 to 0040,
  not yet committed, in the worktree `server-disks-spec`.

## Summary

The system, and the data of a lone fast disk, are md RAID1 over dm-integrity on each leg,
under LUKS and btrfs: a bad block reads as an error, which md rewrites from a good leg,
and `repair` never runs. Every disk holds a system member: active on the fast disks, a
spare elsewhere. Each disk's set is pinned in the host. It lives in `modules/disks/`; the
server role waits (ADR 0039). Level: full, a one-way door of a critical part.

## Goals

- R1 to R10 of `claude_docs/reports/specs/2026-12-19-the-disks-of-the-server-2.md`, each
  with its test, and the twelve findings of
  `claude_docs/reports/reviews/2026-12-20-design-the-disks-of-the-server-2.md`:

| Finding | Answered by |
| --- | --- |
| 1, `repair` | choice 3: dm-integrity under each leg, `check` only |
| 2, LVM | choice 3: the system's stack |
| 3, writes at the HDD | choice 2: spares take no writes |
| 4, the benchmark | increment F, from `layout.server` |
| 5, R5 and A1 | choices 2 and 6; A1 in increment B |
| 6, the fixtures | choice 2, a shape for each mix |
| 7, parity waits | choice 3, its timer masked |
| 8, `join` | choice 6, no override |
| 9, `status` | choice 6, exit codes, a kept check |
| 10, hardening | choice 6 |
| 11, the language | choice 6, Go with `go test` |
| 12, LVM events | gone with LVM |

- X: reads within 10% of the same disks bare; writes within 10% of the bare speed
  divided by the copies a set writes on each disk: at least 45% with the integrity
  journal, 90% with btrfs RAID1; a write-mostly partner against its own bare speed.
- Asked, three times: the lone fast disk, where the system lives, and this shape. The
  owner: "Lo sai tu, applica le design characteristics" (ADR 0041).
- Weights, once: never lose data, a constraint; then Resilient, Fast, Optimized,
  Verifiable; principles 8 and 10 break ties.

## Non-goals

- Remote access, network, boot from every ESP, users, the role, the installer: their
  specs first (ADR 0039). Alerts, the offsite copy, the services.
- The machine stolen with its stick: `/security-analizza`.

## Choices

Critique of every choice: PENDING, the two critics of `/revisiona`.

### 1. Where it lives

- `monad.disks.layout`, an `attrTag` of `workstation` (`main`, `bulk`, `hibernation`,
  `battery`) and `server`; `reservedSize` stays, read-only.
- Readers of the old paths, all in increment A: `modules/disks/` (`options.nix`,
  `layout.nix`, `home.nix`, `root.nix`, `initrd.nix`, `crypttab.nix`, `tests.nix`,
  `vm-test/machines.nix:74-79`, `benchmark/machines.nix:82-90`),
  `roles/workstation.nix:25-32`, `installer/program/internal/installation/nix/plan.nix:16,20`,
  `installer/program/tests.nix:56`, `modules/persistence/tests.nix:48`. Host files set
  role settings, which do not move.
- Rejected: a new slice (principle 9); a `nullOr` beside the workstation (both settable).

### 2. Members and sets

- Every disk: an ESP, a system member of `systemSize` GiB, a data member; a partner adds
  a fast member of `partnerSize` GiB. The host states each disk's `device`, `type` and
  `set` (`fast`, `large` or `none`), and the `partner` of a lone fast disk: written once.
- The system md: active on the `fast` disks and the partner, which is write-mostly; every
  other system member a spare, which takes no write and rebuilds when a member fails
  (`md.4:710-718`, mdadm 4.6).
- A data set needs two disks, or one fast disk and its partner. A lone large disk is
  `none`: its member waits, empty, for a second (R5). One disk alone: `alone`, no copy.
- Shapes: 2 NVMe and HDDs; 1 NVMe, a partner HDD and other HDDs; 1 NVMe and 1 HDD, no
  large set; 2 NVMe and 1 HDD, the HDD `none`.
- Refused, each naming its fact: a lone fast disk with no partner, or a partner of its
  kind; a large set of one; a size past a disk; a disk twice.

| Option | Resilient | Fast (writes) | Optimized |
| --- | --- | --- | --- |
| Status quo, ADR 0040: every system member active | many failures | the slowest disk (`md.4:932-944`) | `systemSize` on every disk |
| The fastest kind only | one failure, then a rebuild by hand | the fast disks | the least |
| Active on the fast disks, spares elsewhere | one failure, rebuilt with nobody there | the fast disks | `systemSize` on every disk |
| Write-behind on the slow members | a synced write in RAM only, until it lands | the fast disks | as the first |

- Chosen: spares, by Resilient and Fast; they cost `systemSize` on every disk.

### 3. Stacks and repair

| Set | Stack | Waits at boot |
| --- | --- | --- |
| System | md RAID1 over dm-integrity on each member; LUKS; btrfs | no: starts after 30 s (`mdadm-last-resort@.timer`) |
| Fast, two or more | btrfs RAID1, metadata RAID1C3 from three | yes (`64-btrfs.rules.in`) |
| Fast, with a partner | as the system | yes: its last-resort timer `enable = false` (`systemd-unit-options.nix:65-68`) |
| Large | btrfs RAID1, metadata RAID1C3 from three | yes |

- A bad block under dm-integrity is a read error; md reads the other leg and writes it
  back, on a read and in `check`, which reads every block of every leg (`md.4:748-765`).
  `repair`, which copies the first leg read over the others
  (`drivers/md/raid1.c:2286-2293,2332`, v6.18), never runs.
- disko: a `preCreateHook` runs `integritysetup format` and `open` on each member, and
  the `mdraid` content names the device it opens (`lib/types/mdraid.nix:17-21`).
- The initrd: `/etc/integritytab` with `nofail`, and `systemd-integritysetup` with its
  generator through `storePaths` and `additionalUpstreamUnits`, as nixpkgs's
  `dm-verity.nix:33-41` does for verity: NixOS has no module for integrity, so this is
  that pattern, kept until a module exists (principle 8).
- Journal mode: bitmap misses what a crash corrupts (`integritytab.xml:81-86`, v262.2).
- Spares join by `mdadm --add --write-mostly` in the md's hook (`mdadm.8.in:756-760`),
  since disko makes every member active (`lib/types/mdadm.nix:64-73`).
- Rejected: btrfs DUP over md with a scrub per leg, half the space and a custom sequence;
  LVM raid1 with integrity, off for each repair (`lvmraid.7_main:789-794`, lvm2 2.03.41);
  btrfs RAID1 across kinds, half the reads from the HDD (`fs/btrfs/sysfs.c:1320-1324`);
  LUKS2 `--integrity`, "EXPERIMENTAL" (`cryptsetup.8.adoc:556`).
- Parity for the large set, md RAID5/6 over dm-integrity, is weighed by increment F (ADR
  0036), its last-resort timer masked too.
- NOCOW refused on every set (`ch-scrub-intro.rst:20-24`); data mounts `nofail`.

### 4. ESPs

- One plain ESP per disk, `nofail`, their mount points a read-only option; GRUB on each
  is the boot slice's spec (ADR 0039).

### 5. Unlock and keys

- ADR 0037: the stick's raw partition by PARTUUID, `keyFileTimeout`, then the passphrase
  (`luksroot.nix:168-196`); data sets through crypttab, from `/persist/keys`.
- One recovery passphrase, typed once: `password-cache=yes` (`crypttab.xml:684-688`).

### 6. The program and its services

- `monad-disks`, in Go with the standard library only, built as the installer is, with
  `go test` for each decision: `status`, `check`, `event`, `join`, `replace`.
- `monad-disks-state.service`, a oneshot each 10 minutes and on each md event: writes
  `/run/monad-disks/state.json`, 0644: a member missing, faulty or a spare in use, a
  rebuild, the last check, an ESP not mounted.
- `status`, with no privilege: 0 whole; 1 a set not whole; 2 the file missing or older
  than two runs. The login prints it (R9).
- `monad-disks-check.service`, monthly: md `check` on each md, then a btrfs scrub of each
  btrfs, in that order; its result in `/var/lib/monad-disks`, kept with `/var/lib/btrfs`
  through `monad.persistence.directories`.
- `event` is mdmonitor's `PROGRAM` (`swraid.nix:59-63`): it starts the state service.
- `join` and `replace`, through `sudo`: refuse a disk in `host.nix`, with holders or a
  mount, holding the stick, or with any signature, with no override; then partition,
  integrity, LUKS with the system's key, `mdadm --add` or `--replace`
  (`mdadm.8.in:1425-1431`), `btrfs device add` or `replace`; print the line `host.nix`
  needs. disko adds no member (`lib/types/mdadm.nix:64`).
- Hardening: both services `NoNewPrivileges`, `PrivateNetwork`, `ProtectHome`,
  `ProtectSystem=strict` with their paths writable, `CapabilityBoundingSet` of
  `CAP_SYS_ADMIN`; the state service also `ProtectKernelTunables`, which makes `/sys`
  read-only (`systemd.exec.xml:2370-2374`); the check writes `sync_action` there.
- R8: the data mount points are a read-only option; a service takes `RequiresMountsFor`.

## Conflicts

- Resilient against Fast: the integrity journal doubles writes, the price of a repair on
  every leg; Resilient wins.
- Native against Resilient: integrity in the initrd through nixpkgs's dm-verity pattern,
  not a module of its own; Resilient wins.
- Optimized against Resilient: a system member on every disk for a rebuild with nobody
  there; Resilient wins.

## Pre-mortem

1. The boot with a disk gone stops at dm-integrity: `integritytab` is `nofail`, md
   assembles over dm devices (`64-md-raid-assembly.rules`, Plan); inferred, the VM test
   of B boots with a member gone.
2. btrfs RAID1 keeps reading a vanished disk (`ch-scrub-intro.rst:26-28`): R2 in B.
3. The journal slows writes below X: F measures it; bitmap mode then needs an ADR.

## Doors and blast radius

- One-way: the members, sets and stacks of a formatted server; none exists, so no
  migration and no backup; the tests before the release are the VM tests and, later,
  `test:iso`; the yes on formatting the first server comes with the installer.
- Two-way: increment A, no value of vader changed; every other until the first install.
- Blast radius of A: vader's evaluation and the installer of the ISO.

## Surface

- The stick's key: ADR 0037, `/security-analizza`.
- In the initrd, `systemd-integritysetup` as systemd ships it.
- mdmonitor as mdadm ships it; its `PROGRAM` only starts the state service.
- Two root services, hardened as choice 6 says: test, `systemd-analyze security` with a
  threshold in the VM test.
- `join` and `replace` through `sudo`, erasing a disk only when blank: test, each refusal.
- The state file, readable by all: paths by id, as `host.nix` holds them.

## Data and code

- One deployment per host: `host.nix` holds each disk's `device`, `type`, `set`, the
  `partner`, `systemSize`, `partnerSize` and the stick's PARTUUID; the code derives the
  rest.

## Tests

| Test | Level | Where | Confirms |
| --- | --- | --- | --- |
| Each refusal of choice 2 at its edge; NOCOW absent; `serviceConfig` | unit, nix-unit | PC, CI | R1, choices 3, 6 |
| Members, spares, write-mostly, masked timers, `integritytab`, crypttab, mount points | unit, nix-unit | PC, CI | choices 2, 3 |
| `status` exit codes, the order of `check`, the refusals of `join` | unit, `go test` | PC, CI | choice 6 |
| The workstation's tests, only the path changed | unit | PC, CI | A |
| 2 NVMe, an HDD and a stick: R2 under synced writes, R3 on each leg, R4 with and without the stick, R8, a member gone at boot, the spare rebuilding, a third NVMe joined (A1) | VM | CI | B |
| 1 NVMe, 2 HDDs: R2, R3, R6, write-mostly after a reboot, a second NVMe replacing the partner (A1) | VM | CI | C |
| R7, R9, R10 forced, `systemd-analyze security` | VM | CI | D |
| Join and replace refused and done | VM | CI | E |
| Bare disks, each stack, md RAID5 over dm-integrity for the large set | benchmark | CI | F, X |

- Cost in CI (inferred): four VM tests of 5 to 10 minutes each, beside `test:slice`'s 4;
  the benchmark 6 to 40 more minutes, measured in F.

## Plan

- A. `monad.disks.layout`, the workstation only, every reader of choice 1; `task docs`;
  `claude_docs/code/modules/disks.md`, `roles.md`, `installer.md`.
- B. `layout.server`, one kind and `alone`: integrity in disko and the initrd, the system
  md and its spares, fast btrfs RAID1, ESPs, the stick, crypttab, NOCOW refused, mount
  points; unit and VM tests; `disks.md`.
- C. `partner`, `large`, `none`: write-mostly, the fast md set and its masked timer.
- D. `monad-disks` with `status`, `check`, `event`, its services; `go test` and VM test.
- E. `join` and `replace`; their tests.
- F. The benchmark from `layout.server`, X, the parity candidate; its ADR.
- After ADR 0039's specs: the role, GRUB on every ESP, the installer, `test:iso`.

## Rollout

- A reaches vader at its next update, with nothing to do; the signal back: `flake:check`
  or `test:iso` red, then revert. B to F run only in CI until the installer and the
  first install; then `monad-disks status` exits 0.
- After the first install a revert changes code only; a formatted layout changes only by
  a fix forward.

## To decide

| # | Choice | Recommendation | Answer |
| --- | --- | --- | --- |
| 1 | The shape: integrity under each leg, system spares, sets pinned | this shape | "Lo sai tu non lo io, applica le design characteristics": ADR 0041; the yes on formatting comes with the installer |

## Independent design

- Plan chose dm-integrity under each leg and spares on the other disks; my draft had btrfs
  DUP with a scrub per leg and the system on the fast kind only. Plan's wins on Resilient
  (every read repairs, a rebuild with nobody there) and Optimized (1% against half), and
  ties on writes: taken, with its `none` set and the integrity of the initrd.
- Plan put the benchmark fourth; here it is last, once the program exists; either order
  keeps it after the layout.

## Independent critique

- Level: full. The two critics of `/revisiona` read this design; no critic ran here.

## Sources

- Linux `v6.18`: `drivers/md/raid1.c:2280-2334`, `fs/btrfs/sysfs.c:1320-1324`,
  `Documentation/admin-guide/md.rst:496-501,539-541`. mdadm `4.6`:
  `md.4:248,710-718,748-792,930-950`, `mdadm.8.in:756-760,1425-1431`. lvm2 `v2_03_41`:
  `man/lvmraid.7_main:785-796`.
- systemd `v262.2`: `systemd.exec.xml:2370-2374`, `crypttab.xml:684-688`,
  `integritytab.xml:81-86`. btrfs-progs `v7.3`: `ch-scrub-intro.rst:13-28`.
- nixpkgs `23bf3288`: `dm-verity.nix:13-41`, `systemd-unit-options.nix:65-68`,
  `luksroot.nix:168-196`, `swraid.nix:59-63`. disko `a4a30114`: `lib/types/mdadm.nix:64-73`,
  `lib/types/mdraid.nix:17-21`.
- Tools: nix of the machine, `gh` 2.107.0, `wc -w`; read 2026-12-20.
- From Plan, not reread: `64-md-raid-assembly.rules:37`, `integritytab.xml:171-180`,
  `systemd-integritysetup` in the store output, the name `md_<name>` of a timer
  (`Incremental.c:457`); from the critics, `md.c:2180-2181`.
