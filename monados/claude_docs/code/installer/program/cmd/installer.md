<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The command of the installer

`cmd/installer/`: the command line, the paths of the ISO, and what comes before each action. `choose` alone lists the
actions: one that it does not know gets the usage.

- The program runs from the ISO's stick, and Linux reads a page of it at its first touch: once the stick is gone, a page
  not in memory kills it (`SIGBUS`) before it says what to do. So `hold` locks its whole file in memory, 5 MB, before
  the first question of each action.
- It reads the file first: on a page that does not read, `mlock` alone asks for ever (Linux 6.18, `mm/gup.c`; trial).
- Refused, it stops, and nothing goes on without the lock. No limit binds `root`, so what refuses is a stick that does
  not read; memory that runs out kills the program with no words (trial).
- `Mlockall` holds 79 MB, and only `root` can test it. A copy in a tmpfs would leave the test on a program that does not
  ship.
- `main_test.go` holds the lock and each refusal. Only `installer-cut-start` sees the call, since `execute` needs
  `/etc/installer.json`: every page is in memory with the stick out, and each action stops without the right to lock.

## Where a secret may go

`terminal.CheckScreen` (`internal/terminal/`) refuses an output that is no terminal, with 64, before the program reads, asks or
changes anything: a file or a pipe would keep the secret, and clearing the screen cleans none of them. No option turns it off.
It speaks on the output that is a terminal, when one is.

| Command | What it shows | On |
| --- | --- | --- |
| `installer install` | the recovery passphrase of a server; the recovery key of each disk of a workstation, by `systemd-cryptenroll`, which writes its QR code apart | stdout, and stderr for the QR code |
| `cloud install` | the passphrase of the disk, through `ssh -t` | stdout |
| `cloud mend` | the passphrase that the owner types: the terminal of the server gives it back through `ssh -t` (trial) | stdout |

- `installer open` and `repair` ask theirs in sight too, but the screen of the ISO shows it by itself: it goes to no output. They, and
  `enroll`, `prepare`, `look` and `reach`, show none, and write anywhere.
- The limit: who records the terminal itself, as `script` does, keeps the secret all the same, and the check cannot see it.
- It asks the kernel for the settings of a terminal (`TCGETS`): `/dev/null` has none, and a secret there is read by nobody.
- Not in `cloud-server`: its output is the one of `ssh`, which the PC has judged.
- The tests in virtual machines type on a console or on a pseudo-terminal, as a person does; what reads the output through a pipe
  wraps the command in `script` (`refuse_lock`).

## When who reads the output goes

- Ctrl+C in `installer repair | tee log` ends `tee` too, and Go ends a program at a line that nobody reads (SIGPIPE): it left the
  disks open and the agent of the keys running, with no last word. `outliveWhoReadsIt` makes that line an error as any other: the step
  stops, the disks close, and the words go to stderr.
- `cloud` has it not: at a lost line it ends, or it would go on unseen in `ssh -t`.

## Open points

- The stick pulled while `closeFrom` (`internal/installation/installed.go`) closes the disks goes unnamed: it never asks
  `lacksMedium`.
- The shell runs from the stick too: if it dies, `getty@` starts again and may clear the words (inferred, never seen).
  `systemd.services."getty@".serviceConfig.TTYVTDisallocate = false`, in `iso/session.nix`, would keep them. Not built:
  a passphrase typed when the program is killed would stay on the screen until power off, not until logout, and the
  first screen would come under the messages of the start (read, not tried). A real case, or a trial where the shell
  dies, reopens it.
