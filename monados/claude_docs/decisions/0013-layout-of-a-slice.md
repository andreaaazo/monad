<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0013. The layout of a slice: an index, a schema, one file per topic

- Status: Accepted
- Date: 2026-12-12
- Area: `modules`
- Decided by: user

## Context

Two layouts of a slice lived side by side, and the name of a file did not say where a
setting is.

## Decision

- `default.nix` lists the imports and nothing else, as in `core/`, `modules/` and
  `roles/`; `options.nix` is the schema (the user decided).
- Every topic is one file, named after the topic and not the program (`wifi.nix`, not
  `iwd.nix`), also when it holds one setting (the user decided).
- The slices sit side by side in `modules/`, with no folders that group them.
- Details: `claude_docs/code/modules.md`.

## Rejected

| Option | Why not |
| --- | --- |
| A whole slice in its `default.nix` | two layouts lived side by side; now one file per topic everywhere, also when a file holds one setting |
| The options of a slice in its `default.nix` | the usual way in nixpkgs, but in `core/`, `modules/` and `roles/` it already lists imports only, and its name does not say that the schema is there |
| Folders to group the slices in `modules/` | not needed with fifteen slices |

## Consequences

- Removing a topic deletes one file and one import.
