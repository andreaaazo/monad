<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# contracts

The schema of the data of a host, `monad.host`, in `contracts/host/`, and of the people,
`monad.people`, in `contracts/person/` (`claude_docs/code/people.md`): the innermost layer,
which depends on `lib` only.

## Files

| File | What it holds |
| --- | --- |
| `host/default.nix` | the option `monad.host`, a closed submodule, and the two assertions that read it |
| `host/redact.nix` | the one rule of what tells a machine from another of the same model, applied to a report of nixos-facter |
| `host/tests.nix` | its unit tests (`claude_docs/code/tests.md`) |

## What the contract holds

- Only what every host has, a server too, so a field here is a field of every machine
  (the user decided): `name`, `facter`, `recipient`, `stateVersion`, `timeZone` and
  `role`. Every option has a description, and the submodule is closed: a host file that
  sets anything else fails ("The option `monad.host.desktop' does not exist", a test).
- The disks, the person and every other choice of a workstation are settings of its role
  (`claude_docs/code/roles.md`): the server will differ (the user decided for the disks).
- There is no `system`: the facter module of NixOS sets `nixpkgs.hostPlatform` with
  `mkDefault` from the report.
- `name`, `facter` and `recipient` come from the folder, by `flake-modules/hosts.nix`, all
  `lib.types.uniq`, so a host file that sets them fails, even with the
  same value ("is defined multiple times", a test): `str` and `path` alone accept equal
  definitions from two files without a word. Each field has one owner, and `uniq`
  enforces it.
- `stateVersion` is the release of the first install, so its type refuses one newer than
  `lib.trivial.release` of the pinned nixpkgs (27.05 on 2026-12-18); NixOS checks its
  format only. It is a type and not an assertion because home-manager reads the value
  too, and its own error, without the name of our field, came first (seen once).
- `timeZone` is in the contract because it depends on where the machine is, and every
  machine has one, a server too (the user decided): neither a constant of `core/` nor a
  setting of the workstation. Its type, `UTC` or `Area/City`, refuses a name that cannot
  be a zone (`Zurich`, a test); a well-formed one that does not exist is caught when the
  toplevel is built (`claude_docs/code/core.md`).
- `role` is an `attrTag` with no variant: each file of `roles/` adds its own
  (`claude_docs/code/roles.md`).
- `recipient` (ADR 0028): `null` in `tests/default.nix` and `installer/iso/reference.nix`;
  its `nullOr` drops its empty value, so a forgetful giver fails (`lib/modules.nix`,
  tested).

## Read whole

- An assertion reads the whole host with `builtins.deepSeq`, role settings included. A
  type is checked only when its value is read, so without it a setting that no module
  reads would pass unchecked. The example that first showed it, a `/dev/nvme0n1` as the
  main disk, is refused even without it on the pinned disko, which reads the device
  through `disko.devices._config`.

## The filter of the report

- The repository is public, so a `facter.json` says what a machine is made of, never
  which machine it is. `redact.nix` drops:
  - every attribute named `serial`: disks, monitors, webcams, USB devices, network
    cards;
  - every string that starts with `/dev/`: the names in `by-id`, `by-uuid` and
    `by-label` carry serials, UUIDs and labels the user chose;
  - every string with the name of an interface built from a MAC, `enx`, `wlx` or `wwx`
    and twelve hexadecimal digits (a USB adapter), as a value or inside a path;
  - the whole `smbios`, where the vendor writes free text.
- The installer applies it to every report it writes, and so does the command of
  `claude_docs/code/hosts.md` by hand. A second assertion refuses a report that the rule
  would still change, so `task check` fails however the file was written: run it before
  a push, since in CI the report is already public.
- Nothing that NixOS or monados reads is dropped: they read models, drivers, CPU features
  and the RAM. Tried on 2026-12-13 with the pinned nixpkgs of that day and 60 reports
  found on GitHub: filtered, they held no serial of a device, no UUID and no MAC, and
  the 49 that monados could evaluate gave the same toplevel as before.
- The filter is a workaround (principle 8): nixos-facter 0.4.4, the pinned one on
  2026-12-18, has no option for it, and `--hardware` chooses what to probe, not what to
  write. Rejected: a filter in jq, since the contract checks the report too and the rule
  would be written twice; keeping only the fields NixOS reads, since a field a later
  nixpkgs reads would be missing without a word. It goes when nixos-facter gets such an
  option, by the steps of the note at the top of `../README.md`.

## Open points

- None.
