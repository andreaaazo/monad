<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0037. Everything of the person in the home slice, through home-manager inside NixOS

- Status: Accepted
- Date: 2026-12-13
- Area: `modules/home`
- Decided by: user

## Context

The settings of the person are the same on every machine, and must not be spread across
the slices of the machine.

## Decision

- `modules/home/` holds everything that belongs to the person (the user decided); the
  slices are the machine.
- home-manager is a module of NixOS, with `useGlobalPkgs` and `useUserPackages`.
- Git is in the home slice, not in the Nix slice (the user decided).
- Details: `claude_docs/code/modules/home.md`.

## Rejected

| Option | Why not |
| --- | --- |
| The settings of the person in each slice | the slices are the machine; the person is in one place (the user decided) |
| `home-manager.minimal` | no gain in the time of the evaluation, and every module is then imported by hand |
| `home-manager.backupFileExtension` | it moves the file in the way without a word |
| `mkOutOfStoreSymlink`, to change a file without a rebuild | the file is then no longer the one of the commit |
