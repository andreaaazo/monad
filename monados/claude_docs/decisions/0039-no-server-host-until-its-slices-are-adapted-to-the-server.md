<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0039. No server host until boot, network and users are adapted to the server; its disks touch only the disks slice

- Status: Superseded by 0117
- Date: 2026-12-19
- Area: `roles`
- Decided by: user

## Context

The disks empty `/` at every boot, so they need persistence (`modules/disks/layout.nix:154`),
which needs fixed users and `systemd-resolved` (`modules/persistence/etc.nix:13-22`);
booting needs GRUB. Those slices are shaped for the workstation: Wi-Fi, Plymouth, no
remote access. The analysis:
`claude_docs/reports/designs/2026-12-19-the-disks-of-the-server.md`. Remote access is a
spec of its own ("Spec a parte (Recommended)"); asked how to proceed, the user answered
"Prima allora adattiamo le slices e poi facciamo il server", on 2026-12-19.

## Drivers

1. Essential, principle 10: nothing on a server it does not use.
2. Modular, principle 1: each slice adapted by its own design.

## Options

| Option | Essential | Modular |
| --- | --- | --- |
| Status quo: the role empty | yes | yes; no server host |
| The slices as they are | Wi-Fi and Plymouth on a server | yes |
| Adapted in the design of the disks | yes | one design across four slices |
| Their specs first; the disks alone now | yes | yes |

## Decision

- Chosen: the increments of the disks touch only `modules/disks/`, tested by its own VM
  tests; the server role, GRUB on every ESP, the installer and a server in `test:iso`
  wait for the specs of remote access, network, boot and users for the server.
- Why it wins: on both drivers; it loses time to a first server, accepted by the owner.
- Details: the design above, "Non-goals" and "Plan".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| As they are | driver 1 | the workstation's slices | a server were needed before those specs |
| Adapted here | driver 2 | four slices in one design | the slices needed one change each |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The layout is tested apart from a real server host | the VM tests of the slice | `test:iso` with a server, once the role exists |

## Confirmation

- None: an order of work; `roles/server.nix` stays empty until those specs.

## Critique

- `claude_docs/reports/reviews/2026-12-20-design-the-disks-of-the-server.md`: no finding
  against the order; finding 9 leaves the ESPs to the boot slice's design, as this ADR
  does.

## Consequences

- Next specs: remote access, then network, boot and users for the server.

## Revisit when

- Those specs are done.
