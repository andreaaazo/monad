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
| `program/cmd/monad-boot/` | `confirm <version>`: the rule, then `monad-boot-mirror` |
| `program/cmd/monad-boot/sessions.go` | who entered, as logind says |
| `program/internal/running/` | the lock of the guard and what it saw, and `kept` |
| `vm-test/shut-out.nix` | `test:slice`: `update-shut-out` |

## The rule

- The hook of the new version runs `/run/booted-system/sw/bin/monad-boot confirm <version>`:
  the version that started decides, and writes with its own seal and GRUB, which started
  once. That path and those words never change: another version types them.

| Asked for | Then |
| --- | --- |
| the version that started, or one in `kept` | written, with no guard too: the way back by hand |
| another one that runs, with the guard alive, once someone entered from another machine | written |
| the same, and nobody entered | refused (65): the owner may be shut out |
| one that runs, once the guard died | refused (65): nothing would take the server back |
| one that does not run | refused (65), before anything is activated |

- `NIXOS_INSTALL_BOOTLOADER=1` writes with no check, by the new version's own mirror:
  `nixos-install` sets it, and so does `nh os boot --install-bootloader`, the only way when
  the version that started has no `monad-boot`. `nh os switch` passes it too late from
  another machine.
- Someone entered: a session of logind whose `RemoteHost` is the address of another machine,
  neither loopback nor one of the server, opened after the guard saw the version. With a
  broken key or network none opens; with no `sudo` nobody can type the command. A
  container on the server, with its own address, counts as another machine.
- A connection opened before proves nothing: it outlives its key. `nh` opens one at each run
  (`remote.rs`), so one run never confirms itself.
- The guard locks `/run/monad-boot/guard` as long as it lives: the kernel frees the lock
  however it dies. It writes there each version it sees at rest, and since when, on the clock
  logind stamps (`CLOCK_MONOTONIC`). Only root enters that folder.
- An update is `nh os test`, then `nh os switch`. On the server `switch` alone tests, then
  asks; from another machine it asks before it activates, as `nh os rollback` and
  `nixos-rebuild switch` do anywhere, and is refused (pinned sources, `nixos.rs`, `remote.rs`).
- On the server `nh os switch` stops before it asks while a unit is failed, an old one too
  (`switch-to-configuration-ng`, `main.rs`): `--continue-on-activation-failure` goes on, as a
  blank disk or a failed `monad-boot-align-<n>` needs, or the guard would restart later.
- The version that started writes on the disks that `boot.json` of the new one names: one
  declared since the start takes each version (`test-seal`). The menu waits as its own
  `menu` says: a change is seen from the version after.

## Tests

- `go test`: each row of the table, each kind of address, what cannot be read, the words, the
  guard dead.
- `test-seal`: the hook, with and with no `monad-boot`, and with `NIXOS_INSTALL_BOOTLOADER`.
- `update-running`: a version nobody tried, and one with the guard killed, write nothing.
- `update-shut-out`, with a client: a whole update over one connection is refused, and written
  over a new one; with the network off, another key or no `sudo` it goes back alone, and the
  client enters again. Only this test covers logind and what runs the mirror.

## Before the first real server

All block it: the first piece of increment 4 (decided for the user):

- Any new session counts, even one that never tried `sudo`: a switch typed in a root shell
  opened before, or an update left running as root, then keeps a version with a broken one,
  against ADR 0078. The new session must hold the `sudo` that writes this version, its
  command started, not one at its password.
- `monad-disks join` and `replace` start during a test too, and the server may go back during
  the copy: the data stay whole, unmounted until the version that declares the disk
  runs again. They must refuse.
- After a `join` or `replace`, a version from before does not open the new disk, so the data
  stay unmounted (inferred). To try.

## Open points

- `nh os switch --specialisation` is refused: it runs the specialisation, and asks for its
  base.
- A hung guard keeps its lock, and looks alive.
