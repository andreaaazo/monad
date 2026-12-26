<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the plan of the usage rules, word for word

The verdicts are in the report beside this folder. The critic read the first draft: its numbers and
its lines are of that draft.

## Brief

> You read a plan written by somebody else and try to prove it wrong. You start with no context. Work in the worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/regole-inventario/armorer` (every path below is from there).
>
> Read first: `CLAUDE.md`; then `.ai-docs/principles.md`; `.ai-docs/critique.md` ("The verdicts" and "The report"); `.claude/skills/revisiona/checklist.md`; the register `.ai-docs/decisions/README.md` with the status of each ADR.
>
> The work: the draft `.ai-docs/reports/plans/2026-12-25-usage-rules.md`, with its data in `.ai-docs/reports/plans/2026-12-25-usage-rules/`: `rules.md` (every rule on one line, written by a script), `source/rules.psv` (the data), `source/trial.psv` (each choice of a trial, judged), `source/trial.jsonl` (the log of the trial), `source/count.py` and `source/faults.py`, and three renders. Its sections "To decide", "Independent critique" and "Sources" are still empty: they are written after you.
>
> What was asked, in the words of the request (translated from Italian): 1. every usage rule, one line each, from `.ai-docs/topics/`, `.ai-docs/topics/design/`, `.ai-docs/decisions/`, `README.md` and the code: what it says, its ADR, who decided it, whether it is final, provisional or in revision, whether it is already code and which, whether it is written outside `.ai-docs/` and where, whether it is written in several places and whether they agree. 2. With numbers, "how much of that is really code?": how many rules have a test that fails when they are broken, how many are only a value, how many are only a sentence; count rules, not lines. 3. Who must be able to use them (web page, slide, CV, a program that is no web page, a benchmark of monadOS, an AI agent): two real works for each of the first three, made with only what is outside `.ai-docs/`: where one stops, what is missing. 4. The README of 558 lines: what belongs there and what ended up there for want of another place. 5. The order: which rules can go outside at once because final and proven, which wait for a decision, which serve nobody outside; colour seems the first candidate: check whether that is true. The final structure is NOT chosen by this plan: a later design chooses it, reading this report and one of research. The plan orders the work and says what blocks what. Constraints: only analysis, nothing written outside `.ai-docs/reports/`; the rules of space and shape are in revision: counted, marked, and never proposed first; nothing outside `.ai-docs/` may name it or point to it.
>
> The bar: the principles, the ADRs in force, the checklist, `README.md` as it is, and the skill `.claude/skills/staff-pianifica/SKILL.md` (its role, its phases and its report).
>
> The questions:
> 1. Find what is wrong. Each finding with evidence anyone can rerun.
> 2. Does the plan read `README.md` as it is, no less and no more, and does its order hold?
> 3. Does the inventory hold? Take a sample of at least 30 rules of `source/rules.psv`, across all the areas, chosen by you: for each, open the source (the doc, the ADR, the token, the test, the README line) and say whether what the row claims is true: the rule as decided, who decided, its state, what holds it (does the named test really fail when that rule is broken, or something weaker?), whether it is written outside whole, in part or not at all. Say which you sampled and how many rows were wrong. Then look for rules that the documents hold and the inventory misses, and for rows that are no usage rule or that count one rule twice.
> 4. Does the judgement of the trial hold? Take at least 15 rows of `source/trial.psv`, most of them "wrong", and check each against the signed rule it names.
>
> How: read, grep, and run `python3 .ai-docs/reports/plans/2026-12-25-usage-rules/source/count.py` only in a scratch copy, because it writes `rules.md` (if `python3` fails on `mise.toml` in a copy, use `/usr/bin/python3`). A scratch copy of Armorer goes under `/home/andreaaazo/.claude/jobs/7ea5c1f8/tmp/critic/`. No WebFetch, no long test, nothing written in the working tree, never `git stash`. A Go test runs only as `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice go test ./tokens -run '^TestName$' -timeout 60s`, one at a time. Do not open the prototypes of the revision of space and shape. Do not read other sessions' worktrees.
>
> Reply with a numbered list of findings, most severe first. Each: its gravity (blocking, important, minor, by "Scale of gravity" of the checklist), the claim it breaks with the line of the draft or the row of the data, the evidence with the command or the file and line, how sure you are (verified, reproduced, inferred), and the fix. Then the samples of questions 3 and 4 as two short tables. Then one line: what you could not check. If a part holds, say so in one line. Stay under 1,800 words.

## Reply

> - Given: the draft, its data and renders, the bar, and the repository at `0aa66843`. Not given: any verdict of the author. "To decide", "Independent critique" and "Sources" are empty, so I did not judge them.
> - Tools: Read, Bash, WebSearch (not used), SubagentHandback.
> - `count.py`, rerun in a scratch copy, exits clean. It gives every number I compared, and `rules.md` is byte-identical. The arithmetic holds; the faults are in what the rows claim.
>
> ## Findings
>
> Mutations ran in `/home/andreaaazo/.claude/jobs/7ea5c1f8/tmp/critic/`, one test run at a time. "Data" is `source/rules.psv` or `source/trial.psv`.
>
> **1. Important. The central number, "68 rules of 264 have a test that fails when they are broken" (line 40), is wrong in both directions.**
> - Rows marked `value` that a test does hold. I broke each one and the test failed:
>
> | Row | Test that failed |
> | --- | --- |
> | S4 | `TestDistancesAreCountedInLines` (S1 and S3 are in the same table) |
> | K11 | `TestClaimsHaveTheSizeOfTheirProof` ("a claim that is not clear has 200 px… a win 158") |
> | T17 (one size) | `TestClaimsHaveTheSizeOfTheirProof` |
> | M10 | `TestLessMotionIsTheDoseOfEvidence` |
> | C26 | `TestDescriptionsSayTheLightestWeightOfTheirText`, the same test that makes C12 `data` |
>
> - Rows marked `data` whose named tests pass when the rule is broken:
>   - T21: I set `type.body` to Literata, and both named tests printed `ok`. With every Inter style in `type.tokens.json` changed, `TestTokensAreTheSignedOnes` fails; the row does not name it.
>   - C5: I set the ink of `type.body` to `color.border.structure`, and both named tests printed `ok`.
> - "Space and shape: 1 tested" (line 57) is therefore at least 4.
> - `faults.py` tried 16 rules, so 52 of the 68 were never broken. `count.py` only checks that a test name exists.
> - Sure: reproduced.
> - Fix: search the tests for each `value` row, seed a fault for each `data` row, and recount every table that uses "tested".
>
> **2. Important. "The published results keep medians and no runs" (line 112) is false, and two "wrong" verdicts rest on it.**
> - `../monados/benchmarks/results/disks.jsonl` is tracked and public. On 2026-12-17, for "VM image, read after that", it holds disko `[550.4, 551.6, 546.0]` and monados `[1505.0, 1558.0, 1530.0]`. That is the exact result of the trial slide. The case study's two results are there too, with three runs each.
> - `boot.jsonl` keeps its runs as well. `.ai-docs/topics/design/data.md`, "Real content", says which results keep runs.
> - Rows 73 and 144 say K23, "a result with one value for each thing has no piece". These results have three runs, so K23 does not apply. The real error is that the runs were not found or drawn, which is D1 or D7.
> - Sure: verified.
> - Fix: correct line 112 to "the page shows medians, the runs are in a file it does not link". Rejudge rows 73 and 144, then recount 22, 19 and "13 written nowhere".
>
> **3. Important. Increments 1 to 7 leave out 22 of the 201 ready rules, and nobody is told.**
> - The Plan table adds up to 52 + 51 + 36 + 23 + 14, plus the 3 ready rules inside increment 7: 179 in all.
> - Missing: R (14 ready, 2 to write), G (5, 4 to write) and W (3, 3 to write).
> - Increment 2 moves the reference of the contract but does not count its rules.
> - G4 and G5 (aliases, versions) are "nowhere" outside. Increment 4 deletes the README's only mention of the subject, "how a renamed or retired token is replaced" (line 558), and no increment writes the answer.
> - Sure: verified.
> - Fix: give G and W an increment, and count R in 2.
>
> **4. Important. The comparison that decides the order is tilted against the runner-up.**
> - Line 202 gives "Results and pieces first" 6 ready and tested of 51. That counts areas D and K only.
> - Increment 2 also moves the contract, which has 14 ready and 10 tested. With it the option is 16 of 65, against 24 of 52 for colour.
> - Its "Waits for" cell names conflict 6, which increment 4 closes and which "can ship today".
> - Sure: verified, from the table by area.
> - Fix: put R in the row and argue again. Colour may still win on the cost of a wrong form, but not by this margin.
>
> **5. Important. "Told, and right" (line 84) was never checked.**
> - `count.py` computes it as all `told` rows less the four listed. The text admits that only those four were judged, yet the column says "right" for 72.
> - At least one is wrong. Row 138 has "-48% and -34%" as claims on a composed A4 page. ADR 0111 says the direction is a sign on a page and in a table, "and a word on a canvas": "34%", then "less".
> - `trial-case.png` also carries neither Monad nor the owner's name. K3 asks both on an A4 page, and the case study has no row for it.
> - Sure: verified.
> - Fix: judge the 72, or rename the column "Told, not judged".
>
> **6. Important. The draft misstates the signed rule it uses as its main example.**
> - Line 98 and row 67 say the rule asks "+980 MiB/s". On a slide ADR 0111 asks for no sign.
> - The signed `real-slide-read.png`, which the draft cites beside it, shows "896 MiB/s" followed by "faster to read…".
> - D17 omits this half of the ADR, so the inventory misses a rule that both canvas works broke.
> - Sure: verified.
> - Fix: write "980 MiB/s", then "faster". Add the rule on sign and word.
>
> **7. Important. Two recommendations overturn signed text without saying so.**
> - Conflict 4 recommends "no words fade". ADR 0056 (decided by the user) lists "words over empty ground" among what may fade. Row M6 already records the recommended side, "never fades", as the user's final rule.
> - Conflict 5 recommends that a trend start "from zero". `data.md` holds the opposite as a product principle, from the brief the user signed.
> - Sure: verified for 4; inferred for how binding 5 is.
> - Fix: say "this changes ADR 0056" and "this changes the signed principle" beside each question. Write M6 as decided.
>
> **8. Important. Increment 4 contradicts itself.**
> - Line 169 says it "depends on nothing" and line 212 "it can ship today". Line 178 says it needs answer 3.
> - `data.md`, "Open points", says the change to the first trial "waits for the user".
> - It is marked independent "of all", yet it closes conflict 6, which increment 2 needs.
> - Sure: verified.
> - Fix: "needs answer 3; before 2".
>
> **9. Minor. The README count contradicts its own table.**
> - Line 126 says "98 lines are of a README". Line 120 says 26 of those lines are usage rules that "came for want of a place". By that verdict, 72 belong.
> - Line 124 calls the old plan stale because "spacing, states" are decided. The draft marks space as in revision and the states of a control as conflict 3.
> - Sure: verified.
> - Fix: 72 and 26. Say "decided once, now in revision".
>
> **10. Minor. Rules the documents hold and the inventory misses.**
> - The 16 px floor, at weight 500 or more, for short text of controls (ADR 0031, kept by ADR 0096). T23 states 18 px with no exception.
> - Two groups of runs part by one empty lane (ADR 0072). Row 76 judges by it but names K7, which does not say it.
> - A value stands on its level, covers no run, and is nearest its own level (`composition.md`).
> - A colon parts a name and its value on one row (`data.md`).
> - Up to five runs, every value is written where it has room (`data.md`).
> - A new act ends the motion before it (`motion.md`).
> - Side margins are at least the size of the text (ADR 0031).
> - Sure: verified for the sources, by reading for the absence.
> - Fix: add them, or say what the bar of a rule left out.
>
> **11. Minor. Area S is labelled "in revision", but 4 of its 34 rows are not.**
> - S31, S33 and S34 are final and S32 is provisional. The first three are ready and already whole outside, yet increment 7 makes them wait for the revision.
> - Seven rows in revision sit in other areas: C14, C18, C19, C22, X18, X19, K21.
> - Sure: verified.
> - Fix: move S31, S33 and S34 to increment 1.
>
> ## Sample of the inventory (question 3): 40 rows, 11 wrong
>
> | Rows | Result |
> | --- | --- |
> | C2, C4, C6, C12, C13, C15, C17 | hold |
> | C5 | wrong: named tests pass when broken |
> | C26 | wrong: held by a test, marked `value` |
> | X4, X7, X10, X17 | hold |
> | T13, T28 | hold |
> | T17 | wrong: its size is tested |
> | T21 | wrong: named tests pass when broken |
> | T23 | wrong: leaves out the 16 px floor |
> | T37 | wrong: marked whole outside, but `schema:figures` only defines "proportional" and never says a claim takes it |
> | S12, S21 | hold |
> | S1, S4 | wrong: tested, marked `value` |
> | M8, M9, M25 | hold |
> | M6 | wrong: not the rule as ADR 0056 decided it |
> | M10 | wrong: tested, marked `value` |
> | I2, I7, I11 | hold |
> | D9, D23 | hold |
> | D17 | test holds: I moved the limit to 300% and `TestEveryWordIsTrueOfWhatWasFound` failed. Rule incomplete (finding 6) |
> | R12 | holds |
> | K9, K14 | hold |
> | K11 | wrong: tested, marked `value` |
> | K19 | holds in part: the test checks the sums, not that they are "never written" |
> | G1, G4, W3 | hold |
>
> I found no rule counted twice in this sample. G6 and G7 bind who builds Armorer, not who uses it; the draft already sets both apart.
>
> ## Sample of the trial (question 4): 18 rows
>
> | Rows | Judgement |
> | --- | --- |
> | 13 (D13), 47 (I8), 66 (K7), 70 (K6), 74 and 141 (D7), 78 (K9), 85 (K8), 90 and 109 (K3), 93 (K17), 104 (K14) | hold |
> | 67 (D17) | wrong choice, but the stated right answer is wrong too (finding 6) |
> | 73, 144 (K23) | do not hold: the runs exist (finding 2) |
> | 76 (K7) | the fault is real, the rule named is not the one broken: ADR 0072 |
> | 80 (C4) | the fault is real. The note "no sentence says so" is false: `data.md` says a canvas draws the line of a level in structure. No public text I read says it, so it should not count among the "3 written whole" |
> | 106 (K14) | the note misreads the log: under the claim stands "what it costs", while row 103 puts the reason in the proof column |
>
> ## Runner-up
>
> Results and pieces first. They account for most of the wrong choices, and with the contract they have 16 tested rules, not 6. Colour is mostly outside already, so moving it proves only that text can move. The draft's condition, to try the form on a slide before moving anything, concedes the point. Doing that trial as a small first increment on both kinds of page would remove the weakness.
>
> ## Right as it is
>
> - 32 tests read the README, and the contract schema has 78 descriptions: both recounted.
> - The README's section boundaries and its 558 lines are exact.
> - Colour does lead on readiness: 52 ready and 24 tested with the choice of a view.
> - Conflicts 1, 2, 3, 6 and 7 are real, in the texts they cite.
> - Space and shape is counted, marked and not proposed first. The plan leaves the final structure open.
>
> Could not check: whether the trial agent was given the `.jsonl` files (its log cites only the `.md` pages), the other 224 rows one by one, the unmerged worktrees the plan waits for, and the browser tests, which I read but did not run.
