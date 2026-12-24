<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Route C: the figure is the mark

> The state before the critique. The corrections are in the report.

All files are in `/home/andreaaazo/snap/chromium/common/armorer-data-routes/C/`. Nothing was written elsewhere. I read no Figma and no web, as the brief asks. I added no face, image or icon, and none is missing.

## 1. The idea

**"Indent every run by its value: the edge of the text is zero, so read the left edge."**
On the page it reads: *"Each figure is one run, indented from zero by its value: read the left edge."*

- **Truth.** Monad's evidence is a handful of plain figures. A table gives 392 and 1225 the same column, whatever they are worth.
- **Reading.** The indent is the one thing a table leaves unused. If the figure carries its own place, the chart and the table are one object, and "a chart, or a table?" goes away.
- **Form.** The first digit stands on the value and zero is the text margin. There is one run per line, set solid, in order of value.
  - Runs that agree make a straight edge.
  - Spread makes a slope.
  - Two outcomes make a step.

## 2. The rules of the form

**A run**
- Inter 600, tabular, in the ink of the text, with line height equal to size.
- The ink edge of the first digit is on the value. Its side bearing is compensated.
- Nothing else is drawn: no stroke, bar, dot, threshold or grid.
- Size never follows value.

| Medium | Run size |
| --- | --- |
| Desktop, up to 10 runs a group | 36/36 px, tracking −.02em |
| Desktop, above 10 | 20/20 |
| Phone | 24/24, and 18/18 above 10 |
| Table and trend | 18/18 |
| Slide | 27/27 (18 as seen) |
| A4 | 16/16 |
| README | 24/24 |
| Cover | 56/56 (18.2 as seen) |

**Number of runs**
- 1 run is one figure, 3 are a block, 10 a column, 26 a column at the smaller size.
- The mass counts the runs, and equal runs repeat. With an odd number, the middle line is the median.
- Above about 26 runs the form needs another answer. I did not draw one.

**What stands where**
- **Values:** they are the marks, at the page's precision (392, 1291, 6.76). `data-run` keeps the full value.
- **Zero and unit:** written once at the edge, "0 MiB/s". The cover has no zero written; its margin is zero.
- **Names:** Inter 400, secondary.
  - Desktop: in the left field, right-aligned under the claim.
  - Phone: on their own line at the edge.
  - Phone table and cover: beside the first figure.
- **Claim:** as the kit sets it. The node (14 px) hangs left of the median the claim quotes: 1291 in case 1, 357 in case 2, and nowhere else.
- **Grid:** none, because the values are written.

**Trend**
- Three small charts, each with its own zero edge, all on one scale. That is 1.15 px per ms at 1440, 0.28 at 390 and 0.20 at 320.
- One line per result, in date order. Each day is written once, with a small gap between days.

**Table row**
- The same drawing at 18/18, with every row on one ratio scale.
- The disko medians stand in one straight column, and what leaves it is the difference.
- Rows are grouped "More is better: further right" and "Less is better: further left".

**390 and 320 px**
- Zero stays at the text edge and the chart takes the full width. It is still text, with no scaling and no scrolling.

## 3. The wide sheets: 32 versions on cases 1, 3 and 5, and on table rows

**`wide-1-part.html`, 1–6: which part stands on the value**
- 1, first digit: **chosen**.
- 2, last digit: same picture, but 0.00 and 2 would hang left of zero.
- 3, middle: nobody can see which part counts.
- 4, decimal point: the reading part is inside the word.
- 5, height: 26 results need too much width, and there is no table row.
- 6, a line of words as long as its value: the repeated names outweigh the data.

**`wide-2-set.html`, 7–17: figures that would cover each other**
- 7, a line each, by value: **chosen**.
- 8, in the order they were run: a zigzag hides the shape. Kept for the trend.
- 9, set 18/28: the blocks dissolve.
- 10 and 11, sharing lines: the shape starts to depend on the width of the figures.
- 12, "×2": the mass no longer counts the runs.
- 13, pushed apart: the places are false.
- 14, last digits only: it must be decoded.
- 15, both groups on the same lines: they cover each other in case 3.
- 16, one order for all: the mix is seen only by reading names.
- 17, flush column: the control, and it shows what the place adds.

**`wide-3-block.html`, 18–26: names, zero, weight, size**
- 18, name on the first line: fails near zero.
- 19, name beside the first figure: used where space is short.
- 20, a line at zero: repeats the margin.
- 21, lines from zero: become bars.
- 22, median heavier: the runs are no longer alike.
- 23, weight 400: melts into the names.
- 24 and 25, larger sizes: 36 px is used up to 10 runs. Above 10 I settled on 20 px, between versions 7 and 24, so that case 5 fits its view. That size is not on the sheet.
- 26, kept precision: ".0" noise.

**`wide-4-row.html`, 27–32: the row of a table**
- 27, each row on its own scale: +178% and −0% end alike.
- 28, one scale: **chosen**.
- 29, heavier median: the runs are no longer alike.
- 30, medians only: the runs are lost. Used only in the A4.
- 31, a panel per group: the mixing cannot be seen.
- 32, flush: today's table.

## 4. The renders, all in `C/out/`

| File | Size of use | Theme | Source |
| --- | --- | --- | --- |
| `cases-{1440,390,320}-{light,dark}.png` | whole page | both | `cases.html` |
| `trend-{1440,390,320}-{light,dark}.png` | 1440×900, phone whole page | both | `trend.html` |
| `table-{1440,390,320}-{light,dark}.png` | whole page | both | `table.html` |
| `a4-light.png`, `a4-grey.png`, `a4.pdf` | 794×1123, one A4 page | light, grey | `a4.html` |
| `slide-light.png`, `slide-1280-light.png` | 1920×1080, seen at 1280×720 | light | `slide.html` |
| `cover-dark.png`, `cover-390-dark.png` | 1200×630, seen 390 wide | dark Brand | `cover.html` |
| `readme-288-{light,dark}.png` | 288 wide | both | `readme.html` |
| `stylescape-{light,dark}.png` | 1920×1080 | both | `stylescape.html` |
| `wide-1-part`, `wide-2-set`, `wide-3-block`, `wide-4-row` `.png` | 1920 wide | light | the same names `.html` |

- The shared drawing is `figure.js` and `figure.css`.
- `shots.sh`, `fixed.sh` and `checks.sh <page>` make the renders and run the checks again.

## 5. Colours and sizes

| Pair | Light | Dark | Cover |
| --- | --- | --- | --- |
| Runs, text (`text-primary`) on page | 96.8 | 96.0 | – |
| Names, zero, unit (`text-secondary`) | 85.4 | 77.9 | 78.5 |
| Claim; on the cover also the runs (`text-display`) | 85.4 | 85.8 | 86.5 |
| Row hairline (`border-structure`) | 56.5 | 52.3 | – |
| Node | 45.1, ring 96.8 | 48.1 | not computed |

- Run and secondary values, and the cover column, come from the checks. The claim, hairline and node values I computed with the kit's APCA on the same roles.
- In the A4 the secondary text uses `text-primary`, because 16 px at Lc 85.4 fails the audit.
- **Type sizes in px:**
  - Cases at 1440: 18, 20, 24, 30, 36, 98.7. Cases on the phone: 18, 24, 58.7.
  - Trend at 1440: 18, 30, 98.7. Table at 1440: 18, 24, 30, 98.7. Both on the phone: 18, 24, 58.7.
  - A4: 16, 20, 28, 50.9. README: 18, 24.
  - Slide as seen: 18, 24, 98.7. Cover as seen: 18.2, 20.8.

## 6. What the checks say

`audit` and `check.mjs` give **0 problems on every deliverable page**, in each theme it is made for, and at 1440, 390 and 320 where it applies. Marks are at most 0.01 px off their value.

**One failure stays, on a wide sheet.** `wide-3-block.html` has 37 problems. The ones I read are all of this kind: `FAIL one rises: "392" and "395" at 36px in one view`. That is version 25, showing the size itself among eight others.

**What a green result hides:**
- **README:** the six runs are its largest text, and I marked the run table `data-one`. Without that the audit says `one rises: "484" and "540" at 24px in one view`. The kit means that mark for a claim, so judge this one by eye.
- **A4 table:** its rows are not marked `data-chart="row"`, because they place only the median and write the range. `check.mjs` reads only case 4 there.
- **Stylescape:** the trend piece shows 10 of 26 results, so it is not marked for the check. I measured its three scales as equal.
- **Name collision:** the audit passed while "NixOS default" ran into "saving" in the phone trend. I found it by looking, fixed it, then ran my own overlap test on every deliverable page: none left.

**Blur test**, by eye on cases 1, 3 and 5, the trend and most of the table: where the masses lie, column against slope, the two bands of `fast` and the disko column all survive.

## 7. What it gives, its risks, its cost

**It gives**
- One object for chart, table row, cover and README.
- Exact values with no labels, legend or grid.
- Real text that wraps for 320 px and for 200% text.
- Something a stranger can describe in a sentence.

**Where it is weakest**
- **Small differences on a phone.** At 320 px, 392 and 395 are 0.5 px apart, so the digits tell them apart, not the place. In the "4 KiB read" row the medians are about 1 px apart.
- **The trend at 320 px.** The jump of `fast` is about 17 px, against about 98 at 1440. It is still visible, but it is the thinnest reading in the route.
- **The right edge misleads.** Four digits reach further right than three. The reader needs the one-line instruction. The cover and the README do not carry it.
- **Length.** The table is 2808 px tall at 1440 and 3436 at 320. The A4 fits only by dropping the single runs.
- **Empty space.** Cases of three runs leave the lower part of their view empty at 1440.

**A contradiction between the kit's words and this route.** The trend text says results are "under 146 ms" and "over 222", while the page prints 146 and 222 as runs (they are 145.8 and 222.1). I kept the words given. If this route is chosen, "from 139 to 146" would fix it.

**Choices to confirm**
- Charts are accessible tables with a label, not `role="img"`, since here the drawing is its own table.
- In the table, fragments print as "2", where the data's median reads "2.00".

**Cost as a system**
- Low for the drawing: one small component in CSS, with no chart library.
- The real work is the measured digit widths and side bearings, which are tied to Inter and must be measured again if the face changes.
- It also needs a rule for precision, and a second form for large counts.

## 8. What I could not verify

- How a real reader takes it: whether they read the left edge without being told, and how fast.
- Screen readers: the markup is there, but I ran none.
- Other browsers and real phones: only headless Chromium. The place depends on font metrics.
- Paper: the grey A4 is a conversion on screen, not a print.
- Text copied from the PDF: `pdftotext` returns the figures whole in the part I read, but another extractor lost some tabular digits.
- Figures with more than five digits, negative values, and groups of different sizes: not in the data.
