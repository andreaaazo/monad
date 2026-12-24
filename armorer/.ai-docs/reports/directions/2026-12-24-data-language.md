<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Routes for the data language of Armorer, 2026-12-24

- Skill: `/direzione-esplora`
- Commit: b3e11fe78a4403d923ead98a27253c57cb73161e

## Summary

- A · "Runs that agree draw one line; a difference that holds is a step in it." Each run is a short level line at the height of its value; a thin step joins the two medians where the rule holds.
- B · "Nothing counts until the whole result passes the line: then its runs fill." Each run is an open circle between two lines, 10% either side of the default.
- C · "Every run is written where it falls: indent it by its value." Each run is its own figure, and the chart is text.
- The user chose A on 2026-12-24 (ADR 0034).
- Level: normal: the routes explore and the user chooses; nothing of the data language is shipped.

## The brief

- `.ai-docs/reports/briefs/2026-12-23-data-language.md`, signed on 2026-12-23. Proposition: in Monad's charts and tables, the reader can check the claim with their own eyes. Idea: **Draw every run, mark what holds.**
- Conventions of the category, from the table of "Positioning" of the brief: who sells says it loud, with one bar for each product, and at best counts the runs; who measures shows the spread and seldom says what it means. Only the journal does both, in small type.
- What the routes leave: the bar of a median, the legend, the frame of axes, the claim with no rule. What they keep: a comparison from zero, names on the data, a table at reading size with rules and no boxes.
- Fixed in all three: the colours (ADR 0018), the faces (ADR 0029), the type and its route (ADRs 0031 and 0032), the rules of the brief (ADR 0033), the same words and the same numbers (`source/kit/KIT.md`, `source/kit/data.json`).

Words of this report. A *run* is one execution of a measurement. A result *holds* when the medians differ by 10% or more and the runs of one are all better or all worse than those of the other. The *node* is the violet mark on what holds.

## Territories

| | A | B | C |
| --- | --- | --- | --- |
| Lever | how the artwork is made | the rule Monad already follows before it claims | the task of the reader: check a value and quote it |
| Relation to what exists | extends it | departs from it | reframes the brief: not "a chart or a table?" but one object that is both |
| Evidence | "Parallel lines shape both the monogram and the open field" (`596:3077`, `707:37`): nothing is laid over the field, and letters appear where neighbouring lines step together | "a difference is shown only when it is at least 10% and the 3 runs of a layout are all better or all worse than those of the other" (`../monados/docs/benchmarks/disks.md`) | Monad's evidence is a handful of plain figures, and a table gives 392 and 1225 the same column whatever they are worth |
| First line of its idea | runs that agree draw one line | nothing counts until it passes the line | every run is written where it falls |
| Ground it excludes | figures as marks, thresholds, dots | runs drawn as level lines, figures as marks | strokes, bars and dots for a run, thresholds |

## Exploration

Each territory was explored apart: A and C by a subagent each, B by the lead before it read their returns (`source/A/RETURN.md`, `source/C/RETURN.md`). The sheets are sketches at half size; those of A and B were judged by eye, and some of their versions break a rule on purpose.

**A**, `A-wide-1.png` to `A-wide-6.png`, 41 versions. Version 13 grew into 20: runs across, sorted, end to end; a stroke of 6 px; 34 for the row of a table, 38 for the trend.

| Fell | Why |
| --- | --- |
| 1 to 5 · the run as a length from zero, or as a place | the first two are bar charts, the third says one value twice, the fourth is a picture of the wallpaper, in the fifth equal runs cover each other |
| 6 to 10 · lanes that go down | run order scatters, 26 runs shrink to dots, a line with no cut cannot be counted |
| 11, 12, 14 to 16 · other ways to lay two groups | lines cross; one run looks like perfect agreement; pairs that do not exist |
| 17 to 19, 21 · finalists | they lean, or read as lollipops; run order breaks the agreement, and became the logic of the trend |
| 22 to 33 · weight, cut, words, node | 3 px is thin and 12 px is a block; names over values collide; a node halfway up the step floats |
| 35 to 37, 39 to 41 · rows and trends | specks; a run of 0 that vanishes; joined lines draw moves nobody measured; series cover each other |

**B**, `B-wide-1.png` and `B-wide-2.png`, 28 versions. Version 14 of the first sheet grew, with 1 and 12 of the second for the table and the trend. After the critique no run fills alone: the group of monados fills as a whole, only when the result holds.

| Fell | Why |
| --- | --- |
| 1, 2 · one line; two lines with every run solid | nothing says which runs passed |
| 5, 6 · a band, a hatch | a surface for a rule, and it covers the runs |
| 7, 8, 12 · a gauge, posts, a line that moves | the eye must carry the limit to the runs, or the rule changes by itself |
| 9 to 11, 13, 15 · strokes, arrows, stems, one row, heavy lines | the ground of A, bars by another name, runs that cover each other, a rule louder than the data |
| table 2 to 8 | lines that stop at each row, runs that cover each other, an edge that hides what is far, no zero |
| trend 9 to 11 | one setting only, joined lines, three settings in one drawing |

**C**, `C-wide-1.png` to `C-wide-4.png`, 32 versions. Versions 1 (the first digit stands on the value), 7 (one run a line, by value) and 28 (all rows on one scale) grew. After the critique the table takes the logic of 30: the middle run in its place, the other two written beside it.

| Fell | Why |
| --- | --- |
| 2 to 6 · another part of the figure on the value | 0.00 would hang left of zero, or nobody sees which part counts |
| 8 to 17 · figures that would cover each other | run order hides the shape; "×2" stops the mass from counting the runs; figures pushed apart are false |
| 18 to 26 · names, zero, weight, size | a heavier median breaks "drawn alike"; lines from zero become bars |
| 27, 29, 31, 32 · other rows | +178% and −0% end alike; the mix cannot be seen; the last is the table of today |

## Routes

### Palette, the same in the three

The colours are the signed foundations; no route adds one. Every text pair of the final pages, collected by `source/compare/pairs.mjs` in light, dark and Brand; Lc is the APCA value, signed, by `apca-w3` 0.1.9 (`source/compare/lc.txt`, with sizes and faces).

| Text, OKLCH | On, OKLCH | Lc | Used by |
| --- | --- | --- | --- |
| `#D2D0D5` 0.861 0.007 304.2 | dark page `#121319` 0.188 0.012 277.7 | −77.9 | A, B, C: secondary |
| `#D2D0D5` | Void `#030306` 0.100 0.012 284.1 | −78.5 | C: names on the cover |
| `#41414C` 0.380 0.019 285.5 | light page `#F3F1F4` 0.961 0.004 314.8 | 85.4 | A, B, C: secondary, and the claim |
| `#DFDDE1` 0.900 0.006 308.4 | dark page `#121319` | −85.8 | A, B, C: the claim |
| `#DFDDE1` | Void `#030306` | −86.5 | A, B, C: title of the cover |
| `#F0EDF1` 0.950 0.006 317.8 | dark page `#121319` | −96.0 | A, B, C: text; the runs of A and C |
| `#F0EDF1` | Void `#030306` | −96.7 | A, B: words of the cover; the runs of A |
| `#15161C` 0.202 0.012 277.8 | light page `#F3F1F4` | 96.8 | A, B, C: text; the runs of A and C |

Marks, at Lc 45 or more against the page: the circles of B in the ink of the data series; the node `#B184FF`, 45.1 light, −48.1 dark, −48.8 on Void; zero, grid and rules, 56.5, −52.3 and −53.0.

### Type, the same faces in the three

Barlow, Inter, Literata and JetBrains Mono, all under the SIL Open Font License 1.1 ("Sources"). No route needs another. The claim is as tall as its lines, by ADR 0032: 98.7 px over three lines, 58.7 on a phone, 50.9 in A4, 148 on the slide.

### A · Runs that agree draw one line; a difference that holds is a step in it (chosen)

- **Chain**: the reader wants to see whether the runs carry the claim; in the artwork nothing is laid over the field, and letters appear where neighbouring lines step together; so the runs are the lines, agreement is a line that continues, and a difference is a step in it.
- **Stylescape**: `A-stylescape.png`.
- **Applications**: `A-cases-light.png`, `A-cases-dark.png`, `A-cases-390.png`, `A-cases-320.png`, `A-trend-light.png`, `A-trend-dark.png`, `A-trend-390.png`, `A-table-light.png`, `A-table-dark.png`, `A-table-390.png`, `A-table-320.png`, `A-a4.png`, `A-a4.pdf`, `A-slide-1280.png`, `A-cover.png`, `A-cover-390.png`, `A-readme-light.png`, `A-readme-dark.png`.
- **The rule**: a run is a level line, as high as its value over a drawn zero, end to end with the next, from the lowest to the highest; in a trend, by date. The value stands on it, the median in 600, the name under the first. Where the result holds, a thin line leaves the median of the default, steps, and reaches the median of monados: the step is the claim, +227% or −34%. The node stands at its corner. Where it does not hold, there is no step.
- **Thickness of a run**, px: 6 in a chart, 5 in the trend, in the chart of the A4 and in a phone's rows, 4 in a row of the table, 3 in a row of the A4, 9 on the slide, 18 on the cover; the step 2 px in ink, 1.5 in A4, 4 on the cover.
- **Many runs**: 26 stand in two groups, each named, with its first and last value written. The trend is three drawings on one scale, four grid lines, no values, each day where it falls.
- **Table**: rows by unit and direction; the two medians, their ranges, the six runs on the row's own zero, the step where it holds, the difference, all in 600.
- **Type**: 18, 24, 30 and the claim; A4 16, 20, 24, 50.9; slide 27, 42, 148; cover 56, 68; README 18.
- **Shape, space, icons**: hairlines for zero, grid and rows; no box; 2 px between two runs, 40 between two groups; no icon.
- **Motion**: none; the brief asks still and complete.
- **Voice**: "Each short line is one run, as high as its value, set from the lowest to the highest. Runs that agree draw one line. Where a difference holds, a step joins the two medians."
- **Gives**: one form for chart, trend, row, slide, cover and README; the verdict without colour; a loss that goes down with the weight of a win that goes up.
- **Risk**: sorted runs can be read as time, so each page says the order in words; up is not always better, and only words say so; "not clear" for runs that stand apart by less than 10% is explained by words alone; close values leave empty space over zero; small steps in a row are short, 5.7 px for −21% in A4; 26 runs on a phone come near to dots.
- **Cost**: one component with three layouts and a row, five sizes (thickness, cut, gap between groups, room and distance of the labels), a rule for the place of the labels, and the verdict of each result as data.

### B · Nothing counts until the whole result passes the line: then its runs fill

- **Chain**: a technical reader distrusts a claim whose limit is hidden; Monad writes its limit beside its results; so the limit is drawn in the chart, and a result is only its runs until it passes.
- **Stylescape**: `B-stylescape.png`.
- **Applications**: the same names as A, from `B-cases-light.png` to `B-readme-dark.png`.
- **The rule**: a run is an open circle on its own row, in the order it was run, its value written at the zero line. Two lines of ink stand 10% either side of the middle run of the default. The runs of monados fill together when the result holds, and the middle one is the node. Where no rule judges, as in the trend, there are grid lines and nothing fills.
- **Table**: every row in times of its default, so one pair of lines runs through all fifteen.
- **Type**: 18, 24, 30 and the claim, with Literata 24 for the opening; A4 16, 20, 28, 50.9; slide 27, 36, 148; cover 56, 68; README 18.
- **Shape, space, icons**: circles of 14 px, 10 in a row, 5 in A4; hairlines for zero and rows, 2 px for the limits; no icon.
- **Motion**: none.
- **Voice**: "A result fills when it holds. Until then, its runs are only runs."
- **Gives**: the only drawing that shows why a result is "not clear" though its runs stand apart; the order of the runs kept; fifteen measures on one scale.
- **Risk**: a circle for a run is the convention, and with its name covered this could be any honest laboratory; the lines draw only the first half of the rule, and the fill carries the second; the longest table, 2351 px against 1729 and 1462.
- **Cost**: one component with a chart, a trend and a row; the rule of each measure as data.

### C · Every run is written where it falls: indent it by its value

- **Chain**: who checks a result wants the exact value, to quote it; a table gives every figure the same column whatever it is worth; the indent is what a table leaves unused, so the figure carries its own place.
- **Stylescape**: `C-stylescape.png`.
- **Applications**: the same names as A, from `C-cases-light.png` to `C-readme-dark.png`.
- **The rule**: a run is its own figure in Inter 600, its first digit on its value, zero the edge of the text; one run a line, by value, and by date in the trend. The node stands left of the median that holds.
- **Table**: one line a layout: the middle run in its place, the other two written in a column beside it; a disc of ink marks each difference that holds. Two runs of three are written, not placed.
- **Type**: 18, 20, 24, 30, 36 and the claim; A4 16, 20, 28, 50.9; slide 27, 36, 148; cover 56, 64; README 18, 24.
- **Shape, space, icons**: a hairline at zero in the trend and on the cover; nothing else but type and the discs.
- **Motion**: none.
- **Voice**: "Each figure is one run, indented from zero by its value: read the left edge."
- **Gives**: every value exact, as real text that can be copied and wraps; no labels, grid or legend in a comparison; the shortest table, at 1440 and at 320 px.
- **Risk**: four digits reach further right than three, so the eye must be told to read the left edge; close values on a phone are told apart by their digits; the table does not place every run; past about 26 runs it needs another form.
- **Cost**: one small component without a chart library, and the widths of the digits of Inter, measured again if the face changes.

## Side by side

`side-cases.png`, `side-trend.png`, `side-table.png`, `side-cases-390.png`, `side-a4.png`, `side-slide.png`, `side-cover.png`, `side-readme.png`, `side-stylescape.png`: A, B and C on the same content; the pages of 1440 px are reduced to two thirds. The `before-*.png` sheets show what the critic judged, before the corrections; its sources are in `source/judged/`.

| | A | B | C |
| --- | --- | --- | --- |
| A value is | the height of a line | a place across, against two limits | the indent of a figure |
| What says "it holds" | a step between the medians | the runs fill together | a node or a disc beside the figure |
| "Not clear" though the runs stand apart | said in words | seen: both groups between the lines | said in words |
| The table at 1440 px | 1729 px | 2351 px | 1462 px |
| The table at 320 px | 4772 px | 5433 px | 3684 px |
| Every run of the table drawn | yes | yes | one of three; the others written |
| Where it is weakest | the order of the runs, which looks like time | its table on paper; recognition | the right edge of the figures |

The three are different by construction: a height, a limit, a place. The page around them is the same.

## Recommendation

- Ship A. Its idea is seen in the drawing, a level and a break in it; it keeps one form on every medium; and it is the nearest to Monad, whose artwork is made of lines that step.
- The lead explored B, not A: this was said to the user before the choice.
- Ranking: the lead A, C, B; the visual critic A, C, B, given on the versions before the corrections.
- Strongest case for C: the brief wants readers who check with their own eyes, and C alone gives every run of a chart at full precision, in its place, as real text.
- Strongest case for B: it is the only one that explains "not clear" by drawing.

## The choice

| Question | Recommendation | Answer of the user, 2026-12-24 |
| --- | --- | --- |
| Which route? | A | A |
| Add to `.ai-docs/craft.md`, "Data": "A mark that joins or compares two values measures the two numbers the text names, and no others." Finding 3 | add it | added |
| Add to `.claude/skills/direzione-esplora/SKILL.md`, Phase 4: "Before the critic sees them, a script runs on every page of every route: each figure printed is in the shared content, and no text leaves the page at 320 px, with the reader's spacing or at 200%." Findings 8 and 9 | add it | added |

No "To decide" was open. Left for `/sistema-progetta`:

- how A answers "why not?" when the runs stand apart by less than 10%, which only B draws;
- the width of the drawing in a row of the A4, where a step of −21% is 5.7 px high;
- the form of more than 26 runs, of more than two groups, and of groups of unequal size.

## Independent critique

- Level: normal: the routes explore and the user chooses.
- Critic: `.claude/agents/critic-visivo.md`.
- Count: 20 findings: 20 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 194,349 tokens, 4.5 minutes.

### Brief

You are the independent visual critic of the project. Your definition sets your role, how you work and the exact shape of your reply. Of your tools use Read and Bash (grep and find through it): no web page read, no subagent, no edit of any file of the repository. If your definition did not load, read `/home/andreaaazo/Dev/monad/.claude/worktrees/data-language/armorer/.claude/agents/critic-visivo.md` first and follow it whole.

**The request, as the user gave it**: explore the creative direction of the signed brief and bring three routes for the data language of Armorer, the design system of Monad, to choose from: charts and tables. The deliverable: three routes, each from its own lever, on one same content at the size of use: six real comparisons, a trend, a table of fifteen rows, a page in A4, a slide, a cover, an image for a README.

**The renders** are in `/home/andreaaazo/snap/chromium/common/armorer-data-routes/`. Look at them before any other file. The routes are named A, B and C.
- Side by side, neutral labels: `compare/blind/`: `cases`, `cases-dark`, `trend`, `trend-dark`, `table`, `table-dark` (reduced to two thirds), `cases-390`, `cases-320`, `trend-390`, `table-390`, `table-320`, `a4`, `a4-grey`, `slide`, `cover`, `cover-390`, `readme`, `readme-dark`, `stylescape` (at their size), each `.png`. The tall ones are to be cut in tiles before you look.
- Each route alone, at scale factor 1: `compare/raw/<route>-<name>.png`. `cases-light` and `cases-dark` (1440 wide, whole page, seen in views of 900), `cases-390` (seen in views of 844), `cases-320`; `trend-light`, `trend-dark` (1440 × 900), `trend-390`; `table-light`, `table-dark` (1440 wide), `table-390`, `table-320`; `a4` (794 × 1123, read at 210 mm) and `a4-grey`; `slide` (1920 × 1080, seen at 1280: `slide-1280`); `cover` (1200 × 630, dark, seen at 390: `cover-390`); `readme-light`, `readme-dark` (288 wide, at 1:1); `stylescape` (1920 × 1080).

**Your first look, by application first, stylescapes last**: write it before you open anything else. Among it, for each route, cover the words in your mind, or on a copy: what do the marks of cases 1 to 6 say alone? Then read the bar, whole:
- in `/home/andreaaazo/Dev/monad/.claude/worktrees/data-language/armorer/`: `CLAUDE.md`, `.ai-docs/crit.md`, `.ai-docs/craft.md`, `.ai-docs/agency.md`, principles 19 to 21 of `.ai-docs/principles.md`, the signed brief `.ai-docs/reports/briefs/2026-12-23-data-language.md` with its fourteen success criteria, `.ai-docs/topics/design.md` and `.ai-docs/topics/design/data.md`;
- the level references that the brief names, in `/home/andreaaazo/.local/share/armorer/references/` (`data-*`, and the few `type-*` and `govuk-*` it lists): level and intent, not forms to copy;
- what every route had to keep, and the shared words: `kit/KIT.md`; the numbers: `kit/data.json`.
Only then the rationale: `compare/rationale.md`.

**The question**: find what is wrong with each route. Each finding names its route and carries evidence anyone can rerun. Does each do what was asked, no less and no more? Is each a real idea, visible in the renders without its explanation, or a style? Are the three different by construction? Does each keep the brief, criterion by criterion: every run there and drawn alike, the mark that follows the rule, true distance from zero, a loss and "not clear" as loud as a win, the trend that keeps its runs, the table whole at 320 px, the claim as tall as its lines, each medium with its own needs? Which one would still be recognised as Monad with its name covered? Did any route drop, change or bend a fact of the shared content? Then **rank the three**, with the reason, and give the strongest case for each of the two not first.

Tools you may rerun, from inside the folder of a route (`A/`, `B/` or `C/`): `node ../kit/tool.mjs audit <page.html> --w 1440 --h 900 [--theme dark]`, `node ../kit/tool.mjs shot <page.html> <out.png> --w … --h … [--full]`, and `node ../kit/check.mjs <page.html> --w … --h … [--theme dark]`, which counts the runs against `kit/data.json` and measures each mark from the drawn zero; pages: `cases`, `trend`, `table`, `a4`, `slide`, `cover`, `readme`, `stylescape`. Work in a new folder `crit/` in the folder of the renders, and change nothing in `A/`, `B/`, `C/`, `kit/` or `compare/`. Remove no file you did not make. No command longer than two minutes, no long test, nothing written in the working tree of the repository.

Return only the reply in the shape that your definition gives, with the ranking after the table. Every finding in one row of the table, its route in the first words of the finding. Never say who made a route, and never guess it.

### Reply

- Given: the renders of A, B and C (`compare/blind/`, `compare/raw/`), the kit, the signed brief, the bar, the level references, and the rationale, opened only after the first look. Not given: any verdict of an author. Not done: criteria 1 and 2 of the brief, which need critics with an empty context. My reading with the words covered is my own.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback. My scratch files are in `/home/andreaaazo/snap/chromium/common/armorer-data-routes/crit/`. No file of the repository or of the routes was changed.

**First look, before the bar and the rationale**
- **A** says "the level changed here", to someone who wants to know if and by how much. Runs are short level lines, and a thin step breaks the level. With the words covered:
  - Cases 1 and 2 read at once as up and down.
  - Case 3 reads as scattered, case 4 as nearly level, case 5 as two levels, case 6 as two lone marks.
  - But every group climbs to the right, as if it grew over time.
- **B** says "these dots passed the limits", to someone who knows control charts. It is a dot plot with a tolerance band. With the words covered:
  - Cases 1 and 2 read as out of the band, case 4 as inside it, case 5 as two columns.
  - Case 3 also shows two filled dots, so "not clear" looks partly like a result.
- **C** says "here are the figures, placed by size", to someone who wants the numbers. The page is only type. With each figure covered by a block:
  - The left edges still show apart, lower, mixed and two groups.
  - Nothing except a violet dot says which result holds.

Paths in the table are relative to `/home/andreaaazo/snap/chromium/common/armorer-data-routes/`.

| # | Finding | Gravity | Kind | Seen in | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | **B: the drawn rule is not Monad's rule, and it marks results that do not hold.** The brief says the mark comes only when the result holds, and the runs are drawn alike. Here a single run fills when it is 10% away. "Not clear" rows therefore carry the same solid marks as wins, and the half of the rule about runs mixing is not drawn. Fix: fill no single run. Keep all runs open, draw the lines as reference only, and give the verdict its own mark on the group when both halves of the rule pass. That changes the route's idea. | important | concept | `raw/B-cases-light` case 3 (334 and 644 filled); `raw/B-table-light` rows "Game, first read", "Large file, written", "CPU to write 1 GiB" | I ran the page's rule and B's fill on the 72 comparisons of the last entry of `monados/benchmarks/results/disks.jsonl`. 8 "not clear" results show filled runs, 3 of them in this table. 2 results that hold are not wholly filled: SATA "CPU to write 1 GiB" and HDD "Large file, written". The rationale admits both weaknesses. | measured | A fill that agrees with the published verdict on all 72 |
| 2 | **B: the runs cannot be read back.** Charts write only the medians, and there is no grid. The trend writes no value at all. Its scale reads 0, −100 ms and +100 ms around a middle that is never named, so the reader cannot recover 255 ms. This fails "values or a grid, never neither", a choice of the user. Fix: write each value beside its circle in the comparisons, and give the trend lines at 0, 100, 200 and 300 ms. | important | composition | `raw/B-trend-light`; `raw/B-trend-390` (only "−100", no unit); `raw/B-cases-light` cases 1 to 5 | Seen. `kit/check.mjs trend.html` reports grid 0. The spread 334 to 644 of case 3 appears nowhere in that case. | seen | Three values of the trend read from the render within half a step |
| 3 | **A: the step exaggerates a loss and understates a win.** Both groups are sorted upward, so the step always joins the default's highest run to monados' lowest. For a loss that is the widest distance; for a win, the narrowest. The one mark that means "holds" breaks "a loss as loud as a win", and its node stands on 1225 and 346 while the claim names 1291 and 357. Fix: turn the order of each group so the nearest runs face each other in both directions, or draw the step between the two medians with the node on the median. | important | composition | `raw/A-cases-light` cases 1 and 2; `raw/A-readme-light`; the two losses of `raw/A-table-light` | Step against difference of medians, from `kit/data.json`: case 1, 829.8 against 896.4, or 93%. Case 2, 217.9 against 183.1, or 119%. "Programs, first read", 117%. In case 2 the step draws −39% beside a claim of −34%. | measured | A render where step and claim have the same proportion for a win and a loss |
| 4 | **C: nothing in the table marks what holds.** The page claims "7 of 15", but every run is bold and every verdict is in regular weight, so "+178%" is weaker than the figures behind it. No drawn sign separates the seven. The reader has to find them by reading the Difference column. The idea has two halves, "Draw every run, mark what holds", and C carries only the first. Fix: set the runs in regular weight and the whole Difference column in 600, and give a result that holds one mark of its own, such as a rule from the default's median to monados' median. | important | concept | `raw/C-table-light`, `raw/C-table-320`, `raw/C-a4` | Seen. `kit/check.mjs table.html` shows 90 run marks and 0 nodes. | seen | A reader who picks out the seven rows at a glance |
| 5 | **C: in the trend the figures stand under the wrong heading.** Each series starts at its own zero, so the NixOS default values end beside the heading "saving", and those of `saving` beside "fast". Read as a table, which is what it looks like, a column is given to the wrong setting. Fix: put each series name over its cluster of figures, and draw the zero of each panel as a hairline of full height. | important | composition | `raw/C-trend-light`, 22 December, "274" | At 1:1, "274" ends at x 608, 24 px from "saving" at x 632, and starts 314 px from its own heading at x 260. The `saving` figures end about 40 px before "fast". | measured | A reader who names the series of "274" with no hesitation |
| 6 | **B: in A4 the column of runs becomes a chain.** Six circles fill each row from top to bottom with no gap, and no rule separates rows inside a unit. Nobody can tell where "Game, written" ends and "Game, first read" begins. The proof is there but cannot be used on paper. Fix: rule every row, and leave at least one circle of space between rows; or print ranges in A4. | important | execution | `raw/B-a4` and `raw/B-a4-grey`, between the two lines, first seven rows | Seen at 1:1 (`crit/t/z-Ba4.png`) | seen | A crop where each row's six runs can be told apart |
| 7 | **B: a caption that its own drawing contradicts.** "A run past a line is filled", yet the default's run of 484 stands on or past the −10% line and is open. So is 11600 in "4 KiB random reads". The reader catches the chart breaking its own key. Fix: say "a run of monados" everywhere, as case 1 already does. | important | execution | `raw/B-cases-light` case 2; `raw/B-a4` (same caption over its table); `raw/B-table-light` | 483.5 against 539.9 is −10.4%; 11600 against 9964 is +16.4%. `B/gate.js` skips the group that sets the lines. | measured | A caption that states the exception |
| 8 | **B: printed facts were changed.** The A4 prints 833 for "Large file, read", where the data and B's own web table print 832. B also prints 399.5, 209.3, 6.8 and 0.0 where the kit gives 400, 209, 6.76 and 0.00. One decimal for both MiB rows is defensible under "one precision in a column"; 833 against 832 is an error. Fix: read `median`, `low` and `high` from the data, as printed. | important | execution | `raw/B-a4`, row "Large file, read"; `raw/B-table-light` | The median is 832.5. `B/a4.html` line 16 formats it with `toFixed`, while `B/table.js` rounds halves to even. | measured | – |
| 9 | **A and B: text is lost at 320 px with the reader's own spacing.** The accessibility target asks for both 320 px and the reader's spacing "with nothing lost". C passes. Fix: let the value labels and the group names wrap, or stack the two groups at that width. | important | execution | `cases.html` and `table.html` of A, `cases.html` of B, at 320 | `kit/tool.mjs audit … --w 320 --h 800`. Reader spacing: A cases 344 px in 320, A table 339, B cases 334. With 200% text at 320: A cases 390, A trend 359, A table 447, B cases 343. The "clipped" failures of B's table are a header hidden on purpose, so I do not count them. | measured | The audit with no overflow line |
| 10 | **A: sorted runs look like growth.** Every group climbs to the right, and case 5 becomes a rising curve of 26 marks. On the slide no line says that a mark is one result or that the order is from low to high, although the brief asks one line of reading for such a form. Its second group reads only "13 results", so it can pass for another series. Fix: add "each line is one result, from the lowest to the highest" to the slide, and name both groups `fast`. | important | composition | `raw/A-slide-1280`; `raw/A-cases-light` case 5 | Seen. The sentence stands on the cases page only. | seen | A cold reader of the slide who does not say "it rose" |
| 11 | **A: the trend hides the dates its title speaks of.** "The date does not say which" is the claim, but only the first and last days are written, and results are spaced evenly although days hold 1 to 7 of them. The claim cannot be checked. Fix: tick and name each day at its first result, as B and C do. | important | composition | `raw/A-trend-light`, `raw/A-trend-390` | `kit/data.json`: 2, 1, 2, 4, 7, 3, 4 and 3 results on 14, 16, 17, 18, 19, 21, 22 and 23 December | measured | – |
| 12 | **C: the longest table, and its form does not survive A4.** Fifteen rows take 2808 px, 3.1 views, against 1.9 for A and 2.3 for B. In A4 the runs are given up for medians and a written range. That is allowed by the brief, but there the route is no longer "every run is written where it falls". Medians and runs stand in no aligned column by construction, which also strains criterion 9. Fix: one line per layout at 1440, with the median placed and the range in an aligned column, and one form for web and paper. | important | concept | `raw/C-table-light`, `raw/C-a4` | Heights of the renders. `kit/check.mjs a4.html` counts one chart in C, 16 in A and B. | measured | A C table of 15 rows with every run in under two views |
| 13 | **C: a figure's width competes with its place.** The value is the left edge, but the eye also reads the right edge and the mass. "10450" reaches further than its value, and "86778" outweighs "2" by ink as well as by distance. Fix: a short tick at the left edge of each figure, on the value. | minor | concept | `raw/C-table-light`, "4 KiB random reads" and "VM image after random writes"; `raw/C-cover` | Seen. The page itself has to say "read the left edge". | seen | Cold readers who rank covered figures correctly |
| 14 | **C: the cover shows no zero.** The form is distance from zero, and the cover neither draws nor names it, so the figures look loosely scattered. The README image names a zero but does not say how to read the indent. Fix: a hairline at the left edge with "0", as on A's cover. | important | composition | `raw/C-cover`, `raw/C-cover-390` | Seen. In `C/cover.js` line 16 the zero is an attribute of the table body, with nothing visible. | seen | – |
| 15 | **A: "not clear" is lighter than a win.** In the table and in A4 the percentages are bold and "not clear" is regular, against the user's rule of the same weight. B sets all in bold, C all in regular. Fix: one weight for the whole column. | important | execution | `raw/A-table-light`, `raw/A-a4`, column Difference | Seen | seen | – |
| 16 | **A: the verdict is the faintest mark in a table row.** The step is a 1 px line in the colour of the row rules, and in A4 the row drawing is 100 px wide. The −21% steps are about 6 px high and almost vanish beside marks several times heavier. Fix: draw the step at 2 px in ink, and give the A4 column more width by dropping the repeated unit column. | minor | execution | `raw/A-a4`, "Programs, first read" and "CPU to read 1 GiB"; `raw/A-table-light` | 0.0215 px per unit in A4 (`check.mjs`) × 263 = 5.7 px. The line's contrast is Lc 56.6 in light and 52.3 in dark: enough, but it looks like a rule. | measured | – |
| 17 | **B and C: the cases never say which way is better.** In case 4, 200 µs against 214 is a wait, and the drawing alone suggests that further right is more. A writes "less is better" at every zero. Fix: put it on the zero label. | minor | composition | `raw/B-cases-light`, `raw/C-cases-light`, cases 1 to 6 | Seen | seen | – |
| 18 | **B: the threshold is unlabelled where it matters most.** On the cover the two thick lines have no words and look like a tube. At 320 the scale is written once above fifteen rows. In the 390 trend the only label sits to the right of its line, inside the band. The A4 table draws a zero line and does not name it. Fix: label the lines on the cover, and repeat the scale at each unit group. | minor | execution | `raw/B-cover-390`, `raw/B-table-320`, `raw/B-trend-390`, `raw/B-a4` | Seen | seen | – |
| 19 | **B: the trend explains itself below the fold.** The page is 960 px high against the 900 asked, so the line that explains filled marks is cut. The page of the table also ends flush on its last rule. Fix: move the line above the plot, and restore the bottom margin. | minor | execution | `raw/B-trend-light`, `raw/B-table-light` | Image sizes: 1440 × 960 and 1440 × 2102 | measured | – |
| 20 | **B: a threshold was added that the shared content does not hold.** "The least change this benchmark counts", 100 ms, is a fact beyond the kit, and the kit says no rule of Monad judges the trend. The fact is true, but it makes two outcomes look like a passed test. Fix: leave the lines out of case 5 and of the trend. | minor | concept | `raw/B-trend-light`, `raw/B-slide-1280`, `raw/B-cases-light` case 5 | It is absent from `kit/data.json`; `network.jsonl` holds `"least": 100` for this measure; `KIT.md`, section 2 | measured | A line of the kit that asks for it |

**Ranking**

1. **A.** Its idea can be named from the render: a level, and a break in it. It is the only one that keeps one form through cases, trend, table with every run, A4, slide, cover and README. With its name covered it is the most recognisable as Monad: horizontal lines, one step, a node at the joint, close to the artwork as the brief describes it. Its faults are real, but each has a fix that leaves the idea standing. Finding 3 must be fixed before it is signed.
2. **C.** It is the most original way to join chart and table, the most exact, and the only one with no overflow at 320 px. It is second because it never draws the verdict, its trend can be read under the wrong name, and it changes form in A4.
3. **B.** It is the clearest at a glance, but the idea itself conflicts with the brief: it marks runs, not results, and by half of the rule. Remove that and a dot plot with a tolerance band remains, near `data-bench-criterion`, which any honest laboratory could own.

**Three different by construction?** Yes: height of a line, position against a band, place of a figure. The page around them is the same in all three, as the kit asks. A and C are ideas. B is an idea too, but the wrong one for this rule.

**Criteria of the brief, where the routes differ**

| Criterion | A | B | C |
| --- | --- | --- | --- |
| 3, every run there | pass | pass | pass; range in the A4 table |
| 4, the mark follows the rule, same weight | fails on weight (15); step biased (3) | fails (1) | nodes pass; table unmarked (4) |
| 5, values or a grid | passes, but case 5 writes only the ends | fails (2) | passes |
| 6, true distance | marks pass; step does not (3) | passes | passes; zero missing on the cover (14) |
| 8, the trend keeps its runs | passes; days missing (11) | passes | passes; headings (5) |
| 9, table whole at 320 | passes | passes | values all there; figures not aligned (12) |
| 10, claim as tall as its lines | passes | passes | passes |
| 12 and 13, media and target | fails on spacing (9) | fails on spacing (9); A4 (6) | passes |

- **Character**
  - A: the continuous level broken by one step, the drawn zero at the foot, the node at the joint. Do not turn the lines into bars or dots.
  - B: one pair of lines running through all fifteen rows, and the order of the runs kept.
  - C: nothing on the page but figures, and the straight column of default medians that others leave.
- **Runner-up**
  - The case for C: the brief's proposition is that readers check the claim with their own eyes, and C alone gives every run at full precision, on its place, as real text that can be copied. It needs no labels, grid or legend, it is the shortest at 320 px (3436 px against 4716 and 4981), and it reflows best. If Monad's results stay at three runs each, its limit on many runs hardly matters.
  - The case for B: it is the only route that explains why case 4 is "not clear" although the runs stand apart, since both groups sit inside the band. A and C leave that to words. Its table compares fifteen measures on one scale, and it alone keeps the order in which the runs were made. If A is chosen, its case 4 still needs an answer to "why not?".
- **Right as it is**
  - All: `kit/check.mjs` finds no problem on any page I ran at 1440 and at the fixed sizes. Runs are complete where drawn, marks are within 1 px of true distance from zero, and there is at most one node in a view.
  - All: the node is on cases 1 and 2 only, so a loss gets it as a win does.
  - All: "Not clear", "Two waits" and "One run" have the size and place of "+227%".
  - All: marks reach Lc 45 or more in light (the lowest is B's violet, 45.1). The A4 in grey loses no meaning.
  - All: headings, claims and lines are the shared words; I found no changed sentence. The only wrong figure is B's 833.
  - A: the two bands of `fast` in the trend are the clearest of the three, with four grid lines and no clutter.
  - A: the table says "better" or "worse" beside each difference on the web.
  - B: the opening in Literata is allowed by the type language.
  - C: the 320 px table is truly laid out again, not shrunk.

### Verdicts

Fourteen are important, six minor. All were rerun, and all hold. The lead made the corrections in the three routes; the critic did not see them. "The check" is `source/compare/final.txt`, 54 pages.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, important | Rerun on the last entry of `../monados/benchmarks/results/disks.jsonl`: 72 comparisons, 8 "not clear" with filled runs, 2 that hold and are not wholly filled. Now the group fills only with the verdict, so it agrees on all 72 (`source/B/gate.js`, `source/B/table.js`). The idea is named again. | held: `.ai-docs/topics/design/data.md`, "The runs are drawn alike and plain". |
| 2 | Accepted, important | `B-cases-light.png`: each value beside its circle. `B-trend-light.png`: grid at 0, 100, 200 and 300 ms. | held: `.ai-docs/reports/briefs/2026-12-23-data-language.md`, criterion 5. |
| 3 | Accepted, important | Measured again: the step drew 0.93 of the difference of the medians in case 1 and 1.19 in case 2. Now it leaves one median and reaches the other (`source/A/lines.js`, `joint`), +227% and −34% as the claims. | bar: `.ai-docs/craft.md`, "Data", added on the user's yes; the case is `before-cases.png`, route A, case 2, and `source/judged/A/`. |
| 4 | Accepted, important | `C-table-light.png`: runs in 400, differences in 600, a disc on the seven rows that hold. | held: `.ai-docs/reports/briefs/2026-12-23-data-language.md`, "mark what holds". |
| 5 | Accepted, important | "274" stood from x 573 to 608, its heading at 260 and "saving" at 632. `C-trend-light.png`: each name stands over its figures, each zero is a hairline of full height. | held: `.ai-docs/topics/design/data.md`, "names and values on their marks". |
| 6 | Accepted, important | `B-a4.png`: a rule under every row, circles of 5 px, and space between two rows. | work: a form drawn for 1440 px and shrunk to paper. |
| 7 | Accepted, important | 483.5 against 539.9 is −10.4%, 11600 against 9964 is +16.4%. The caption names the runs of monados only (`B-cases-light.png`). | work: a caption written for one group under a drawing of two. |
| 8 | Accepted, important | `source/kit/figures.mjs` on `source/judged/B/a4.html`: 833, 399.5, 209.3, 6.8 and 0.0 are not in the content. On the 24 final pages: every figure is. | held: `.claude/skills/direzione-esplora/SKILL.md`, "on the same content". It failed there three times on 2026-12-23 too, so the next rung, a script, was proposed and added. |
| 9 | Accepted, important | Rerun: 339 to 447 px of text in 320. In the check no page of the three loses text at 320 px, with the reader's spacing or at 200%. | held: `.ai-docs/reports/briefs/2026-12-23-data-language.md`, criterion 13. The same class as finding 10 of the routes of the type, so it is in the script of finding 8. |
| 10 | Accepted, important | `A-slide-1280.png`: "Each line is one result, from the lowest to the highest.", and both groups named `fast`, 13 results. | held: `.ai-docs/topics/design/data.md`, "says in one line how it is read". |
| 11 | Accepted, important | `source/kit/data.json`: 2, 1, 2, 4, 7, 3, 4 and 3 results in eight days. `A-trend-light.png`: each day written, and its results where it falls. | held: `.ai-docs/reports/briefs/2026-12-23-data-language.md`, the proposition: the title could not be checked. |
| 12 | Accepted, important | From 2808 to 1462 px at 1440, and one form on the web and in A4 (`C-table-light.png`, `C-a4.png`). It places one run of three. | work: the form of a chart asked of a table of fifteen rows. |
| 13 | Accepted, minor | Not corrected: a tick would take the mark of A. Settled, if C ever returns, by cold readers who rank covered figures. | — |
| 14 | Accepted, important | `C-cover.png`: a hairline with "0". `C-readme-light.png`: "Read the left edge." | held: `.ai-docs/topics/design/data.md`, "a comparison always starts at zero". |
| 15 | Accepted, important | `A-table-light.png`, `A-a4.png`: the whole column in 600. | held: `.ai-docs/reports/briefs/2026-12-23-data-language.md`, criterion 4. |
| 16 | Accepted, minor, in part | The step is 2 px of ink, 1.5 in A4. The width of the column was not changed: it does not raise a step of 5.7 px. Left to `/sistema-progetta`. | — |
| 17 | Accepted, minor | "more is better" or "less is better" at the zero or the unit of each case (`B-cases-light.png`, `C-cases-light.png`). | — |
| 18 | Accepted, minor | `B-cover.png`: "±10%"; `B-table-320.png`: the scale at each unit; `B-a4.png`: the zero named. | — |
| 19 | Accepted, minor | `B-trend-light.png`: 900 px, the line of reading above the drawing; `B-table-light.png`: its bottom margin. | — |
| 20 | Accepted, minor | No limit and no fill in case 5, in the trend and on the slide (`B-trend-light.png`). | — |

### Rebuttal

None: every finding was accepted.

## Sources

- Typefaces, all under the SIL Open Font License 1.1, as `.ai-docs/reports/directions/2026-12-23-type-language.md`, "Sources", names them with their origin and commit. Their files are not here (ADR 0028): `source/kit/fonts.sha256` holds the SHA-256 of each. To render again, place them in `source/kit/fonts/`.
- Images: none. The artwork (`596:3077`, `707:37` of *Personal Brand → Main*, read through the Figma MCP on 2026-12-23) is the evidence of A, and is in no render.
- Icons: none. The node and the disc are drawn for these pages.
- Content: `../monados/benchmarks/results/`, the entry of 2026-12-17 for the disks and the results of 14 to 23 December 2026 for the network, copied in `source/kit/data.json`.
- Level references: those the brief names, in the folder of `.ai-docs/topics/design.md`; none in a render.
- `apca-w3` 0.1.9, with the table of ARC Gold, as ADR 0006 pins them; to run the tools again, its npm package goes in `source/kit/apca/package/`.
- Renders: `source/compare/make.sh` and `source/compare/sheets.sh`, Chromium 159 without a window, scale factor 1; stored in at most 256 colours. The PDF by `source/kit/tool.mjs pdf`.
- Checks: `source/compare/final.sh` runs `tool.mjs audit` and `check.mjs` on 54 pages. `check.mjs` finds 0 problems: every run shown, each mark within 1 px of its value from the drawn zero. The audit names three titles tighter than 1.5 on three lines or more, which the brief of the type allows while no letters touch; the images for a README, which have one size of text; the names of the groups of B, which it reads as paragraphs; and the two claims of B's stylescape.

Not verified: criteria 1, 2 and 11 of the brief, which need critics with an empty context, since the three subagents of a run were used; the corrected versions by the critic; any reader; any page on paper; a screen reader; browsers other than Chromium 159; the image for a README on GitHub; widths between 390 and 1440 px. The insight of the brief is still assumed.
