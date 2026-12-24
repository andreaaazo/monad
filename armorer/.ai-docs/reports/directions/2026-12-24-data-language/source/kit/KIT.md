<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Kit of the routes for the data language of Armorer

The signed brief is the contract: `/home/andreaaazo/Dev/monad/.claude/worktrees/data-language/armorer/.ai-docs/reports/briefs/2026-12-23-data-language.md`. Read it whole. Where this file and the brief differ, the brief wins.

## What is fixed in every route

- **The idea of the brief**: "Draw every run, mark what holds." A route gives it a form, by its own idea. The route is about how data is drawn and tabled, not about colours, faces or the page.
- **Colour**: `colour.css`, signed. Its roles only, never a hex, never an opacity. `data-theme="light|dark"` on `html`; the cover adds `data-context="brand"`. Data in `--color-data-series` (one series), `--color-data-series-1` to `-4` (more than one), or the ink of the text; grid lines in `--color-border-structure`, 1 px, on whole pixels. Every mark at Lc 45 or more as drawn. The violet is one node per view, 14 px: `<i class="node"></i>` in HTML, or the same circle in SVG with the class `node`; its elbow leader is 1 px in `--color-border-structure`, cased in the page colour where it crosses a line. The node stands on, or leads to, the result the claim names, only when it holds.
- **Type**: `type.css` and `unit.js`, signed: they set the page, the claim as tall as its lines (`.duo[data-fit]`, `.unit`, `.claim`, `.rise`, `.proof`), the axis of the page at 632 of 1440, tables, headings. Load `../kit/type.css` and `../kit/unit.js`. Barlow for claims and headings, Inter for names, values and explanations (tabular figures), JetBrains Mono for code only. 18 px on 28 at least, 12 pt in A4 (16 CSS px), 16 px at weight 500 on nothing but controls. Hairlines only under rows. No capitals for style, no shadow, no glow, no gradient, no box around a chart.
- **Still and complete**: no hover, no motion, no control. All is read without touching.
- **No artwork and no picture** in any render: charts stay flat. The artwork of the brand may inspire a form; it is described in the brief.

## Real content: `data.json` (the same as `window.DATA` in `data.js`)

Every number comes from it; never type one by hand, never add one. `cases`, `trend` (26 results, three settings), `table` (15 rows). Each group has its `runs`, and its `median`, `low` and `high` as they are printed. "holds" is the rule of the page: at least 10% between the medians, and the runs of one all better or all worse than those of the other.

The words below are the same in every route: order, line breaks and place are yours. A name on a mark, a unit, a value, and one line that says how the form is read are yours to add. Never a fact or a claim that is not here.

### 1. `cases.html`: six cases, one under the other; 1440 × 900 whole page, light and dark; 390 and 320 wide

Site name: Monad; navigation Work, Notes, CV. Title: "Where monados is faster, slower, or neither". One line under it (secondary): "Andrea Zorzi, 23 December 2026". Then a paragraph: "Each value is a measurement we ran more than once. Every run is drawn. A difference holds when it is at least 10%, and the runs of one are all better or all worse than those of the other." Then, for each case, a heading, a claim, its lines, its chart:

| Case | Heading | Claim | Lines |
| --- | --- | --- | --- |
| 1 | Without AES in the processor, monados reads a large file faster | +227% | in the speed to read a large file: 1291 MiB/s with monados, 395 with the disko default, medians of 3 runs each. It holds: more than 10%, and no run mixes. |
| 2 | monados writes the programs slower | −34% | in the speed to write the programs: 357 MiB/s with monados, 540 with the disko default, medians of 3 runs each. It holds: more than 10%, and no run mixes. |
| 3 | Writing a large file, neither is clearly faster | Not clear | in the speed to write a large file: 560 MiB/s with monados, 580 with the disko default, medians of 3 runs each. It does not hold: the runs mix. |
| 4 | Small reads on a SATA SSD come apart, by less than the rule asks | Not clear | in the median wait of a read of 4 KiB: 200 µs with monados, 214 with the disko default, medians of 3 runs each. It does not hold: less than 10%. |
| 5 | With `fast`, the network goes silent for one of two times | Two waits | while moving to another access point: 13 results from 139 to 146 ms, 13 from 232 to 264. The same processor gives both. Each result is the median of 3 moves. |
| 6 | Memory that shrinks to a third: one run of each | One run | of each, so nothing is claimed: 99 reads of 100 take less than 102 µs with monados, 289 with the NixOS default, in a machine with 2 GiB of RAM. |

A win, a loss, "Not clear", "Two waits" and "One run" have the same size, weight and place: three lines beside the claim on the computer, and on the phone one same step for all six (set `--n` yourself there, since `unit.js` fits each claim alone: give it one group's width, or leave `data-fit` out and size by CSS). Node: on cases 1 and 2 only, one for each, on the claim or on the drawing: where it stands is part of your route. Each case has a view of its own (`min-height: 100vh`), since one thing rises in a view and a view has one node; the drawing uses that room with a reason. The class `fig` is for figures: words that rise do without it.

### 2. `trend.html`: the 26 results of the three settings; 1440 × 900, light and dark; 390 and 320 wide

Heading: "The silence of `fast` falls in two, and the date does not say which". Claim: "13 of 26". Lines: "results of `fast` are 146 ms or less. The other 13 are 222 or more, like all of the NixOS default and `saving`. Each mark is the median of 3 moves, whose runs were not kept." Its series are named NixOS default, saving, fast; the first result is of 14 December 2026, the last of 23 December. No node: no rule of Monad judges it.

### 3. `table.html`: the 15 rows; 1440 wide whole page, light and dark; 390 and 320 wide

Heading: "Desktop, NVMe". Claim: "7 of 15". Lines: "differences hold between monados and the disko default: 5 in favour of monados, 2 against. 3 runs of each. The disks are simulated, so only the difference has a meaning." Every row gives its measure, which way is better, the two medians, their ranges or runs, and the difference or "not clear". You may group and order the rows and say by what. Each column has one unit and one precision, figures aligned; all is read at 320 px without scrolling sideways. At most one node.

### 4. `a4.html`: one page A4 (`@page { size: A4; margin: 0 }`, 794 × 1123 px), light, and the same in grey

Title: "Disks: what holds and what does not". Byline as above. Case 4 with its heading, claim, lines and chart; then the table of the 15 rows. Everything read at 16 px or more.

### 5. `slide.html`: 1920 × 1080, seen at 1280 × 720, light

Case 5. Text at 27 px or more.

### 6. `cover.html`: 1200 × 630, seen 390 px wide, dark, Brand

Case 1: "monados reads a large file at three times the speed", 1291 against 395 MiB/s, and its runs. Every word at 56 px or more. "Monad" may be the only name.

### 7. `readme.html`: one image 288 px wide, light and dark, as tall as it needs

Case 2, drawn for a README on a phone and shown at its own width, never scaled. Its words at 18 px or more; the claim and the lines stand in the text of the README and may be left out of the image.

### 8. `stylescape.html`: 1920 × 1080, light, and dark

One board of the route in use: the run alone and in its numbers (1, 3, 10, 26), the two groups in the four relations (apart, loss, mixed, apart but not enough), how a value, a name, a unit and a zero stand, a row of the table, a piece of the trend, the claim with its node, light beside dark. Text at 18 px or more.

### 9. `wide-*.html`: the wide sheets

At least 12 small versions of the deciding choice of the route on the same cases (1, 3 and 5 at least), at one scale, numbered, side by side, on 1920 px wide sheets.

## Tools, from the folder of the route

- `node ../kit/tool.mjs shot page.html out.png --w 1440 --h 900 [--full] [--theme dark] [--scale 2] [--y N]`: a render.
- `node ../kit/tool.mjs pdf a4.html a4.pdf`.
- `node ../kit/tool.mjs audit page.html --w 1440 --h 900 [--theme dark]`: type, sizes, contrast of the text, overflow at 320 px, 200% text. Slide: `--fixed --factor 0.6667 --w 1920 --h 1080`; cover: `--fixed --factor 0.325 --w 1200 --h 630`; A4: `--fixed --a4 --w 794 --h 1123`; README: `--fixed --w 288 --h 600`. A page tells it what a text is: `data-voice="opening"`, `data-secondary`, `data-one` around the claim, `data-ui`.
- `node ../kit/check.mjs page.html --w 1440 --h 900 [--theme dark]`: every run drawn once, each mark within 1 px of its value on one straight scale, the zero where zero is, no mark over another, Lc 45, at most 5 grid lines, one node in a view. The markup it reads: the root of each chart, or of each drawn row of a table, `data-chart="comparison|trend|row"`, `data-axis="x|y"`, `data-case="1"` to `"6"`, `"row1"` to `"row15"` in the order of `data.json`, `"trend-NixOS default"`, `"trend-saving"`, `"trend-fast"`; the element that stands at zero `data-zero`, or on the root `data-scale-from="words"` when a trend leaves zero; each mark `data-run="391.9" data-group="monados"`, and `data-anchor="left|right|top|bottom|center"` for the part of it that stands on the value; `data-ink` when the mark is text; `data-grid` on each grid line.
- `magick in.png -colorspace Gray out.png` or `convert`, if the machine has it, for the page in grey.
- These see rules, not design. Look at every render yourself, at its size, before you keep it.

## Rules

- Work only in your own folder. Write nothing in `kit/` and nothing under `/home/andreaaazo/Dev/monad`. Do not open any other folder beside `kit/` and your own.
- No web, no Figma, no memory of how others draw: the only faces are those of the kit, and there are no images or icons.
- Images of the level to reach, to look at and never to copy: `~/.local/share/armorer/references/data-weissgerber-1*`, `data-bench-criterion*`, `data-guardian-g7mmN*`, `data-guardian-nfyo5-390*`, `data-owid-life*`, `type-deck-boe*`, `govuk-table*`, `type-nature-page*`, `type-cover-vercel-kernel*`, `type-owner-evidence*`.
- Pages are plain HTML, CSS and JavaScript, drawn from `window.DATA`. No library. No comment but the two licence lines `SPDX-FileCopyrightText: 2026 Andrea Zorzi` and `SPDX-License-Identifier: AGPL-3.0-or-later` at the top of each file you write.
- Semantic markup: headings in order, `figure` with a text alternative (`role="img"` and `aria-label` on the drawing: the claim, the unit, the number of runs), a real `table` with `scope`, `main`, `lang="en"`.
- No command longer than two minutes. Stop only the programs you started. Leave no browser profile behind.
