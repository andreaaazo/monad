<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the start of the server and the cloud, 2026-12-25

- Budget: 3300 words (the manager session, delegated by the user, 2026-12-25)
- Skill: /progetta
- Commit: `a47a6b4e`

An *ESP* is the partition a firmware starts from; the *seal* (`modules/boot/seal.sh`) signs what
GRUB, the program of the menu, reads; a *slot* is a signed folder of the ESP with one version; the
*initrd* opens the disks; *PID 1* is the first process.

## Summary

- Each disk holds the whole start, written by our seal: GRUB, the version that starts and the one
  before. GRUB starts the newest that any disk shows.
- A new version is tried once, from one disk. The *guard*, a small process of the version before,
  started before the system, brings that version back when nobody confirms.
- It lives in `modules/boot`; the start of a workstation does not change. Level: full.

## Goals

The plan asks for "the one design of the start of the two roles". Two parts do not hold: the
format needs no change for BIOS (choice 3), and plan 7 passes 1000 lines.

| Goal | Met when |
| --- | --- |
| H1, H2, H8; the room of H18 | slice `boot-server`, increment 1: each disk out, an update with one dead, Secure Boot on; the gap before partition 1 free |
| H1, a disk that replaced another; H3, S12, H15 to H17, S17 | increment 2: `boot-server`, slice `network`, unit tests |
| S8 | increments 3 and 4: slices `update-running` and `update-restarted` |
| S7, H14 and S13 once updated | increment 5: slice `update-remote` |
| C9, C13, C17 | increment 6: slice `update-cloud` |

## Non-goals

- The start by BIOS: drawn in choice 3, built by the design of plan 12.
- A hung kernel, a broken GRUB: off and on, and the ISO, as S8 says. A watchdog, as the spec says.

## Choices

Weights: Resilient 3, Essential 2 (principle 10), Native 2 (principle 8). Secure Boot, BIOS in the
cloud (ADR 0086) and GRUB (ADR 0030, the user) are constraints. "Tried" is a trial of this run, in
QEMU, with the pinned versions.

### 1. What writes the start on each disk

| Option | Resilient | Essential | Native |
| --- | --- | --- | --- |
| Status quo: one ESP | dies with its disk | – | yes |
| `mirroredBoots` | a dead ESP stops the later ones (`grub.nix:831`) | a menu, a theme and Perl | whole |
| NixOS's menu in memory, sealed, then copied to each ESP; the runner-up | yes (inferred) | the same, and three versions in memory | the menu |
| **Our slots alone**, by `boot.loader.external.installHook` | yes (tried) | no Perl: 112 MiB less (measured) | NixOS's hook for it |
| systemd-boot, Limine | the first has no BIOS, the second writes no "once" | smaller | one ESP each |

- **It touches two choices of the user**: "NixOS writes the menu" (ADR 0045) and "NixOS's menu stays
  as NixOS writes it" (ADR 0048), both for the look of a workstation, where they stay whole. The
  runner-up respects both. A no of the user costs `menu.nix` and `grub/server.cfg`, about 120 lines
  with their tests.
- The seal runs once for each ESP, as a process of its own: one that fails is named, the others go on.
  The *serial* says which slot is newer: one more than the highest of all the ESPs.
- `server.cfg`, signed, lists the slots of every disk by serial. When one does not load, GRUB goes on
  to the next (tried: a kernel with one wrong byte, Secure Boot on).
- A unit bound to the mount of an ESP brings a disk that returns, or a new one, in line: it copies
  the slots of the newest ESP with their signatures, and never signs, so it makes nothing newer.
- Firmware: an entry `monadOS <n>` for each ESP in line; the removable path on each, for a new board.
- Risks:

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A firmware shows GRUB only its own disk, and that one is old | each update removes the entry of an ESP not in line | `boot-server`: the entries; the firmware, a hope |
| One seal writes every ESP | one at a time, each read back | `test-seal`, a cut between two |
| `modules/nix/cleanup.nix` reads GRUB's `configurationLimit` | it reads `monad.boot.versions`; each slot is a root of the store | nix-unit; `boot-server` after a cleanup |

### 2. The program both versions share

- Today a new path of the seal rebuilds GRUB's image, at almost every update. Now only a different
  content does, by a confirmed version, at its next start.
- Rejected: never renewing it, which keeps its security faults.

### 3. The room for BIOS

- **The format does not change.** disko starts partition 1 at 1 MiB, and leaves 1007 KiB free after
  the table. Our GRUB for BIOS takes 249, and its limit is 444 (`mkimage.c:1272`).
- Tried: partition 5, type EF02, added to a disk already formatted; the same signed files started by
  SeaBIOS and by UEFI, from two disks.
- The design of 12 builds partition 5, an `i386-pc` image in the free half of it, then the first
  sector, which points to it: a cut leaves the old one.
- Runner-up: partition 5 today, which buys nothing (ADR 0097).
- **Disks with sectors of 4096 bytes** start by UEFI (tried, Secure Boot on, the flag too), and one
  disk of `boot-server` is such, with an ESP of 300 MiB: one of 66 did not start. They mix with
  others: the sets have sectors of 4096 on any disk (`modules/disks/server.nix`).
- By BIOS they did not start (tried): SeaBIOS refuses them on virtio and SCSI; on NVMe GRUB stops,
  since its first stage counts sectors of 512 (`boot.S`). So plans 12 and 14 read
  `queue/logical_block_size` before they touch a disk, and refuse such a one: it wants UEFI.

### 4. Tried once

| Option | Once, with many disks | BIOS |
| --- | --- | --- |
| `next_entry` of NixOS's menu | once for each disk | yes |
| `BootNext`, the runner-up | the firmware's word | no |
| **A flag on one ESP** | yes (tried, Secure Boot on) | yes (tried) |

- The trial slot is signed; the flag beside it is not. GRUB erases it, reads it back, and starts the
  trial only if it is gone. That disk dead: no trial, the version before starts.
- **A trial is good for the next start alone.** It has a number, signed; each ESP holds the number of
  the one that may start, and the highest counts (tried, two disks). The keeper (choice 5) raises it
  at each write of a slot and, with a trial open, when another version begins to run or at a start
  that is no trial. So a disk back with its flag starts nothing old.
- Risk: a power cut right after may repeat the trial, since GRUB asks no flush (`efidisk.c`): a hope.

### 5. What brings the version before back (A4)

| Option | Second trial | First trial |
| --- | --- | --- |
| Nothing | the owner is shut out | the same |
| Units on the kernel's command line (`systemd.extra-unit.*`), then a service; the runner-up | needs the new systemd whole | the new version's unit decides if it is stopped (`main.rs:738`) |
| **The guard**, one process for both | needs the new kernel alone | no switch touches it: it is no unit |

- Every slot starts with `rdinit=/monad-guard`: a static program, in an archive that the seal appends
  to the initrd and signs with it. It leaves a copy of itself running, then becomes the real `/init`.
  Named with `@`, it outlives the initrd (`killall.c`).
- In a trial the archive is the one of the version before; else the version's own. The kernel's
  command line names the version it comes from, the *keeper*.
- It holds the *base*, the version to go back to: the keeper at the start, then each version
  confirmed for good. The server is *at rest* when no switch holds its lock (`main.rs:1810`), the
  start is no open trial, and the version that runs is the base or the one that waits for its
  restart. Out of rest for 10 minutes, the guard goes back; only a new version that runs starts the
  count again.
- At home it asks PID 1 for a restart, and forces it after 31 minutes, one past systemd's own limit
  (`reboot.target`). A crash of PID 1 restarts by `systemd.crash_action=reboot`.
- In the cloud it counts from the unlock, ends a switch that hangs, and runs `switch-to-configuration
  test` of the base, with no restart.
- At a start that ends a trial, the journal says that the server went back, and why: not confirmed in
  time, as the start before says; its disk missing; else a failure or a power cut.
- **A4 holds, tried in five cases**: a version that says nothing, one with PID 1 crashed, one that
  waits for ever before the unlock and one that fails there were restarted; a confirmed one stayed.
  In the cloud's way the old version was back in 3 seconds. `update-restarted` proves GRUB after that
  restart, not tried.
- Nothing restarts it: the kernel spares it when memory runs out (`oom_score_adj`), and `confirm`
  refuses without it.
- The runner-up is native. Kept out: S8's way back "needs nothing of the new version".

### 6. Who writes during an update, and what confirms

- `switch-to-configuration` runs the hook of the new version, which only calls `monad-boot confirm
  <version>` of the keeper: a version not confirmed writes nothing.

| Asked for | When | Then |
| --- | --- | --- |
| the base | always | it is the newest slot; any trial is removed |
| the version on trial since the start, not undone | over a connection from another machine | it is the newest slot on every ESP, and the base |
| the version that runs, counted by the guard | over such a connection, opened after it began to run | the base is the newest slot; the version goes on trial, on one ESP |
| the version that waits for its restart | always | nothing changes |
| anything else | – | refused, with the command to type |

- logind tells the connection: a remote session, and when it began. `nh` opens one at each run, so one
  `switch` never confirms itself, though it calls the hook twice (`remote.rs`).
- The owner types `nh os test`, `nh os switch`, a restart, `nh os switch`, the same commit (ADR 0087).
- `NIXOS_INSTALL_BOOTLOADER=1`, which `nixos-install` sets, writes with no trial.

**The morning after.** The owner tries a version in the evening and is away; at night the power goes
and comes back.

| They had typed | At home, in the morning | In the cloud |
| --- | --- | --- |
| `nh os test` | the version before, since 10 minutes after the test | the version before, waiting for the passphrase |
| `nh os switch` too | the version before: the new one started with the power, and the guard restarted 10 minutes later | the new one, waiting for the passphrase: confirmed within 10 minutes of the unlock, else back with no restart |

- At home, stick in, S1 holds and the data are mounted; stick out, each start waits for the
  passphrase, those 10 minutes included. The trial's disk dead that night: the version before. The
  journal says why; the same commands try again.
- Rejected: a trial only at a restart the owner asks. S8 says "its first restart".
- The way back never brings back the data: a service whose new version rewrites its own needs a plan
  (principle 17).

### 7. Back alone, on any part (increment 2)

| Need | Setting | Source |
| --- | --- | --- |
| no limit of passphrases | `tries=0` | `cryptsetup.c:2628` |
| a panic, a crash of PID 1 or a failed start restarts | `panic=10`, `systemd.crash_action=reboot`, `boot.panic_on_fail` | `systemd/initrd.nix:840`; `main.c:360` |
| no console waits after the unlock | `systemd.enableEmergencyMode = false` | `emergency-mode.nix` |
| a disk card changed | one list of modules, `modules/disks/cards.nix` | `all-hardware.nix` lacks `mpt3sas`, `megaraid_sas` |
| AMD at rest | `amd_pstate=passive`, last on the line | in `active` mode a server is held at nominal (`amd-pstate.c:1853`, 633) |
| any network card | what networkd does today, now tested | `network-interfaces-systemd.nix:61` |

- Rejected for AMD: the governor `powersave`, slowest on other drivers.

## Conflicts

- Resilient beats Essential: the guard. Essential beats Native: no menu of NixOS.

## Pre-mortem

1. A firmware started an old disk. Changed: GRUB looks at every disk, and the entries of old ones go.
2. The second update had no way back: the guard had ended. Changed: it lives as long as the machine.
3. The cleanup took a version a slot names. Changed: each slot is a root of the store.

## Doors and blast radius

- Every choice is two-way: `NIXOS_INSTALL_BOOTLOADER=1` of an older version writes the start again.
- The format of the first real server stays the one-way door it was: "To decide" 2.
- Reach: servers alone; no host is one yet. When wrong: the ISO (H13).

## Surface

| Entry | Need | Threat | Test |
| --- | --- | --- | --- |
| the guard: root, always, 2.3 MiB, outside systemd's sandbox, no socket | S8 | code before the disks open; a restart nobody asked | `boot-server` with one wrong byte, signed as the initrd is; `go test`, each cause of a restart |
| the flag and the numbers on the ESPs, unsigned | once | a second trial of what the owner signed | `test-seal`, `update-restarted` |

`/security-analizza` reads them at the home gate.

## Data and code

- No new data. The role passes `monad.boot.server`: `partitions`, from the read-only
  `monad.disks.startPartitions`; `menu`, 2 seconds at home, 30 in the cloud; `wayBack`, `restart` or
  `switch`; `minutes`, 10, or 1 in the VM tests.

## Tests

The VM tests run in CI alone.

| Test | Level | Holds |
| --- | --- | --- |
| `modules/boot/tests.nix` | nix-unit | hook, options, the kernel's line with 10 minutes written out, no Perl on a server |
| `test-seal` | build | 1, 2, 4: a cut after each step on two ESPs, one read-only, one old; the serials of a copy; a trial whose number is over; an equal image kept |
| `go test` | unit | 5, 6: each row of the table, the base after each, each way in and out of rest on a fake clock, the literal `confirm <version>`, which another version reads |
| `boot-server` | VM | 1, 3, 7: each disk out, one with sectors of 4096 bytes; an update with one dead; an old one and a blank one back; a disk, a graphics and a network card the report does not name; four wrong passphrases |
| `network` | VM | H15: one cable that moves, two networks |
| `update-running` | VM | first trial: network off, by a version with no `monad.boot`; `sudo` broken; a switch cut halfway; power cut; a service slow to stop; two updates with no restart between; the guard killed |
| `update-restarted` | VM | second trial, Secure Boot on, one disk dead: confirmed, up past the limit; failed before the unlock; waiting there; the morning after; going back by hand; another version tested over an open trial; the trial's disk dead, then back |
| `update-remote` | VM | S7 by nh between two machines, the server with 2 threads and 4 GiB; S13: every file listed, no source of the repo in the store |
| `update-cloud` | VM | C9, C13: the uptime never falls; an update after a way back; C17: 2 GB, our programs compiled with no cache while the owner logs in, none killed for memory; the morning after, both rows |

- Once, in the pull request of 1: `nix-diff` of `vader` shows only the signing program
  (decided by the manager session, delegated by the user, 2026-12-25: one program signs
  for every machine).

## Plan

| # | Plan's | Files | Lines | CI |
| --- | --- | --- | --- | --- |
| 1 | 1 | `modules/boot/{options,loader,splash,server,menu,seal}.nix`, `seal.sh`, `mirror.sh`, `grub/server.cfg`, `seal-test.nix`, `tests.nix`, `vm-test/server.{nix,py}`; `modules/disks/{options,server,tests}.nix`; `modules/nix/{cleanup,tests}.nix`; `flake-modules/vm-tests.nix`; docs | 880 | 10 |
| 2 | 3 | the unit that brings an ESP in line; `modules/boot/server.nix`; `modules/disks/{cards,server,tests}.nix`; `modules/power/`; `modules/network/vm-test/`; `boot-server` with S1 | 800 | 8 |
| 3 | 7: S8, first trial | `modules/boot/program/` (the guard, `confirm`), `guard.nix`, the archive in `seal.sh`, `vm-test/running.{nix,py}` | 890 | 9 |
| 4 | 7: S8, second trial | the trial slot in `seal.sh` and `server.cfg`, its rows in `program/`, `vm-test/restarted.{nix,py}` | 600 | 11 |
| 5 | 7: S7, H14, S13 | `modules/nix/vm-test/`; docs, `README.md` | 500 | 10 |
| 6 | 11 | `wayBack = "switch"`, `vm-test/cloud.{nix,py}` | 450 | 12 |

- Lines estimated from the seal of one disk, 1493 with its tests. This design ships before 1, alone.
- No server is real before 5 (ADR 0091).
- 2 waits for plan 2, 5 for 4, 6 for 4 and plan 10. In the plan, `<design of 1> 3` is 3 to 5 here,
  and `<design of 1> 4` is 6.

## Rollout

- `efibootmgr` and `journalctl --grep=monad-guard` show the state. To go back once confirmed: the
  entry before in the menu, then `nh os switch` of its commit.

## To decide

Answered on 2026-12-25 by the manager session, which the user delegated.

1. Who writes the start, against ADRs 0045 and 0048 of the user? NixOS's menu in memory, which
   respects both; or our slots alone (recommended). Answer: our slots, **to be confirmed by the user
   in person**; ADR 0095.
2. One-way: the format stays, with room for BIOS in its gap (recommended), or partition 5 today.
   Answer: it stays, with disks of 4096-byte sectors tried; ADR 0097.
3. Six increments (recommended), the four of the plan, or the second trial after the first server,
   against ADR 0091. Answer: six.

Proposal for `.claude/skills/revisiona/checklist.md`, "Deployment and update": "A way back is walked
through two updates in a row with no restart between, and through the start after it acted: what it
leaves is the state the next update starts from." Answer: yes, in the one work on the skills.

## Independent design

- `Plan` chose the runner-up of 1, to respect ADR 0045, and the one of 5.
- Taken from it: GRUB's image compared by content; the lock of a hung switch; the flush GRUB does not
  ask; nh's two calls; a writer that is never on trial.

## Independent critique

- Level: full, because it changes the start and the disks, critical parts of
  `claude_docs/overview.md`.
- Critic: `.claude/agents/critic.md`, two, A and B, each with one half of the checklist.
- Count A: 14 findings: 14 accepted, 0 rejected, 0 to decide; the 2 blocking withdrawn after the
  rebuttal, which found A7. Cost: 194312 tokens, 4 minutes. A8 to A14, none blocking, come from a
  second reading that the manager session asked: the disks of 4096-byte sectors, the morning after,
  the ADRs and the cuts.
- Count B: 9 findings: 9 accepted, 0 rejected, 0 to decide; the blocking one withdrawn after the
  rebuttal, which found B9. Cost: 169771 tokens, 3 minutes.
- Trials: for A8 and A9, GRUB with Secure Boot on: a trial ended on one disk is left out on another,
  in both orders. For A14, each BIOS trial again with its own log: the same results.
- Plan: 336034 tokens, 10 minutes; what it changed is in "Independent design".

| # | Gravity | Verdict and fix | Lesson |
| --- | --- | --- | --- |
| A1 | blocking | Accepted: the unit of a disk that returns signed the version that runs, and made a trial permanent. It copies, and never signs | `bar:` the line proposed in "To decide" |
| A2, B1 | blocking | Accepted: from the second update on nothing ended the first trial, and after a way back in the cloud the refused version wrote. One guard, for as long as the machine runs; the keeper writes | `bar:` the same line |
| A3 | important | Accepted: a flag still set could start an old trial. Every write of a slot ends it | `bar:` the same line |
| A4 | important | Accepted: the unit of the new version decides if the watch is stopped (`main.rs:738`, reread). The guard is no unit | `work:` one line of one program |
| A7 | important | Accepted: a count that nothing stopped would restart a server after the last confirmation. One rule of rest replaces the causes | `held:` `.claude/skills/progetta/SKILL.md` |
| A8 | important | Accepted: a trial still open started after the way back of another version. It is good for the next start alone, by its number | `bar:` the same line |
| A9 | important | Accepted: with its disk dead that night, a trial started days later. The same number ends it, on every ESP | `bar:` the same line |
| A10 | important | Accepted: the second call of the hook was refused, and nh failed with the trial open (`main.rs:271`, reread). A row of its own | `held:` `.claude/skills/progetta/SKILL.md` |
| A11 | important | Accepted: in the cloud a server waits for the passphrase after a power cut. The table says so | `held:` `.claude/skills/progetta/SKILL.md` |
| B2 | important | Accepted: ten real minutes for each fault do not fit a slice. `minutes`, two slices, the literal in nix-unit | `work:` a limit of this design |
| B3 | important | Accepted: a restart forced after 15 seconds cut good services. After 31 minutes (`reboot.target`, reread) | `work:` the limits of systemd |
| B4 | important | Accepted: 1 and 3 passed 1000 lines. The design ships alone, seven is split in three | `held:` `CLAUDE.md` |
| B5 | important | Accepted: C17, H14 and S13 had no test described. They have | `held:` `.claude/skills/progetta/SKILL.md` |
| B6 | important | Accepted: systemd restarts by itself when PID 1 crashes. Used, and the runner-up falls on S8 alone | `work:` one setting of systemd |
| B7 | important | Accepted: a `drvPath` in a unit test is red at each update. Read once, in the pull request | `held:` `claude_docs/code/tests.md` |

## Sources

- nixpkgs `23bf3288`: the files named above, `external.nix`, `facter/`; GRUB 2.14; systemd 262.2;
  Linux 6.18.68; nh 4.5.2; disko. Read 2026-12-25.
- Not verified: a real firmware; the guard as rewritten after the critics, tried only as the process
  that ends the second trial; `amd_pstate=passive` on a real server (H20); an update by nh between
  two machines; every line and minute.
