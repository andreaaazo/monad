<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0016. The home is emptied at every boot, except the directories listed

- Status: Accepted
- Date: 2026-12-12
- Area: `modules/users`
- Decided by: user

## Context

The home should be clean at every boot, with only what the user chose to keep.

## Decision

- No directory of the home is persisted until the user lists it, the same on every
  machine, through `monad.persistence.users.<name>.directories` (the user decided).
- Details: `claude_docs/code/modules/users.md`.

## Rejected

| Option | Why not |
| --- | --- |
| The whole home persistent | the user decided: the home is lost at reboot, except the directories the users slice lists |
| A starting list of persisted directories of the home | the user decided: the list starts empty and the user fills it as the need comes |

## Consequences

- Until then the whole home is lost at every reboot.
