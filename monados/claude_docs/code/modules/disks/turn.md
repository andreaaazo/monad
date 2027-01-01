<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# One at a time: a disk that enters, or an update

A restart during a copy cuts it, and an update may restart the server: so `join`, `replace`,
`keep` and `stick` never run together, nor with a switch. The second stops at once (65) and names the first, by
`program/internal/turn`.
It names it by the words that started it, the program without its path: a wrapper in a shell, as ours is, or a unit starts one by its whole path. `keep`
starts itself again, past that wrapper (`secludes`), so `.monad-disks-wrapped` is read as `monad-disks`: nixpkgs hides every program so.

## The two locks

| Who | Takes | Then looks at |
| --- | --- | --- |
| `join`, `replace`, `keep`, `stick` | `/run/monad-disks/turn`, until they end: `keep` before its copy does | `/run/nixos/switch-to-configuration.lock` |
| a switch | NixOS's lock, before its checks (`main.rs`) | the turn, by `monad-disks lets-update` of the new version (`system.preSwitchChecks`) |

- Each takes its own before it looks at the other's: both may stop, never both go on.
- The turn is a file of its own: the guard counts how long NixOS's lock is held, and would restart
  the server in the middle of a copy of hours. It never reads the turn.
- `flock`, tried and never waited for: the kernel frees it when the program ends, however it
  ends. No command that the program starts inherits it (`O_CLOEXEC`).
- A program refused by an update holds nothing, and one that took the turn lets it go at the end of its change. It unlocks,
  then closes: a command about to start still holds the file open.
- Only root opens the turn, or any account could stop every update. NixOS's lock is root's alone only
  with `monad.boot` (`boot/guard.md`): a process of another account than the file's does not
  count.
- The first is named by its number and its words in `/proc`, unprintable bytes left out.
- No message says to kill the first: `btrfs replace` ends only with its copy (`scrub.c`, v6.18).
- What does not read stops a disk, and only warns an update.
- An update that began with `NIXOS_NO_CHECK=1` (`nh --no-validate`), or to a version from before
  this check, looks at nothing: tested and not written, the guard restarts the server in the copy.
  A `join` still sees it.
- `check`, `test` and `dry-activate` look too: the last one stops for nothing (accepted). Refused,
  a `nh os switch` typed on the server has moved the system profile: type it again after.
- `status`, `check-array`, `record-scrub`, `try-stick` and `return-disks` take no turn.
- With no `monad.boot`, an account can still stop a `join`: it locks, and a child outlives the
  process that `/proc/locks` names.

## Tests

- `turn_test.go`, with real locks: the second named, a dead first, a child that outlives it, who may
  open, a lock of another account. `update_test.go`: each answer.
- `disks-grown`: a `join` at its passphrase stops an update and another `join`; dead, it stops none.
  `update-hung`: a hung update stops a `join`, and the guard goes back all the same.
- A `replace` typed after a start with a disk missing also starts the unit of `resume.md`, which finds the turn taken, sleeps a minute
  and then takes it. So a test waits until that unit is at rest before the next change (`at_rest`, `steps.py`).
