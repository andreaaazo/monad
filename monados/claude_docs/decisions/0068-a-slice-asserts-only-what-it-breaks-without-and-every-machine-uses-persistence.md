<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0068. A slice asserts only what it breaks without, and every machine uses persistence

- Status: Accepted
- Date: 2026-12-23
- Area: `modules`
- Decided by: user

## Context

- `claude_docs/code/modules.md` asked each slice to assert every slice it uses, so `nix` and
  `audio` refused a machine without a person, though they work there.
- The user asked for the rule "uno slice pretende solo ciò senza cui si rompe, e usa il resto
  se c'è", and at first that `users`, `boot` and `secrets` ask that their files survive a
  reboot, not that persistence is on. Told what such a check cannot see, the user kept their
  assertions: "tanto tutti utilizzando impermanence", on 2026-12-23.
- The analysis: `claude_docs/reports/designs/2026-12-23-the-dependencies-between-the-slices.md`.

## Drivers

1. Resilient: a machine that empties `/` never loses its password or its keys in silence.
2. Essential, principle 10: nothing for a machine nobody plans.
3. Modular, principle 1: a slice asserts the fact it needs, not the slice that gives it.

## Options

| Option | Resilient | Essential | Modular |
| --- | --- | --- | --- |
| Status quo: assert every slice used | yes | refuses machines that work | no |
| Only what it breaks without; persistence by name | yes | yes | but for persistence |
| Only what it breaks without; a fact of persistence | a script that empties `/` passes (reproduced) | an option for no machine | yes |

## Decision

- Chosen: a slice asserts only what it breaks without, or without which it does nothing, and
  uses the rest while it is on. Every machine uses persistence, so a slice that empties `/`,
  or that breaks when a reboot loses its files, asserts `monad.persistence.enable`.
- So `nix` and `audio` stop asking for `users`; `home` keeps `users` and `keyboard`; `users`,
  `boot`, `secrets` and `disks` keep persistence.
- Why it wins: drivers 1 and 2. It loses on driver 3 for persistence, accepted by the user:
  the better practice, the fact, would serve no machine.
- Details: `claude_docs/code/modules.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 2 | `nix` updates from GitHub, not from the repo of the person | never |
| A fact of persistence | drivers 1 and 2 | the trial of the design | a machine kept its `/` |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A role forgets the person, and the volumes are lost | the description of the option; `home` refuses it | `testNeedsTheUsers` of `home` |
| A new slice empties `/` and asserts nothing | `users`, `boot` and `secrets` refuse | their unit tests |

## Confirmation

- `testNeedsPersistence` of `users`, `secrets` and `disks`,
  `testRefusesAMachineWithoutPersistence` of `boot`, and the tests of `nix` and `audio` without
  a person that the design names. Nothing checks the assertions of a new slice but its review.

## Critique

- Strongest objection: the first wording, "only what it breaks without", condemned the
  assertion of `home` on `users`, kept though nothing breaks. Accepted: "or without which it
  does nothing". On the change: no test proved that `nix` and `audio` work without a
  person. Accepted: theirs now do.

## Consequences

- A machine that keeps its `/` still turns persistence on, or changes this decision.

## Revisit when

- A machine that does not use persistence is planned.
