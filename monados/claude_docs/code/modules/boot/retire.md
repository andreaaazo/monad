<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The versions that must not start again

`mirror.sh --retire`, and the step `retire` of `seal.sh`: after a key was lost, every version from before still lets it in.
The last version written becomes the only one that starts.

## How it works

- First it looks: each disk here whose md holds the store whole must hold the last version, or nothing changes. A disk that
  md still fills is passed over, as at a switch.
- Then, in this order: the floor, the serial of that version, synced; the turn of each disk; the slots and the trial below
  the floor, their signature first. A partition with no whole slot from the floor on keeps what it has, and the run fails.
- `--align` does the same at each start, once the disk is in line. So a power cut in the middle, and a disk that was out,
  end at the next start with that disk in the mirror.
- The old systems stay in the store while a disk that is out holds them (`<n>-<slot>`): without them `compare` would take
  that disk for one that worked alone, and leave it as it is.
- The floor stays for good: a disk may come back after a year. It is the file `monad-boot-floor`, beside the folder of the
  roots: in it, a mirror from before this step would stop at each switch (trial). Nix reads a plain file there by its name,
  which is no path of the store (trial, Nix 2.34.3).
- The turn becomes the time, or one past the highest here: a disk that is out and ran last would win the first start.

## What it does not do

- A disk that is out still starts alone, with what it holds, when the key on the stick opens it.
- The generations of the profile stay: who retires removes them, or `nh os rollback` brings the lost key back.

## Tests

- `test-seal`: both disks here, one out and then back, back after one more version, with a trial of its own; a cut after the
  floor; a turn past the clock; and each refusal, with nothing changed: a disk that lacks the version, one that holds it
  damaged, no version, no disk.
