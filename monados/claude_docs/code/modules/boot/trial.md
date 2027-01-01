<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The first restart of a new version of a server

A version that `confirm.md` accepts starts once, and stays only when it is confirmed again, by
ADR 0147.

## Files

| File | What it holds |
| --- | --- |
| `seal.sh`, step `trial` | the version on trial, on one partition |
| `mirror.sh --trial` | the same on every disk, the roots, `/run/monad-boot/waits` |
| `grub/server.cfg` | when it starts |
| `program/cmd/monad-guard/`, `monad-boot/` | what ends it |
| `program/cmd/monad-boot/next.go` | the next command to type |
| `menu.nix` | who enters reads it, and who tests a version |
| `vm-test/shut-out.nix` | `test:slice`: `update-restarted`, `update-shut-out` |

## On each EFI partition

| Path | What it is |
| --- | --- |
| `monados/a`, `monados/b` | the versions written for good, ordered by serial |
| `monados/trial/` | the same signed files, for the one on trial |
| `monados/trial/tried` | a block of GRUB's environment, not signed: empty, or `tried=1` |

- The mirror makes the version to go back to the newest slot, then writes the trial with the next
  serial, and `tried` last: with no such file GRUB starts no trial, so a cut leaves none.
- Writing for good removes the trial, and its higher serial voids one on a disk that is out.

## In GRUB

- Only the disks whose turn it is count (`turn.md`): a trial written on a disk chosen by hand, or on
  the half left out, never starts.
- Of their trials above every slot, the highest serial counts, and one version of it.
- It writes `tried=1` on each copy, also when one says it already. With none that did, it adds an
  entry on top for the last copy that took it; when that does not load, the slots follow.

## While it runs

- Its words end with those of the version before: `rdinit=`, its `monad.minutes=`, `monad.base=`,
  and its guard follows the initrd.
- The guard keeps `monad.base`. It counts the minutes from the start of the kernel until a system
  runs, a wait for the passphrase included, then again. In the cloud: `way-back.md`.
- The udev rule of ADR 0112 does not match with `monad.base`: a panic restarts, disks open or not.
- `confirm` writes it for good. Another version tested goes on trial over it once confirmed, over
  the one before if not.
- `/nix/var/nix/gcroots/monad-boot/<n>-trial` keeps it in the store until a write for good.

## The next command

- `monad-boot stays` prints it, and exits 65: `nh os switch` for a version only tested, the restart
  for one in `waits`, whatever runs, or once the guard died, `confirm` for one in its trial. With 0 it may name one that did not stay, by its root, or the restart,
  when one older than `newest-<serial>` runs. What undoes the newer one never follows `type:`. `status` tells a person the same.
- `greeting.nix` runs `stays` as root for who enters; 0 and 65 are answers, else `login.md`. `pam_motd`
  reads as that person, who may not open `/run/monad-boot`.
- The activation of a test runs `status`, `mirror.sh` ends so, and `monad-disks join` and `replace`
  print `stays`, and refuse.
- Not the guard: roots are on the disks, and one that hangs would stop it.

## Tests

- `test-seal`: what each disk gets, the serials, a disk out and back, a wrong byte, each cut.
- `go test`: the guard over a trial; what is written, over what; what `stays` and `status` say.
- `update-restarted`: a power cut before the restart, then nobody confirms; a panic after the
  unlock; a start that fails; the disk of the trial dead, then back; confirmed, then a power cut;
  the command read each time. `update-shut-out`: an old fault, and the second confirmation.
- By hand, in GRUB with Secure Boot: a trial out of turn; a disk out, back, alone, read only; an older trial; two halves;
  no `tried`.

## Open points

- The data stay as the new version wrote them: the one before may not read a format it changed.
- A disk out while the trial ran, then left alone, tries it once more; so does one that went out
  before, also once the trial is given up.
- One tested while another waits for its restart: when it goes back, that one starts on trial.
- `confirm` typed by hand holds no lock of NixOS: past the minutes a restart
  cuts its write, while a way back by a switch waits for it.
- A version from before this, put on trial, stops at a panic from the unlock to its services.
- A kernel that hangs with no panic stays until a power cut. No watchdog before a
  first hang.
