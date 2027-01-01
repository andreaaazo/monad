<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0259. The disks of a server are said once

- Status: Accepted
- Date: 2027-01-01
- Area: `modules/disks`, `installer/program`
- Decided by: the session `manager-monados`, by delegation of the user

## Context

- `host.nix` of a server said the same twice: `alone` was the length of `disks`, and `partner` and `partnerSize` were always
  both set or both null. This ADR wins on `alone` in the table of 0130.
- A disk named `nvme-…` with the type `hdd` passed: its trim, its queues and the order of its reads followed a wrong kind.
- No real server exists: these data change for free today.
- The analysis: `claude_docs/reports/plans/2027-01-01-the-options-of-the-two-servers.md`.

## Drivers

1. One source for each fact (principle 9), none asked that the PC reads (principle 19).
2. Fail loud (principle 11): who wrote the old form reads what to do.
3. Reversible (principle 17): what a server has on its disks stays.

## Options

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo | two facts said twice | three refusals | yes |
| **`alone` read from `disks`; `partner` holds its `size`; the name of a disk checks its type** | once | the refusal says what to delete or to write | the same scripts format the disks |
| The same, with the old keys still read | once | nothing to do | yes, by code for no host |
| `type` read from the name too | once more | `ata-…` tells no kind, and still asks | yes |

## Decision

- Chosen: the second. `partner` is `null` or `{ device; size; }`. A `type` other than `nvme` under a name `nvme-…` is refused, on
  a workstation too. The installer refuses each key of the disks that it does not know, where it let them by.
- Why it wins: 1, and 2 by three sentences in the type. It loses nothing on 3: in `layout.json` only the size moves.
- Details: `claude_docs/code/modules/disks/server.md`.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| Status quo | 1 | a server were alone in a way that its disks do not show |
| The old keys still read | essential (principle 10) | a real server held them |
| `type` from the name | 2: two ways to say a kind | every name told its kind |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A disk left out of a list of two stopped the evaluation, and now makes a server of one | a switch to a version that lacks a disk in use writes nothing, and names it (ADR 0142); `nh os test` may run one for ten minutes | `update-running`, its version `fewer` |
| The owner no longer writes that one disk alone loses everything | the installer says it before the erase | `TestWordsSayWhatIsKeptAndWhatIsLost` |
| The old path of `partner` is read as a file to import | the type of the whole refuses it first | `testSaysHowToWriteAPartner` |
| Nix and the installer drift apart | both read `testdata/shapes.txt` | `test-installer-shapes` |

## Confirmation

- `testSaysToDeleteTheAnswerThatTheListOfTheDisksGives`, `testSaysToDeleteTheSizeOfACopyOutOfItsPartner`,
  `testReadsTheKindOfAnNvmeInItsName`, `TestCompleteStopsAtDisksItCannotRead`.

## Critique

- "Deleting one disk of two now builds with no refusal": accepted, the first risk.

## Consequences

- From the first real server on, another shape of these data asks a migration.
