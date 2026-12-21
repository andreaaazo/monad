<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the disks of the server, 2026-12-20

- Budget: 2600 words (the user decided, 2026-12-20)
- Skill: /progetta
- Commit read: `a2a46b1`, with the specs, the designs, their reviews and ADRs 0035 to 0042,
  not yet committed, in the worktree `server-disks-spec`.

## Summary

The design of `claude_docs/reports/designs/2026-12-20-the-disks-of-the-server-3.md`,
with its fourteen findings fixed: every md data array waits, each workstation read is
guarded, the checks are nixpkgs's scrub and one md oneshot, a reduced btrfs regains its
copies, and the names are pinned. It lives in `modules/disks/`; the role waits (ADR
0039). Level: full, a one-way door of a critical part.

## Goals

- R1 to R10 of `claude_docs/reports/specs/2026-12-19-the-disks-of-the-server-2.md`, each
  with its test, and the fourteen findings of
  `claude_docs/reports/reviews/2026-12-20-design-the-disks-of-the-server-4.md`:

| Finding | Answered by |
| --- | --- |
| 1, one md data array masked | choice 3: every md data array |
| 2, B before C | "Plan": each shape with its joins |
| 3, spares in disko | choice 2: a hook, a workaround named |
| 4, `PROGRAM logger` | choice 6: an absolute path |
| 5, workstation reads | choice 1: guards in A |
| 6, vader unchecked | "Rollout": its `drvPath` compared once |
| 7, `status` before a check | choice 6: exit 3 |
| 8, names | choice 2: a unit test of literals |
| 9, the check service | choice 6: `autoScrub` and one md oneshot |
| 10, `single` chunks | choice 4 |
| 11, CI | "Plan" and "Rollout" |
| 12, X | X against LUKS on one disk |
| 13, one disk | choice 1: `alone` |
| 14, docs | "Plan"; ADRs 0037 and 0041 |

- X: against LUKS and btrfs on one disk of the same kind, the benchmark's baseline
  (`claude_docs/code/modules/disks.md`, "Benchmark"): reads within 10%; writes within
  10% of that baseline divided by the copies a set writes on each disk: at least 45%
  with the integrity journal, 90% with btrfs RAID1; the partner shape against the
  partner's baseline.
- Weights, once: never lose data, a constraint; then Resilient, Fast, Optimized,
  Verifiable; principles 8 and 10 break ties.

## Non-goals

- Remote access, network, boot from every ESP, users (R9's login), the role, the
  installer: their specs first (ADR 0039). Alerts, the offsite copy, the services.
- The machine stolen with its stick: `/security-analizza`.
- More space when a disk joins an md set: it joins as a copy.

## Choices

Critique of every choice: PENDING, the two critics of `/revisiona`.

### 1. The schema

- `monad.disks.server`, a submodule with no default, beside the workstation's options,
  which do not move; each layout under `mkIf options.monad.disks.<its option>.isDefined`
  (`lib/modules.nix:1492`), an `apply` throwing when both are defined
  (`modules/disks/options.nix:81-86`).
- Guarded in A, as finding 5 asks: `crypttab.nix`, which reads `bulk`, and the
  assertions of `layout.nix` on `hibernation`.
- `alone`, a bool with no default: true is required for one disk, refused for two or
  more; it states that the disk's death loses all (the spec's FAQ).

### 2. Shapes, members and names

- Each disk: an ESP, a system member, a data member; a partner adds a fast member. The
  host states each disk's `device`, `type`, `set` (`fast`, `large`, `none`), the
  `partner`, `systemSize`, `partnerSize`, `fastStack` (`md` or `btrfs`) and `alone`.
- The stack of a set is fixed at format; a disk that joins keeps it:

| Shape at format | System | Fast data | Large data |
| --- | --- | --- | --- |
| One disk, `alone` | md of one member over integrity | md of one member over integrity | — |
| Two or more of one kind | md over integrity, all active | btrfs RAID1 | — |
| A lone fast disk and its partner | md over integrity, partner write-mostly, spares | md over integrity, partner write-mostly | btrfs RAID1 when two large |
| Two or more fast, slower disks | md over integrity, spares on the slower | btrfs RAID1 | btrfs RAID1 when two large |

- Joins: a disk of the active kind into an md set, `mdadm --add` and `--grow
  --raid-devices`; a slower disk into the system md, `mdadm --add --write-mostly`, a
  spare; into a btrfs set, `btrfs device add` and a balance; a lone `none` waits for a
  second to make the large set; a partner leaves with `replace OLD NEW`, `--replace
  --with` (`mdadm.8.in:1425-1431`).
- At format, disko creates each array with the fastest kind's members only, since it
  gives `--raid-devices` the members it lists and puts `extraArgs` before each
  (`lib/types/mdadm.nix:66-73`); the md's `postCreateHook` then runs the join's own
  steps: the partner by `--add --write-mostly` and `--grow`, each slower disk by
  `--add-spare` (`mdadm.8.in:756-760,1365-1371,1444-1447`). A workaround (principle 8)
  until disko takes such members; every install runs the path of a join. disko has
  formatted every member before the hook; stopped halfway, the array lacks a member,
  which `status` names and `join` adds.
- Names, pinned by a unit test of literals: arrays `md_system`, `md_fast`; integrity
  devices `integrity-<set>-<n>`; LUKS `system`, `fast`, `large`; partition labels
  `esp-<n>`, `system-<n>`, `data-<n>`, `partner-<n>`; subvolumes `@root`, `@nix`,
  `@persist`, `@home`, `@monad`, `@cache`, `@snapshots`, `@fast`, `@large`. A rename
  fails that test; formatted servers depend on them.
- `system.nix` lists the system's subvolumes; `root.nix` and `home.nix` read
  `config.fileSystems` by mount point.

### 3. md, integrity and the wait

- `CREATE names=yes` in `boot.swraid.mdadmConf`, carried to the initrd (`swraid.nix:83`):
  arrays named `md_<name>` (`mdopen.c:270-271`, mdadm 4.6).
- Every md data array waits: `mdadm-last-resort@<name>.timer` `enable = false` for each
  array but `md_system`, in the initrd and in stage 2 (`systemd-unit-options.nix:65-68`),
  derived from the layout, so a set grown from one disk or left by a partner waits too
  (ADR 0035). The system's runs.
- Every integrity device opens in the initrd: `/etc/integritytab` with `nofail`,
  `dm_integrity`, `systemd-integritysetup` and its generator, as `dm-verity.nix:21-41`
  carries verity.
- Format: `integritysetup format --sector-size 4096`, crc32c, the default journal,
  wiping each member; `mdadm --create --assume-clean` (`mdadm.8.in:796`);
  `allow-discards` on an SSD. Flags read in the pinned binaries' `--help`; their run on
  devices needs root: not verified.
- No write-behind: md acknowledges a write once on every member not write-mostly
  (`drivers/md/raid1.c:1454-1467`), so a loss needs the fast disk dead and the power cut
  together; never lose data is the owner's constraint.

### 4. btrfs, reduced and whole again

- A write made while a btrfs RAID1 set is reduced lands in `single` chunks
  (`block-group.c`, v6.18; btrfs-man5, v7.3); `replace` leaves them single.
- So `replace` runs `btrfs replace start`, then a balance with
  `convert=raid1,profiles=single,soft` on data and metadata (raid1c3 from three)
  (`btrfs-man5.rst:432-435`, v7.3), and `status` reads a `single` directory
  under `/sys/fs/btrfs/<uuid>/allocation/*/`, made per profile in use
  (`fs/btrfs/sysfs.c:1864-1909`), as not whole.
- NOCOW refused on every set (`ch-scrub-intro.rst:20-24`); data mounts `nofail`, their
  mount points a read-only option for `RequiresMountsFor` (R8).

### 5. ESPs, unlock and keys

- An ESP per disk, `nofail`; GRUB on each is the boot slice's spec (ADR 0039).
- ADR 0037: the stick by PARTUUID, then the passphrase; data sets through crypttab from
  `/persist/keys`; one recovery passphrase, `password-cache=yes`.

### 6. The program and the checks

- `modules/disks/program/`, Go with the standard library only, built as the installer
  is, `go test` in its build; wired by ADR 0042. It reads `/etc/monad-disks/layout.json`,
  written by Nix.
- R10, btrfs: `services.btrfs.autoScrub` on every server btrfs, monthly by default,
  hardened and `Persistent` in nixpkgs (`btrfs.nix:55-56,157-250`); a drop-in
  `ExecStopPost` on `btrfs-scrub@` writes its result to `/var/lib/monad-disks/<set>.json`,
  0644, since `scrub.status` is 0600 (`scrub.c:483`, v7.3, Plan).
- R10, md: `monad-disks-md-check@<array>`, a oneshot on a monthly timer with
  `Persistent`, runs `check` and writes its `mismatch_cnt` and errors the same way. A set
  unmounted never starts its scrub (`RequiresMountsFor`), so its result grows old.
- Its hardening: `CAP_SYS_ADMIN` only, which md asks of every write to its sysfs
  (`drivers/md/md.c:5991-5993`, v6.18); `ProtectSystem=strict`, `StateDirectory`,
  `PrivateNetwork`, `PrivateDevices`, `SystemCallFilter=@system-service`; no
  `ProtectKernelTunables`, which makes `/sys` read-only (`systemd.exec.xml:2370-2374`).
  The pinned `systemd-analyze security --offline=yes --threshold=50` scores it 1.3, OK
  (reproduced in a scratch copy).
- `/var/lib/monad-disks` and `/var/lib/btrfs` kept through
  `monad.persistence.directories`.
- `status`, no privilege, reads live sysfs (`md.c:5303,5416`; `fs/btrfs/sysfs.c:76-78`)
  and the results: 0 whole and fully checked within 31 days; 1 a set not whole, a member
  faulty, a spare in use, a `single` chunk, a declared disk missing; 2 whole, but a last
  check missing, partial or older than 31 days, as after the install; 78 the JSON
  missing (Plan).
- mdmonitor's `PROGRAM` is `logger` by its store path: mdmonitor runs it by `execl`
  (`mdmonitor.c:633-634`), with the event and the devices as arguments
  (`mdadm.conf.5.in:254-262`).
- A disk is declared first in `host.nix` and deployed; `join` and `replace`, through
  `sudo`, act only on a blank disk the JSON names and no set holds, with no holders, no
  mount, not the stick, no signature, no smaller than its members. A rebuild rewrites
  the JSON, `integritytab` and crypttab before `join` runs; `join` stopped halfway leaves
  a blank or partial disk that no set holds, which a second `join` starts again after
  a wipe it refuses to do itself: the person runs `wipefs` once.

## Conflicts

- Resilient against Fast: no write-behind; Resilient wins.
- Native against Resilient: integrity in the initrd by nixpkgs's dm-verity pattern, and
  spares by a hook; Resilient wins.
- Verifiable against Minimal: a Go program, wired outside the slice (ADR 0042).

## Pre-mortem

1. The boot with a member gone stops at integrity: `nofail`; A's VM test boots so.
2. A grown md data set mounts reduced: every data array masked; A's VM test reboots a
   grown set with a member gone.
3. The journal slows writes below X: E measures it; bitmap mode then needs an ADR.

## Doors and blast radius

- One-way: the layout of a formatted server and its names (pinned); none exists, no
  migration and no backup; the tests before the release are the VM tests and, later,
  `test:iso`; the yes comes with the installer.
- Two-way: every increment until the first install.
- Blast radius: increment 0 changes files vader evaluates; its signal is vader's `drvPath`.

## Surface

- The stick's key: ADR 0037, `/security-analizza`.
- In the initrd, `systemd-integritysetup` as systemd ships it.
- The md oneshot as root with no capability, scored 0.9; `autoScrub` as nixpkgs
  hardens it; `status` with no privilege.
- `join` and `replace` through `sudo`, on a blank disk only.

## Data and code

- One deployment per host: `host.nix` holds each disk's `device`, `type`, `set`, the
  `partner`, `systemSize`, `partnerSize`, `fastStack`, `alone` and the stick's
  PARTUUID; the code derives the rest and the JSON.

## Tests

| Test | Level | Where | Confirms |
| --- | --- | --- | --- |
| Both layouts refused together; `alone` at its edges; each refusal; NOCOW absent; the names as literals | unit, nix-unit | PC, CI | choices 1, 2, 4 |
| `CREATE names=yes`, each data array's mask in both stages, `integritytab`, `dm_integrity`, `PROGRAM`'s path, the JSON | unit, nix-unit | PC, CI | choices 3, 6 |
| The workstation's tests, unchanged | unit | PC, CI | A |
| `status` exit codes, the refusals of `join`, the order of `replace` | unit, `go test` | PC, CI | choice 6 |
| `systemd-analyze security --offline` on the md unit, threshold 50 | unit | PC, CI | choice 6 |
| 2 NVMe and a stick: R2 under synced writes, then `replace` and no `single` left; R3 on each leg; R4 with and without the stick; R8; a member gone at boot | VM | CI | A |
| One disk joined by a second by hand, rebooted with one gone, its data unmounted (A1) | VM | CI | A |
| 1 NVMe, 2 HDDs: R2, R3, R6, the partner gone at boot and the data unmounted, a spare rebuilding, an HDD as `none`, a second NVMe replacing the partner | VM | CI | B |
| The joins of A and B through the program; a disk not declared refused | VM | CI | C |
| R7, R10 forced, a set unmounted recorded partial | VM | CI | D |
| Each stack against LUKS on one disk; md RAID5 over dm-integrity for the large set | benchmark | CI | E, X |

## Plan

- Before A's VM test: the slices job allows 30 minutes, run in turn
  (`../.github/workflows/monados.yml:141`); four tests of 5 to 10 minutes need it longer
  or split, a change of the pipeline: `/devops-analizza`, then `/devops-implementa`.
- 0. The workstation only: the guards of `crypttab.nix` and `layout.nix`, `system.nix`,
  `root.nix` and `home.nix` by mount point; vader's `drvPath` equal before and after;
  `claude_docs/code/modules/disks.md`.
- A. `monad.disks.server` for one kind and `alone`: the schema,
  the system and fast sets, integrity in disko and the initrd, the masks, ESPs, the
  stick, crypttab, subvolumes, names, NOCOW refused, mount points, the JSON;
  `flake-modules/vm-tests.nix` lists its test; unit and VM tests;
  `claude_docs/code/modules/disks.md`, `tests.md`; ADRs 0037 and 0041 cite A.
- B. The partner shape, `large`, `none`, the hook's members; its VM test.
- C. `monad-disks` with `join`, `replace` and `status`; its wiring (ADR 0042):
  `Taskfile.yml`, `scripts/test/unit`, a flake output, Renovate;
  `claude_docs/code/scripts.md`, `topics/ci/renovate.md`, `tests.md`; `go test`; the VM
  tests' steps call it.
- D. `autoScrub`, the md oneshot, the drop-in, the kept results; `persistence.md`.
- E. The benchmark, X, the parity candidate; its ADR; `benchmarks.md`.
- After ADR 0039's specs: the role, GRUB on every ESP, the installer, R9, `test:iso`.

## Rollout

- Increment 0 touches files vader evaluates: its pull request compares vader's
  `nix eval --raw path:.#nixosConfigurations.vader.config.system.build.toplevel.drvPath`
  before and after, equal; not a saved copy (`claude_docs/code/tests.md`).
- B to E run only in CI until the installer and the first install; then `monad-disks
  status` exits 3 until the first check, then 0.
- After the first install a revert changes code only; a formatted layout changes only by
  a fix forward.

## To decide

None: the shapes are ADR 0041's, the program's wiring ADR 0042's.

## Independent design

- Taken from Plan: a refactor of its own before the server, the hook running the join's
  steps at format, `status`'s codes with a check of 31 days, one md unit per array with
  `CAP_SYS_ADMIN`, which my scratch unit had dropped and md refuses, and the
  `profiles=single` filter.
- Plan raised the CI job's timeout within increment A; here a change of the pipeline goes
  through `/devops-analizza`, as `../.github/` is a critical part.

## Independent critique

- Level: full. The two critics of `/revisiona` read this design; no critic ran here.

## Sources

- mdadm `4.6`: `mdadm.conf.5.in:254-262`, `mdopen.c:270-271`, `mdadm.8.in:756-760,796,
  1425-1431`; the pinned binary's `--help`. cryptsetup `2.8.8`: `integritysetup --help`.
  Linux `v6.18`: `fs/btrfs/sysfs.c:1864-1909`, `drivers/md/md.c:5991-5993`. systemd `v262.2`: `systemd.exec.xml:2370-
  2374`; the pinned `systemd-analyze security --offline`, run on the md unit: 1.3.
- nixpkgs `23bf3288`: `dm-verity.nix:21-41`, `swraid.nix:59-63,83`,
  `systemd-unit-options.nix:65-68`, `btrfs.nix:55-56`. disko `a4a30114`:
  `lib/types/mdadm.nix:66-73`.
- Tools: nix of the machine, `gh` 2.107.0, `wc -w`; read 2026-12-20.
- From the critics, not reread: `mdmonitor.c:633-634`, `block-group.c`,
  `btrfs.nix:157-250`, `md.c:5303,5416`, `monados.yml:141`. Not verified: the commands
  on devices, which need root.
