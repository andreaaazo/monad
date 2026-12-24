<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0093. The styles of the type keep the known names for common text, and add two roles, claim and proof

- Status: Accepted
- Date: 2026-12-23
- Area: `design`
- Decided by: user

## Context

- Its number was 0033 until 2026-12-24, when it met the default branch.
- The route of the type (ADR 0032) ties the size of a claim to the lines that prove it, and gives names and tasks a fixed step. No style has a name yet, and the brief of the foundations needs the principle that names them. The analysis: `.ai-docs/reports/research/2026-12-23-landscape-type-foundations.md`, findings 1 and 2.

## Drivers

1. The rule of the route is seen by who writes a page: a claim asks for its proof (ADR 0032).
2. Essential only, from principle 10: few names to learn.
3. Completeness: each size of ADR 0031 and ADR 0032, and the tables, have a name.

Constraint: token names say the role (ADR 0009).

## Options

| Option | A claim asks for its proof | Names to learn | Covers every text |
| --- | --- | --- | --- |
| Status quo: no names | no | none, and each page chooses | no |
| A mix: known names, plus claim and proof (chosen) | yes, in the name | two | yes, once the foundations list them |
| By what a text states: claim, name, proof, control, voice, code | yes, in the name | all | not as drafted: the 12 px text and the tables have none |
| By level: display, title, body, label, caption | no: the rule would live elsewhere | none | yes |

## Decision

- Chosen: the mix. Text that every system has keeps the name everyone knows, such as title, body, label, data and code. Claim and proof are the two names of Armorer.
- Why it wins: it puts the rule of the route in the names at the cost of two words. It loses in purity: a level and a statement live in one list. Accepted by the user.
- The list of the names, and their values, are left to the foundations.
- Details: `.ai-docs/topics/design/type.md`, "The roles".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 3 | the pages of the route name their styles one by one | never |
| By what a text states | drivers 2 and 3 | finding 6 of the critique: no name for the 12 px text nor for the tables | the common names misled who writes |
| By level | driver 1 | none of the 16 systems read ties a size to the length of the text beside it | the route lost its claims |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Claim is used as a large title, with no proof | a claim exists only with its proof | a check that refuses a claim with no proof (ADR 0032) |
| Proof is used as another word for body | the foundations say where each one is used, or join them | their sign-off, on renders |

## Confirmation

- None yet: the tokens of the type do not exist. Once they do, a test that each style has one name and each claim its proof.

## Critique

- `.ai-docs/reports/research/2026-12-23-landscape-type-foundations.md`, "Independent critique", finding 6, accepted: the draft recommended names by statement, and its list left out the 12 px text and the tables. The critic brought the mix as the strongest answer left out.

## Consequences

- The next brief starts from this principle; `/sistema-progetta` writes the list.

## Revisit when

- The foundations find a text that neither list can name.
