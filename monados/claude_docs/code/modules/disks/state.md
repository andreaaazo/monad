<!--
SPDX-FileCopyrightText: 2027 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What md says of a disk in its array

Each answer on whether a disk is in its array reads `state` of `/sys/block/<array>/md/dev-<leg>/`, by `broken` of
`internal/sets/health.go`. The installer reads it by `isOut` of `internal/installation/causes.go`.

| `state` | What it is |
| --- | --- |
| empty, or no file | not in the array |
| `faulty`, alone or with `blocked`, `write_mostly` | out: md left it |
| `faulty` with `in_sync` or `spare` | sound: md is writing on it the bad blocks that it knows (`md.c`, `state_show`, 6.18) |
| `in_sync`, `spare` | sound |

- The third lasts from a few ms to half a second, as a disk comes back beside one with a bad block: in a VM, 5 to 571 of 7,000 to 20,000
  looks in the seconds after `--add-spare`, in each of nine returns. Taken for a disk that is out, it left the fast data closed, in silence.
- A disk that is out has neither word: md clears `in_sync` before it writes `faulty`, and `spare` is for one that is not faulty.
- `boot` asks for `in_sync`, or for a spare beside whole disks (`mirror.sh`, `holds_store`): right in each case.

## Tests

- `opening_test.go`: each form, and whether the fast data open or the journal says why not. `causes_test.go`: which the installer names.
