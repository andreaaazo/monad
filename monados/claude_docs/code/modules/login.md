<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What a server says to who comes to it

One structure, which five slices write.

1. **On its own screen, before a login**: who it is and how to reach it: the identity of its
   SSH, its addresses, the number of each network card. Never in the banner of `ssh`, which shows it to
   who has not entered, nor again after the login.
2. **After the login, first the command to type**: `monad-boot stays`, or nothing. Before it, a restart that a disk
   asks for loses the version.
3. **Then the disks**, only the sets that are not whole, the key stick too, and a disk that gave bad blocks, in the words of
   `monad-disks status`, halves and clock. While 2 says a command, a restart of theirs is
   "after the command above".
4. **Then the machine**, on both servers: a failed service, a clock too few servers confirm, a disk nearly full, in the
   cloud read-only or with errors, each with its command (`health.md`).
5. **A part with no fault says so in one line**, once it was read: `disks: whole`, `services, clock, space: no fault`.
   An answer that fails or takes more than a few seconds, or a greeting that dies, is `not known`, with the command.
6. **Each line has one owner**: a slice writes its part alone, in this order. A new warning on the disks goes into
   `monad-disks status`, any other into `health`.

Why: ADRs 0150, 0206, 0262.

## Files

| File | What it holds |
| --- | --- |
| `modules/ssh/screen.nix` | 1: two files of `/run/issue.d` written while it runs, one of `/etc/issue.d` |
| `modules/boot/{menu,greeting,greeting-test}.nix` | 2: the PAM rules of `login` and `sshd`, 10 after `motd` |
| `modules/disks/login.nix` | 3: the same, 20 after it |
| `modules/disks/greeting.nix`, `greeting-test.nix` | what the rule runs; each of its answers, with programs that lie or hang |
| `modules/health/` | 4: the same, 30 after it |
| `tests/greetings-test.nix` | each killed, unreadable or endless, on the real PAM |

## A greeting that dies

- After each rule of `pam_exec` comes one of `pam_echo`, which it skips only when the greeting ends well
  (`[success=1 default=ignore]`, as in nixpkgs' `pam.nix`): it says `not known` and the command. The
  journal, and the screen for an unreadable one, name `timeout`.
- Every line of `monad-boot` before a command ends with `type:`, `pam_echo`'s too: with none, an update is over.
- `timeout` ends one past what it takes at worst: 8 seconds, 3 for `monad-boot`.
- None shuts anybody out.

## The screen

- agetty prints `*.issue` of both folders at every login prompt, the serial one too; `\a` is every address that others
  can use, printed again when one changes. For the number of a card, a udev rule writes a file for each
  wired one, once it has its last name (`99-local.rules`), then `agetty --reload`.
- The identity comes from `ssh-keygen -l`, after sshd starts: with no key, none. The `-` of `ExecStartPost` keeps a
  screen that fails from stopping SSH.
- Wired cards alone: a router keeps their address.

## The disks at the login

- From `monad-disks status`, asked as `nobody`, it prints a set that is not whole, and the first line of one with a
  remark. `disks: whole` needs neither, and exit 0; exit 3 adds that not all was read in 35 days. Any other pair is
  `not known`.
- It asks each program for two seconds, and leaves after three one that does not stop, as on a mute disk (state `D`):
  its pipe is not that of `pam_exec`, which waits for whoever holds it. Six seconds at worst.
- `monad-boot stays` ends 65 while a command is left to type. A restart asked by a disk then waits for
  it, or is that same one when the command is a restart. 0, 64 and 127 leave the restart as it is; any
  other code asks to look at `monad-boot status` first.
- The status asks for a restart (`disks/names.md`) in words that the test holds to those the greeting completes.
- `ssh HOST COMMAND` and `scp` show none of it (`installer-server`).

## Open points

- `Last login`, of sshd, is the last one with a terminal (`mm_answer_pty`, 10.6p2; read, not tried): one that asked for
  none stays unseen.
- A disk that hangs for real is not tried. In state `D` `monad-boot` holds the login.
- On its own screen `~/.hushlogin` hides that line, not the greeting (`PAM_SILENT`, `login.c`).
- While a set is not whole, one read too long ago is not named.
- A USB network card that is out stays on the screen until a restart.
- `sudo --login` shows nothing again.
