<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0003. A role passes its settings to the modules, and takes their types

- Status: Accepted
- Date: 2026-12-11
- Area: `roles`
- Decided by: Claude, approved by user

## Context

A setting of the workstation is used by one slice: its type must be written once, and a
module must not depend on a role.

## Decision

- A role maps its settings to `monad.<slice>.*`; a module never reads a role.
- The role takes the type and the description from the option of the module, `inherit
  (options.monad.disks.main) type description;`, as nixpkgs does.
- Details: `claude_docs/code/roles.md`.

## Rejected

| Option | Why not |
| --- | --- |
| The disks slice reading `monad.host.role.workstation` | a module never reads a role; the role sets `monad.disks.*` |
| The `disk` type written again in the role | two copies of one type; the role takes it from `options.monad.disks` |
