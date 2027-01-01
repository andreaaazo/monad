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
  happened before a restart. A slice, not part of `persistence/`: a workstation leaves it off.
- A workstation keeps its journal on the disk too (the user decided, 2026-12-31): `Storage` is
  `persistent` by default, up to 4 GiB and with no limit of days (`journald.conf.5`, systemd 262.2).
  Its test is red on any setting of ours. Rejected: in memory, where a PC that hangs leaves no trace.
- It asserts `monad.persistence`, which already keeps `/var/log`: without it a journal called
  persistent would go at each restart.
- 1 GiB and 90 days, the first that is reached. Hundreds of addresses that open connections to SSH fill it in about an hour,
  864 bytes an entry (measured), and push out the lines of an intrusion. Kept: a limit of lines on sshd would drop who entered too.
- journald deletes whole closed files, 90 days after their first line, also when nobody writes
  (`journald.c`, its main loop). A file closes at its first write after 7 days, so a line lives
  83 days at least, unless the size comes first.
- One file for everybody (`SplitMode=none`): by default each person has their own, which closes
  only when that person writes again, so the lines of who enters twice a year outlive the 90
  days. The person of the machine still reads it all: they are in `wheel`.
- Each login is there, also one with no terminal, which `Last login` does not show (`login/last.md`):
  `journalctl --identifier=sshd-session --grep=Accepted`.
