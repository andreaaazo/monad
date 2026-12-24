<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Crit of the data foundations, 2026-12-24

- Skill: /direzione-critica
- Commit: `6b9a3e1`, in the worktree `.claude/worktrees/data-language`.
- The work: `.ai-docs/reports/systems/2026-12-24-data-foundations.md`.
- Parts, in `2026-12-24-design-systems-data-foundations/`: the renders of this crit; `critique.md`, the briefs, the replies and the rebuttal word for word; `source/`, the trials and the faults.

## Verdict

- **Revise.** Four blocking findings stand: a false claim on the sea ice, a run erased when a group has an even number of them, a win shown without the condition that makes it true, and covers that name nobody.
- The marks, the measures and the idea hold on a page. Nineteen more findings are important and seven are minor. Seven fixes were tried here.
- Level: full, a one-way door, the published names of tokens and components. First crit of the work; the second looks only at these findings and at their fixes.

## First look

Written from the renders before any rationale was opened again. The session that made the design held this crit, so the look was not blind. The two critics had an empty context, and they count more.

- What it says: on a page, a big number or "Not clear", then short dark lines at the height of each run, and where the difference holds one black step with a violet node between them. The third drawing of `cases-1440-light` is read in two seconds: 540, a step down, 357. To whom: a technical reader who wants to know whether to believe the number.
- What makes it different: no box, no bar, no legend, and the same shape in a table cell of 116 px, on a phone and on a slide. "Not clear" has the size of a win, and one sees why: a line of 334 far under its group.
- What it does not say: on the two covers, *who* is compared: no system has a name, and the second reads "0% between the waits: 22 ms in both". On a phone the thirty results are a string of square dots, and lines are what the language promised. On the slide "Not clear" two thin lines end in a corner at the axis, and look like a small step. The trend pages are quiet to the point of being mute: nothing in the drawing points at the finding. "One run", "Two waits" and "100%" stand where a result stands, and they are not results.

## Against the references

Critic A set the renders beside the images of `.ai-docs/topics/design/data.md`, "Level references". The lead looked again at three: `data-guardian-g7mmN`, `data-weissgerber-1` and `type-deck-boe`.

| Medium | Level | By what |
| --- | --- | --- |
| A page, comparison | above `data-guardian-g7mmN` (good) | It shows the runs and the reason. It reaches the intent of `data-weissgerber-1` (excellent), dots in place of a bar, and adds a verdict |
| A phone, comparison | at or above `data-guardian-nfyo5-390` (good) | Drawn again for the width, not shrunk |
| A trend | ordinary, below `data-owid-life` and `type-deck-boe` | `type-deck-boe` has its series on one plot, named on their lines, under a title that says the finding. Here nothing in the drawing points at it (finding 5) |
| A table | at `data-ons-table` (good), below `govuk-table` | More proof, in eight columns and two greys |
| A slide | the win at `type-deck-boe` (good), "Not clear" below it | The claim is better; the slide without a result does not say the order of its runs |
| A cover | between `data-bench-polars` and `type-cover-vercel-kernel` | It has its proof and not its subject (finding 4) |
| A sheet | below `type-nature-page` | The method is thinner, and the condition is missing (finding 3) |

## Creative rubric

| Criterion | Judgment, at a place |
| --- | --- |
| Idea | Strong on `cases-1440-light`. Half there on `trend-1440-light`: every run drawn, nothing marked (finding 5) |
| Distinctiveness | High in the comparison, far from the bars of `data-bench-uv`. Low in the trend |
| Specificity | The step with a node at its corner is Monad's with the name covered. The trend fails the swap test |
| Fit | "Not clear" as large as a win is the most Monad thing here |
| Simplicity | No box and no legend. To remove: June and December from the ice, the second "3 runs each" on a slide |
| Coherence | One law of thickness holds every medium. A result speaks in two voices: "+227%" on the slide, "×3.3" on the cover (finding 6) |
| Craft | Good at 1440 and 390 px. Weak at 320 px and at text of 200%, where lines become dots (finding 12) |

## System rubric

| Row | Verdict | Proof |
| --- | --- | --- |
| Fidelity | FAIL | Measures of a page reach a slide (finding 18); the node, the cap and the gutter stand outside the tokens (finding 19) |
| Completeness | FAIL | An even number of runs, a third thing, zeros and negatives have no right state (findings 2, 9 and 10) |
| Generativity | FAIL | The specimen needed no new token, but the 17 states need fields the interface does not list (finding 8) |
| Accessibility | contrast PASS, words for assistive technology FAIL | The 70 recorded pairs, read and not run again. With an even number of runs the hidden table carries the false value (finding 2). Forced colours: PASS on the cases and the table, painted here (finding 23). NOT SEEN: a screen reader, a printed page |
| Behaviour | FAIL on the longest content | Long names with seven digits cross the zero at 354 px (finding 10). Keyboard, pointer and focus: NOT APPLICABLE, a drawing is still |
| Words | FAIL | Findings 1, 3, 4, 6, 7, 15 and 24 |

## Findings

Who found each: L the lead, A and B the critics, with the number of their reply. "Tried" means that the fix was rendered here, in a scratch copy, from `source/`. The images of the design are named without their folder.

### Blocking

1. **The claim on the ice is false.** L, A1. Concept. `trend-1440-light` and `trend-390-light`, second trend: "Arctic sea ice lost as much in March as in September". It is true of two years of 48. From the median of the first ten years to that of the last ten, September lost 2.52 million km² and March 1.44; by the mean, 2.60 and 1.46; by a straight line, 3.48 and 1.80.
   - Fix: the claim is computed from all the values, and its statistic is a field of the trend and a word of the page: "Arctic sea ice shrank most in September", −2.5. Tried, `trend-step-tried-1440.png`.
   - Cost to the character: none; "every run" is the character. Seen by: the page again, and a check that computes the claim.
2. **With an even number of runs, a real run is erased and a value nobody measured stands on its line.** B1, L. Concept. Runs of 10, 20, 30 and 40 are written 10, 25, 30, 40: `edge-data-wide.png`, first drawing. In the design: "186" on the line of 146 in `pairs`, "Ten runs", "Thirty results" and "Three groups" in the `states-*` sheets. The hidden table says the same, and `check.js` skips exactly that run.
   - Fix: each run keeps its value; the median of an even group is a thin level of its own between the two middle runs, with its value there. Not tried.
   - Cost: one small mark, on even groups only. Seen by: states with 2 and 4 runs, and a check that the number of each run is in the drawing.
3. **The slide, the A4 piece and the README image leave out the condition that makes the result true.** B2. Execution. `slide`, `a4-piece`, first result, and `readme-light`: "+227%" to read a large file holds only without AES in the processor. On the other four machines the medians are 833 and 830, 833 and 837, 580 and 579, 204 and 199 MiB/s, and none is clear. The page and the cover say it.
   - Fix: the condition is a required field of a result; the shape returns it in `text`, and in `left` when it has no room. Not tried on these three.
   - Cost: a line of words. Seen by: the three renders, and a check that the words of a piece hold it.
4. **The covers do not say who is compared.** L, A5, B8 (the critics: important). Composition. `cover`: "1291 MiB/s, not 395". `cover-not-clear`: "22 ms in both", with no word on what was awaited. The design says that "the proof names the things". The shape hides it: `left` is empty on a cover though names, unit and direction are missing. It is the first blocking finding of the crit of the composition too.
   - Fix: `left` returns each name the drawing leaves out, and a cover whose words lack one is refused: "monados 1291 MiB/s, disko default 395". Tried, `covers-now-and-tried.png`: both names fit; "simulated" lost its room there, and needs one.
   - Cost: a denser proof. Seen by: a reader who has only the cover at 390 px and names both.

### Important

5. **The trend has half of the idea.** L, A8. Concept. `trend-1440-light`: four panels, twenty lines of grid, no mark on what changed; June and December have the room of the months the title names. At 390 px March and September stand 904 px apart, in a view of 844.
   - Fix: only the claimed series, side by side, and the step of the comparison between two levels. Tried, `trend-step-tried-1440.png` and `-390.png`: both months fit one view. The thin line passes over some values, and is drawn under them.
   - To decide: does a trend take the step? Answer: yes, the step (ADR 0038). Still to design: the rule by which a trend holds. By the 10% of the comparison March does not (−9.0%), though its first and last ten years stand wholly apart; the trial drew its step all the same.
   - Cost: one line more, in the language it already has. Seen by: the trend at 390 × 844, and beside `type-deck-boe`.
6. **One verdict and one result speak in two voices.** L, A9. Concept. `cover-not-clear` says "0%" where the slide says "Not clear": it claims that nothing differs, which the rule never found. The same win is "+227%" on the slide and "×3.3" on the cover, and both claims of the canvases are typed by hand.
   - To decide: what does a cover say of a result that is not clear? At 158 px "Not clear" runs over the proof; at 112 it fits. Answer: "Not clear" at 112 px (ADR 0039). Tried, `covers-now-and-tried.png`; the last letter touches the axis, so the line of the axis starts lower or goes.
   - For the win: "+227%" at 158 px covers the node, tried. So one written rule says when a change is a multiple, on every medium, and the claim is computed.
   - Cost: a smaller claim on one cover. Seen by: slide and cover of one result together.
7. **"One run" and "Two waits" stand as a claim and claim nothing.** L, B12. Concept. `cases-1440-light`, cases 5 and 6. The type language, signed in the worktree `type-foundations-landscape`, gives that size to "a value measured or verified, with its unit, sample and method". "100%" of `specimen-1440-light` is a share of a sample: it stays if its count stands in its proof.
   - To decide: what stands there? Answer: no large text; "One run" is title, proof and drawing, and "Two waits" becomes "15 of 30", a count (ADR 0039).
   - Cost: two quieter views. Seen by: both cases beside a win.
8. **The signed interface cannot make the 17 states.** B4. Concept. The code also reads `parts`, `missing`, `code`, `each`, `one`, `digits`, `rule.least`, `mute`, `pair` and `zero`, and the interface lists none. `rule.apart` is published and ignored: `false` still gives `mixed`. "Two outcomes" are split by hand at 185 ms.
   - Fix: the schema first (principle 3), one form for each kind of result, `least` in it, `apart` honoured or gone, and who splits two outcomes, by which rule. Signed again, since its fields change.
   - Cost: none. Seen by: the 17 states made from the schema alone.
9. **A third thing is never judged.** L, B5. Concept. `states-phone`, "Three groups"; `edge-data-wide.png`, "Three things, the third 80% less": no step and no word. Five are accepted, where the purpose says two or three.
   - Fix: one verdict for each thing against the first, a claim that names its pair, and more than three refused by name.
   - Cost: a line of words under a third group. Seen by: a state where only the third holds.
10. **Edge data draws nonsense on a page.** B6, L. Execution. `edge-data-354.png`, `edge-data-wide.png` and `edge-data-table.png`: negatives leave the plot and cover the next drawing; all zeros give `NaN`; a first median of 0 gives "+Infinity%, worse"; with no direction a row says "better"; one run against three says "one run each"; a table of 3 and 5 runs says "3 runs each"; at 354 px long names with seven digits cross the zero.
    - Fix: validate at the entrance, and refuse by name as a canvas does (principle 11); all zeros on the zero line; from zero, "from 0 to 5"; the count from each row; more height when the words do not fit.
    - Cost: none. Seen by: these cases as states.
11. **The checks do not read what is written.** B3. Execution. Sixteen faults seeded in words, numbers, colours and the height of the thick step: sixteen passed, run again here. "21 seeded, 21 found" is true of the geometry alone.
    - Fix: compare each number, name, unit and direction with the raw data, and the thick step with the levels. The composition has two of these checks.
    - Cost: none. Seen by: the sixteen in the list of faults, all found.
12. **On a page, lines become dots.** L, A7. Execution. A run is 4.2 × 4 px in "Thirty results" of `states-phone`, 3 × 4 in `states-least`, 4 × 4 in `trend-320-light`, and 2.8 × 8 in the trend at 390 px with text of 200%. A canvas refuses under 1.3 times the thickness; a page neither refuses nor reports.
    - Fix: the thickness stops at the lane divided by 1.3, never under 2 px, and the check of the pages reads it. Tried, `thin-runs-now-and-tried.png`: lines again, 2 and 3 px thick. The contrast of a mark of 2 px is still to measure.
    - Cost: thinner runs where they are many. Seen by: those renders.
13. **The value of a median stands beside another run.** L; A18, as a preference. Composition. `slide`, near (848, 380): "1291" at the end of the first run, at its height, and its own line above it. The side changes from group to group.
    - Fix: one place, over its own line, and another only when it is taken. Tried, `value-above-now-and-tried.png`: on both slides and on the cover the value stands at the height of its own line. It is wider than one run, so it still begins over the run before; and it asks a line of room above.
    - Cost: none. Seen by: slide, cover and sheet of one result together.
14. **The short step reads as a run, or as a result.** A6. Execution. `states-phone`, "Not clear, too little": the row reads "212 214 214 10%". Upwards, the cap stands level with the runs, for a real 9.906%.
    - Fix: "needs 10%" beyond the cap, away from the values; when the miss is under 3 px, the real figure too: "9.9%, needs 10%". The step itself is the user's decision (ADR 0036). Not tried.
    - Cost: two words. Seen by: a reader with an empty context on the upward state.
15. **Sorted runs look like growth where no word gives their order.** A10. Composition. `slide-not-clear`, both covers and `readme-light`. The route promised that "the page says the order in words".
    - Fix: "lowest first" in the words of each piece, returned in `left` when it has no room. Cost: two words. Seen by: a reader of the cover who does not say "it rose".
16. **Two drawings hide their zero.** L. Composition. `pairs` and "A closer look": the line that means "no difference" has no word on it, and its words stand 190 px below, where every other drawing has its zero.
    - Fix: "0 ms, no difference" on that line. Tried, `pairs-zero-now-and-tried.png`: it holds wide and on a phone.
    - Cost: none. Seen by: a reader who points at the zero.
17. **A difference of exactly 10% depends on its digits.** L, B11. Execution. 100 to 110 holds and 1.1 to 1.21 does not. Of 1000 falls of exactly 10%, 476 are refused, though the page says "at least 10%". `clear()` in `../monados/benchmarks/history.py` compares the same way.
    - Fix: compare in the decimals of the data, in both places, and test 1.00 and 0.90, 0.30 and 0.27, 100 and 90. Cost: none. Seen by: that test.
18. **A slide and a cover inherit the measures of a page.** B7. Concept. On the slide `--data-step-thickness` is 0.125rem and `--data-plot-height` 14rem, though the design says those media hold three measures. The resolver on `main` joins sets, and never takes a name away.
    - Fix: the measures of a page leave the base for a file that only page media read, before the names are published. Cost: none. Seen by: a test where asking for them on a slide is an error.
19. **Values stand outside the tokens.** B10. Execution. The node of a page (0.875rem, ring of 2 px), the cap, the gutter of a trend (2.75rem), the least lane (0.625rem) and five widths; the script repeats 2.625 and 6/224.
    - Fix: `mark.node` and `mark.ring` of the composition for the media of a page too, with its owner; the gap and the ratio read from the tokens; the rest listed as computed, with a reason. Cost: two names. Seen by: a test that changes `data.group.gap` and finds the labels right.
20. **The page does not stand on the space foundations.** B9. Execution. `cases-1440-light`: 42 px between claim and proof, where that work puts 14, and gaps of 1.5 lines, where it counts ½, 1, 2 and 4. Those foundations are "revise" too, so their values may move.
    - Fix: read the distances of the space from its tokens once they are signed; keep 1.5 lines only with a written reason. Cost: the figure comes nearer its text. Seen by: the page at 1440 px, before and after.
21. **On a wide page the title cuts the claim from its sentence.** L, A13. Composition. `cases-1440-light`: figure at the left, then the title, then a paragraph in lower case that needs the figure; "one run of each / of each, so nothing is claimed".
    - Fix: the title above the figure at every width, or a paragraph that is a whole sentence; no words twice. Not tried. Cost: none. Seen by: the page read down its column.
22. **"Every result on every canvas" was proved without the canvas.** A12. Execution. The three `every-result-*` sheets hold no claim, step or proof. In `every-result-a4`, fourth row, "3744 per second" starts 8 px over the last run of the other group.
    - Fix: each result as a whole piece, and no value over the run of another group. Cost: none. Seen by: the same sheets, whole.
23. **The renders of forced colours do not show them.** A11. Execution. `forced-*`: the inks are the brand's. Painted here by the browser itself, `forced-colours-painted.png`: runs, cuts, step, node and zero stay, all in one ink, and the node becomes a ring. So the state holds on the cases and the table; its proof did not.
    - Fix: keep renders whose inks are the system's, light and dark, the trend too. Cost: none. Seen by: one pixel of each mark.

### Minor

24. **"−100%, better" where two fragments of 86,778 remain.** L, A14, B13. `table-1440-light`. Fix: "over −99.9%" while something is left. The published page of the disks has it too.
25. **A run at zero covers the rule of its row.** A15. `table-1440-light`, y 768. Fix: the zero of a row 3 px above its rule.
26. **The column "3 runs each" does not say which group is which.** A16. `table-1440-light`. Fix: both names in its head.
27. **A name jumps above its line for no reason one sees.** A17. `specimen-1440-light`, "Flux Blue". Fix: measure the name, as the values are measured.
28. **The dates of a trend look like a scale of time.** L. `trend-390-light`: 14, 18, 19, 21, 23, one lane for each result. Fix: the words under it say "one mark a result".
29. **On a phone fifteen results are 3240 px of blocks.** L. `table-390-light`. Critic A finds it right, "nothing dropped". Fix: name and difference on the first line of each block, medians and range on one line; the count of screens before and after.
30. **A rule of `craft.md` could be read against a simple comparison.** B14. To decide: reword it? Answer: yes; done in this run.

### Decisions of the user, not counted

- On an A4 page with two results only the first has the node and the line from the claim, and on a canvas the node stands at the claim (ADRs 0041, 0043 and 0044 of the worktree `level-references`). L, A2 and A4 raised them; the critic withdrew both. The better practice: no node on either result of a page with two, as in a row of the table. `guides` calls a loss "without its node" not done, so it must name this exception.
- Where nothing holds, the thin line still reaches both levels on a canvas (ADR 0041 there). L and A3 read it as a step half drawn.
- Tokens named by the part of the drawing (ADR 0035). Critic B would compute eight of the nine from the text.

## Character

What must survive the fixes: level runs broken by one thin step; the cut that lets them be counted; the zero always drawn; one violet node; "Not clear" as loud as a win, but on a cover (ADR 0039); no box and no legend; one form from a cell of 116 px to a slide.

Right as it is, by both critics: the numbers they checked on the cases, the trends and the table match the data; the verdict agrees with the published rule on all 72 comparisons of the disks; a run a third of the text thick; the cut; 8 px runs on a cover; the table at 320 px, which loses nothing; a canvas that refuses by name.

## Independent critique

- Level: full, because the work publishes names of tokens and components, a one-way door.
- Critic A: `.claude/agents/critic-visivo.md`, the renders. Critic B: `.claude/agents/critic.md`, the system.
- Count A: 18 findings: 13 accepted, 3 rejected, 2 to decide; 3 withdrawn after the rebuttal. Cost: 289,269 tokens, 5 minutes, before the rebuttal.
- Count B: 14 findings: 12 accepted, 0 rejected, 2 to decide; 0 withdrawn. Cost: 296,731 tokens, 5 minutes.
- Both judged "revise".
- The lead's sixteen findings were written before either reply.

### Brief

Word for word in `2026-12-24-design-systems-data-foundations/critique.md`, "Brief, common part", "Brief A" and "Brief B".

### Reply

In the same file, "Reply A" and "Reply B".

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted | computed again from `cases.json`: −1.44 and −2.52, −1.46 and −2.60, −1.80 and −3.48; fix tried | `bar:` "A claim on a series over time…"; the case is this trend |
| A2 | Rejected | ADR 0043 of `level-references`: "the violet node on the first finding only" (the user decided) | `work:` two signed rules meet on one page |
| A3 | Rejected | ADR 0041 there, line 38: "the thin line still reaches both levels" (the user decided) | `work:` as A2 |
| A4 | Rejected | ADRs 0041 and 0044 there: the node "at the claim" (the user decided) | `work:` as A2 |
| A5 | Accepted, with B8 | the words of both covers; `left` is `[]` for three results tried; fix tried | `bar:` "A piece that travels alone…"; the case is `cover` |
| A6 | Accepted | (3872 − 3523) / 3523 = 9.906%; the row on `states-phone` | `work:` the reader of the design was shown the downward case alone |
| A7 | Accepted | `checks/*.json`: 4.19 × 4, 3.03 × 4, 4 × 4, 2.78 × 8, no fault; fix tried | `held:` `.ai-docs/decisions/0036-a-run-is-a-third-of-the-text-and-a-short-step-shows-what-the-rule-asked.md`, "the drawing refuses" |
| A8 | To decide; answered: the step | 3015 − 2111 = 904 px; fix tried | `held:` `.ai-docs/topics/design/data.md`, "Idea": "mark what holds" |
| A9 | To decide; answered: "Not clear" at 112 px | the words of `cover-not-clear`; 158 px tried and over the proof; "+227%" tried and over the node | `held:` the same file: "'Not clear' has its words" |
| A10 | Accepted | the words of the four pieces | `held:` the same file, "The page says the order in words" |
| A11 | Accepted | pixels of `forced-cases`: 41414C and 4A4954; painted by the browser, black on white | `held:` "A kept render has the colours of its source", accepted by the user in the worktree `type-foundations-landscape`, not merged yet |
| A12 | Accepted | crop at 4×: the label at x 1855, the run to 1863 | `held:` "A goal is met only on the renders […] where it was checked", as A11 |
| A13 | Accepted | the words of the six cases | `work:` the words were read with the figure, never down the column |
| A14 | Accepted, with B13 | (2 − 86778) / 86778 | — |
| A15 | Accepted | mark at y 766 to 769, rule at 768 | — |
| A16 | Accepted | the head of the column | — |
| A17 | Accepted | the same 81 px to the zero, two places | — |
| A18 | Accepted, with a finding of the lead that is important | the slide near (848, 380); fix tried | — |
| B1 | Accepted | 10, 20, 30, 40 run again: `0.44444=25 ms`; "186" on `pairs` | `bar:` "A number written on a mark…"; the case is this drawing |
| B2 | Accepted | the last entry of `disks.jsonl`, read again; `grep AES` finds the page titles and the cover alone | `bar:` "A piece that travels alone…"; the case is `slide` |
| B3 | Accepted | run again: 16 seeds, 16 empty lists | `held:` the line on seeded faults, as A11 |
| B4 | Accepted | the fields in `figure.mjs`; `apart: false` gives `mixed` | `held:` `.ai-docs/principles.md`, principle 3 |
| B5 | Accepted | `verdict` reads the first two groups | `work:` the state "Three groups" was drawn and never judged |
| B6 | Accepted | run again: `NaN`, "+Infinity%, worse", "one run each", "3 runs each" | `held:` `.ai-docs/principles.md`, principle 11 |
| B7 | Accepted | `getComputedStyle` on the slide; `merge()` in `resolve.go` | `work:` the sets were read one medium at a time |
| B8 | Accepted, with A5 | as A5 | `bar:` as A5 |
| B9 | Accepted | ADR 0037 of `space-and-shape`; `--gap: 2.625rem` in `page.css` | `held:` "The decisions of the area `design` in the other worktrees", accepted in `level-references`, not merged yet |
| B10 | Accepted | the literals in `data.css` and `figure.mjs` | `held:` `.claude/skills/sistema-progetta/SKILL.md`, "One source" |
| B11 | Accepted | run again: 476 of 1000 | `work:` the test at 10% used 100 and 90 |
| B12 | To decide; answered: no large text | the type ADR 0034 in `type-foundations-landscape`, "Decision" | `held:` as B9 |
| B13 | Accepted, with A14 | as A14 | — |
| B14 | To decide; answered: reworded | the line beside case 1 | — |

The four `held:` lines of other worktrees were not in this one when the design was made, so none asks for more than its merge.

### Proposals

Four, each asked with its words, each with the answer yes, all in `.ai-docs/craft.md`, "Data":

- "A piece that travels alone, as a slide, a cover or an image, names what it compares and the condition that makes the result true."
- "A claim on a series over time is computed from all its values, by a statistic the page names, never from its two ends."
- "A number written on a mark is the value of that mark: a median, a mean or a sum that no mark holds has a mark or a place of its own."
- The line on a share in per cent, "where the levels differ", now reads "where series that start from different levels are compared".

### Rebuttal

A2, A3 and A4 went back to critic A with their counter-evidence, and it withdrew the three. Both messages are in `critique.md`, "Rebuttal". No critic read the trials of this crit, nor ADRs 0038 and 0039.

## Sources

- The design, its renders and its `source/`, at `6b9a3e1`. Every render was built again from it, with the fonts of `origin/main` at their recorded SHA-256: 85 pages with no fault, 21 seeds found, 93 shapes with 4 refused.
- The brief, the route and ADRs 0033 to 0037 of the data language; `.ai-docs/crit.md`, `critique.md`, `craft.md`, `agency.md` and `topics/design/data.md`, at the same commit.
- `../monados/benchmarks/results/disks.jsonl`, last entry, and `../monados/benchmarks/history.py`, at the same commit.
- Other worktrees, on 2026-12-24: the composition, `level-references` at `de1469b`, ADRs 0041 to 0044 and its crit; the type, `type-foundations-landscape` at `8640ecf`; the space, `space-and-shape` at `4a3ec07`; `origin/main` at `d2426cb`.
- The level references, in `~/.local/share/armorer/references/`, saved on 2026-12-23.
- Tools: Chromium through the shot tool of the source, with `--force-high-contrast` for forced colours; ImageMagick; Node.js; Python 3.

Not verified:

- A reader who is not a critic: no study with people for now (the user decided).
- A screen reader, a printed page, and the forced colours of the trend and in dark.
- The fixes of findings 2, 3, 8 to 11, 14, 15 and 17 to 29, which are only described.
- The rule by which a trend holds (finding 5), and the contrast of a run 2 px thick (finding 12).
- The 70 pairs of contrast, read and not computed again.
