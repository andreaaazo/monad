<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0132. The code that draws a canvas refuses the measures of a page, and no reader does before it

- Status: Accepted
- Date: 2026-12-25
- Area: `design`
- Decided by: Claude, approved by the manager session on the user's delegation

## Context

- ADR 0113 gives four measures of a result a list of media, `wide`, `narrow` and `sheet`. Its "Confirmation" asks for a test, "with the increment 'The measures'", that a slide which asks for `data.plot.height` gets an error by name. **This ADR wins on that line**; the rest of ADR 0113 stands.
- That increment is built, and on 2026-12-25 no code asks for a token by its name on a slide or a cover: the style sheet draws neither, and the resolved views leave the data out.
- The list is the member `media` of `io.github.andreaaazo.armorer`, in the `$extensions` of the token. Resolved for a medium, a token keeps it.
- A *canvas* is a slide, a cover, or a page of A4 composed whole. The medium of that page is `sheet`, the one of a page whose text flows and is printed too. The four are for the page that flows, so their list holds `sheet`: **asked by the medium, the list does not refuse them on a composed page of A4.**
- The format cannot say that a token is absent, so on a slide and on a cover the four resolve to the value of a window, as `page.*` does (ADR 0088). ADR 0076 gives the refusal of a token that is missing to the first code that asks by name; these are not missing.

## Drivers

1. No silent value on the wrong medium, from principle 11.
2. Essential only, from principle 10: no code that nobody calls.

## Options

| Option | No silent value | Essential only |
| --- | --- | --- |
| Status quo, ADR 0113: a search by name in `internal/dtcg`, now | yes, for who calls it: nobody today | no: a function that its test alone calls |
| The code that draws a canvas refuses a token whose list names `wide`, in its increment (chosen) | yes for a token with a list, from the first drawing; until then nothing draws one | yes |
| The same, by the medium alone: refused when the list lacks it | no: a composed page of A4 is `sheet`, which the list holds | yes |
| No refusal: the list and the words are enough | no: 14 rem on a slide, with no sign | yes |

## Decision

- Chosen: the increment of the canvases brings the refusal, in the code that takes a token by its name to draw a canvas:
  - **a canvas takes no token whose list names `wide`:** such a list says "of a page whose text flows". One rule for a slide, a cover and a page of A4 composed whole, though the list holds `sheet`. A token whose list lacks the medium of the canvas is refused too;
  - the error names the token and the canvas. A token with no list passes;
  - it never waits for a search that finds nothing: the token has a value there, a wrong one.
- What a canvas takes in their place comes from its composition:
  - for `data.step.thickness`, four times `mark.tie` (ADR 0065);
  - for `data.group.gap`, one empty lane between two groups of runs, which is computed and is no token (ADR 0072). `space.next`, or `space.within` on a cover, parts the groups of the label, which are text (ADR 0077), and never two groups of runs;
  - for `data.plot.height`, what the canvas leaves: `layout.canvas.height` less two `layout.margin` and the height of the capitals of the claim. On a page of A4 the title and the `space.part` between two findings go too, and the findings share the rest equally;
  - for `data.row.height`, nothing: no signed piece draws a row of a table.
- Code that writes every token of a medium, as a style sheet, asks for none by name, and does not stop. For a slide and a cover it writes no value of these; where the canvas can stand inside a page it sets each to `initial`, or the canvas inherits the value of that page (ADR 0088). For `sheet` it keeps writing them, since a printed page that flows takes them: the code that draws a composed page tells it apart, never the medium.
- Why it wins: it ties on the first driver, since no canvas is drawn before, and wins on the second. It costs a line among the open points that someone must read.
- Details: `.ai-docs/topics/design/data.md`, "Open points".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| A search by name, now | driver 2 | on 2026-12-25 `cmd/generate` is the one reader of the document that is no test. It asks for `window.wide`, `color.surface.page` and `color.text.primary`, for a window and for paper, and for none on a slide or a cover | another program read the tokens through the Go module |
| By the medium alone | driver 1 | on a composed page of A4 the step is 1.778 px, for the 4 of the composition | that page had a medium of its own |
| No refusal | driver 1 | finding 18 of `.ai-docs/reports/crits/2026-12-24-design-systems-data-foundations.md`: 0.125 rem on a slide | the format could say that a token is absent |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The increment of the canvases forgets the list | the docs of the data and of the composition name it, and what does not work | none: a hope until its tests |
| A composed page of A4 passes the list, and draws the step at 1.778 px for 4 | the rule asks for `wide`, and not for the medium; the words of `data.step.thickness` and `README.md` say that the composition gives it | none: a hope until its tests |
| A token for a window alone that has no list, as `window.*` and `target.least`, passes on a canvas, in rem | its words, or those of its group, say what it is for | none: a hope |
| A program outside reads the files and takes 14 rem on a slide | `README.md` says which media the four are for | `TestTheMediaOfAPageAreNamed`, `TestTheMeasuresOfAResultOnAPageAloneAreNamed` |

## Confirmation

- None until a canvas is drawn. Then these tests:
  - on a slide, on a cover and on a composed page of A4, each token whose list names `wide` stops, `data.plot.height` first, as ADR 0113 asks; the error holds the path of the token and the name of the canvas, and for A4 it says that the page is composed;
  - a token made for the test, whose list is `cover` alone, stops on a slide and passes on a cover: no real token proves that clause;
  - `data.run.thickness`, which has no list, gives 12 px on a slide and 5.333 on a composed page of A4;
  - `type.claim.unclear` on a slide, which has no such token, stops with another error: it is missing (ADR 0076);
  - a slide inside a page gets none of these values from the style sheet, and a printed page keeps them.
- Today the signed table holds the list of each of the four in every view, and the schema of `$extensions` the names of its media.

## Critique

- It answers finding B6 of `.ai-docs/reports/reviews/2026-12-25-implementation-data-tokens.md`, which found the test of ADR 0113 missing.
- The session `manager-sessioni-claude`, which did not write it, read it on 2026-12-25 against the code, and found one gap, as its author did in a second reading: the first text refused by the medium alone, so a composed page of A4 passed. Accepted: the rule on `wide` is its proposal, tried on every token with a list. All eight have the same one, the four and `page.*`.
- One critic read it alone the same day, before it reached the default branch: "Critic C" of `critique.md`, beside that report. The rule held. Six findings, all accepted, and all closed in this text:
  - blocking: it gave `space.next` for the gap between two groups of runs, against ADR 0072;
  - important: a style sheet that only leaves a token out lets the canvas inherit it; two of the four had nothing in their place; the tests left half of the decision unproved;
  - minor: `cmd/generate` does ask for three names; a token of a window with no list passes.
- Nobody has read the text after these fixes but its author.
- The next review of the data reads this ADR again.

## Consequences

- `page.*` of the space has the same list, and the same code refuses it on each canvas: a composed page takes `layout.*`.

## Revisit when

- Before that increment, any code other than `cmd/generate` reads the resolver document.
- A token with a list is for a wide window and for a canvas too.
