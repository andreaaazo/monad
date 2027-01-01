<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0095. On a server the project writes the whole start on every disk, with no menu of NixOS

- Status: Accepted (0231)
- Date: 2026-12-25
- Area: `modules/boot`
- Decided by: the session `manager-sessioni-claude`, which the user delegated; **to be confirmed by
  the user in person**

## Context

- ADR 0045, "Decision": "NixOS writes the menu"; ADR 0048: "NixOS's menu stays as NixOS writes it".
  Both are of the user, for a workstation: one disk that starts, and the look of the menu (ADR 0030).
  They stay whole for a workstation; this ADR wins on those two lines for a server and the cloud.
- What changed: a server starts from any of its disks, one of them dead (H1, H2), tries a new version
  once, and has no screen.
- Analysis: `claude_docs/reports/designs/2026-12-25-the-start-of-the-server-and-the-cloud.md`, choice 1.

## Drivers

1. Resilient, a design characteristic: a dead disk stops neither an update nor a start.
2. Essential (principle 10): nothing for a screen that is not there.
3. Native first (principle 8).

## Options

| Option | 1. Resilient | 2. Essential | 3. Native |
| --- | --- | --- | --- |
| Status quo: one partition | dies with its disk | – | yes |
| `mirroredBoots` | a dead one stops the later ones (`grub.nix`, `set -e`) | a theme, Perl | whole |
| NixOS's menu in memory, sealed, then copied to each disk | yes (inferred) | the same, and three versions in memory at each update | the menu |
| Our signed slots alone | yes (tried in QEMU, Secure Boot on) | 112 MiB less (measured) | NixOS's hook for it |

## Decision

- Chosen: our signed slots alone, by `boot.loader.external.installHook`. Each disk holds GRUB, the
  version that starts and the one before. GRUB reads every disk, starts the newest, and goes on by
  itself to the next copy when one does not load.
- Why it wins: on drivers 1 and 2. It loses on 3, accepted: the menu is ours, two versions long.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | H1 | a server had one disk |
| `mirroredBoots` | driver 1 | a fixed list, stopped by its first fault | nixpkgs went past a dead one |
| The menu in memory | driver 2 | Perl and a theme on a machine with no screen | the user wants NixOS's menu on servers too |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A firmware shows GRUB its own disk alone, and that one is old | the entry of a disk not in line is removed | the slice test reads the entries; the firmware, a hope |

## Confirmation

- None yet: the slice test `boot-server` and `test-seal`, with increment 1.

## Critique

- Two critics: the unit that brings a disk in line signed the version that runs, so it made a trial
  permanent. Accepted: it copies, and never signs.

## Consequences

- No Perl on a server. The menu shows two versions, not three.

## Revisit when

- The user does not confirm it: the menu in memory respects both ADRs. Going back costs `confirm.nix` and
  `grub/server.cfg`, about 120 lines with their tests.
