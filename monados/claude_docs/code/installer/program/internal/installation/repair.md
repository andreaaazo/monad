<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How the installer repairs a server

`repair.go`, for `installer repair <host>`: a PC lost with its SSH key, a password forgotten, a start that fails. It writes a
new version on the disks in use, and formats nothing. `cloud mend` shares its steps: `mend.md`.

## Before the yes

- It looks at the disks over the layers and opens the chosen ones, as `enroll` does (`opened.md`), by the passphrase.
- The host files are those of the ISO, else those of the last version on the disks (`etc/monad`, its secrets too): the screen
  says which. The person is the ISO's: a key from the disks may be the lost one.
- `key.pub` comes from the private key of the server alone (`age-keygen -y`): the ISO may hold an older one. With none that
  reads, the screen says so and the version names none: else `monad-secrets-key` stops `nixos-install`.
- It asks no interview, and keeps `facter.json`. Each disk in use must have in `host.nix` the number its partitions say (`system-<n>`): the start finds its disks by that order.
- The keys that enter now come from the plan: `enter`, the person's, and `signers`, the devices of the folder, which enter
  `monad-folder` alone. Those that entered are read in each version of the profile and of the boot's roots, by its own
  `bash` in a `chroot`: its links are absolute. Each is shown by its fingerprint.
- A version that does not read, or a disk with no root there (none, or a cut before the names), may let in a key now
  out: both are retired. A stop would leave a server from before those roots unmended.
- A line with `restrict` is of `monad-folder`, any other of the person: a key that only the former keeps leaves.
- The mounts are the plan's, with `nodiscard`, and the start partitions of the disks in use alone.

## After the yes

- The password goes beside the old one, synced, then takes its name: a power cut leaves one or the other.
- `nixos-install` writes the version in the older slot of each disk in use. The read back finds the slot by its `toplevel`,
  as the older one, signed too, would pass for it, and reads it alone: `turn` is not signed, and a damaged older slot is no fault.
- Then, only when a key leaves, `monad-boot retire` and `nix-env --delete-generations old`
  (`claude_docs/code/modules/boot/retire.md`). Else the menu can still go back.
- When a key leaves and a disk is out (`away.go`: each one not in use, but one that reads as a spare), the stick of the key
  gets a new one (`rekey.go`, ADR 0156): that disk, started alone, then asks for the passphrase. Add, write, read back, then
  drop every other key: with the stick out `nocreat` stops `dd`, which would write memory (trial);
  after a cut the passphrase opens, and the next run writes the stick again. With no stick, the screen says what that disk does.
- What stops there says that the server starts, with the older version or the new one: until the retirement the slot that
  started last is whole.
- The identity of the server stays; the last screen shows it.

## Never after an intruder

- It keeps what `root` left there: the steps `open`, then `install`.
- The factory keys too: `root` could add one `Former` misses.

## Tests

- `repair_test.go`: the order, either disk out, a version, a key or a root missing, each refusal, a fault and a Ctrl+C.
  `away_test.go`: which disk is out. `rekey_test.go`: the stick pulled out, a cut at each write.
- `installer-repair` (`claude_docs/code/installer/vm-test.md`): a server of two disks loses one, and a key of its person
  changes: the screen says that it alone leaves, no device. Then four starts: the disk that was away,
  alone, only once the passphrase is typed; the repaired one alone; both; the first alone again. The last three run
  the new version, with that `key.pub`, and the new SSH key alone enters.
- A server asks for its passphrase on its screen alone (trials), and starts in 80 to 120 s with a disk away.

## Open points

- A disk that is out, with no root: `--delete-generations` frees what it holds, and it may come back `foreign`
  (`compare` of `mirror.sh`), not in line as the screen says.
- A spare disk here loses the older versions at the next start, by `--align`: its start partition is not mounted.
- A disk that dies during the repair is not named, only the program.
- With a full store `nixos-install` stops, and nothing frees it.
- The sync of the password is not tested.
- A blank disk joins later: `monad-disks replace`.
