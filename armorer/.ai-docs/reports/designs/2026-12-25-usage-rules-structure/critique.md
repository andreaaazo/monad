<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Critique of the design of the structure of the usage rules, 2026-12-25

The count and the level are in the report. The line numbers of the reply are those of the draft the critic read.
The paths of the machine are replaced; nothing else is.

### Brief

Find what is wrong. Each finding with evidence anyone can rerun. Does this design do what was asked, no less and no more?

Work in `armorer/`, in the worktree of this work (branch `worktree-usage-rules-structure`; the design is not committed whole yet: read the files on disk).

**The work:** the design `.ai-docs/reports/designs/2026-12-25-usage-rules-structure.md` and its folder of the same name: `draft/` (the README, the pages, the example slide and its render, the generated list), `source/` (the homes of the 271 rules, the seeded faults, the trial tests and generator as `code.diff`, the two trials, the data form as a diff). "To decide" and "Independent critique" are still PENDING in it: that is expected, no finding.

**The request, as given:** in the words of the user, in a file outside the repository (Italian; it is the yardstick). The session that coordinates added: every rule has ONE home, outside `.ai-docs/`; inside remain reasons, rejected options and the pointer; increment 1 tries the form on two different cases, colour and one slide with a result. The design must answer: who reads and from where (a person on GitHub, an agent in another project with the package alone, a program), what each finds first and in how many steps it reaches the rule it needs; which of the four forms of the research wins (A in the data, B one text, C a text for each subject in Git, D a web platform), tried on the two cases, with drafts, and how many wrong choices of the inventory's trial remain; how a test holds rule, value and example together, and which rules stay only words and say so; what happens to README, CHANGELOG, the descriptions of the tokens and AGENTS.md with no two copies; the increments after the first, each under 1000 lines, space and shape last; one-way doors said clearly and deferrable; no public site now. Later it added: do not repeat the trials (the limit of three subagents is the user's); choose the form for one home, the test that holds it, the steps of the reader and the cost to change it; say clearly what the measure proves and what it does not; since the proposed form has two places, say how who writes knows which one, and how a test sees a rule in the wrong place or in both. Nothing is moved and nothing is implemented.

**The bar:** `.ai-docs/principles.md`, whole; `.claude/skills/revisiona/checklist.md`; "An argued choice" of `.ai-docs/README.md`; "Design characteristics" of `README.md`; the ADRs in force of its area, by `.ai-docs/decisions/README.md` (among them 0001, 0002, 0012). The rules themselves, to check the drafts against: `.ai-docs/reports/plans/2026-12-25-usage-rules/rules.md` with its `source/rules.psv`, the plan `.ai-docs/reports/plans/2026-12-25-usage-rules.md`, `.ai-docs/topics/colour.md`, `.ai-docs/topics/design/data.md`, `.ai-docs/topics/design/composition.md`. The research, read only, in another worktree: `.ai-docs/reports/research/2026-12-25-landscape-usage-rules.md`.

**To rerun:** a scratch copy of Armorer that already holds the drafts and the trial tests is `again/armorer`; the two trial folders are `forms/1` (A) and `forms/2` (C). To change something, copy that scratch into a new folder of your own under `critic/`, outside the repository, first. Run Go only like this, from the copy: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice mise exec -- go test -timeout 60s ./docs/`. At most two at once.

**By words:** no `WebFetch`, no long test (never `task check`, `task verify` or the whole suite), no other subagent, nothing written in any working tree, no `git stash`, no change to the other worktree. Never open the Figma file, `../assets/`, nor `.ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives`.

Reply with a numbered list of findings, the most serious first. For each: severity (blocking, important, minor), the claim, the place (`file:line`), the evidence with the command to run or the lines to read, and what would settle it. Say what you checked and found right, in one short list, and what you could not check. If you find nothing serious, say so.

### Reply

- Given: the design on disk, its drafts and sources, the request, the bar, the rules inventory, the research, the scratch copies. Not given: the author's verdict on this review. "To decide" and "Independent critique" are PENDING, as you said, and are not findings.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.
- Paths: `DESIGN` = `.ai-docs/reports/designs/2026-12-25-usage-rules-structure.md`; `D/` = the folder of the same name; `draft/` = `D/draft/`. My trial copy is `critic/a/armorer`, a scratch copy. Nothing was written in a working tree.

**Does it do what was asked, no less and no more?** Nearly.
- The place, the readers, the four forms, the drafts, the increments and the doors are all there. Nothing is moved. I found no real excess.
- It falls short on three points. "One home" is claimed but not true in its own drafts (1). The driver that decides the form is counted unevenly (2). It never says how many rules stay only words (6).
- C may well be the right choice. The argument for it does not yet show that.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The drafts give several rules two or three homes, and every test is green.** `DESIGN:43` claims one home for 267 rules, but its proof, `homes.py`, only checks that each ID appears once in a hand-written list. It never opens a draft. `DESIGN:136` says the repeats in the drafts are "now gone". One home was the coordinator's fixed condition, and is principle 9. | blocking | See "Evidence for 1" below. | reproduced | A reading where each pair says two different rules, or drafts with one text for each |
| 2 | **The driver that decides C over B compares unlike things.** "Five times fewer words" (`DESIGN:110`) sets C after increment 1 against B with every rule written. By the design's own figure of 43 words a rule, the finished C path is about 3,860 words. `DESIGN:117` says B would win "under some 4,000 words". | important | See "Evidence for 2" below. | reproduced (arithmetic on its own script) | A count with both forms at the same stage and by the same rule of reading |
| 3 | **`results.md` tells a cover the opposite of a signed decision.** It speaks "wherever it is read", and the README sends whoever makes a cover to it. It says "Not clear" has "the size, the weight and the place of a win". On a cover it is one row of 112 px, smaller than a win of 158 (the user decided). | important | `draft/docs/results.md:16-17` (title and scope at `:7-9`); `draft/README.md:59`; ADR 0073; ADR 0109; rules K11 and D6 ("but for a cover"); the description of `type.claim.unclear`, "smaller than a win". The same page says runs stand "from the lowest to the highest" with no exception, while D7 adds "in a trend, by date". | verified | A sentence in the draft that excepts the cover |
| 4 | **A slide maker is sent to two texts that disagree on the secondary ink.** `results.md` says every word of a drawing is primary, "and never `color.text.secondary`". `colour.md` says to open the list of the roles to choose one. There, `color.text.secondary` is for "axis titles, table heads, ticks, kickers". `DESIGN:91` says no rule changes and lists no such clash. | important | `draft/docs/results.md`, "Draw it", fourth bullet; `draft/docs/colour.md:10-11` of the file; `draft/tokens/generated/roles.md`, row `color.text.secondary`; rule C26 (final). Both have a signed source: `topics/design/data.md` says "No secondary ink on a drawing". The trial agent of form A met it: `trial-1.jsonl`, S1 n. 20, took the secondary ink "as ticks do". | verified | A scope in either text that parts the two cases |
| 5 | **The measure proves less than `DESIGN:79` says, and its counts cannot be rerun.** (a) No verdicts are kept: the two trial logs hold the agents' choices, not which were judged wrong or by which rule. (b) Form C had a finished example slide to copy and form A had none; this is not disclosed. (c) At least one break of form A is not counted. | important | See "Evidence for 5" below. | (a) and (c) verified; (b) the copying is verified, its weight inferred | A verdict file like the inventory's `source/trial.psv`, one row a choice |
| 6 | **The request asks which rules stay only words. The design gives no list and no number.** "20 of 24 faults" counts faults the author chose, not rules. A reader may take it for about 83% cover. The words-only notice is on the pages. It is missing where 75 rules live, the descriptions, and from `roles.md`. | important | `DESIGN:46,107,153`. `homes.psv` has no column for what holds a rule. The plan already has the classes (127 of 271 are a sentence alone). `head -20 draft/tokens/generated/roles.md` shows no notice. | verified | A column in `homes.psv`, or a count for each page |
| 7 | **The example to copy is mostly unheld, and the design does not say so.** Against A it wins "since only a page can hold an example that is run" (`DESIGN:110-111`). The slide is not run: ten declared lengths are compared, nothing else. | important | In my copy, one at a time, `go test ./docs/` stayed `ok` after each: `500 197px` to `150px`; the claim to "87% slower"; `--value: 298.2` to `398.2`; the step's colour to the violet of the node; the text `36px` to `20px`; `slide.png` replaced by one letter. Swapping `data.run.thickness` for `data.scale.thickness` in the table of `results.md` passes too. `DESIGN:149` lists only "the measures", and none of these is among its named gaps. No task remakes `slide.png` (principle 14). | reproduced | A test that fails on any of these |
| 8 | **Increment 1a is red with the drafts as they are.** `DESIGN:229` says each ships alone. 1a ships `web.md` and the test of the links, but `web.md` links to files of 1b and 1c. | important | I removed the files of 1b and 1c and ran `-run TestPagesLinkToWhatIsThere`: `web.md: stat colour.md`, `../tokens/generated/roles.md` and `results.md`, "no such file". The README index has the same problem. | reproduced | An order, or a 1a text, in which the test passes |
| 9 | **The question that places a rule disagrees with its test and with its own table.** The question sends a rule that "needs a second thing" to a page (`DESIGN:123-124`). The test allows a description to name one other token (`len(named) > 1`). The table puts in descriptions rules that join two things: T13 and T15 (a claim and its proof), C27 (primary ink up to 36 px, display ink over it). | important | `D/source/code.diff`, `TestADescriptionSpeaksOfItsOwnToken`; `D/source/homes.psv`. "The texts already follow it" (`DESIGN:126-127`) counts only dotted names. `mark.tie` joins the claim, the levels and the step in plain words, and is not seen. | verified | A wording of the question that gives the table's answer for T13, T15, C27 and K9 |
| 10 | Two figures are out of line. A program is "1,387" words (`DESIGN:61`); the script prints 1,400. "The 196 rules on more than one thing" (`DESIGN:105,108`) is 271 less 75, so it includes the 4 that stay inside; `DESIGN:107` gives 192. | minor | `python3 -B D/source/words.py`; `python3 -B D/source/homes.py` | reproduced | - |

**Evidence for 1.** Each of these is in the drafts now, with the nine tests passing:
- K9, home `slide.md`: "four times as wide" is in `draft/docs/slide.md` ("The tie"), in the description of `mark.tie` (`tokens/medium/slide.tokens.json:97`), and in `draft/README.md:84`.
- C16 and C17, home the descriptions: "The primary action is ink … Delete is ink too, with an edge in the ink of the error" is also in `draft/docs/colour.md`, "Words, actions and states".
- C4, home the description of `color.border.structure`: also in the table of the brand colours in `colour.md`.
- X4, home `README.md`: "Brand is dark in both themes" is in `draft/docs/web.md:23` and `draft/docs/program.md:28`. A search for "dark in both" in the draft README finds nothing.
- T13, home the descriptions of `type.claim.*`: also `draft/README.md:118`.
- D8, home `results.md`: also the descriptions of `data.step.thickness` and `color.data.step`.

`DESIGN:134` admits that new words escape the test. It does not say that this already happened in the drafts. `DESIGN:165` says that descriptions lose text for `type.label` "alone", so these pairs would ship.
What would settle it: compare each row of `homes.psv` with every draft and description by reading, remove or link the second text, and reword the goal as "one home assigned; verbatim repeats tested; paraphrase read by a person".

**Evidence for 2.**
- `words.py` counts C with today's drafts, but B as "one text with every rule", later increments included.
- `homes.psv` adds 28 rules to `results.md` and 5 to `slide.md` in increment 2: 33 × 43 = 1,419, and 2,443 + 1,419 = 3,862. The ratio falls from 5.3 to about 3.4.
- C's README is counted only up to the index, 642 words, while the draft README is 3,635 (`wc -w`). B is charged for the whole file, though it could have an index and headings too.
- C leaves out `roles.md` (1,309 words), which `colour.md` says to open, and `slide.html`, which `slide.md` says to copy.

What would settle it: recount both at the end of the increments, with the same reading rule, then restate the threshold.

**Evidence for 5.**
- (a) `head -2 D/source/trial-1.jsonl`: the keys are task, n, decision, chosen, source, kind, note. The inventory kept a `verdict` and a `rule` for each choice.
- (b) `trial-2-slide.png` is almost the example with other numbers. It has the same sentence, "Each line is a run, from the lowest; each value is the median of the 3.", and the same tie start at 984 px. `trial-2.jsonl` S1 cites `slide.html` as a source for n. 5, 8, 13, 14, 19, 21 and 22. So "0" on the slide partly measures copying a template of the same case.
- (c) `forms/1/trial/s1.png` sets the words of zero in the secondary ink, against `data.md`. It also sets the two values at regular weight, where `data.md` asks "the level in 600". The table counts one error, the tie.
- What holds: the design is honest that 4 against 3 is noise, that there was one run for each form, and that the author judged. "It proves that taking the rules outside works" should be "it suggests", for the same reasons.
- No new trial is needed: write the verdicts for the choices already logged, and add the example to "what it does not say".

- **Runner-up: the strongest case for B.** One text, with an index and a section for each thing made, reaches the same section in the same number of steps. It cannot send a reader to two pages that disagree (3, 4), and has no links to break between increments (8). The research found that three of the four small systems keep one text. It also says that the gain of reading on demand is one vendor's test at 2.5 MB, and "not known" for a few hundred rules. B can be cut at its headings later, as the design itself says. C's real advantage is smaller pull requests and a page for each subject, and the design does not argue that.

**Right as it is** (tried, and could not break):
- The nine trial tests pass, and the drafts in the scratch copy equal those on disk.
- The 24 seeded faults give exactly 20 caught and 4 not, as stated.
- `homes.py` gives 271 rules, 267 outside and 4 inside.
- `slide.html` renders to a `slide.png` identical byte for byte.
- The example's six runs, unit and date match the last line of `monados/benchmarks/results/network.jsonl`. "In a virtual machine" matches its page.
- The slide has the claim at the corner, level runs, one empty lane, the tie, the drawn zero, and the source, date and name.
- The "Today" column (9, 2, 1) matches the inventory's trial.
- The Atlassian figures (30%, 80%, the file using the most tokens) match the research, with its caveat.
- No draft I read names `.ai-docs/`. No public site is proposed, space and shape come last, and the public address is named as one-way and not opened.

**Not checked:**
- The size of the package zip (173 to 3.3 MB) and the effect of a second `go.mod`.
- The "15 tests of `tokens/` and 2 of `cmd/generate`" that would fail: you limited Go to `./docs/`.
- The line counts of increments 2 to 7, which are estimates, and whether the 880 of 1a includes its ADR and the `.ai-docs/` changes.
- The Figma source, by your instruction.
- Each of the 271 homes one by one: finding 1 lists what I met, not a full count.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: the drafts corrected, the goal reworded, a reading rule by rule added to each increment | each pair read and found: `mark.tie`, the primary action and Delete, Flux Blue, Brand that is dark, the step. My reading of the 90 rules found two more pairs, the ring of focus and the line of a level, and two rules missing, C14 and C38. The pair on type waits for increment 3 | `work:` a list of homes was taken for a proof of what the texts say |
| 2 | Accepted: both forms counted at the end of the increments, by one rule of reading | `source/words.py` now prints 3,958 against 9,815, 2.5 times and not 5. The case for B is stronger in the report | `held:` `.ai-docs/README.md`, "An argued choice": each cell with its evidence |
| 3 | Accepted: `results.md` excepts the cover, and says the order of a trend | rules D6 and D7 of the inventory, which I had shortened | `work:` two scopes were lost while a rule was made shorter |
| 4 | Accepted: `results.md` gives the reason, the weight. The words of a drawing are at 400, and the secondary ink asks for 500 | `topics/design/data.md:85` and the description of `color.text.secondary` agree once the weight is said. "Axis titles" and "ticks" stay an open point, for increment 2 | `work:` a rule was copied without its reason |
| 5 | Accepted: a verdict for each row, the example disclosed, four breaks of A added | `source/judged.psv`; `s1.html` of A, lines 22 and 23: weight 400, the unit in the secondary ink. "Proves" became "suggests strongly" | `held:` `.ai-docs/principles.md`, 15: each claim with its source |
| 6 | Accepted: counted, and the notice added to the README and to `roles.md` | `source/homes.py`: 31 of 90 and 127 of 271 are only words; 22 are checked on the work of who uses Armorer | `work:` the request asked it, and the report answered with the faults alone |
| 7 | Accepted: a test ties the slide to its result, its colours and its sizes | six faults of the critic seeded: four now fail; "slower" for "faster" and a value on the wrong row do not, and are named. The render is for 1c | `held:` the skill: name the test that fails for each value the design writes |
| 8 | Accepted: colour goes first, then the web page | 1a and 1b built alone: the tests of names, links and homes pass on each | `held:` the skill: each increment is green alone |
| 9 | Accepted: the question reworded | it now gives the answer of the table for C27, T13 and T15, a description, and for K9, a page | `work:` the question was not tried on the rules it sorts |
| 10 | Accepted: the numbers corrected | `source/words.py` and `source/homes.py`, run again after the last change | |

### Rebuttal

None: no finding was rejected.
