<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the disks of the server, 2026-12-19

- Budget: 2500 words (the user decided, 2026-12-19)
- Skill: /progetta
- Commit read: `a2a46b1`, with the specs, ADRs 0035 and 0036 of this subject, not yet
  committed, in the worktree `server-disks-spec`.

## Summary

Each disk of the fastest kind holds an ESP, a member of the system and a member of the
fast data; every other disk, a member of the large data. The system is md RAID1 under one
LUKS and btrfs, so it boots with a disk gone; the data are btrfs RAID1, which waits for
every disk and repairs a bad block. It lives in `modules/disks/`, a second layout of
`monad.disks`, apart from the workstation's; the server role waits for the other slices.
Level: full, a formatted layout is a one-way door of a critical part.

## Goals

- The spec `claude_docs/reports/specs/2026-12-19-the-disks-of-the-server-2.md`: R1 to R10,
  each green in the test of "Tests"; the speed within X% of bare disks, X set by the
  benchmark of increment 1 before any layout code.
- Asked: remote access, "Spec a parte (Recommended)": R8 is shown up to the system booted
  and the data unmounted. The unlock, "Chiavetta USB inserita (Recommended)" (ADR 0037).
- The disks need persistence (`modules/disks/layout.nix:154`), which needs users and
  `systemd-resolved` (`modules/persistence/etc.nix:13-22`), so a server host turns on the
  network and users slices, and boot. The owner: "Prima allora adattiamo le slices e poi
  facciamo il server" (ADR 0039).
- Weights, once for every choice: never lose data, a constraint; then Resilient (always
  on), Fast, Optimized (space), Verifiable; principle 8 (native first) and 10 (essential)
  break ties.
- Not held by a test until its increment: R6 (increment 3), R5 (5); R1 through the
  installer, and GRUB on every ESP, wait for the slices adapted to the server.

## Non-goals

- Remote access, alerts, the offsite copy, the services: specs of their own.
- The server role, the installer and the boot from every ESP: after boot, network and
  users are adapted to the server by their own specs (ADR 0039).
- The threat of the machine stolen with its stick: `/security-analizza`, before the first
  real server.
- Parity, unless the benchmark of increment 1 picks it (ADR 0036).
- A server formatted before increment 1 has measured: none can be, the installer comes last.

## Choices

### 1. Where it lives

| Option | Native, essential | Verifiable |
| --- | --- | --- |
| Status quo: no server layout | no server host evaluates (`roles.md`) | nothing |
| `monad.disks.layout`, an `attrTag` of `workstation` and `server` | one slice, the LUKS code and `reset-root` shared | the workstation tests hold |
| A new slice | copies LUKS and `reset-root`; two writers of `disko.devices` | two suites |
| `monad.disks.server`, a `nullOr` beside the workstation options | both layouts settable at once | a refusal to add |

- Chosen: the `attrTag`, as the roles choose exactly one (`roles.md`). Host data do not
  change: the workstation role maps its settings to the new path.
- Rejected: a new slice loses on principle 9; it would win if the layouts shared nothing.
- Risk: vader's layout changes by accident. Proof: its unit tests, unchanged, and a test
  that its `disko.devices` evaluates as before.

### 2. Partitions and sets

- The fastest kind present (`nvme`, then `ssd`, then `hdd`) is the fast tier. Each of its
  disks: an ESP of 4 GiB, a system member of `systemSize` GiB, a fast-data member with
  the rest. Each other disk: one large-data member.
- Three sets: the system; the fast data (builds, services, games); the large data
  (archives). A set of one disk is refused unless the host states `alone` (R1).
- `systemSize` is a host setting with no default (principle 3): `/nix` grows with the
  builds, and only the owner knows how much.

| Option | Resilient | Fast, space | Formats again |
| --- | --- | --- | --- |
| One pool of every disk | a disk gone stops all | HDD speed for all (`ch-sysfs.rst`, Plan) | no |
| Tiers by kind, system apart | data wait, system boots | each kind its use | no (R5) |
| md write-mostly across kinds | system on a lone fast disk mirrored | disko marks every member (Plan) | no |

- Chosen: tiers by kind, system apart, as ADR 0035 needs a system that boots while the
  data wait. Write-mostly would win for one fast disk beside HDDs; it needs a workaround.

### 3. The stacks of the sets

| Set | Option | Repair (R3) | Boots with a disk gone | Writes |
| --- | --- | --- | --- | --- |
| System | S1: md RAID1, LUKS, btrfs DUP | btrfs DUP (Plan, inferred) | yes, `mdadm-last-resort@.timer`, in the initrd (`swraid.nix:81-85`) | 4 per write |
| System | S2: md RAID1 on dm-integrity, LUKS, btrfs | md from the other copy (`md.4:759-762`) | yes | 2 to 4 (`integritysetup.8.adoc:135-137`) |
| System | btrfs RAID1, `degraded` | native | no: waits for every disk (`64-btrfs.rules.in`) | 2 |
| System | btrfs on md, single | an error only | yes | 2 |
| Data | D1: btrfs RAID1, metadata RAID1C3 from 3 disks | native | waits (ADR 0035) | 2; half the space |
| Data | D2: md RAID5/6 on dm-integrity, LUKS, btrfs | md from parity | md starts with a disk less after 30 s, to turn off | journal; (N−1)/N |

- Chosen: S1 and D1, each native in NixOS and disko. The benchmark of increment 1 weighs
  S2 and D2 by the rule of the spec: the fastest that keeps the data, space within 10%.
- Rejected: LUKS2 `--integrity`, "EXPERIMENTAL" (`cryptsetup.8.adoc:556`); btrfs parity
  (ADR 0036); btrfs RAID1 for the system, which needs a workaround to boot.
- S2 and D2 need dm-integrity at boot, with no module in NixOS (verified): a workaround,
  taken only if the benchmark says so.
- Risk: DUP's writes on `/nix` break X; proof: the benchmark, before the layout.

### 4. One ESP per fast disk

| Option | Native | Fails loud |
| --- | --- | --- |
| A plain ESP per fast disk, given as a read-only option | yes | an ESP not mounted: R7 names it |
| md RAID1 ESP, GRUB as removable | asserts against `canTouchEfiVariables` (`grub.nix:881`), which the boot slice sets | firmware writes break the mirror |

- Chosen: a plain ESP per fast disk, `nofail`, their mount points a read-only option of
  `monad.disks`. GRUB on each, by `boot.loader.grub.mirroredBoots` (`grub.nix:276`), is
  the boot slice's, adapted to the server by its spec (principle 1).

### 5. Unlock and keys

- The system LUKS opens with the key in the raw partition of the stick, by PARTUUID, with
  `keyFileTimeout`, then the passphrase (`luksroot.nix:168-196`). No stick: the boot
  waits for the passphrase, which is loud.
- The data sets open after the boot through crypttab, with `nofail`, from a key in
  `/persist/keys` on the encrypted system, as the bulk disk of the workstation does.
- Recovery: one passphrase on every device, typed once (Plan; `crypttab.xml`
  `password-cache`, not reread), rather than one recovery key per device.
- TPM2 is left out: with no PCR by default (`systemd-cryptenroll.xml:656-665`) and no
  Secure Boot, it protects as the stick does, on less hardware (the user's choice).

### 6. Checks, status and joining

- R10: `services.btrfs.autoScrub`, monthly by default (`btrfs.nix:55-56`), on every btrfs;
  `mdcheck_start.timer` of mdadm 4.6, the first Sunday, on the system md. Their state
  folders are kept by the persistence slice.
- R7: one program of the slice compares the disks `host.nix` declares with those present,
  and prints the disk to swap, the repair under way, the last check and every ESP not
  mounted; it exits 1 when one is wrong. md calls it as its `PROGRAM`, which also keeps the
  warning of `swraid.nix:36-38` from failing `flake:check`. R9: the login runs it.
- R5: the same program joins a disk and replaces one: partitions, LUKS, `mdadm --add`,
  `btrfs device add` or `replace`; disko adds no member to a set (Plan, not reread).

### 7. The installer

- `schema.nix` learns a list of groups (`schema.nix:46-51` knows a list of choices only);
  the interview asks the disks, `systemSize`, `alone` and the stick.
- It checks the room on every disk, writes the key to the stick and its PARTUUID to
  `host.nix`, asks one passphrase, and puts `mdadm` in the offline ISO.

## Conflicts

- Resilient against Fast and space: DUP, mirrors; Resilient wins, the benchmark prices it.
- Resilient against Secure: a stick in the machine; the owner chose it.
- Agnostic against Minimal: three sets for every kind of hardware; the owner chose it.

## Pre-mortem

1. DUP makes builds too slow: the benchmark comes first, and S2 is ready to win.
2. btrfs RAID1 misbehaves when a disk vanishes under writes: R2's VM test, in increment 2.
3. The firmware starts a stale ESP after a swap: R7 names it; the boot slice's spec makes
   the rebuild write every ESP.

## Doors and blast radius

- One-way: the partitions and stacks of a formatted server. No server exists, so no
  migration and no backup; the test before the release is the VM test and `test:iso`, and
  the yes is To decide 1.
- Two-way: every increment until the first install; the schema change of the workstation.
- The order, a choice of the owner: no server host until its slices are adapted (ADR 0039).
- Blast radius: vader evaluates through the new path; a fault stops its evaluation, in
  `flake:check`.

## Surface

- A key on a USB stick unlocks the system: need R4, threat the machine stolen with it,
  `/security-analizza`; test: R4 without the stick waits for the passphrase.
- `mdmonitor` runs as root, as mdadm ships it, and calls the program of R7: test, the VM
  test of R2 sees its line in the journal.
- No port, no new source of code.

## Data and code

- One deployment per host: `host.nix` holds the disks, their kinds, `systemSize`, `alone`
  and the PARTUUID of the stick; the code derives the tiers and the sets.

## Tests

| Test | Level | Where | Confirms |
| --- | --- | --- | --- |
| Each refusal: no disk, a disk twice, a set of one without `alone`, `systemSize` past a disk | unit | PC, CI | R1 |
| The tiers and sets for 1 to 4 disks of each kind and a mix; crypttab lines; timers; `PROGRAM` | unit | PC, CI | choices 2, 6 |
| vader's `disko.devices` as before | unit | PC, CI | choice 1 |
| 3 disks and a stick: R4 with and without it; R2 under synced writes; R3; R8; R5; R7, R10 forced | VM | CI | R2 to R10 |
| Bare, S1, S2, D1, D2 on 3 disks | benchmark | CI | choice 3, X |

## Plan

1. The benchmark: server scenarios in `modules/disks/benchmark/`, bare disks, S1, S2, D1,
   D2; its result sets X and the stacks in a new ADR.
2. The layout of one kind: `options.nix` (the `attrTag`, `server`), `layout.nix` (the
   sets, ESPs); its unit and VM tests; `claude_docs/code/modules/disks.md`.
3. The tiers: mixed kinds (R6); unit tests and a VM of NVMe and HDD.
4. The program, the checks, the login (R7, R9, R10).
5. Join and replace (R5), in the VM test.

- After the specs of remote access, network, boot and users for the server: the server
  role, GRUB on every ESP, the installer and the ISO (R1), with a server in `test:iso`, in
  a design of their own.

## Rollout

- No machine runs this until the installer and the owner's first install: each increment
  merges, and CI runs its VM tests; vader takes the schema change of increment 2 with its
  next update, with nothing to do.
- After the install: the program of R7 exits 0; `findmnt` shows the data sets mounted.
- Roll back: revert the pull request; after the first install, the formatted layout
  stays, and only a fix forward changes it.

## To decide

| # | Choice | Recommendation | Answer |
| --- | --- | --- | --- |
| 1 | The one-way layout: tiers, system apart, `systemSize`, stacks by the benchmark | this shape | "Sì, questa forma (Recommended)": ADR 0038; the yes on the format waits for the first server |
| 2 | The slices a server host needs: as they are, adapted here, or their specs first | as they are | "Prima allora adattiamo le slices e poi facciamo il server": ADR 0039 |

## Independent design

- Plan chose an md RAID1 ESP with GRUB as removable; this design keeps plain ESPs: the
  removable install asserts against `canTouchEfiVariables` (`grub.nix:881`), which the
  boot slice sets (`modules/boot/loader.nix:22`), and firmware writes would break the
  mirror. Plan's risk, files written to an unmounted ESP, lands in `/`, emptied at boot,
  and R7 names the ESP.
- Plan took the network into the server role as a risk; the owner chose the specs of the
  slices first (ADR 0039).
- The rest matches Plan: S1 and D1 with the benchmark first, tiers by kind, one recovery
  passphrase, a program for R5 and R7, the native monthly checks.

## Independent critique

- Level: full. The two critics of `/revisiona` read this design; no critic ran here.

## Sources

- nixpkgs `23bf3288`: `swraid.nix:32-42,81-85`, `grub.nix:276,881`,
  `luksroot.nix:168-196`, `tasks/filesystems/btrfs.nix:40-66`; no module of NixOS for
  dm-integrity (`grep -rl integritytab nixos/modules`).
- disko `a4a30114`: `example/luks-btrfs-raid.nix:4-5`, `lib/types/mdadm.nix`.
- systemd `v262.2`: `rules.d/64-btrfs.rules.in`, `man/crypttab.xml:99`,
  `man/systemd-cryptenroll.xml:656-665`. mdadm `4.6`: `systemd/mdadm-last-resort@.timer`,
  `systemd/mdcheck_start.timer`; `4.4`: `md.4:759-762`.
- btrfs-progs `v7.3`: `mkfs.btrfs.rst:512-531`, `btrfs-man5.rst:466-470`.
- cryptsetup `v2.8.8`: `cryptsetup.8.adoc:556`, `integritysetup.8.adoc:135-137`.
- The repo: `modules/disks/layout.nix:154`, `modules/persistence/etc.nix:13-22`,
  `modules/boot/loader.nix:22`, `installer/program/schema.nix:46-51`.
- Tools: nix of the machine, `gh` 2.107.0, `curl` for GitLab, `wc -w`; read 2026-12-19.
- Not reread, from Plan: DUP repairs a bad block (`ch-scrub-intro.rst`), `password-cache`
  (`crypttab.xml`), disko adds no member, write-mostly in disko, `ch-sysfs.rst`.
