<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0161. The steps after the first login write back only what the archives leave out

- Status: Superseded by 0196
- Date: 2026-12-27
- Area: `installer/program`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- ADR 0159 has the person write back "what is missing" on the installed machine, by
  `git ls-files --deleted -z | git checkout-index -z --stdin`. This one wins on that line.
- Its command also brings back a file deleted on purpose. A person renamed by `git mv`, as
  `installer/README.md` says, on an ISO built before the commit: the old one is back, `git status`
  says nothing, and a pull request keeps both (reproduced).

## Drivers

1. Fail loud, principle 11: what the owner deleted stays deleted, and is shown.
2. Reversible, principle 17: the steps, run again, erase no work.
3. Essential, principle 10: a person types them.

## Options

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo | the deletion is undone unseen | writes only missing files | the shortest pipe |
| The same, on `':(attr:export-ignore)'` alone | `git status` shows it | the same | one word more |
| `git restore ':(attr:export-ignore)'` | the same | erases an edit not committed there | one command |

Each cell was tried, with Git 2.56.1 and 2.53.0.

## Decision

- Chosen: `git ls-files --deleted -z ':(attr:export-ignore)' | git checkout-index -z --stdin`. Git
  reads the mark that made the archive leave the files out, so the steps undo exactly that.
- It wins on 1, and loses on 3 by a word, accepted.
- A two-way door: a revert undoes it.
- Details: `claude_docs/code/installer.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1 | the renamed person | no ISO came from work not committed |
| `git restore` | 2 | the edit was lost (trial) | nobody ran the steps twice |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A Git that refuses `attr` there | the Git of the machine is the one pinned | the build of the installer runs the steps with it |
| A file lost from the ISO with no mark stays missing | `git status` shows it | the same test |

## Confirmation

- `TestTheStepsOfTheTieMakeTheCopyAWholeClone`: a person deleted on purpose stays deleted, and a
  marked folder comes back whole. Red with the command of ADR 0159.

## Critique

- This decision is the strongest objection of a critic to the first increment of ADR 0159; its
  second one, that no narrower form had been weighed, gave the command. No critic read this text.

## Revisit when

- `git restore` can leave the files that are there.
