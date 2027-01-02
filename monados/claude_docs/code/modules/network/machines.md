<!--
SPDX-FileCopyrightText: 2027 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# No registry of machines

`modules/network/machines.nix`, for every role.

## How it works

- No registry of containers and virtual machines (`machines.nix`): no role has either, and `systemd-machined` is a daemon
  of root with a socket open to every account. Its service, its socket and its alias are not in the system; the file by
  which D-Bus starts it stays, and starts nothing (`org.freedesktop.machine1.service`).
- It is in `network`, since that registry gives names as well, before the network does: by `mymachines` of
  `nsswitch.conf`, and by its hook of resolved in `/run/systemd/resolve.hook/`. Without it no account adds a name that the
  network does not have. `mymachines` stays, and says nothing (`nss-mymachines.c`, systemd 262.2); the one hook left is
  networkd's, for the leases of a DHCP server, which no role runs.
- A slice with containers says who may register in it, and edits `machines.nix`: `suppressedSystemUnits` only merges, and
  wins over every other definition, so a unit of that name that the slice defines would go with no word (`systemd.nix`).
- `nh os switch` stops it at once (`switch-to-configuration-ng`, `X-StopOnRemoval`; read); its socket file stays until the
  next start, and nobody answers there (trial). The person's own manager keeps its own: NixOS has no option for it.

## Tests

- `testLeavesOutTheRegistryOfMachines`, on each role; `test:host` asks the registry, and expects no answer.

## Rejected

| Option | Why not |
| --- | --- |
| systemd built without `systemd-machined` (`withMachined`) | each machine compiles systemd at each update |
| `enable = false` on its service | it masks that unit, and leaves the socket and the alias |
| `mymachines` out of `nsswitch.conf` alone | resolved asks the registry too |
| A rule of polkit for `systemd-machined` | it keeps a daemon that nobody uses |

## Open points

- None.
