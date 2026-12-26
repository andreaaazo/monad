<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0078. A new version of a server stays only once its owner administers it from another machine

- Status: Accepted
- Date: 2026-12-25
- Area: `roles`, `modules/nix`, `modules/boot`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- A server is updated from afar: a version that breaks the way in, or the start, would
  leave it out of reach.
- The spec: `claude_docs/reports/specs/2026-12-25-the-server-role.md`, S8.

## Drivers

1. Resilient, a design characteristic: the owner can always repair the server.
2. Verified in CI (principle 4), by breaking the way in.
3. Essential (principle 10).

The user starts each update: `system.autoUpgrade` is rejected.

## Options

| Option | Resilient | Verified | Essential |
| --- | --- | --- | --- |
| Status quo | only the screen | nothing to test | yes |
| Confirmed once, by a new login | keeps a broken `sudo`, and a broken start | yes | yes |
| Confirmed once, by a command as administrator | keeps a broken start | yes | one step more |
| Confirmed twice, running and restarted | the owner can repair what stays | yes | the menu and its seal too |

## Decision

- Chosen: until confirmed, a new version is not the one that starts. It runs, and the owner
  confirms it; its first restart starts it once, and the owner confirms it again.
- To confirm: a command as administrator, for the same commit, over a new connection from
  another machine, within 10 minutes (proposed). Otherwise the version before is back alone.
- At home it may restart the server to go back. In the cloud never: it would wait
  closed for its passphrase: what only a restart undoes waits for the one of the owner.
- It ships after the first real server at home, and before the first in the cloud; until
  then an update is made with a screen and a keyboard at hand.
- Why it wins: `root` is locked, so a login without `sudo` repairs nothing, and a broken
  start waits for the next power cut. It loses on Essential: two commands and a restart for
  each update.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | Resilient | no screen from afar | the owner were always beside it |
| A new login | Resilient | `account.nix` locks `root` | `root` could log in |
| One confirmation | Resilient | it says nothing of the next start | no update changed the start |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The restarted version has no way back of its own | the version before ends the trial | none: to design first |
| Nobody confirms a good version | the journal says so | none: a hope |
| A kernel that hangs, or a broken GRUB, which both versions share | off and on; the ISO | none: a written limit |

## Confirmation

- `update-shut-out`; none yet for a restart.

## Critique

- Strongest objection: in the cloud a new kernel is undone only by a restart, which it may
  not make alone. Accepted: there the owner restarts it, and the version before starts.

## Consequences

- Each update of a server ends with a restart, by its owner.

## Revisit when

- Updates start alone.
