<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Journal

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema: the switch |
| `limits.nix` | where the journal is, how much and how long it keeps |
| `tests.nix` | its unit tests |

## How it works

- `modules/journal/`: turned on by the server roles: who enters a server reads there what
  happened before a restart. A slice, not part of `persistence/`: `README.md`, "Volatile Logs",
  wants the journal of a workstation in memory, which no slice sets yet
  (`claude_docs/code/modules/persistence.md`, "Open points").
- It asserts `monad.persistence`, which already keeps `/var/log`: without it a journal called
  persistent would go at each restart.
- 1 GiB and 90 days, the first that is reached.
- journald deletes whole closed files, 90 days after their first line, also when nobody writes
  (`journald.c`, its main loop). A file closes at its first write after 7 days, so a line lives
  83 days at least, unless the size comes first.
- One file for everybody (`SplitMode=none`): by default each person has their own, which closes
  only when that person writes again, so the lines of who enters twice a year outlive the 90
  days. The person of the machine still reads it all: they are in `wheel`.
