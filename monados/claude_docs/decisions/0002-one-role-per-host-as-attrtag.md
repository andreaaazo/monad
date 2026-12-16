<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0002. Exactly one role per host, as an `attrTag`

- Status: Accepted
- Date: 2026-12-11
- Area: `roles`
- Decided by: user

## Context

The disko layout depends on the role, so a host must have exactly one, and the role must
state every setting the machine depends on.

## Decision

- `monad.host.role` is a `lib.types.attrTag`: exactly one key, a declared role. Each
  file of `roles/` adds its own variant.
- No setting of the workstation has a default (the user decided): every one is stated,
  even when it is `null`, `false` or `[ ]`.
- Details: `claude_docs/code/roles.md`.

## Rejected

| Option | Why not |
| --- | --- |
| `role = "workstation"` | `types.coercedTo` cannot merge with other declarations, and a conversion in `mkHost` is logic in the composition root |
| `role.<name>.enable` | allows two roles at once; the disk layout needs exactly one |

## Consequences

- A server host does not evaluate until the server has a layout.
