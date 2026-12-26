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

## Idea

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
- On a canvas (a slide, a cover, a composed sheet) the value stands on its line too, and
  the composition draws the step on its axis from the levels it is given. A value stands
  over the run of its median where there is room, and the two values never stand side by
  side between their two lines.

## System

- Thirds: a run is a third of the text, its cut and the step a third of the run. A small
  run, two thirds of it, serves rows and lanes under 0.625rem; on a cover it is 8 px, not
  12, or ten runs are dots at 390 px (ADR 0106). A lane under 1.3 times the thickness is
  refused on a canvas; on a page the run thins to it, never under 2 px.
- Tokens (the user decided, ADR 0105): `data.run`, `data.run-small`, `data.step`,
  `data.scale`, `data.plot`, `data.row`, `data.group`, and `mark.node`, its ring included,
  with `mark.ring`. Those of a page list their media, `wide`, `narrow` and `sheet`, and are
  an error on a slide or a cover (ADR 0113). The colours are `color.data.series.$root`,
  `color.data.step`, `color.border.structure` and the node; on the page the step stays at
  least Lc 14 stronger than its runs. All are in `tokens/`, one file for each medium (ADR 0078), and
  the style sheet holds them for a window and for paper: `.ai-docs/code/tokens.md`, "The result".
  The error on a slide or a cover comes with the increment of the canvases (ADR 0132, "Open points").
- The words of `color.data.step` keep two marks to a web page: the short step, which a canvas
  does not draw (ADR 0106), and the line of a level, which a canvas draws in structure. Where
  ADR 0105 says less, the words of the token are the ones to follow.
- Contrast: 60 pairs, none under its target. The node on the light page is at Lc 45.1
  against 45, and its ring carries it. No secondary ink on a drawing: its words are at 400.

## The contract

- A result is data that follows `result.schema.json`, of one of five kinds: things,
  outcomes, pairs, trend, answers (the user signed it, ADR 0110). It names its statistic,
  its rule and its conditions; three things at most. It holds the parts of its sentences:
  the words of the measure and the short name of each thing (the user signed it, ADR
  0116).
- A condition is written in the words of the doc that says how the result was measured: the
  disks of Monad are simulated, so a page says "in a virtual machine" and a cover "VM"
  (ADR 0115). Its radios and its sound card are simulated in a virtual machine too, and
  say both. The signed drawings of the Wi-Fi and of the sound leave the machine out. The two
  tables of its memory add "with a swap disk" and "without a swap disk", "swap" and "no swap".
- The words of a direction come from closed lists, and no comparison is typed by hand: not in a
  phrase, a condition, a measure, a name, a unit or `each` (ADR 0118). "Worst case" passes in the
  name of a measure; no title says "best", "worst", "highest" or "lowest".
- A title compares once, and types no figure of its own. Of two things, it names the one that the
  difference is of before its two words, and only the first after them; in a trend it speaks of the
  first series claimed. The two words that the data chooses between are a pair of a closed list, the
  one for the higher value first, and the unit says which: a time is `[longer|shorter]` or `[slower|faster]`, a rate is `[faster|slower]`, and any unit is
  `[more|less]` (ADR 0118). An outcome, and a result of one thing, have no title that compares,
  since nothing is compared there. Nor has a trend with no claims, as in the signed ones.
- A title or a phrase says "time" or "wait" only where the unit is a time, and "speed" only where
  it is a rate.
- The levels of one comparison have the same decimals: one more than the runs, at most, when
  who subtracts them would not find the difference that is written, or would find it on the other
  side of what the rule asks. Past that, the result is refused by name.
- Where the levels give a share only with a decimal, whatever decimals they take, it has one: 10,
  11, 11 against 12, 12, 12, by the mean, is "+12.5%", from 10.67 to 12.00 with the `digits` 2 that
  the refusal asks for, since who subtracts finds 12 and it rounds to 13. The session that the user
  delegated added it on 2026-12-25 to what ADR 0111 decided.
- The image of a README names each thing with its value, says of which one the difference is
  when there are three, and says "not clear, +8%" of a
  difference that does not hold, as a row of the table does. Its foot says the median or the
  mean, and how many runs each thing has, where they differ too: "medians of 3 runs and of 4".
- Where a name and its value stand on one row, on an image and on a cover, a colon parts them:
  "Fedora 42: 38". The signed covers had none.
- Two shares are points apart, on a canvas as on a page: "20 points less", never "20% less"
  (ADR 0111).
- Two systems of Monad are judged by runs apart and 10% alone: the `least` of its history is
  between two dates (ADR 0119). So the signed state "clock", drawn "Not clear", is a loss
  that holds: 5.14 s against 0.31.
- One reading gives the verdict of each later thing against the first, or of the end of each series
  claimed against its start (`holds`, `too little`, `mixed`, `one run`, `missing`), the claim, every
  word, and what a piece must say. A piece without a name, a condition or what was measured is
  refused, and the reading writes the whole sentence of every canvas: nobody types one (the user
  decided, ADR 0114).
- A cover says the order of its runs at its zero, "0, lowest first", where a run on the
  zero leaves the room (the user decided, ADR 0114).
- A level is the median or the mean. When no run holds it, it has a thin line of its own: on a
  page in the colour of the step, on a canvas in structure, as every level there.
- A difference is in per cent while it rounds under 100, from there in its unit, on every
  medium (the user decided, ADR 0111). A miss never rounds to what the rule asks, "+9.9%", and
  what holds never falls under it.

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
  of the first group. A trend may leave zero, and says so in words.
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
- The user confirms the contract of a result before 1.0.0: its names, kinds, closed values and
  limits, decided so far by a session on the user's delegation (ADR 0118), and that one thing, and a
  trend with no claims, have no title that compares, nor any "most" in a title that holds with no
  claim of it, decided the same way on 2026-12-25; and the decimal of a share, "+12.5%", where one
  more decimal does not give the whole one, nor do fewer that still show two figures of each level;
  and that a difference holds as it is written where its share reads as the percent of the rule in
  the decimals of that percent, one at least, as 12.46% for 12.5. No check asks for it.
- A title that says how it is when nothing holds (`unclear`) is prose: no check reads whether it
  is true, a word that compares or "most" in it included. A person does.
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
  ground it is lost too, and so is the line of zero: `README.md` tells a product to draw both as
  borders. The increment of the canvases gives them an ink of the system, or says that a canvas is
  only ever an image.
- On a run the step has only Lc 12.4 in light. It is accepted because weight, place and
  direction tell the two apart, and no doc that a product reads says so: the increment of the
  comparison writes it, with the first rule that draws the step.
- No screen reader and no paper was tried, only the PDF; no trend that leaves zero was
  drawn.
- The insight is assumed for technical readers: its studies asked the public. Its test
  waits for the user, as every study with people.
- The bars of the signed specimen, `data-*.png` of the colour foundations, have written
  values and a grid. Drawn again as `specimen-*.png` of the report, they are replaced in
  the last increment.
- `README.md`, "Proposed first trial", asks for two medians side by side with the sample
  count; by ADR 0103 it needs the runs, or their range, too. The change waits for the
  user.
- Whether a README image keeps its width on every client of GitHub was not verified.
