<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0010. The reference of the options is generated Markdown, and nothing else

- Status: Accepted
- Date: 2026-12-11
- Area: `docs`
- Decided by: user

## Context

Every `monad.*` option needs a reference that stays in line with its schema. The usual
NixOS way to install a man page links `/share/man` and pulls in the `-man` outputs of
about 30 packages (about 9 MiB, about 4000 pages); pointing mandoc's `man.conf` at our
page alone works but adds machinery.

## Decision

- `docs/options.md` is generated from the descriptions by `docs/default.nix`, committed,
  and checked by `docs:check`.
- No man page on the machines (the user decided: Markdown only for now).
- Details: `claude_docs/code/docs.md`.

## Rejected

| Option | Why not |
| --- | --- |
| A man page on the machines | brings the documentation of other packages, or extra machinery; not needed now |
| `docs/default.nix` outside `docs/` | one small file: it would need a folder of its own, or logic in the composition root |
