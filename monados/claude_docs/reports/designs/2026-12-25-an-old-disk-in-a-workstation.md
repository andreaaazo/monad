<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of an old monadOS disk in a workstation, 2026-12-25

- Skill: /progetta
- Commit: 4f6a6aa5

## Summary

- Today a workstation beside an old monadOS disk opens a mix of the two, or does not start.
- It will open each partition by the path of its declared disk, as the server does, and say which
  one is missing.
- `modules/disks`, `installer/`, `core/vm.nix`: one pull request, about 650 lines. Level: full.

## Goals

A machine neither takes an old monadOS disk, added after the install, for its own, nor mixes the
two, on any hardware and number of disks; a person reads which disk is missing.

Tried in a virtual machine, Secure Boot off, 11 starts of `new`:

- 5 opened the system of `old`: the start stops, "Failed to find init in sysroot" (3 of 3 with the
  programs on each disk).
- 3 opened the `/boot` or data disk of `old`, with no error; 3 were right.
- udev gives a label to the last disk it saw (`udev-node.c:501`, systemd 262.2).
- `reset-root` deletes `@previous` of the disk it opened. An update with the other `/boot` moved
  the firmware's entry to `old`: unplugged, the PC did not start in a minute.
- A main disk missing: the logo for 90 s, then "emergency mode", no disk named. A data disk missing:
  nothing, and its folder fills the main disk.

Met when the VM test `disks` and these pass:

- only declared disks open: `testOpensOnlyTheDisksItDeclares`;
- `enroll` opens the disk the person means: `TestEnrollAsksWhichOfTwoDisksOfMonadOS`;
- a missing disk is named, and nothing is saved elsewhere: `testSaysWhichDiskIsMissing`,
  `testLocksEachFolderOfTheDataDiskBeforeItsMount`;
- `task run` and `test:host` as today: the same derivation but `nixos-version` (tried).

No monadOS is installed; later, it would cost one update and a restart (tried).

## Non-goals

- Two disks with one name (ADR 0109); starting the old system.
- The server's message: `monad-disks status` names the disk and exits 3.

## Choices

Drivers: **resilient** (it opens what it declares, or stops); **one way** for both roles (the
manager session, for the user); **minimal** (principles 8, 10).

### 1. How a partition is found

| Option | Resilient | One way | Minimal |
| --- | --- | --- | --- |
| Status quo: its label | no (tried) | no | nothing |
| **`<device>-part<k>`** | yes; stops when the disk changes name | yes | 13 lines |
| A PARTUUID from a hash of `device` (disko, `gpt.nix:84`) | yes, a changed name too; not beside a `dd` clone | no | a hash |
| Labels of each install | the same | no | breaks `enroll` |

- **Why it wins**: one mechanism, tested on the server. The hash would win if disks often changed
  name: accepted, since it stops and says so.
- **Rejected** too: the disk that started (`bli`) follows the firmware; a check at the start waits
  for a person; udev's `link_priority` opens `old` when its own is missing.
- **Risks**: a bus gives partitions no `by-id` name (virtio, NVMe and SATA tried; then `test:iso`);
  the disk changes name (choice 2; the steps, tried once).
- **Confirmation**: the unit test, which also holds disko's numbers.

### 2. A missing disk

| Option | Resilient | Minimal |
| --- | --- | --- |
| Status quo | no disk is named | nothing |
| **Main: `emergency.service` names it. Data: `OnFailure` starts a unit that fails, and each new shell says it** | whatever stops the start | 70 lines |
| `users.motdFile` for the data disk | misses who logged in before the 90 s | 68 |

- **Why it wins**: no wait added; it reaches a person already in the desktop.
- The folders of the data disk refuse writes while it is out (the manager session, principle 11):
  `chattr +i` under the mount, set before it, 20 lines. Tried: `root` is refused, a person logs in,
  and with the disk back a restart mounts it, writable.
- **Risk**: plymouth's module empties `ExecStartPre` (`plymouth.nix:91`); the unit test holds ours
  after it.

### 3. `installer enroll`

The ISO knows no host: it finds the disk by label.

| Option | Resilient | Minimal |
| --- | --- | --- |
| Status quo | adds the keys of an old disk | nothing |
| Stop on two disks | a soldered one cannot be unplugged | 25 lines |
| **Ask which one, open it by path** | yes (tried in Go) | 40 lines |

The stop of #347 in the install goes: with paths the format spares an old disk (tried). Its second
look before the erase stays.

## The firmware

- **Workstation**: the entry names the ESP by PARTUUID. With no entry, or its disk missing, the
  first disk with `EFI/BOOT/BOOTX64.EFI` starts (tried); Secure Boot refuses another install's
  (inferred).
- **A `dd` clone** shares its PARTUUID: its GRUB may start (tried). Unplug it.
- **Server**, Secure Boot on: beside a disk signed by other keys, with higher serials, it started
  its own version (tried).

## Conflicts

A disk that changes name stops the start: resilient beats convenient.

## Pre-mortem

1. "It does not start in the new USB case": the message, the steps.
2. "`task run` hangs on a new partition": the override maps them all.
3. "My photos are on the wrong disk": the folder refuses them.

## Doors and blast radius

All two-way: revert, update, restart. If wrong, no workstation starts: `test:iso` is red.

## Surface

None: another disk's label no longer picks what opens.

## Data and code

The host chooses `device`.

## Tests

- Here, tried: nix-unit, the installer's Go; each fails without its line.
- On the pull request: the VM test `disks`, with `/boot` and a data disk, beside a disk whose labels
  win by a udev rule, then without each declared one. It reads the console: here the unit test was
  green, the screen empty.
- After it: `test:iso`, `test:host`, `bench:disks`.

## Plan

One increment, from `main`:

- `modules/disks/`: `shared.nix`, `layout.nix`, `missing.nix`, the tests, the benchmark's links.
- `core/vm.nix`, `installer/iso/program.nix`: the label.
- `installer/program`: #347's reader of partitions (`machine.go`), the choice of `enroll`, the
  second look.
- `installer/README.md`: "The PC Does Not Find Its Disk", with what is not tried.
- The docs; ADR 0116, which extends 0049. #347 closes, once its useful half is all here.

## Rollout

With the first install. Checks: `findmnt /boot`, `sudo cryptsetup status system`. Back: the version
before, in GRUB.

## To decide

Answered by the session `manager-sessioni-claude`, for the user:

1. Files saved while the data disk is missing: refused. Recommended: a line in the notice.
2. A main disk that changed name: the steps from the stick, as recommended.

## Independent design

`Plan` chose the same, but a stop in `enroll`: choice 3 asks instead.

## Independent critique

- Level: full, because the start, the disks and the installer are critical parts.
- Critic: `.claude/agents/critic.md`, two; they read the draft before choice 2.
- Count: 10 findings: 10 accepted, 0 rejected, 0 to decide. Cost: 290711 tokens, 5 minutes.
- Plan: no new option; the stop in `enroll`. 310215 tokens, 6 minutes.

| Finding | Fix |
| --- | --- |
| The programs came from the host, so four mixed starts would stop on a PC | tried again with the programs on each disk |
| "Nothing is erased" is false: `reset-root` deletes `@previous` | Goals |
| With Secure Boot on, the menu of the firmware does not start `old` | Non-goals, "The firmware" |
| A soldered disk makes `enroll`'s stop a dead end | choice 3 asks |
| A disk that changes name has no way back | choice 2, the steps, tried |
| The hash was judged on a clone, a non-goal | choice 1, weighed again |
| Nothing fails without the `priority` lines | dropped; the test holds the numbers |
| The VM test has no `/boot` and no data disk | Tests |

## Sources

On 2026-12-25, at the pins of `flake.lock`: nixpkgs (`systemd/initrd.nix`, `nixos-enter.sh`), disko
(`gpt.nix`), systemd 262.2 (`udev-node.c`, `job.c:1088`, `service.c:2072`); ADR 0049, 0109.

Not verified: a real firmware, a USB case, `nh os boot` inside `nixos-enter`, Secure Boot on a
workstation beside another install.
