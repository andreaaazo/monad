<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# A write of a server that was cut

What `mirror.sh` leaves when a power cut, a kill or a fault stops it, and who ends it. Its records: `server.md`.

## The order of a switch

1. `newest-<serial>` of the version for good, synced: it keeps it in the store through any cut from here. A trial has no record: until 3, or
   `--align`, one that a cut left may start with no root.
2. The partition of each disk, one at a time; then `kept`; then each trial, and `waits`.
3. The roots of each disk that is mounted, also of one left out: a seal that fails at its last sync has signed its slot already.
4. What has no more use goes, the records of the versions before first of all; synced, before it says that it ended.

- `ln --force` cut in the middle leaves its temporary name, `CuXXXXXX`: 4 keeps `<n>-a`, `-b` and `-trial` of a declared disk and the last
  record, and drops any other name.
- A fault from 3 on ends with 70, and says to type the same command again, which ends a write for good and a trial alike.

## What the next start ends

- A cut before the end of 4 leaves two records or more. Once the partition of its disk shows the last version with its serial, `--align`
  links its roots, then drops the older records. `confirm` of the version that runs does it too.
- The roots come first: a record that no slot matches names no version to who repairs the server.
- That is seconds after the mounts, or 90 s with a disk missing, which `--align` waits for. Not sooner, by the roots alone: a version that no
  disk took may be in an older slot of one, and then the record before it is the true one.
- With no disk that holds the last version, nothing is dropped: the unit fails, and asks for a switch.

## Tests

- `test-seal`: a switch cut at its second disk, then the start of each; a version that no disk took, in an older slot; each fault of 3 and
  4; a disk signed and left out; one that does not read. After each run that ended, no root that it removed waits for a sync.

## Open points

- A trial whose last sync fails on every disk has its roots and may start, while the switch says that no disk took it (read, not tried).
