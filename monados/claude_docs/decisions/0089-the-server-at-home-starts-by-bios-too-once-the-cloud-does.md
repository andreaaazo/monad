<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0089. The server at home starts by BIOS too, once the cloud does

- Status: Accepted (0231)
- Date: 2026-12-25
- Area: `modules/boot`, `installer/iso`
- Decided by: the manager session, which the user had delegated in full; to be confirmed by the
  user, whose choice "UEFI only" it narrows

## Context

- ADR 0086 gives BIOS to the role `cloud` alone, and rejects it "for every machine" until "an old
  PC joined"; this ADR wins on that line for the server.
- What changed: on 2026-12-25 the user asked, in person, for a server «funzionale in ogni caso,
  indipendente dai dischi o da altro». No machine without UEFI is known.
- The analysis: `claude_docs/reports/specs/2026-12-25-the-server-role-on-every-hardware.md`, H18.

## Drivers

1. Agnostic, by the words of the user.
2. Essential (principle 10): `modules/boot` and the ISO are critical parts.
3. The first real server, which nothing here may hold back.

## Options

| Option | Agnostic | Essential | The first server |
| --- | --- | --- | --- |
| Status quo: UEFI only at home | refuses a PC with no UEFI, by name (H14) | nothing new | not held |
| BIOS once the cloud has it, a should | whole, later | an ISO by BIOS, GRUB on every disk, an installation in CI of 32 to 41 minutes (measured on the runs of today) | not held |
| BIOS before the first server | whole, at once | the same, with no start by BIOS to reuse | held (inferred) |

## Decision

- Chosen: BIOS once the cloud has it. Until then the installer refuses such a PC before it erases a
  disk, and says why.
- The format keeps, from the first server on, the room that a start by BIOS wants on each disk, so
  no server is formatted again.
- Why it wins: on driver 1 over the status quo, on driver 3 over the last. It loses on driver 2,
  accepted: the cloud pays for the start, which is drawn once.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | the words of the user | the user confirms "UEFI only" for the server too |
| Before the first server | driver 3 | no known machine needs it | the real machine has no UEFI |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A server by BIOS has no Secure Boot | the installer says so | H18 |
| An ISO by BIOS wants Perl, which our profile refuses (`claude_docs/code/installer.md`) | to design | none yet: a hope |
| The room before the first partition is too small | the design of step 1 sets it | not verified |

## Confirmation

- None until H18 ships; then an installation by BIOS in CI.

## Critique

- The critic of the spec read the choice and its options, and found it rightly put to the user. Its
  objection: S15 let no system differ by its way to start. Accepted: S15 now allows it.

## Revisit when

- The user confirms or refuses it; the design of the cloud's start fails on BIOS.
