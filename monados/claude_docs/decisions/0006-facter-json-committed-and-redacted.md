<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0006. `facter.json` is committed, filtered by one rule

- Status: Accepted
- Date: 2026-12-11
- Area: `hosts`
- Decided by: Claude, approved by user

## Context

NixOS reads the hardware from the report of nixos-facter, CI and Renovate evaluate every
host from it, and the repository is public.

## Decision

- `facter.json` is committed, generated, never edited, and rewritten whole at every
  install.
- `contracts/host/redact.nix` is the one rule of what tells a machine from another of
  the same model; an assertion of the contract refuses a report that the rule would
  still change.
- The filter is a workaround (principle 8): nixos-facter 0.4.4 has no option for it.
- Details: `claude_docs/code/hosts.md`.

## Rejected

| Option | Why not |
| --- | --- |
| Formatting `facter.json` with biome | it is generated; biome would become a second owner |
| `facter.json` out of the repo | CI, Renovate and every other machine evaluate the host from it, a Git flake does not see an ignored file, and a new report can give another system |
| sops or git-crypt for `facter.json` | sops decrypts on the running machine, but Nix reads the file at evaluation; with git-crypt CI needs the key |
| The filter of `facter.json` in jq | the contract checks the report too, so the rule would be written twice |
| Keeping in `facter.json` only the fields NixOS reads | a field that a later nixpkgs reads would be missing without a word |
| A `task facter` that writes the report | no machine needs it yet; to look at again with the installer (the user decided) |

## Revisit when

- nixos-facter gets an option that leaves out what `redact.nix` drops: then the filter
  goes, by the steps of the note at the top of the root `README.md`.
