<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of a new key stick for a server, 2026-12-30

- Skill: /progetta
- Commit read: `9a113e2f`

## Summary

- `sudo monad-disks stick <disk>`, on the running server, proves the recovery passphrase, writes a new stick, reads it back, adds
  its key and tries it.
- In `modules/disks/program`: no ISO, no restart, `host.nix` as it is.
- Level: full, for the keys. Weights: Resilient 4, Secure 3, Essential 2.

*Stick*: left in the server, its partition starts with the 4096 bytes that open the system (ADR 0037). *Slot*: what one key opens in LUKS,
the encryption.

## Goals

Once a stick breaks, each start asks for the passphrase.

- G1. The server starts alone again: `disks-stick`.
- G2. What the owner just proved opens it, whenever the power goes: `stick_test.go`, a cut at each write.
- G3. The older stick opens no disk in use: `disks-stick`, increment 2.
- G4. No stick is erased before its owner reads what it holds: `stick_test.go`.

The request holds, but not without the passphrase: only it proves a way in.

## Non-goals

- A lost passphrase; the TPM (ADR 0037); a second stick; disks out, set aside or spare, whose headers keep the
  older keys (ADR 0156): it names them.

## Choices

### 1. Where it lives

| Option | Resilient | Essential |
| --- | --- | --- |
| Status quo, by hand | one slip closes the server | nothing |
| **A verb of `monad-disks`** | over SSH, while it serves | asks, locks, knows the layout |
| `installer repair` | stops the server, and seldom gives a key | has the steps (`rekey.go`) |
| `systemd-cryptenroll` 262.2 | enrolls no key file; `--wipe-slot=password` takes the passphrase too | native |

- `installer enroll` and `open` touch no slot, no stick.
- The ISO would win if the passphrase started no server.

### 2. The order

- It tries the stick, writes it, reads it back, adds its key, tries again: a stick that lies changes nothing on the server, and after a
  cut the next run writes again.
- Rejected: add, then write, as `rekey.go`: a cut leaves a slot whose key nobody has;
  `luksChangeKey`, which takes the slot of the passphrase.
- A stick that opens already is not written.
- The slot takes its key from the stick (`--new-keyfile-size 4096`): no file holds it.
- A closed session stops no write. Cut at each step, a file still opened with the passphrase (trial).

### 3. Which keys leave

| Option | Secure | Resilient |
| --- | --- | --- |
| **All but the new one and the passphrase** | a lost stick opens nothing in use | good copies die |
| Only if the owner types that it was lost | a thrown one may still read | copies live |
| None | the lost one opens for ever | copies live |

- One-way (principle 17): its own increment, which first says how many go.
- With the passphrase, `luksKillSlot` never drops its slot; with an empty one, even the last (trials): refused.
- The second would win if owners kept copies.

### 4. Which stick, and when

- `/dev/disk/by-id/usb-…`: it shows what it is and holds, and wants `erase` typed, as `keep`.
- Rejected: a blank one, as `join`: raw data passes for blank (trial), a stick from a shop never; a list, a second way to
  name a disk.
- Refused: a disk of the layout, one in use or unread, a second key stick.
- It takes the lock of `join`, but runs with a version on trial, whose restart needs the stick.

### 5. Who learns that a stick is dead

- `status`, and so the greeting: it looks for the stick, and reads the result of a monthly try by root. It names one that is gone or does
  not open, or an older key left by a cut, and says to make a new one before the next restart.
- The try reads 4096 bytes, as a start does, and writes nothing: no wear (inferred).
- Rejected: the look alone, blind to a stick that no longer reads; the status quo: the outage tells.
- Only `status` knows the set `stick`: at the end of `replace` it would call a good copy bad.

## Conflicts

- Resilient against Secure, in 3: Secure wins.

## Pre-mortem

1. The new stick opens here, not at the start. Hence USB alone, whose drivers the start has, and a last line: restart near its screen.
2. `keep`, from a half set aside, brings the older header back. Hence it says to run `stick` again.
3. A cut leaves the older key unseen. Hence 5.

## Doors and blast radius

- One-way: the drop, once both ways in are proved. Backup: the passphrase. Test: `disks-stick`.
- Two-way: the rest; the new stick opens older versions too.
- It reaches each server but the cloud's. Wrong, that waits at its screen.

## Surface

- A verb and a monthly job of root; no port. The key is only in memory and on the stick.

## Data and code

- A host keeps its `stick`; the 4096 bytes are fixed.

## Tests

- `stick_test.go`, unit: the order; a cut, a fault, a hangup at each step; each refusal; the names. It holds 2 to 4.
- `disks-stick`, CI: a FAT stick, a restart. It holds 1 and 3.
- `main_test.go`, `greeting-test.nix`, unit: no stick, also in a `replace`. They hold 5.

## Plan

1. `feat(monados): make a new key stick on the server that runs`, 700 lines: `main.go`, `stick.go`, `join.go`, `keep.go`, tests,
   `keys.nix`, `options.nix`, `installer/README.md`, `stick.md`, `repair.md`. It drops no key, and says so.
2. `feat(monados): let a new key stick close the older ones`, 250 lines: `stick.go`, tests, ADR 0169. After the user's yes.
3. `feat(monados): say when the key stick does not open`, 400 lines: `health.go`, `server.nix`, tests, `status.md`.

## Rollout

- With the next update; once typed, a restart asks nothing.
- Back: `nh os rollback`; the stick stays good. Signal: `status` calls a good one dead.

## To decide

1. For the user, one-way: the drop of 3. Recommended yes; answer: PENDING.
2. Increment 3. Recommended yes; answer: yes (`manager-sessioni-claude`, delegated).
3. For the user, a line of `/progetta`, "Phase 4", for 2 and B3: "A command that replaces a thing says what it does when it finds it gone,
   broken, still good, or half done by a cut run." Answer: PENDING.

## Independent design

- `Plan` differs on a daily try: other checks are monthly. From it: `erase`, and the stick that opens already.
- It feared a stick with a read error, on which systemd never asks (`cryptsetup.c:2256`). A virtual server asked after 10 s: udev, which
  reads that block first, names no partition. The guide says to pull out a stick that stops a start.

## Independent critique

- Level: full, because it writes the keys of a critical part.
- Critic: `.claude/agents/critic.md`, two, each with a half; B is the second.
- Count: 22 findings: 22 accepted, 0 rejected, 0 to decide; the blocking one withdrawn for increment 1. Cost: 328000 tokens, 6 minutes.
- 1 (blocking), B9: the drop is one-way, and was called two-way. Now an increment that waits for the user.
- 2, B2: a good stick was written before its key was added. Now it is tried first; `bar:` proposed.
- 3: a spare keeps the older header too. Named.
- 4, B4: raw data passed for blank, and nobody read which stick it was. Now shown, `erase` typed.
- 5, B8: `installer enroll` and `open` were not weighed. A line.
- 6: `keep` can bring the older header back. It says so.
- 7: no test held the names of those disks. Added.
- B1: `luksKillSlot` drops the last slot on empty input. Refused, in the fake server too.
- B3: a cut or a closed session was silent. Neither stops it, and the monthly try tells.
- B5: a stick from a shop was refused, with a command that can be wrong. Same fix as 4; the test starts from FAT.
- B6: the line of `status` had no place. A set of its own, out of `replace`.
- B7: a stick that no longer reads stayed unseen. The monthly try.

## Sources

- systemd 262.2, cryptsetup 2.8.8 (nixpkgs `23bf3288`), 2026-12-30.
- Trials: cryptsetup on files; `blkdebug`, QEMU 11.1.2.
- Not verified: a real stick; an add on a system in use.
