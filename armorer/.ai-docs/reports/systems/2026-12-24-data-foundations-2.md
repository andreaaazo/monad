<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# System of the data foundations, 2026-12-24

- Skill: `/sistema-progetta`
- Commit: 6eb6d71; the contrast formula and the colours from `origin/main` at 0179696
- Answers: findings 1 to 29 of `.ai-docs/reports/crits/2026-12-24-design-systems-data-foundations.md`; the design it judged is `.ai-docs/reports/systems/2026-12-24-data-foundations.md`, the first round

## Summary

- A result is now one contract, a schema. One reading of it gives the verdict, the claim and every word, on a page, in a table and on a canvas; a piece that leaves out a name or a condition is refused.
- The trend has the step, a real run is never erased, and one result has one claim everywhere: in per cent under a hundred, in its unit from there.
- The form of route A is the same. The measures are the same nine; two join them, the node and its ring.
- Level: full: it changes the published interface of three components. `/direzione-critica` reads it next, for the second and last time.

Words of this report. A *run* is one execution of a measurement. A *level* is what stands for a group, its median or its mean. A result *holds* when it passes the rule its study states. The *step* is the line between two levels, the *node* the violet mark on what holds. A *lane* is the width one run takes. A *canvas* is a page of a fixed size: a slide, a cover, a composed A4 sheet. A *piece* is a drawing with its claim and its words. A *condition* is what must be true for a result to be true, as "on a processor without AES". A *planted fault* is one put in on purpose, to see that a check finds it.

## Goals

Each finding is met when the render or the check named beside it shows it. Files are in `2026-12-24-data-foundations-2/`; `before-after-*` puts the first round at the left and this one at the right.

| # | Finding of the crit | Answer | Seen |
| --- | --- | --- | --- |
| 1 | The claim on the ice is false | computed from all the values: "Arctic sea ice shrank most in September", −35%, 7.29 to 4.77 million km² | `before-after-trend.png`; the check computes the claim again |
| 2 | An even group erases a run | a level no run holds has a thin line of its own, with its value; each run keeps its own | "Ten runs", "Pairs" in `states-phone.png`; "Four runs each" in `edges-phone.png` |
| 3 | Three pieces leave out the condition | required by the contract, and a piece without it is refused | `slide-holds.png`, `sheet-two.png`, `readme-light.png` |
| 4 | Covers name nobody | both names in the words, or refused | `before-after-covers.png` |
| 5 | The trend is mute | the step, on the claimed series only, side by side | `trend-1440-light.png`, `trend-390-light.png` |
| 6 | One result in two voices | per cent under 100, from there the unit; "Not clear" on every medium | `cases-1440-light.png` beside `slide-holds.png` and `cover-holds.png` |
| 7 | "One run", "Two waits" are large and claim nothing | no large text | `cases-1440-light.png`, the last two |
| 8 | The interface cannot make its states | `result.schema.json`; all 32 states come from it alone | `states-phone.png`, `edges-phone.png` |
| 9 | A third thing is never judged | one verdict for each later thing against the first; a fourth is refused | "Three things" in both sheets |
| 10 | Edge data draws nonsense | refused by name at the entrance, or drawn: 12 states of it | `edges-least.png`, `edges-phone.png` |
| 11 | The checks do not read the words | they read the raw data by themselves, in another language, and compare each word and number | the 16 faults of the crit, all found |
| 12 | Runs become dots on a page | a run thins to its lane divided by 1.3, never under 2 px | "Thirty results" in `states-least.png` |
| 13 | The value stands beside another run | over its own line; it heads the group only where it is wider than its lane | `before-after-slides.png`, `before-after-cases.png` |
| 14 | The short step reads as a run | "needs 10%" beyond its cap, and the real miss under the name: "−7%", "+9.9%" | "Not clear, too little", both ways, in `states-phone.png` |
| 15 | The order is unsaid | "lowest first" on a page; "from the lowest" on a slide and a sheet; a cover does not say it | the foot of each drawing; `slide-holds.png` |
| 16 | Two drawings hide their zero | "0 ms, no difference" and "0%" on the line | "Pairs", "A closer look" |
| 17 | Exactly 10% depends on its digits | compared as decimals: of 1000 falls of exactly 10%, 1000 hold | the unit test |
| 18 | Canvases inherit the measures of a page | those tokens name their media; elsewhere they are an error | the unit test |
| 19 | Values outside the tokens | `mark.node`, `mark.ring`; the rest computed from the text or the data | the list in "Tokens" |
| 20 | The page is not on the space foundations | every distance of a page is a token of the space | `before-after-cases.png` |
| 21 | The title cuts the claim from its sentence | the title above, then the claim beside a sentence that starts from it | `cases-1440-light.png` |
| 22 | Every result, but without the canvas | each as a whole piece | `every-cover.png`, `every-slide.png`, `every-sheet.png` |
| 23 | The forced colours are not shown | painted by the browser, both schemes, the trend too | `forced-light.png`, `forced-dark.png` |
| 24 | "−100%" with two fragments left | "−86,776 fragments" | `table-1440-light.png` |
| 25 | A run at zero covers the rule | the zero of a row 3 px above it | "Written by reading the game again" in `table-1440-light.png` |
| 26 | "3 runs each" names no group | both names over the runs | the head of `table-1440-light.png` |
| 27 | "Flux Blue" jumps | one place, measured with the width of its letters | `specimen-1440-light.png` |
| 28 | Dates look like time | "one mark a result", or "a year", at the foot | `trend-1440-light.png` |
| 29 | A phone table is 3240 px | 2644 px for the same 15 results | `before-after-table-390.png` |

The other renders of the round, each at its size of use:

| What | Files |
| --- | --- |
| The six cases | `cases-1440-dark.png`, `cases-390-light.png`, `cases-320-light.png`, `cases-text-200.png` |
| Trend, table, specimen | `trend-1440-dark.png`, `table-1440-dark.png`, `specimen-1440-dark.png`, `specimen-390-light.png` |
| Every real result on a page | `every-least.png`, `every-phone.png`, `every-wide.png`, `every-table.png` |
| Canvases with nothing that holds | `slide-unclear.png`, `slide-too-little.png`, `cover-unclear.png` |
| Before and after | `before-after-sheet.png`, `before-after-readme.png` |

The success criteria of the brief are still met by the same checks. The task test with people waits for the user.

Questions asked before the design was finished:

| Question | Recommended | Answer of the user |
| --- | --- | --- |
| How large is a cover that is not clear? | two rows at 158 px | two rows; taken back later, see "To decide and sign-offs" |
| Per cent and unit: does the rule of the canvases hold on pages and tables too? | yes, everywhere | yes, everywhere (ADR 0041) |
| When does a trend hold? | when the values of its two ends never mix | that (ADR 0042) |

## Non-goals

- The names and the ink of the data (ADR 0035), thirds (ADR 0036), pairs as differences (ADR 0037): signed, and not opened again.
- Interaction and motion: the data is still (ADR 0033); a chart does not move between two states of its data, by the motion foundations.
- The composition of a canvas: its axis, claim and node are its own. Here only what the drawing gives it.
- A width under 284 px, which is what a phone of 320 leaves inside its margins.
- More than three things in one drawing, and a trend with repeated points: refused, never drawn badly.
- Any code of Armorer: `/progetta` designs it.

## Foundations

### 1. The contract

- Drivers: a claim never stronger than its runs (ADR 0033); the schema first (principle 3); faults stop at the entrance (principle 11).
- Status quo: ten fields that the drawing read and no interface listed, and words typed by hand on each piece. It is less to write, and it made findings 1, 3, 4, 6, 8, 9, 10, 17 and 24.
- Chosen (the user signed it, ADR 0040): `source/src/result.schema.json`, five kinds of result: `things`, `outcomes`, `pairs`, `trend`, `answers`. `result.mjs` is its only reading.
- Always asked: what was measured, the unit, what one mark is, the statistic, the rule and the conditions. An empty list of conditions is a statement, not an omission.
- The strongest case for the runner-up, the verdict typed by who writes: a person knows things no rule holds. The contract takes them as words, in the title and the conditions, never as a verdict.
- What it cannot see: a condition nobody wrote. A person reads it.
- Confirmation: 11 unit tests, and the checks that read the data by themselves.

### 2. One voice

- "−34%", "+896 MiB/s", "−6.76 MiB": per cent while it rounds under 100, from there the unit (the user decided, ADR 0041). The claim is the difference of the two levels as written, so subtracting them gives it.
- A unit over six letters opens the sentence instead: "−86,776" fragments.
- A miss that would round to what the rule asks gets one decimal more: "+9.9%", never "+10%".
- On a canvas the composition writes the direction as a word, "896 MiB/s more", and on a page it is a sign. The amount and the unit are one.
- "Winner", "faster" and "slower" cannot be typed: a title has both words, and the data takes one.

### 3. Every run keeps its value

- A mean, and the median of an even group, are held by no run. They get a line of the thickness of the step between the two runs they stand between, with the value in 600.
- Status quo, the value on a run: it erased a real one. The other option, no level at all: the claim then has nothing to stand on.

### 4. The value over its own line

- Values stand over their line; one that the step would cross stands below. The name follows under the lowest run; if it has no room, over the value; if it has none, the drawing grows by whole lines, up to three times its height.
- Places are planned at 284 px with the real widths of the letters, so a drawing keeps its height at every width, and only a value wider than its lane moves, to the head of its group. Loses on: a drawing on a wide page is at times taller than it needs.
- In the views checked only made-up values of seven digits head their group; no real one does.

### 5. A run is a line

- A run that would be shorter than 1.3 times its thickness is thinner, down to 2 px, as a crit tried. Before, a page drew dots.
- The cost, told to the user: 2 px where runs are many. Its colour is the same, so its Lc is the same; the project has no rule that asks more of a thin mark.

### 6. The trend

- It holds when no value of its start passes a value of its end; the step joins the medians of the two ends, the node stands past the last mark, and the foot says the rule (the user decided, ADR 0042).
- Only the claimed series are drawn, the first with the node; the others are in the sentence: "in June −12%, in December −12%".
- The runner-up, offered: all four, twice as tall. It wins if a reader must judge the months the claim leaves out.
- On a phone both months fit in one view: `trend-390-light.png`.

### 7. The table

- From 80rem the whole table; from 53.75rem to 80 the range stands under its median; under it each result is a block, its name and difference on the first line. The width is the one of its own box, so it folds in a narrow column of a wide page too.
- On paper it has the second form, and its head comes back on each sheet. The first try lost the head on the third sheet: the user added the rule to `craft.md`.
- The runner-up, offered: no runs on a phone, shorter. It loses the idea of the brief where most people read.

## Colour

No role and no value changes. Contrast by the Go formula of `origin/main`, `source/contrast/`: 60 pairs, over both themes, the Evidence, Product and Brand contexts, page and raised surface. **None is under its target.**

| Part | Role | Target | Lowest | Where |
| --- | --- | --- | --- | --- |
| Run | `color.data.series.$root` | 45 | 47.8 | dark, raised |
| Step | `color.data.step` | 45 | 94.7 | dark, raised |
| Zero and grid | `color.border.structure` | 30, as structure | 50.9 | dark, raised |
| Node | `color.mark.node` | 45 | 45.1 | light, page |
| Names, values, ranges | `color.text.primary` | 75 | 94.7 | dark, raised |

- The nearest to its target is the node on the light page, by 0.1; its ring in ink carries it.
- The grey of the ranges goes: the type foundations allow the secondary ink only from weight 500, and a range is 400. Ranges, units and sources are in the primary ink.
- Forced colours: the claim gives up the plate that Chromium paints behind letters, which cut the title above it; its ink is the one of the system. Seen by eye on `forced-light.png` and `forced-dark.png`; no check reads it.

## Type

- The data role as before: Inter, tabular figures, the text size of the medium; 600 for a level, a difference and the name of a series.
- The claim follows the lines of its sentence, as the type language says: 58, 98 or 138 px for two, three or four lines, in a field of 33rem.
- A number and its unit never part, nor a month and its change, so no sentence of a claim ends on a line of one number.

## Space, layout, shape and elevation

- Every distance of a page is a token of the space foundations: half a line inside a group, one before a drawing, two between figures, four between parts.
- The gap of two groups stays a line and a half, the one number outside that count, with its reason: a step needs its line, its node and an equal space at each side, and two lines take a run's width from a phone. When a step stops short the gap doubles, for "needs 10%".
- A drawing holds its least width, 284 px, in a flexible row, a grid column that takes the width of its content, a cell and a float. Before, it collapsed to nothing there. Eleven places are tried in `places.png`.
- No box, no radius, no shadow.

## Icons and motion

None. The node is a mark of the colour foundations.

## Tokens

Names, tiers, types and values of the first round stay. What changes (ADR 0043):

| Token | Page | Sheet | Slide | Cover |
| --- | --- | --- | --- | --- |
| `data.run.thickness` / `.gap` | 0.375 / 0.125rem | 5.333 / 1.778 px | 12 / 4 px | 18 / 6 px |
| `data.run-small.thickness` / `.gap` | 0.25 / 0.0625rem | 3.556 / 1 px | 8 / 2 px | 8 / 3 px |
| `data.scale.thickness` | 1 px | 1 px | 2 px | 3 px |
| `data.step.thickness` | 0.125rem | 1.778 px | refused | refused |
| `data.plot.height` | 14rem | 200 px | refused | refused |
| `data.row.height`, `data.group.gap` | 2.625rem | 37.5 px | refused | refused |
| `mark.node`, its ring included | 1.125rem | 12 px | the composition | the composition |
| `mark.ring` | 2 px | 2 px | the composition | the composition |

- The media are those of the system: `wide`, `narrow`, `sheet`, `slide`, `cover`. A page that is printed is a sheet, as `origin/main` decided.
- A measure of a page lists its media in `$extensions`, as the space does. Reading it on a slide, spelling a medium wrong, or forgetting the list in one file is an error by name.

```json
"height": {
  "$extensions": { "io.github.andreaaazo.armorer": { "media": ["wide", "narrow", "sheet"] } },
  "$value": { "unit": "rem", "value": 14 }
}
```

- Computed, not tokens, each from the text, the data or a token: the least lane, the column of the grid's numbers (its widest number and half an em), the cap (one em), the widths of the forms (the seam of the space less two margins). The 3 px under a row is the one number by hand: it keeps a run at zero off its rule.
- Tried: `data.group.gap` at 3.5rem. Every real result is still drawn with its words in place; what breaks is made-up data at 200% text, and the check says each.

## Components

The user signed the three again. For assistive technology each is a table with its name, read in the accessibility tree of Chromium; none takes a focus or a pointer.

### Comparison

- For one to three things measured more than once, one thing with two outcomes, pairs, and a closer look. Not for one number (a sentence), many results (the table), time (the trend).
- 20 states with real data and 12 of edge data, one list, `source/src/states.json`: `states-least.png` (284 px), `states-phone.png`, `states-phone-dark.png`, `states-wide.png`; `edges-least.png`, `edges-phone.png`.
- With three things each is judged against the first and the foot says so. Nobody compares the second with the third.
- Two outcomes are cut by the data, at the widest empty stretch, wider than each group; otherwise refused. Each side has its count and range.
- Interface: a result of kind `things`, `outcomes` or `pairs`. Verdict, claim, title and words come back; none is given.

### Trend

- For one value for each date or load. A gap in the data is a gap in the line.
- States: a claim that holds, and no claim. The second trend of `trend-1440-light.png` claims nothing: its title says that the date does not explain the two outcomes.
- Interface: kind `trend`, with `claims`: the series, how many values stand at each end, and whether the first changes most, which is refused when another does.

### Results table

- For finding one result among many. A row has its runs on its own zero, a step where it holds, no node; the difference in words, "−34%, worse".
- Forms: `table-1440-light.png`, `table-1024-light.png`, `table-390-light.png`; printed, `print.pdf`, its sheets `print-1.png`, `print-2.png` and `print-3.png`.
- One limit: at 390 px with the spacing a reader may set, a long name can ask a sideways scroll of its own box; the page never scrolls.
- Interface: results of one list of things, grouped by unit and direction, and `answers` for a yes or a no.

### What a canvas gets

- The same result, and from it the claim, the levels, the verdict, and what the piece must say. The composition draws; a piece that lacks a word it needs is refused. On a cover the statistic and the number of runs may go, by the composition's own decision; a condition and a name never.
- Each of the 83 real results of two things, as a whole piece:

| Canvas | Made | Refused, by name |
| --- | --- | --- |
| Slide | 76 | 6 with one run, which claim nothing; 1 whose zero has no free place |
| Sheet | 77 | 6 with one run |
| Cover | 71 | 6 with one run; 4 claims of "86,776", 442 px wide; 2 zeros with no free place |

On 26 covers the median goes unsaid, and on 6 of them the number of runs too.

## Patterns and guidelines

- `guides.png`: the rules of the first round, done and not done, drawn again by the new reading.
- A claim with its chart: title, claim and sentence, drawing. The rule of the study is said once a page, before the first figure.
- A README image: `readme-light.png`, `readme-dark.png`. Its condition is in it, since the image travels.
- One exception, which the guide does not draw: on an A4 page with two results the composition gives the node to the first only (`sheet-two.png`).

## Governance and doors

- Nothing is published yet: no product reads `data.*`, and the version is 0.x. From 1.0.0, as in the first round: new is minor, a rename or a new meaning is major.
- One-way doors, all signed: the names `data.*`, `mark.node`, `mark.ring`; that the node is measured with its ring; the fields of `result.schema.json`. Each changes only through an alias kept for one major version. A new field that is optional, or a new kind, is minor; a new required field is major.
- A result no kind describes comes through `/sistema-progetta` with its data. A words-only way around the contract is refused.

## Pre-mortem

A year later the products copy around it. The three likeliest reasons:

1. **The contract asks too much.** Someone has two medians and no conditions. The error names the field; an empty list and `missing` are honest answers. It stays a cost.
2. **The conditions are filled badly**, "none" everywhere. No check sees it. The table of a study shows its results side by side, and a review reads them: a hope, not a proof.
3. **The two works drift**, page and canvas. The media, the node and the contract are now one; a test compares the node with the composition's file. It holds only while both are on branches and the test is run.

## Tests

| Test | Level | Runs in | Confirms |
| --- | --- | --- | --- |
| Verdicts at 9.9, 10 and 10.1%, in decimals; mean; a least in the unit | unit | the unit tests | ADR 0040 |
| The claim at 99.4, 99.5 and 100%, a miss that rounds | unit | the unit tests | ADR 0041 |
| The rule of the trend on the four months of the ice | unit | the unit tests | ADR 0042 |
| Page measures asked on a slide; a medium spelt wrong; a list forgotten | unit | the unit tests | ADR 0043 |
| The pairs of colours; the official schemas; the generated files byte for byte | unit | the unit tests | colour, format |
| Every published result read, drawn on each medium, or refused by name | unit | the unit tests | the contract |
| Each word and number against the raw data; marks, places, one node | browser | CI | the components |
| The eleven places | browser | CI | space |
| The printed page: the head on each sheet, every row, the margins | browser | CI | the table |
| A planted fault for each rule | browser | CI | the checks |
| Forced colours, both schemes | reference image | CI | colour |
| A screen reader on a comparison, a trend, a row; a page on paper in grey | by hand | the user | the components |

Run here, in a scratch copy, by `source/all.sh`, about 40 seconds; results whole in `source/checks/`:

| Check | Seen | Faults at the end | Planted, and missed |
| --- | --- | --- | --- |
| Unit tests | 16 | 0 | — |
| Pages, 1920 to 320 px, light, dark, 200% text, a reader's spacing | 91 views | 0 | 58, 0 |
| Places | 1 view of 11 | 0 | 2, 0 |
| Canvases | 6 | 0 | 14, 0 |
| Print | 3 sheets, 15 rows | 0 | 3, 0 |

What failed on the way, all fixed: a drawing 0 px wide in a flexible row; a table that broke in a narrow box; a third sheet with no head; grey text at weight 400; the plate of the forced colours over the title; two planted faults that changed nothing or that no rule saw; a rule that called right work wrong. Two more came when this folder was run alone, in a clean copy: the print check read the files of an earlier run when its browser did not start, and now a step that fails stops the run. And the tool that keeps the renders in 256 colours had turned the violet of the node light blue, since its check looked at the eight commonest colours only; its first fix turned the lines of the grid grey. Now the colours of every area and of the lines are exact, pixel by pixel; what moves is the edge of letters (`source/checks/kept.txt`).

Rejected options that failed: "Not clear" in two rows at 158 px, with which the composition refused 5 of its 27 real results; files for page media, which said in a second way what the space already says; one word, "print", for a sixth medium.

## Plan

Each increment is a pull request, green and reverted alone. All but the first wait for the tokens of the type, which bring `dimension` and `medium` to the reader.

1. **The colour of the step.** `armorer/tokens/theme/light.tokens.json`, `dark.tokens.json`, `contrast.json`. Tests: contrast, schemas.
2. **The measures.** `data.tokens.json`, `mark.tokens.json`, the files of sheet, slide and cover, the resolver, and the list of media in the reader. Tests: ADR 0043's.
3. **The contract.** The schema and its reading, with every published result. Tests: verdicts, claims, refusals.
4. **The comparison.** Its style and the 32 states as one list. Tests: words, marks, places, tree, images.
5. **What a canvas gets.** The composition builds on it.
6. **The results table.** Tests: three forms, print, tree.
7. **The trend.** Tests: the rule, the step, tree.
8. **The specimen drawn again**, in place of the bars of the colour foundations.

`/progetta` decides the language of the reading and its files.

## To decide and sign-offs

All asked on 2026-12-24, each with its costs in the question.

| Question | Recommended | Answer of the user |
| --- | --- | --- |
| Sign-off: the foundations, with the names and the contract made public | sign | signed (ADRs 0040, 0043) |
| Sign-off: comparison | sign | signed (ADR 0040) |
| Sign-off: trend | sign; or all the series, twice as tall | signed (ADR 0042) |
| Sign-off: results table | sign; or shorter on a phone, with no runs | signed (ADR 0040) |
| A cover that is not clear: the first answer, two rows at 158 px, or the 112 px that the composition had signed meanwhile | one row, 112 px | one row, 112 px, as ADR 0039 says |
| A line in `craft.md`: "A table that goes on over a second sheet repeats its head there: each printed sheet is read alone." | add | added |

Told in the questions as costs: large text leaves "One run" and two outcomes; "+227%", "×3.3" and "all equal" disappear; more than three things are refused; the thin line of a trend passes under some marks; the unit has no column of its own under 80rem.

For other works, not changed here:

- The composition of the canvases: its source and author lines are in the secondary ink at weight 400, which the type refuses; four covers too wide and three zeros with no place wait for its answer.
- monados: `clear()` in `../monados/benchmarks/history.py` compares floating numbers, so a difference of exactly 10% can fail; and the published page of the disks says "−100%" with two fragments left.

## Independent critique

Level: full. PENDING: at this level the critics of `/direzione-critica` read the design. No critic and no reader with an empty context saw this round.

## Sources

- The signed work: ADRs 0018, 0029, 0033 to 0039; the crit and the first round named above.
- On branches not merged, read with `git show` on 2026-12-24: the composition of the media (22564d2; its engine at 90e3d7d with the two patches of its second crit), space and shape (b5a4357), type foundations (8640ecf), motion (be2ad77), and `origin/main` (0179696) for colours, contrast, icons and the media of a page. Their numbers of ADRs cross these: they change at the merge.
- Results of Monad: `../monados/benchmarks/results/`, last entries of December 2026, copied in `source/src/cases.json` and `every.json`.
- Sea ice: Fetterer, F., Knowles, K., Meier, W. N., Savoie, M., Windnagel, A. K. and Stafford, T. (2025), Sea Ice Index, version 4, G02135, National Snow and Ice Data Center, https://doi.org/10.7265/a98x-0f50; monthly files of the northern hemisphere, read on 2026-12-24.
- Design Tokens Format Module and Resolver 2025.10, as the repository pins them. APCA by the Go code of the repository, at the versions of ADR 0006.
- Typefaces: Barlow, Inter, Literata, JetBrains Mono, SIL Open Font License 1.1; not here, their SHA-256 in `source/fonts.sha256`.
- Renders: `source/shots.sh` with `source/jobs/`, by Chromium 159 without a window at scale factor 1, Node 22, Python 3; forced colours by `source/src/forced.mjs`; the printed page turned into images by Poppler. How to make them again: `source/README.md`.

Not verified: a screen reader; paper; a browser other than Chromium 159; the image on every client of GitHub; scale factor 2; a trend that leaves zero; the contrast that a mark of 2 px should have; the design by a person who has not seen it. The insight of the brief is still assumed.
