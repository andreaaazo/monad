<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0275. One word of what starts the server says whether an update is open

- Status: Accepted
- Date: 2027-01-01
- Area: `modules/boot`, `modules/disks`
- Decided by: the manager session, on the user's delegation

## Context

- A disk may ask for a restart while an update is open: that restart drops a version which its owner could still keep.
- `monad-disks` judged it by the roots that `boot` writes, typed again in `disks`. Renamed in `boot`, no test was red.
- Design: `claude_docs/reports/designs/2027-01-01-what-disks-and-boot-offer.md`.

## Drivers

1. No restart is named that drops a version which can still be kept.
2. One owner for each fact (principles 1 and 9), and a change of one side red on the PC (4).
3. No new one-way door (principle 17).

## Options

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo: `disks` judges by the roots | while the copy is right | no | none |
| **One word, `left-to-type`, of the program of the same version** | yes | yes | none |
| The same word, of the version that started | yes | yes | the word is published, and an older one answers 64 |
| A file of what waits, in `/run` | yes | yes | one more file that other versions read |

## Decision

- **The rule**: no update is open when no version was ever recorded and the one that runs is the one that started, or when every version
  recorded as the last one is the one that runs, and a slot of a disk that is here holds it. Anything else is open, an older one started
  from the menu too.
- `boot` says it in one word: `nothing`, `restart` or `command`. Root gets what the guard and the mirror know too; another account the
  rule alone: `nothing` too while another version waits, as a restart keeps the one that runs.
- Who asks reads any word but `nothing`, and no word, as open.
- It wins on 1 and 2 over the status quo, on 3 over the last two.
- Details: `claude_docs/code/modules/boot/next.md`, `claude_docs/code/modules/disks/names.md`.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| Status quo | 2 | `boot` never changed its roots |
| The version that started | 3 | an older program read a newer guard's files wrongly |
| A file | 3 | an account without root had to know more |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| `nothing` while an update is open | one function gives word and text | `TestOneWordSaysWhatAnUpdateStillAsks`, each state, as root and not |
| The program is absent, fails or hangs | open, and it says why | `restart_test.go`, `test-disks-greeting` |
| Another version wrote the files that it reads | their names and form are recorded | `tests.nix` of `boot`, `running_test.go` |
| A role hands no program over | no default: the system does not build | `testRefusesAServerThatIsNotToldWhatStartsIt` |

## Confirmation

- The tests above.

## Critique

- Full, two critics: 12 findings, 10 accepted, 2 rejected.
- The strongest: the slot of a dead disk counted, so the word was `nothing`, and a restart started the version before. Only the disks
  that are here count now.

## Consequences

- One more process when a restart is named.
