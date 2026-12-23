<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0052. The keys are enrolled after the installation by the installer, from the stick

- Status: Accepted
- Date: 2026-12-22
- Area: `installer/program`
- Decided by: user

## Context

A machine installed with Secure Boot off, or whose firmware put its own keys back, needs its
keys enrolled later. The release gave a command of sbctl to type, which skips what the
installer checks: `claude_docs/reports/reviews/2026-12-22-changes-8.md`, findings 1 and 7.
It can leave monadOS's keys alone in the firmware, which ADR 0061 rejects, keeps no backup,
and adds a key twice.

## Drivers

1. Resilient, a design characteristic: what the PC started before still starts.
2. Reversible, principle 17: a backup, and a way back that leaves no key of ours.
3. Tested, principle 4.
4. Essential, principle 10.

## Options

| Option | 1. Resilient | 2. Reversible | 3. Tested | 4. Essential |
| --- | --- | --- | --- | --- |
| Status quo: `sbctl` typed by hand | ours alone on an emptied firmware | no backup; a key twice | no | nothing added |
| `installer enroll <host>`, from the stick | the plan of the install | its backup | Go, `test:iso` | one command |
| Restore the factory keys, then by hand | dbx back to the factory's | KEK 2023 twice | no | nothing added |
| None: install again | safe | the disk erased | yes | less |

## Decision

- Chosen: `installer enroll <host>` opens the disk of an installed machine, then runs the
  same plan, backup and enrollment as `install`.
- A key of this very machine already there is no former monadOS, and is there once at the
  end.
- Why it wins: one code for both, already tested; it loses on Essential, by one command.
- Details: `claude_docs/code/installer.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 to 3 | sbctl 0.18 run in memory, finding 1 | sbctl made these checks |
| The factory keys first | drivers 2, 3 | 832 bytes of dbx lost on the ASUS (ADR 0031) | firmwares restored a current dbx |
| None | the disk erased | the release's own text | firmwares never lost keys |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| it opens another machine's disk | the partition label, then the host in the name of its current system, and its keys | a Go test, `test:iso` |
| the stick needs Secure Boot off | the step already asks for Setup Mode | `test:iso` |

## Confirmation

- `test:iso` fails when the command leaves the firmware unlike an install does.

## Critique

- `claude_docs/reports/reviews/2026-12-22-changes-8.md`: the objection both critics share,
  finding 1, is what this ADR answers.
- `claude_docs/reports/reviews/2026-12-22-changes-7.md`, finding 2: the passphrase is typed
  on the layout of the stick, not of the host. The user decided: the installer says so.

## Consequences

- The release names one command, and no `sbctl enroll-keys`.

## Revisit when

- monadOS enrolls from the running system.
