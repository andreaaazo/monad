<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Who may write the start of a server

What a switch may put on the disks of a server, by ADRs 0078 and 0096. It is on with
`monad.boot.server`.

## Files

| File | What it holds |
| --- | --- |
| `hook.nix` | `monad-boot-hook`, which each switch runs |
| `menu.nix` | `monad-boot`, among the packages of the system |
| `program/cmd/monad-boot/` | `confirm <version>`: the rule, then `monad-boot-mirror` |
| `program/internal/running/` | the lock of the guard, and `kept` |

## The rule

- The hook of the new version runs `/run/booted-system/sw/bin/monad-boot confirm <version>`:
  the version that started decides, and writes with its own seal and GRUB, which started
  once. That path and those words never change: another version types them.

| Asked for | Then |
| --- | --- |
| the version that started, or one in `kept` | written, with no guard too: it is the way back by hand |
| another one that runs, with the guard alive | written |
| one that runs, once the guard died | refused (65): nothing would take the server back |
| one that does not run | refused (65), before anything is activated |

- `NIXOS_INSTALL_BOOTLOADER=1` writes with no check, by the new version's own mirror:
  `nixos-install` sets it, and so does `nh os boot --install-bootloader`, the only way when
  the version that started has no `monad-boot`. `nh os switch` passes it too late from
  another machine.
- The guard locks `/run/monad-boot/guard` as long as it lives: the kernel frees the lock
  however it dies. Only root enters that folder.
- An update is `nh os test`, then `nh os switch`. On the server `switch` alone tests, then
  asks; from another machine it asks before it activates, as `nh os rollback` and
  `nixos-rebuild switch` do anywhere, and is refused (pinned sources, `nixos.rs`, `remote.rs`).
- On the server `nh os switch` stops before it asks while any unit is failed, an old one too
  (`switch-to-configuration-ng`, `main.rs`): `--continue-on-activation-failure` goes on, as a
  blank disk or a failed `monad-boot-align-<n>` needs, or the guard would restart later.
- The version that started writes on the disks that `boot.json` of the new one names: one
  declared since the start takes each version too (`test-seal`). The menu waits as its own
  `menu` says: a change is seen from the version after.

## Tests

- `go test`: each row of the table, what cannot be read, the literal words, the guard dead.
- `test-seal`: the hook, with and with no `monad-boot`, and with `NIXOS_INSTALL_BOOTLOADER`.
- `update-running`: a version that nobody tried, and one with the guard killed, write nothing;
  one that runs is written. It alone covers what runs the mirror. The installation, the
  update with a dead disk and the panic of the other tests write with no check.

## Open points

- A whole `nh os switch` still keeps a version that shuts its owner out: a connection from
  another machine, opened since it runs, is the rest of increment 3, before the first real
  server.
- `nh os switch --specialisation` is refused: it runs the specialisation, and asks for its
  base.
- A guard that hangs keeps its lock, and looks alive.
