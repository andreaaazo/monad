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

## Open points

- The stick pulled while `closeFrom` (`internal/installation/installed.go`) closes the disks goes unnamed: it never asks
  `lacksMedium`.
- The shell runs from the stick too: if it dies, `getty@` starts again and may clear the words (inferred, never seen).
  `systemd.services."getty@".serviceConfig.TTYVTDisallocate = false`, in `iso/session.nix`, would keep them. Not built:
  a passphrase typed when the program is killed would stay on the screen until power off, not until logout, and the
  first screen would come under the messages of the start (read, not tried). A real case, or a trial where the shell
  dies, reopens it.
