<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# contracts: the host contract

- `contracts/host/default.nix` declares `monad.host` as a closed submodule.
  Every option has a description.

  | Field | Type | Written in |
  | --- | --- | --- |
  | `name` | `uniq str`, the folder name | `hosts.nix` |
  | `facter` | `uniq path`, the path of `facter.json` | `hosts.nix` |
  | `stateVersion` | `str`, not newer than the pinned nixpkgs | `host.nix` |
  | `timeZone` | `strMatching`, `UTC` or `Area/City` | `host.nix` |
  | `role` | `attrTag`, one variant per file of `roles/` | `host.nix` |

  The contract holds only what every host has. There is no `system`: the
  facter module of NixOS sets `nixpkgs.hostPlatform` with `mkDefault` from
  the report. There are no disks: they are a setting of the workstation
  role, because the server has another structure (the user decided).
- `name` and `facter` are `lib.types.uniq`, so a host file that sets them
  fails, even with the same value. Without `uniq`, `str` and `path` accept
  equal definitions from two files without a word; only different values
  conflict (verified). Each field has one owner, and `uniq` enforces it.
- `stateVersion` is the release of the first install, so its type refuses one
  newer than `lib.trivial.release`. NixOS checks its format only. It is a type
  and not an assertion: home-manager reads the value too, and its own error
  came first, without the name of our field.
- The contract reads the whole host with `builtins.deepSeq` in an assertion,
  role settings included. A type is checked only when its value is read,
  and the device of a disk is not part of the toplevel: without the
  `deepSeq`, a `/dev/nvme0n1` passed.
- The repository is public, so a `facter.json` says what a machine is made
  of, never which machine it is. `contracts/host/redact.nix` is the one rule
  of what tells a machine from another of the same model. It drops:
  - every `serial`: disks, monitors, webcams, USB devices, network cards;
  - every string that starts with `/dev/`: the `by-id`, `by-uuid` and
    `by-label` names carry serials, UUIDs and labels the user chose;
  - every string with a MAC in the name of a network interface (`enx…`, a USB
    adapter);
  - the whole `smbios`, where the vendor writes free text.

  The filter applies the rule, and an assertion of the contract refuses a
  report that the rule would still change, so `task check` fails however the
  file was written. Run it before a push: in CI the report is already public.
- Nothing reads what `redact.nix` drops: NixOS and monados read models,
  drivers, CPU features and the RAM. Verified on the pinned nixpkgs with the
  60 reports found on GitHub: filtered, they hold no serial of a device, no
  UUID and no MAC, and the 49 that monados can evaluate give the same toplevel
  as before. For vader the format script of disko is the same too.
