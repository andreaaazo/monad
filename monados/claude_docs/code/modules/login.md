<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What a server says to who comes to it

One structure, which five slices write. Whoever adds a message reads this first.

1. **On its own screen, before a login**: who it is and how to reach it, no more: the identity of its
   SSH, its addresses, the number of each network card. Never in the banner of `ssh`, which shows it to
   who has not entered, nor again after the login.
2. **After the login, first the command to type**: `monad-boot stays`, or nothing. A disk may ask for a
   restart, and before that command a restart loses the version.
3. **Then the disks**, only the sets that are not whole, the key stick too, in the words of `monad-disks status`: the halves,
   the clock and what is left to read are said there. While 2 says a command, a restart of theirs is
   "after the command above".
4. **Then the machine**, on both servers: a failed service, a clock too few servers confirm, a disk nearly full, each with a
   command that only reads (`health.md`).
5. **A part with no fault says so in one line**, once it was read: `disks: whole`, `services, clock, space: no fault`.
   An answer that fails, or that takes more than a few seconds, is `not known`, with the command.
6. **Each line has one owner**: a slice writes its part alone, in this order. A new warning on the disks goes into
   `monad-disks status`, one on the machine into `health`.

Why, and what was rejected: ADRs 0150, 0206.

## Files

| File | What it holds |
| --- | --- |
| `modules/ssh/screen.nix` | 1: two files of `/run/issue.d` written while it runs, one of `/etc/issue.d` |
| `modules/disks/login.nix` | 3: the PAM rule of `login` and `sshd`, 20 after `motd`; `monad-boot stays` is 10 after it |
| `modules/disks/greeting.nix`, `greeting-test.nix` | what the rule runs; each of its answers, with programs that lie or hang |
| `modules/health/` | 4: the PAM rule, 30 after `motd`, and what it runs |

## The screen

- agetty prints `*.issue` of both folders at every login prompt, the serial one too, and `\a` is every
  address that other machines can use, printed again when one changes (`agetty.c`). It has no letter
  for the number of a card: a udev rule writes a file for each wired one, once it has its last name
  (`99-local.rules`, after the rename), then `agetty --reload`.
- The identity comes from `ssh-keygen -l`, after sshd starts: with no key sshd does not start, and the
  screen shows none. The `-` of `ExecStartPost` keeps a screen that fails from stopping SSH.
- No Wi-Fi card, bridge or tunnel: a router keeps the address of a wired one.

## The disks at the login

- The greeting runs as root, so that PAM can show it, and asks `monad-disks status` as `nobody`.
- It prints a set that is not whole with all its lines, and nothing of the others. `disks: whole` needs
  no set that is not whole, and the exit 0 of the status; the exit 3 adds that not all was read in 35
  days. Any other pair is `not known`.
- It asks each program for two seconds, then stops it, and leaves after three one that does not stop, as
  one stuck on a mute disk (state `D`): its pipe is not that of `pam_exec`, which waits for whoever
  holds it. So it holds a login six seconds at worst, and a stuck `monad-boot` hides no dead disk.
- `monad-boot stays` ends 65 while a command is left to type. A restart asked by a disk then waits for
  it, or is that same one when the command is a restart. 0, 64 and 127 leave the restart as it is; any
  other code asks to look at `monad-boot status` first.
- The status asks for a restart for the halves and a leg not open (`disks/names.md`). The test reads its
  texts, and is red for one that asks in other words than the greeting completes.
- `ssh HOST COMMAND` and `scp` show none of it: sshd prints it for a login alone (`installer-server`).

## Open points

- sshd also prints `Last login`, by itself: the last one with a terminal alone (`monitor.c`, `mm_answer_pty`,
  10.6p2; read, not tried), so one that asked for none stays unseen.
- A disk that hangs for real is not tried: the test hangs the program.
- While a set is not whole, a whole one read too long ago is not named.
- A USB network card that is out stays on the screen until a restart.
- A person who changes to root with `sudo --login` reads nothing again.
