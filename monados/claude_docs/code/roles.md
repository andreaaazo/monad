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
  roles, two, an unknown one and an unknown setting are refused (the user decided). It
  matters because the layout of the disks depends on the role. Rejected:
  `role = "workstation"`, since `types.coercedTo` cannot merge with the other
  declarations and a conversion in `mkHost` would be logic in the composition root;
  `role.<name>.enable`, which allows two roles at once.
- The contract declares `role` as `attrTag { }`. Each role declares `options.monad.host`
  again with its own variant: declarations merge, and so do the variants of `attrTag`.
- No setting of the workstation has a default (the user decided): every one is stated,
  even when it is `null`, `false` or `[ ]`.

## What every role has

- What every role has, with the same type and meaning, is in `roles/host.nix`; what only
  looks alike, as the disks, stays in its role (the user decided, ADR 0193).
- That file adds `user` and `repository` to `monad.host`, both required, and turns on boot,
  disks, memory, network, nix, persistence, secrets and users: `repository` goes to Nix,
  `user` to the users, the `recipient` of the host to the secrets.

## A role passes its settings to the slices

- A role maps its settings to `monad.<slice>.*`, and a module never reads a role. The
  settings are plain data: a bool, an enum, a string, a submodule of them.
- Each setting of the workstation goes to one option of one slice, so the role
  takes the type and the description of that option, `inherit (options.monad.disks.main)
  type description;`: the type is written once, in the slice that uses it, as nixpkgs does
  in `openntpd.nix`. Rejected: the disks slice reading the role.
- The workstation keeps `~/.ssh` (ADR 0185), turns on audio, bluetooth, desktop, firmware,
  graphics, home, keyboard and power, passes `battery` to the disks, the graphics and the
  power, `git` and `keyboards` of the person to the home.
- Each role says in `nix.part.fields` what it reads of the person
  (`claude_docs/code/modules/nix/part.md`).
- A group in the role is of options, not a submodule: a missing disk then fails with its
  full path (tested for `battery`).
- A setting that shapes the disks, as `hibernation` or `holds`, is read when disko
  formats; changing it later does not change the disk. The description of the workstation
  says which ones (every setting but `audio`, `bluetooth`, `desktop`, `keyboard` and `wifi`).
- The server is whole with `disks` alone, the same on one to twelve disks and on four
  reports (tests; `claude_docs/code/modules/headless.md`). `base.nix` adds what every server
  needs, with `sshKeys` of the person; `server.nix` adds firmware, a 2-second menu, the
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
  With no `wifi` set, none.
- Rejected: taking `wifi` and `bluetooth` from `battery`, a fact of the machine where
  these are a choice of the person (the user decided); a third value, since each setting
  of a mode is on or off; a daemon that switches them while the machine runs (the user
  decided); a low-latency profile of the audio, since each program asks for its own.

## Open points

- No real server before the installer installs one: `notYet` of
  `installer/program/schema.nix` holds both roles out.
