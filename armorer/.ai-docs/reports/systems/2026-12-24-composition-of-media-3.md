<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# System of the composition of covers, slides, pages and brand works, third round, 2026-12-24

- Skill: /sistema-progetta
- Commit: `22564d2`, in the worktree `.claude/worktrees/level-references`.
- It answers the 23 findings of `.ai-docs/reports/crits/2026-12-24-design-systems-composition-of-media-2.md`, "ready with fixes", on `.ai-docs/reports/systems/2026-12-24-composition-of-media-2.md`. What the earlier rounds say and this one does not change still holds.

## Summary

- The same composition, now true when a piece is met alone: each piece says the condition its result holds under, a result in pairs is drawn by its differences, and "Not clear" on a cover is one row, smaller than a win.
- The words of a real result are written from its data, and whole pages are counted, not drawings: 222 of 231 pages of the 77 real results are built, and the other 9 are refused, each with its reason.
- Level: full. It answers a crit of that level and adds one token, `type.claim.unclear`. No critic ran, and none reads this design next: the crit of what is built does.

Words used here: a *piece* is one cover, slide, A4 page or brand work. The *claim* is its large number or word, and the *proof* the lines beside it. The *label* is the column of text at the right. A *run* is one measurement: a short line in the drawing. A *pair* is two things measured side by side, as two neighbouring garden beds. A *level* is the thin line at a value. The *statistic* is how that value is computed from the runs: a mean, a median or a sum. The *condition* is what must be true for the result to hold, as "after 20 s idle". The *axis* is the vertical line beside the label, the *step* its thick part, as long as the difference, and the *node* the violet dot. A *token* is a named value that all the code reads. A *fault* is a mistake put in on purpose, to see whether a check finds it.

## Goals

| # | Goal | How it is seen | Result |
| --- | --- | --- | --- |
| 1 | Each finding of the crit is answered | the table below | met |
| 2 | A cover of a real result is true alone | the build refuses a piece without its condition; `real-cover-name.png` beside `real-cover-next.png` | met; no outside reader has tried it |
| 3 | Whole pieces fit, not only drawings | `every-cover.png`, `every-slide.png`, `every-sheet.png` | 222 of 231; 9 refused, 6 of them covers |
| 4 | The words follow the data | every page built again from a newer record, with no word edited | met: 26 pieces, and again 222 of 231 |
| 5 | The checks find sentences made false | 39 faults in the words, 126 in the pages, 35 in the recount | met, 0 missed. Six are found only because a person has read the sentence |
| 6 | One new name at most | `type.claim.unclear` | met |
| 7 | With the words covered, the pieces are told from other brands (criterion 11 of the brief) | a sheet of nine, outside the repository | **not proven**: to the author the decision is still generic |

How each finding is answered:

| Finding | Answer | Seen |
| --- | --- | --- |
| 1 A cover false alone | The condition is a member of the result, and the build refuses a piece without it. On a cover it comes first, then the count of the runs, then the statistic, while they fit. Where another part of the same machine gives another verdict or another percentage, the piece names its part: "desktop", "SATA", "no AES". That is so for 57 of the 77 results | `real-cover-name.png`, `real-cover-next.png` |
| 2 "default" names two things | The first word of the name in the data: "NixOS", "disko" | `covers-390.png` |
| 3 Drawings counted, not pieces | Whole pages, with every word. Names take a row each where one row does not hold both | `every-*.png`, `source/every.txt` |
| 4 The limit has left the covers | "Mean, 12 pairs, 1 garden"; the days are in the first line | `cover-result.png`, `cover-unclear.png`, `sheet-unclear-last.png` |
| 5 The order of the runs, unsaid | "Each line is a run, from the lowest" | every slide and A4 page with runs |
| 6 A name at another level | A name obeys the rule of the value. Both also stand over the runs they name, for half of their width or more | `real-slide-read.png`, `every-cover.png` |
| 7 "16% too dry" is no sentence | "16% of days", then "too dry with the controller, and 9% with the timer" | `slide-share.png` |
| 8 Pairs drawn as two groups | One line for each difference (ADR 0074). The claim, its interval and the step come from the mean of the differences | `slide-water.png`, `slide-dry.png`, `sheet-garden.png` |
| 9 Two forms of "Not clear" | One row at 112 px, no node, no line (ADRs 0073, 0076) | `cover-unclear.png` |
| 10 The statistic, unsaid | The word comes from the data. The build refuses a piece without it, and one that names a statistic none of its results has | `source/build.py`, `complete` |
| 11 Checks that miss the meaning | Names, order, alternatives and visibility are read again. Each sentence is on a list of sentences read, and a changed word leaves it | "Tests" |
| 12 The trend placed by hand | The step joins the median of the first 5 days and that of the last 5, as in the data language. Its words take the rule of the values | `slide-trend.png`, `trend-ranges.png` |
| 13 Increment 2 needs increment 3 | The decision and the slide of a method move to increment 3 | "Plan" |
| 14 "8 litres a bed each day" | "The timer is set to 8 litres a bed each day, rain or not." | `slide-long.png`, `sheet-garden.png` |
| 15 "from draws of the 12 pairs" | "from 10,000 draws of the 12 pairs" | `sheet-garden.png` |
| 16 Whose is the 30% | "the controller’s met it at 17% of water, the timer’s at 30%", and "Filling the soil before the heat." | `slide-decision.png` |
| 17 The openings do not say the data is invented | "Sample: invented data" over the name, only when the work is invented. The title of the cover opening is shorter, on three rows | outside the repository |
| 18 Two numbers read as one | One figure of air between them, and no "0" beside a value of zero | `every-cover.png` |
| 19 The gap chosen by size | `space.next` by its name, and `space.within` on a cover as a stated exception (ADR 0077) | "Space" |
| 20 A false line in ADR 0072 | Corrected by the crit itself | ADR 0072 |
| 21 A count that no code makes | `read.py` counts it: "Foundations", D | `source/read.py` |
| 22 A false line in ADR 0066 | Corrected by the crit itself | ADR 0066 |
| 23 "No run of one passes the other's" | "No run of disko is as fast." | `real-slide-read.png` |

The crit also named three things it did not count, and they stand: the second finding of an A4 page has no node and no line (the user decided, ADR 0066); the lower half of the decision is bare (ADR 0069); the four covers of "86,776" are refused.

Asked of the user during the run, with the answers, in "To decide and sign-offs".

## Non-goals

- **Every result on a cover.** Six are refused; five of them have a slide and an A4 page. The sixth is the clock, named below.
- **A result of three things, a yes or no, or of one run each**: 28 of the 105 measures of Monad, as in the second round.
- **A better decision slide.** With its words covered it is any brand's. The user signed it, and the first real deck shows how many a deck has.
- **The non-goals of the first round**: a page on the web, slides for a quote or a photograph, motion.

## Foundations

![Covers, before at the left and now at the right](2026-12-24-composition-of-media-3/before-after-covers.png)

### A. The words of a real result come from its data

In the second round a person wrote each real piece. Now one table, `source/lib/measures.json`, holds a phrase for each of the 22 kinds of measure, and `phrases.py` writes the piece from it: the direction, the two names, the condition, the count of runs, the statistic.

| Option | A cover is true alone | A new record needs no hand | A sentence reads well |
| --- | --- | --- | --- |
| Status quo: each piece written by a person | only if they think of it: finding 1 | no | yes |
| **One phrase for each measure, the rest from the data (chosen)** | yes: the build refuses what is missing | yes | mostly |
| A piece is refused until a person has read it | yes | no | yes |

- **Why it wins**: on the first two. It loses on the third: some lines are plain and stiff. Accepted, and the user has read the table.
- **Its best proof came by chance.** While this report was written, a newer record of the network benchmark reached the default branch. All 26 pieces were built again from it with no word edited. The cover of the names went from "47" to "45 more ms". 37 views and the whole pages were judged again: 0 problems, 222 of 231.
- **What the edges of the data showed.** On other days the trend said "0 gained water", "1 points" and "from 36% to 36%". Now the build writes "point" for one, adds a digit when two levels round alike, and says a loss as a loss. The user added this trial to the skill.

### B. Pairs, by their differences

![Slides, before at the left and now at the right](2026-12-24-composition-of-media-3/before-after-slides.png)

As the user chose (ADR 0074). Each line is a pair, from the lowest, over a zero that means "no difference". The step goes from that zero to the mean. "Worse in 10 of the 12 pairs" was only said; now ten lines are seen over the zero and two under it.

| Result | Claim | 95% interval, 10,000 draws of the 12 pairs | Holds |
| --- | --- | --- | --- |
| Water | 36% less | 33 to 40% | yes |
| Days too dry | 4.3 days more | 0.8 to 7.4 | yes |
| Weeds | 4% fewer | from 9% fewer to 1% more | not clear |

**The cost**: 304 and 478 litres stand in the words alone.

### C. Where a word may stand

The rule of the second round stays: a value stands on its own level, covers no run, and is nearer to its own level than to any other. The trial on whole pages added four lines:

1. The name of a group obeys the same rule.
2. A value or a name stands over the runs it names for at least half of its width. On some covers a value stood free of every run and over the runs of the other group: "3,744" over those of disko.
3. A word stands at most 2.9 capitals from its level. On other days of the trend one stood 105 px away.
4. When a word finds no place, the drawing gives up the height of one word and tries again. Only then is the piece refused, by name.

### D. The garden, counted again

`read.py` counts what the decision says, from the soil of each bed on each day:

| Beds | Lost on a hot day | A pour gives | Lost more | Days too dry before, in and after the heat |
| --- | --- | --- | --- | --- |
| Of the controller | 11.5 to 18.5 l | 11 l | 96 of 96 | 10, 73, 30 |
| Of the timer | 13.6 to 19.8 l | 8 l | 96 of 96 | 0, 15, 48 |

The sums are 113 and 63 days. The study counts 115 for the controller: it reads the water before it is rounded, and the pieces use its number.

### E. The trend

The step joins two medians, of the first 5 days and of the last 5: 36% and 18%, so "18 points". Nothing in it is placed by hand: six ranges of days were built with other ends, and all pass.

![Six ranges of days, with ends of 3, 5 and 10 days](2026-12-24-composition-of-media-3/trend-ranges.png)

- An end has 3 days or more.
- "All 12 lost water" and the interval of the 12 beds, from 16.2 to 19.5 points lost, say that it holds. **The data language has not decided its rule for a trend**; this is the rule of the garden's study, and gives way to it.
- The drawing shows that the last days rise again. The claim is about the two ends and says so: "from 36% in the first 5 days to 18% in the last 5".

## Colour

No colour is added. Measured by APCA (`apca-w3` 0.1.9) on the pages as drawn; the target for a mark is Lc 45 (ADR 0006).

| Mark | Role | Light | Dark | Brand |
| --- | --- | --- | --- | --- |
| Node | `color.mark.node` | **45.1** | -48.1 | -48.8 |
| Lines, levels, zero | `color.border.structure` | 56.5 | -52.3 | -53.0 |
| Runs | `color.data.series` | 82.3 | -49.1 | -49.8 |
| Step | `color.data.step` | 96.8 | -96.0 | -96.7 |
| Thin runs of a trend | `color.data.series.3` | 61.7 | -59.3 | -60.0 |
| Mean of a trend | `color.data.series.1` | 82.3 | -77.9 | -78.5 |

No pair misses the target. The lowest text is Lc 77.9. All values are in `source/pairs.txt`.

## Type

One size gets its name (ADR 0076). "Not clear" on a cover:

| Size | Width of the two words | What happens |
| --- | --- | --- |
| 158 px, as a win | 613 px | it runs over the label, which starts 474 px from the margin |
| 124 px | 481 px | it touches the label |
| 120 px | 465 px | 9 px from the label |
| **112 px (the user decided, ADR 0073)** | **434 px** | **40 px from the label** |

- Its words pass over the axis, so the axis starts under them.
- The space between the words of a claim keeps its natural width (the user decided in the second round). The type foundations still have to change that value.
- On a slide and on an A4 page "Not clear" has the size of the other claims.

## Space, layout, shape and elevation

No measure seen changes. The gap between two groups of the label is now named, no longer chosen by its size:

| Distance | Slide | Cover | A4 |
| --- | --- | --- | --- |
| `space.within` | 28 | **35** | 12.5 |
| `space.next` | **56** | 70 | **25** |
| `space.group` | 112 | 140 | 50 |
| `space.part` | 224 | 280 | 100 |

In bold the gap of each medium, in px. The cover is the one exception: with 70 px its address would stand 12 px from the name.

The line from a claim met the axis half a pixel off, since the height of a capital is not a whole number of pixels. That height is now rounded, and the node stands exactly on both lines. Elevation: none, as before.

## Tokens

One is added. It exists in the context `cover` of `medium`, and in no other:

```json
{
  "type": {
    "claim": {
      "$type": "typography",
      "unclear": {
        "$value": {
          "fontFamily": "{primitive.family.barlow}",
          "fontSize": { "unit": "px", "value": 112 },
          "fontWeight": "{primitive.weight.medium}",
          "letterSpacing": { "unit": "px", "value": -1.12 },
          "lineHeight": 1
        }
      }
    }
  }
}
```

- It is `source/tokens/medium/cover.unclear.tokens.json`, whole, a file of its own until the type foundations take it into the type of the cover.
- The seven measures of a canvas keep their names and values (ADR 0065).

## Components

What changes in each. Purpose, anatomy and content rules of the earlier rounds hold.

### The result

![Two covers from the same file: the name looked up after 20 seconds of silence, and right after another](2026-12-24-composition-of-media-3/covers-390.png)

- **What it is given**: the runs, their statistic, the verdict and its rule, and now the **condition**, in two lengths: short for a cover, said whole for a slide and an A4 page. Five of the 77 results name none, since every machine gives the same: the start-up, and the space of the programs.
- **Forms**: two groups of runs; pairs, by their differences; a share of a whole; a trend. The data says which, and a result in pairs drawn as two groups is refused.
- **On a cover**, in this order: what differs; both names with their values; the condition, the count and the statistic, while they fit; the address; the name. Four lines at most before the address.
- **States**: holds; not clear, with no node, no line and no step.
- **For a screen reader**: as in the second round, and the figure now lists the differences of the pairs.
- Seen: `cover-result.png`, `cover-worse.png`, `cover-unclear.png`, `slide-water.png`, `slide-dry.png`, `slide-unclear.png`, `slide-share.png`, `slide-trend.png`, `slide-long.png`, with `-dark` for five of them; from real results `real-cover-name.png`, `real-cover-next.png`, `real-cover-read.png`, `real-cover-space.png`, `real-slide-read.png`, `real-slide-pieces.png`, `real-slide-disk.png`.

### The A4 page

![The A4 page, before at the left and now at the right](2026-12-24-composition-of-media-3/before-after-sheet.png)

- Its findings follow the forms of the result. A page of real results is new: `real-sheet.png`, `real-sheet.pdf`.
- Seen: `sheet-garden.png`, `sheet-garden.pdf`, `sheet-unclear-first.png`, `sheet-unclear-last.png`.

### The decision

- Its cause says whose each value is, and what would change it is an action. Seen: `slide-decision.png`, `slide-decision-dark.png`.

### The opening

- It says "Sample: invented data" over the name when the work is invented. The title of the cover opening is "Watering by what the soil measures", three rows and shorter, so that the line fits. Seen outside the repository, in `~/.local/share/armorer/routes/2026-12-24-composition-of-media-3/renders/`.

### The slide of words, and the brand work

- No change. Seen: `slide-method.png`.

## Patterns and guidelines

| Do | Do not | Why, in a real case |
| --- | --- | --- |
| "monados 80, NixOS 33", "after 20 s idle" | "monados 80, default 33. Median of 5" | right after another name it is 23 ms against 22, "Not clear" |
| "Mean, 12 pairs, 1 garden" | "Mean, 12 beds, 60 days" | a reader cannot tell one garden from many |
| "16% of days", then "too dry with the controller" | "16% too dry" | something is 16% too dry |
| ten lines over a zero and two under it | two groups of sorted beds | "worse in 10 of the 12 pairs" must be seen |
| "The timer is set to 8 litres" | "8 litres a bed each day" | 8 × 12 × 60 is 5,760, and the meters gave 5,736 |
| "No run of disko is as fast." | "No run of one passes the other's." | the first says which way is better |

## Governance and doors

- **One new name, `type.claim.unclear`.** Once a product reads it, a rename or a removal is a one-way door. It ships in 0.x, before any consumer. From 1.0.0 it would change by an alias marked `$deprecated` for one major version (ADR 0012).
- **The condition is a new member of a result**, beside the statistic. It is an addition, and the data language must take it.
- A phrase for a new measure is added to the table and read by the owner; without one the build stops and names the measure.
- Health, on the first ten real pieces: as in the second round, and the sentences changed after their reading.

## Pre-mortem

A year later, people work around this system. The likeliest reasons:

1. **The list of sentences read becomes a stamp.** Someone adds a sentence without reading it, since the build asks for its entry. Changed: an entry names its proof, or says in words which part only a person reads. Still open: nothing shows that the person did. Six faults in 39 depend on it.
2. **A condition is missing from the data**, so nothing is refused. Changed: a result that differs from the same measure on another machine must name its machine. Not covered: a condition nobody measured both ways.
3. **Real covers look alike**: a number and four short lines. It holds, and it is the price of saying the condition. The first ten covers decide.

## Tests

| Test | Level | Where | What it confirms |
| --- | --- | --- | --- |
| The tokens pass the official schema; a token of one context, asked for elsewhere, is refused by name; the gap is the distance named | unit | CI, `internal/dtcg` | "Tokens", "Space" |
| Verdict, claim, statistic, condition and limit follow from the data; a sentence not read is refused | unit | CI, from `refuse.py` | A, B |
| Results and words counted again by other code | unit | CI, from `figures.py` and `read.py` | A, D |
| Every published result is built as a whole page, or refused by name | unit and browser | CI, from `trials/every.py` | A, C |
| Levels, runs, values, names, line, node, step and order | browser | CI, from `check.mjs`, with its faults | B, C, E |
| The tags of the PDF, in order | integration | CI | the A4 page |
| Each sentence that no check proves | by hand | **the owner** | A |
| The A4 page, printed, is read whole | by hand | **the owner** | criterion 13 of the brief |
| With the words covered, the pieces are picked out | by a judge | the crit of what is built | criterion 11 |

**What ran here, whole**, from the `source/` of this report, in a clean folder, after the formatter of the repository:

- `build.py`: 26 pieces, none refused.
- `check.mjs`: 37 views, light and dark, 0 problems. 107 faults, 0 missed, and the 19 faults in the pages of the second crit, 0 missed.
- `figures.py`: 83 results and 26 pieces counted again, 0 wrong. 29 faults in the words and 6 in the data, 0 missed.
- `refuse.py`: 39 faults, 0 missed. **Without the list of sentences read, 6 are missed**: a word changed for another, the false cause of the first crit, the coin made a gardener, "rain or not" made its opposite, the decision reversed, "under" made "over". No rule catches these; only reading does.
- Of the 16 faults in the words of the second crit, 14 are in `refuse.py`. The other two, a wrong statistic and a wrong verdict of a real result, have no typed words to change any more: they are among those of `figures.py`.
- `read.py`: 44 sentences, 11 proofs run, 0 wrong. 17 sentences have a part that only a person reads. This session filled the list; the user read and confirmed the parts with no proof.
- `trials/ranges.sh`: 6 ranges of days, 0 problems.
- `pairs.mjs`: 0 pairs under Lc 45.
- The two PDF files: tagged, one A4 page each, fonts inside.
- `trials/every.sh`: 71 covers of 77, 76 slides of 77, 75 A4 pages of 77, each with two results. 298 views judged, 0 problems. The 9 refused, all in `source/every.txt`:

| Refused | Times | Why |
| --- | --- | --- |
| The image of a virtual machine after random writes, on a cover | 4 | the claim, "86,776", is 433 px wide, and the column 366 |
| The same image read after that, on a cover, on the processor without AES | 1 | the zero has no free place |
| The clock one hour ahead: its cover, its slide, and the two A4 pages that hold it | 4 | the zero has no free place: the first level is 0.3 s, of 5.1 |

**So one real result, the clock, has no piece at all.** It goes to a table.

The text audit, 36 views, records **7 failures**, all in `source/audit.txt`:

| Failure | Times | What it is |
| --- | --- | --- |
| Two texts at the largest size, on the four A4 pages | 4 | two claims of one size: the user decided (ADR 0066) |
| Line height 1.09 in the title of the cover opening | 1 | the exception of the type language for titles |
| Line height 1.25 in three rows of proof, on `real-cover-next` and `real-cover-read` | 2 | three short rows of a cover, not running text. Accepted; the crit of what is built should look at it |

Two faults of the work itself, found while it was closed:

- The images kept in the repository have 256 colours, and in 21 of the first 35 the violet of the node had changed, to blue on the A4 pages. `keep.py` now keeps it exact. **The A4 images of the second round have that fault**: their node is blue there, and violet in the PDF. That report is not rewritten.
- The list of faults had none for a missing condition, though the build refused it. There are three now, one for each medium.

**What each change made worse:** the values of a pair stand in the words alone; "Not clear" is quieter than a win; on some covers the condition takes the place of the statistic; covers with three rows of proof are fuller; the title of the cover opening says less.

## Plan

Each is one pull request, green and reverted alone.

1. **The tokens.** `armorer/tokens/medium/` gains `layout` and `mark` for slide, cover and sheet, and `type.claim.unclear` for the cover; `armorer/internal/dtcg/` accepts a token that exists in some contexts only, and names it when it is asked for elsewhere. After increments 1 and 2 of the type foundations. Tests: schema, sums, the refusal.
2. **The pieces with no result.** The style sheet of the canvases, and the generator of a piece from its content; the opening and the brand work. After the style sheet of the type and the tokens of space. Tests: geometry, order, source, proof or artwork.
3. **The result, and what quotes it.** Claim, line, node, step, around the shape of the data foundations; statistic and condition as members of a result; the words from the data, and the list of sentences read; the decision and the slide of a method. After increments 1 to 4 of the data foundations. Which thing comes first is said in the data, never taken from the order of its keys. Tests: `check.mjs`, `figures.py`, `refuse.py`, `read.py`, every published result.
4. **The PDF.** The A4 page, its headings, its tags. Tests: the structure read back. Then the owner prints one.

`/progetta` names the folder of the generator and its language.

## To decide and sign-offs

Asked on 2026-12-24, each with its cost. All answered as recommended.

| Asked | Its cost, as told | Answer |
| --- | --- | --- |
| The name of the 112 px size: `type.claim.unclear`, `type.verdict`, or none | one more name, a one-way door once published | `type.claim.unclear` (ADR 0076) |
| **Sign-off**: the changed foundations: the new token, and the gap by its name with the exception of the cover | one medium keeps an exception | signed (ADRs 0076, 0077) |
| **Sign-off**: the result | 9 pages of 231 are refused | signed |
| **Sign-off**: the A4 page | it was never printed | signed |
| **Sign-off**: the decision | with its words covered it is generic | signed |
| **Sign-off**: the opening | the title of the cover says less | signed |
| Six sentences of the garden with a part that no check proves | if one is false, nothing else finds it | confirmed |
| The table of phrases for the real measures | the same | confirmed: they say the true thing |
| Skill `/sistema-progetta`, "Role and bar": "Words made from data are tried at the edges of the data: one, none, the opposite direction, and two values that round alike." It would have caught "0 gained water", "1 points" and "from 36% to 36%" | one more trial in each run that writes words from data | added |

**What this design hands on:**

- To the **type foundations**: the token `type.claim.unclear`, and the space between the words of a claim, from -0.1 em to 0.
- To the **data foundations**: the statistic and the condition as members of a result; the rules of "Where a word may stand"; the rule by which a trend holds, still open there.
- To the **owner**: to print `sheet-garden.pdf`, and see whether its tinted ground leaves a white border at the edge of the paper.

## Independent critique

- Level: full. No subagent ran, and no third crit follows: this run makes the fixes of a second crit that said "ready with fixes". ADRs 0073 to 0077 have been read by no critic. The crit of what is built sees them.
- What to look at first, by the author: covers with three rows of proof, as `real-cover-read.png`; whether a cover without its statistic, as `real-cover-next.png`, is still trusted; whether "18 points" is read as the state of the last day, on `slide-trend.png`; the decision with its words covered.

## Sources

- The first two rounds and their crits; the brief and the route of the composition, 2026-12-23; ADRs 0006, 0012, 0013, 0030 to 0032, 0062, 0063, 0064 to 0075.
- The results of Monad, `monados/benchmarks/results/` on the default branch at `d2426cb`: `source/lib/monados.json` keeps all 77 comparisons. The newer record that tried the words again: the same folder at `e3921b4`, 2026-12-24.
- monados has a least difference for its own history, 5 s for the clock, while the clock differs by 4.83 s. That threshold is for its regressions, and is not used here.
- In other worktrees, read on 2026-12-24 and not merged: `data-language` at `6eb6d71` (its ADRs 0037 on pairs, 0038 on the trend, 0039 on "Not clear"); the second round of the space foundations at `7d2b573`; the type foundations at `8640ecf` and `960c1b6`; `token-outputs` at `a5125ea`. Several works use the same numbers of ADRs: they are given again when the works meet.
- *Personal Brand → Main* in Figma, read again on 2026-12-24 through its MCP server: Brand Foundations, and Color Specification but for its old Brand Book. No difference from the last reading. Its type was not opened (ADR 0029).
- `apca-w3` 0.1.9. Barlow 1.408 and Inter 4.001, both under the SIL Open Font License 1.1.
- Tools: Chromium 159, headless, for every render, check and PDF; Node 22.22.1; Python 3 with fontTools, Pillow and NumPy; Poppler for the tags of the PDF.
- The garden is invented (the user decided), and each piece that shows it says so.

Not verified:

- A reader who did not draw the pieces: every "seen" above is the author's.
- A printed page; a screen reader on the PDF, whose tags alone were read.
- Another browser than Chromium, forced colours, a projector, a program for presentations.
- The pieces in the component of the data foundations, which takes neither a mean nor a condition yet.
- A language longer than English.
