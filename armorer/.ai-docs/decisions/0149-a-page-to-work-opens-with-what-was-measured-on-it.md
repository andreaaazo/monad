<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0149. A page to work opens with what was measured on it

- Status: Accepted
- Date: 2026-12-26
- Area: `design`
- Decided by: the manager session, on the user's explicit delegation of 2026-12-26

## Context

- Two crits found the same: with its name covered, a tool of Armorer at rest is a careful grey table that could be anybody's (finding 4 of `.ai-docs/reports/crits/2026-12-26-design-systems-space-and-shape-rules.md`, finding 10 of `.ai-docs/reports/crits/2026-12-26-design-systems-space-and-shape-rules-2.md`).
- The one form a stranger would know, a claim that ends half a line from its proof, closed by the node, was only on the pages that prove. The first line of a tool was one word, "Files".

## Drivers

1. The page is known with its name covered, from principle 20 and the signed route (ADR 0082).
2. In a page to work the work comes first: the list does not go down for a sentence, and no row moves under a finger.
3. A claim is measured, never made to fill a place, from the brief.

## Options

| Option | Known | The list stays | Always true |
| --- | --- | --- | --- |
| Status quo: the title is a word, and the node is in the pane | no, by two crits | yes | yes |
| The title is the measure, with its proof half a line from it (chosen) | yes, by the crit; not tried with people | yes: the first row at the same place at 1440 and at 390 | only with the rules below |
| The same, with the proof over the list on a phone too | yes | no: 120 px lower at 390 | the same |

## Decision

- Chosen, for a page to work (ADR 0145):
  - **its title is what was measured on it,** "24 files", and its proof stands half a line from it, closed by the node. The node leaves the pane beside it, since it is once in a view (ADR 0142);
  - **where the proof does not stand beside the title,** as at 390 px, the title stays "24 files", with the button on its row, and the proof with the node goes back to the pane;
  - **the number is always true.** With a filter it says "2 of 24", with the size of those two, and "files" is there for who listens, since on a phone the whole words take two lines; the list does not move while one types; with nothing found it says what was looked for and how to see all; empty has words of its own; while it is read the title is "Reading", and how many are read stands beside it where there is room. The sentence with the node is there only when it holds for every file: when one does not match, there is no node, and the sentence says which, with the sign of an error, over the list on a phone too;
  - **a row never moves under the finger.** The end of the reading moves nothing. The one sentence that takes room over the list is the error on a phone: when it comes, at the end of the reading or later, the page scrolls by as much as the list went down, so what is under the pointer, or has the focus in sight, or else the first row in sight, stays where it was. The title and "Add a face", over the sentence, go up, and in their place comes the sentence, which does nothing when it is touched. The focus stays on it, and the title, which is the one part read aloud when it changes, says the error once;
  - **it is never left to the browser:** the page turns `overflow-anchor` off, does the scroll itself, makes itself longer when it is too short to scroll, and keeps the place of the scroll bar from the start;
  - **only when there is a real measure.** None is made up to fill the place: the settings have none, and keep their title.
- Why it wins: it alone meets the first two drivers, and it uses no form that is not already signed.
- Details: `.ai-docs/topics/design/space.md`, "Three compositions".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Leave the title and try it with people | driver 1 | `files-now-and-cured-1440.png` of the crit | people knew the page as it is |
| The proof over the list on a phone | driver 2 | 120 px measured at 390 | the list were short |
| The height of the error kept empty while the list is read | driver 2 | the height is that of a name nobody knows yet: at 390 px 42 for "Inter", 70 for "Literata Italic", 140 and 196 at 200%. The longest one would stay empty on every page read, and for good, since a file can stop matching later | every error had one line |
| The rows answer only when all are read | driver 2: who has what they want waits | none measured | a list took under a second to read |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| It is known only to who drew it | a test with people, with the name covered | none: a judgement on renders, to try with people |
| On a phone the head goes up by the height of the error when it comes, and at the top of the page the bar goes up with it | the rows stay, and the title says it to who listens | `still.mjs`; with people, none |
| The number goes false with a filter, or a file that does not match | the rule of each case above | `audit.mjs` counts the rows and reads the title in each case, and fails on a number that is not theirs, on a node beside a file that does not match, and on a file that does not match and is not said |

## Confirmation

- None in code. `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3.md` draws the page with a filter, with nothing found, empty, loading and with a file that does not match; `audit.mjs` beside it holds the rule as "Risks" says, and was seen to fail on a planted fault for each.
- `still.mjs`, beside it, reads the thing touched before and after each change, at the top of the page and halfway down the list, with a menu open, with the focus out of sight, with a list of one file, from 320 to 1440 px at 100 and 200%: 160 views in Chrome 159, and the same in Firefox 158 and WebKitGTK 2.52, which has no `overflow-anchor`. It never moves. A product holds the same in a test of its list.

## Critique

- `.ai-docs/reports/crits/2026-12-26-design-systems-space-and-shape-rules-2.md`, which proposed it and drew it: its critic A named the fault, and the manager session set the conditions. No critic had read this text; the third design draws the cases it left.
- Read again by the same critic on 2026-12-26, "ready with fixes": the list moved when the reading ended, by up to 324 px, while its first rows already answered. The manager session decided the scroll on the same day, on the user's explicit delegation.

## Consequences

- A product gives a page to work one number and one sentence, with the check behind them.

## Revisit when

- People do not know the page with its name covered.
