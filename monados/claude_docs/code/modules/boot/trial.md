<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The first restart of a new version of a server

How a version starts once, and goes back unless it is written for good, by ADR 0147. No switch writes
one on trial yet.

## Files

| File | What it holds |
| --- | --- |
| `seal.sh`, step `trial` | the version on trial, on one partition |
| `mirror.sh --trial` | the same on every disk, the roots, `/run/monad-boot/waits` |
| `grub/server.cfg` | when it starts |
| `program/cmd/monad-guard/` | what ends it |

## On each EFI partition

| Path | What it is |
| --- | --- |
| `monados/a`, `monados/b` | the versions written for good, ordered by serial |
| `monados/trial/` | the same signed files, for the one on trial |
| `monados/trial/tried` | a block of GRUB's environment, not signed: empty, or `tried=1` |

- One word for each thing: the serial says which comes first, `tried` whether a trial was used.
- The mirror makes the version to go back to the newest slot, then writes the trial with the next
  serial, and `tried` last: with no such file GRUB starts no trial, so a cut leaves none.
- Writing for good removes the trial, and its higher serial voids one on a disk that is out.

## In GRUB

- Only the disks whose turn it is count (`turn.md`), of those that hold the newest version: a trial
  written on a disk chosen by hand, or on the half left out, never starts.
- Of their trials above every slot, the highest serial counts, and its copies are those of one
  version: two halves of one turn may hold two of one serial.
- It writes `tried=1` on each copy, also when one says it already. With none that did, it adds an
  entry on top for the last copy that took it; when that does not load, the slots follow.

## While it runs

- Its words end with those of the version before: `rdinit=`, its `monad.minutes=`, `monad.base=`,
  and its guard follows the initrd.
- The guard keeps `monad.base`. It counts the minutes from the start of the kernel until a system
  runs, a wait for the passphrase included, then again.
- The udev rule of ADR 0112 does not match with `monad.base`: a panic restarts, disks open or not.
- `/nix/var/nix/gcroots/monad-boot/<n>-trial` keeps it in the store until a write for good.

## Tests

- `test-seal`: what each disk gets, the serials, a disk out and back, a wrong byte, each cut.
- `go test`: the guard over a trial.
- By hand, in GRUB with Secure Boot: a disk out, back, alone, read only; an older trial; two halves;
  no `tried`.

## Open points

- The data stay as the new version wrote them: the one before may not read a format it changed, as a
  database's after a major version.
- A disk out while the trial ran, then left alone, tries it once more; so does one that went out
  before, also once the trial is given up.
- One tested while another waits for its restart: when it goes back, that one starts on trial.
- A version from before this, put on trial, stops at a panic from the unlock to its services.
- A kernel that hangs with no panic stays until a power cut.
- In the cloud it restarts alone too, and waits for a passphrase.
