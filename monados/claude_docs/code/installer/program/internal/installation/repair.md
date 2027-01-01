<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How the installer repairs a server

`repair.go`, for `installer repair <host>`: a PC lost with its SSH key, a password forgotten, a start that fails. It writes a
new version on the disks in use, and formats nothing. `cloud mend` shares its steps: `mend.md`.

## Before the yes

- It looks at the disks over the layers, opens the chosen ones, as `enroll` (`opened.md`), by the passphrase.
- The host files are those of the ISO, else those of the last version written for good (`etc/monad`, its secrets too): the screen
  names it, and says when an earlier command of this start left them. The person is the ISO's: a key from the disks may be the lost one.
- That version is the highest `newest-<serial>` that a slot root holds too: `mirror.sh` writes it before any slot, and the profile
  may name one given up. Else it stops, and never takes the profile: each release that installs a server, since 2026-12-29, writes both.
- The public key of its secrets comes from the server: `key.md`.
- No interview: it keeps `facter.json`. Each disk in use must have in `host.nix` the number its partitions say (`system-<n>`): the start finds its disks by that order.
- The keys that enter now come from the plan: `enter`, the person's, and `signers`, the devices of the folder, which enter
  `monad-folder` alone. Those that entered are read in each version of the profile and of the boot's roots, by its own
  `bash` in a `chroot`: its links are absolute. Each is shown by its fingerprint.
- A version that does not read, or a disk with no root there (none, or a cut before the names), may let in a key now
  out: both are retired. A stop would leave a server from before those roots unmended.
- A line with `restrict` is of `monad-folder`, any other of the person: a key that only the former keeps leaves.
- The mounts are the plan's, with `nodiscard`, and the start partitions of the disks in use alone.
- The SSH identity is read before the yes: without it `monad-ssh` stops `nixos-install`. Make one first.

## After the yes

- A power cut leaves the new password or the old one: `draft.md`.
- `nixos-install` writes the version in the older slot of each disk in use. The read back finds the slot by its `toplevel`,
  as the older one, signed too, would pass for it, and reads it alone: `turn` is not signed, and a damaged older slot is no fault.
- Then, only when a key leaves, `monad-boot retire` and `nix-env --delete-generations old`
  (`claude_docs/code/modules/boot/retire.md`). Else the menu still goes back.
- When a key leaves and a disk is out (`away.go`: each one not in use, but one that reads as a spare), the stick of the key
  gets a new one (ADR 0156): that disk, started alone, then asks for the passphrase. How: `stick.md`.
- A stop there says that the server starts, with either version (until the retirement the slot that started last is
  whole), that the password may be new, and a key that leaves still enter.
- The identity stays; the last screen shows it.

## Never after an intruder

- It keeps what `root` left there: the steps `open`, then `install`.
- The factory keys too: `root` could add one `Former` misses.

## Tests

- `repair_test.go`: the order, either disk out, a version, a key or a root missing, which version, each refusal, a fault, a Ctrl+C.
  `away_test.go`: which disk is out.
- `installer-repair` (`claude_docs/code/installer/vm-test.md`): a server of two disks loses one, and a key of its person
  changes, after an update given up, put there by hand. The screen says that it alone leaves, no device. Then four starts: the disk that was away,
  alone, only once the passphrase is typed; the repaired one alone; both; the first alone again. The last three run
  the new version, with that `key.pub`, and the new SSH key alone enters.

## Open points

- The version taken may be the one that fails: no disk notes which started.
- A cut before a switch says that it wrote: a disk may start the new version, a repair takes the one before, until that start
  (`--align`).
- A disk that is out, with no root: `--delete-generations` frees what it holds, and it may come back `foreign`
  (`compare` of `mirror.sh`), not in line as the screen says.
- A spare disk here loses the older versions at the next start, by `--align`: its start partition is not mounted.
- A disk that dies is not named.
- A full store stops `nixos-install`; nothing frees it.
- The sync of the password is not tested.
