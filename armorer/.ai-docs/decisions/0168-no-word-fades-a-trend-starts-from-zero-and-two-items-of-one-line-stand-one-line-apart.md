<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0168. No word fades, a trend starts from zero, and two items of one line stand one line apart

- Status: Accepted
- Date: 2026-12-31
- Area: `design`
- Decided by: user

## Context

- Three times what is built was stricter than a text that the user had signed. Each stood as a question for them, and is answered here:
  - **ADR 0056** lets "words over empty ground" fade. The description of `motion.fade` lets fade only what holds no words, and `docs/motion.md` says that what arrives is whole from its first instant.
  - **The brief of the data**, `.ai-docs/reports/briefs/2026-12-23-data-language.md`, principle 3, says that "A trend may leave zero, and says so in words". The contract of a result has no member that says it, `results/result.schema.json` says "from zero", and none was ever drawn.
  - **ADR 0085**, "Risks", says that items of one line keep half a line. The description of `space.next` gives two items of a list in Inter one line, and says nothing of a shorter distance for short ones.
- **This ADR wins on those three lines alone.** The rest of the two ADRs and of the brief stands. The questions: "To decide" 4 and 5 of `.ai-docs/reports/plans/2026-12-25-usage-rules.md`, and an open point of `.ai-docs/code/docs/space.md`.

## Drivers

1. Every frame reads (ADR 0056); a drawing keeps its true distances (ADR 0103); one name is one distance (ADR 0083).
2. One rule with no exception to know (principle 13), and nothing for a need that nobody has (principle 10).
3. Who has the package alone has the rule already (ADR 0141): the public texts say the stricter one.

## Options

| Option | Every frame, distance and gap by one rule | No exception | The public texts stand |
| --- | --- | --- | --- |
| Status quo: the signed texts allow it, the built ones do not | no: two answers | no | yes |
| **The stricter rule, in all three** (chosen) | yes | yes | yes |
| The looser rule, written in the tokens, in the contract and in the pages | no: words half drawn; a cut that the eye reads as a larger effect; half a line in a list and a whole one in the next | no: three | no: two descriptions and a member more |

## Decision

- Chosen (the user decided, 2026-12-31), in three parts:
  - **No word ever fades.** What may fade holds no words: a veil, an edge, a mark, a fill, and a line that stays when it has no way to travel, as the description of `motion.fade` says.
  - **A trend always starts from zero,** as a comparison does. A change too small to see gets a second drawing or its figure, never a cut scale.
  - **Two items of one line stand one line apart,** `space.next`, as longer ones do in Inter. Longer ones on a cover, and the paragraphs of a quote in Literata, keep the two lines of ADRs 0079 and 0085.
- Why it wins: it meets the three drivers, and changes no value, no token and no page.
- It says nothing of the words of a page behind an open dialog, dimmed and still: that is a question of contrast, between ADRs 0006 and 0143, and stays open in `.ai-docs/topics/design/space.md`.
- Details: `.ai-docs/topics/design/motion.md`, `.ai-docs/topics/design/data.md`, `.ai-docs/topics/design/space.md`; for the words behind an open dialog, ADR 0158, by which the user closed that question.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Words over empty ground may fade | driver 1 | at half its time such a word is under its contrast (inferred); the description of `motion.fade` says the contrary already, "Nothing else fades" | a motion were found that needs it |
| A trend may leave zero, and says so | driver 1 | Correll, Bertini and Franconeri, 2020, as the critique of the brief reads it, row 15: a cut scale makes the effect of lines look larger, as of bars, and words were not tried | a real trend could not be read from zero: temperatures, a clock |
| Half a line between items of one line | driver 1 | none measured: it was a line of a table of risks, against the length of a list | a list of short items were too long for its page |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A small change over time is a flat line | the second drawing, or the figure | none yet: the signed drawings of a trend start from zero, and the code draws none |
| A long list of short items grows by half a line for each | what is missing is taken away, never the distance (`docs/space.md`) | a hope |

## Confirmation

- None by a check, but for the names and the values: the three rules are words, of `motion.fade`, of `space.next` and of the schema of a result. The increments that draw a dialog, a trend and a list bring theirs.

## Critique

- `.ai-docs/reports/reviews/2026-12-31-implementation-answers-of-the-user.md`, by one critic with an empty context. The strongest finding, important: the first text gave one line to every two items of a list, against `space.next` on a cover and against ADR 0085, which it says still stands. Accepted: it speaks of items of one line, as the user answered.

## Consequences

- The contract of a result needs no member for a trend that leaves zero, so none has to enter before 1.0.0.

## Revisit when

- A real trend, as a temperature, cannot be read from zero.
