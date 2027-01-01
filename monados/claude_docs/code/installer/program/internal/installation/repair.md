<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How the installer repairs a server

`repair.go`, for `installer repair <host>`: a PC lost with its SSH key, a password forgotten, a start that fails. It writes a
new version on the disks in use, as a switch does, and formats nothing. `cloud mend` shares its steps: `mend.md`.

## Before the yes

- It looks at the disks over the layers and opens the chosen ones, as `enroll` does (`opened.md`), by the recovery passphrase.
- The host files are those of the ISO, else those of the last version on the disks (`etc/monad`, its secrets too): the screen
  says which. The person is the ISO's alone: a key from the disks may be the lost one.
- `key.pub` is made from the private key of the server alone (`age-keygen -y`): the ISO may hold an older one. With none that
  reads (exit 1), the screen says so and the version names none: else `monad-secrets-key` would refuse it in `nixos-install`,
  after the yes.
- It asks no question of the interview, and keeps `facter.json`. Each disk in use must have in `host.nix` the number that its
  partitions say (`system-<n>`): the start finds its disks by that order.
- The keys that enter now come from the plan: `enter`, the person's, and `signers`, the devices of the folder, which enter
  `monad-folder` alone. Those that entered are read in each version of the profile and of the boot's roots, by its own
  `bash` in a `chroot`: its links are absolute. An unread one may let in a key now out.
- A line with `restrict` is of `monad-folder`, any other of the person: a key that only the former keeps leaves. The screen shows
  fingerprints.
- The mounts are the plan's, with `nodiscard`, and the start partitions of the disks in use alone.

## After the yes

- The password goes beside the old one, synced, then takes its name: a power cut leaves one or the other.
- `nixos-install` writes the version in the older slot of each disk in use. The read back finds the slot by its `toplevel`: the
  other one holds an older version, signed as well, and would pass for the new one. It reads that slot alone: `turn` is not
  signed, and damage in an older slot is not its fault.
- Only then, and only when a key leaves, `monad-boot retire` and `nix-env --delete-generations old`
  (`claude_docs/code/modules/boot/retire.md`). With no key out, the menu can still go back.
- When a key leaves and a disk is out (`away.go`: each one not in use, but one that reads as a spare), the stick of the key
  gets a new one (`rekey.go`, ADR 0156): that disk, started alone, then asks for the passphrase. Add, write, read back, then
  drop every other key: with the stick pulled out `dd` stops (`nocreat`), where it would write memory
  (trial); a cut leaves what is on the stick and the passphrase, and the next run writes it again. With
  no stick, the screen says what that disk still does.
- What stops there says that the server starts, with the version from before or the new one: each step before the retirement
  leaves the slot that started last whole.
- The identity of the server stays, shown last for a new PC.

## Never after an intruder

- It keeps what `root` left there: the steps `open`, then `install`.
- The factory keys too: `root` could add one `Former` misses.

## Tests

- `repair_test.go`: the order, either disk out, a version or a key that does not read, each refusal, a fault at each step.
  `away_test.go`: which disk is out. `rekey_test.go`: the stick pulled out, a cut at each write of the keys.
- `installer-repair` (`claude_docs/code/installer/vm-test.md`): a server of two disks loses one, and a key of its person
  changes: the screen says that it alone leaves, no device. Then four starts: the disk that was away,
  alone, only once the passphrase is typed; the repaired one; both; the one that was away again. In the last three the new version runs with that `key.pub`, the new SSH key enters
  and the old one is refused.
- A server asks for its passphrase on its screen only (trial). A start with a disk away takes 80 to 120 s.

## Open points

- A spare disk that is here loses the older versions at the next start, by `--align`: its start partition is not mounted.
- A disk that dies during the repair is not named: the cause names the program.
- With a full store `nixos-install` stops for lack of room, and nothing frees it.
- The sync of the password is not tested.
- A blank disk joins later: `monad-disks replace`.
