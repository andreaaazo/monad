<!--
SPDX-FileCopyrightText: 2027 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The last login of a server

What sshd says as its person enters, after what `claude_docs/code/modules/login.md` orders: `Last login: <when> from
<address>`. `modules/users/last-login.nix` keeps it true.

## How it works

- sshd keeps one record for each account, the last, in `/var/log/lastlog`, which every role keeps. It writes there only
  when the file exists (`loginrec.c`, `lastlog_openseek`, 10.6p2): systemd makes it at each start (`var.conf`).
- NixOS turns on a record of its own at the console, `pam_lastlog2`. Its `lastlog2-import` took that file away at each
  start, as its database is on `/`, which starts empty: so sshd said nothing, at no login (trial).
- `last-login.nix` turns that record off on every role: none keeps it, and it is `silent`. `mkForce`, since nixpkgs sets
  a plain `true` (`programs/shadow.nix`).
- The console of a server says no last login (trial): `login`, of shadow, leaves that to PAM.

## What it does not show

- Who asks for no terminal, as `ssh HOST COMMAND`, `scp` or `sftp`: sshd records a login as it gives the terminal
  (`monitor.c`, `mm_answer_pty`). So the line is no proof that nobody else entered.
- Anything, while the home of the person holds a `.hushlogin` (`session.c`, `check_quietlogin`), which goes with the
  home at the next start.
- Only one login back.
- The journal has them all, for its 90 days (`claude_docs/code/modules/journal.md`).

## Tests

- nix-unit: the record off, and no `lastlog2-import`, on each role.
- `ssh`, `test:slice`: a login, a restart, one with no terminal, a login that names the first, and the next that names
  that one.
