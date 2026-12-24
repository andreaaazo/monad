<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# System of the data foundations, 2026-12-24

- Skill: `/sistema-progetta`
- Commit: 5b99d01; the plan was tried on `origin/main` at 1dd57ee, and what came after it, 00b136b, changes no code of Armorer
- Answers: findings 1 to 23 of `.ai-docs/reports/crits/2026-12-24-design-systems-data-foundations-2.md`; the design it judged is `.ai-docs/reports/systems/2026-12-24-data-foundations-2.md`, the second round

## Summary

- One reading of a result now writes every sentence, on a page, in a table and on a canvas; a piece only places it, and one gate refuses a piece that leaves out what was measured, a name or a condition.
- The form of route A is the same. What changed is what it says: the foot of a trend reads its verdicts, a cover says what was measured and the order of its runs, and every piece says that its machine was virtual.
- Level: full: the published contract of a result changes. No critic reads it now: it answers the second and last crit, which said "ready with fixes"; the crit of what is built reads it.

Words of this report. A *run* is one execution of a measurement. A *level* is what stands for a group, its median or its mean. A result *holds* when it passes the rule its study states. The *step* is the line between two levels, the *node* the violet mark on what holds. A *canvas* is a page of a fixed size: a slide, a cover, a composed A4 sheet. A *piece* is a drawing with its claim and its words. A *condition* is what must be true for a result to be true. The *reading* is the one program that turns a result into its verdict and its words. A *planted fault* is one put in on purpose, to see that a check finds it.

## Goals

Each finding is met when the render or the check beside it shows it. Files are in `2026-12-24-data-foundations-3/`; `before-after-*` puts the second round at the left and this one at the right. The planted faults are named as in `source/checks/seeds.txt` and `canvas-seeds.txt`.

| # | Finding of the crit | Answer | Seen |
| --- | --- | --- | --- |
| 1 | A trend that does not hold prints "It holds" | the foot is made from the verdict of each series: "Both hold", "Neither holds: the results of one end mix with those of the other" | `trend-1440-light.png`, the last three of `states-phone.png`; fault `trend-foot-says-it-holds` |
| 2 | No cover says what was measured | the measure is a word every cover says, or it is refused by name | `before-after-covers.png`, `every-cover.png`; fault `second-cover-measure` |
| 3 | The refusal accepts false pieces | the reading returns the whole sentence, and a piece that has another one is refused | faults `second-medians-swapped`, `second-winner`, `second-wrong-reason`, `second-condition-denied` |
| 4 | The guide teaches "undefined" | the right field; the build stops on "undefined", "null", "NaN" and "Infinity" in any page | `before-after-guide.png`, `guides.png`; fault `guide-holds-undefined` |
| 5 | Two things that share a first word pass as named | `short`, unique in a result and matched whole | unit test "two short names must differ" |
| 6 | The value on the line of a level can be false | a level has the digits it needs, up to one more than its runs, and is never written under its own lowest run | fault `level-rounded-to-a-run`; three unit tests |
| 7 | Accepted inputs give nonsense, a crash or open markup | refused by name at the entrance; every word is escaped | the unit tests of what is refused; "R&D \<old\>" in `edges-phone.png` |
| 8 | The README image fails its own contract | one gate for every piece, the image too | `readme-light.png`; fault `readme-statistic-dropped` |
| 9 | Sentences of trends, two outcomes and tables typed by hand | the reading writes them; a title stays prose | `trend-1440-light.png`, `before-after-table.png` |
| 10 | The checks miss 11 of 20 faults | the eleven joined the planted ones; names, units and tables are read in the accessibility tree; all 214 real canvases are checked | 0 missed of 118 |
| 11 | The ice never says how much was lost | "−35%", then 2.52 million km² less: 4.77, from 7.29; each month in both forms | `before-after-trend.png`; fault `trend-loss-without-its-unit` |
| 12 | In a table of three the step leaves from the wrong thing | "Each step is from the NixOS default." over the table | `before-after-table.png`; fault `table-step-from-what` |
| 13 | A long unit is lost on the canvases | "86,776", "fragments less…"; the sentence follows its claim | `every-slide.png`, `every-sheet.png` |
| 14 | A cover does not say that its runs are sorted | "0, lowest first" on 54 of 62; on 8 a run stands on the zero, and only "0" has room | `every-cover.png`; fault `second-cover-order` |
| 15 | "Simulated disk, of 3", "less, in per second" | "3 runs" whole, or out whole; a unit that starts with "per" has its own form | `every-cover.png`; fault `second-of-three` |
| 16 | A miss and its rule in two units | the miss in the unit of the rule, with the digits that keep them apart | "Not clear, short of a least in the unit" in `states-phone.png`; fault `miss-rounded-to-the-rule` |
| 17 | Four pairs before and after lost their violet | made at true size; each mark of a render is looked for in what is kept | `source/checks/kept.txt`; `kept-seed.txt`, 260 of 260 pixels found |
| 18 | On a canvas the value often stands over another run | over the run of its median first | `source/checks/values.txt`; the count is in "Comparison" |
| 19 | A trend comes apart in a flexible row or a grid | one figure, its foot inside | `places.png`; fault `places-foot` |
| 20 | README images half empty, a range broken in two | cut to 664 by 872 px; a range keeps one line | `before-after-readme.png` |
| 21 | A difference in a table can disagree with its row | one number of digits for a row and its difference | a unit test; `before-after-table.png` |
| 22 | The list of values outside the tokens is not complete | text, line, measure and claims read from the type; two values listed with their reason, in "Tokens" | the unit tests of the tokens |
| 23 | Last lines of one word | `text-wrap: pretty`, and a check of each last line | fault `last-line-of-one-word` |

Three more faults were found while the round was made. All are put right here:

| Fault | Found by | Answer |
| --- | --- | --- |
| The conditions of the disks were false: "on a desktop with NVMe", where the disks are simulated in a virtual machine | this run, on the doc of the study | "The words of the conditions", below |
| On 2 of 62 covers the two values stood side by side between their two lines, so each read as the value of either: `cover-holds.png` was one | the session that signed, on the render | both values try one side first, a little higher if a run is in the way; none is left; fault `third-values-side-by-side` |
| Over a table with three "better", "1 of 6 differences holds": the two with a yes or a no were left out in silence | the same session | "The 2 with a yes or a no are not counted."; fault `table-answers-counted` |

The other renders, each at its size of use:

| What | Files |
| --- | --- |
| The six cases | `cases-1440-light.png`, `cases-1440-dark.png`, `cases-390-light.png`, `cases-320-light.png`, `cases-text-200.png` |
| Every state, and edge data | `states-least.png`, `states-phone.png`, `states-phone-dark.png`, `states-wide.png`, `edges-least.png` |
| Trend, table, specimen | `trend-1440-dark.png`, `trend-390-light.png`, `trend-320-light.png`, `table-1440-light.png`, `table-1440-dark.png`, `table-1024-light.png`, `table-390-light.png`, `specimen-1440-light.png`, `specimen-1440-dark.png`, `specimen-390-light.png` |
| Every real result on a page | `every-least.png`, `every-phone.png`, `every-wide.png`, `every-table.png` |
| Canvases | `slide-holds.png`, `slide-unclear.png`, `slide-too-little.png`, `sheet-two.png`, `cover-unclear.png`, `before-after-slides.png`, `before-after-sheet.png` |
| Print, README, forced colours | `print.pdf`, `print-1.png` to `print-3.png`, `readme-dark.png`, `forced-light.png`, `forced-dark.png`, `forced-trend-dark.png` |

The question asked before the design was finished:

| Question | Recommended | Answer |
| --- | --- | --- |
| The measures of the disks come from a virtual machine with simulated disks: must a cover say it? | yes, with "VM" | yes, with "VM": decided by the session `manager-sessioni-claude`, to which the user delegated the answer (ADR 0045) |

## Non-goals

- The form of route A, the colours, the measures of the marks: signed, and no finding asks for a change.
- A cover for "86,776": the claim is 433 px wide in 366, and its size belongs to the composition of the media.
- Interaction, a second language, a relation between two measures: outside the brief, or with no product that asks.

## Foundations

### The words of the conditions

The rounds before this one made the conditions from the names of the columns of the study. Its doc, `../monados/docs/benchmarks/disks.md`, says something else: the disks are simulated, in a virtual machine, and "Only the difference has a meaning". The words are now those of the doc, in one table beside the extraction (`source/src/extract.py`, `MACHINE`):

| Name in the study | On a page, a slide, a sheet | On a cover |
| --- | --- | --- |
| Desktop, NVMe | on the simulated NVMe of a desktop, in a virtual machine | desktop, VM |
| Laptop, NVMe | on the simulated NVMe of a laptop, in a virtual machine | laptop, VM |
| SATA SSD | on a simulated SATA SSD, in a virtual machine | SATA, VM |
| HDD as the second disk | on a simulated hard disk, in a virtual machine | hard disk, VM |
| CPU without AES, NVMe | with a simulated NVMe and no AES, in a virtual machine | no AES, VM |

Three titles changed for the same reason, such as "On a simulated NVMe, monados writes the programs slower". The boot, the memory and the cable say "in a virtual machine" too.

- Why "VM" on a cover: it is the piece most often seen with nothing beside it, and "desktop" alone makes a reader think of a real one. It costs six covers: 62 of 77 are whole with it, 68 without. Each of the six still has its slide and its sheet.
- The strongest case against it: not every reader knows "VM", and the six would have been seen by more people than their slides will be. It lost because a cover that is not made misleads nobody.

### The contract

The change to what a product writes (ADR 0046). A result carries the parts of its sentences, and the reading joins them:

```json
"words": {
  "difference": "{word} {unit} to write apps",
  "percent": "{word} to write apps",
  "whole": "{word} to write the programs",
  "words": ["slower", "faster"], "ways": ["slow", "fast"], "verb": "it is"
}
```

| Field | New or changed | Why |
| --- | --- | --- |
| `words` | new; asked for where a result goes on a slide, a sheet or a cover | findings 2, 3, 13, 15 |
| `short`, `said` of a thing | `short` unique in a result, `said` as a sentence names it | findings 3, 5 |
| `each` | both forms, `one` and `many` | no rule makes a plural |
| `basis` | new: "the median of 3 moves, whose runs were not kept" | finding 9 |
| a thing | runs, or `missing` with its reason, or an answer; never two of them | finding 7 |
| `rule` | asks at least one thing; a trend that claims has a phrase, a rule and a statistic | findings 1, 7 |
| `source` of a trend, `said` of a series | new | findings 9, 11 |

From it, on the same result:

| Medium | Claim | Words |
| --- | --- | --- |
| Slide, sheet | 896 MiB/s | faster to read a large file with monados than with disko: 1,291 MiB/s, not 395. No run of disko is as fast. Each line is a run, from the lowest; each value is the median of the 3. With a simulated NVMe and no AES, in a virtual machine. |
| Cover | 34% | less MiB/s to write apps: monados 357, disko 540. Median of 3 runs, desktop, VM |

- On a cover the number of runs and the statistic may give way, never what was measured, a name or a condition: 26 of the 62 say "Median of", 23 the runs alone, 13 neither.
- Against joined sentences: a person writes better ones. It lost because the crit had a slide accepted with its two medians swapped; in a sentence made from the data they cannot be.
- What the reading cannot judge: that a title is true. The 15 titles of the cases were read for this report beside their runs, a cause and a comparison as much as a figure, and each is true of its data. A title takes "faster" or "slower" from the data, so a new run cannot turn it around.

## Colour

No colour and no pair changed. The measure of the second round holds: 60 pairs, in light and dark and in the contexts of brand, evidence and product, none under its target, in `source/contrast/contrast.txt`; the node on the light page is the nearest, at Lc 45.1 against 45, and its ring carries it. Every mark of a kept render has its ink: 52 images, 0 faults; the three of the forced colours are not read by that check, since their inks are those of the system, and were looked at.

## Type

Nothing new: the faces, their licences and their sizes are those of the type. Text, line, measure and the sizes of the claim are now read from its values instead of written again. "Not clear" stays one row of 112 px on a cover (ADR 0039).

## Space, layout, shape and elevation

Every distance of a page is a token of the space, at the values its third round signed (`window.*` included). A trend is one figure with its foot inside, so a row or a grid cannot part them. The least width of a drawing is still 284 px; under it none is designed.

## Tokens

Names, tiers, types and values are those of the second round. What changed is where they are:

- One file for each medium: `medium/sheet.tokens.json` holds the measures of the runs and of the node together, as the composition of the media decided on `origin/main` ("each medium is one file of tokens and the node keeps one name"). After it the pages were byte for byte the same.
- The list of media in `$extensions` stays on the measures that only a page has. On `origin/main` the space has signed the same rule.
- Outside the tokens, each with its reason: 2 px, under which a run is no longer a line on a screen of scale factor 1; the ratio of 1.3 between the lane of a run and its thickness, a run and the third of it that is its cut; the 3 px under a row, which keep a run at zero off its rule. All else is computed from the text, the data or a token.

Tried in a copy of `origin/main` at 1dd57ee, with Go 1.27.5: before the change its tests pass, but for the two of the fonts, which want a git repository. With the files of the data laid in, the generator stops, "Unsupported in data.tokens.json at data.group.gap: $extensions", and then "Unsupported: dimension"; 22 tests fail, among them the two that ask each file to hold its own kind. The official schemas accept the files. So the measures wait for the reader of the type tokens, designed on its own branch, and for the media of the composition.

## Components

For assistive technology each is a table with its name, read in the accessibility tree of Chromium. None takes a focus or a pointer. Purpose, limits and what each refuses are those of the second round; here is what changed.

### Comparison

- 23 states with real data and 17 of edge data, from one list, `source/src/states.json`: eight more than the second round, among them three trends, a median between two runs, a mean that is no run, and names with `<`.
- A level is written with the digits it needs: runs of 1 and 2 have "1.5".
- On a canvas each value stands over the run of its median where there is room. Counted with the true widths of the letters:

| Canvas | Values | Over their run | Beside it | Between two runs, for an even number |
| --- | --- | --- | --- | --- |
| Cover | 124 | 122 | 0 | 2 |
| Slide | 152 | 118 | 32 | 2 |
| Sheet | 304 | 212 | 88 | 4 |

The 32 and the 88 are the cost to weigh: they stand on their own line, over their own group, but not over the one run they name, since a higher run or a name has the place.

### Trend

- The foot joins what each series was found to do with the rule: the words change with the verdict, instead of one fixed sentence. The heads give both forms: "7.29 to 4.77, −2.52 (−35%)".
- Three states joined the list: a trend that holds, one where only one of two series does, and one that does not hold.

### Results table

- The sentence over it is made by the reading: how many differences hold, for the better and for the worse, and that a yes or a no is not counted. With three things it says from which one each step is measured.
- A row and its difference have the same digits.

### What a canvas gets

| Canvas | Whole, of 77 real results of two things | Refused, by name |
| --- | --- | --- |
| Slide | 76 | the clock: its zero has no free place |
| Sheet | 76 | the same |
| Cover | 62 | 4 claims of "86,776"; 11 whose words are wider than their 614 px |

The second round had 71 covers, and none said what was measured. Six more results have one run and are refused before any drawing, since they claim nothing.

## Patterns and guidelines

- `guides.png`: each rule done and not done; its page now goes through the same checks as the others.
- The image of a README is cut to its content and has its statistic and its condition in it, since it travels alone.

## Governance and doors

- Nothing is published: no product reads `data.*`, and the version is 0.x. From 1.0.0: a new optional field or kind is minor; a new required field, a rename or a new meaning is major, with an alias for one major version.
- One-way doors, each signed: the names `data.*`, `mark.node`, `mark.ring`; the fields of `result.schema.json`, those of ADR 0046 included.
- The numbers of ADRs 0033 to 0046 are those of this branch. `origin/main` already uses them for other decisions, so they are given again at the delivery.
- A study that lacks a condition or a word asks through `/sistema-progetta`, with the doc that says how it was measured.

## Pre-mortem

A year later the products copy around it. The three likeliest reasons:

1. **The parts of a sentence are hard to write.** Six for each measure. The refusal says which part is missing, as "Large file, read: words has no verb"; 22 measures of Monad were written this way. It stays a cost.
2. **A condition is false, and nobody sees it.** It happened here, for two rounds and two crits. The doc of the study is now the source, by a line in the skill; no check reads whether it is true: a hope, not a proof.
3. **The covers are refused and someone draws one by hand.** 15 of 77 today. The refusal names the words that are too wide, so a shorter name brings some back; "86,776" waits for the composition.

## Tests

| Test | Level | Runs in | Confirms | Planted fault that makes it fail |
| --- | --- | --- | --- | --- |
| Verdicts, claims, digits, plurals, refusals | unit | the unit tests | ADRs 0040 to 0042, 0046 | each has its wrong input in the test |
| Measures of a medium; a medium spelt wrong; a list forgotten | unit | the unit tests | ADR 0043 | the same |
| Every published result read, drawn on each medium or refused by name | unit | the unit tests | the contract | `third-every-cover`, `third-every-sheet` |
| Each word and number against the raw data | browser | CI | ADR 0044 | `trend-foot-says-it-holds`, `second-medians-swapped`, and the other changed words |
| Marks, lines, places of the values, one node | browser | CI | the components | `step-half`, `third-values-side-by-side`, `second-value-elsewhere` |
| Names, units and tables in the accessibility tree | browser | CI | the components | `ax-value-of-a-run-unheard`, `ax-second-table-unheard` |
| The places a product can put a drawing | browser | CI | space | `places-collapse`, `places-fold`, `places-foot` |
| The printed page: a head on each sheet, every row, the margins | browser | CI | the table | three broken PDFs |
| Pairs of colours, official schemas, generated files byte for byte | unit | the unit tests | colour, format | those the repository has |
| Forced colours | reference image | CI | colour | an image made without them |
| Titles and conditions against the study; a screen reader; paper in grey | by hand | the user | ADR 0045 | none: a person reads |

Run here, in a scratch copy, by `source/all.sh`, in about 40 seconds. What each check said is whole in `source/checks/`, with the files it read:

| Check | Seen | Faults at the end | Planted, and missed |
| --- | --- | --- | --- |
| Unit tests, and those of the canvases | 35 and 4 | 0 | in the tests |
| Pages, 1920 to 320 px, light, dark, text at 200%, a reader's spacing | 115 views of 21 pages | 0 | 82, 0 |
| Places | 1 view | 0 | 3, 0 |
| Canvases: 6 pieces and all 214 real ones | 9 views | 0 | 30, 0 |
| Print | 3 sheets, 15 rows | 0 | 3, 0 |
| Inks of the kept images | 52 images, 3 of them not read | 0 | 1, 0 |

What failed on the way, all fixed: two planted faults that no longer changed anything, once the words of the conditions had; the pair of the trend, made smaller at first, whose inks had mixed; the new check of the two values, which hid a name the file already had and stopped every canvas check, so that the runner said "NOT RUN" thirty times. And the count of values beside their run told while the signatures were asked, 24, came from approximate widths: the true one is 32.

## Plan

Each increment is a pull request, green and reverted alone. `/progetta` decides the language of the reading and its files.

| # | Increment | Files | Tests | Waits for |
| --- | --- | --- | --- | --- |
| 1 | The colour of the step | `tokens/theme/light.tokens.json`, `dark.tokens.json`, `contrast.json` | contrast, schemas | nothing |
| 2 | The measures of the data and of the node | `data.tokens.json`, `mark.tokens.json`, `medium/*.tokens.json`, the resolver, the check of the list of media | ADR 0043's | the reader of the type tokens; the media of the composition |
| 3 | The contract and its reading, with every published result, its words and its conditions | the schema, the reading | verdicts, claims, sentences, refusals | nothing |
| 4 | The comparison | its style, the 40 states as one list | words, marks, places, tree, images | 1, 2, 3 |
| 5 | What a canvas gets | the pieces of the composition | whole sentences, places of the values | 3, the composition |
| 6 | The results table | its style, print | three forms, print, tree | 4 |
| 7 | The trend | its style | the rule, the foot, the step, tree | 4 |
| 8 | The specimen drawn again, in place of the bars of the colour foundations | the showcase | the images | 4 |

That increment 2 stops on the reader of today was tried, as "Tokens" says; what the others touch is inferred from the design.

## To decide and sign-offs

All asked on 2026-12-24, each with its costs and what disappears. The user delegated some of the answers to the session `manager-sessioni-claude`; each row says who decided.

| Question | Recommended | Answer | Decided by |
| --- | --- | --- | --- |
| Must a cover say that the machine was virtual? | yes, "VM" | yes, "VM" (ADR 0045) | the session, on the user's delegation |
| Sign-off: the foundations and the contract | sign | signed (ADR 0046) | the user |
| Sign-off: comparison, with 32 values of 152 on slides and 88 of 304 on sheets beside their run and not over it | sign | signed | the session, on the user's delegation, after the fix of the two values |
| Sign-off: trend | sign | signed | the user |
| Sign-off: results table | sign | signed | the session, on the user's delegation, after the fix of its sentence |
| A line in `/sistema-progetta`: "The condition a piece states is read in the doc that says how it was measured, never made from the name of a column." | add | added, word for word | the user |

For other works, not changed here:

- The composition of the media: its covers of the disks say "3 runs, desktop" with no "VM"; it has no answer for a claim as wide as "86,776"; it takes the sentence and the places of the values from here.
- monados: the statistic, the rule, the conditions and the words of each measure become members of its results; `clear()` in `../monados/benchmarks/history.py` compares floating numbers, so exactly 10% can fail; its published page of the disks says "−100%" with two fragments left.

## Independent critique

Level: full. PENDING: no critic with an empty context saw this round, by the rule that a work has two crits at most. The crit of what is built reads it, and ADRs 0045 and 0046. The session that signed looked at the renders and found two faults, both real, told in "Goals"; it is not a critic of `critique.md`.

## Sources

- The signed work: ADRs 0018, 0029, 0033 to 0044; the crit and the two rounds named above.
- On `origin/main`, read with `git show` on 2026-12-24: the composition of the media, third round (1dd57ee), and the language of space and shape (00b136b), with their ADRs. On a branch not merged: the design of the reader of the type tokens, `designs/2026-12-24-type-token-reader.md`.
- Results of Monad: `../monados/benchmarks/results/`, last entries of December 2026, in `source/src/cases.json` and `every.json`; how they were measured, `../monados/docs/benchmarks/disks.md`.
- Sea ice: Fetterer, F., Knowles, K., Meier, W. N., Savoie, M., Windnagel, A. K. and Stafford, T. (2025), Sea Ice Index, version 4, G02135, National Snow and Ice Data Center, https://doi.org/10.7265/a98x-0f50; monthly files of the northern hemisphere, read on 2026-12-24.
- Design Tokens Format Module and Resolver 2025.10, as the repository pins them. APCA by the Go code of the repository, at the versions of ADR 0006.
- Typefaces: Barlow, Inter, Literata, JetBrains Mono, SIL Open Font License 1.1; not here, their SHA-256 in `source/fonts.sha256`.
- Renders: `source/shots.sh` with `source/jobs/`, by Chromium 159 without a window at scale factor 1, Node 22, Python 3; forced colours by `source/src/forced.mjs`; the printed page turned into images by Poppler. How to make them again: `source/README.md`.

Not verified: a screen reader; paper; a browser other than Chromium 159; the image on every client of GitHub; scale factor 2; a trend that leaves zero; the contrast that a mark of 2 px should have; a cover understood by a person who has not seen the page. The insight of the brief is still assumed.
