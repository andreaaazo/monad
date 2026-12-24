<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Crit of one ink in print, 2026-12-24

- Skill: /direzione-critica
- Commit: `7706f22`, against its parent `0179696`, in the worktree `.claude/worktrees/one-ink-in-print`.
- The work: `.ai-docs/reports/reviews/2026-12-24-implementation-one-ink-in-print.md`, which builds `.ai-docs/reports/designs/2026-12-24-one-ink-in-print.md`. The signed form is `.ai-docs/reports/systems/2026-12-24-icon-foundations-2.md`, "On paper".
- Part: `2026-12-24-one-ink-in-print/critique.md`, the briefs, replies and verdicts of the two critics.
- Renders: `2026-12-24-one-ink-in-print/`. "Commands" has no renderer, so this run made its own, as the crits of the style sheet did: `source/`, with Chrome headless shell 159.0.8154.112, Poppler, and Python with Pillow, in half a minute. "The bench" below says how to make them again.

## Verdict

- **Ready with fixes.** The rule as built is the signed one, to the pixel, and no screen changes. No blocking finding.
- Two important findings stand, both in the words of `README.md`: it does not say that a PDF is a print, nor that a dot or a bar loses its state as an edge does. Each fix was tried.
- Level: full, as the implementation it judges: a pair of colours changes and a published name is added. First crit of this work.

## First look

Written on the renders of this run, before the design, its review and the report of the implementation were opened again. The reader also wrote the code, in this same session: the look is not fresh, and those of the critics count for more.

- What it says: on paper nothing is said by colour. A failed run, a warning and a copied result are as dark as the title of their row, and the sign in front tells them apart: a black octagon stops the eye first, the three signs in line come after.
- To whom: whoever prints a page of Monad to read it at a table, or to hand it to someone.
- What makes it different: a printed page that gives up its red and gains by it. In grey, the old one put the bad news in the faintest words of the page.
- What the look does not see: that a slide exported as a PDF is a print too. It comes out in one ink, and nothing on the page says why.

Critic A, the visual one: "What sets it apart is the solid octagon for error against three open signs. The cost is that error no longer stands out by colour, and warning, success and information weigh the same." Critic B: "The printed page reads as one voice. The sign and the words carry the state, and in grey the error no longer sinks under its neighbours."

## Against the references

- **Signs of state.** Above `icons-use-cloudscape`, the ordinary level, whose two banners share a circle and need their colour. Level with `icons-use-primer-octicons`, the good one, and with no need of its tint. Behind `icons-use-govuk-warning`, the excellent one: there a black sign twice as large and a bold sentence make one mass, here the sign has the size of a letter (`product.png`, row Memory). ADR 0045 chose the quiet sign.
- **A page of A4.** The lines of state now sit in the text as in `type-nature-page`, where the text has one ink and colour belongs to the figures (`evidence.png`, "What this does not say").

The change is correct and quiet, and raises the level in one place: in grey (`product-grey.png`).

## Creative rubric

| Criterion | Judgment, at a place |
| --- | --- |
| Idea | Holds, and does all the work: only what stops you is solid (`states-grey.png`, right half, first row against the next three). |
| Distinctiveness | Ordinary, as ADR 0045 accepts. The solid octagon is the one trait of its own (`a4-signed-and-built.png`). |
| Specificity | A rule of use, which any brand that prints could take. The page passes the swap test by its node, its blue rules and its big figure, not by this. |
| Fit | Good: an Evidence page in one ink reads as sober proof (`evidence.png`, right). |
| Simplicity | Better: three inks fewer on the sheet, no new element. |
| Coherence | Better: information already had the ink of the text, and now the four agree (`evidence.png`, the warning and the line under it). |
| Craft | Holds at 1:1: the cross in the octagon stays open at scale 1, and the four outlines stay apart (`product.png`, `states.png`). |

## System rubric

| Row | Verdict | Proof |
| --- | --- | --- |
| Fidelity | PASS | `a4-signed-and-built.png`: the signed sheet and the built one, printed, have the same pixels. Critic B compared selectors, layer and values with the signed `print.css`: equal. The PDF of a slide differs from ADR 0054, a difference known and put off |
| Completeness | PASS | The four states as words, as an edge and as a ground, on the page, in a chosen dark, in Brand and under forced colours (`states.png`, `forced.png`). NOT SEEN: real paper, Safari, Windows |
| Generativity | FAIL, in the words | A deck that exports its slides, and a chart that says its state by a fill, need a rule that `README.md` does not give (1, 2) |
| Accessibility | PASS | Contrast of the 12 views and the 30 roles on paper, by tests that run; critic B seeded three faults in the sheet, and the browser test caught each. NOT SEEN: that each state of a real page has its sign and its words, which needs the first component |
| Behaviour | NOT APPLICABLE | Paper has no keyboard, focus or motion. A colour with a transition prints in the ink (`marks.png`, last row); a sentence of three lines and a second sheet print right |
| Words | FAIL, lightly | Findings 1, 2, 3, 5 and 6 |

## Findings

L is the lead, A the visual critic, B the critic of the system. L wrote its own two before either reply arrived, both as minor. The gravity is the highest one given. "Tried" is by the lead, on a scratch copy.

| # | Finding | Gravity, kind | Seen in | Evidence | Fix, how it will be seen, and its cost to the character | Who |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | **The PDF of a slide loses its state colours, and nothing a product reads says so.** That it loses them today is known and put off (ADR 0054). `README.md` speaks only of paper, and the changelog of a page that "is printed" | important, execution | `slide.png`, middle column: the slide today, on the page and in Brand | "Failed: one file has no licence" goes from `(138,66,59)` to `(21,22,28)`. No line of `README.md` or `CHANGELOG.md` names a PDF or a slide | `README.md`, "On paper": "A PDF that a browser makes is a print too, that of a slide included: its states take the ink of the text. To keep their colours there, set the four again inside `@media print`, on `:root` and `[data-context="brand"]`, with the four lines that `:root` has in `armorer.css`." The changelog: "a page that is printed or saved as a PDF". Tried: `slide.png`, right column, has the pixels of the left one, in both contexts. No cost | A1, B1; L as minor |
| 2 | **`README.md` warns only for an edge, but a dot, a bar and a line lose their state too.** The bullet above it even asks a bar to keep its ground on paper. The plan of the design had the wider sentence | important, execution | `marks.png`, middle: four equal dots, and a bar cut by state that is one block | The four grounds `(138,66,59)`, `(103,82,45)`, `(55,96,64)`, `(21,22,28)` become `(21,22,28)` | In place of "An edge alone no longer says it: put the sign and the words beside the field": "A colour alone, as an edge, a dot, a bar or a line, no longer says it: put the sign and the words beside it, and leave a gap between two grounds that touch." Tried: `marks.png`, right. No cost: it is the idea of the signs | B2; A2 and L as minor |
| 3 | **A state colour that a product sets for its dark theme prints pale.** "A state colour that you set yourself prints as you set it" is true, and does not say that `[data-theme="dark"]` still matches on paper. It was so before this change; the sentence is new | minor, execution | `marks.png`, fourth row | `#ffc9c2` prints `(171,135,130)` on white: Lc 59, where a text needs 75 | One sentence more: "Give it its two values with `light-dark()`: one set under `[data-theme="dark"]` alone prints pale." Tried: same image, right | B3 |
| 4 | **The advice for a part with its own ink is prose, so no test holds it.** The other rules a product copies are blocks of CSS that the browser test reads | minor, execution | `marks.png`, third row | On a navy ground the error goes from Lc −12 to 0. The advice, followed, gives white words | A block: `@media print`, a class `.part`, the four states as `var(--color-text-primary)`; the browser test reads it and prints such a part. Tried: same image, right | B6 |
| 5 | **Who reads the tokens without the sheet is not told of `medium`, nor that a dark `sheet` is not for paper.** "Foundations" of `README.md` still says light, dark and Brand | minor, execution | no render: the texts | `theme` dark with `medium` sheet gives the pale ink, `oklch(0.95 …)`: Lc 0 on white. ADR 0040 prints a dark theme light | `README.md`, "Foundations": "in light, in dark, in Brand and, for the four states, on a sheet". The description of `medium` says that on paper, outside Brand, the theme is light | B4 |
| 6 | **The description of `medium` has to be read twice**: "a window, or a sheet, as a web page is once printed" | minor, execution | no render: `tokens/armorer.resolver.json` | the sentence | With 5: "What the view is read on: `wide`, a window; or `sheet`, a page of A4 or a web page that is printed, where every state takes the ink of the text. Outside Brand a sheet for paper takes the light theme." | B7 |
| 7 | **The sample page of Product prints its filled button pale and the chosen run as an empty ring.** It lacks `print-color-adjust: exact`, which `README.md` asks. The same before and after: not of this change | minor, execution | `product.png`, the ring of Boot; "Compare the run", on its second sheet, is not kept | the property is not in the page | The increment that next draws that page adds it to the button and to the node. Nothing to do here | A5 |

Two more, which ask nothing of this change:

- **Preference** (A3): at weight 500 and in full ink, "Same processor as Boot." prints stronger than the description above it: a third more ink, measured again. The weight of a state on a sheet belongs to the type foundations, and the signed system already told them so.
- **The user's decision** (A4, and B): in a colour print the failed row is found more slowly than when it was red (`product.png`, row Memory). ADRs 0048 and 0050 chose it for the grey print. The better practice, if it is ever reopened: a second cue with no colour, as the word "Error" first; or a state colour almost as dark as the ink.

Mended in this run: the table "What is supported" of `.ai-docs/topics/design.md` did not name `medium`, nor the one ink on paper (B5).

Nothing was left "To decide", and no lesson asks a new line of a bar.

## Character

What must survive: one solid sign among three in line, each before a sentence that says the state; the ink of the text for all four; the blue rule and the violet node as the only colours of a printed page; Brand on its black, with its own pale ink. No fix may bring a tint back to a sheet, or make a second sign solid. The fixes are words, and touch none of it.

## Before and after

| What | Improved | Worsened | The character |
| --- | --- | --- | --- |
| A page printed in grey (`product-grey.png`, `evidence.png`) | the failed run and the warning are as dark as the text; before, they were the faintest words of their row | nothing | stronger: the octagon is the darkest sign |
| The same page printed in colour (`product.png`) | one voice with the text | the failed row is found by its sign, no longer by its red (the user decided) | held |
| A state as an edge or a ground (`states.png`, `marks.png`) | the label reads better | four edges are alike, and four grounds (finding 2) | held |
| Brand (`states.png`, below) | the states have its pale ink, and its black stays | nothing | held |
| Forced colours (`forced.png`) | the print is the same as without them | nothing | held |
| The PDF of a slide (`slide.png`) | nothing | its colours, until slides are built (finding 1) | lost there, for now |
| Every page on a screen | nothing changes: the same pixels, in light and in dark, for the pages of Product, Evidence and A4 and the bench page; under forced colours, the bench page | nothing | not touched |

## Independent critique

- Level: full, because the implementation it judges is full: a pair of colours changes and a published name is added.
- Critic: `.claude/agents/critic-visivo.md` (A), `.claude/agents/critic.md` (B).
- Count A: 5 findings: 5 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 163,997 tokens, 1.9 minutes.
- Count B: 7 findings: 7 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 166,467 tokens, 2.9 minutes.
- Brief, reply, verdicts: `2026-12-24-one-ink-in-print/critique.md`. Nothing was rejected, so there is no rebuttal.
- Only the critics found 3 to 7. The lead had 1 and 2 as minor; the critics gave them their gravity, and B the third case of 2, the line of a chart.

## Sources

- The commit `7706f22` and its parent; `README.md`, `CHANGELOG.md`, `tokens/` and `tokens/generated/armorer.css` at both.
- The signed system `.ai-docs/reports/systems/2026-12-24-icon-foundations-2.md` with its `source/`; the brief `.ai-docs/reports/briefs/2026-12-23-icons.md`; the route `.ai-docs/reports/directions/2026-12-23-icons.md`; ADRs 0040, 0045, 0048, 0050, 0053 and 0054.
- Chrome headless shell 159.0.8154.112, the pinned browser: every print and every screen, on 2026-12-24. Poppler drew the PDFs.
- `internal/contrast` of this commit, in a scratch copy: the Lc of findings 3, 4 and 5.
- The level references captured on 2026-12-23: `icons-use-cloudscape`, `icons-use-primer-octicons`, `icons-use-govuk-warning`, `icons-use-nature`, `type-arxiv-page`, `type-nature-page`, looked at again.

### The bench

A folder with `src/`, the source of `.ai-docs/reports/systems/2026-12-24-icon-foundations` with that of `-2` laid over it; `out/`, the pages that its `run.sh` writes; `fonts/`, as its README says; `before.css` and `after.css`, the style sheet of the two commits. Then, from it:

```sh
python -B source/render.py <chrome-headless-shell> . <README.md> before.css after.css
python -B source/marks.py <chrome-headless-shell> .
python -B source/slides.py <chrome-headless-shell> .
```

`render.py` also compares every page before and after, on a screen and on paper, and prints what differs. Run twice, it gave the same images.

Not verified:

- Paper, a printer, Safari, and forced colours on Windows. Firefox was tried by the implementation, not here.
- The other pages under forced colours at this run: only the bench page went through the setting of the browser that forces them.
- The critics also received pictures at scale 2, `evidence` in grey, and a page of transitions: made by the same script or in scratch, and not kept.
