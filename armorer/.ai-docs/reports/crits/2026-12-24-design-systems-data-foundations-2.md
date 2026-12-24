<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Crit of the data foundations, second round, 2026-12-24

- Skill: /direzione-critica
- Commit: `8d613fb`, in the worktree `.claude/worktrees/data-language`.
- The work: `.ai-docs/reports/systems/2026-12-24-data-foundations-2.md`, which answers findings 1 to 29 of `.ai-docs/reports/crits/2026-12-24-design-systems-data-foundations.md`.
- Parts, in `2026-12-24-design-systems-data-foundations-2/`: the renders of this crit; `critique.md`, the briefs and the replies word for word; `source/`, the trials and the probes.

## Verdict

- **Ready with fixes.** Two blocking findings were found: a trend that does not hold prints "It holds", and no cover says what was measured. The user chose the fix of both, so they count as important.
- The drawing is better on every medium but the cover, and its character held. What fails is the promise of this round, that every word comes from the data and a false piece is refused: 21 more findings, 15 important and 6 minor, each with its fix. The user asked for all 23.
- Level: full, a one-way door, the contract and the published names. Second and last crit of the work: only the 29 findings and their fixes were judged.

## First look

Written at 05:00, before any rationale was opened in this run. The session that made the design held this crit, so the look was not blind. The two critics had an empty context, and they count more.

- What it says first: "+896 MiB/s", "Not clear", "−34%": a verdict, then flat runs that rise to it by one thin step to a violet node. You count the runs without being told.
- To whom: an engineer who will not take an adjective. On a cover it speaks to somebody who already knows what was measured, since no cover of the sheet of all results says it.
- What it does not say, and should: on a cover, what was measured ("48% less, in MiB"); on a canvas, which run the bold value belongs to; in the guide, the claim itself ("undefined in the speed…").

## Against the references

Critic A set the renders beside the images of `.ai-docs/topics/design/data.md`, "Level references". The lead looked at them again.

| Medium | At the first crit | Now | By what |
| --- | --- | --- | --- |
| A page, comparison | above `data-guardian-g7mmN` (good) | higher | Title, claim and sentence are read in one line of sight, and an even group keeps every run |
| A phone, comparison | at or above `data-guardian-nfyo5-390` (good) | a little higher | The same form, with its order and its condition |
| A trend | ordinary | good, below `type-deck-boe` | The title says the finding and the step points at it. The change in km² is missing (finding 11) |
| A table | at `data-ons-table` (good), below `govuk-table` | the same on a wide page, higher on a phone | One ink in place of two greys. The step of three things holds it back (finding 12) |
| A slide | the win at `type-deck-boe` (good), "Not clear" below it | both at it, when written by hand | Order, reason and condition are there. The generated slides are weaker (finding 13) |
| A cover | between `data-bench-polars` and `type-cover-vercel-kernel` | the same | It gained the names and lost the subject, which `type-cover-vercel-kernel` says first (finding 2) |
| A sheet | below `type-nature-page` | higher, still below | It has a title, "How it was measured" and "How sure it is" |
| A README image | not judged | good in its words | Claim, order and condition are in it. Half of the image is empty (finding 20) |

## Creative rubric

| Criterion | Judgment, at a place |
| --- | --- |
| Idea | Whole now in time too: the step of `trend-1440-light` points at September. It fails where nothing holds, since that trend was never drawn (finding 1) |
| Distinctiveness | High on every medium, the trend included |
| Specificity | The step, the node at its corner and "Not clear" are Monad's with the name covered. A cover is Monad's and could be about anything (finding 2) |
| Fit | "Not clear" keeps the size, the weight and the place of a win on a page and on a slide |
| Simplicity | No box, no legend. Nothing of this round should go |
| Coherence | One result now speaks with one voice on five media: `one-result.png`, "+896 MiB/s". Only the generated sentences of the canvases break it (finding 13) |
| Craft | Good at 1440, 390 and 320 px. A last line of one word is left on four renders (finding 23) |

## System rubric

| Row | Verdict | Proof |
| --- | --- | --- |
| Fidelity | PASS on the drawing, FAIL on the tokens | The shipped `source/` was built again here: the pages, the canvases and the print are byte for byte the shipped ones. Text size, line and three claim sizes are typed outside the tokens (finding 22) |
| Completeness | FAIL | A trend that does not hold has no state (finding 1); accepted inputs give "NaN" or a crash (finding 7) |
| Generativity | PASS | 83 real results of the benchmarks became 76 slides, 77 sheets and 71 covers from the contract alone, run again here. Their words fail apart (findings 2, 13 and 15) |
| Accessibility | contrast PASS, words FAIL | 60 recorded pairs, read and not computed again. System inks in `forced-light` and `forced-dark`. The hidden text is not checked for a wrong unit, a dropped condition or a hidden table (finding 10). NOT SEEN: a screen reader, paper |
| Behaviour | PASS on the longest content | 91 views, one print and six canvases with no fault, run again here. Keyboard, pointer and focus: NOT APPLICABLE, a drawing is still |
| Words | FAIL | Findings 1 to 6, 8, 9 and 11 to 16 |

## Findings

Who found each: L the lead, A and B the critics, with the number of their reply. "First crit" gives the number of the finding it comes from. "Tried" means that the fix was rendered here, in a scratch copy. The images of the design are named without their folder.

### Blocking, with a fix the user chose

1. **A trend that does not hold prints "It holds".** B1. Concept. First crit 1, 5 and 11. The foot of a trend is one fixed sentence, written whenever the trend has a claim, and it never reads the verdict. With the real data of the Wi-Fi: "255 to 250, not clear", and under it "It holds: no result of one passes a result of the other" (`trend-foot-now-and-tried.png`). `expect.py` holds the same fixed sentence, so the check agrees with the fault.
   - Fix: the foot is written from the verdict of each series: "Neither holds: the results of one end mix with those of the other." Where nothing holds it says no step. The state "a trend that does not hold" joins the list. Tried.
   - To decide: how is it put right? Answer: the foot reads the verdict.
   - Cost to the character: none; "Not clear" gets as loud in time as elsewhere. Seen by: that state in every width and theme, and a check that finds the foot swapped.
2. **No cover says what was measured.** L, A2 (important for the critics). Concept. First crit 3, 4 and 22. All 71 covers of `every-cover`: "48% less, in MiB: monados 209, disko 400" could be a file, a boot or a cache, and the same words stand on the covers of three machines. `cover-holds` says "less MiB/s in writing", where its slide says "to write the programs". The contract does not ask for the measure, so nothing refuses them. The lead makes it blocking by parity: the first crit gave that gravity to a cover with no names and to a slide with no condition.
   - Fix: the measure is a word every piece must say, with a short form in the contract as the conditions have; a cover without it is refused by name. Tried, `covers-now-and-tried.png`: "34% less: programs, written, monados 357, disko 540. MiB/s, simulated disk, median of 3 runs".
   - To decide: what must a cover do? Answer: always say the measure (ADR 0044).
   - Cost: the unit moves beside the condition. With short names made here in haste, 54 of 77 results fit, where 71 fit now; a shorter name brings others back. Seen by: a reader who has only the cover at 390 px and says what was measured.

### Important

3. **The refusal accepts false pieces.** B3. Concept. First crit 3, 4, 6 and 11. `needs()` looks for loose pieces of text. Accepted, run again here: the medians swapped ("395 with monados, 1,291 with the disko default" under "896 MiB/s more", `false-slide-accepted.png`); "The runs of one mix" on a result that holds; "monados wins" on a mixed one; "Not only on a processor without AES".
   - To decide: who writes these sentences? Answer: the one reading returns the whole sentence, and a piece only places it (ADR 0044).
   - Cost: less freedom in the words of a slide. Seen by: the false pieces of `canvas/zz.py`, all refused.
4. **The guide teaches a broken claim.** L, A1, B2 (first of critic A). Execution. First crit 6, 11 and 21. `guides.png`, "In a sentence: holds", Done: "undefined in the speed to read a large file". `guides.mjs` reads `R.read(D.up).claim`; the claim is at `verdicts[lead].claim`. No check reads the page of the guides.
   - Fix: read the right field; the build fails on "undefined", "null" or "NaN" in any page. Cost: none. Seen by: `guides.png` with "+896 MiB/s", and a planted fault.
5. **Two things that share a first word pass as named.** B4. Concept. First crit 4. With "monados fast" and "monados saving", the words "monados 15, monados 10" pass.
   - Fix: the short name is a field of its own, unique in a result, matched as whole words. Cost: none. Seen by: a cover of two things that share a first word.
6. **The value on the line of a level can be false.** B5. Concept. First crit 2. Runs of 1 and 2 have their median at 1.5, printed "2"; runs of 10 and 11 against 20 and 21 print 11 and 21 beside "+95%", where a reader finds 91%. `expect.py` rounds by the same rule, so the check agrees.
   - Fix: a level is written with the digits it needs, up to one more than its runs. Cost: a decimal on some even groups. Seen by: states of 1 and 2, and of 1, 2 and 2 by the mean.
7. **Inputs that the contract accepts give nonsense, a crash with no name, or open markup.** B6. Execution. First crit 8 and 10. A second thing that is missing: "NaN ms with two […] It holds."; a rule of `apart: false` alone: "A difference holds when ."; a rule of a least alone: "It holds: ."; a trend with a claim and no rule dies in the code; a name with `<` or a condition with a quotation mark enters the HTML as it is.
   - Fix: a claim requires a rule with a share or a least, and a statistic; `missing` is judged before the kind is read; every word is escaped; the plural is a field. Each case of `zz.mjs` and `zz2.mjs` becomes a unit test. Cost: none. Seen by: those tests.
8. **The README image fails the contract of its own design.** B7. Execution. First crit 3 and 11. `lacks()`, which refuses a piece, is called by its tests alone; on the README it says "the piece leaves out the statistic". The canvases use a second copy of it.
   - Fix: one gate, called by every maker of a piece; "median of 3 runs each" in the image. Cost: one word. Seen by: a README with that word dropped, refused.
9. **The sentences of trends, two outcomes and tables are typed by hand.** B8. Concept. First crit 1, 6 and 8. ADR 0040 says that every word comes from the one reading, and `proof()` has no sentence for those kinds: "the last ten years", "1979 to 2026", "median of 3 moves" are typed in `build.mjs`.
   - Fix: the reading gives them too. A title stays prose, and the doc says that no check reads its sense. Cost: none. Seen by: the sentence of the ice, which changes when the number of years does.
10. **The checks miss 11 of 20 new faults.** B9, run again here. Execution. First crit 5, 11, 20, 21 and 25. Missed: the step of a trend drawn over its values; the names made invisible; the gap from claim to sentence; the gap between sections; the title after the claim; a run back on its rule; the claim of the README changed; the source of the ice changed; for a screen reader, a wrong unit, a dropped condition and a table hidden.
    - Fix: the eleven join the seeds; distances are compared with the tokens of the space, names and tables read in the accessibility tree. Every kept page is checked, the 224 canvases too. Cost: none. Seen by: 0 missed.
11. **The ice never says how much was lost.** A3. Concept. First crit 1. `trend-1440-light` compares months by per cent alone: "−35%", "−9%". The axis is in million km², and neither 2.52 nor 1.44 is on the page. `craft.md` asks for the share "beside the change in that unit, never in its place".
    - Fix: "−35%, 2.52 million km² less in September: 4.77, from 7.29"; the heads "7.29 to 4.77, −2.52 (−35%)" and "15.94 to 14.50, −1.44 (−9%)"; June and December in both forms, or out. Cost: a few figures. Seen by: the subtraction of the two levels, found on the page.
12. **In a table of three things the step leaves from the wrong one.** L, A4. Composition. First crit 9. `table-1440-light`, "Wait for the card after a silence": the line starts beside `saving` and falls to `fast`, but it measures from the NixOS default. The comparison says "Each step is from the NixOS default"; the table never does.
    - Fix: that sentence over the table, from the same words; and the line begins at the first group, under the second, where the row has room. Cost: a line of words. Seen by: a reader asked "from what to what?".
13. **A long unit is lost on the canvases, and the generated sentence is broken.** A5. Execution. First crit 6 and 24. Four slides and four sheets say "86,776", then "less. VM image after random writes: 2 fragments…"; ADR 0041 says that such a unit "opens its sentence". Every generated piece that holds reads "51%", "less. Passphrase asked after…". `pieces.py` never reads `left`.
    - Fix: with finding 3, "86,776", "fragments less in the VM image after random writes: 2 with monados, 86,778 with the disko default". Cost: none. Seen by: `every-slide` read aloud.
14. **A cover does not say that its runs are sorted.** L, A6. Composition. First crit 15. Three rising lines look like growth on the piece most often seen alone. The report left it out with a reason nobody signed.
    - Fix: "0, lowest first" at the zero. Tried, `covers-now-and-tried.png`: it fits on both covers. Where a run stands on the zero there is no room, and only "0" stays.
    - To decide: is it written? Answer: yes, at the zero (ADR 0044). Cost: two words. Seen by: a reader who does not say "it rose".
15. **"Simulated disk, of 3", and "less, in per second".** L, B10. Composition. First crit 4 and 22. Twenty of the 71 covers count three of nothing; ten put a preposition before "per second". The contract itself accepts "of 3".
    - Fix: "of 3 runs" whole, or out whole; a unit that starts with "per" has its own form. Cost: none. Seen by: `every-cover` read aloud.
16. **A miss and its rule are written in two units.** B11. Execution. First crit 14. "It does not hold: 3%, and the rule asks 5 ms"; 4.96 against 5 gives "5 ms, and the rule asks 5 ms".
    - Fix: the miss in the unit of the rule, with the digits that keep the two apart. Cost: none. Seen by: both cases as states.
17. **Four of the pairs before and after do not show what they prove.** L. Execution. First crit 1, 3 and 13. `before-after-cases`, `before-after-slides` and `before-after-trend` hold no pixel of violet, where their sources have 280 and 227: the node came out blue. `before-after-readme` is cut by a grey bar through both drawings.
    - Fix: made again here, `before-after-case.png`, `before-after-slide.png`, `before-after-trend.png` and `before-after-readme.png`; the next report reads one pixel of each surface of what it keeps. Cost: none. Seen by: `violet.py`.

### Minor

18. **On a canvas the bold value often stands over another run, and changes side.** L, A8. Composition. First crit 13. On 76 slides 104 of 152 values stand over runs they do not name, though every value is narrower than its run; on 35 of 71 covers one value is over its line and one under. Fix: over the run of the median first. Tried, `values-now-and-tried.png`: 104 become 26, and the same pieces pass; on `slide-too-little` "monados" and "200" then touch, so a name and a value on one side need a gap. Its file, `shape.py`, belongs to the composition: agreed with that work.
19. **A trend comes apart in a flexible row or a grid.** A7. Execution. First crit 20. `places.png`: its foot, with the unit and the rule, falls a column away. Fix: one `figure`, its foot the `figcaption`.
20. **The README images are empty from row 827 to 1800, and "1,225 to 1,364" breaks in two.** L, A9, B14. Execution. Fix: the image cut to its content; a range keeps one line.
21. **A difference in a table can disagree with its row.** B12. Execution. First crit 6. 10.40 and 35.60 with "+26 ms"; no real row does it today. Fix: one number of digits for a row and its difference.
22. **The list of values outside the tokens is not complete.** B13. Execution. First crit 19. `TEXT`, `LINE` and `NARROWEST` in `figure.mjs`, the floor of 2 px and the ratio of 1.3 in `data.css`, the claim sizes 58, 98 and 138 in `build.mjs`. Fix: text and line read from the type; the others listed with their reason.
23. **Last lines of one word.** L. Execution. "first", "December.", "other.", "card." on `cases-390`, `cases-320`, the trend and `table-390`. `craft.md` refuses them. Fix: `text-wrap: pretty` where the browser has it, and the check of the last line.

### Decisions of the user, not counted

- March has a step at −9% (ADR 0042). The better practice: half a sentence that says why its rule is not the 10% of the comparisons.
- "Not clear" is one row of 112 px on a cover (ADR 0039). Critic A's strongest case for the runner-up is the two rows of 158 px, as loud as a win on the piece that travels furthest.
- The node on the first result alone of an A4 page, which the guide now says; the thin line that reaches both levels where nothing holds; tokens named by part.
- A sign on a page and a word on a canvas ("−34%", "34% less"): ADR 0041 should say it.

## Character

It held, for both critics and for the lead: level runs broken by one thin step, the cut that lets them be counted, the zero always drawn, one violet node, "Not clear" as loud as a win but on a cover, no box, no legend, one form from a cell of 116 px to a slide. The step on the trend makes it stronger. None of the 23 fixes touches the drawing, but for the order at the zero of a cover, the side of a value and the start of a line in a table of three things.

Right as it is, by the critics: the thin level of an even group, "the best new detail"; `cover-unclear`, whose axis no longer touches the "r"; the headings of the A4 sheet; the table on a phone, which loses nothing; every verdict that critic B computed again from the real results; a measure of a page refused on a slide.

## Before and after

By each finding of the first crit. Sixteen are answered in part, thirteen whole, none untouched. The pairs made again here are the four `before-after-*` images.

| # | State | Improved | What still stands, or worsened |
| --- | --- | --- | --- |
| 1 | in part | the ice is true and its statistic is named | the change in km² (11) |
| 2 | in part | each run keeps its value, the level has its own line | a level rounded false (6) |
| 3 | in part | the condition is on the slide, the sheet and the README | a denied condition passes (3); the README has no gate (8) |
| 4 | in part | both names on every cover | the subject went (2); names that share a word (5) |
| 5 | in part | the step on both months, in one view at 390 px | a trend that does not hold (1) |
| 6 | in part | one claim on five media, `one-result.png` | the long unit on canvases (13) |
| 7 | whole | no large text where nothing is claimed | |
| 8 | in part | one contract makes the 32 states | it accepts what it cannot draw (7) |
| 9 | in part | each thing judged, a fourth refused | the step of the table (12) |
| 10 | in part | every case of the first crit drawn or refused | new cases (7) |
| 11 | in part | the 16 faults of the first crit are found | 11 of 20 new ones are not (10); false pieces (3) |
| 12 | whole | lines at 284 px | |
| 13 | in part | every value touches its own level | its side and its run on canvases (18) |
| 14 | in part | "needs 10%" and "+9.9%" | two units (16) |
| 15 | in part | the order on page, slide, sheet and README | not on a cover (14) |
| 16 | whole | "0 ms, no difference" on its line | |
| 17 | whole | exact in this work | `history.py`, of monados, is a note |
| 18 | whole | a page measure on a slide is an error | |
| 19 | in part | `mark.node` and `mark.ring` are tokens | the list is not complete (22) |
| 20 | whole | 16 px of ink from claim to sentence, where there were 44 | no check holds it (10) |
| 21 | whole | the title, then the claim beside its sentence | no check holds it (10) |
| 22 | in part | whole pieces, 71, 77 and 76 | broken words (2, 13, 15) |
| 23 | whole | the inks of the system, light and dark, the trend too | |
| 24 | in part | "−86,776 fragments" in the table | without its unit on canvases (13) |
| 25 | whole | the run stands off its rule | no check holds it (10) |
| 26 | whole | both names over the runs | |
| 27 | whole | "Flux Blue" as the others | |
| 28 | whole | "one mark a result", "one mark a year" | |
| 29 | whole | name and difference on one line | |

## Independent critique

- Level: full, because the work publishes a contract and names, a one-way door.
- Critic A: `.claude/agents/critic-visivo.md`, the renders. Critic B: `.claude/agents/critic.md`, the system.
- Count A: 9 findings: 7 accepted, 0 rejected, 2 to decide; 0 withdrawn. Cost: 123,176 tokens, 6.5 minutes.
- Count B: 14 findings: 12 accepted, 0 rejected, 2 to decide; 0 withdrawn. Cost: 264,524 tokens, 5 minutes.
- Critic A found nothing blocking, and counted 23 of the 29 answered and 6 in part. Critic B judged "revise" for its first finding, and counted 14 in part. The table above says "in part" where either critic does, but for 17 and 20, whose fix is whole in this work, and adds 5 and 24.
- The lead's nine findings were written before either reply. One was left out: the heads in mono at 400 beside bold heads, which belong to the type.

### Brief

Word for word in `2026-12-24-design-systems-data-foundations-2/critique.md`, "Brief A", "Brief B" and "Brief, common part".

### Reply

In the same file, "Reply A" and "Reply B".

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted, with B2 (4) | `guides.png` read; `R.read(D.up).claim` in `guides.mjs` | `bar:` "Every page and image the report keeps…"; the case is `guides.png` |
| A2 | To decide; answered: always the measure (2) | 71 of 71 covers read by a script, none with its measure; one wording three times; fix tried | `bar:` "names what was measured…"; the case is `every-cover` |
| A3 | Accepted (11) | "2.52", "1.44" and "2.5" are not in `trend.html` | `held:` `.ai-docs/craft.md`, "a share in per cent stands beside the change in that unit" |
| A4 | Accepted (12) | no "Each step is from" in `table.html`; the row looked at again | `held:` `.ai-docs/decisions/0040-a-result-is-one-contract-and-every-word-and-mark-comes-from-its-one-reading.md`, "the words say 'Each step is from the first'" |
| A5 | Accepted (13) | "86,776" on 4 slides and 4 sheets, the unit never opens the sentence | `held:` `.ai-docs/decisions/0041-a-difference-is-said-in-per-cent-under-a-hundred-and-in-its-unit-from-there.md`, "opens its sentence" |
| A6 | To decide; answered: at the zero (14) | no cover says it; fix tried, 321 px of 366 | `held:` `.ai-docs/topics/design/data.md`, "The page says the order in words", for the second time: see "Proposals" |
| A7 | Accepted (19) | two siblings with no parent; `places.png` looked at again | — |
| A8 | Accepted (18) | counted again: 93 over, 49 under, 35 covers with one of each; fix tried | — |
| A9 | Accepted, with B14 (20) | last ink at row 827 of 1800 | — |
| B1 | To decide; answered: the foot reads the verdict (1) | `zz3.mjs` run again; fix tried | `held:` `.claude/skills/sistema-progetta/SKILL.md`, "every state of every component rendered" |
| B2 | Accepted, with A1 (4) | as A1 | `bar:` as A1 |
| B3 | To decide; answered: the reading writes them (3) | `zz.py` run again: all accepted | `held:` "The faults seeded in a check of words include sentences made false with every figure right", accepted in the worktree `level-references`, not merged yet |
| B4 | Accepted (5) | `zz2.mjs` run again | `held:` "Words made from data are tried at the edges of the data", as B3 |
| B5 | Accepted (6) | `zz.mjs` run again: 1.5 gives "2", 10.5 gives "11" | `held:` as B4, "two values that round alike" |
| B6 | Accepted (7) | `zz.mjs` and `zz2.mjs` run again, every case | `held:` `.ai-docs/principles.md`, principle 11, for the second time: see "Proposals" |
| B7 | Accepted (8) | `zz4.mjs` run again: "leaves out the statistic" | `bar:` as A1; the case is `readme-light` |
| B8 | Accepted (9) | `zz5.mjs` run again: `proof()` throws for both kinds | `held:` ADR 0040, as A4: "every word and mark comes from its one reading" |
| B9 | Accepted (10) | the 20 seeds run again: 11 missed | `held:` "A check proves a criterion only once a seeded fault made it fail", accepted in `type-foundations-landscape`, not merged yet |
| B10 | Accepted (15) | counted again: 20 covers and 10 | `held:` "in whole pieces with every word on them", accepted in `level-references`, not merged yet |
| B11 | Accepted (16) | `zz.mjs` run again, both cases | `held:` as B5 |
| B12 | Accepted (21) | `zz.mjs` run again | — |
| B13 | Accepted (22) | the literals in the three files | — |
| B14 | Accepted, with A9 (20) | as A9 | — |

Finding 17 is the lead's alone, and important: `bar:` as A1; the case is `before-after-cases`.

### Proposals

Two, each asked with its words, each with the answer yes, done in this run:

- `.ai-docs/craft.md`, "Data", the line on a piece that travels alone gains "what was measured": "A piece that travels alone, as a slide, a cover or an image, names what was measured, what it compares and the condition that makes the result true." It would have caught finding 2.
- `.claude/skills/sistema-progetta/SKILL.md`, "Role and bar": "Every page and image the report keeps goes through the checks of words and of colours, the guidelines, the pairs before and after and the image of a README included; each check prints the files it read, and the report names those it did not." It would have caught findings 4, 8 and 17.

Two lines failed for the second time, so words are not enough and the next rung is a test, inside the fixes the user asked for: the order of the runs is refused by the gate where a piece has room for it (finding 14), and each input of finding 7 is a unit test of the contract. Neither changes a skill.

The four lines of other worktrees named above were not in this one when the design was made, so they ask for no more than their merge.

### Rebuttal

None: no finding was rejected. No critic read the trials of this crit, nor ADR 0044.

## Sources

- The design, its renders and its `source/`, at `8d613fb`, built again whole with the fonts of `origin/main` at their recorded SHA-256: 91 views, one print and six canvases with no fault, 74 seeds found, 16 unit tests passed.
- The first crit, the brief, the route and ADRs 0033 to 0043 of the data language; `.ai-docs/crit.md`, `critique.md`, `craft.md` and `topics/design/data.md`, at the same commit.
- Other worktrees, on 2026-12-24: the composition, `level-references` at `41cba76`, ADRs 0050 to 0055, which the design still cites at `22564d2`; none of them lets a cover leave out what was measured or the order of its runs. The added lines of `sistema-progetta` in `type-foundations-landscape`, `level-references` and `space-and-shape`.
- The level references, in `~/.local/share/armorer/references/`, saved on 2026-12-23.
- Tools: Chromium through the shot tool of the source; ImageMagick; Node.js; Python 3.

Not verified:

- A reader who is not a critic: no study with people for now (the user decided). Every "misread" above is inferred.
- A screen reader, paper, another browser, a README on the clients of GitHub.
- The fixes of findings 3 to 13, 15, 16 and 19 to 23, which are only described; and how many covers fit with names written with care, in place of the lead's.
- The 60 pairs of contrast, read and not computed again; the weight of the heads in mono.
- This contract with the engine of the third round of the composition.
