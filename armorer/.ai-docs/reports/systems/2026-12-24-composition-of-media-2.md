<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# System of the composition of covers, slides, pages and brand works, second round, 2026-12-24

- Skill: /sistema-progetta
- Commit: `de1469b`, in the worktree `.claude/worktrees/level-references`.
- It answers all 25 findings of `.ai-docs/reports/crits/2026-12-24-design-systems-composition-of-media.md`, "revise", on `.ai-docs/reports/systems/2026-12-24-composition-of-media.md`. What the first round says and this one does not change still holds.

## Summary

- The same composition, now true to its data: a cover names both things it compares, every value stands on its own level, a line leaves the claim and reaches its measure, and whether a result holds is computed from the runs, never typed.
- It was tried on every real result of Monad that compares two things: 77 results on three media, 231 drawings, 219 made and 12 refused with their reason.
- Level: full, since it answers a crit of that level. No token is added or renamed. No critic ran here: `/direzione-critica` reads it next.

Words used here: a *piece* is one cover, slide, A4 page or brand work. The *claim* is its large number or word, and the *proof* the lines beside it. The *shape* is the drawing of the data under the claim. A *run* is one measurement: a line in the shape. A *level* is the thin line at the value of one group of runs, and the *statistic* is how that value is computed from them: a mean, a median or a sum. The *axis* is the vertical line where the text at the right, the *label*, starts. The *step* is the thick part of the axis, as long as the difference. The *node* is the violet dot. A *carrier* is what holds a drawing: a slide, a cover, a page. A *token* is a named value that all the code reads.

## Goals

| # | Goal | How it is seen | Result |
| --- | --- | --- | --- |
| 1 | Each finding of the crit is answered | the table below | met |
| 2 | A cover, met alone, says what it compares | the build refuses a cover without both names; `covers-390.png` | met; no outside reader has tried it |
| 3 | Each value stands on its level, and covers no run | `check.mjs`, on 34 views | met, 0 problems |
| 4 | Whether a result holds follows from its runs | the weeds, said to hold, are refused | met |
| 5 | The checks find the faults they are for | 73 faults on the pages, 15 in the words, 15 in the build | met, 0 missed |
| 6 | Real results fit | `every-cover.png`, `every-slide.png`, `every-sheet.png` | met for 219 of 231; 12 refused, 10 of them covers |
| 7 | Every sentence of a sample is true in its data | `figures.py`, 188 figures and words in 23 pieces | met, 0 wrong |
| 8 | No new measure | seven tokens for each medium, as before | met |
| 9 | With the words covered, the pieces are told from other brands (criterion 11 of the brief) | a sheet of nine, outside the repository | **not proven**. To the author the decision is generic: only its proportions remain |

How each finding is answered:

| Finding | Answer | Seen |
| --- | --- | --- |
| 1 A cover does not say what it compares | The second line of its proof names both: "controller 9.6, timer 5.3". The build refuses a cover without both | `cover-worse.png`, `before-after-covers.png` |
| 2 A false cause | The true one, counted: "In the heat a bed lost more water a day than a pour gives, and the controller met it at 17% of water, not 30%" | `slide-decision.png` |
| 3 Values off their levels | Each on its level, with one rule for where runs are in the way | `slide-dry.png`, `sheet-garden.png` |
| 4 The line starts at the proof | It starts at the claim, on A4 too | `before-after-slides.png` |
| 5 A share compared with nothing | "16% too dry", with "9% with the timer" in the proof; "holds" now has a meaning for a share and a trend | `slide-share.png` |
| 6 The decision is the quietest slide | A claim of 117 px with a proof of two lines | `slide-decision.png` |
| 7 Invented data not said | The slide of words has the group of the source, and the check asks for it | `slide-method.png` |
| 8 The opening is a split screen | Two new fields, whose lines go dark one by one before the title; the owner approved them | outside the repository |
| 9 The A4 page has no title | A title of 27 px, 100 px over the first finding | `sheet-garden.png` |
| 10 No rule for a finding that is not clear | The node goes to the first finding that holds | `sheet-unclear-first.png`, `sheet-unclear-last.png` |
| 11 Means or medians, unsaid | The statistic is in the data, and each piece names it | every piece with data |
| 12 The verdict is typed | The build computes it from the runs | `source/results.json`, `source/refuse.py` |
| 13 The checks prove little | Written again: they read runs, levels, names and words from the data | `source/check.mjs`, `source/faults.mjs`, `source/figures.py` |
| 14 Real results have no form | All tried; a rule for units; the rest are non-goals | `every-*.png`, `real-*.png` |
| 15 The half line is in the code | It follows from a rule on the distances of the space language | "Space" |
| 16 "Eight litres a day" | "8 litres a bed each day" | `slide-long.png` |
| 17 A claim reads as one word | The space between two words goes back to its natural width; the type foundations change the value | `word-space.png` |
| 18 A short claim is torn from its sentence | "16% too dry" fills its column | `slide-share.png` |
| 19 "The controller" is not explained | "Controller that reads the soil" wherever two groups are drawn with names | `slide-water.png` |
| 20 One limit, two names | "One garden, one summer, sandy soil." everywhere, written once in the data | every piece of the garden |
| 21 A cover of five equal lines | Judged on two real covers: with no line of the sample they have four, and the address is quieter than the comparison | `real-cover-read.png`, `real-cover-name.png` |
| 22 Headings | The title is the first level, both claims the second, their parts the third | `sheet-garden.pdf` |
| 23 A reason of ADR 0064 does not hold | ADR 0067 says so and wins on it; ADR 0070 wins on its line of the statistic | the ADRs |
| 24 The plan makes the words wait | The generator of a piece goes to increment 2 | "Plan" |
| 25 One render at the wrong size | The shot reads the canvas from the content of the piece | `source/shoot.mjs` |

Asked of the user during the run, with the answers, in "To decide and sign-offs".

## Non-goals

- **A result of three things, a yes or no, or of one run each.** The results of Monad hold 105 measures; 77 compare two things with three runs or more, 11 compare three things, 11 are a yes or a no, and 6 have one run for each thing. These 28 go to the results table of the data foundations. No piece for them is asked for yet.
- **How data is drawn.** The runs and the lanes are now those of the data foundations. This design owns the axis, the thin lines, the node, the claim and the step, on a canvas of a fixed size.
- **The non-goals of the first round**: a page on the web, slides for a quote or a photograph, motion.

## Foundations

### A. What a claim may say

The crit found claims that no drawing measured. Drivers, in order: a piece met alone says what its number measures; the number is true in the unit the drawing shows; a real result fits.

| Option | Says what it measures | True in the drawing | Real results fit |
| --- | --- | --- | --- |
| Status quo: any number of the result | no: "304 litres" names a level, and the step shows a difference | no | not tried |
| **A difference the step measures: in percent while it rounds under 100%, from there in its unit (chosen)** | yes | yes | 219 of 231 |
| Always percent | yes | no from 100% on: "227% more" is longer than the whole first level | not counted; the clock would say "1,684% more" |
| How many times: "3.3 times" | yes | no: the step is not 3.3 of anything on the drawing | not counted |

- **Why it wins**: the length of the step and the number are one thing. It loses to "3.3 times" on how fast it is understood. The two levels are in the proof, "1,291, not 395", so the reader has the ratio too. Accepted.
- **The level is the statistic from which the claim is computed**, in the data with its name, and said on the piece: "Mean, 12 beds", "each value the median of its 3".
- **"Holds"** is computed, never typed. For the real results the rule is the one of the data foundations: no run of one passes a run of the other, and the medians are 10% or more apart. For the garden the 95% interval does not reach zero. For a share, the same holds between the two shares. For a trend, between the first moment and the last.
- **No figure and no word of comparison is typed by hand** in the content of a piece. "less", "more", "better" come from the data, or the build refuses.

### B. The value on its level

A value is a number at the weight of a name, on the thin line it belongs to. In the first round the values stood apart from their lines, and a cold reader took one for the other. The rule:

1. Over its level, at the left of its group. If a run is in the way, under the level at the right; then over it, lifted by one capital at most.
2. If none is free, the nearest free place beside the level, up to one line away.
3. It covers no run and no line, with air of two ties on each side.
4. It is always nearer to its own level than to any other.
5. With no such place the piece is refused by name. It is never drawn over a run.

Rule 4 came from the trial on real results: "5,212" stood free of every run, and on the line of the other level. The name stands under the first run of its group. On a cover there are no names: the proof has them.

The words of the zero, "0 days, less is better", stand at the end of the zero line, or in the first free place. Where no place is free the zero says "0 days" alone, and only when the label says which way is better.

A fault of the first round came to light here: the zero of the values was 2 to 3 px off the zero line. It is now on it.

### C. The line from the claim

As the user chose (ADR 0067): the line leaves the foot of the claim, reaches the node, and goes down the axis to the two levels. It stops before a letter that hangs under the baseline, as the "y" of "16% too dry". On A4 it was never tried by the crit; there it is 1 px thick and the claim is 52 px, and it holds: `before-after-sheet.png`.

### D. The A4 page

- A title of one line stands over the findings, and names the subject.
- The node goes to the first finding that holds. With none, the page has no node. `sheet-unclear-first.png` and `sheet-unclear-last.png` are the two pages that had no rule.
- Both claims have one size (the user decided, ADR 0066).

### E. A cover that is not clear

"Not clear" at 158 px is 613 px wide, and the column of a cover has 366. Two forms, both in `unclear.png`, outside the repository since it shows the opening:

| Option | A result that is not clear has its size | The data is seen | Same form as other covers |
| --- | --- | --- | --- |
| **"Not clear" on two rows (chosen)** | yes | yes, in a drawing of 249 px and not 407 | yes |
| An opening that asks the question | no: a question, with no answer | no | the form of a cover with no result |

The user chose two rows (ADR 0071). `cover-unclear.png`. The cost shows on the real results: 5 of the 27 that are not clear have no place for a value or for the zero in the lower drawing, and are refused on a cover. They fit a slide and an A4 page.

### F. The decision

As the user chose (ADR 0069): a claim of 117 px, with a proof of two lines that says what outweighs what. Then why, then what would change it. No node and no line, since nothing is measured. The lower half of the left column stays empty.

The first cause was false. The data says: in the 8 hot days every bed lost more water a day than its pour gave, in 96 of 96 cases on each side. The controller waters at 17% and so met the heat there; the timer met it at 30%. Of the 113 days too dry of the controller, 73 fell in the heat and 30 after it. `figures.py` counts them.

### G. The opening

The field is drawn so, not covered: each line ends at its own place, and goes dark before it. The last ends at x 1148 of the slide, 72 px before the title, and at x 500 of the cover. The crest stays lit. By measure, no hue is more than 3.2° off its colour, of 10° allowed, and the violet near its full strength covers 0.26% of the slide and 0.35% of the cover, of 1% allowed. The owner approved both. They are in `~/.local/share/armorer/routes/2026-12-24-composition-of-media-2/renders/`, with `slide-open.png`, `cover-open.png` and `openings.png`.

## Colour

No colour is added. The runs and the step take the roles of the data foundations, `color.data.series` and `color.data.step`; the second is not in the default branch yet. Measured by APCA (`apca-w3` 0.1.9) on the pages as drawn; the target for a mark is Lc 45 (ADR 0006).

| Mark | Role | Light | Dark | Brand |
| --- | --- | --- | --- | --- |
| Node | `color.mark.node` | **45.1** | -48.1 | -48.8 |
| Lines, levels, zero | `color.border.structure` | 56.5 | -52.3 | -53.0 |
| Runs | `color.data.series` | 82.3 | -49.1 | -49.8 |
| Step | `color.data.step` | 96.8 | -96.0 | -96.7 |
| Thin runs of a trend | `color.data.series.3` | 61.7 | -59.3 | -60.0 |
| Mean of a trend | `color.data.series.1` | 82.3 | -77.9 | -78.5 |

No pair misses the target. The lowest text is Lc 77.9, the secondary text on dark at 24 px. All values are in `source/pairs.txt`.

## Type

- **No size is added.** The A4 title takes the role `title`, 27 px.
- **The space between the words of a claim is its natural width** (the user decided). The type foundations take 0.1 em from it, and "17 points" reads as one word: `word-space.png`. The cost is that a claim of two words is up to a tenth of its size wider. "Not clear", the widest at four lines, is 1049 px in a column of 1064. The value lives in the type foundations, which change it.
- **How long a claim may be**, in times its size, before its column ends: on a slide 9.1 with two lines of proof, 5.4 with three, 3.8 with four; on a cover 2.3; on A4 5.7.

## Space, layout, shape and elevation

The measures of the canvases do not change. Two things that were written by hand now follow from other foundations (ADR 0072):

| px | Slide | Cover | A4 | Where it comes from |
| --- | --- | --- | --- | --- |
| White between two lines of the text | 29.8 | 29.3 | 13.4 | its line, less its capitals |
| Distances of the space language, half a line, one, two, four | 28, 56, 112, 224 | 35, 70, 140, 280 | 12.5, 25, 50, 100 | `space.*` |
| **Gap between two groups of the label** | **56** | **35** | **25** | the smallest of them that is not narrower than that white: as seen, two groups stand at least twice that white apart |
| Title of the A4 page to its first finding | — | — | 100 | `space.part` |
| Run, and the space between runs | 12, 4 | 18, 6 | 5.3, 1.8 | `data.run.*` |
| Small run, when there are many | 8, 2 | 8, 3 | 3.6, 1 | `data.run-small.*` |

- The rule of the gap gives half a line on the cover and one line elsewhere, with nothing written for the cover. A new medium gives values and gets its gap.
- An eighth token was the rival. It would name a value that follows from others, and be one more door.
- The two groups of runs part by one empty lane, as in the data foundations. A run that would be a dot is refused.
- Elevation: none, as before.

## Tokens

- The seven of the first round, with the same names and values. The files in `source/tokens/medium/` are the same, byte for byte.
- The pieces now read, beside them: `type.*`, `space.*`, `data.run.*`, `data.run-small.*` and `data.scale.*` of the three other foundations.
- Computed and never written: the gutter, the axis, the label, the step, the gap between groups.

## Components

What changes in each. Purpose, anatomy and content rules of the first round hold.

### The result

- **States**: *holds*, with node, line from the claim, and step; *not clear*, with none of them. Which one is computed.
- **What the shape is given**: the runs, their statistic, the verdict and its rule, the width and height. **What it gives back**: the levels, where each starts, the verdict, the statistic, the words that had no room, and a text with every value. This is the contract of the data foundations for a carrier.
- **A seam, still open**: the component of the data foundations gives back only the median. The garden compares means, so the garden cannot be built with it until it takes the statistic from the study. The first pieces that ship use real results, whose statistic is the median.
- **On a cover**: the claim is a number and its sign; the proof names both things; the source is the address alone, with "Sample: invented data" over it when it is.
- **For a screen reader**: on A4 the title is the first level, each claim the second, its parts the third. The figure lists the runs of each group, its level and the statistic.
- Seen: `cover-result.png`, `cover-worse.png`, `cover-unclear.png`, `covers-390.png` at the size of a feed, `slide-water.png`, `slide-dry.png`, `slide-dry-dark.png`, `slide-trend.png`, `slide-trend-dark.png`, `slide-share.png`, `slide-long.png`, `slide-unclear.png`, `sheet-garden.png`, `sheet-garden.pdf`; from real results `real-cover-read.png`, `real-cover-name.png`, `real-slide-read.png`, `real-slide-pieces.png`, `real-slide-disk.png`.

### The decision

- **Purpose**: the choice at the end of a deck. **Not for** a method, which keeps its title.
- **Anatomy**: claim of a few words; a proof of two lines, with what outweighs what; why; what would change it; source; name.
- **Refused**: a proof of one line.
- Seen: `slide-decision.png`, `slide-decision-dark.png`.

### The slide of words

- It gains the group of the source, before the name. Seen: `slide-method.png`.

### The A4 page

- It gains its title and the rule of the node. Seen: `sheet-garden.png`, `sheet-unclear-first.png`, `sheet-unclear-last.png`.

### The opening

- Its fields are new. Everything else holds.

### The brand work

- No change.

## Patterns and guidelines

| Do | Do not | Why, in a real case |
| --- | --- | --- |
| "896 MiB/s", with "1,291, not 395" | "227% more" | the step is not 227% of anything on the drawing |
| "controller 9.6, timer 5.3" on a cover | "9.6 a bed, not 5.3" | the loss was told less clearly than the win |
| "16% too dry", "9% with the timer" | "16%" alone | a share met alone has no direction |
| "Not clear", then "if fewer weeds, kg a bed" | "5% fewer weeds" | the interval reaches zero, and the build refuses it |
| "In the heat a bed lost more water a day than a pour gives" | "sandy beds dry in a day" | the first is counted in the data, the second was false |
| "Each value the median of its 3" | a level with no name | two statistics gave 4.3 days and 7 |

## Governance and doors

- No name is added, renamed or removed, so the doors and their plans are those of the first round: the seven names, the contract of the shape, the order of the label.
- The contract of the shape is now one text, in the data foundations. The statistic it must take is an addition, never a change of meaning.
- Health, on the first ten real pieces: pieces refused, with their reason; claims rewritten to fit; slides of words for each slide with a result.

## Pre-mortem

A year later, people work around this system. The likeliest reasons:

1. **A refusal stops a real piece the evening before a talk.** Changed: every refusal says what does not fit and by how much. The 12 real ones are known and listed. Still open: no refusal proposes what to write instead.
2. **Most slides turn out to be words**, and the deck looks like any other. It still holds, and nothing here solves it. With its words covered the decision is any brand's. The first real deck decides.
3. **Two statistics live side by side**, and somebody compares a mean with a median. Changed: each piece names its own, and the check reads it. The seam with the component is written in "Components".

## Tests

| Test | Level | Where | What it confirms |
| --- | --- | --- | --- |
| The tokens pass the official schema; margin, thing, gutter and label fill the canvas; the gap follows from the space tokens | unit | CI, `internal/dtcg` | "Space" |
| The verdict follows from the runs, and a claim from the verdict | unit | CI, from `refuse.py` | A |
| Every figure and word of comparison comes from the data | unit | CI, from `figures.py` | A |
| Levels, runs, values, names, line, node, step and order | browser | CI, from `check.mjs`, with its faults | B, C, D |
| Every published result is drawn or refused by name | unit | CI, from `trials/every.py` | A, B |
| The tags of the PDF, in order | integration | CI | D |
| The A4 page, printed, is read whole | by hand | **the owner** | criterion 13 of the brief |
| With the words covered, the pieces are picked out | by a judge | `/direzione-critica` | criterion 11 |

**What ran here, whole:**

- `build.py`: no piece refused. `refuse.py`: 15 faults, 0 missed.
- `check.mjs`: 34 views, light and dark, 0 problems; 73 faults, 0 missed. Every fault the crit listed is one of them, or one of `refuse.py`.
- `figures.py`: 188 figures and words in 23 pieces, 0 wrong; 15 faults, 0 missed.
- `trials/every.py`: 50 of the 77 results hold, 27 are not clear. 219 drawings of 231: 67 covers, 76 slides, 76 A4. The 12 refused, all in `source/every.txt`:

| Refused | Times | Why |
| --- | --- | --- |
| A virtual machine's image after random writes, on a cover | 4 | the claim, "86,776", is 442 px wide, and the column 366 |
| The same image read after that, on a cover | 1 | the zero has no free place |
| A result that is not clear, on a cover: a large file written and the CPU to write 1 GiB, on two machines, and small random reads on one | 5 | under a claim of two rows a value, or the zero, has no free place |
| The clock one hour ahead, on a slide and on A4 | 2 | the zero has no free place: the first level is 0.3 s of 5.1 |

- **Two numbers told to the user before the sign-offs were wrong**, and were found while this report was written. The refusals told were 8: that trial read older results, and drew the covers that are not clear as if their claim stood on one row. They are 12. The height that the second row takes was told as 110 px: it is 158, one line of the claim. The renders shown to the user were right.
- On four A4 drawings the zero says its unit alone.
- All of it ran again from the `source/` of this report, in a clean folder, after the formatter of the repository. That run found one fault more: the formatter sorts the keys of a JSON file, and the order of the two groups came from the keys, so "47 more ms" had its words turned round. The groups are a list now. The results of Monad keep them under keys: increment 3 must not read an order from them.
- `pairs.mjs`: 0 pairs under Lc 45.
- The text audit, 33 views, records **5 failures**, all kept in `source/audit.txt`:

| Failure | Times | What it is |
| --- | --- | --- |
| Two texts at the largest size, on the A4 pages | 3 | two claims of one size: the user decided (ADR 0066) |
| Two texts at the largest size, on `cover-unclear` | 1 | "Not" and "clear" are one claim on two rows, which the tool counts as two |
| Line height 1.09 in the title of the cover | 1 | the exception of the type language for titles (its ADR 0035) |

- Of the rejected options: "227% more", "304 litres" and "5% fewer" are refused by the build; the space of -0.1 em joins "17 points".

**What each change made worse:** the line from the claim is one more horizontal line on every piece with data. The A4 page starts with its title and no longer with the claim. The drawing of `cover-unclear` is 249 px high and not 407. A claim of two words is wider.

## Plan

Each is one pull request, green and reverted alone. The fonts are already in the default branch (`d2426cb`).

1. **The tokens.** `armorer/tokens/medium/` gains `layout` and `mark` for slide, cover and sheet; `armorer/internal/dtcg/` accepts a token that exists in some contexts only, and names it when it is asked for elsewhere. After increments 1 and 2 of the type foundations. Tests: schema, sums, the refusal.
2. **The pieces with no data.** The style sheet of the canvases with its computed values, and the generator of a piece from its content; the opening, the slide of words, the decision, the brand work. After the style sheet of the type and the tokens of space. Tests: geometry, order, source, proof or artwork.
3. **The result.** Claim, line, node, step, around the shape of the data foundations; the words from the data. After increments 1 to 4 of the data foundations. Which thing comes first is said in the data, never taken from the order of its keys. Tests: `check.mjs`, `figures.py`, `refuse.py`, every published result.
4. **The PDF.** The A4 page, its headings, its tags. Tests: the structure read back. Then the owner prints one.

`/progetta` names the folder of the generator and its language.

## To decide and sign-offs

Asked on 2026-12-24, each with its renders and its cost. All answered as recommended.

| Asked | Its cost, as told | Answer |
| --- | --- | --- |
| The two new fields of the openings | the edge is softer | approved (ADR 0068) |
| The space between the words of a claim: natural, or less 0.1 em | a claim of two words is up to a tenth of its size wider, and the type foundations change a value | natural |
| A cover that is not clear: two rows, or an opening that asks | the drawing loses 110 px, as told; 158 in truth | two rows (ADR 0071) |
| **Sign-off**: the changed foundations, A to D and "Space" | the composition is built after the tokens of space and data | signed (ADRs 0070, 0072) |
| **Sign-off**: the result | some real drawings of 231 are refused: 8, as told; 12 in truth | signed |
| **Sign-off**: the decision | half of the slide stays empty, and with no words nothing says Monad | signed |
| **Sign-off**: the A4 page | it was never printed | signed |
| **Sign-off**: the slide of words | as the decision | signed |
| Skill `/sistema-progetta`, "Role and bar": "A form for data is tried on every real result the project keeps, before its sign-off: those it cannot hold are counted and named, and the rest are looked at on one sheet." Finding 14, and rule 4 of the values, which only that trial showed | one more trial in each run that draws data | added |

**What this design hands on:**

- To the **type foundations**: the space between the words of a claim, from -0.1 em to 0.
- To the **data foundations**: the statistic as a member of the data, beside the verdict; rules 3 and 4 of the values; the zero that says its unit alone.
- To the **owner**: to print `sheet-garden.pdf`, and see whether its tinted ground leaves a white border at the edge of the paper.

## Independent critique

- Level: full. No subagent ran here: the critics of `/direzione-critica` read this design next, as the second and last crit of this work, on these findings and their fixes. ADRs 0070 to 0072 are `PENDING` until then.
- What to look at first, by the author: whether the line from a short claim is read as a level of the data, on `cover-result.png` and `slide-trend.png`; the decision with its words covered; the runs of a cover at 390 px; the crowded drawings of `every-cover.png`, where "397" and "0" stand close, and "9,999" and "10,910".

## Sources

- The first round and its crit; the brief and the route of the composition, 2026-12-23; ADRs 0006, 0030 to 0032, 0062, 0063, 0064 to 0069.
- The results of Monad, `monados/benchmarks/results/` on the default branch at `d2426cb`, the last record of each file, 2026-12-14 to 2026-12-24. `source/lib/monados.json` keeps the five used in the real pieces, with date, commit and machine.
- In other worktrees, read on 2026-12-24 and not merged: `data-language` at `6b9a3e1` (its ADRs 0034 to 0037, and the data foundations); `space-and-shape` at `4a3ec07` (its ADRs 0034 to 0040, the space foundations and their crit, "revise"); `type-foundations-landscape` at `8640ecf` (the tokens of the type, ADRs 0033 to 0042); `token-outputs` at `a5125ea` (the style sheet of the colours). Three works have used the same numbers of ADRs: they are given again when the works meet.
- *Personal Brand → Main* in Figma, read again on 2026-12-24 through its MCP server: Brand Foundations, Color Specification but for its old Brand Book, Visual Exploration. No difference from the last reading. Its type was not opened (ADR 0029).
- `apca-w3` 0.1.9. Barlow 1.408 and Inter 4.001, both under the SIL Open Font License 1.1.
- Tools: Chromium 159.0.8154.58, headless, for every render, check and PDF; Node 22.22.1; Python 3.14.4 with fontTools 4.61.1, Pillow 12.1.1 and NumPy 2.3.5; ImageMagick for the sheets; Poppler for the tags of the PDF.
- The garden is invented (the user decided), and each piece that shows it says so.

Not verified:

- A reader who did not draw the pieces: every "seen" above is the author's.
- A printed page; a screen reader on the PDF, whose tags alone were read.
- Another browser than Chromium, forced colours, a projector, a program for presentations.
- The garden in the component of the data foundations, which does not take a mean yet.
- A language longer than English.
