<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0101. A claim is measured on the lines beside it, and a proof of one line makes no claim

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- Its number was 0041 until 2026-12-24, when it met the default branch.
- ADR 0096 gives a claim the size of a proof of two, three or four lines, and names it by that number. The prototype read the number and never the lines, so that "Median of 5 silences." on one line, with text at 200%, stood beside a claim three times as tall. The crit named it its strongest finding, and asked for a rule for a proof of one line. The analysis: `.ai-docs/reports/systems/2026-12-24-type-foundations.md`.

## Drivers

1. A claim is never taller than its proof, everywhere (ADR 0094).
2. The words are fixed before the size (ADR 0094).
3. No silent fallback (principle 11).

## Options

| Option | Never taller | Words first | Nothing silent |
| --- | --- | --- | --- |
| Status quo: the size of the name, whatever the lines | no: 81 px over 26 | yes | no |
| The least of the step and of the lines that are there; one line makes no claim (chosen) | yes: 149 renders, one miss already accepted | yes | yes: the check refuses it |
| The same, and a claim shrinks to one line | yes | yes | no: 19 px beside 18 is a second style that nobody can tell from the first |
| The same, and a proof is broken into two lines to earn a claim | yes | no: the size decides the lines | yes |

## Decision

- Chosen (the user decided on the proof of one line): beside its proof, a claim takes the least of its step and of the real height of the proof. The step is still chosen by the lines, and says how large the claim may be.
- On a narrow window, where the proof stands under the claim, a proof is at most 28 rem wide, and the claim takes the height of two lines at most, and the inner width of the window.
- A value whose proof has one line is `data` or text, never a claim. Whoever writes adds a condition only when it is true and useful.
- Why it wins: it is the only one that meets the three drivers. It loses on loudness: a short result is never large.
- Details: `.ai-docs/topics/design/type.md`, "The route"; that "a narrow window, where the proof stands under the claim" is one under 56 rem: ADR 0159; the audit in CI, for the page to copy alone, and its words by no test: `.ai-docs/code/tokens/tests.md`, `texts_test.go`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 3 | `short-proof-200.png` of the crit | never |
| Shrink to one line | driver 3 | 18.7 px at 1440, in the audit | the text had another face |
| Break the proof in two | driver 2 | none rendered | never: ADR 0094 |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A browser with no container units draws the step, and may pass the proof | the step is right for the lines it is named by | the audit refuses a step with fewer lines than its name |
| A claim measured on its box prints as an empty slide | on a slide and a cover, print takes the step and not the box | seen: the PDF equals the screen; no test yet |
| Words are added to earn a claim | the check of the words refuses what is in no source | `copycheck.py` of the report; until it runs in CI, a hope |

## Confirmation

- None automated yet: the fourth increment of the plan takes the audit, which refused a claim too tall, a proof of one line, and two claims of one pair with two sizes, each put in on purpose.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-type-foundations.md`, B1, accepted: the critic made a page of its own, and its claim stood 81.2 px over a proof of 26.2. No critic read this form: it is the fix of a crit "ready with fixes", which asks no new one (ADR 0016).

## Consequences

- With the substitute font a claim is up to 3% shorter than its proof, since the capitals of that font are lower; never taller.

## Revisit when

- The style sheet is built for a target with no container units, such as Qt.
