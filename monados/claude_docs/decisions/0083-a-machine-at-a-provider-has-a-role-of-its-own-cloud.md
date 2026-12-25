<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0083. A machine at a provider has a role of its own, cloud, and a new provider is no code

- Status: Accepted
- Date: 2026-12-24
- Area: `roles`
- Decided by: user, who asked for the role; its shape, the manager session on the user's
  delegation

## Context

The user asked for "un nuovo ruolo cloud che serve per le VM/VPS nel cloud", at DigitalOcean,
Hetzner "o altri provider non so tutti", on 2026-12-24. The analysis:
`claude_docs/reports/specs/2026-12-24-the-cloud-role.md`, and the one of 2026-12-25 beside it.

## Drivers

1. Agnostic, a design characteristic: a provider not yet known is a host, not code.
2. Strict (principle 11): what only the home has cannot be written for the cloud.
3. Essential (principle 10).

## Options

| Option | Agnostic | Strict | Essential |
| --- | --- | --- | --- |
| Status quo | no cloud host | – | nothing |
| A role, `cloud` | data only | the USB stick and the sets of disks do not exist there | repeats the switches of the shared slices |
| `server` with a variant | data only | a rule refuses each home setting | one role, two shapes |
| nixpkgs' module of each provider | one for each | DigitalOcean's takes root's keys from the panel, by default, and runs its agent (`digital-ocean-config.nix`, nixpkgs `23bf3288`) | code for each |

## Decision

- Chosen: the role `cloud`, for any provider with a screen console, which ADR 0084 needs. No
  setting, file or option names one.
- Why it wins: on driver 2 over the variant, equal on driver 1. It loses on driver 3, by the
  lines that turn on the slices; types and descriptions come from the slices.
- What the two roles share is the requirements S1 to S14 of the spec of the server role.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | the user's request | no server were in the cloud |
| A variant | driver 2 | a role is a closed list of settings with no default (`claude_docs/code/roles.md`) | the two roles ended with the same settings |
| nixpkgs' modules | drivers 1 and 3 | the table | one provider only, for good |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Two providers differ in more than data | one design of the start, for both | C11 of the spec, on two shapes; the second real provider |

## Confirmation

- None until the role exists; then C1 and C11 of the spec.

## Critique

- Strongest objection: the server spec shares so much that the two roles may end nearly equal.
  Kept as the condition that would make the variant win; the critic found no evidence against
  the role.

## Consequences

- The name `cloud` is written in the hosts of forks.

## Revisit when

- The settings of the two roles are the same once both exist.
