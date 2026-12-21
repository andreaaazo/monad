<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0025. The resolver defaults to the `evidence` context and to `light`, which yields to the reader's choice, then to the system's

- Status: Accepted
- Date: 2026-12-21
- Area: `design`
- Decided by: user

## Context

- The resolver document of the colour foundations gives each of its two modifiers a default, `evidence` and `light`. No decision named either: "What is supported" said only that the theme follows the system. A test would have compared the file with itself. Found by the critic of the stopped second review of `.ai-docs/reports/designs/2026-12-21-colour-token-source-and-resolver-2.md`.
- A default here is the context an input takes when the caller gives none (DTCG Resolver 2025.10, "Input validation").

## Drivers

1. The meaning of a published modifier is a decision, never an accident of a file (principles 9 and 17).
2. No silent fallback (principles 3 and 11).

## Options

| Option | A decision | No silent fallback |
| --- | --- | --- |
| Status quo: the defaults only in the resolver document | no | silent |
| `evidence` and `light` as defaults, `light` last in a stated order (chosen) | yes | declared as data, signed and tested |
| No default: every caller states theme and context | yes | strictest: a missing input is an error |

## Decision

- Chosen (the user decided):
  - the context defaults to `evidence`;
  - the theme is, in this order, the reader's explicit choice, the preference of the operating system, then `light`, a technical fallback only.
- `light` as a fallback says nothing of the first appearance of Product, which stays to be tested.
- Named as the user's decision: no default at all would hold principle 11 to the letter.
- Details: `.ai-docs/topics/design.md`, "What is supported".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | no decision or signed report named a default | — |
| No default | the user's choice | the answer of 2026-12-21 | a caller were found to rely on the default without knowing it |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| An output hard-codes `light` and ignores the system | the order is the contract of each output | the test of the CSS in each combination of choice and system preference, with the increment that generates it |

## Confirmation

- The test of the token source: its modifiers and their defaults as literals, and a resolution with no input equal to `light` with `evidence`.

## Critique

- `.ai-docs/reports/reviews/2026-12-22-design-dtcg-mechanism.md`: ready with fixes. The strongest objection, finding 3: a set placed after the theme in the resolver document undoes the theme in silence, whatever its default. The reader refuses that order. No finding is against the defaults or their order.

## Consequences

- The description of the modifier `theme` in the resolver document names the fallback when the token source enters `armorer/tokens/`.

## Revisit when

- The test of the first appearance of Product.
