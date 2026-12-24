<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Crit of the second round of the composition of covers, slides, A4 pages and brand works, 2026-12-24

- Skill: /direzione-critica
- Commit: `90e3d7d`, in the worktree `.claude/worktrees/level-references`.
- The work: `.ai-docs/reports/systems/2026-12-24-composition-of-media-2.md`.
- The first crit: `.ai-docs/reports/crits/2026-12-24-design-systems-composition-of-media.md`, "revise", 25 findings.
- Parts, in `2026-12-24-design-systems-composition-of-media-2/`: the renders of this crit; `critique.md`, the briefs and replies word for word; `source/`, the trials and the faults.
- The openings and the blind sheet are outside the repository, in `~/.local/share/armorer/routes/2026-12-24-crit-composition-of-media-2/`: they hold the owner's artwork and pieces of others.

## Verdict

- **Ready with fixes.** Both critics said "revise" for one blocking finding, the same: a cover of a real result leaves out the condition that makes it true. The user chose its fix, so it counts as important, and the crit of what is built sees it.
- Twelve more findings are important and ten minor. Each has its fix, twelve of them tried here. The composition, the seven measures and the drawing of a result hold.
- Level: full, a one-way door, the published names of the tokens. Second and last crit of the work: it looked only at the findings of the first and at their fixes. Nothing is left to decide.

## First look

Written from the renders before the report was opened again. The session that made the design held this crit, so the look was not blind. The two critics had an empty context, and they count more.

- What it says: a number, a line that leaves it, a violet node, a black length on the axis. On `slide-water` the eye goes from "36% less" along the line and down to the bar with no jump. On the first round it jumped. To whom: a technical reader who asks "against what?". Covers now answer at 390 px: "controller 9.6, timer 5.3".
- What makes it different: still the bar beside the text, and now one line holds number and bar together. The opening is no longer a picture beside a title: the lines go out, and the black is one.
- What it does not say: on `cover-unclear` "0" and "2.1" stand on one row over the zero line, so 2.1 looks as if it stood on zero. On `slide-decision` "met it at 17% of water, not 30%" does not say whose the 30% is. Name and value change places: "Timer / 5.3" over the line, "Controller" under it, on `slide-dry`. The two slides of words are still quiet, and the decision now has a voice.

## Against the references

| Medium | Level | By a visible element |
| --- | --- | --- |
| Cover with a result | excellent in form, good in content | beside `type-cover-vercel-kernel` its two levels read at 18 px in a feed, where those of the kernel are about 6. It falls to good by findings 1 to 4: the condition, the opponent and the limit |
| Opening | good | one lit subject with dark around it, over `type-cover-github` in presence; less than `oxide-home` |
| Slides that prove | excellent | the readable proof of `type-deck-figma` joined to one claim that rises, which neither it nor `type-deck-evans` has. The share is good, by finding 7 |
| Slides of words | ordinary to good | beside `type-deck-appleton` the decision has a claim and no composition: the user's decision (ADR 0069) |
| A4 page | good, near excellent | clearer than `type-resolution-page`; behind `type-nature-page` in how much one page proves. Not seen on paper |
| Brand work | not judged | no finding of the first crit touched it |

## Creative rubric

| Criterion | Judgement | Place |
| --- | --- | --- |
| Idea | strong | the line from "36%" to the thick length can be named and repeated, `cover-result` |
| Distinctiveness | high with data, low on the slides of words | critic A picked our five pieces of nine from the grey sheet, the decision last and only by its siblings |
| Specificity | the pieces with data pass the swap test, the decision does not | `slide-decision`; the cost was signed |
| Fit | the loss at the size of the win is the brand; a claim with no condition breaks it | `real-cover-name` |
| Simplicity | good: one more line, and it earns its place | `slide-water`, before and after |
| Coherence | good; two languages still draw the same pairs in two ways | finding 8 |
| Craft | strong at the size of use; the words are now weaker than the drawing | findings 5, 7, 14 to 16 |

## System rubric

| Row | Verdict | Proof |
| --- | --- | --- |
| Fidelity | PASS on values, FAIL on the form of the data | the seven tokens and the space and run values are those of the foundations; the pairs are not drawn as the data language draws them (finding 8) |
| Completeness | FAIL | one A4 page has no statistic, one no limit; the trend exists for one pair of dates (findings 4, 10, 12) |
| Generativity | FAIL, with a rule that closes it | 24 of 67 covers hold the line with both names; with the rule tried here, all 77 results do (finding 3) |
| Accessibility | PASS on contrast and headings; NOT SEEN on the rest | `pairs.mjs`: 0 under Lc 45; `pdfinfo -struct-text`: H1, then H2 and H3 in order; `audit.sh`: 33 views, the 5 failures the design names. A screen reader and paper were not tried |
| Behaviour | FAIL on the longest content; the rest NOT APPLICABLE | "monados 209, default 400" is 648 px in 614 |
| Words | FAIL | findings 1, 2, 4, 5, 7, 14 to 16, 23 |

## Findings

The numbers are of this report. "Lead" is this session. "Now" is the design as shipped, "tried" what this crit drew over it.

![Covers, now at the left and tried at the right: the condition, the limit, "Not clear" on one row, and names on rows of their own](2026-12-24-design-systems-composition-of-media-2/covers-now-and-tried.png)

### Blocking, its fix chosen

1. **A cover of a real result is false alone.** `real-cover-name`: "47 more ms to find a name: monados 80, default 33. Median of 5, by cable". The result is "Name looked up after 20 s of silence". The same file holds the name looked up right after another: 23 ms against 22, "Not clear". Who: A1 and B1, each alone; the lead missed it. Made by the fix of 14 of the first crit.
   - Asked: say the condition always, or give such a result no cover. Answer: the condition, always (the user decided, ADR 0075).
   - Fix, tried: "monados 80, NixOS 33" and "5 runs, after 20 s idle". The condition is a member of the result, and the build refuses a piece that leaves it out. "Median" and "by cable" go to the page the cover names. Seen when: the cover without its condition is refused.

### Important

2. **"default" names two different things on two covers**: the default of NixOS and that of disko. Place: `real-cover-name` and `real-cover-read`, second line. Who: A2; the rest of finding 1 of the first crit. Fix, tried: the first word of the name in the data, "NixOS 33", "disko 0.4". It is also shorter.
3. **"219 of 231 fit" counts drawings, not pieces.** `trials/every.py` draws the shape and never the words. With both names on one line, as written, 24 of the 67 covers called drawn hold them: "monados 209, default 400" is 648 px and has 614. The sign-off rested on that number. Who: B2. Evidence: `source/names-too-wide.txt`.
   - Fix, tried on all 77 results by their width: with the true name one line holds 60 of 77; where it does not, each name takes its own row, and all 77 fit. The node stays at the foot of the number: without a line of CSS (`align-self: start`) it fell to the third row. That line moves the node of `sheet-garden` by a pixel: round it. Then `every.py` builds whole pieces, and the report gives its new count.
4. **The limit has left the covers.** Before: "1 plot". Now: "Mean, 12 beds, 60 days". It is also missing from `sheet-unclear-last`. The design says "every piece of the garden". Criterion 1 of the brief asks for it. Who: A3, B4. Made by the fixes of 11 and 20. Fix, tried: "Mean, 12 beds, 1 garden", with the days in the first line where it does not say them.
5. **The runs stand from the lowest, and no piece says so.** They now read as time: water that rises bed by bed, a program that gets faster. Place: every drawing of two groups. Who: A4. Evidence: `shape.py`, `sorted(group["runs"])`; the reads were 1225, 1364, 1291. Fix, tried: "Each line is a bed, from the lowest; each value is the mean of the 12." It takes the same two lines.
6. **The controller's name stands at the level of the timer.** Place: `slide-dry`, under 5.3; `sheet-garden`, second finding; the "monados" of 784 on the line of 363 in `every-slide.png`. Who: lead and A5; the rest of finding 3 of the first crit. Fix, tried on the slide: the name obeys the rule of the value, nearer to its own level than to any other, and else stands over the value. On A4 it found no place; there finding 8 takes the names away.
7. **"16% too dry" is no sentence**: something is 16% too dry. Place: `slide-share`, claim and first line. Who: A6. Made by the fixes of 5 and 18. Fix, tried: "16% of days", then "too dry with the controller, and 9% with the timer".

![Words, now at the left and tried at the right: the share, the decision, and the controller's name over its value](2026-12-24-design-systems-composition-of-media-2/words-now-and-tried.png)

8. **The pairs of the garden are drawn as two groups, against the data language.** Its ADR 0037, in the worktree `data-language`, draws pairs as one line for each difference, "sorted groups lose the pairs". Here "Worse in 10 of the 12 pairs" is said and cannot be seen, and the report names no exception. Who: B8.
   - Asked: differences, or two groups with a written exception. Answer: differences (the user decided, ADR 0074).
   - Fix, tried on a slide, a cover and the A4 page: ten lines over the zero and two under it. The thick part is as long as the number, from zero. For "36% less" each line is a pair in percent: their mean is 36.4, the claim 36.5, both said 36%. The claim and its interval must then come from the same statistic. Cost: 304 and 478 stand in the words alone.

![Pairs, now two groups at the left, and tried as differences at the right](2026-12-24-design-systems-composition-of-media-2/pairs-now-and-tried.png)

![The A4 page, now at the left and tried at the right](2026-12-24-design-systems-composition-of-media-2/sheet-now-and-tried.png)

9. **Two signed decisions give "Not clear" two forms on a cover.** ADR 0071 here: two rows at 158 px. ADR 0039 of the data language, committed seven minutes later: one row at 112 px. On two rows the 2.1 also stands beside the 0, both over the zero line. Who: lead.
   - Asked: which one holds. Answer: one row at 112 px (the user decided, ADR 0073).
   - Fix, tried: the drawing is taller, the two groups are seen to mix, the 0 stands apart. The 5 real covers refused for lack of a place are drawn: 224 drawings of 231. Cost: it is quieter than a win.
10. **"Each piece names its statistic" is false, and so is its proof.** `sheet-unclear-first` draws 2.2, 2.1, 5.3 and 9.6 and never says "mean". ADR 0070 says "the check reads the name from the data": no check does. Who: B5. Evidence: `source/faults.txt`, "mean -> median", missed. Fix: the word comes from the data, and a piece without it is refused.
11. **The checks still miss what a sentence means.** Run again: 14 of 16 changes of the words pass, the false cause of the first crit among them, word for word; 13 of 19 faults in the pages, the names of the groups swapped among them; 4 of 4 in the data. The report says 0 missed: true for the faults it lists. Who: B3; the rest of 12 and 13 of the first crit. Fix: names, order, alternatives and visibility are read against the data; the interval is computed from the runs; for each sentence with a cause, the fact in the data that proves it. What no check reads is named, and read by a person.
12. **The trend is placed by hand, for one pair of dates.** `(last - 7) * pitch` puts "13%" 32 px under its line, and `check.mjs` skips its rule there. Three other pairs of dates are refused. Who: B7. Fix: the form of a trend is the one of the data language (its ADR 0038, signed the same day: the step joins two medians of the ends), and its words take the rule of the values.
13. **Increment 2 needs increment 3.** The decision says "4.3 days" and "36% less" from the data and uses the claim, which both come with 3. Who: B6; finding 24 of the first crit, still open. Fix: the decision and the slide of a method go to increment 3; 2 keeps the opening and the brand work.

### Minor

14. `slide-long`, "8 litres a bed each day": 8 × 12 × 60 is 5,760, and the slide says 5,736. The same on A4. Fix, tried: "The timer is set to 8 litres". Who: A7.
15. `sheet-garden`, "from draws of the 12 pairs" says nothing. Fix, tried: "from 10,000 draws", the number from `data.mjs`. Who: A8.
16. `slide-decision`: whose is the 30%, and what is to be done. Fix, tried, same count of lines: "the controller's met it at 17% of water, the timer's at 30%", and "Filling the soil before the heat." Who: lead, A9. The cause itself is true: in the 8 hot days a bed lost more than a full pour in 96 of 96 cases, on each side.
17. `cover-open` and `slide-open` show the garden as a work of Monad: the brief asks "Sample: invented data" on every piece that shows it. Fix: that line over the name, only when the work is invented. Who: A10.
18. On real covers two numbers read as one: "9,964 10,330", "0.0 0". Fix: one figure of air between them, or the second goes under its level; no "0" beside a value of zero. Who: lead, A11.
19. The gap between two groups is chosen by size, against its meaning: on a cover it is `space.within`, "the parts of one thing". On a slide half a line is 28 px against 29.8 of white, so a small change of the line halves the gap. Fix: `space.next` by name, and the cover's 35 px as a stated exception, or agreed with the space language. Who: B9.
20. ADR 0072 said that no finding of the space crit is on slides or covers. Its finding 21 is. Corrected in this run. Who: B10.
21. The report says "`figures.py` counts" 96 of 96, 73 and 30. It counts none of them. They are true: counted again here, with 10 more before the heat. The 113 comes from rounded water; the pieces rest on 115. Fix: the count goes in the source. Who: B11.
22. ADR 0066 still decided "the first finding only". Its line now says the first that holds. Corrected in this run. Who: B12.
23. `real-slide-read`: "No run of one passes the other's" is hard English, and nothing says that more is faster. Fix, tried: "No run of the default is as fast." Who: lead.

### Named and not counted

- The second finding of the A4 page has neither node nor line, though it holds, and now looks like "Not clear": the user's decision (ADRs 0066 and 0067). Better practice: the line on both.
- The bare lower half of the decision (ADR 0069).
- The four covers of "86,776" stay refused: 442 px in 366. The result has its slide.

### The findings of the first crit

| State | Numbers |
| --- | --- |
| Closed | 2, 4, 6, 7 on the slides of words, 8, 9, 10, 15, 17, 18, 19, 21, 22, 23, 25 |
| In part | 1 (here 1, 2, 3), 3 (6, 12), 5 (7), 7 on the openings (17), 11 (10), 12 and 13 (11), 14 (3), 16 (14), 20 (4) |
| Open | 24 (13) |

## Character

What must survive the fixes: the line from the number to its thick length; every run drawn; the loss at the size of the win; "Not clear" as the largest thing of its cover; one violet point. Finding 8 makes the first stronger, since the length starts at zero. Finding 9 costs a part of the fourth, and the user accepted it.

## Before and after

The pairs of images are in the folder of the design: `before-after-covers.png`, `before-after-slides.png`, `before-after-sheet.png`.

| Fix of the second round | Better | Worse | Character |
| --- | --- | --- | --- |
| Both names on the cover | the comparison is read in a feed | the limit left; "default" is vague | held |
| Values on their levels | each number has its line | the names stayed behind; crowded on real covers | held |
| The line from the claim | no jump from number to measure | the two findings of a page are less equal | stronger |
| "16% too dry" | the other thing is named | the grammar | held |
| The decision raised, with a true cause | it is seen first | whose the 30% is | held, still bare |
| New fields of the opening | no edge, the crest is lit | a calmer mesh than the owner's work | a little softer |
| Title of the A4 page, node on the first that holds | the page says what it is | nothing seen | held |
| The statistic | said on most pieces | "from the lowest" was cut for it | held |
| Real results | the form meets real numbers | conditions and opponents were lost | held |

## Independent critique

- Level: full, because the work publishes token names, a one-way door from 1.0.0.
- Critic A: `.claude/agents/critic-visivo.md`, the renders. Critic B: `.claude/agents/critic.md`, the system.
- Count A: 11 findings: 10 accepted, 0 rejected, 1 to decide; 0 withdrawn. Cost: 216,424 tokens, 5 minutes.
- Count B: 12 findings: 10 accepted, 0 rejected, 2 to decide; 0 withdrawn. Cost: 213,666 tokens, 6 minutes.
- Both critics judged "revise", for the same finding.
- Findings 6, 9 in part, 16, 18 and 23 of the lead were written before either reply. That two decisions differ, in finding 9, was met while the evidence of B8 was read.

### Brief

Word for word in `2026-12-24-design-systems-composition-of-media-2/critique.md`, "Brief A" and "Brief B".

### Reply

In the same file, "Reply A" and "Reply B".

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | To decide, with B1; answered: the condition always | `lib/monados.json`, `dns.name`; both rows of `network.jsonl`; fix tried | `bar:` "A piece cut short for a small format keeps every condition its result holds under"; the case is this cover |
| A2 | Accepted | the names of `dns` and `read` in the data; fix tried | `held:` `.ai-docs/reports/briefs/2026-12-23-composition-of-media.md`, criterion 1 |
| A3 | Accepted, with B4 | the covers of the two rounds side by side; fix tried | `held:` as A2 |
| A4 | Accepted | `grep "from the lowest" pieces.json`: 5 lines before, none after; fix tried | `work:` two lines of a label had to hold one more fact |
| A5 | Accepted | name 17 px under the line of 5.3; fix tried on the slide | `work:` the rule of place was written for the values alone |
| A6 | Accepted | the claim read into its proof; fix tried | `work:` the words came from a trial of the first crit |
| A7 | Accepted | the pours sum to 5,736; fix tried | — |
| A8 | Accepted | `data.mjs:98`; fix tried | — |
| A9 | Accepted | the words of the slide; fix tried | — |
| A10 | Accepted | "Mandatories" of the brief; no such line on the two openings | — |
| A11 | Accepted | `every-cover.png` | — |
| B1 | To decide, with A1; answered: the condition always | the same | `bar:` as A1 |
| B2 | Accepted | `real.py` run again: 51 of 77 lines too wide, the same by a count of the lead; the rule tried on all 77 | `bar:` "in whole pieces with every word on them", in the line the user accepted the same day; the case is this count |
| B3 | Accepted | `words.py`, `check2.mjs` and `data.py` run again: the same faults pass | `bar:` "The faults seeded in a check of words include sentences made false with every figure right"; the case is the cause of the first crit |
| B4 | Accepted, with A3. The limit is not asked of the slides of words, which prove nothing | the same | `held:` as A2 |
| B5 | Accepted | cases 2 to 4 of `words.py` | `held:` `.claude/skills/sistema-progetta/SKILL.md`, "Each sentence of a sample is checked on its data" |
| B6 | Accepted | "Plan" of the design; `build.py`, `decision` | `work:` the generator moved and the piece did not |
| B7 | Accepted; the form goes to the data language | `shape.py`, `trend`; three pairs of dates refused again | `work:` a form drawn for one set of data |
| B8 | To decide; answered: differences | ADR 0037 of the data language; tried on three media | `held:` `.claude/skills/sistema-progetta/SKILL.md`, "The decisions of the area `design` in the other worktrees" |
| B9 | Accepted | `cover.tokens.json`; 29.8 of white against 28 | — |
| B10 | Accepted | the space crit, finding 21 | — |
| B11 | Accepted | `figures.py`; counted again: 73, 30, 10 and 115 | — |
| B12 | Accepted | ADR 0066, "Decision" | — |

B8 is the second `held:` on that line, after A2 of the first crit. The next rung would be a test. No test can read a worktree that is not merged; the check comes with the merge, when both languages stand in one register.

### Proposals

Three, all for `.claude/skills/sistema-progetta/SKILL.md`, "Role and bar", each asked with its words, each with the answer yes, each written in this run:

- New: "A piece cut short for a small format keeps every condition its result holds under; it is read alone beside the other results of the same source, and refused when one of them makes it false." For A1 and B1.
- Changed: "A form for data is tried on every real result the project keeps, in whole pieces with every word on them, before its sign-off: those it cannot hold are counted and named, and the rest are looked at on one sheet." For B2.
- New: "The faults seeded in a check of words include sentences made false with every figure right; what no check can read is named, and read by a person before the sign-off." For B3.

### Rebuttal

None: no finding was rejected.

### To decide

| Question | Recommended | Answer |
| --- | --- | --- |
| Finding 1: the condition always said, or no cover for such a result | the condition | the condition |
| Finding 9: "Not clear" on one row at 112 px, or on two at 158 | one row | one row |
| Finding 8: pairs as differences, or as two groups | differences | differences |
| The other twenty findings go to the fixes as recommended, or the important ones only | all | all |

## Sources

- The design, its renders and its `source/`, at `90e3d7d`: 23 pages built again; `sheet-garden` and `cover-unclear` differ from the kept ones by 0 pixels. Run again: `check.mjs`, 34 views, 0 problems, 73 faults, 0 missed; `figures.py`, 188 figures, 0 wrong; `refuse.py`, 15 faults, 0 missed; `pairs.mjs`, the same output; `audit.sh`, 33 views, 5 failures, those the design names; `trials/every.py`.
- The first crit, its faults and its source; the first round, at `690c824`, for the renders before.
- The brief and the route of the composition, 2026-12-23; ADRs 0062, 0063, 0064 to 0072.
- `.ai-docs/crit.md`, `critique.md`, `craft.md`, `agency.md` and `topics/design.md`, at the same commit.
- The data language, in the worktree `data-language` at `6eb6d71`: ADRs 0037 to 0039 and its topic. The space language, in `space-and-shape`: its crit of 2026-12-24.
- The results of monados, `../monados/benchmarks/results/`, at the same commit.
- The level references, in `~/.local/share/armorer/references/`, each saved on 2026-12-23.
- Tools: Chromium through the shot tool of the source, ImageMagick for the sheets, `pdfinfo`, Python 3, Node.js, `apca-w3` 0.1.9.

Not verified:

- A reader who is not a critic: no study with people for now (the user decided).
- The A4 page on paper; a screen reader, forced colours, other browsers.
- The fixes of 10 to 13 and 17 to 19, which are only described.
- The rule of names on two rows was drawn on one real result, and only measured on the other 76.
- The pairs with a result that is not clear, and in dark.
