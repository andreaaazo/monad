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
- Each login is there, also one with no terminal, which `Last login` does not show (`login/last.md`):
  `journalctl --identifier=sshd-session --grep=Accepted`.

## No other record of who enters

- A server makes no `/var/log/wtmp` nor `/var/log/btmp` (decided by the manager session, on the user's
  delegation, 2027-01-01). systemd's `var.conf` makes both, and nothing ends them there; sshd adds each
  unknown name it is asked for to `btmp`.
- With no file nobody writes them: not sshd (`loginrec.c`, 10.6p2), nor systemd, which takes a missing
  `wtmp` as turned off (`utmp-wtmp.c`, 262.2). Lost: what `last` and `lastb` say. Nothing else reads them.
- **A server of an older version keeps the two that it has**, and they go on as before, until its owner types
  `sudo rm /var/log/btmp /var/log/wtmp`: nothing makes them again. A switch that deletes them for good is a
  one-way door (principle 17), so only the user may choose it.
- `L?` is a workaround (principle 8): of two files that name one path the first by name wins
  (`tmpfiles.d(5)`), and it would link to `/usr/share/factory`, which NixOS does not have, so it makes
  nothing and touches nothing. Price: two notices of a `Duplicate line` at each run of tmpfiles, a start, a
  switch that changes its lines and the clean of each day (trial, 262.2).
- `/var/log/lastlog` stays: one line for each account, for sshd's `Last login` (`login/last.md`).
- A workstation keeps both: no sshd writes there, so they grow by its starts and its logins alone, 384 bytes
  each, with no end: nothing turns them (`minimal.nix` of nixpkgs has no logrotate).
- Tests: nix-unit, the line of each on each server. `ssh`, `test:slice`: none after a login, a restart and a
  refused name; one made by hand stays as it is, and once removed is not made again.

| Rejected | Why not |
| --- | --- |
| `environment.etc."tmpfiles.d/var.conf"`, ours | its other lines, `/var/log` and the last login among them, are then ours to follow |
| logrotate | one more program and a timer, for a record that nobody reads |
