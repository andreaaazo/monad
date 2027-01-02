<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Who may write the start of a server

What a switch may write on a server, by ADRs 0078, 0096 and 0142; what follows is in `trial.md`.

## Files

| File | What it holds |
| --- | --- |
| `hook.nix` | `monad-boot-hook`, which each switch runs |
| `confirm.nix` | `monad-boot`, and no menu of NixOS |
| `program/cmd/monad-boot/` | `confirm`: the rule, then `monad-boot-mirror` |
| `program/cmd/monad-boot/sessions.go`, `faults.go`, `disks.go` | whose `sudo` asks, which units fail, which disks a version lacks |
| `program/internal/running/` | the lock of the guard, what it saw, `kept`, `waits` |

## The rule

- The hook of the new version runs `/run/booted-system/sw/bin/monad-boot confirm <version>`:
  the version that started decides, and writes with its own seal and GRUB. That path, those
  words, `before`, and `stays` with its exits never change. After a way back with no restart
  (`way-back.md`) the version brought back decides.

| Asked for | Then |
| --- | --- |
| any that lacks a disk in use | refused (65), the disk named, unless `without` names it |
| the version that started, not on trial, or one in `kept` | written for good, with no guard too: the way back by hand |
| one that runs, the guard alive, asked by the `sudo` of a new connection from another machine | written on trial, or for good if it started on trial |
| the same, asked by anything else, before the guard looked, or with a unit it broke | refused (65) |
| one that runs, once the guard died | refused (65): nothing would take the server back |
| one that does not run | refused (65), before anything is activated |

- A disk in use is one that a set holds now, declared by the version that started, the one that
  runs or one in `kept`: `missing-from` of `monad.boot.server.disksProgram` names those the new one lacks.
  When it cannot, `confirm` warns and goes on.
- `sudo monad-boot without <disk>...` serves one write, until a restart. The guard and the
  start menu write nothing: neither asks.
- `NIXOS_INSTALL_BOOTLOADER=1`, set by `nixos-install` and `nh os boot --install-bootloader`,
  writes for good, unchecked, by the new mirror.
- A new connection: a session of logind whose `RemoteHost` is another machine's address, opened
  after the guard saw the version: one from before outlives its key.
  `nh` opens one at each run.
- Whose `sudo` asks: each login has a number that its processes keep, in `tmux` too, and logind
  names the session by it (`/proc/self/sessionid`). `nh` writes from a unit,
  which has none: there it is that of who waits for it, root only, by its `Refs`, undocumented
  (`run.c`), and the bus. A login no longer listed is refused.
- The guard locks `/run/monad-boot/guard` while it lives, and writes there each version it
  sees at rest, and since when, on logind's clock (`CLOCK_MONOTONIC`).
- An update is `nh os test`, then `nh os switch`. On the server `switch` alone tests, moves the
  system profile, then asks; from another machine, as `nh os rollback` anywhere, it asks
  first, and is refused, the profile as before (`nixos.rs`, `remote.rs`).
- `nh` stops before it asks while any unit is failed, old ones too. So a server sets
  `NH_CONTINUE_ON_ACTIVATION_FAILURE`, and `confirm` refuses (65) only what broke with the
  version: before each switch, but in a trial, `monad-boot before` (`preSwitchChecks`) keeps
  what fails, in `/var/lib/monad-boot/failed`, for the second confirmation too.
- From another machine `nh` reads its own environment: for an old fault it writes, then ends in
  error with no profile set, and `confirm` names the option.
- The version that started writes, with its own `menu`, on the disks the new `boot.json` names.

## Tests

- `go test`: each row and address, what cannot be read, the words; `missing_test.go`.
- `test-seal`: the hook, with and with no `monad-boot`, and told to install.
- `update-running`: a version not tried, without a disk, or with the guard killed, writes nothing.
- `update-shut-out`: an update over one connection is refused, also once a new
  one holds a `sudo`, or with a unit it broke; written over a new one; with no network, key or
  `sudo` it goes back alone.

## Open points

- `nh os switch --specialisation` is refused: it runs that, and asks for its base.
- Started from an older entry, `confirm` writes it and names no disk that only the newest on the
  disks declares (ADR 0142).
- A hung guard looks alive.
- With that variable `nh` goes on past a failed activation script and a unit never started:
  `confirm` sees neither.
- Each activation forgets what failed: a timer's fault may go unseen.
