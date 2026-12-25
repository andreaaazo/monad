<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0084. A cloud server waits for its owner, who unlocks it on the provider's console

- Status: Accepted
- Date: 2026-12-24
- Area: `modules/disks`, `roles`
- Decided by: the manager session, on the user's delegation ("fai valutare e decidi tu")

## Context

ADR 0037 opens a server with a key on a USB stick; a machine at a provider has no USB port.
This ADR holds for the role `cloud` alone, 0037 for the server at home. The analysis:
`claude_docs/reports/specs/2026-12-25-the-cloud-role.md`.

## Drivers

1. Secure and private (principle 16): a copy of the disk opens no data.
2. Agnostic: any provider.
3. Essential (principle 10).

Some hours stopped are accepted, not yet by the user.

## Options

| Option | Secure | Agnostic | Essential |
| --- | --- | --- | --- |
| Status quo: no way without the stick, so no encryption | each copy is readable | yes | nothing |
| The passphrase on the provider's console | watched only by the provider, or who enters its panel; no port open | both have one that needs no network (their docs) | the prompt of today |
| The passphrase over the network | with no TPM, an identity on the clear part, by which a copy holder on the path passes for the machine | an address before the disk | a network before the disk |
| A key from another machine | nothing in a copy | yes | a second server always on |
| TPM2 | nothing in a copy | Hetzner Cloud has none (its FAQ) | one chip |

## Decision

- Chosen: the console. The machine waits with no limit, of time or of wrong passphrases. It
  restarts by itself only after a fault, and then waits.
- The installation makes the passphrase, of letters on the same key of every layout, as strong
  as today's recovery key: DigitalOcean's console mistypes digits (its docs).
- Why it wins: on drivers 1 and 3. It loses on comfort, accepted: 64 letters a restart.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| No encryption | driver 1 | daily backups (Hetzner's docs) | nothing there were private |
| The network | driver 1 | the table | the identity were in a TPM |
| Another machine | driver 3 | none exists | one were always on |
| TPM2 | driver 2 | the table | each had one |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Each copy opens forever with the passphrase of its day, and later ones too (inferred) | a leak means a reinstall | none: a hope |
| Who enters the panel takes it | a second factor on the account | none: a hope |
| It waits unseen | two waits over 12 hours in 90 days reopen this | the journal |

## Confirmation

- None until the role exists; then C7, C8, C13 and C14 of the spec.
- Before the first real machine, the user's own yes, also on the cost.

## Critique

- Strongest objection: over the network, a copy holder passes for the machine. Accepted: the
  console.

## Consequences

- "Back alone after a reboot" in `README.md` is the home server's.

## Revisit when

- A home server is always on, or the waits are too long.
