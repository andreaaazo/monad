<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0039. The machines update from the branch `stable` on GitHub

- Status: Accepted
- Date: 2026-12-14
- Area: `modules/nix`
- Decided by: user

## Context

A machine must install only a version that passed every test, and the copy of the repo
on it may be on a branch half done.

## Decision

- `programs.nh.flake` is the branch `stable` on GitHub, not the folder of the repo (the
  user decided).
- Updates reach `main` through Renovate and a pull request, and the machines through
  `stable`, within a week.
- `nh os test /persist/monad/monados` tries the folder until the next reboot.
- Details: `claude_docs/code/modules/nix.md`.

## Rejected

| Option | Why not |
| --- | --- |
| `nh os switch` from the folder of the repo | it installs whatever branch is checked out there |
| The machines on `main` | Renovate changes it twice a day, and nothing was installed from it yet |
| Following the last tag | its name changes at every release, so it needs a script |
| Packages one month late, as in Omarchy | fixes too; the tests do that work |
| The stable channel of NixOS | older programs; for a server |
| `system.autoUpgrade` | updates go through Renovate and a pull request; for a server nobody looks after |

## Consequences

- Until the first release that holds its two files, `nh os switch` fails on a new
  machine, and changes nothing.
