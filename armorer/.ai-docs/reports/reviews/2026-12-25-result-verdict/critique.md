<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the verdict of a result, 2026-12-25: the critics' briefs and replies

A part of `.ai-docs/reports/reviews/2026-12-25-result-verdict.md`, word for word, with the home folder
written `~`. A and B read the pieces as they were, `cf4064e0` and `ca653a18`; C read the fixes of
their findings, `92b54809` and `3c363e38`. The commits were amended after them: the fixes are inside.

## Brief A

`````text
You are critic A of a code change of the project Armorer, the design system in the folder `armorer/` of the repository. Work from the git worktree `~/Dev/monad/.claude/worktrees/result-contract`, branch `feat/add-the-verdict-of-a-trend`. Doc paths below are relative to `armorer/`.

The question: "Find what is wrong. Each finding with evidence anyone can rerun."

THE WORK: two commits, to become two pull requests, one after the other. `cf4064e0`, "judge the difference of a result", over `a364c37f`: from a measured result it gives the level of each thing, a verdict for each thing after the first (holds, mixed, too little, one run, missing), the one that leads, how each difference is written, and with how many decimals. `ca653a18`, "judge what a trend claims", over it: the same between the two ends of each series that a trend claims, and the refusal of a claim that the first series changes most where another changes as much. Read them with `git show cf4064e0 -- armorer/internal armorer/.ai-docs/code armorer/.ai-docs/decisions armorer/.ai-docs/overview.md armorer/CLAUDE.md` and `git show ca653a18 -- armorer/internal armorer/results armorer/README.md armorer/.ai-docs/code armorer/.ai-docs/decisions armorer/.ai-docs/topics`. The reader before them (`contract.go`, `read.go`, `words.go`, `trend.go`, `refusal.go`) and the schema are reviewed already: they are the base, not the work to judge.

WHAT WAS AGREED: increment 5 of the section "Plan" of `.ai-docs/reports/designs/2026-12-24-result-contract-2.md` (its Goals, Non-goals, Choice 4 and "What differs from the signed reading" say why), and piece 5b, whose agreement is the row "5b, the verdict of a trend" of `.ai-docs/code/results.md` as it stood at `cf4064e0`. The reading that the user signed is `.ai-docs/reports/systems/2026-12-24-data-foundations-3/source/src/result.mjs`, with its data `cases.json`. Does the change do what was agreed, no less and no more? The design and its choices are decided: attack them only with new evidence. What each later piece must take is in `.ai-docs/code/results.md`, "The lines of each piece".

READ FIRST: `CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/README.md`, `.ai-docs/critique.md`, `.claude/skills/revisiona/checklist.md`, "Design characteristics" of `README.md`.

YOUR BAR: `.ai-docs/principles.md`; the "Scale of gravity" of the checklist, whose words you use for each gravity; the ADRs in force of the paths touched (register `.ai-docs/decisions/README.md`; among them 0011, 0023, 0103, 0108, 0110, 0111, 0112, 0114, 0116, 0118, 0119); and these sections of the checklist, the first half by its table "The two halves": "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update", "Design system". Another critic has the other half (services, security, dependencies, tests, what is seen): do not spend time there.

THE FIDELITY OF THE DOCS TOO: read the doc of each path first (`.ai-docs/code/internal/result.md`, `.ai-docs/code/results.md`, `.ai-docs/overview.md`, `.ai-docs/topics/design/data.md`, `README.md` "A result as data", the descriptions of the schema, the doc comments of the exported names), write what each says the change does, then find where the code does otherwise, and which doc of the project the change made false and left alone.

What this code decides is what a chart, a table, a slide and a cover will claim to people who cannot check it. So look for a false or a misleading statement: a difference said to hold that a reader who subtracts the two levels as written does not find; a miss written as large as what the rule asks; a level with too few or too many decimals; a verdict in the wrong order of importance; a trend whose title and node speak of two series; two honest results that are said in different ways with no reason; an honest result that is refused, or refused with advice that does not work when it is followed. Judge at least three published results of `../monados/benchmarks/results/*.jsonl` and the signed cases by hand, and compare what you get with the code. Then think as the author of the next pieces (sentence, image, canvases, drawing of a trend): what does the exported interface (`Judge`, `Reading`, `Group`, `Verdict`, `Why`, `Lead`) not tell them, or let them get wrong in silence?

The reports `.ai-docs/reports/reviews/2026-12-25-implementation-result-verdict.md` and `.ai-docs/reports/reviews/2026-12-25-implementation-result-trend-verdict.md`, with their folders, are the author's own account. Open them only after your own findings are written, to check whether what they claim is true; say in your reply that you did so and when.

RULES. Change nothing in the worktree: no write, no commit, no checkout, no stash there. For trials make your own copy, by `git archive ca653a18 armorer | tar -x -C <dir>`, under `~/.claude/jobs/4c8f8c6a/tmp/p9/a` (it exists, empty). The machine is shared and has stopped twice for memory: one command at a time, nothing in parallel, and EVERY trial, loop or test starts with a cap, word for word: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice -n 15 <command>`; exit 137 or 124 means the input broke it, not to try again. Only the quick unit tests of `./internal/result` and `./results`, from `armorer/` of the copy: `GOMAXPROCS=3 GOCACHE=~/.claude/jobs/4c8f8c6a/tmp/gocache <the cap> ~/.local/share/mise/installs/go/1.27.5/bin/go test -count=1 -p 2 -timeout 60s ./internal/result ./results`; never a long or a fuzz test. Node for the signed reading: `~/.local/share/mise/installs/node/26.15.1/bin/node`. In a copy use `/usr/bin/python3 -B -I`, since the python of mise refuses to start there. No `WebFetch`, no agent of your own. Never read `../assets/`. Never open `apca-w3` or anything of `Myndex/SAPC-APCA`. A file key of Figma that you meet is never repeated in your reply.

REPLY with: the findings, the most serious first, each with its number, `file:line`, what breaks in practice and for whom, the command or the source that shows it, the fix you would make with the lines it costs (a piece has a limit of 1,000 lines to read: the first stands at 958, the second at 163), its gravity by the "Scale of gravity", how sure you are (verified, reproduced, inferred), and what would refute it; then what is right as it is, in a few lines; then what you did not check. No finding for its own sake.
`````

## Reply A

`````text
- Given: two commits (`cf4064e0`, `ca653a18`), the bar, the agreement, the signed reading. Not given: any verdict of the author. I wrote my findings first. I then opened the two `2026-12-25-implementation-result-*verdict` reports and their `critique.md`, not their `faults.py`/`faults.txt`; what that added is at the end.
- Tools: Read, Bash, WebSearch, SubagentHandback. I used Bash only.
- All paths are under `~/Dev/monad/.claude/worktrees/result-contract/armorer/`. `git status` of the worktree was clean at the end.
- **To rerun:** my copy is `~/.claude/jobs/4c8f8c6a/tmp/p9/a`.
  - `armorer/internal/result/zz_test.go` prints digits, lead, levels and verdicts for each line of the file named in `ZZ`.
  - Inputs: `in.tsv`, `in2.tsv`, `in3.tsv`, `cases.tsv` (148 signed cases), `pub.tsv` (881 published results).
  - Run: `ZZ=<file> GOMAXPROCS=3 GOCACHE=…/tmp/gocache <cap> go test -count=1 -p 2 -timeout 60s -run TestZZ -v ./internal/result`.
  - Signed reading: `<cap> node sig/run.mjs <file>`.

No blocking finding. Four important, five minor.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **A trend that claims nothing gets 0 decimals, whatever its values.** | important | `digits.go:143-153` | reproduced | a doc or ADR that wants whole numbers there |
| 2 | **A difference that holds, said in its unit, can be written almost twice as large as it is, or under what the rule asks.** | important | `digits.go:51`, `digits.go:55-69` | reproduced | a decision that accepts this for points |
| 3 | **With `digits` typed, a level that is not zero is written "0", and nothing refuses it.** | important | `digits.go:73-93` | reproduced | a text telling the author that a typed `digits` may turn a value into 0 |
| 4 | **`README.md` and the schema never say that `digits` can be refused, or asked for.** | important | `results/result.schema.json:376`; `grep -ci digits README.md` gives 0 | verified | a line in either |
| 5 | A share that holds can be written under what the rule asks. | minor | `digits.go:44-49` | reproduced | a rule that allows whole percents only |
| 6 | Half of the advice for a false `most` often cannot be followed. | minor | `ends.go:53-57` | reproduced | an order of those two series that passes |
| 7 | The refusal of digits says "the difference that holds" of things that do not hold. | minor | `judge.go:17` | reproduced | none |
| 8 | The exported interface leaves out two things that a later piece can get wrong in silence. | minor | `judge.go:40-60`, `judge.go:191` | verified | a doc comment that says them |
| 9 | Broken comments and over-long lines. | minor | `ends.go:34-36` and others | verified | none |

**1. Trend with no claims**
- `groups()` gives none, so `levels` is empty. `digitsOf` finds no least level and returns 0.
- Input `4.31,4.62,3.9,5.17` with no claims: Go gives `digits=0`, the signed reading gives `digits=2` and prints `4.31`. The signed one falls back to the runs: `levels.length ? … : runs.map(exact)`.
- **Who it hurts:** the author of the drawing of a trend. The signed sentence for this case prints "lowest to highest". From this `Reading` it would say "4 to 5", and "0 to 1" for `0.31,0.62,0.39,0.17`. The range is wrong and no error is raised.
- **Why no test sees it:** the row "the signed ice, with no claims" asks only for empty lists. The doc does not say it either.
- **Fix:** in `setDigits`, `if len(levels) == 0 || Kind == Outcomes`. One line, plus a check of the digits in that row. It belongs to `ca653a18`.

**2. A held difference in its unit**
- `figure()` returns `shown()`, and `finds()` compares `shown()` with itself. So for a claim in the unit the check can fail only when the gap is zero.
- All of these say `holds`:

| Runs, unit % | Rule | Written | True |
| --- | --- | --- | --- |
| 49.4 to 50.5 | least 1 | levels 49 and 51, "+2 points" | 1.1 |
| 40.4 to 45.6 | least 5 | "+6 points" | 5.2 |
| 12.5 to 17 | least 4.5 | levels 13 and 17, "+4 points" | 4.5 |

- In ms, 100.5 to 1096 with a least of 995.5 gives "+995 ms".
- **What breaks:** the signed sentence for the third row would read "4 points… It holds: the difference is 4.5 points or more". The page contradicts itself.
- ADR 0111 asks that who subtracts finds the claim, and they do. But ADR 0110, driver 1, says a claim is never stronger than its runs. A miss is already protected from this; a hold is not. One more decimal satisfies both ADRs.
- The signed reading has the same fault, so this is not a regression. New evidence: no signed or published answer depends on it.
- **Fix, tried:** in `finds()`, for a `Holds` that is no share, return false when `gap < needs`, or when the unit is % and `gap` differs from the rounded `change`. About 5 lines. The three rows become +1.1, +5.2 and +4.5 points.
- I limited it to those two conditions on purpose. Asking it of every unit would change signed answers such as "+244 Mbit/s" (113 to 357, truly 244.9).

**3. A level written as none**
- `0.4,0.4 | 120,120` with `digits: 0` gives levels `0` and `120`, "+120 ms", holds.
- One thing alone at 0.4 gives level `0`. One run each of 0.4 and 0.3, or runs that mix, give `0` and `0`.
- A page would say "0 ms with NixOS" of something that took 0.4 ms. ADR 0111 was written against the same kind of falsehood ("−100%" where two fragments remain).
- A pair already has this guard (`digits.go:79-85`). Two results equally honest are treated differently for no stated reason.
- With `digits` left out it does not happen.
- **Fix, tried:** at the top of `hides()`, any group whose level is not zero and rounds to zero hides. About 7 lines. The refusal then says "write 1", which works. The runs of an outcome need the same check; I did not write it.

**Fixes 1 to 3 together**
- 14 changed lines in `digits.go`; about 13 fall on the first piece (958 becomes about 971) and 1 on the second (163 becomes 164). New rows are data and do not count.
- Every existing test of `./internal/result` stays green. The answers for all 148 signed cases and all 881 published results are identical.
- The patch is `fix.py` in my copy, already taken back there.

**4. `digits` in the public docs**
- The schema says only "The decimals of the values. Left out, they are computed."
- `Judge` now refuses a result that the schema takes, for typed digits (1.2 against 1.4 with `digits: 0`). It also refuses some where nobody typed any: means of `1,1,2` and `2,2,3` are told "write 2".
- The README list "The schema does not see…" was edited in this very work, and names the other two refusals of `Judge` (outcomes and `most`), but not this one.
- By the checklist, a limit that whoever uses the system can meet is written in the doc they read, in the same change.
- **Fix:** two lines in `README.md` and one in the description of the schema.

**5. A share under its rule**
- Rule 10.4%, 1000 to 1104: "+10%". Rule 2.4%, 1000 to 1024: "+2%". The sentence would add "the difference is 10.4% or more".
- No published result has such a rule; monados asks 10.
- **Fix:** give `shortest` the mirror of `under`, "never written below what is reached", when `byShare`. About 4 lines, not tried.

**6. Advice for `most`**
- Series 10 to 20 and 100 to 150: the first changes more in percent, the second more in the unit.
- As written, the refusal says "claim first the series that changes most, in the unit and in percent: two changes as much as one". Swap them, and it refuses again with the mirrored sentence. No order passes.
- "Leave it out" does work, but a title with "most" is then refused by `checkMost`, so the author needs two rounds.
- **Fix:** say which of the two measures failed, or add "if one does both". One or two lines.
- Also, `README.md` says "in the unit and in percent" with no exception. From a level of zero the percent is not asked: 10 to 20 beside 0 to 9 passes as "most". Only `.ai-docs/code/internal/result.md` says so. One clause in the README.

**7. Name of the refusal**
- `ErrDigits` reads "digits that do not write the difference that holds". It is also given for a miss (0.4 against 0.42), for a pair and for an outcome, where nothing holds.
- **Fix:** "digits that hide a difference". One line, plus the rows that quote it.

**8. What the interface does not say**
- For `pairs`, the one `Group` has the `Thing` of the second thing, but its `Runs` and `Level` are differences. The comment says "what one line of runs holds, with the level that stands for it". Who writes `Level` "with" `Thing.Name` states a difference as that system's value. The signed reading named that group "b less a".
- Nothing says how a verdict finds its groups. It is `Groups[0]` and `Groups[i+1]` for things, `Groups[2i]` and `Groups[2i+1]` for a trend. The drafts of 7 and 8 use `Groups[Lead+1]`, which on a trend compiles and gives the wrong series. Row 7 of `results.md` covers this only by refusing trends.
- **Fix:** two sentences in the doc comments, 2 to 3 lines.

**9. Form**
- `ends.go:34-36` breaks its comment as "in / per / cent". `says_test.go`, the comment of `row`, breaks as "Line / is / a refusal".
- `.ai-docs/code/internal/result.md` ("Past that, or with") and `.ai-docs/topics/design/data.md` ("the claim, every word, and what a piece must say") have lines left unwrapped.

- **Runner-up:** the digits of the signed reading, more only when a held difference vanishes. Its best case is three things at 1000, 1000.001 and 2000. The near tie, which does not hold, turns the claim of the other from "+1,000 ms" into "+1,000.000 ms". Choice 4 accepted that cost openly, so I do not raise it as a finding.

**Right as it is**
- **Published results:** I computed all 881 numeric results (up to three things each) in Python with fractions, apart from the code. Go refuses none, and the rows I compared by eye, about 130, agree. Three by hand:
  - upload, 112.5 to 357.4: holds, 217.7%, so in the unit, "+244 Mbit/s" (357 − 113).
  - 107.3 to 94.05: holds, −12.35%, "−12%".
  - 108.6 to 108.3: the runs mix, "not clear".
- **Signed cases:** the ones I read side by side with the signed reading (all of `cases.json` and the first 17 of `every.json`) agree in verdict, digits and claim. They include `ice`, `thin`, `drift`, `near` and `clock`. `Lead` is −1 in place of 0 where nothing is compared, which is documented.
- Exactly 10% holds. 99.4% stays a share and 99.5% goes to the unit. A miss is never written as large as the rule asks.
- The order one run, mixed, too little, holds, and the order of `Lead`, are as signed.
- `Verdicts[0]` for the title and `Lead` for the node of a trend are said in the code and in the docs.
- `most` counts a series whose change does not hold, as the signed reading does, and a row holds it.
- The scope is what was agreed; what was left out of the draft is named in the row of the piece that takes it.
- Both commits are two-way doors: no program calls `Judge`, nothing is stored. One idea each, reverted in reverse order. No token changes.
- `./internal/result` and `./results` pass in my copy.

**After opening the author's reports**
- "The six signed trends say what the signed reading says of them, figure by figure… with no claims" is not true of the decimals: see finding 1. The comparison of 7,850 trends lists "fewer decimals (70)" only for the series that `most` compares, not for a trend with no claims.
- Their fault M4 calls "+4 points" wrong because it is "more than the 3.8 asked". That is finding 2 seen from the side of a miss; nobody turned it round for a hold.
- The line counts and the list of what differs from the draft agree with what I read. I did not rerun their faults or their random comparisons.

**Not checked**
- The half of the other critic (services, security, dependencies, tests, what is seen), the lint, the fast checks, and any long or fuzz test.
- Whether the drafts of 6 to 10 still apply on these commits.
- The digits in random results, beyond the inputs named here.
- The schema and the reader before these commits, as asked.
`````

## Brief B

`````text
You are critic B of a code change of the project Armorer, the design system in the folder `armorer/` of the repository. Work from the git worktree `~/Dev/monad/.claude/worktrees/result-contract`, branch `feat/add-the-verdict-of-a-trend`. Doc paths below are relative to `armorer/`.

The question: "Find what is wrong. Each finding with evidence anyone can rerun."

THE WORK: two commits, to become two pull requests, one after the other. `cf4064e0`, "judge the difference of a result", over `a364c37f`: from a measured result it gives the level of each thing, a verdict for each thing after the first (holds, mixed, too little, one run, missing), the one that leads, how each difference is written, and with how many decimals. `ca653a18`, "judge what a trend claims", over it: the same between the two ends of each series that a trend claims, and the refusal of a claim that the first series changes most where another changes as much. Read them with `git show cf4064e0 -- armorer/internal armorer/.ai-docs/code armorer/.ai-docs/decisions` and `git show ca653a18 -- armorer/internal armorer/results armorer/README.md armorer/.ai-docs/code armorer/.ai-docs/decisions armorer/.ai-docs/topics`. The reader before them (`contract.go`, `read.go`, `words.go`, `trend.go`, `refusal.go`) and the schema are reviewed already: they are the base, not the work to judge.

WHAT WAS AGREED: increment 5 of the section "Plan" of `.ai-docs/reports/designs/2026-12-24-result-contract-2.md`, with its section "Tests", and piece 5b, whose agreement is the row "5b, the verdict of a trend" of `.ai-docs/code/results.md` as it stood at `cf4064e0`. The reading that the user signed is `.ai-docs/reports/systems/2026-12-24-data-foundations-3/source/src/result.mjs`. The design and its choices are decided: attack them only with new evidence.

READ FIRST: `CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/README.md`, `.ai-docs/critique.md`, `.claude/skills/revisiona/checklist.md`, "Design characteristics" of `README.md`.

YOUR BAR: `.ai-docs/principles.md`; the "Scale of gravity" of the checklist, whose words you use for each gravity; the ADRs in force of the paths touched (register `.ai-docs/decisions/README.md`; among them 0011, 0023, 0103, 0108, 0110, 0111, 0112, 0118, 0119); and these sections of the checklist, the second half by its table "The two halves": "Services", "Security", "Dependencies and cost", "Tests", "What is seen". Another critic has the other half (reversibility, configuration, state and data, storage, update, design system, and the meaning of what is said): do not spend time there.

WHERE TO LOOK HARDEST: the tests, and what input can do.
- The one list `internal/result/testdata/verdicts.jsonl`, its bases and `says_test.go`. Which rule of the code, of the doc of the path or of an ADR has no row? Which fault of a real engineer passes every test: two rules that swap places, a value read before or after it is rounded, a rule asked of one kind and not of another, two places changed together that hide each other, an item that is neither the first nor the last? Plant at least twelve of your own, chosen by you, in your copy, one at a time, of which at least four change two places at once; give the row that would see each one that survives, tried green on the right code and red on the fault. Do not open the author's scripts before you have planted yours.
- Does each expected answer of the list come from the rule or the signed reading, or was it copied from what the code said? Compute a sample of twenty by hand or with your own small program, from the rule as the docs write it.
- Can a result that `Read` takes make `Judge` panic, never end, take seconds or much memory, or answer with something that is no answer: a number of 40 characters, 1e-12, 1e15, thousands of runs, a mean that never ends in decimals, a level that is none, all runs alike, a trend with many nulls, `ends` at its largest, three claims of four series? How long does the slowest take, and does it grow with the input as it should?
- Are the exact fractions of `math/big` changed in place anywhere: a run, a level or a threshold that two groups or two readings share? Call `Judge` twice on one result, and on two results that share runs, and compare.

THE FIDELITY OF THE DOCS TOO: read `.ai-docs/code/internal/result.md` ("How a difference is judged", "How the verdict is held", "What no test holds") and `README.md` "A result as data", write what they say, then find where the tests or the code do otherwise.

The reports `.ai-docs/reports/reviews/2026-12-25-implementation-result-verdict.md` and `.ai-docs/reports/reviews/2026-12-25-implementation-result-trend-verdict.md`, with their folders, are the author's own account. Open them only after your own findings are written, to check whether what they claim is true: rerun a sample of the faults they call "not seen" and say whether each really changes nothing. Say in your reply when you opened them.

RULES. Change nothing in the worktree: no write, no commit, no checkout, no stash there. For trials make your own copy, by `git archive ca653a18 armorer | tar -x -C <dir>`, under `~/.claude/jobs/4c8f8c6a/tmp/p9/b` (it exists, empty). The machine is shared and has stopped twice for memory: one command at a time, nothing in parallel, and EVERY trial, loop or test starts with a cap, word for word: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice -n 15 <command>`; exit 137 or 124 means the input broke it, not to try again. Only the quick unit tests of `./internal/result` and `./results`, from `armorer/` of the copy: `GOMAXPROCS=3 GOCACHE=~/.claude/jobs/4c8f8c6a/tmp/gocache <the cap> ~/.local/share/mise/installs/go/1.27.5/bin/go test -count=1 -p 2 -timeout 60s ./internal/result ./results`; never a long or a fuzz test. In a copy use `/usr/bin/python3 -B -I`, since the python of mise refuses to start there. No `WebFetch`, no agent of your own. Never read `../assets/`. Never open `apca-w3` or anything of `Myndex/SAPC-APCA`. A file key of Figma that you meet is never repeated in your reply.

REPLY with: the findings, the most serious first, each with its number, `file:line`, what breaks in practice and for whom, the command or the source that shows it, the fix you would make with the lines it costs (a piece has a limit of 1,000 lines to read: the first stands at 958, the second at 163; data is not counted), its gravity by the "Scale of gravity", how sure you are (verified, reproduced, inferred), and what would refute it; then the table of the faults you planted, each with its result; then what is right as it is, in a few lines; then what you did not check. No finding for its own sake.
`````

## Reply B

`````text
- **Given:** the two commits, the agreed design, the ADRs in force and the signed reading. **Not given:** any verdict of the author.
- **When I opened the author's two reports and `faults.txt`:** at 11:55. By then I had planted S1-S22, D1-D13 and N2-N10, written their rows, run the oracle and measured the times. P1-P5 and A1-A5 came after.
- **Tools:** Read, Bash, WebSearch (not used), SubagentHandback.

**Result:** I found no wrong verdict, no panic and no shared number changed in place. No finding is blocking. Four are important, and the main one is that 21 real faults pass every test.

My trial files are in `~/.claude/jobs/4c8f8c6a/tmp/p9/b/`: `plant.py` (faults), `rows.py` (rows), `oracle.py`, `zz_test.go` and `zy_test.go`. The worktree is unchanged (`git status --short` is empty). Below, "G" means `armorer/internal/result/`.

## Findings

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **21 faults pass every test, and each breaks a rule that the docs state.** The worst are listed under this table. | important (a test missing at the level that would catch it) | `python3 -B -I plant.py all` on the original list. With the rows below, the right code is green and each of the 21 faults is red. | reproduced | an existing row that turns red on one of them |
| 2 | **Some honest results can never be judged, and the refusal gives advice that does not work.** `G/digits.go:98`. See "Finding 2". | important | `TestZTie` in `zz_test.go` | reproduced | a unit, or `digits` from 0 to 4, with which `10,11,11\|12,12,12` by the mean is judged |
| 3 | **An outcome with no `digits` is refused where the decimals could be computed.** `G/digits.go:147-151` returns before the loop that adds decimals. Runs 20, 20.05, 20.1, 20.3, 20.35, 20.4 fall in two groups, yet give "/digits: write 1". The schema says "Left out, they are computed" (`results/result.schema.json:376`). `.ai-docs/code/internal/result.md:119-126` describes the added decimals and then says "the same holds" for an outcome. | important (silent disagreement of schema, doc and code; no row holds either behaviour) | `TestZOutcomes`; fault S8 adds the loop and every test stays green | reproduced | a doc that says outcomes are the exception |
| 4 | **`README.md`, "A result as data", never says that a result can be refused for its decimals.** Its list of what the schema does not see (from line 506) leaves this out, and `digits` is not explained. The person who writes the result meets this refusal: 298 of 4,000 random comparisons were told "write 2" (mean of three whole numbers from about 10 to 40, `digits` left out, mixed ones not counted). | important (a doc outside `.ai-docs/` out of line) | the README section; `TestZTie`, line `integers {10 40 3}` | reproduced | a sentence there that says it |
| 5 | **"What no test holds" is not true as written.** `.ai-docs/code/internal/result.md:153-167` says that each value and condition was changed, and lists what passes. None of the 21 is on that list. The first report also says that its added rows "hold what could be held". Part of the cause: piece 5b reran the script only on the lines it adds, but it raises the verdicts from two to three. P1-P3 are old lines read to their first two claims. | minor | faults P1, P2, P3; "The faults, seeded by script" in the second report | reproduced | the 21 named there |
| 6 | **The "Confirmation" of ADRs 0110, 0111 and 0112 still says "None in the project yet",** while their "Details" now names the test. | minor | the three ADR files | verified | - |
| 7 | **Two comments are broken in the middle of a sentence:** "in / per / cent" at `G/ends.go:34-36`, and "Line / is / a refusal" at `G/says_test.go:24-26`. | minor | the files | verified | - |

### Finding 1: the worst of the 21

- **S13:** the 10% is taken from the smaller level. A fall of 9.9% then "holds". Every listed miss near 10% is a rise.
- **S1:** a tie in percent alone lets a false `most` pass.
- **S20:** `most` is not checked when the first claim does not hold.
- **N2:** a trend with a `least` forgets its percent.
- **D8:** a falling trend whose ends touch "holds". Only the rising one has a row.
- **P1-P3:** the third claim is left out of the decimals.

**Fix:** the 21 rows below. They are data, so they cost 0 lines to read.

### Finding 2: what happens, and the fix

- **The case:** runs `10,11,11|12,12,12`, by the mean, are exactly 12.5% apart, so the code says 13%. Written levels in thirds always give a hair less, so 12%.
- **What the person is told:** "write the runs in a smaller unit". Runs 1,000 and 1,000,000 times larger are refused too, and so is every `digits` from 0 to 4. With `digits` typed, the advice adds "leave it out", which is refused as well.
- **How often:** 17 of 4,000 random comparisons with three runs of whole numbers from about 10 to 40, and 9 of 4,000 with six runs, end in this message. A few of these are not exact ties and only need more than four decimals.
- **The way out changes the answer:** by the median the same runs are 11 against 12, 9.1%, which is "too little".
- **Fix I tried:** when the share is an exact tie and a level never ends in decimals, write one more decimal of the share, "+12.5%". It costs about 14 lines in `digits.go`, and the first piece goes from 958 to about 972. The whole list stays green, the larger versions are judged, and the small one says "write 2", which works.
- **To decide:** this changes how a claim is written under ADR 0111, so the user should agree. The cheaper way is to correct the message and write the limit as an open point.

### Fixes for the others

- **3:** let outcomes enter the loop, about 3 lines in the first piece. Or keep the refusal, and say so in the schema and the doc. Either way add row S8.
- **4:** two sentences in `README.md`.
- **5:** add the rows and the three faults without a row (S11, S12, D10). When a later piece raises a count, rerun the script on the old lines too.

## Faults planted

47 valid faults: 23 red, 24 survive. S15 and S19 turned out to change nothing by my own mistake, so I left them out. Seven change two places with real effect: D1, D2, D4, D6, D7, D11, D13. Only D1 survives.

**Survivors.** "First" means that the row belongs to `cf4064e0`. I planted those eight on that commit too, and they survive there. In the rows, "most" stands for `claims: {ends: 3, series: ["one"], most: true}`.

| Fault | Piece | Row that sees it, and its answer |
| --- | --- | --- |
| S1 a tie in percent alone passes `most` | second | trend `10,10,10,20,20,20\|2,2,2,4,4,4`, most: refused, two changes as much as one |
| S3 one run asked before missing | first | wait `1\|`: missing |
| S4 the level of a pair not checked for reading as none | first | pairs `2,1\|1,2.4`, median, digits 0: write 1 |
| S6 a miss of a trend not checked against its levels | second | trend `10.4 x3, 10.6 x3`, least 5, digits 0: write 1 |
| S7 a long unit leaves the table in a miss | first | wait `0,0\|4,4`, unit packets, least 5: "+4 packets" |
| S8 outcomes get more decimals by themselves | first | the runs of finding 3: today "write 1" |
| S9 a trend gets no decimal past its runs | second | trend `10.8,13.0,6.9,19.6,17.2,14.4`, mean: 10.23, 17.07, +67% |
| S10 `most` judged on the written percent | second | trend `1000 x3, 1304 x3\|100 x3, 130 x3`, most: holds, +30% |
| S13 percent asked of the smaller level | first | wait `1000,1000\|901,901`: too little, −9.9% |
| S16 the end of a claim never asks one more decimal | second | trend `10,10,10,20,20,21`, mean: 10.0, 20.3 |
| S20 `most` asked only when the first holds | second | trend `1,2,3,3,2,1\|10,10,10,20,20,20`, most: refused |
| S21 a `least` alone, with runs that may mix, never asked | first | wait `1,5,9\|6,7,8`, apart false, least 5: too little, +2 ms |
| D1 (two places) change and share rounded at 12 decimals before the rule | first | wait `1000,1000\|1099.9999999999999` twice: too little, +9.99999999999999% |
| D5 the decimals ignore the last end | second | trend `20 x3, 2.25 x3`: 20.00, 2.25 |
| D8 a falling trend that touches holds | second | trend `5,4,3,3,2,1`: mixed |
| N2 a trend with a `least` forgets its percent | second | trend `100 x3, 105 x3`, least 1, percent 10: too little, +5% |
| N10 a miss in the unit loses its thousands | first | wait `5000,5000\|6234,6234`, least 2000: "+1,234 ms" |
| P1 the third claim gives no decimals | second | claims one, two, three; one and two `20 x3, 40 x3`, three `2.25 x3, 40 x3`: 2.25 and 40.00 at the third |
| P2 the third claim never asks one more decimal | second | mean; one and two `10 x3, 20 x3`, three `1000,1000,1001,2000 x3`: 1,000.3 and 2,000.0 |
| P3 the third claim not checked for hiding its change | second | one and two `10 x3, 20 x3`, three `10.4 x3, 10.6 x3`: 10.4 and 10.6 |
| P5 the refusal shows the typed digits for things alone | not tried on the first | pairs `1.1,1.1\|1.4,1.4`, digits 0, with a `line`: `/digits has "0": write 1` |
| S11 the thing of a trend keeps its name alone | second | no row: the test reads only `Thing.Name`, not `Code` or `Said` |
| S12 `Sign` is lost on what is mixed | first | no row: `Sign` is exported and never read directly by the test |
| D10 the search for enough digits starts from none | first | no row: the number advised still works |

**Seen (red):**
- One place: S2, S5, S14, S17, S18, S22, D3, D12, N3, N4, N5, N6, N7, N8, N9, P4.
- Two places: D2, D4, D6, D7, D11, D13, and D9, whose second change has almost no effect.
- N5 to N8 are the changes in place of a run, the rule, a change and a mean. The list catches all four.

## Runner-up

The strongest case for the road not taken is the signed reading, which never refuses for decimals. Its reader always gets an answer. Here a study whose author did nothing wrong is refused, sometimes with no way out (finding 2). The chosen road still wins on ADR 0111, that who subtracts finds the difference. It needs an exit for the exact ties.

## Right as it is

- **The expected answers come from the rule.** My own Python program, written from the docs and exact fractions, agrees on all 70 verdicts of things and trends in the list, word for word. It takes the decimals of a unit claim from the row and does not check `levels`.
- **Nothing shared is changed.** I judged all 162 results that the list then held (145 of the author, 17 of mine), each by the mean and by the median. I called `Judge` twice, and again on two results that share runs and rule. Every answer, run, limit and earlier reading stayed the same.
- **Hostile input:** no panic and no endless run. A number of 40 characters takes 2.6 ms; 1e-12 against 9e14 takes 0.03 ms.
- **Growth is about linear.** The slowest cases took 7 to 8 ms at 1,000 runs for each thing, about 0.1 s at 10,000 and 1.6 s at 100,000 (a trend of four series with three claims and `ends` at its largest, by the median). `Read` of the same trend takes 0.6 s.
- **The author's "not seen" faults:** I planted four again (which of two equal gaps is cut, where the cut starts, the first gap skipped, pairs sent where verdicts are made). All four pass every test and, by reading, change nothing. My own version of "fewer decimals than none", in another place, was seen. I judged the author's two by reading only.
- **Order of the rule, the lead, the 99.4 / 99.5 / 100% limits, nulls inside an end, and `most` of a series not claimed:** each held by a row.
- **Services, security, dependencies:** nothing listens, no privilege, no new dependency. Nothing is drawn yet, so no render is due.

## Not checked

- The lint, the fast checks and the tests of the other modules.
- Memory by number: only that nothing passed the 4 GB cap.
- The author's 12,000 and 7,850 random comparisons with the signed reading, and the drafts of pieces 6 to 10 applied on top.
- The rest of the author's 31 "not seen" faults.
- The meaning of the words, reversibility and the design system, which the other critic has.
- A small limit of the doc, not a finding: an outcome with an even group writes its median with no extra decimal (1, 2, 3, 4 gives "3", not "2.5"). The draft of piece 7 prints the ends of each group and not that level, so nobody would see it.
`````

## Brief C

`````text
You are critic C of the project Armorer, the design system in the folder `armorer/` of the repository. You read the FIXES that a review made, and nothing else. Work from the git worktree `~/Dev/monad/.claude/worktrees/result-contract`, branch `feat/add-the-verdict-of-a-trend`. Doc paths below are relative to `armorer/`.

The question: "Find what is wrong. Each finding with evidence anyone can rerun."

THE WORK: two commits, to become two pull requests, one after the other: `92b54809`, "judge the difference of a result", over `5d48018c` (main), and `3c363e38`, "judge what a trend claims", over it. From a measured result they give the level of each thing, a verdict for each comparison (holds, mixed, too little, one run, missing), how each difference is written, and with how many decimals. Two critics and the reviewer read them before; what you judge is what changed since: `git diff ca653a18 3c363e38 -- armorer/internal/result armorer/results armorer/README.md armorer/.ai-docs/code armorer/.ai-docs/topics/design/data.md`. Read `internal/result/digits.go`, `claim.go`, `judge.go`, `number.go`, `ends.go` whole.

WHAT THE FIXES HAD TO ANSWER, the accepted findings, in short:
1. A difference that holds could be written smaller than what the rule asks (rule 3.3%, from 1000 to 1034 written "+3%"; rule 10%, 95.4 to 85.6% written 95, 86, "−9 points"); and a miss, larger.
2. A difference at an exact half ("+12.5%": 10, 11, 11 against 12, 12, 12 by the mean) was refused with advice that could not work. Decision, taken for the user by the session that the user delegated, not to be reopened: where the levels give a share only with one decimal, it is written with one; the decimal shows up only where the whole one is not found; the answers of the 881 published results and the 148 signed ones stay identical; where not even a decimal is found the refusal stays, with advice that works. ADR 0111 is not touched; `data.md` says it.
3. A level (or a run of an outcome or of a pair) that is something was written "0" with typed `digits`, and by itself for a mean of 0.003.
4. An outcome with no `digits` was refused where decimals could be computed.
5. A trend with no claims got no decimals: its values stand for the levels now.
6. The advice for a false `most` could not be followed when one series leads in the unit and another in percent.
7. `README.md` and the schema never said that `digits` can be refused.
8. No test judged the examples of the contract (`results/testdata/examples.json`), and many planted faults passed every test.

READ FIRST: `.ai-docs/principles.md`, `.ai-docs/critique.md`, `.claude/skills/revisiona/checklist.md` ("Scale of gravity", "Tests", and its lines on the meaning of what is said), `.ai-docs/code/internal/result.md`, ADRs 0110, 0111, 0112 and 0118 in `.ai-docs/decisions/`, "The contract" of `.ai-docs/topics/design/data.md`, and "A result as data" of `README.md`.

WHERE TO LOOK HARDEST:
- Does each fix answer its finding for every kind (things, outcomes, pairs, answers, trend), for each limit on both its sides (percent, `least`, both at once), for a rise and a fall, for levels under zero and from zero, in a unit, in %, and with a unit of more than six letters, with `digits` typed and left out? Look for one input where what is written, taken by a reader who subtracts the two written levels, says other than the verdict, or lies on the other side of what the rule asks.
- Do the fixes refuse something honest that was judged before (compare with the code at `ca653a18`), and is each refusal's advice, obeyed, enough? Are they ever endless, or slow?
- Do the new docs (`result.md` "How a difference is judged", `data.md`, `README.md`, the description of `digits` in the schema) say what the code does, sentence by sentence, with a case for each that you try?
- Do the new rows and the new test in `results/agree_test.go` hold the fixes? Plant at least eight faults of your own in the lines that the fixes wrote, at least two of them in two places at once, and give the row that would see each one that survives.

A round of faults and the section "What no test holds" of `result.md` are still being finished by the reviewer: what that section lists is not a finding. The report of this review is not written yet, so a path to `2026-12-25-result-verdict` that is not there is not one either.

RULES. Change nothing in the worktree: no write, no commit, no checkout, no stash there. For trials make your own copy, by `git archive 3c363e38 armorer | tar -x -C <dir>`, under `~/.claude/jobs/4c8f8c6a/tmp/p9/c` (create it). The machine is shared and has stopped twice for memory: one command at a time, nothing in parallel, and EVERY trial, loop or test starts with a cap, word for word: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice -n 15 <command>`; exit 137 or 124 means the input broke it, not to try again. Only the quick unit tests of `./internal/result` and `./results`, from `armorer/` of the copy: `GOMAXPROCS=3 GOCACHE=~/.claude/jobs/4c8f8c6a/tmp/gocache <the cap> ~/.local/share/mise/installs/go/1.27.5/bin/go test -count=1 -p 2 -timeout 60s ./internal/result ./results`; never a long or a fuzz test. In a copy use `/usr/bin/python3 -B -I`, since the python of mise refuses to start there. No `WebFetch`, no agent of your own. Never read `../assets/`. Never open `apca-w3` or anything of `Myndex/SAPC-APCA`. A file key of Figma that you meet is never repeated in your reply.

REPLY with: the findings, the most serious first, each with its number, `file:line`, what breaks in practice and for whom, the command or the source that shows it, the fix you would make with the lines it costs (a piece has a limit of 1,000 lines to read: the first stands at 979; data is not counted), its gravity by the "Scale of gravity", how sure you are (verified, reproduced, inferred), and what would refute it; then the table of the faults you planted, each with its result; then what is right as it is, in a few lines; then what you did not check. No finding for its own sake.
`````

## Reply C

`````text
- **Given:** the brief, the two commits, the eight accepted findings and the decision on the half. **Not given:** the report of this review or a verdict of the author. Everything was judged at `3c363e38`. While I read, the worktree gained uncommitted edits to `.ai-docs/code/internal/result.md`; I read that diff, and none of my findings is in it.
- **Tools:** Read, Bash, WebSearch (not used), SubagentHandback.
- **Trials:** all under `~/.claude/jobs/4c8f8c6a/tmp/p9/c`.
  - `new` is 3c363e38, `old` is ca653a18, `fix` is my prototype, `mut` is for the faults, `keep` has the probes.
  - The runner is `run.sh <copy>/armorer <out> <go test args>`, with your cap inside. `new`, `old` and `fix` still hold probe tests, and `mut` holds my extra rows.
  - One command of mine, which ended by removing a probe file, was blocked by the permission check. I reran it without the removal.

## Findings

| # | Finding | Gravity | Sure |
| --- | --- | --- | --- |
| 1 | The "+12.5%" decimal shows up where a whole one exists | blocking by the letter of the scale (it breaks a decision taken for the user); no published result changes | reproduced |
| 2 | In `%`, a tenth between two means is refused with no way out, where it was judged before | important | reproduced |
| 3 | `strays()` does cause a refusal, though the doc says it "refuses nothing" | important | reproduced |
| 4 | No row holds the fixes for a fall at a half, a later run of a pair, points in a trend or in a third thing, or `least` under a larger percent | important | reproduced |
| 5 | The docs give "+12.5%, from 10.67 to 12.00" without saying that it is refused until `digits` 2 is typed | minor | reproduced |

### 1. The decimal comes too soon: `internal/result/digits.go:157` with `share()`

**What is wrong.** `share()` adds the decimal at the first number of level digits that gives it. `hides()` and `strays()` are then satisfied, so the loop stops before it tries the next digit, which gives the whole number. The decision says that the decimal shows up only where the whole one is not found. `result.md` says "Where a whole one is found it stays whole", and `data.md` says "Where the levels give a share only with a decimal".

| Runs (no `digits` typed) | `ca653a18` | `3c363e38` | Real share |
| --- | --- | --- | --- |
| median, 10%: 89.1, 90.9, 89.8, 90.6, 90.7 against 96.3, 96.3, 94.5, 95.6, 95.6 | 90.6, 95.6, "+6%" | 91, 96, "+5.5%" | 5.519 |
| median, 5%: 20.12, 19.87, 20.10, 20.20, 19.96, 19.79 against 18.76, 18.93, 19.25, 18.94, 18.94, 18.90 | 20.03, 18.94, "−5%" | 20.0, 18.9, "−5.5%" | 5.467 |
| mean, 12.5%: 89.3, 88.1, 88.8, 88.6, 89.9 against 104.6, 103.0, 104.6, 104.4, 101.3 | 88.94, 103.58, "+16%" | 88.9, 103.6, "+16.5%" | 16.46 |

**Who it hurts.** The next benchmark with an ordinary median of five runs. In the first row the level also loses the decimal of the run it stands on.

**How often.** On random results near the limits, 319 were written with the extra decimal, and in 263 of them more level digits, within the cap, give the whole number.

**Why the tests miss it.** The 948 listed answers do not contain the case. The row "a share at a half under a hundred" (111192.444 against 221828.925, "+99.5%") freezes the fault: with three decimals the levels give "+99%", as the old code did.

**Command.** `cp keep/cases_test.go <copy>/armorer/internal/result/`, then `run.sh <copy>/armorer /dev/null -v -run TestCases ./internal/result`, on `new` and on `old`. The frequency is `keep/probe3_test.go`, `-run TestStray`.

**Fix, tried in `fix/`.**
- `strays()` also asks for more digits where a said share has more decimals than `shortest` gives.
- `setDigits()` remembers the first digits that hide nothing, and returns to them if the cap brings nothing better.
- Result: decimals shown fall from 319 to 56, none of them avoidable. Every row of `published`, `drawn` and `verdicts` passes but the 99.5 one, which needs `digits: 0`.
- With finding 2, the diff is 18 lines added and 3 removed, so the first piece goes from 979 to about 994. I did not run the linter. Add the first two rows of the table as data.

**Refuted by:** a wording of the decision that lets the decimal win over one more level digit.

### 2. A tenth in `%` that is refused with no way out: `digits.go:46` (`places++`) and `hidden()`

| Input: unit `%`, mean | `ca653a18` | `3c363e38` |
| --- | --- | --- |
| 10%: 0.03, 0.03, 0.04 against 0.03, 0.03, 0.03 (exactly 10%) | holds, "−0.003 points" | refused: "write the runs in a smaller unit" |
| the same, `digits` 4 | holds, "−0.0033 points" | refused: "leave it out, or write the runs in a smaller unit" |
| 12.5%: 0.95, 0.93, 0.92 against 0.8, 0.82, 0.83 (exactly 12.5%) | holds | refused, with the same advice |

**What breaks.**
- `README.md` says that a share has the unit `%`, so there is no smaller unit to write. Leaving `digits` out is refused too. An honest result, judged before, cannot be judged at all.
- Larger shares (3, 3, 4 against 3, 3, 3; or 95, 93, 92 against 80, 82, 83) are also newly refused, but there "write 3" works.
- The same advice is impossible for a count: "fragments", 4.58, 4.60, 4.58 against 5.02, 5.06, 5.05. That refusal was there before.

**Command.** `keep/cases2_test.go` for the 0.03 rows, `keep/cases_test.go` for the others, run as in 1.

**Fix, tried.** One condition changes: `if !share && reading.digits < mostDigits`. At four decimals the points are held as a share is, "as it is said". Both cases are then told "write 4", and it works. No listed row changes, and 94.4 to 84.6 stays refused at `digits` 0. Add the 0.03 case twice, with and without `digits` 4. For a count, the advice could add "or give another run".

**Refuted by:** any `digits`, or a unit that the README allows, with which the first case is judged.

### 3. `strays()` causes a refusal: `digits.go:157`

**What is wrong.** `result.md` says of points "That alone refuses nothing", and the comment of `strays()` says "refuses nothing". But the loop leaves digits that hid nothing, reaches its cap, and lands on digits that do hide.

**Case.** Unit `%`, mean, rule 7.25%, 25 runs a side: the sixth line of `keep/cases_test.go`.
- `ca653a18`: 12.0 to 12.9, "+0.9 points", holds.
- `3c363e38`: refused, "write 3".
- The same with `digits: 1` typed is judged, with the old answer.

**How often.** Rare: 1 in the 150,000 results tried. The advice works, hence not blocking.

**Fix.** The fallback of finding 1 answers it: 0 left in the same run. Add this row.

**Refuted by:** a run of that line on `new` that is judged.

### 4. Parts of the fixes that no row holds

"What no test holds" does not list these, in the commit or in the uncommitted edits. Each row below passes on `3c363e38` and fails on its fault. Cost: seven rows of data, no line of code. The faults are in the next table.

```
{"name":"c10","of":"outcomes","runs":"1,1,1|6,7,1.4","more":{"kind":"pairs","statistic":"median","digits":0},"says":{"refused":"refused: digits that hide what was measured: /digits: write 1"}}
{"name":"c7","of":"wait","runs":"104.4,104.4|93.5,93.5","more":{"rule":{"apart":true,"least":10.4,"percent":10}},"says":{"levels":["104.4","93.5"]}}
{"name":"c8","of":"wait","runs":"99.6,99.6|89.5,89.5","more":{"unit":"%","digits":0,"rule":{"apart":true,"least":9.99,"percent":10.02}},"says":{"refused":"refused: digits that hide what was measured: /digits: write 1"}}
{"name":"c18","of":"wait","runs":"13,13,14|11,12,12","more":{"statistic":"mean","digits":2},"says":{"levels":["13.33","11.67"],"verdicts":["holds | −12.5% | −12.5%"]}}
{"name":"c22","of":"trend","runs":"49.4,49.4,49.4,50.5,50.5,50.5","more":{"unit":"%"},"says":{"levels":["49.4","50.5"]}}
{"name":"c26","of":"wait","runs":"49.4,49.4|60.4,60.4|50.5,50.5","more":{"unit":"%","rule":{"apart":true,"least":1}},"says":{"levels":["49.4","60.4","50.5"]}}
{"name":"c5","of":"wait","runs":"66,67,67|74,75,75.5","more":{"statistic":"mean","digits":3,"rule":{"apart":true,"percent":12.25}},"says":{"levels":["66.667","74.833"],"verdicts":["holds | +12.25% | +12.25%"]}}
```

An eighth, for the decimals of an outcome:

`{"name":"c19","of":"outcomes","more":{"thing":{"name":"a","runs":[10,10,11,11,50,50,51,51]}},"says":{"digits":0}}`

**Refuted by:** a row already there that fails on one of those faults.

### 5. The example of the docs is refused as a reader would type it

- **Where:** `result.md`, "A share has one decimal more" ("is "+12.5%", from 10.67 to 12.00"), and `data.md`, "The contract".
- **What happens:** 10, 11, 11 against 12, 12, 12 by the mean, with `digits` left out, is refused with "write 2". The author's own row "a share at a half, with no digits" says so. In `data.md` the bullet just above says "one more than the runs, at most", which 10.67 is not.
- **Also:** the description of `digits` in the schema leaves out two reasons for a refusal: the other side of the rule, and two groups of an outcome that touch. `README.md` leaves out the second.
- **Fix:** add "with `digits` 2, which the refusal asks for" to the two docs, and the missing reasons to the other two. About 3 lines.
- **Refuted by:** a run of that example with no `digits` that is judged.

## Faults planted

26 faults: 18 caught, 8 survived. Of the four made in two places at once (4, 14, 16, 18), one survived. The script is `faults.py`; run it with `/usr/bin/python3 -B -I faults.py <dir> [numbers]`. `mut` now has the extra rows, so the survivors show only on a fresh `mut`.

| # | Fault | Result | Row that sees it |
| --- | --- | --- | --- |
| 1 | the decimal of a half only for what holds | caught | |
| 2 | the decimal given though a whole one is found | caught | |
| 3 | two decimals more, where one does not do | survived | none: I believe it changes nothing (inferred) |
| 4 | "under a hundred" read after the decimal (two places) | caught | |
| 5 | what holds not rounded, where a share has two decimals | survived | c5 |
| 6 | `least` dropped where a percent is asked | caught | |
| 7 | `least` dropped where the percent is the larger | survived | c7 |
| 8 | percent dropped where `least` is the larger | survived | c8 |
| 9 | a gap that only rounds to `least` accepted | caught | |
| 10 | only the first run of a pair looked at | survived | c10 |
| 11 | last value left out with no claims | caught, by a panic of the fault itself: weak proof | |
| 12 | decimals of the series left out | caught | |
| 13 | `strays` asked of a miss too | caught | |
| 14 | `strays` asked over a hundred too (two edits) | caught | |
| 15 | `shortest` looks at misses only | caught | |
| 16 | `shortest` and `finds` look at misses only (two places) | caught | |
| 17 | `least` lost in `ask` when a percent is there | caught | |
| 18 | no decimal of a half, and no `strays`, for a fall (two places) | survived | c18 |
| 19 | `needsMore` asked of outcomes too | survived | c19 |
| 20 | `most`: a missing percent counts as reached | caught | |
| 21 | `hidden` tries to three only | caught | |
| 22 | `strays` ignored in a trend | survived | c22 |
| 23 | a miss not checked on its side | caught | |
| 24 | the size of the first level lost in `shown` | survived | none: no compared level can be under zero, since runs cannot |
| 25 | `hides` asks the first verdict only | caught | |
| 26 | `strays` asks the first verdict only | survived | c26 |

Correction to the count, from the table: ten survived (3, 5, 7, 8, 10, 18, 19, 22, 24, 26) and 16 were caught. Two of the ten change nothing.

## Runner-up

The strongest case for stopping at the first digits that give a decimal, as the code does: the levels stay short, and "+5.5%" is nearer to 5.519 than "+6%". It loses because the decision says the opposite, and because "91" replaces a level, 90.6, that a run holds.

## Right as it is

- **The side of the rule:** on 60,000 random inputs of things (6,528 refused at reading, mostly for negative runs), no written share or gap lies on the wrong side of a percent or a `least`. The only levels that read just under the limit are those the doc declares: a share held "as it is said", and points held with one decimal more.
- **What is written is found:** in the same run, who subtracts the written levels always finds the written difference.
- **The advice on digits:** on 60,000 random results of things, pairs, outcomes and trends with and without claims, each "write N" obeyed was accepted, and so was each "leave it out" met there. Finding 2 is what that run did not meet.
- **From zero and by `least`:** 0 to 4.96 under a `least` of 5 is a miss, "+4.96 ms"; 0 to 5.04 holds.
- **Speed:** never endless. 4 ms at worst in the random run; two things of 20,000 runs each, with 38 decimals, take 0.13 s.
- **Published and signed answers:** all the rows of `published.jsonl` and `drawn.jsonl` pass.
- **The advice for `most`** can now be followed: "leave it out" comes first.

## Not checked

- The linter, the long and the fuzz tests, and `faults.py` and `oracle.py` of the reviewer.
- Whether `published.jsonl` is a faithful copy of the results of monados.
- Random trends of several series with `most`: only the listed rows.
- The reader's side of a trend's claims: the check of the side of the rule ran on things alone.
- Each of the two commits alone: I ran only the second, with both in it.
- The prototype is a trial: its names, its order and its complexity were not reviewed.
`````
