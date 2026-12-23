<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0061. An installer that finds no key of the maker goes on with Secure Boot off, on a yes

- Status: Accepted
- Date: 2026-12-22
- Area: `installer/program`
- Decided by: user

## Context

ADR 0046 keeps from ADR 0031 the line "stops on an empty db or dbx": a firmware in Setup
Mode that lost its maker's keys would trust monadOS alone, and Windows or a card may not
start. A firmware that never had them, as that of a virtual machine, would then never
install, against R5 and R6 of `claude_docs/reports/specs/2026-12-19-secure-boot.md`. This
ADR wins on that line alone.

## Drivers

1. Resilient, a design characteristic: no PC loses what it started before.
2. The spec: R5, on with Secure Boot off only on a yes; R6, a PC without Secure Boot
   installs as today.

## Options

| Option | 1. Resilient | 2. The spec |
| --- | --- | --- |
| Always stop (ADR 0046) | no key enrolled | a firmware with no factory keys never installs |
| The steps, then on only on a yes | no key enrolled | both hold |
| Enroll ours alone | Windows or a card may not start | R5 not asked |

## Decision

- Chosen: the installer says how to restore the factory keys and delete the PK, then asks
  whether to install with Secure Boot off; a no stops it before the erase.
- Why it wins: it enrolls nothing either way, and refuses no PC.
- With the keys of another monadOS there too, in Setup Mode, it stops, as ADR 0046.
- Details: `claude_docs/code/installer.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Always stop | the spec | OVMF without `dbDefault` (trial) | every firmware had factory keys |
| Enroll ours alone | Resilient | ADR 0031, an emptied db | the PC started monadOS alone |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| a person says yes and wanted Secure Boot | the steps come first; the keys can be enrolled later (ADR 0052) | Go unit test of the text |

## Confirmation

- `TestInstallLeavesSecureBootOffOnlyOnAYes` fails when an empty dbx stops without asking,
  goes on without a yes, or enrolls a key.

## Critique

- `claude_docs/reports/reviews/2026-12-22-changes-8.md`, finding 1: whoever says yes was sent
  to a command that enrolls our keys alone, the option rejected here. ADR 0052 answers it.

## Consequences

- An empty db or dbx is no longer a hard stop: the person answers for it.

## Revisit when

- The installer enrolls the keys of the maker by itself.
