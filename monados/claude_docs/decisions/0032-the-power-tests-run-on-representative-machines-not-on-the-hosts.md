<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0032. The power tests run on representative machines, not on the hosts

- Status: Accepted
- Date: 2026-12-20
- Area: `modules/power`, `tests`
- Decided by: user

## Context

- The unit tests of power hold TLP's settings word for word on a few machines. Each round of
  critics found one more fact they never vary, whose condition passed every test: the
  maker, hibernation, `cppc`, the cards, Wi-Fi, the form.
- `vader`, the only host, is a placeholder with the report of a virtual machine (ADR 0008).
  Analysis: `claude_docs/reports/reviews/2026-12-20-changes-4.md`, finding 1.

## Drivers

1. A condition that changes what a supported machine gets turns a test red, before the merge
   (principle 4).
2. The tests do not depend on `hosts/` (`claude_docs/code/tests.md`, "never from `hosts/`").
3. Machines a deployment can have: "realistic combinations and significant edge cases", the
   owner's words.

## Options

| Option | Driver 1 | Driver 2 | Driver 3 |
| --- | --- | --- | --- |
| Status quo, one fact more each round | no end | yes | yes |
| Representative machines, `vader`'s values among them | most | yes | yes |
| The desktop copies `vader`'s role | `vader`'s values only | yes | yes |
| Every pair of facts, about eight machines | each pair | yes | no |
| The product of every fact | all listed | yes | no |

## Decision

- Chosen: representative machines, laptops and desktops, physical and virtual, of both
  makers, with the settings `saving` and `fast`, and the edge cases that matter.
- `vader`'s present values are one of them, written in the test, never read from its host.
- Why it wins: drivers 1 and 3; slower unit tests, accepted by the owner.
- The limit: no full product; each machine is one a deployment can have, or an edge case
  named in the doc.
- Details: `claude_docs/code/modules/power.md`.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| Status quo | driver 1 | - |
| The desktop copies `vader`'s role | driver 1: a virtual machine, or a laptop, is missed | `vader` were the only machine ever |
| Every pair of facts | driver 3: pairs no deployment has | the faults came from crossed facts |
| The product of every fact | driver 3, and two to three times the time | the facts were few |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A fact no machine varies still passes | the mutation trial of `/implementa` at the full level | none in CI: a step of the skill |
| The unit tests grow slow | the limit above | nix-unit: 30 to 34 s on `main`, 30 to 31 s here |
| The copy of `vader` drifts from its host | accepted: one representative machine, not `vader`'s test | none; a real host gets its own test |

## Confirmation

- A fault on a fact the machines vary, seen to fail in the mutation trial.

## Critique

- `claude_docs/reports/reviews/2026-12-20-changes-5.md`, A2 and B2: the copy of `vader`
  drifts from its host, a risk the ADR did not name.

## Consequences

- When a real host exists, it gets a regression test of its own, with its values.

## Revisit when

- A real host joins `hosts/`, or the time of `test:unit` matters.
