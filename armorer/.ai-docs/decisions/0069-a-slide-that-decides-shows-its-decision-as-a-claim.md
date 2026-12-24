<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0069. A slide that decides shows its decision as a claim

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- The slide of words was signed on 2026-12-24 as one form for two uses, a method and a decision: a title of 60 px, beside groups whose names are 48. The crit found that the decision, the end of the deck, is its quietest slide: `.ai-docs/reports/crits/2026-12-24-design-systems-composition-of-media.md`, finding 6.

## Drivers

1. In a view one thing rises (ADR 0030), and it is what the slide says.
2. No size the type does not have.
3. A claim is as tall as the lines that prove it (ADR 0032).

## Options

| Option | The decision rises | Sizes | As tall as its proof |
| --- | --- | --- | --- |
| Status quo: a title | no: 60 px beside 48 | those signed | not a claim |
| The decision as a claim of 117 px | yes | those signed: the claim beside two lines | only with two lines of proof |
| A larger title for every slide of words | yes, the method too | one more | not a claim |

## Decision

- Chosen: the decision as a claim (the user decided). A few words, "The timer stays", stand at 117 px at the corner of the claim. Their condition and their reason follow in the label, in the order it always has. It has no node and no line: nothing is measured there.
- A method keeps the title of 60 px.
- Why it wins: on drivers 1 and 2. The proof beside it is two lines.
- Details: `.ai-docs/topics/design/composition.md`, "The route".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | `decision-now-and-tried.png` of the crit | a decision needed more words than a claim holds |
| A larger title | driver 2 | the sizes of the type | the type gained one |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The lower half of the left column stays empty, and the slide says Monad only by its ground | none: accepted | the blind sheet of the second crit: the decision was placed last, and only by its siblings |

## Confirmation

- `check.mjs` and `refuse.py` in the source of `.ai-docs/reports/systems/2026-12-24-composition-of-media-2.md`: a proof of one line, a smaller size and a node are faults.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-composition-of-media.md`, finding 6. The strongest objection stands in part: with its words covered the slide is still a template.

## Consequences

- The slide of words has two forms, and what decides between them is what it says: a method, or a choice.

## Revisit when

- The first real deck shows how many of its slides are of words.
