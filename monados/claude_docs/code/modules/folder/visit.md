<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How a device enters a server

A PC asks each server every ten minutes, and nobody reads what a login says. So `monad-folder` enters by a PAM service of its own,
`PAMServiceName` in its `Match` (`sshd_config.5`, OpenSSH 10.6p2): a session of logind of the class `background-light`, with no systemd of
the account and no greeting. The key, the chroot and SFTP alone are of sshd, and stay (`carry.md`). The person enters by the service
`sshd`, as before.

## What sshd asks of PAM after a right key

| It asks | Who answers | Why |
| --- | --- | --- |
| is the account good | `pam_unix` | an account that expired is refused before the login is granted (`auth2.c`) |
| its credentials | `pam_deny` | there is none, and a key goes on without (`do_pam_setcred`); with no rule, `other` writes a warning each time |
| a session | `pam_unix` | a line in the journal as it comes and one as it goes |
| | `pam_loginuid` | who came, kept by the kernel; NixOS sets it with each session |
| | `pam_systemd` | a group of its own, below; the class is an argument, and nothing that a client sends changes it (trial) |

They are the rules of NixOS for every service, but for `pam_env`, variables for programs that SFTP does not start, and a password. So what
a later NixOS adds to all comes here too. The greetings are in `login` and `sshd` alone (`claude_docs/code/modules/login.md`).

- A name with no file falls to `other`, which denies: every device is shut out, and nobody let in (trial). The code writes the name once.
- `/run/nologin` stops nobody, as before: NixOS has no rule for it, and sshd leaves it to PAM (`session.c`).

## Why it keeps a session

| Form | Processor | Processes | A flood by one key |
| --- | --- | --- | --- |
| the whole login of before | 421 ms | 54 | the owner enters |
| no session | 45 ms | 8 | fills `TasksMax` of `sshd.service`: the owner stays out, a restart of `sshd` too |
| **`background-light`** | 120 ms | 13 | the owner enters |

The median of 30 visits in turns, in one machine with the greeting of `health` alone, on a loaded PC: orders of magnitude. The flood: seven
connections of ten sessions, `sshd.service` held at 30 tasks (trial).

In CI, a server at home with all its greetings, before and after on one runner (EPYC 9V74, run 53150602790, one pair): four visits, each
followed for 45 seconds to its last trace, less an idle server:

| A visit | Before | After |
| --- | --- | --- |
| processor of the programs | 775 ms | 108 ms |
| processor of the whole server | 989 ms | 160 ms |
| processes | 92 | 10 to 14 |
| its time, visits half a second apart | 883 ms | 162 ms |

- A visit lives in `user-<uid>.slice/session-<n>.scope`, apart from the `sshd` that lets the owner in. Killed for memory, it leaves `sshd` as it
  is (trial).
- This needs logind: `pam_systemd` is `optional`, so with logind down, or past its `SessionsMax` of 8192, a visit enters all the same and stays
  in the group of `sshd`; while logind is slow it waits there, two minutes at most. So did the whole login (`pam_systemd.c`; read, not tried).
- By itself sshd calls each login a terminal (`PAM_TTY_KLUDGE`), so the class was `user`, with a systemd, even for an account of the system
  (`pam_systemd.c`, systemd 262.2).
- What is left to pay is `/run/user/<uid>`, made and taken away each time (`logind-user.c`).

## When it ends

- A switch restarts `sshd` and lets each open visit, and the person, go on (`KillMode=process`; trial).
- A PC that vanishes leaves its visit until TCP gives up, two hours when nothing moves (`TCPKeepAlive`), or the server stops, which ends its
  group.
- `KillUserProcesses` does not matter: SFTP starts no program that could stay.

## Open points

- NixOS puts no limit on the slice of the account (`TasksMax=infinity`), nor did it before: the owner was seen to enter beside seventy sessions,
  not beside a flood that fills the memory.
