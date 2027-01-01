<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How a device enters a server

A PC asks each server every ten minutes, and nobody reads what a login says. So `monad-folder` enters by a PAM service of its own,
`PAMServiceName` in its `Match` (`sshd_config.5`, OpenSSH 10.6p2), with no session of systemd and no greeting. The key, the chroot and
SFTP alone are of sshd, and stay (`carry.md`). The person enters by the service `sshd`, as before.

## What sshd asks of PAM after a right key

| It asks | Who answers | Why it stays |
| --- | --- | --- |
| is the account good (`pam_acct_mgmt`) | `pam_unix` | an account that expired is refused before the login is granted (`auth2.c`) |
| its credentials (`pam_setcred`) | `pam_deny` | there is none to give, and a key goes on without (`do_pam_setcred`); with no rule, `other` writes a warning each time |
| a session (`pam_open_session`) | `pam_unix` | a line in the journal as it comes and one as it goes; with no rule, `other` refuses and sshd ends the visit (`session.c`) |

They are the rules of NixOS for every service, less two options: what `security.pam.loginLimits`, empty today, or a later NixOS adds to all
comes here too.

A name with no file falls to `other`, which denies: every device is shut out, and nobody let in (`pam_handlers.c`, linux-pam 1.7.4). The code writes the name once.

## What only a person needs

| Left out | What it does |
| --- | --- |
| `pam_systemd` | a session of logind, and a systemd of the account with its D-Bus: sshd gives every login the terminal `ssh`, so its class is `user` even for an account of the system (`pam_systemd.c`, systemd 262.2; trial) |
| the greetings | `claude_docs/code/modules/login.md` |
| `pam_env` | variables for programs: internal-sftp starts none |
| `pam_loginuid` | the mark that auditd reads, off here (`claude_docs/code/roles/server.md`) |

`/run/nologin` stops nobody, as before: NixOS has no rule for it, and sshd leaves it to PAM (`session.c`).

## Where it runs

- In the group of `sshd.service`, no more in one of its own. Its limits are the same (`/proc/PID/limits`, trial), none on memory.
- **Out of memory it stops alone**: `OOMPolicy=continue`. By the default, `stop`, one visit that the kernel kills stops `sshd`, and five in
  ten seconds leave it down, with the owner outside (`service.c`).
- A switch or a stop of `sshd` lets an open visit end, by its `KillMode=process` (NixOS). `KillUserProcesses` is for the sessions of logind
  alone, and nothing outlives a visit, which starts no program.

## Open points

- Not measured: what a visit saves. A flood of visits by a device that went out ends the memory of a server, as before.
