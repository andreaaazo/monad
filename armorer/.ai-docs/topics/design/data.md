<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design: the data language

A part of `.ai-docs/topics/design.md`: what charts and tables add to it. From the brief
the user signed on 2026-12-23 (ADR 0103),
`.ai-docs/reports/briefs/2026-12-23-data-language.md`, which holds the success criteria
and the six real cases every crit is judged on, from the route the user chose on
2026-12-24 (ADR 0104), and from the foundations, signed the same day in their third round
(ADRs 0105 to 0116), `.ai-docs/reports/systems/2026-12-24-data-foundations-3.md`, which
answers the 23 findings of their second and last crit. Of it three parts are
built: the colour of the step and the measures, in `tokens/`, and the contract of a result, in
`results/` (`.ai-docs/code/results.md`).

Its part, `.ai-docs/topics/design/data/contract.md`, has the contract of a result and what is said of
it on each medium.

## Idea

What who draws or claims a result must do is in `docs/results.md`; here stay the reasons, the rejected
forms, and what no page says yet.

Proposition: in Monad's charts and tables, the reader can check the claim with their own
eyes. Idea: draw every run, mark what holds.

- A *run* is one execution of the measurement; the *spread*, how far the runs of one thing
  lie from each other. A result *holds* when it passes a rule written beside it.
- The runs are drawn alike and plain. The claim and the violet node come only when the
  result holds: at most one node in a view, whoever wins. "Not clear" has its words and
  no node.
- The space between two groups shows the size of the difference, never the verdict: in 4
  of the 26 "not clear" comparisons of Monad's disks the runs stand apart.

## Direction

Route A, "Runs that agree draw one line; a difference that holds is a step in it" (the
user decided on 2026-12-24, ADR 0104).

- A run is a level line at the height of its value over a drawn zero, end to end with the
  next, from the lowest to the highest; in a trend, by date. The page says the order in
  words.
- The value stands over its line, the level in 600; the name under the lowest run; the
  unit, "more is better" or "less is better", the number of runs and "lowest first" at the
  zero.
- Where a result holds, a thin line leaves the median of the first group, steps, and
  reaches that of the second: the step is the size of the claim, up or down alike, with
  the node at its corner. Where it does not hold there is no step.
- A trend draws the series its claim names, side by side on one scale, with a grid and no
  values, and the step from the median of the first values to that of the last (the user
  decided, ADR 0108). It holds when no value of one end mixes with those of the other, and
  the page writes that rule (the user decided, ADR 0112). Its foot says what each series is
  found to do, "not clear" as much as "it holds".
- A row of a table holds the levels, the ranges, its runs on its own zero, and the
  difference.
- "Why not?": where the runs stand apart by less than the rule asks, a short step goes as
  far as the rule asks and ends in a cap with "needs 10%", with no node (the user decided,
  ADR 0106); the real miss stands under the name. On a canvas it is not drawn: the sentence
  says the miss (the same ADR).
- Up to five runs every value is written where it has room; otherwise the level on its line
  and the range under the name; runs all alike, "all 400".
- One run and two outcomes have no large text: a title, their sentence and the drawing. On
  a cover "Not clear" is one row of 112 px, where a win is 158 (the user decided twice, ADR
  0109).
- On a canvas (a slide, a cover, a composed sheet) the value stands on its line too, and the
  name of a group with it, by "The route" of `composition.md`, not under the lowest run;
  the composition draws the step on its axis from the levels it is given. A value stands
  over the run of its median where there is room, and the two values never stand side by
  side between their two lines. On a slide each name has its lowest and its highest beside
  it, "NixOS default, 90 to 154", on both groups or on none: none where a name has to stand
  in the row of its value (the manager session, on the user's delegation, 2026-12-30).

## System

- Thirds: a run is a third of the text, its cut and the step a third of the run. A small
  run, two thirds of it, serves rows and lanes under 0.625rem; on a cover it is 8 px, not
  12, or ten runs are dots at 390 px (ADR 0106). A lane under 1.3 times the thickness is
  refused on a canvas; on a page the run thins to it, never under 2 px.
- Tokens (the user decided, ADR 0105): `data.run`, `data.run-small`, `data.step`,
  `data.scale`, `data.plot`, `data.plot-small` (`data.row` until ADR 0169), `data.group`, and
  `mark.node`, its ring included, with `mark.ring`. Those of a page list their media, `wide`, `narrow`
  and `sheet`, and are an error on a slide or a cover (ADR 0113). The colours are `color.data.series.$root`,
  `color.data.step`, `color.border.structure` and the node; on the page the step stays at
  least Lc 14 stronger than its runs. All are in `tokens/`, one file for each medium (ADR 0078), and
  the style sheet holds them for a window and for paper: `.ai-docs/code/tokens.md`, "The result".
  The error on a slide or a cover comes with the increment of the canvases (ADR 0132, "Open points").
- The words of `color.data.step` keep two marks to a web page: the short step, which a canvas
  does not draw (ADR 0106), and the line of a level, which a canvas draws in structure. Where
  ADR 0105 says less, the words of the token are the ones to follow.
- Contrast: 60 pairs, none under its target. The node on the light page is at Lc 45.1
  against 45, and its ring carries it. No secondary ink on a drawing: its words are at 400.

## Components

The user signed the three twice on 2026-12-24 (ADRs 0107 and 0110); in the third round the
user signed the trend, and the session the user delegated signed the comparison and the
table. None asks for a touch.
Each takes a result, and nothing else.

- Comparison: one to three things, two outcomes, pairs, a closer look; 23 states and 17 of
  edge data, one list. It holds 284 px in any place a product puts it, and is not designed
  under that. What it cannot draw it refuses by name.
- Trend: a drawing for each claimed series on one scale, its name and its two levels over
  it, at most five lines of grid.
- Results table: levels, ranges, runs, and the difference in words; three forms by the
  width of its own box. A row has a step and no node. The sentence over it counts what
  holds, and says that a yes or a no is not counted. On paper its head is on each sheet.
- A canvas gets the same result; of 77 real ones of two things 76 fit a slide, 76 a sheet, 62
  a cover, and the others are refused by name. Six more have one run, and claim nothing.
- Pairs are one line for each difference, over a zero that means "no difference" (the user
  decided).

## What is supported

- From the start: comparison between systems, repeated runs, change over time or with
  load (the user decided). Not the relation between two measures.
- Still and complete: everything is read without touching, on every medium; interaction is
  outside the brief and may only add (the user decided).
- In a README on GitHub a result is text or a table. A chart may join it as one image,
  light and dark, composed for the narrowest column, never scaled, its words all in the
  text too.

## Principles of the product

- Every run over one clean number: a repeated result always shows its spread (the user
  decided), drawn in a chart, written as a range in a table or a claim. A single run, or
  runs that were not kept, say so.
- Words on the data over scaffolding around it: names and values on their marks. A grid
  only when the values are not written, in one direction and with few lines, and never
  neither (the user decided). A legend only when a name has no room; four series at most.
- True distance over a closer look: a comparison always starts at zero (the user decided).
  A closer look is a second drawing, each run as its distance in per cent from the median
  of the first group. A trend starts from zero too, always (the user decided, ADR 0168).
- "Not clear" over a win on every line: a win, a loss and "not clear" have the same size,
  weight and place (the user decided), but for the size on a cover (ADR 0109).
- One form in the text over a chart and its table side by side: a chart to judge, a table
  to find one value among many, a sentence for one or two. The other form is one step
  away.
- A claim whose proof is a chart is as tall as its lines of text: unit, sample,
  conditions, limits. The chart stands below and never sets the size (the user decided).

## Accessibility target

- Each mark is at Lc 45 or more as it is drawn, so no mark fades: the dark series falls
  under it at 90% opacity, the light one at 50% (`apca-w3` 0.1.9). Runs that would cover
  each other stand side by side; series that would, each in its own small chart, on one
  scale. A chart that must hold two to four equal series together may give each a hue, beside its
  marker and its name (ADR 0131): no component does today, and the roles wait for one.
- A chart says the same in grey. It has a short text with the claim, the unit and the
  number of runs, and its data as a table, on the page or one step away.
- At 320 px a table is laid out again, never scrolled sideways.
- A form that is not a bar, a line or a table says in one line how it is read.

## Level references

Seen on 2026-12-23, in the folder that `.ai-docs/topics/design.md` names.

| Medium | Ordinary | Good | Excellent |
| --- | --- | --- | --- |
| A comparison | `data-bench-uv` | `data-guardian-g7mmN` | missing |
| Repeated runs | `data-bench-jsfb` | `data-bench-criterion` | `data-weissgerber-1` |
| A trend | `data-carbon-line` | `data-owid-life` | `type-deck-boe` |
| A table | `data-owid-table` | `data-ons-table` | `govuk-table` |
| On a phone | `data-owid-390` | `data-guardian-nfyo5-390` | missing |
| A figure in A4 | `type-arxiv-page` | missing | `type-nature-page` |
| A slide | `type-deck-evans` | `type-deck-boe` | missing |
| A cover | `data-bench-polars` | `type-cover-vercel-kernel` | missing |

## Real content

`../monados/benchmarks/results/` keeps the runs of the disks, the boot, the sound card and
four measures by cable. The Wi-Fi medians and the memory hold one number for each result.

The trend of the sea ice, in the reports alone, is data of others: Fetterer, F., Knowles, K.,
Meier, W. N., Savoie, M., Windnagel, A. K. and Stafford, T. (2025), Sea Ice Index, G02135, version
4, Boulder, Colorado USA, National Snow and Ice Data Center, `https://doi.org/10.7265/a98x-0f50`.
Its condition of use is this citation, read on its page on 2026-12-24. A page that ships with
it carries the citation in its foot; some trials of the reports do not.

## Open points

- **For the increment of the canvases:** on a slide and on a cover the four measures of a page have the
  value of a window, 14 rem for the plot, and nothing refuses them. A search that finds no token does
  not see it: whoever draws there reads the list `media` of the token, and stops by name when it names
  `wide`, the mark of a page that flows. So does a page of A4 composed whole, though the list holds its
  medium, `sheet`. The rule, what to take in their place and the tests to write: ADR 0132.
- **For the user, before 1.0.0:** the words of `mark.node` and `mark.ring`. The data and the canvases had
  signed two texts for each; now one stands on every medium (the session
  `manager-sessioni-claude` decided on 2026-12-25, delegated by the user). Old and new, side by side:
  `.ai-docs/reports/reviews/2026-12-25-implementation-data-tokens.md`.
- The user confirmed the contract of a result on 2026-12-31: its names, kinds, closed values and limits
  (ADRs 0118 and 0170); the manager session, on their
  delegation, the names that ADR 0161 gave it later (ADR 0172). Before 1.0.0 they confirm what a
  session decided on their delegation: the decimal of a share, "+12.5%", where one more decimal does not
  give the whole one, nor do fewer that still show two figures of each level; and that a difference holds as it is written where its share reads as the percent of the rule in
  the decimals of that percent, one at least, as 12.46% for 12.5; and that a result is refused, "write
  2", where only decimals that make another difference would say that it holds, as 1 and 2% for 1.45 and
  1.60%; and that two values side by side give the difference that was measured to within a tenth of it,
  whatever the verdict (ADR 0153), which changes the numbers of 15 drawings that the user signed. No
  check asks for it.
- **For the user, before 1.0.0:** the words of the sentence of a page. Of the 73 signed results 25
  read otherwise now: the numbers of runs in the order of the names, "reaches" for "passes", a miss
  as the two written levels give it, "%" on each value, the unit once. Others had no signed example.
  And two words are new, "10% or more before rounding", only where the two written levels give less
  than the percent of the rule, as 66.7 and 73.3 (the session `manager-sessioni-claude` decided on
  2026-12-25, delegated by the user). Signed, new and why, whole:
  `.ai-docs/reports/reviews/2026-12-25-result-sentence.md`, "The words for the user to confirm".
- **For the user, before 1.0.0:** the words of the title, of the foot and of the image. A title that
  names a thing the difference is not of is refused, one signed state among them. The foot says "2
  runs" where another thing has no result, "each +2 ms" of pairs that differ by as much, "one pair" of
  one, and points of two shares; of three things whose runs differ it says the runs of each by its
  name, "medians of 3 runs with one, 3 with two and one with three". An image says "not clear" before
  a miss, with which of three things the difference is, and the runs of each where they differ. Where
  nothing is compared an image says of which thing, "only one run of B" or "no result with B", and
  "one run each" or "no result" where it is so of all, where the signed one said "one run" and
  "missing"; it names each thing as its row does, never as a sentence would; and each share has its
  "%" in its row (the session `manager-sessioni-claude`, delegated by the user, 2026-12-26). A first
  word that is a unit takes no capital. The first two of the foot and the unit were decided by the
  session `manager-sessioni-claude`, delegated by the user, on 2026-12-26 and 2026-12-25. Signed, new
  and why, whole: `.ai-docs/reports/reviews/2026-12-26-implementation-result-canvas-2.md`, "The words
  for the user to confirm", one table for the title, the foot, the image and the canvases.
- **For the user, before 1.0.0:** the words of a slide, a sheet and a cover, and of a page with no foot,
  in the same table. A cover has a colon after each name; the numbers of runs have their names; "The two
  medians are equal."; "before rounding" beside what the rule asks; "%" on both values of a share; and on
  a slide and a sheet what a run is made of, "Each run is the median of 3 moves.". And the closed list of
  the phrases (ADR 0152): a word more after 1.0.0 is a major version.
- **For the user, before 1.0.0:** nobody types a title any more, and the 13 that the user signed are gone
  (ADR 0156, decided on 2026-12-29 by the session `manager-sessioni-claude`, delegated by the user): 5
  are sentences that the data puts together, 8 the name of their measure, with its conditions. Signed,
  new and why, whole: rows 78 to 90 of
  `.ai-docs/reports/designs/2026-12-29-result-title-from-the-data.md`, five of which have their
  conditions since, in "Rows 78 to 90" of
  `.ai-docs/reports/reviews/2026-12-29-implementation-title-from-the-data.md`;
  `results/testdata/titles.jsonl` keeps each beside its new one.
- On a slide 32 of 152 values, and on a sheet 88 of 304, stand beside the run they name and
  not over it, for want of room; on a cover none.
- The composition of the canvases has no answer yet for a claim as wide as "86,776" on a
  cover, and the signed drawings of its covers of the disks do not say "VM", as decided after
  them (`.ai-docs/topics/design/composition.md`).
- A condition nobody wrote, or one that is false, is seen by no check: a person reads the
  doc of the study.
- The results of Monad take "fragments", the word of their study, where the signed drawings
  say "pieces". The save of a game, 39% fewer, is the one cover at risk of being too wide:
  the increment of the canvases measures it, and counts again what fits.
- A mark of 2 px has the target of any mark: the project has no rule by thickness.
- With a style sheet older than the colour of the step, a page draws no step, and a canvas,
  which fills it, draws it black: right on a light ground, lost on a dark one. The increments
  of the comparison and of the canvases ask who set the colour, never only which one it is.
- Under forced colours a step drawn as a border takes the ink of the system. A canvas fills
  it, and the browser leaves a `fill` as it is: in a chosen dark or in Brand, on a light
  palette, the step is near white on white (computed in the pinned browser, 2026-12-24). As a
  ground it is lost too, and so is the line of zero: `docs/web.md` tells a product to draw both as
  borders. The increment of the canvases gives them an ink of the system, or says that a canvas is
  only ever an image.
- On a run the step has only Lc 12.4 in light. It is accepted because weight, place and
  direction tell the two apart, and no doc that a product reads says so: the increment of the
  comparison writes it, with the first rule that draws the step.
- No screen reader and no paper was tried, only the PDF.
- The insight is assumed for technical readers: its studies asked the public. Its test
  waits for the user, as every study with people.
- The bars of the signed specimen, `data-*.png` of the colour foundations, have written
  values and a grid. Drawn again as `specimen-*.png` of the report, they are replaced in
  the last increment.
- `README.md`, "Proposed first trial", asks for two medians side by side with the sample
  count; by ADR 0103 it needs the runs, or their range, too. The change waits for the
  user.
- Whether a README image keeps its width on every client of GitHub was not verified.
