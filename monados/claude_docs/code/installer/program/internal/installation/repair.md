<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How the installer repairs a server

`repair.go`, for `installer repair <host>`: a PC lost with its SSH key, a password forgotten, a start that fails. It writes a
new version of monadOS on the disks in use, as a switch does, and formats nothing.

## Before the yes

- It looks at the disks over the layers and opens the chosen ones, as `enroll` does: `opened.md`. The recovery passphrase is
  asked on the screen, as `open` does.
- The host files are those of the ISO, else those of the disks, and the screen says which. The person's are the ISO's alone: a
  key from the disks may be the lost one.
- It asks no question of the interview, and keeps `facter.json`. Each disk in use must have in `host.nix` the number that its
  partitions say (`system-<n>`): the start finds its disks by that order.
- The keys that enter now come from the plan (`enter`). Those that entered are read in each version of the profile and of the
  roots of the boot, by `bash` of that version in a `chroot`: its links are absolute. One that does not read counts as a
  version that may let in a key now out.
- Both are shown by fingerprint, as `ssh-keygen` prints it on the owner's PC.
- The mounts are the host's (`mounts` of the plan), with `nodiscard`, and the start partitions of the disks in use alone.

## After the yes

- The password goes beside the old one, synced, then takes its name: a power cut leaves one or the other.
- `nixos-install` writes the version in the older slot of each disk in use. The read back finds the slot by its `toplevel`: the
  other one holds an older version, signed as well, and would pass for the new one. It reads that slot alone: `turn` is not
  signed, and a damaged older slot is no fault of the new version.
- Only then, and only when a key leaves, `monad-boot retire` and `nix-env --delete-generations old`
  (`claude_docs/code/modules/boot/retire.md`). With no key out, the menu can still go back.
- What stops there says that the server starts, with the version from before or the new one: each step before the retirement
  leaves the slot of the version that started last whole.
- The identity of the server stays; the last screen shows it, for a new PC.

## Tests

- `repair_test.go`: the order, a version that does not read, each refusal before the yes, a fault at each step.

## Open points

- A spare disk that is here loses the older versions at the next start, by `--align`: its start partition is not mounted.
- A disk that dies during the repair is not named: the cause says the program that failed.
- With a full store `nixos-install` stops for lack of room, and nothing frees it.
- The sync of the password is not tested.
- The server's own copy of its host files (`/persist/monad`) stays as it was: nothing on a server reads it.
- A new blank disk joins later, from the server that runs: `monad-disks replace`.
