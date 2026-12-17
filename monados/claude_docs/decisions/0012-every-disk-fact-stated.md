<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0012. Every fact of the disks is stated, and every derived value computed

- Status: Accepted
- Date: 2026-12-11
- Area: `modules/disks`
- Decided by: user

## Context

A forgotten setting must fail, not become `null` or `[ ]`, and a value that follows from
the hardware must not be written twice.

## Decision

- No option of the disks slice has a default, `bulk` included (the user decided).
- The size of the swap file is derived from the RAM; the setting is the bool
  `hibernation`.
- `type` and `battery` are settings, which the installer reads from `/sys`: the pinned
  nixos-facter does not report them.
- A check that `disko --flake` must see is a type or an `apply`, never a NixOS
  assertion.
- Details: `claude_docs/code/modules/disks.md`.

## Rejected

| Option | Why not |
| --- | --- |
| A default for `monad.disks.bulk` (`null`) or any setting of the disks | every fact is stated (the user decided); a forgotten one fails instead of becoming `null` or `[ ]` |
| `swapSize` as a setting | the RAM is in the facter report; the size is derived, the choice is `hibernation` |
| `battery` read from the chassis type of the facter report | the chassis is a guess; the pinned nixos-facter drops the SMBIOS battery table |
| The same-device check as a NixOS assertion | `disko --flake` never checks assertions; the `apply` of `bulk` throws on every path |
