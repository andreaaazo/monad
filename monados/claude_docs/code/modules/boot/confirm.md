<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Who may write the start of a server

What a switch may write on a server, by ADRs 0078 and 0096.

## Files

| File | What it holds |
| --- | --- |
| `hook.nix` | `monad-boot-hook`, which each switch runs |
| `menu.nix` | `monad-boot`, among the packages of the system |
| `program/cmd/monad-boot/` | `confirm <version>`: the rule, then `monad-boot-mirror`; `stays` |
| `program/cmd/monad-boot/sessions.go`, `faults.go` | whose `sudo` asks; which units fail |
| `program/internal/running/` | the lock of the guard and what it saw, and `kept` |
| `vm-test/shut-out.nix` | `test:slice`: `update-shut-out` |

## The rule

- The hook of the new version runs `/run/booted-system/sw/bin/monad-boot confirm <version>`:
  the version that started decides, and writes with its own seal and GRUB. That path, those
  words, `before`, and `stays` with its exits never change.

| Asked for | Then |
| --- | --- |
| the version that started, or one in `kept` | written, with no guard too: the way back by hand |
| one that runs, the guard alive, asked by the `sudo` of a new connection from another machine | written |
| the same, asked by anything else, or with a unit that broke with it | refused (65) |
| one that runs, once the guard died | refused (65): nothing would take the server back |
| one that does not run | refused (65), before anything is activated |

- `NIXOS_INSTALL_BOOTLOADER=1` writes with no check, by the new version's own mirror:
  `nixos-install` sets it, and so does `nh os boot --install-bootloader`, the only way from
  a version with no `monad-boot`.
- A new connection: a session of logind whose `RemoteHost` is the address of another machine,
  neither loopback nor one of the server, opened after the guard saw the version: one from
  before outlives its key. A container with its own address counts. `nh` opens one at each run,
  so none confirms itself.
- Whose `sudo` asks: the kernel gives each login a number that its processes keep, in `tmux`
  too, and logind names the session by it (`/proc/self/sessionid`). `nh` writes from a unit,
  which has none: there it is that of who waits for the unit, root only, by its `Refs`,
  undocumented (`run.c`), and the bus. A login that logind no longer lists is refused; a silent
  logind is an error.
- The guard locks `/run/monad-boot/guard` while it lives. It writes there each version it
  sees at rest, and since when, on logind's clock (`CLOCK_MONOTONIC`).
- An update is `nh os test`, then `nh os switch`. On the server `switch` alone tests, then
  asks; from another machine it asks before it activates, as `nh os rollback` does anywhere, and
  is refused (`nixos.rs`, `remote.rs`).
- `nh` stops before it asks while any unit is failed, an old one too. So a server sets
  `NH_CONTINUE_ON_ACTIVATION_FAILURE`, and `confirm` refuses (65) only what broke with the
  version: before each switch, but in a trial, `monad-boot before` (`preSwitchChecks`) keeps
  what fails. `reset-failed` clears a fault that is not of the version.
- From another machine `nh` reads its own environment: for an old fault it writes, then ends in
  error with no profile set, and `confirm` names the option.
- `monad-boot stays` exits 65 while the version that runs is on trial: `monad-disks join` and
  `replace` ask the version that started, and refuse.
- The version that started writes on the disks that `boot.json` of the new one names. The menu
  waits as its own `menu` says: a change is seen from the version after.

## Tests

- `go test`: each row and address, what cannot be read, the words.
- `test-seal`: the hook, with and with no `monad-boot`, and told to install.
- `update-running`: a version not tried, or with the guard killed, writes nothing.
- `update-shut-out`, with a client: an update over one connection is refused, also once a new
  one holds a `sudo`, or with a unit it broke, and written over a new one, by `sudo` or a unit;
  with no network, key or `sudo` it goes back alone; a `join` in a trial is refused.

## Before the first real server

It blocks it (decided for the user):

- After a `join` or `replace`, a version from before does not open the new disk (inferred).

## Open points

- `nh os switch --specialisation` is refused: it runs that, and asks for its base.
- A hung guard looks alive.
- With that variable `nh` also goes on past an activation script that fails and a unit never
  started, as a mount with no disk: `confirm` sees neither. A blank disk needs the second.
- Each activation forgets what failed: what only a timer starts may go unseen.
