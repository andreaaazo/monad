<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# roles

What a machine is for, exactly one per host: each role of `roles/` adds a variant to
`monad.host.role`, and turns its slices on with its settings.

## Files

| File | What it holds |
| --- | --- |
| `default.nix` | the list of the modules, by hand |
| `host.nix` | no role: what every role has |
| `workstation.nix` | the workstation: its settings, and the slices it turns on |
| `people.nix` | no role: what the roles read of a person (`claude_docs/code/people.md`) |
| `server.nix` | the server at home: `disks`, and what only it has; `parts-test.nix`, `benchmark/`: `claude_docs/code/roles/server.md` |
| `cloud.nix` | the server at a provider: `claude_docs/code/roles/cloud.md` |
| `base.nix` | no role: what only the servers share: a value, not a module |
| `tests.nix` | its unit tests (`claude_docs/code/tests.md`) |

## Exactly one role

- `monad.host.role` is a `lib.types.attrTag`: exactly one key, and a declared role. Zero
  roles, two, an unknown one and an unknown setting are refused (the user decided). Rejected:
  `role = "workstation"`, since `types.coercedTo` cannot merge with the other
  declarations; `role.<name>.enable`, which allows two roles at once.
- The contract declares `role` as `attrTag { }`, and each role its variant: they merge.
- No setting of the workstation has a default (the user decided): every one is stated,
  even when `null`, `false` or `[ ]`.

## What every role has

- What every role has, with the same type and meaning, is in `roles/host.nix`; what only
  looks alike, as the disks, stays in its role (the user decided, ADR 0193).
- That file adds `user` to `monad.host`, required, and turns on boot, disks, memory, network, nix,
  persistence, secrets and users: `user` goes to the users, the `recipient` of the host to the secrets.

## A role passes its settings to the slices

- A role maps its settings, plain data, to `monad.<slice>.*`; a module never reads a role.
- Each setting of the workstation goes to one option of one slice, whose type and description the
  role takes, `inherit (options.monad.disks.main) type description;`: written once, in the slice.
- The workstation keeps `~/.ssh` (ADR 0185), turns on audio, bluetooth, desktop, firmware, folder,
  graphics, home, keyboard and power, passes `battery` to the disks, the graphics and the
  power, `git` and `keyboards` of the person to the home.
- Each role says in `nix` its `folder`, its `leftovers` and what it reads of the person
  (`claude_docs/code/modules/nix.md`).
- A group in the role is of options, not a submodule: a missing disk fails with its full path (test).
- A setting that shapes the disks, as `hibernation` or `holds`, is read when disko
  formats; changing it later does not change the disk. The description of the workstation
  says which ones.
- The server is whole with `disks` alone, the same on one to twelve disks and on four
  reports (tests; `claude_docs/code/modules/headless.md`). `base.nix` wires `boot` to `disks`, and adds what every
  server needs, with `sshKeys` of the person; `server.nix` adds firmware, a 2-second menu, the
  kernel's power, answers for the wire alone.
- A service is a slice, turned on in `server.nix`, or in `base.nix` for both; its data go in
  `monad.disks.data`.
- `keyboards` of the person alone gives a keyboard its own layout, stated even when empty
  (the user decided, ADR 0070).
- `keyboard` is a group, as `disks` (the user decided).

## fast or saving

- The Wi-Fi, the Bluetooth and the audio each take `fast` or `saving`, chosen in
  `host.nix` as the disks are (the user decided): the choice is the person's. The
  processor, the PCI devices and their links follow the charger instead
  (`claude_docs/code/modules/power.md`).
- No option says "has Wi-Fi" or "has Bluetooth": without the hardware the services stay idle.
  A PC with a cable alone states `wifi` too.
- Rejected: taking `wifi` and `bluetooth` from `battery`, a fact of the machine where
  these are a choice of the person (the user decided); a third value, since each setting
  of a mode is on or off; a daemon that switches them while the machine runs (the user
  decided); a low-latency profile of the audio, since each program asks for its own.

## What starts and what stays

- `tests.nix` names, by role, each timer, socket, path and wanted service, the person's too, and each
  kept path; of each `StateDirectory` only TLP's is not kept: the radios while it sleeps
  (`30-tlp-func-rf-sw`). Each role has all it may turn on: the folder's devices, a laptop, its second
  disk, hibernation.
- The last ten updates of `flake.lock` leave it green; #92 was red: a daemon.
- What systemd ships is not in evaluation: `test:host` names it, in the built system. Not seen: what
  D-Bus, udev or a service starts.

## Open points

- No real server exists yet, at home or in the cloud.
