<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Incident installer-server red once, a greeting unheard, 2026-12-31

- Skill: /sre-indaga
- Commit: `206d826`, red, the merge of pull request #523 into `111797c9`; read and cured on `b5c9ce1d`.
- Severity: SEV 3: one job of one pull request, green at its second run.

## Summary

- `installer-server` found no `disks:` line at a login: the test typed `exit` before the server spoke, and the terminal
  echoed those letters in front of the line.
- The server has a fault beside it: a greeting whose own program dies says nothing. Both are cured.

## Root cause

1. `found [], not ['disks: whole']`: the test looks for `disks:` at the start of a line (its log).
2. `ssh -tt` sends the `exit` already in its input as the session opens, while the server still writes the greeting
   (verified, `do_exec_pty`, OpenSSH 10.6p2).
3. The kernel writes the echo that waits before each write of a program (verified, `n_tty_write`, Linux 6.18.71):
   `exdisks: whole`, then `it`.
4. The command of the test, 11452 times on the pinned sshd, PAM, Bash and greeting: 48 `found []`, each with its words
   there, none silent (reproduced; kernel 7.3.11 of the PC, a stand-in for `monad-disks`).

- For the red run it is inferred: its log does not say what the test heard.
- Trigger: the timing of one runner. Cause: the test types to a server that has not asked.
- It came back: `cc991aae` (2026-12-29) taught the same reader an echo on its own line, not one inside a line.
- Refuted: words lost as the session closes (none in 11452); units not ready, or the record of #521: the greeting then
  says `not known`, never nothing.
- An owner would have read `disks: whole`, at worst after letters typed too early.
- Silent for real: killed, unreadable or missing, it said nothing, 9 times of 9: `quiet` of `pam_exec` hid it. One that
  does not end held the login. The greeting of #513 and `monad-boot stays` too.
- The skill: `/implementa`, a row in "Escapes". The checklist has the line since 2026-12-23, so I proposed the next rung,
  action 3: yes, by the manager session, on the user's delegation.

## Fix

Drivers, by weight: 1, a dead greeting is told, with a command; 2, the test is red only for the server; 3, a wrong line
is still seen; 4, nothing new to keep.

The test:

| Option | 2 | 3 | 4 | Loses on |
| --- | --- | --- | --- | --- |
| **A type once the prompt is there** | 0 red in 3250 (reproduced) | yes | one function, two readers | chosen |
| B look for `disks:` anywhere | letters behind stay: 1 in 5939 | no | nothing | 3 |
| C `tests/typed.exp`, which waits already | yes (not tried) | yes | `expect` where each test enters | 4 |
| D as it is | 48 in 11452 | yes | nothing | 2 |

The server:

| Option | 1 | 4 | Loses on |
| --- | --- | --- | --- |
| **E a rule of `pam_echo` after each, skipped when it ends well** | yes (reproduced) | three rules | chosen |
| F leave out `quiet` | a store path and a signal, no command | nothing | 1 |
| G a script around each greeting | dies as what it wraps | a script | 1 |
| H as it is | no | nothing | 1 |

- A loses on 4, by a function; C, the runner-up, wins if a reader must type more than `exit`.
- E loses on 4, by a rule each. nixpkgs jumps a rule the same way (`fscrypt-skip-systemd`); `pam_exec` has no option for
  a text of its own (verified).
- `timeout` ends a greeting past its worst: 8 seconds, 3 for `monad-boot`, which had no limit.
- Door: two-way. Replayed on the red run, the letters come after the greeting: green.

Risks: a program stuck on a mute disk holds the login, as before (open point of `claude_docs/code/modules/login.md`).
`script` with `login -f` types early too: 0 red in 1236, left.

Actions, one commit:

1. `at_login` of `tests/typed.py`, for `installer-server` and the boot tests; a red says all it heard.
2. The line of a dead greeting, for `monad-boot`, the disks and the health.
3. `scripts/test/test_slice.py` refuses `-tt` in a test of a machine.

## Regression test

- `test_typed.py`: a server that speaks late reads no letter before. Red without the wait.
- `test-greetings`: the rules of `r2d2` on the real PAM, each greeting well, killed, unreadable, past its time. Red with
  each part undone.
- `test_slice.py`: red on both old files.

## Independent critique

PENDING

## Sources

- The log of the red job, `164225708883`, whole.
- Read on 2026-12-31: OpenSSH 10.6p2, `session.c`, `channels.c`; Linux-PAM 1.7.4, `pam_exec.c`, `pam_echo.c`,
  `pam_dispatch.c`; `pam.nix` of the pinned nixpkgs; Linux 6.18.71, `n_tty.c`, from git.kernel.org by `curl`.
- Not verified: the trial on Linux 6.18.71; the virtual machines, which only CI runs.
