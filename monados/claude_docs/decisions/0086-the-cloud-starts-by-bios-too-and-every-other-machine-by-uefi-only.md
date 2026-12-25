<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0086. The cloud starts by BIOS too, and every other machine by UEFI only

- Status: Accepted
- Date: 2026-12-24
- Area: `modules/boot`
- Decided by: the manager session, on the user's delegation; the user asked in person for the
  Droplets of DigitalOcean

## Context

`claude_docs/code/modules/boot.md` says "UEFI only (the user decided)", which stays true for
every machine but one of the role `cloud`. The user named "Droplets di Digital Ocean o Hetzner"
on 2026-12-24. The analysis: `claude_docs/reports/specs/2026-12-24-the-cloud-role.md`.

## Drivers

1. Agnostic: the providers the user named, and those not yet known.
2. Essential (principle 10): `modules/boot` is a critical part.

## Options

| Option | Agnostic | Essential |
| --- | --- | --- |
| Status quo: UEFI only | no custom image of DigitalOcean: "UEFI boot is not supported" (its docs) | nothing new |
| UEFI, then BIOS, for the cloud alone | both | a second way to start, in one role |
| BIOS for every machine | both | a way no PC here needs |

## Decision

- Chosen: UEFI in the first increment, BIOS in the second, for the cloud alone. The start is
  designed once, with the one of the server at home.
- Why it wins: on driver 1; it loses on driver 2, held to one role.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | the table | the design showed that BIOS needs code outside the start and the disks |
| For every machine | driver 2 | every PC of the project starts by UEFI | an old PC joined |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| DigitalOcean's own images start another way (not verified) | the hardware report says how | the first real machine |
| BIOS checks no signature | none: Hetzner Cloud has no Secure Boot either | none |

## Confirmation

- None until the second increment; then C2 and C11 of the spec, on a machine by BIOS.

## Critique

- Strongest objection: the limit is of custom images alone, and the draft gave it to every
  Droplet. Accepted: the spec says so, and what is not verified.

## Consequences

- One more long test, of a machine by BIOS.

## Revisit when

- DigitalOcean starts by UEFI, or the design fails the first kill criterion of the spec.
