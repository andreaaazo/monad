<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# A write of a server that was cut

What `mirror.sh` leaves when a power cut or a kill stops it, and who ends it. Its records: `server.md`.

## The order of a switch

1. `newest-<serial>` of the version, synced: from here it is the last one written.
2. Each disk, one at a time: its partition; the version in `/run/monad-boot/kept`, at the first; the roots of its slots, synced. So at most
   one disk starts a version that its roots do not name.
3. A trial, the same way: its partition, `waits`, its roots.
4. The records of the versions before, and the roots of no disk, go; synced, before it says that it ended. So a power cut after a
   `confirm` brings nothing back.

- Roots that do not reach the disk stop it there, with 70: it says that the version may already start, and to switch to it again.

## What the next start ends

- A cut before 4 leaves two records or more. `--align` drops all but the last, in the sync of its roots, once the partition of its disk
  shows that version with that serial. `confirm` of the version that runs does it too.
- That is seconds after the mounts, or 90 s with a disk missing, which `--align` waits for.
- Not sooner, by the roots alone: a version that no disk took may be in an older slot of one, and then the record before it is the true one.
- With no disk that holds the last version, nothing is dropped: the unit fails, and asks for a switch.

## Tests

- `test-seal`: a switch cut at its second disk, then the start of each; a trial cut between its disks; a version that no disk took, in an
  older slot; roots that do not reach the disk; no removed root comes back after a run that ended.
- `update-restarted`: a power cut right after the confirmation.
