<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the disks of the server, 2026-12-20

- Budget: 2600 words (the user decided, 2026-12-20)
- Skill: /progetta
- Commit read: `a2a46b1`, with the specs, the designs, their reviews and ADRs 0035 to 0041,
  not yet committed, in the worktree `server-disks-spec`.

## Summary

`monad.disks.server` sits beside the workstation's options, which do not move; the
layout in use is the one defined, and both defined are refused. The stacks are ADR 0041's, built so that they hold: md arrays by
name, every integrity device opened in the initrd, a stack and a join rule for each
shape, a disk declared before it joins. `monad-disks`, in Go, reads a JSON of the layout. It lives in `modules/disks/`;
the role waits (ADR 0039). Level: full, a one-way door of a critical part.

## Goals

- R1 to R10 of `claude_docs/reports/specs/2026-12-19-the-disks-of-the-server-2.md`, each
  with its test, and the twelve findings of
  `claude_docs/reports/reviews/2026-12-20-design-the-disks-of-the-server-3.md`:

| Finding | Answered by |
| --- | --- |
| 1, the masked timer | choice 3: `CREATE names=yes` |
| 2, ADR 0039 | choice 1: no reader moves |
| 3, write-behind | choice 3, weighed on the right fact |
| 4, the stages | choice 3: every integrity device in the initrd |
| 5, the empty `/` | choice 2: `reset-root` over the system |
| 6, shapes, A1 | choice 2 and increment B |
| 7, sizes | choice 6: the program and the installer check them |
| 8, the program | choice 6 and ADR 0042 |
| 9, privilege, R9 | choice 6; R9 with the users slice |
| 10, docs | "Plan" |
| 11, integrity options | choice 3 |
| 12, install time | "Rollout" |

- X: reads within 10% of the same disks bare; writes within 10% of the bare speed
  divided by the copies a set writes on each disk: at least 45% with the integrity
  journal, 90% with btrfs RAID1; in the partner shape, of the partner's bare speed.
- Asked: wiring the program, "Go, e collego i controlli (Recommended)" (ADR 0042).
- Weights, once: never lose data, a constraint; then Resilient, Fast, Optimized,
  Verifiable; principles 8 and 10 break ties.

## Non-goals

- Remote access, network, boot from every ESP, users (R9's login), the role, the
  installer: their specs first (ADR 0039). Alerts, the offsite copy, the services.
- The machine stolen with its stick: `/security-analizza`.
- More space when a disk joins an md set: it joins as a copy (R5 asks for no reformat).

## Choices

Critique of every choice: PENDING, the two critics of `/revisiona`.

### 1. The schema

- `monad.disks.server`, a submodule with no default: the server layout. The
  workstation's `main`, `bulk`, `hibernation`, `battery` stay; each layout is under
  `mkIf options.monad.disks.<its option>.isDefined`, the form nixpkgs gives
  (`lib/modules.nix:1492,1977`, Plan), and an `apply` throws when both are defined, as
  the one on `bulk` does (`modules/disks/options.nix:81-86`), so `disko --flake` sees it.
- `reservedSize` is computed by the layout in use; for a server, the ESP and
  `systemSize`.
- No file outside `modules/disks/` reads a new path, so ADR 0039 holds.
- Rejected: the `attrTag` of the design before, which moved six readers; a `nullOr` with
  no default, which the workstation role would have to state (`roles/`).

### 2. Shapes and their joins

- Every disk: an ESP, a system member, a data member; a partner adds a fast member. The
  host states each disk's `device`, `type`, `set` (`fast`, `large`, `none`), the
  `partner`, `systemSize`, `partnerSize` and `fastStack` (`md` or `btrfs`), once at
  format.
- The stack of a set is fixed at format, and a disk that joins keeps it:

| Shape at format | System | Fast data | Large data |
| --- | --- | --- | --- |
| One disk | md of one member over integrity | md of one member over integrity | — |
| Two or more of one kind | md over integrity, every member active | btrfs RAID1 | — |
| A lone fast disk and its partner | md over integrity, partner write-mostly, spares | md over integrity, partner write-mostly | btrfs RAID1 when two large |
| Two or more fast, slower disks | md over integrity, spares on the slower | btrfs RAID1 | btrfs RAID1 when two large |

- Joins (R5): to an md set, `mdadm --add` then `--grow --raid-devices`; to a btrfs set,
  `btrfs device add` and a balance; a lone slower disk is `none`, its member empty, until
  a second makes the large set. One disk grows into the partner shape with an HDD, into
  one kind with a second disk of its kind; a partner leaves with `--replace --with` a new
  fast disk, and the set stays md (`mdadm.8.in:1425-1431`).
- `reset-root` and `@home`: a shared `system.nix` lists the system's subvolumes, and
  `root.nix` and `home.nix` read `config.fileSystems` by mount point, not
  `disko.devices.disk.main` (Plan). Subvolumes: `@root`, `@nix`, `@persist`, `@home`, `@monad`,
  `@cache`, `@snapshots` on the system; `@fast` at `/persist/fast`, `@large` at
  `/persist/large`.

### 3. Stacks, as built

- md arrays by name: `CREATE names=yes` in `boot.swraid.mdadmConf`, which the initrd
  carries too (`swraid.nix:82`); without it mdadm numbers them (`config.c:372`, mdadm
  4.6), and `md_<name>` exists only with it (`mdopen.c:270-271`).
- Every integrity device opens in the initrd: `/etc/integritytab` with `nofail`, the
  module `dm_integrity`, `systemd-integritysetup` and its generator, as
  `dm-verity.nix:21-41` carries verity. Stage 2 has no `integritysetup.target`, so none
  waits for it.
- The md of the fast data in the partner shape waits: `mdadm-last-resort@md_fast.timer`
  `enable = false` in the initrd and in stage 2 (`systemd-unit-options.nix:65-68`); the
  system's runs, so the system starts with a member gone (ADR 0035).
- Format: `integritysetup format --sector-size 4096`, crc32c, the default journal, wiping
  each member; `mdadm --create --assume-clean` (`mdadm.8.in:796`), the members being
  equal after the wipe, so md writes them no second time; `--allow-discards` on an SSD.
  Flags read in the pinned binaries' `--help`; their effect on devices needs root, not
  verified.
- Write-behind, for the partner shape: md acknowledges a write once on every member not
  write-mostly (`drivers/md/raid1.c:1454-1467`, v6.18), so losing one needs the fast disk
  dead and a power cut together. Rejected: never lose data is the owner's constraint, and
  this is a window of loss; X takes the partner's speed instead.

### 4. ESPs, unlock and keys

- An ESP per disk, `nofail`, their mount points a read-only option; GRUB on each is the
  boot slice's spec (ADR 0039).
- ADR 0037: the stick's raw partition by PARTUUID, then the passphrase; the data sets
  through crypttab from `/persist/keys`; one recovery passphrase, `password-cache=yes`.

### 5. NOCOW and mounts

- NOCOW refused on every set (`ch-scrub-intro.rst:20-24`); data mounts `nofail`; their
  mount points a read-only option for `RequiresMountsFor` (R8).

### 6. The program

- `modules/disks/program/`, Go with the standard library only, built as the installer is
  (`CGO_ENABLED=0`, its build running `go test`); `Taskfile.yml` and `scripts/test/unit`
  check it as they check the installer, and Renovate covers its `go.mod` (ADR 0042).
- It reads `/etc/monad-disks/layout.json`, written from the layout by Nix, as the ISO
  writes `/etc/installer.json`.
- `status` reads the live state with no privilege: md's sysfs and btrfs's `devinfo` are
  readable by all (`md.c:5303,5416`; `fs/btrfs/sysfs.c:76-78`, Plan); 0 whole; 1 a set
  not whole, a member faulty, a spare in use, a declared disk missing; 2 the JSON or the
  last check missing. No state service.
- `monad-disks-check.service`, monthly, root with `CAP_SYS_ADMIN`: md `check` on each
  array, then a btrfs scrub of each btrfs; its result in `/var/lib/monad-disks`, kept with
  `/var/lib/btrfs` through `monad.persistence.directories`.
- mdmonitor's `PROGRAM` is `logger`, to the journal: mdmonitor needs one
  (`swraid.nix:59-63`).
- A disk is declared first: added to `host.nix` and deployed, then `join` and
  `replace`, through `sudo`, act only on a blank disk the JSON names and no set holds,
  with no holders, no mount, not the stick, no signature, and no smaller than its
  members; then the steps of choice 2, `replace OLD NEW` giving `--with`. No reboot
  finds a set reduced by a join.
- Hardening of the check service: `NoNewPrivileges`, `PrivateNetwork`, `ProtectHome`,
  `ProtectSystem=strict` with its paths writable; checked by `systemd-analyze security
  --offline` with a threshold of 50, where MEDIUM starts (`analyze-security.c:1759-1765`,
  Plan), in `test:unit`, no VM.

## Conflicts

- Resilient against Fast: no write-behind, so the partner shape writes at the partner's
  speed; Resilient wins.
- Native against Resilient: integrity in the initrd through nixpkgs's dm-verity pattern;
  Resilient wins.
- Verifiable against Minimal: a program in Go, with its tooling outside the slice; the
  owner's answer.

## Pre-mortem

1. The boot with a member gone stops at integrity: `nofail`; B's VM test boots so.
2. A disk joined but not declared: `join` refuses it; B's VM test tries it.
3. The journal slows writes below X: E measures it; bitmap mode then needs an ADR.

## Doors and blast radius

- One-way: the layout of a formatted server; none exists, no migration and no backup;
  the tests before the release are the VM tests and, later, `test:iso`; the yes comes
  with the installer.
- Two-way: every increment until the first install; vader unchanged.
- Blast radius: none on vader; CI gains its VM tests.

## Surface

- The stick's key: ADR 0037, `/security-analizza`.
- In the initrd, `systemd-integritysetup` as systemd ships it.
- `status`, no privilege; the check, root with `CAP_SYS_ADMIN` for the scrub, writing
  sysfs, hardened and checked offline.
- `join` and `replace` through `sudo`, erasing only a blank disk.

## Data and code

- One deployment per host: `host.nix` holds each disk's `device`, `type`, `set`, the
  `partner`, `systemSize`, `partnerSize`, `fastStack` and the stick's PARTUUID; the code
  derives the rest, and writes it as the JSON the program reads.

## Tests

| Test | Level | Where | Confirms |
| --- | --- | --- | --- |
| `server` and the workstation refused together; each refusal at its edge; NOCOW absent | unit, nix-unit | PC, CI | choices 1, 2, 5 |
| `CREATE names=yes`, the masked timers in both stages, `integritytab`, `dm_integrity` in the initrd, the JSON | unit, nix-unit | PC, CI | choice 3 |
| The workstation's tests, unchanged | unit | PC, CI | choice 1 |
| `status` exit codes, the refusals of `join`, the order of `check` | unit, `go test` | PC, CI | choice 6 |
| `systemd-analyze security --offline` on the check | unit | PC, CI | choice 6 |
| 2 NVMe, a stick: R2 under synced writes, R3 on each leg, R4 with and without the stick, R8, a member gone at boot | VM | CI | A |
| One disk joined by a second, then an HDD as `none`; a disk not declared refused (A1) | VM | CI | B |
| 1 NVMe, 2 HDDs: R2, R3, R6, the partner gone at boot and the fast data unmounted, a spare rebuilding, a second NVMe replacing the partner | VM | CI | C |
| R7, R10 forced | VM | CI | D |
| Bare disks, each stack, md RAID5 over dm-integrity for the large set | benchmark | CI | E, X |

- Cost in CI (inferred): four VM tests of 5 to 10 minutes each; the benchmark 6 to 40
  more minutes, measured in E.

## Plan

- A. `monad.disks.server` for one kind and one disk: the schema, the system and fast
  sets, integrity in disko and the initrd, `CREATE names=yes`, ESPs, the stick,
  crypttab, `reset-root`, subvolumes, NOCOW refused, mount points, the JSON; unit and VM
  tests; `claude_docs/code/modules/disks.md`, `tests.md`.
- B. `monad-disks` with `join` and `replace`; its wiring (ADR 0042); `go test` and the A1
  VM test.
- C. The partner shape, `large`, `none`, spares, the masked timers; its VM test.
- D. `status`, `check`, the check service and its hardening, the kept check;
  `persistence.md`.
- E. The benchmark from the server layout, X, the parity candidate; its ADR;
  `benchmarks.md`.
- After ADR 0039's specs: the role, GRUB on every ESP, the installer and its size
  checks, R9 at login, `test:iso`.

## Rollout

- Nothing reaches vader. A to E run only in CI until the installer and the first
  install; then `monad-disks status` exits 0.
- The install formats each member's integrity whole: about `systemSize` divided by the
  disk's write speed for each disk (inferred), priced in E.
- After the first install a revert changes code only; a formatted layout changes only by
  a fix forward.

## To decide

| # | Choice | Recommendation | Answer |
| --- | --- | --- | --- |
| 1 | The program's tooling outside `modules/disks/` | Go, wired | "Go, e collego i controlli (Recommended)": ADR 0042 |

## Independent design

- Taken from Plan: `isDefined` for the layout in use, `system.nix` by mount point,
  `status` on live sysfs with no state service, `PROGRAM logger`, a disk declared before
  it joins, the threshold of 50.
- Plan chose write-behind for the partner shape, writes at the fast disk's speed, with a
  loss only when the fast disk dies and the power is cut together. Kept out: a power
  event can do both at once, and never lose data is the owner's constraint.
- Plan put `join` fifth; here it is second, so that A1, the spec's riskiest assumption,
  is tested right after the layout.

## Independent critique

- Level: full. The two critics of `/revisiona` read this design; no critic ran here.

## Sources

- mdadm `4.6`: `config.c:372`, `mdopen.c:270-271`, `mdadm.8.in:796,1425-1431`; the
  binary's `--help`. cryptsetup `2.8.8`: `integritysetup --help`. Linux `v6.18`:
  `drivers/md/raid1.c:1454-1467` (critic A). nixpkgs `23bf3288`: `dm-verity.nix:21-41`,
  `swraid.nix:59-63,82`, `systemd-unit-options.nix:65-68`. systemd `v262.2`.
- The repo: `modules/disks/options.nix:81-86`, `root.nix:12-13`, `home.nix:7-8`.
- Tools: nix of the machine, `gh` 2.107.0, `wc -w`; read 2026-12-20.
- Not verified: the commands on devices, which need root; from Plan, `lib/modules.nix`,
  `md.c`, `fs/btrfs/sysfs.c:76-78`, `analyze-security.c`.
