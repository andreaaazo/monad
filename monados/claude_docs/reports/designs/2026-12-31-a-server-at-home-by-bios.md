<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of a server at home that starts by BIOS, 2026-12-31

- Skill: /progetta
- Commit: `1b4debf2`
- **The format of the disks does not change**: nothing here holds back the first server or the release.

*BIOS* starts a machine from the first sector of a disk, *UEFI* from a file. The *core* is the GRUB that BIOS loads,
outside any file. The *gap* is the free room between the table of a disk and its first partition, 1007 KiB.

## Summary

- Every disk of a server starts by BIOS and by UEFI, as in the cloud: the core goes in the gap, with no partition. The ISO
  starts by BIOS too. The installer names the disks that may start the PC.
- In `modules/boot/` and `installer/`. One option goes away, none comes. Level: full (critical parts).
- Options, risks, sources: `choices.md`; trials: `trials.md`; both in `source/2026-12-31-a-server-at-home-by-bios/`.

## Goals

The request: a server at home «funzionale in ogni caso, indipendente dai dischi o da altro», by BIOS too.

| Goal | Holds? | Met when |
| --- | --- | --- |
| H18: BIOS alone; H1, each disk starts alone | in part: BIOS starts no disk of 4096-byte sectors, and almost no NVMe. The installer says so | `boot-each-disk`, by BIOS too |
| H4 by BIOS: installed from the ISO | yes | `installer-bios`; `test:iso` starts the ISO |
| No Secure Boot, said | yes | Go, `installer-bios` |
| H17, the disks in another PC | yes, but for an old BIOS that wants an active entry: then `installer repair` | `boot-each-disk` from UEFI to BIOS, `installer-bios` back |

The manager session, on the user's delegation, agreed on 1 and 7, and asked that a set where one disk
alone starts the PC is said, not refused.

## Non-goals

A workstation by BIOS (ADR 0086); disks of 4096-byte sectors, NVMe and eMMC by BIOS.

## Choices

| # | Chosen | Why | Runner-up |
| --- | --- | --- | --- |
| 1 | Both starts on every disk; `monad.boot.server.bios` goes away (ADR 0210) | a disk moved to another PC starts | only where BIOS started the PC |
| 2 | The core in the gap, no partition (ADR 0210) | no new format, no table written in use | partition 5, type EF02 |
| 3 | A disk that joins gets the core of the disk its files come from; with none there, one is built; alone, it is only checked | the core and its menu are of one write | always built |
| 4 | By BIOS alone, a second entry in the first sector, active, of no type | some BIOS start no disk without one | the flag on the entry of GPT |
| 5 | With no menu on its disk, the core tries the second one | BIOS starts only the first | nothing |
| 6 | nixpkgs' own start of the ISO by BIOS, its `syslinux` without Perl | native: a workaround goes | our GRUB |
| 7 | By BIOS a disk "cannot" (4096 bytes, NVMe, eMMC) or "may" start the PC | only its BIOS knows more | what BIOS tells Linux (EDD) |

## Data and code

No new datum. The rest is in `choices.md`, by number:

- **`monad-boot-bios`** writes sectors 34 to 2047 of the disk. It refuses a gap where a partition but EF02 begins, and skips
  a disk of 4096-byte sectors. A stamp on the ESP says whether the core is whole.
- **By UEFI, a step `bios` that fails is named, and the version is written.** By BIOS it stops the disk, as today.
- **`monad-boot-align-<n>`** may write one block device, the whole disk of its partition, where there are two disks; in the
  cloud, none.
- **The installer**, by BIOS: refuses a workstation, and a server with no disk that may start it; asks a yes to no Secure
  Boot; before the erase names the disks that may, and what the death of the only one means; at the end, has them put
  before any USB stick in the settings.

## Conflicts

Resilient beats Native in 2 and 4.

## Pre-mortem

1. An old BIOS started nothing after the erase: 4, and the words.
2. A server by UEFI lost its updates to the gap: the step is passed over there.
3. A disk that joined did not start alone: 3.

## Doors and blast radius

- All two-way: an older version ignores the gap. Once a real server starts by BIOS, going back past increment 1 stops its
  updates: then, a fix forward.
- Reach: every server. The owner reads `disk <n> is left out`.

## Surface

- `monad-boot-align-<n>` writes its whole disk, for 3: a fault damages that disk alone (nix-unit, `test-seal`).
- By BIOS nothing checks the core, for H18: who writes the disk owns the start (Go: the words).

`/security-analizza` reads both at the home gate.

## Tests

- On the PC: nix-unit, the step on both roles, the unit whole, 6; `test-seal`, 1 to 4, a failure by each firmware; Go, 7.
- In CI, before the merge: `boot-each-disk`, 1, 2, 3 and 5, in the four steps of `choices.md`; `installer-bios`, H4 by BIOS,
  then by UEFI.
- In CI, after the merge alone, job `ISO`: `test:iso`, 6: started by BIOS, it refuses a workstation.

No real BIOS was tried.

## Plan

1 and 2 go side by side. 3 waits for both: an ISO that starts by BIOS with no refusal would erase a workstation that then
never starts (`checkFirmware`).

1. **The start**, 1 to 5, about 900 lines: `modules/boot/{bios.nix,bios.sh,seal.nix,mirror.nix,menu.nix,options.nix,tests.nix,
   seal-test.nix}`, a core's own `bios.cfg`, `seal-test/{bios,stand-ins}.nix`, `vm-test/server.{nix,py}`;
   `roles/{cloud,tests}.nix`; `docs/options.md`; `boot/{bios,server}.md`, `roles/cloud.md`. Past 1000, 5 goes apart.
2. **The words**, 7, about 600: `machine/machine.go`, `interview/{needs,server,written}.go`,
   `installation/{enroll,server}.go`, `layout/words.go`, their tests and docs.
3. **The ISO**, 6, about 450: `installer/iso/{image,syslinux,default,tests}.nix`; `installer/vm-test/{server.nix,server.py,
   machines.py}`, `flake-modules/vm-tests.nix`; `installer/README.md`, which alone says what a start by BIOS allows; their docs.

## Rollout

1 by `nh os switch`, 2 and 3 by a new ISO. After 1: `systemctl --failed` names no `monad-boot-align`. Back: the version
before.

## To decide

1. A line for "Start and storage" of `.claude/skills/revisiona/checklist.md`: "A part that one kind of machine needs and
   every machine runs: say what its failure stops on the others, and test it there." Answer: accepted by the manager
   session, on the user's delegation, written by a work of its own. Its case for `claude_docs/evals/`: a step for BIOS,
   before the version is written, whose failure by UEFI leaves the disk out.

## Independent design

`Plan` agreed on 2 and 6. It added 5, the order of the disks and the sticks, the yes to no Secure Boot, and the refusals
before the ISO. Otherwise:

- 1, only where BIOS started the PC: kept, for H17; a fault now stops no server by UEFI.
- 3, a copy from the other disk: changed to it.
- 4, the flag on the entry of GPT: kept, since UEFI firmware from before July 2021 then refuses the disk.
- 7, EDD: kept; it cannot tell two equal disks apart (trial).

## Independent critique

- Level: full, because it changes `modules/boot/` and `installer/`.
- Critic: `.claude/agents/critic.md`, two, each with one half of the checklist.
- Count A: 6 findings: 6 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 106781 tokens, 2 minutes.
- Count B: 8 findings: 8 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 144620 tokens, 2 minutes.
- Plan: 405428 tokens, 9 minutes; what it found and changed is above.
- None is blocking. The important ones:
- A1, B4: a failure of the step on a server by UEFI left the disk with no update. Named and passed over there. `bar:` "To
  decide", 1; its case: `mirror.nix`, `bios` before `slot`.
- A2: after a way back, a disk that joined got an older core under a newer `boot.cfg`. It copies both from one disk.
  `work:` the core is no file of the ESP.
- A3, B5: "starts" was said of cards with no program for BIOS, and of eMMC. "Cannot" or "may". `held:`
  `.claude/skills/revisiona/checklist.md`.
- A4, B1: a visible disk that was out starts the version before. Named, accepted, tried in `boot-each-disk`. `held:`
  `claude_docs/decisions/0095-the-start-of-a-server-is-all-ours.md`.
- A5, B6: H17 "both ways" was too strong. The limit is in Goals and in ADR 0210. `work:` one entry of 16 bytes.
- B2: two disks, one hidden, could not show choice 5. The order of the starts is in `choices.md`. `held:`
  `.claude/skills/revisiona/checklist.md`.
- B3: choice 5 had no options, and shared `early.cfg` with every machine. Written; a file of its own. `held:`
  `claude_docs/README.md`, "An argued choice".

## Sources

In `choices.md`. Not verified: a real BIOS; the lines and the minutes.
