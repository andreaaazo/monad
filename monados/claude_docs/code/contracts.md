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
| `host/redact.nix` | the fields of a report of nixos-facter that may be public, and the filter that keeps only those |
| `host/tests.nix` | its unit tests (`claude_docs/code/tests.md`) |

## What the contract holds

- Only what every host has, a server too, so a field here is a field of every machine
  (the user decided): `name`, `facter`, `placeholder`, `recipient`, `stateVersion`,
  `timeZone` and `role`. Every option has a description, and the submodule is closed: a host file that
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
  format only. It is a type, since home-manager reads the value too, and its error came
  first.
- `timeZone` is in the contract because it depends on where the machine is, and every
  machine has one, a server too (the user decided). Its type, `UTC` or `Area/City`,
  refuses a name that cannot be a zone (`Zurich`, a test); a well-formed one that does not
  exist is caught when the toplevel is built (`claude_docs/code/core.md`).
- `placeholder` marks invented data, of a person too: the installer refuses it (ADR 0079).
- `role` is an `attrTag` with no variant: each file of `roles/` adds its own
  (`claude_docs/code/roles.md`).
- `recipient` (ADR 0028): `null` in `tests/default.nix` and `installer/iso/reference.nix`;
  its `nullOr` drops its empty value, so a forgetful giver fails (`lib/modules.nix`,
  tested).

## Read whole

- An assertion reads the whole host with `builtins.deepSeq`, role settings included. A
  type is checked only when its value is read, so without it a setting that no module
  reads would pass.

## The filter of the report

- The repository is public, so a `facter.json` says what a machine is made of, never
  which machine it is (ADR 0107). `redact.nix` lists each field nixos-facter writes:
  `public` passes, `private` is dropped, one in neither is dropped and named, in `unknown`
  and in a warning.
- From what passes it drops:
  - every string that starts with `/dev/`: the names in `by-id`, `by-uuid` and
    `by-label` carry serials, UUIDs and labels the user chose;
  - every string with the name of an interface built from a MAC, `enx`, `wlx` or `wwx`
    and twelve hexadecimal digits;
  - the `model` and the names, not the ids, of a device behind USB, or with a bus not in
    `named` or none: it writes them itself, and some webcams and monitors put a serial-like
    code there. A USB disk shows as SCSI or IDE (hwinfo, `block.c`). With no bus, maker or
    product, the name is of its class, as `Loopback`, and stays.
- A unit test reads the fields in the pinned source: an update that adds one is red.
- No check sees a `public` field that changes meaning: the owner does, in the diff of
  `facter.json`, before the commit of an install.
- The installer applies it to every report it writes, and so does the command of
  `claude_docs/code/hosts.md` by hand. A second assertion refuses a report that the rule
  would still change, so `task check` fails however the file was written: run it before a
  push, since in CI the report is already public.
- Nothing that NixOS or monados reads is dropped: they read drivers, CPU features, ids and
  the RAM; the toplevel of vader is the same (trial).
- The filter is a workaround (principle 8): the pinned nixos-facter has no option for it.
  Rejected: a filter in jq, since the contract would need the rule twice. It goes
  when nixos-facter gets one, by the note at the top of `../README.md`.

## Open points

- No test sees that the contract reads `unknown` first, so that the warning of the filter
  never hides its message (trial).
