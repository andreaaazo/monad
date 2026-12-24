<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0036. A link is ink with an underline: it takes the colour of the text, said by the README and not written in the style sheet

- Status: Accepted
- Date: 2026-12-23
- Area: `design`
- Decided by: user

## Context

- No role says what a link looks like, so it takes the colour of the browser. In dark that is `#9e9eff`, a blue-violet at Lc 54 where text asks 75, beside the violet that must mean one thing.
- The route sets every word in ink (ADR 0007), and the underline is for links only (ADR 0031).
- The analysis: `.ai-docs/reports/crits/2026-12-23-style-sheet.md`, finding 3.

## Drivers

1. Every word can be read in each theme (principle 21).
2. One meaning for the violet, and ink for every word: the brief and the route.
3. Nothing the system does not need yet (principle 10).

## Options

| Option | Read | Ink, one violet | Essential |
| --- | --- | --- | --- |
| Status quo: the colour of the browser | Lc 54 in dark, 80 in light | no | yes |
| `color: inherit` and the underline, said by `README.md` (chosen) | Lc 96 in dark; on any ground, as the words around it | yes | yes: no new role |
| `--color-text-primary` and the underline, the first choice | Lc 96 in dark; Lc 0 inside highlighted words, in every theme | yes | yes: no new role |
| The same, written in the style sheet | the same, with nothing to do for a product | yes | no: the sheet then styles elements, not roles alone |
| A role of its own, with one for a visited link | as designed | as designed | no: no page asks for it yet |

## Decision

- Chosen (the user decided on 2026-12-24): the second row. On 2026-12-23 the user had chosen the third: the review of the code found that a link inside highlighted words, whose ground is that same ink, disappeared with its underline.
- Why it wins: it follows from two choices already signed. It loses on what a product must do by itself, one line, and a visited link looks like any other.
- Details: `.ai-docs/topics/design.md`, "Direction".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 2 | `controls-dark-scale-1.png` of the crit | never |
| `--color-text-primary` | driver 1 | `states.png` beside `.ai-docs/reports/reviews/2026-12-24-style-sheet.md` | no role put ink under words |
| In the style sheet | driver 3 | ADR 0038: the sheet holds the roles | the sheet came to style elements for another reason |
| A role of its own | driver 3 | no product and no page of documentation yet | readers of long documentation needed to see what they had read |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A product forgets the line, and its links stay under the target in dark | `README.md` says it beside the native controls | none: no product yet |
| A link in a list or a menu, with no text around it, is not seen as one | the underline stays | none: for the first page that has one |

## Confirmation

- `tokens/browser_test.go` reads the rule of `README.md` on a link in plain text and on one inside highlighted words, with its underline: it fails with the first choice, and without the underline. The images are in the folder of `.ai-docs/reports/reviews/2026-12-24-implementation-readme-rules.md`.

## Critique

- `.ai-docs/reports/crits/2026-12-23-style-sheet.md`. Both critics found the gap and proposed this form; the strongest objection to it is their own: a visited link no longer looks different. The user accepted it.
- `.ai-docs/reports/reviews/2026-12-24-style-sheet.md`, finding 1: a link inside highlighted words disappeared. It changed the choice.

## Consequences

- The states of a link (hover, focus, pressed) wait for its component.

## Revisit when

- The first page of documentation of Monad, or a study in which readers look for what they have already read.
