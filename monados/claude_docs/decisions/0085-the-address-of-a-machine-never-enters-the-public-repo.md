<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0085. The address of a machine never enters the public repo

- Status: Accepted
- Date: 2026-12-24
- Area: `contracts/host`, `hosts`
- Decided by: the manager session, on the user's delegation ("fai valutare e decidi tu")

## Context

Some machines at a provider have a static address: Hetzner's IPv6, DigitalOcean's own images.
ADR 0069 keeps the data of a deployment in `hosts/<name>/host.nix`, which is public. This ADR
wins on that line for the address. The analysis:
`claude_docs/reports/specs/2026-12-24-the-cloud-role.md`.

## Drivers

1. Private (principle 16): the repo says what a machine is made of, never which machine it is
   (`claude_docs/code/contracts.md`).
2. Reversible (principle 17): Git keeps what it was given.
3. One source, in data (principles 9 and 12).

## Options

| Option | Private | Reversible | In data |
| --- | --- | --- | --- |
| Status quo: nothing says it, nothing forbids it | by chance | by chance | no field |
| Never in the repo | yes | yes | no: typed again at each reinstall |
| In the host, on the owner's yes | ties the machine, its programs and its owner | no | yes |
| In an encrypted secret | yes | yes | yes, but never the first address: a machine is enrolled after its first boot (ADR 0029) |

## Decision

- Chosen: never. A host that states one is refused; DHCP gives it, or the installation takes a
  static one, which stays on the machine.
- The same, for the role `cloud`, for the name of a disk that carries the number of the machine:
  the host names it by its place. The start finds it by the label of its partition, so a place
  that changes later stops only a new installation.
- Why it wins: on drivers 1 and 2; it loses on driver 3, accepted.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | the contract has no rule on it | every address came by DHCP |
| In the host | driver 2 | the history of Git | the address were public anyway, by a name of the owner |
| In a secret | none, but it cannot start | ADR 0029 | the key existed before the first boot |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| It comes in by another way, as a name or a doc | none: read each host that changes | none: a hope |
| The address kept on the machine is lost | the provider's panel shows it | none: a hope |

## Confirmation

- None until the role exists; then C12 of the spec of 2026-12-25, a unit test.

## Critique

- Strongest objection: a static address is typed again at each reinstall. Accepted as the cost,
  and said to who decided.

## Consequences

- The placeholder host has no address.

## Revisit when

- A public service gives the machine a name.
