<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0006. The accessibility target is WCAG 3 at its Editor's Draft of 9 December 2026, contrast by APCA 0.1.9 at ARC Gold with both colour exchange rules, and Lc 45 for focus indicators and graphical objects

- Status: Accepted
- Date: 2026-12-19
- Area: `design`
- Decided by: user

## Context

- ADR 0003 sets WCAG 3 and contrast by APCA, and left their versions and level to pin.
  The brief of the colour language (`.ai-docs/reports/briefs/2026-12-19-colour-language.md`)
  asked them; the user answered on 2026-12-19.
- Read that day at their origin: the WCAG 3 Working Draft of 10 September 2026 and its
  Editor's Draft of 9 December 2026 held the same colour requirements; `apca-w3` 0.1.9
  was its latest release; ARC's published and unpublished drafts were the same Public
  Beta Draft of 12 March 2023.

## Drivers

1. Accessible by default, from principle 21.
2. Current documentation first, from principle 15: the latest dated drafts.
3. Essential only, from principle 10: only the modes the language needs.

Constraint of the user: "even if it's still in beta, we are bleeding-edge"; no
high-contrast mode.

## Options

| Option | Strictness | Latest | Cost |
| --- | --- | --- | --- |
| Status quo: nothing pinned | none | n/a | no check possible |
| Working Draft, ARC Silver | all text by lookup | no | one exchange rule |
| Editor's Draft, ARC Bronze | body text only | yes | none |
| Editor's Draft, ARC Gold, both colour exchange rules (chosen) | all text, disabled, placeholder and logos; floors Lc 45 and 30 | yes | light and dark for Evidence and Product; a reading surface below the brightest element in light mode |

## Decision

- Chosen: WCAG 3 Editor's Draft of 9 December 2026, pinned by its date; `apca-w3`
  0.1.9; ARC Gold, Public Beta Draft of 12 March 2023, with the exchange rules "more
  than one color scheme, at least light and dark mode, with control for user selection
  (persistent), and default of automatic following OS" and "Light mode body-text
  content using the Paper Reading Experience design guidelines"; focus indicators and
  graphical objects at APCA Lc 45 against each adjacent colour until ARC's non-text tests
  leave Research; no high-contrast mode (the user decided).
- Why it wins: the strictest level at the latest drafts, as the user asked, met inside
  the colour language. It loses on cost: two appearances for Evidence and Product.
- Details: `.ai-docs/topics/design.md`, "Accessibility target"; `.ai-docs/craft.md`,
  "Contrast". Exceptions (the user decided, 2026-12-31): the edge of what does not answer
  has Lc 30 to 40 (ADR 0154); the words behind a dialog that stops the work, while it is
  open, have Lc 30 at the most (ADR 0158). And one that the user left to the manager session:
  a line or an edge may have less on one side alone (ADRs 0164 and 0172).

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | accessible | nothing to check against | never |
| Working Draft, Silver | the user's choice | the user chose Gold at the latest draft | the user changes it |
| Editor's Draft, Bronze | accessible | Bronze leaves labels and small text out | never for this audience |
| A high-contrast mode | essential, by the user's decision | "unnecessary" | a platform of Monad's demands it |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The drafts change | pinned by date; read again at each new draft | the next reading of the drafts |
| The `apca-w3` licence names web content only | the user stated on 2026-12-19 that it covers the other uses, and keeps APCA in any case (the user decided) | none: a legal question, for the user |
| ARC's content minimum differs between its pages, 18 px and 16 px | the stricter, 18 px, until a type brief settles it | the type brief |
| Values depend on fonts not yet qualified | the strictest use with the four families until the Font Weight Test | the type brief |

## Confirmation

- Once tokens exist: a unit test of every text pair, graphical object and focus
  indicator against these values (principle 21). None before.

## Critique

- `.ai-docs/reports/briefs/2026-12-19-colour-language.md`, "Independent critique":
  findings 4, 5, 6 and 7 shaped this target; all accepted.

## Consequences

- Every pair of the colour language is measured by APCA at Gold; Evidence and Product
  are designed in light and dark; Paper White is not the surface under body text in
  light mode.

## Revisit when

- WCAG 3 names its contrast measure; ARC publishes a new draft or Gold values; the
  licence of APCA changes.
