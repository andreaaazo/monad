<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0100. The cover of a page with a result shows the result, with its sample and conditions

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- Its number was 0040 until 2026-12-24, when it met the default branch.
- The type foundations show two covers of one benchmark: one raises the words "in half the time", 92 px, with no value in view; the other shows 7.34 s and 15 s beside their proofs. Only a result may be raised (ADR 0094), and a cover travels alone in a feed. The crit asked which stays (`.ai-docs/reports/crits/2026-12-24-design-systems-type-foundations.md`, findings 2 and 3).
- The brief of the type foundations asks each claim for its sample, conditions, limits and method, in every render. A proof on a cover has two lines, since 56 px there are 18 where it is seen. This ADR wins on criterion 4 of that brief, for covers only.

## Drivers

1. The proposition: the proof is as easy to read as the claim (ADR 0030).
2. Read at 390 px wide, where a feed shows a cover: no text under 18 px (ADR 0031).
3. The strength of the headline.

## Options

| Option | The proof | Read in a feed | Headline |
| --- | --- | --- | --- |
| Status quo: the title alone says the result | none | yes | strong |
| The result, with sample and conditions (chosen) | the shortest that can be checked | yes | a value |
| A neutral title, such as "Boot benchmark" | nothing to prove | yes | weak |
| One value, with the whole proof | whole, and the comparison is lost | four lines or more | a value |

## Decision

- Chosen (the user decided): the cover of a page with a result shows the value, with the one it is compared with, never a title that states a result. Each proof says its own sample; the conditions are said once on the cover. Limits and method are on the page that the cover leads to. A cover of a title alone is for a page with no result.
- Why it wins: drivers 1 and 2. It loses on driver 3, accepted: the value is the headline.
- Details: `.ai-docs/topics/design/type.md`, "The route".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | `covers-390.png` of the crit, below | a title could carry its proof |
| A neutral title | driver 3, and it hides the result | not rendered | the page had no result |
| One value, whole proof | the comparison, and driver 2 | the proof of the network takes four lines of 512 px | a feed showed covers larger |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A cover shared alone hides a limit that changes its meaning | a condition that changes the meaning, such as "virtual machine", is on the cover | read at each cover |

## Confirmation

- None automated yet: the audit of the pages refuses a claim with no proof, and does not read its words. The cover is read at the sign-off of each.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-type-foundations.md`, A1, A3 and B7: both critics found the two faults, one from the picture and one from the words.

## Consequences

- The cover of the boot benchmark is made again: "15 s" says its three boots.
- The composition gives that cover its form since (the user decided, ADRs 0063 and 0070): the claim is the difference, and the two values stand on their levels.

## Revisit when

- The brief of composition decides what a cover holds.
