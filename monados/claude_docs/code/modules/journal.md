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
| `logins.nix` | no other record of who enters |
| `tests.nix` | its unit tests |

## How it works

- `modules/journal/`: turned on by the server roles: who enters a server reads there what
  happened before a restart. A slice, not part of `persistence/`: a workstation leaves it off.
- A workstation keeps its journal on the disk too (the user decided, 2026-12-31): `Storage` is
  `persistent` by default, up to 4 GiB and with no limit of days (`journald.conf.5`, systemd 262.2).
  Its test is red on any setting of ours. Rejected: in memory, where a PC that hangs leaves no trace.
- It asserts `monad.persistence`, which already keeps `/var/log`: without it a journal called
  persistent would go at each restart.
- 1 GiB and 90 days, the first that is reached.
- journald deletes whole closed files, 90 days after their first line, also when nobody writes
  (`journald.c`, its main loop). A file closes at its first write after 7 days, so a line lives
  83 days at least, unless the size comes first.
- One file for everybody (`SplitMode=none`): by default each person has their own, which closes
  only when that person writes again, so the lines of who enters twice a year outlive the 90
  days. The person of the machine still reads it all: they are in `wheel`.

## Who entered, and who was refused

- The journal alone says it, for its 90 days. systemd's `var.conf` would also make `/var/log/wtmp` and `/var/log/btmp`,
  kept with no end.
- With no file nobody writes them: not sshd (`loginrec.c`, 10.6p2), nor systemd, which adds each start to `wtmp` and takes
  a missing file as turned off (`utmp-wtmp.c`, 262.2). Lost: what `last` and `lastb` say. Nothing else reads them: `who`
  and `uptime` read `/run/utmp`, logind and the greeting neither.
- Workaround (principle 8): two `L?` lines take the paths before `var.conf` does, since of two files that name one path
  the first by name wins (`tmpfiles.d(5)`). They would link to a copy in `/usr/share/factory`, which NixOS does not have,
  so they make nothing. At each start systemd notes two `Duplicate line` in the journal.
- The native way, `environment.etc."tmpfiles.d/var.conf"` in place of systemd's, makes its other lines ours: `/var/log`,
  `/var/lib`, `/var/spool` and the file of the last login, to follow at each update.
- The VM test of `ssh` is red when either file is there after a login, a refused one and a restart.
- `/var/log/lastlog` stays: one line for each account (`claude_docs/code/modules/login.md`).

| Rejected | Why not |
| --- | --- |
| `r!` on both, empty at each start | a server in the cloud may run for months |
| `/var/log/journal` kept, not `/var/log` | the same between two starts, and the last login is lost |
| logrotate | one more program and its timer |
