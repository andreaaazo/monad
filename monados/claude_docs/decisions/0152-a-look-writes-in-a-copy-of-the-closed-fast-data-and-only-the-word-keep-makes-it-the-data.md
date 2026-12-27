<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0152. A look writes in a copy of the closed fast data, and only the word keep makes it the data

- Status: Accepted, to be confirmed by the user before the first server
- Date: 2026-12-27
- Area: `modules/disks`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- An old disk may hold the last good copy of a file of the fast data. These stay closed until it is back (ADR 0035), and
  its return erases it (ADR 0139): the file must be put back in between.
- Design: `claude_docs/reports/designs/2026-12-26-the-read-before-a-disk-comes-back.md`, its increment 3.

## Drivers

1. Resilient, principle 1: a power cut at any point leaves the data whole, the old or the new.
2. The owner's data: nothing goes without the owner's word.
3. Simple, principle 10.

## Options

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo: read only | yes | no: the old disk is erased before the file can be put back | yes |
| Writes on the data, and a snapshot to go back to | no: with the metadata full the way back fails, ENOSPC (VM) | no: a cut leaves the data changed | yes |
| **Writes in a snapshot, exchanged with the data by `keep`** | yes: 226 points of a power cut, none bad (VM) | yes | yes |

## Decision

- Chosen: the snapshot `look-fast` beside `@fast`. `keep` is one `renameat2(RENAME_EXCHANGE)`, by `exch`, which btrfs does in
  one transaction; then the old data are deleted.
- `keep` counts only as the answer to the question, after the list of what changed. Any other end leaves the copy:
  `status` says so, and no disk comes back, joins or is replaced until an answer.
- It loses on room: a forgotten copy holds the files removed in it.
- Details: `claude_docs/code/modules/disks/write.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 2 | ADR 0139 | the fast data opened on one disk |
| Writes on the data | 1, 2 | VM, metadata full | btrfs kept room for the way back |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A subvolume inside the data is missing from the copy | refused, by name | `write_test.go`; VM |
| A full disk refuses the `keep` | the data are as before, `drop` works | VM, data full and metadata full |
| A service writes in the data meanwhile | they must be closed, and the LUKS opens once; a `keep` over changed data is refused | `write_test.go`; VM |
| A copy forgotten for months | the first line of the status, with its day and its room | `waiting_test.go` |

## Confirmation

- `disks-closed`: a power cut before the answer, no disk back, then `keep`. `write_test.go`: no `keep` past any step that
  fails.

## Critique

- Two critics, 20 findings, all accepted. The strongest: a `keep` typed before the list answered the question after it,
  with no way back. What was typed is now forgotten first.

## Consequences

- **A one-way door**: a `keep` cannot be undone. The user's own yes comes before the first server.

## Revisit when

- The fast data open with one disk (the exception to ADR 0035, which is the user's).
