<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The versions that must not start again

`mirror.sh --retire`, and the step `retire` of `seal.sh`: after a key was lost, every version from before still lets it in.
The last version written becomes the only one that starts.

## How it works

- `monad-boot retire` keeps only the version that runs. It refuses (65) while an update is open, with its
  next command (`trial.md`), and after one that did not stay once restarted: the last version written is then the one
  from before. To give that update up, `confirm` of the one that runs comes first.
- It refuses too while a version older than the last one written runs: that one may be the only one that works; and after a
  write that did not end (`next.md`).
- Where no start runs, as in the chroot of the installer, `/run/booted-system` is missing and nothing is asked.
- Then `mirror.sh` looks for the disks that hold the last version whole, each file read: with none, nothing changes.
- Any other disk is left out, as at a switch: not mounted, not whole for md, or without that version whole, as one that
  takes no writes. It is named, with why, what takes the older versions from it, and what to do when it is lost for good. A
  refusal for one of them would let the lost key in from all. The run still ends with 0, or a repair of the installer with
  a disk out would stop before its end.
- Then, in this order: the floor, the serial of that version, synced; the turn of each disk; the slots and the trial below
  the floor, their signature first. A disk that fails there is left out too, the others go on, and the run fails (70).
- `--align` does the same at each start, once the disk is in line. So a power cut in the middle, and a disk that was out,
  end at the next start with that disk in the mirror.
- The old systems stay in the store while a disk that is out holds them (`<n>-<slot>`): without them `compare` would take
  that disk for one that worked alone, and leave it as it is.
- The floor stays for good: a disk may come back after a year. It is the file `monad-boot-floor`, beside the folder of the
  roots: in it, a mirror from before this step would stop at each switch (trial). Nix reads a plain file there by its name,
  which is no path of the store (trial, Nix 2.34.3).
- The turn becomes the time, or one past the highest here: a disk that is out and ran last would win the first start.
- Last it names the disks that start only that version, each once its partition and the store are synced. It knows only
  the partitions that the version declares, and cannot name a disk that `without` dropped or that `monad-disks replace` put
  out: so it warns of any other one. `mirror.sh` says it, as `monad-boot` ends where it begins (`exec`).
- `--align` says nothing, and does not sync the removal of a slot's folder: a cut may bring it back until the next start,
  and GRUB does not list it, as its signature is gone.

## What it does not do

- It does not know of an update whose first yes came late: the server went back, and nothing records it.
- A disk that is out still starts alone, with what it holds, when the key on the stick opens it. Back beside the others,
  GRUB falls to its older version when no copy of the last one loads, until `--align` ends.
- The generations of the profile stay: who retires removes them, or `nh os rollback` brings the lost key back.

## Tests

- `go test`: each state of an update, one that did not stay, an older version started, the chroot, a
  record that does not read, a write that fails.
- `test-seal`: what it says, once all it deleted is synced; both disks here, one out and then back, back after one more
  version, with a trial of its own; one that md fills; a cut after the floor; a turn past the clock; a disk that takes
  no writes, or holds the version damaged, then mended; one that fails before its first write, or at each last sync, then
  again; and each refusal, with nothing changed: the version damaged on each disk, no version, no disk.
