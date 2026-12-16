<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0054. One ISO that installs every host without a network

- Status: Accepted
- Date: 2026-12-14
- Area: `installer`
- Decided by: user

## Context

The installation must install what was tested, on any machine, with or without a
network.

## Decision

- One ISO holds the system of a reference machine whole, and installs every host, new or
  not, without a network (the user decided).
- The ISO has no Wi-Fi (the user decided).
- It is compressed with `xz`, to stay under the 2 GiB of a file of a GitHub release.
- Details: `claude_docs/code/installer.md`.

## Rejected

| Option | Why not |
| --- | --- |
| `image.repart` for the installer image | a cleaner one, with a real GPT, but it does not build on Ubuntu, which blocks the user namespaces it needs; for Secure Boot |
| The system downloaded by the ISO, with the 430 MiB of before | it needs a network, and another commit of the repo could give another system (the user decided) |
| Two ISOs, one small with a network and one that has everything | two things to build and to test; the second one does both (the user decided) |
| A copy of each host in the ISO | a new host would not install; what every host shares is there, and the rest is built in seconds |
| `zstd` for the ISO | with the whole system inside it does not fit in the 2 GiB of a file of a GitHub release |
| `services.lvm.enable = false` | its package holds the rules cryptsetup needs |

## Consequences

- The ISO weighs about 1960 MiB, with about 80 MiB left under the limit of GitHub.
