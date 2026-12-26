<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Who may write the start of a server

What a switch may put on the disks of a server with `monad.boot.server`, by ADRs 0078 and
0096.

## Files

| File | What it holds |
| --- | --- |
| `hook.nix` | `monad-boot-hook`, which each switch runs |
| `menu.nix` | `monad-boot`, among the packages of the system |
| `program/cmd/monad-boot/` | `confirm <version>`: the rule, then `monad-boot-mirror`; `stays` |
| `program/cmd/monad-boot/sessions.go` | whose `sudo` asks |
| `program/internal/running/` | the lock of the guard and what it saw, and `kept` |
| `vm-test/shut-out.nix` | `test:slice`: `update-shut-out` |

## The rule

- The hook of the new version runs `/run/booted-system/sw/bin/monad-boot confirm <version>`:
  the version that started decides, and writes with its own seal and GRUB. That path, those
  words, and `stays` with its exits never change: another version types them.

| Asked for | Then |
| --- | --- |
| the version that started, or one in `kept` | written, with no guard too: the way back by hand |
| another one that runs, the guard alive, asked by the `sudo` of a new connection from another machine | written |
| the same, asked by anything else | refused (65): the owner may be shut out |
| one that runs, once the guard died | refused (65): nothing would take the server back |
| one that does not run | refused (65), before anything is activated |

- `NIXOS_INSTALL_BOOTLOADER=1` writes with no check, by the new version's own mirror:
  `nixos-install` sets it, and so does `nh os boot --install-bootloader`, the only way when
  the version that started has no `monad-boot`. `nh os switch` passes it too late from
  another machine.
- A new connection: a session of logind whose `RemoteHost` is the address of another machine,
  neither loopback nor one of the server, opened after the guard saw the version: one from
  before outlives its key. A container with its own address counts as another machine. `nh`
  opens one at each run (`remote.rs`), so one run never confirms itself.
- Whose `sudo` asks: the kernel gives each login a number that its processes keep, in `tmux`
  too, and logind names the session by it (`/proc/self/sessionid`, `logind-dbus.c`). `nh`
  writes from a unit, which has none: there it is that of who waits for the unit, root only,
  by its `Refs`, undocumented (`systemd-run --wait`, `run.c`), and the bus. A login that
  logind no longer lists is refused; a silent logind is an error.
- So an old root shell is refused, and so is a unit nobody waits for.
- The guard locks `/run/monad-boot/guard` as long as it lives: the kernel frees the lock
  however it dies. It writes there each version it sees at rest, and since when, on logind's
  clock (`CLOCK_MONOTONIC`). Only root enters that folder.
- An update is `nh os test`, then `nh os switch`. On the server `switch` alone tests, then
  asks; from another machine it asks before it activates, as `nh os rollback` and
  `nixos-rebuild switch` do anywhere, and is refused (pinned sources, `nixos.rs`, `remote.rs`).
- On the server `nh os switch` stops before it asks while a unit is failed, an old one too
  (`switch-to-configuration-ng`, `main.rs`): `--continue-on-activation-failure` goes on, as a
  blank disk or a failed `monad-boot-align-<n>` needs, or the guard restarts later.
- `monad-boot stays` exits 65 while the version that runs is on trial: `monad-disks join` and
  `replace` ask the version that started, and refuse: going back in a copy leaves the data
  unmounted.
- The version that started writes on the disks that `boot.json` of the new one names: one
  declared since the start takes each version (`test-seal`). The menu waits as its own
  `menu` says: a change is seen from the version after.

## Tests

- `go test`: each row, each kind of address, what cannot be read, the words.
- `test-seal`: the hook, with and with no `monad-boot`, and with `NIXOS_INSTALL_BOOTLOADER`.
- `update-running`: a version nobody tried, or with the guard killed, writes nothing.
- `update-shut-out`, with a client: an update over one connection is refused, also once a new
  one holds a `sudo`, and written over a new one, by `sudo` or a unit; with no network, key or
  `sudo` it goes back alone; a `join` in a trial is refused. Logind is only there.

## Before the first real server

It blocks it (increment 4, decided for the user):

- After a `join` or `replace`, a version from before does not open the new disk, so the data
  stay unmounted (inferred). To try.

## Open points

- `nh os switch --specialisation` is refused: it runs the specialisation, and asks for its
  base.
- A hung guard keeps its lock, and looks alive.
