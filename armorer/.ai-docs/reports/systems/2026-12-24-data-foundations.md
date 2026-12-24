<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# System of the data foundations, 2026-12-24

- Skill: `/sistema-progetta`
- Commit: 142e253b6aae5136c2113c13a82f8f43aaea7589; the colours and the contrast formula from `origin/main` at 3d1dd03
- Route: `.ai-docs/reports/directions/2026-12-24-data-language.md`, route A (ADR 0034)

## Summary

- Every run is a level line a third of the text thick, cut from the next by a third of itself, as high as its value over a drawn zero. A thin step joins two medians when the difference holds; a short one shows what the rule asked when it does not.
- Nine measures are tokens under `data.<part>`, with a value for each medium, and the step has a colour of its own, `color.data.step`. Everything else is computed from the runs, the verdict included.
- Three components read them: the comparison, with the shape it gives to a slide, a cover or a sheet; the trend; the results table. None asks for a touch.
- Level: full: it adds published tokens and component interfaces. `/direzione-critica` reads it next.

Words of this report. A *run* is one execution of a measurement. The *median* is the middle run. A result *holds* when the medians differ by 10% or more and no run of one group mixes with those of the other: the *rule*. The *step* is the line between two medians. The *node* is the violet mark on what holds. A *lane* is the width one run takes. A *canvas* is a page of a fixed size: a slide, a cover, a composed A4 sheet. The *carrier* is what holds a drawing: a page or a canvas.

## Goals

The success criteria of the brief, `.ai-docs/reports/briefs/2026-12-23-data-language.md`, and how each was seen.

| # | Goal | How it was seen | Result |
| --- | --- | --- | --- |
| 1 | The runs speak | two critics with an empty context, on `reader-drawings.png`, no title nor claim | met: 5 cases of 5, both |
| 2 | A wrong title is caught | a third one, on `reader-titles.png`: two titles reversed, one right | met: both caught, the right one passed |
| 3 | Every run is there | marks counted against the raw runs, on 85 pages | met: 0 missing |
| 4 | The mark follows the rule | the verdict computed again from the runs by the check | met: 0 wrong, one node in a view |
| 5 | Values or a grid | the check; three values read from the ice trend by the critic | met: 12.5 for 12.53, 3.6 for 3.57, 11.3 for 11.22; half a step is 2.5 |
| 6 | True distance | each mark against its value from the drawn zero | met: within 1 px |
| 7 | Data first | three images in grey | met: the data named first in 3 of 3; run 6 px, grid 1 |
| 8 | A trend keeps its runs | each point is one value, and the page says so | met on the two trends; a trend of repeated points was not drawn |
| 9 | A table is read whole | 320 px, 200% text, the reader's own spacing | met: nothing lost, no sideways scroll |
| 10 | The claim has the size of its lines | the check on the pages | met: within 1 px |
| 11 | The right form | the critic given the content alone | met: 7 of 7; "two waits" the least certain |
| 12 | On each medium | pages, A4, slide, cover, README image | met in Chromium; no paper print |
| 13 | The target holds | 70 pairs of colours | met: 0 under |
| 14 | The task test with people | — | later, when the user allows it |

Two more of this run. A screen with a new kind of result is built with no new token: the specimen of the colour foundations was drawn again so (`specimen-1440-light.png`, `specimen-1440-dark.png`, `specimen-390-light.png`). Each of the 31 published results collected here that has a rule (disks, network, boot) is drawn on every canvas or refused by name: of 93 drawings, 89 with no fault and 4 refused (`every-result-slide.png`, `every-result-a4.png`, `every-result-cover.png`).

No question was asked before the design: the brief and the route settle the scope. The answers of the user are in "To decide and sign-offs".

## Non-goals

- Interaction: the data is still and complete (the user decided, ADR 0033).
- The relation between two measures, maps, parts of a whole: out of the brief.
- A plot with several series: `color.data.series.1` to `.4` are not read here; each series has its own small drawing.
- Where the step stands on a canvas, the thin lines, the node and the claim: the composition of the canvases decides them. The step on a page is decided here.
- Uncertainty beyond the runs, as intervals: Monad publishes its runs.
- Any code in `armorer/`: `/progetta` designs it.

This design starts from work the user signed on the same days, not yet merged: the type foundations (text 18 on 28 px, sheet 16 on 25, slide 36 on 56, cover 56 on 70), the space foundations, and the composition of the canvases (margin, width of the thing, step on the axis, line from the claim to the node). The user chose the same order for the space. Its increments wait for the tokens of the type.

## Foundations

### 1. One law for the thickness: thirds

- Drivers: the claim is checked by eye (ADR 0033); one form on every medium (ADR 0034); few decisions (principle 10).

| Option | Data before the grid | Step told from the runs | Reads in a small space | One rule |
| --- | --- | --- | --- | --- |
| Status quo: the route, 6, 5, 4, 3, 9 and 18 px by hand | yes | yes | yes | no: six numbers |
| A third of the text, 6 px at 18 (chosen) | 6 to 1 | yes, by weight | yes | yes |
| 4 px everywhere | 4 to 1 | weak: 4 against 2 | yes | yes |
| Half the text, 9 px | 9 to 1 | yes | no: covers small differences | yes |

- Chosen: run = text / 3; cut and step = run / 3; the line of zero and grid = 1 px, 2 on a slide, 3 on a cover. Renders: `options-weight.png`.
- Without the cut, runs that agree melt into one bar and their number is lost.
- Loses on: a run of 6 px hides a difference under 3 px. Accepted: such a difference is written in figures (criterion 6).
- Would change it: a text size that is not a multiple of 3 where pixels are few. The sheet already has 5.333 px, drawn soft on a screen, sharp in print.
- Confirmation: the test that computes the run from the text of each medium.

### 2. A small run where the lanes are narrow

- Chosen: two thirds of the run (4 px on a page, 8 on a slide), with a cut of a quarter, for rows of a table and lanes under 0.625rem.
- Status quo, one size: in a row the 6 px run closes the difference (`options-row.png`); with 48 years on a phone it becomes a dot (`options-trend.png`).
- The exception: 8 px on a cover, not 12. At 12 a group of ten is a line of dots when the cover is seen at 390 px; at 6 it fades (`options-cover.png`). The law gives way there, and the token holds the number.
- A lane needs 1.3 times the thickness, or the run is a dot. So a cover holds 27 lanes and a sheet 52: past them the shape refuses, and the carrier uses a sentence or a table.

### 3. The ink of a run and of the step

- Chosen: runs in `color.data.series`, the step in the ink of the text by a name of its own, `color.data.step` (the user decided).
- Runs in the ink of the text: the step melts into them (`options-weight.png`, second column).
- Status quo, the step reads `color.text.primary`: the same pixels, but a mark follows a decision made for words. It wins if the system must have as few names as it can.
- Risk: the run against the step is Lc 11 in light. The two are told apart by weight, place and direction, never by contrast; in grey they still are.

### 4. "Why not?" gets a short step

The route left it open: 200 µs against 214 stand apart, and the rule asks 10%.

| Option | A stranger reads it | Adds |
| --- | --- | --- |
| Status quo: words alone | no: "nothing visible says so" (critic) | nothing |
| A short step as long as the rule asks, with a cap and "10%" (chosen) | yes: "a minimum difference that B would have to pass and does not" (critic, unaided) | one mark |
| A line to pass across the second group | it touches runs and values when the miss is small | one line, on the data |
| A closer look by default | yes, but the first drawing no longer starts at zero | a second drawing |

- Chosen by the user. It has no node: nothing holds. Renders: `options-why-not.png`.
- On a canvas the short step is not drawn: the step is on the axis there, and the proof says the miss in words.
- Risk: it is taken for a result. Its cap, its "10%" and "Not clear" say otherwise; one critic read it right, so this is one case, not a proof.
- The closer look stays as a second drawing for a page that needs it, in per cent from the first median.

### 5. The height of a drawing

- Chosen: 8 lines of text on a page (14rem); a line and a half in a row of a table; on a canvas the carrier gives it. The gap of two groups is a line and a half, and the step stands in its middle.
- Computed, not compared on renders: under 8 lines the 10% that the rule asks is smaller than the text beside it (at 6 lines, 17 px against 18; at 8, 22). More height adds distance to every page for a difference that is already seen.
- Height and widths are in `rem`, so they grow with the text of the reader.

### 6. What is written on the data

- Up to five runs: every value on its line, the median in 600. More: the median on its line, the range under the name. Runs all alike: "all equal".
- The first group writes above its runs, the others below; the name stands under the first run. The unit, "more is better" and the number of runs stand once, under the zero.
- One precision in a drawing: two decimals when its smallest median is under 10 and it is not a count.
- On a canvas the value stands on its line too. The first version wrote it under the group, as the composition did, where a reader took one value for the other. Now the drawing looks for a free place next to the median, above or below; when the top is full it gives back a line of height; when none is free it refuses. It says which words had no room, so that the proof says them.

### 7. Pairs are drawn as differences

When each run of one group has its partner in the other, as one test under two settings, two sorted groups lose the pairs. Chosen by the user: each line is one pair, the second less the first, sorted, and zero is "no difference" (`pairs.png`). Real case: `fast` waits less than the NixOS default in 22 of 30 pairs. No median is written: it falls in an empty gap there. Two groups in the same order keep the values but make the eye jump once a pair; no form at all leaves it to words.

## Colour

No ramp, no hue and no new value: one role is added. Contrast by the Go formula of `origin/main` (`internal/contrast`), `source/contrast/`: 70 pairs, 0 under the target. The lowest value of each, over both themes, the Evidence, Product and Brand contexts, page and raised surface:

| Part | Role | Target | Light, page | Dark, page | Lowest |
| --- | --- | --- | --- | --- | --- |
| Run | `color.data.series.$root` | 45 | 82.3 | −49.1 | 47.8, dark raised |
| Step | `color.data.step` | 45 | 96.8 | −96.0 | 94.7, dark raised |
| Zero and grid | `color.border.structure` | 30, as structure | 56.5 | −52.3 | 50.9, dark raised |
| Node | `color.mark.node` | 45 | 45.1 | −48.1 | 45.1, light page |
| Names and values, 18 px | `color.text.primary` | 75 | 96.8 | −96.0 | 94.7, dark raised |
| Ranges in a table, 18 px | `color.text.secondary` | 75 | 85.4 | −77.9 | 76.5, dark raised |

- The node passes by 0.1 on the light page; its ring in ink carries it there.
- Opacity is never used on a mark.
- Forced colours: the marks are borders, so they stay, and the gap around a run takes `Canvas` (`forced-cases.png`, `forced-table.png`, `forced-trend.png`).
- Deficiencies of colour vision: nothing is said by hue; the violet has its ring, its place and the step.

## Type

- All words of a drawing are the data role of the type foundations: Inter, tabular figures, at the text size of the medium. No smaller size exists for a label.
- 600 for the median, the difference and the name of a trend; 400 for all else. A name that is code is in JetBrains Mono.
- The type foundations close the space between words in a claim by 0.1 em: "Not clear" reads as one word. The pages here give it back for claims made of words. The composition found the same; it is the type's to fix.

## Space, layout, shape and elevation

- A drawing starts one line under its claim and takes the column of the text. It never sets the size of the claim.
- Forms by the width of the container, never of the window: comparisons change how much they write, trends the number of columns, tables have three forms (80rem and more; under 80rem and in print; under 42rem, stacked).
- The plot of a trend keeps at least 72% of the column in every view checked, at 200% text too; the brief asks two thirds.
- Shape: lines with square ends, no radius, no fill, no shadow, no box. The node is the only circle.

## Icons and motion

None. The node is a mark of the colour foundations.

## Tokens

- Tier: semantic, read by the three components. No primitive is added: the numbers are fractions of the text.
- Grammar: `data.<part>.<measure>`, beside `color.data.<role>`. A name says the part, never a size, a colour or a kind of chart (the user decided). `run-small` is the second size of the run.
- Modes: the modifier `medium` of the type tokens: `wide` and `narrow` share the base values, `sheet`, `slide` and `cover` have their own. Slide and cover hold only `run`, `run-small` and `scale`: there the step is the thickness of the composition and the height comes from the carrier.
- Format: DTCG 2025.10, type `dimension`. Every file passes the official schemas.
- Generation: the style sheet from the tokens, by the generator of the tokens. The Go reader today refuses `dimension` and a set after a modifier: the tokens of the type bring both.

| Token | Page | Sheet | Slide | Cover |
| --- | --- | --- | --- | --- |
| `data.run.thickness` / `.gap` | 0.375 / 0.125rem | 5.333 / 1.778 px | 12 / 4 px | 18 / 6 px |
| `data.run-small.thickness` / `.gap` | 0.25 / 0.0625rem | 3.556 / 1 px | 8 / 2 px | 8 / 3 px |
| `data.step.thickness` | 0.125rem | 1.778 px | — | — |
| `data.scale.thickness` | 1 px | 1 px | 2 px | 3 px |
| `data.plot.height` | 14rem | 200 px | — | — |
| `data.row.height` | 2.625rem | 37.5 px | — | — |
| `data.group.gap` | 2.625rem | 37.5 px | — | — |

The files are `source/src/tokens/`. The colour role, in each theme:

```json
"step": {
  "$description": "The step that joins the medians of two groups when their difference holds, and the short one that stops at what the rule asked: the ink of the text, by a name of its own.",
  "$value": "{primitive.neutral.20}"
}
```

In dark its value is `{primitive.neutral.95}`; Brand is dark in both themes and needs none of its own.

## Components

### Comparison

- For: two or three things measured more than once, a claim to check. Not for: one value (a sentence), many results (the table), a change over time (the trend).
- Anatomy: runs, step with its node, values, names, the line of zero with its words.
- States, 17, each with real data: holds; a loss that holds; less is better; runs that cannot vary; one run far from its group; not clear, the runs mix; not clear, too little, down and up; five runs; ten; thirty; two outcomes in one group; three groups; groups of unequal size; one run; no result; a closer look. `states-phone.png`, `states-phone-dark.png`, `states-wide.png`, `states-wide-dark.png`, `states-least.png` (320 px).
- One run has no median, no range and no step: "One run of each, so nothing is claimed". A group with no result keeps its place and says why.
- Behaviour: none. It takes no focus and no pointer.
- For assistive technology it is a table named "<measure>, <unit>", a row for each group, its name as row header, every value in the order drawn; the marks are decorative. Read in the accessibility tree of Chromium.
- Words: the name of the thing, as the text calls it; the unit once; never "winner", "fast" or "slow" in the drawing.
- Reads: `data.run`, `data.run-small`, `data.step`, `data.scale`, `data.plot`, `data.group`, `color.data.series`, `color.data.step`, `color.border.structure`, `color.mark.*`, `color.text.primary`, the type role of data.
- Interface: `measure`, `unit`, `better` (`more`, `less` or none), `groups` of `name` and `runs`, `rule` (`percent`, `apart`). The verdict is never an input: it is computed.

### The shape, for a carrier

The contract that the composition of the canvases asked for. It takes the same result, with the medium, the width, the height and the text of the slot, and gives back:

- the drawing, with no step;
- `levels`: for each group its name, its value, and where its line starts, in the slot;
- `holds` and `why`: `holds`, `too little`, `mixed`, `one run`, `missing`;
- `statistic`: `median`. The claim over it is computed from the same statistic;
- `text`: the alternative, with every value;
- `left`: the words that had no room, which the proof must say.

It refuses, by name, when a run would be a dot or a value has no place. A cover writes the values only: the proof names the things. Renders: `slide.png`, `slide-dark.png`, `slide-not-clear.png`, `slide-1280.png`, `cover.png`, `cover-390.png`, `cover-not-clear.png`, `a4-piece.png`.

### Trend

- For: values in order of date or load. Not for: a comparison of two medians.
- One drawing for each series, all on one scale from zero. Its name stands on a line of its own above, in 600: beside the grid, "20 March" was read as a date.
- A grid of at most five lines, its values in a column at the left; the first and the last date always written, then those that leave the smallest gaps.
- A gap in the data is a gap in the line, and the note says it. A trend that leaves zero says so in its title; none was drawn.
- For assistive technology: a table of date and value for each series.
- Interface: `unit`, `lanes` (the dates), `series` of `name` and `runs`, `note`.
- `trend-1440-light.png`, `trend-1440-dark.png`, `trend-390-light.png`, `trend-320-light.png`.

### Results table

- For: finding one result among many. Not for: showing one claim.
- Columns: unit and direction, measure, median and range of each thing, the runs, the difference. A row draws its runs on its own zero; it has a step and no node, since many rows hold at once.
- The difference is in words: "−34%, worse", "+178%, better", "not clear". No colour says good or bad.
- One unit and one precision in a group of rows; figures aligned at their end.
- Under 42rem each result is a block: its name, then each value beside its label. Nothing scrolls sideways and nothing is dropped.
- It stays a table for assistive technology at every width, read in the accessibility tree at 390 px.
- Limit: on a second printed page the header is not repeated.
- `table-1440-light.png`, `table-1440-dark.png`, `table-390-light.png`, `table-320-light.png`, `a4.pdf`, `a4-page-1.png`, `a4-page-2.png`.

## Patterns and guidelines

`guides.png` shows six rules, each done and not done, on real data: draw every run, never its median alone; the step stands only where the rule holds; every scale starts at zero; values or a grid, never both; a name stands at its line; a loss is drawn as a win. Then three sentences: a result that holds, one that is not clear, one run.

- A claim with its chart: claim, proof, drawing, in this order (`cases-1440-light.png`, `cases-1440-dark.png`, `cases-390-light.png`, `cases-320-light.png`).
- One or two values are a sentence, with sample and range: "1291 MiB/s, 3 runs, 1225 to 1364".
- A README holds text or a table; a chart may join it as one image of 288 px, light and dark, with all its words in the text (`readme-light.png`, `readme-dark.png`).
- **A claim is true in the unit the drawing shows.** This report first wrote that the ice shrinks most in September, true in per cent (−32%). The drawing shows million km², where March lost 2.21 and September 2.24. A critic saw it. The claim now says what is drawn, and the per cent stands beside it. The user added the rule to `craft.md`.

## Governance and doors

- Version: 0.x until the first product uses it (ADRs 0011 and 0012). From 1.0.0: a new token or component is a minor version; a changed measure is a minor version with its renders, as for the type; a rename, a removal or a change of meaning is a major one.
- One-way doors: the names under `data.*`; `color.data.step`; the fields of the four interfaces. Each changes from 1.0.0 only through a `$deprecated` alias kept for one major version, with a test that reads the old name.
- The rule of 10% is data of a result, not a token: a study may state another, and the drawing writes it.
- Consumers today: none. The pages of the benchmarks, the README and the slides are the first expected.
- A need goes through `/sistema-progetta`: its view, the missing form, and why the present ones fail. A local thickness or a second chart style is refused.

## Pre-mortem

A year later the products copy around it. The three likeliest reasons:

1. **The data does not fit.** More runs than lanes, values with no room, a group at zero. Held true: trying the 31 results on the canvases, 12 of 93 drawings found no room. The shape now finds a place or refuses by name, and 89 of 93 pass.
2. **Someone draws one number.** The runs were not kept, so a bar comes back. The component has "one run" and "no result", and says what is not claimed.
3. **Two works draw the step differently.** On a page the step is in the drawing, on a canvas on the axis. The shape gives levels and verdict as data and never draws a step; the measures of the axis stay with the composition.

## Tests

| Test | Level | Runs in | Confirms |
| --- | --- | --- | --- |
| The verdict on the published comparisons of the disks, and at 9.9, 10 and 10.1% | unit | the unit tests | choice 4 |
| Each run, cut and step is its fraction of the text, but the cover's small run | unit | the unit tests | choices 1 and 2 |
| The pairs of the run, the step, the grid and the node in `contrast.json` | unit | the unit tests | choice 3 |
| The token files against the official schemas; the generated files byte for byte | unit | the unit tests | the format |
| Every published result shaped on every medium, or refused by name | unit | the unit tests | choice 6 |
| Marks counted, distance within 1 px, words apart, one node | browser | CI | goals 3 to 10 |
| Name, rows and values in the accessibility tree | browser | CI | the components |
| A reference image of each state in each theme | browser | CI | all |
| A seeded fault for each rule of the check | browser | CI | the check itself |
| A screen reader reads a comparison, a trend and a row | by hand | the user | the components |
| A page printed on paper in grey | by hand | the user | goal 12 |

Run here, in a scratch copy: the check of `source/run-checks.sh` on 85 pages, no fault at the end: 1920 to 320 px, light and dark, text at 200%, the reader's spacing, the states, the README image, the canvases. 21 seeded faults, 21 found. On the way it found: 93 faults, then 11, 4 and 19, all fixed. After the sign-off, trying the 31 results on the canvases gave 12 refusals, then faults on each of the three media (a value away from its line, runs as dots); fixed as in choice 6. The check itself had let two nodes pass on the A4 page: its rule is now one at most, with its own seeded fault. Rejected options that fail: 12 px on a cover makes dots; the text's ink hides the step; the line to pass crosses the values.

## Plan

Each increment is a pull request that is green and reverted alone. All but the first wait for the tokens of the type.

1. **The colour of the step.** `color.data.step` in `armorer/tokens/theme/light.tokens.json` and `dark.tokens.json`, its pairs in `contrast.json`. Tests: contrast, schemas.
2. **The measures.** `data.tokens.json` and its files for sheet, slide and cover, in the resolver. After the reader takes `dimension` and `medium`. Tests: schemas, fractions of the text.
3. **The verdict and the comparison.** The verdict, the drawing and its style, the 17 states as one list. Tests: verdict, marks, tree, images.
4. **The shape for a carrier.** The contract of the canvases, with every published result. The composition builds on it.
5. **The results table.** Tests: the three widths, print, tree.
6. **The trend.** Tests: scale, dates, tree.
7. **The pairs, and the specimen drawn again.** Pairs, closer look, the bars of the colour specimen replaced.

`/progetta` decides the language of the renderer and its files.

## To decide and sign-offs

All asked on 2026-12-24.

| Question | Recommended | Answer of the user |
| --- | --- | --- |
| Names of the measures, a one-way door | `data.*` by part | `data.*` by part (ADR 0035) |
| Colour of the step, a one-way door | a new role, `color.data.step` | the new role (ADR 0035) |
| "Why not?" | the short step | the short step (ADR 0036) |
| Pairs | one line for each difference | one line for each difference (ADR 0037) |
| Sign-off: the foundations | sign | signed (ADR 0036) |
| Sign-off: comparison, trend, results table | sign all three | all three signed (ADR 0037) |
| The rule on a claim over a drawing, in `craft.md` | add | added |

Changed after the sign-off, and told to the user in the reply: on a canvas the value moved from under its group to its line, as the signed route says; the line from the claim to the node, decided the same day for the composition, was added; the A4 page keeps one node. No page of the web changed by a pixel.

## Independent critique

Level: full. PENDING: at this level the critics of `/direzione-critica` read the design. The three critics used here, with an empty context, were readers of the renders for goals 1, 2, 5, 7 and 11, not judges. They read the pages of the web; the canvases changed after them and were read by nobody but the lead.

## Sources

- The signed work: the brief and the route named above; ADRs 0018, 0029, 0033, 0034. On branches not merged, read with `git show`: type foundations (960c1b6), space and shape (73101e1), composition of the media with its crit (de1469b).
- Results of Monad: `../monados/benchmarks/results/`, `disks`, `network`, `boot`, `audio` and `memory`, last entries of December 2026, copied in `source/src/cases.json` and `results.json`.
- Sea ice: Fetterer, F., Knowles, K., Meier, W. N., Savoie, M., Windnagel, A. K. and Stafford, T. (2025), Sea Ice Index, version 4, G02135, National Snow and Ice Data Center, https://doi.org/10.7265/a98x-0f50; monthly files of the northern hemisphere, read on 2026-12-24. December has no value for 1987 and 2026.
- Design Tokens Format Module 2025.10 and its JSON schemas, as the repository pins them.
- APCA by the Go code of the repository, at the versions of ADR 0006.
- Typefaces: Barlow, Inter, Literata, JetBrains Mono, SIL Open Font License 1.1; not here, their SHA-256 in `source/fonts.sha256`, equal to those of the earlier reports.
- *Personal Brand → Main*, read through the Figma MCP before the route; nothing of it is in a render. No image or icon of others.
- Renders: `source/render.sh`, with the fonts placed in `source/fonts/`: Node 22, Python 3, Chromium 159 without a window at scale factor 1; stored in at most 256 colours. The three sheets of every result: slide and cover at half size.

Not verified: a screen reader; paper; a browser other than Chromium 159; the image on GitHub; the canvases by an empty eye; a trend with repeated points, or one that leaves zero; the table with more than two things; the composition's second round, still open, which may move the axis; scale factor 2, looked at on the cases only. The insight of the brief is still assumed.
