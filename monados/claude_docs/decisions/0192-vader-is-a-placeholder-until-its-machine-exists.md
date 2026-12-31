<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0192. `vader` is a placeholder until its machine exists

- Status: Accepted
- Date: 2026-12-31
- Area: `hosts`, `people`, `installer/program`
- Decided by: user

## Context

- ADR 0079 marks the hosts with invented data, and says of `vader`: "`vader` has none: it is
  the workstation the user will install". This one wins on that line; the rest of 0079 holds.
- What changed: 0079 would mark it "if `vader` stayed invented". It did: its disks match no
  real one, its report is of a virtual machine, its key is thrown away. The user calls it a
  placeholder, and its person too: they will write a true one later.

## Drivers

1. Secure (principle 16): an installation erases disks, and cannot be undone.
2. Strict (principle 11): what is invented says so.
3. Essential (principle 10).

## Options

| Option | Secure | Strict | Essential |
| --- | --- | --- | --- |
| Status quo, no mark | for a disk the machine lacks, another is offered, then erased | only the docs say it | yes |
| The mark on the host alone | refused before a question; the person is still offered for another host | half | one line, removed by hand once |
| The mark on the person `vader` too | refused, and offered to no host | yes | two lines and an invented key |

## Decision

- Chosen: the mark on the host and on its person, who takes the invented key of `luke`: a
  test asks for one of each person marked.
- Why it wins: on drivers 1 and 2. It loses on Essential, by what the user removes before the
  first install.
- Details: `claude_docs/code/hosts.md`, `claude_docs/code/people.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 2 | ADR 0079, its "Context" | the data were those of a real machine |
| The mark on the host alone | driver 2 | the user: this person is not theirs yet | the person were the one the owner keeps |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The marks are left on when the machine is real | the installer names the file and the line to remove | `TestNothingStartsForAHostThatCannotBeInstalled` |
| The key of the person goes without the mark, or the mark without the key | a test names them | `testMarksEachPersonWhoseKeyIsInvented` |
| The marks change the system CI tests | only assertions, the installer and `cloud reach` read them; a workstation reads no `sshKeys` | the toplevel of `vader` is the same derivation with and without them (trial) |

## Confirmation

- None for the host: no test can tell invented data from real ones. For the person,
  `testMarksEachPersonWhoseKeyIsInvented`.

## Critique

- PENDING: the user asked for the change directly, outside the skills, so no critic ran.

## Consequences

- `installer install vader` stops until the data of both are real and the two lines are gone.

## Revisit when

- The workstation exists.
