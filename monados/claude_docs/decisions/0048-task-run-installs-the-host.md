<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0048. `task run` installs the host itself in a virtual machine

- Status: Accepted
- Date: 2026-12-14
- Area: `core`
- Decided by: user

## Context

Before, the VM started the kernel directly and read the programs of the PC, so it tried
neither GRUB nor the layout.

## Decision

- `core/vm.nix`: `diskoImagesScript` installs the host with its own format script on
  virtual disks, and QEMU starts it with its partitions, its encryption, GRUB, Plymouth
  and the login (the user decided).
- It belongs to no role, so it works for every host that has a layout.
- Details: `claude_docs/code/core.md`.

## Rejected

| Option | Why not |
| --- | --- |
| `vmWithDisko` of disko for `task run` | it starts the kernel directly, without GRUB, and reads the programs of the PC |
| A host only for the VM | a copy of a real one to keep in line; the VM must try the host itself |

## Consequences

- Two workarounds rest on internals of disko (`testMode`, `efivars.fd`); an update that
  changes them stops the command with an error.
