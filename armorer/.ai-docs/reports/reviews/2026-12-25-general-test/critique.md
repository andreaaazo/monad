<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the general test, 2026-12-25: the briefs and the replies of the two critics

A part of `.ai-docs/reports/reviews/2026-12-25-general-test.md`, word for word, with the home folder written `~`.

## Brief of critic A

`````text
You are critic A of a change of the project Armorer, the design system in the folder `armorer/` of the repository. Work from the git worktree `~/Dev/monad/.claude/worktrees/result-general-test`, branch `test/read-the-claims-of-random-results`. Doc paths below are relative to `armorer/`.

The question: "Find what is wrong. Each finding with evidence anyone can rerun."

THE WORK: two commits of tests, to become two pull requests, one after the other. `8ed0a11c`, "try the schema and the reader on random results", over `351ce23e` (main): it makes 8,000 random results at each run, from a start drawn at random, and wants the JSON schema and the Go reader of a result to agree on each. `a219cd93`, "read the claims of random results", over it: it judges the same random results with `Judge()`, works out by itself what is true, and reads what the verdict says against that. No code that ships changes. Read them with `git show 8ed0a11c -- armorer/results armorer/.ai-docs/code` and `git show a219cd93 -- armorer/results armorer/.ai-docs/code`. The code under test (`internal/result/`, `results/result.schema.json`) is reviewed already: it is the base, not the work to judge, unless you find it says something false.

WHAT WAS AGREED: piece 6 of the section "Plan" of `.ai-docs/reports/designs/2026-12-24-result-contract-2.md` (with its Goals and "Tests"): a general test on random results that must stop a false verdict and must not repeat the rules of the code. Then, decided by a session that the user delegated: the piece is cut in two, each green alone; the starts are random at each run, on two conditions: a red gives the start, the exact command that does it again, and says that the fault may be older than the change; and a fixed list, `results/testdata/found.jsonl`, is tried at each run and takes each result that finds a real fault. Does the change do what was agreed, no less and no more? What was decided is decided: attack it only with new evidence.

READ FIRST: `CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/README.md`, `.ai-docs/critique.md`, `.claude/skills/revisiona/checklist.md`, "Design characteristics" of `README.md`.

YOUR BAR: `.ai-docs/principles.md`; the "Scale of gravity" of the checklist, whose words you use for each gravity; the ADRs in force of the paths touched (register `.ai-docs/decisions/README.md`; among them 0011, 0110, 0111, 0112, 0118, 0119); and these sections of the checklist, the first half by its table "The two halves": "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update", "Design system". Another critic has the other half (services, security, dependencies, tests, what is seen), and with it the question whether the test repeats the rules of the code: do not spend time there.

WHERE TO LOOK HARDEST: this test runs in the job `Test` of everyone's pull request, with results that nobody has seen before, for years.
- **Time.** What it costs in that job, with the flags that the job really uses (follow `task test:unit` from `../.github/workflows/ci.yml` and `Taskfile.yml` down to the last script), on a runner with few cores; how it grows; what the slowest random result costs; what happens to memory. Measure, do not guess.
- **Stability.** Can it go red with nothing wrong? Every check of the test itself that some rare random result, or some rare run, breaks: a count of what must be reached that a run can miss by chance (work out the odds from the real frequencies, over thousands of runs, and say how you did), a rounding of a float, an order of a map, two tests in parallel that share something, a result that the generator makes and that is neither right nor wrong. Run it many times on fresh starts within the cap below, and report each red whole.
- **What a red tells who meets it.** Plant a fault in a copy, read the red as someone who works on another part of the repository and does not know this one: can they tell in a minute that it is not theirs, do the same results again with the command printed there, and know what to do next? What if the start is given but the file of the generator has changed since? What does the command do as it is printed, from the folder it names, under `-race`, through `task`? What does Go itself keep or print for a failing fuzz seed, and does it mislead?
- **The way back**, and what each of the two pull requests leaves if the other is reverted.

THE FIDELITY OF THE DOCS TOO: read the doc of each path first (`.ai-docs/code/results.md`, `.ai-docs/code/internal/result.md`), write what each says the change does, then find where the code does otherwise, and which doc of the project the change made false and left alone.

The reports `.ai-docs/reports/reviews/2026-12-25-implementation-random-results.md` and `.ai-docs/reports/reviews/2026-12-25-implementation-general-test.md`, with their folders, are the author's own account. Open them only after your own findings are written, to check whether what they claim is true; say in your reply that you did so and when.

RULES. Change nothing in the worktree: no write, no commit, no checkout, no stash there. For trials make your own copy, by `git archive a219cd93 armorer tools | tar -x -C <dir>`, under `~/.claude/jobs/4c8f8c6a/tmp/p11/a` (it exists, empty). The machine is shared and has stopped twice for memory: one command at a time, nothing in parallel, and EVERY trial, loop or test starts with a cap, word for word: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice -n 15 <command>`; exit 137 or 124 means the input broke it, not to try again. Only the quick unit tests of `./internal/result` and `./results`, from `armorer/` of the copy: `GOMAXPROCS=3 GOCACHE=~/.claude/jobs/4c8f8c6a/tmp/gocache <the cap> ~/.local/share/mise/installs/go/1.27.5/bin/go test -count=1 -p 2 -timeout 60s ./internal/result ./results`; to repeat them, build the test once with `go test -c` and loop over it, at most two minutes for each loop and ten minutes in all; never `-fuzz`, never a long test. Never empty the Go cache. In a copy use `/usr/bin/python3 -B -I`, since the python of mise refuses to start there. No `WebFetch`, no agent of your own. Never read `../assets/`. Never open `apca-w3` or anything of `Myndex/SAPC-APCA`. A file key of Figma that you meet is never repeated in your reply.

REPLY with: the findings, the most serious first, each with its number, `file:line`, what breaks in practice and for whom, the command or the source that shows it, the fix you would make with the lines it costs (a piece has a limit of 1,000 lines to read, tests included, documents and data not: the first stands at 914, the second at 883), its gravity by the "Scale of gravity", how sure you are (verified, reproduced, inferred), and what would refute it; then your measures of time and stability in a table; then what is right as it is, in a few lines; then what you did not check. No finding for its own sake.
`````

## Reply of critic A

`````text
- Given: the two commits, the agreement on piece 6, the bar and the caps. Not given: any verdict of the author. I opened the two implementation reports and their folders only after my own findings and measures were done. What they changed is under "The author's reports".
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.
- Copy: `~/.claude/jobs/4c8f8c6a/tmp/p11/a`. The planted faults were put back there. The worktree is untouched (`git status --short` is empty).

**Outcome: no blocking finding and one important one. By the scale: "ready with fixes".** No false red in 3.5 million verdict results.

## Findings

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **A fault that never ends gives a red with no start, no command and no result.** | important | below | reproduced | a timed-out run that prints `RESULTS_START` |
| 2 | The red leaves out two things its reader needs: the start is good only for the same `random_test.go`, and how to tell whether the fault is older. | minor | below | reproduced, first half | a line of the red that says either |
| 3 | A result that stops the program is not printed, yet the red asks to add it to `found.jsonl`. | minor | below | reproduced | a panic red that shows the JSON |
| 4 | The doc's second way "to look for longer" does nothing the second time: Go answers from its cache. | minor | below | reproduced | a second plain run that is not `(cached)` |
| 5 | `found.jsonl` is described as random results that found a fault. No line comes from a real fault, and nine were typed by hand. | minor | below | verified | the generator making "B unit filled" |
| 6 | A setup failure prints the advice for a random fault. | minor | below | reproduced | - |

### 1. A fault that never ends loses the start (`results/random_test.go:64-71`)

- **Cause.** The start is printed by `f.Cleanup`. When the time limit of `go test` stops the program, no cleanup runs.
- **Trial with one character.** I changed `< 0` to `<= 0` at `internal/result/judge.go:141`. `shortest()` (`internal/result/claim.go`) then loops for ever.
  - `go test -count=1 -timeout 30s -run '^Fuzz' ./results` ends with `panic: test timed out after 30s`, names `FuzzEveryWordIsTrue/seed#6284` and `seed#910`, and prints no start.
- **Trial with a planted endless loop in `compare`.** The log is 126,421 lines and 8.6 MB, and `grep RESULTS_START` finds nothing.
- **What breaks.** `seed#6284` means nothing without the start, and the bytes show only as pointers. The result is lost, and the next run draws others. This is the case that random starts exist for: a rare old fault in someone else's pull request.
- **It misses the agreed condition** that a red gives the start and the exact command.
- **It takes long to show.** `tools/checks/scripts/go/test` passes only `-count=1 -shuffle=on`, so Go's default limit of 10 minutes applies, inside a job limit of 15 (`ci.yml`, job `Test`). If the job limit comes first, there is not even a dump (inferred).
- **It is not exotic.** The author's own `source/faults.txt` has 41 lines that say "never ends".
- **Why not blocking.** The code of today showed no such loop in 3.5 million results, and the fix is one line.
- **Fix, 1 line in the first commit (914 to 915).** Before `f.Cleanup`, write the command to `os.Stderr` at once:
  `fmt.Fprintf(os.Stderr, "%s=%d go test -run '^%s$' ./results\n", startAgain, start, f.Name())`
  - Tried: a green run still prints only `ok`, and the hang then prints both commands above the panic. I did not run the lint on it.
  - A `-timeout` in the shared script would shorten the wait, but that is another change.

### 2. What the red leaves out (`results/random_test.go:66-69`)

- `.ai-docs/code/results.md:176-177` says that the start is good for one version of `random_test.go`. The red does not say it, and who meets the red is not sent to that doc.
- Trial: a planted fault, then one more choice drawn first in `result()`, with the same start. A different set of seeds failed: `seed#7532` was red before and not after. With a rare fault the command can come out green and look like a flake.
- This can happen with no edit by the person: CI tests the merge with main, while their branch may hold an older generator (inferred).
- "May be older than this change" gives no way to find out. Running the same command on main answers it.
- Fix, about 2 lines: "They are the same only with the random_test.go of this run. If the command fails on main too, the fault is not of this change."

### 3. A panic hides its result (`results/truth_test.go:59-68`, `results/agree_test.go:320-339`)

- With `panic("planted")` in `compare`, the red gives the seed, the start and the stack, but not the JSON. No command prints it, so the reader must write code to fill `found.jsonl`.
- In an ordinary red the same JSON is printed once for each false text, two or three times over. A sign turned everywhere gives 7,486 lines and 2.2 MB.
- Fix, 2 lines: `t.Logf("%s", whole)` once at the top of `checkTexts` and of `agrees`, and drop it from the two `Errorf`. Tried in `checkTexts`: the panic red shows the result, and the green run takes 0.68 s and 126 MB.

### 4. The cache answers the second run (`.ai-docs/code/results.md:182-184`)

- The doc offers "the same test again and again, each time with other results".
- `go test -run '^Fuzz' ./results`, run twice, gives `ok ... 2.191s`, then `ok ... (cached)`.
- CI and `task test:unit` are safe, since they pass `-count=1`.
- Fix: add `-count=1` to the doc, no line of code.

### 5. What `found.jsonl` holds

- `random_test.go:74-75` says "one line for each random result that found a fault", and the table of `.ai-docs/code/results.md:35` says "the random results that found a fault".
- All 54 lines come from planted faults, as `results.md:179` admits further down.
- Nine have a `measure` that the generator cannot type: "B unit filled", "C few values", "N same name and said", "A ends of four", "D least", "E pair", "F both limits", "K near ten", "U unit".
- For who works there, a planted case cannot be told from a real escape once real ones arrive.
- Fix: the words "results that a fault, planted or real, was seen on" in the comment and the table, no line more.

### 6. A setup failure sends to the wrong place

- With `result.schema.json` out of reach, the red says `open result.schema.json: no such file or directory`, then "The fix adds the result that failed to testdata/found.jsonl". No result was tried.
- The true cause stands just above, so it costs little.
- Fix, 1 line: register the cleanup after the setup, or say "if a seed failed". It can go with 2.

## Time and memory

The job runs `task test:unit`, then `armorer:test:unit`, then `tools/checks/scripts/go/test`, then `go test -count=1 -shuffle=on ./...`. It uses no `-race` and no `-timeout`. The machine was shared, so times are upper readings.

| Measure | Wall | CPU, user | Peak memory |
| --- | --- | --- | --- |
| both random tests, 3 cores | 1.8 s | 5.2 s | 154 MB |
| `FuzzSchemaAndReaderAgree` alone, 3 cores | 1.4 s | 3.9 s | 157 MB |
| `FuzzEveryWordIsTrue` alone, 3 cores | 0.5 s | 1.4 s | 125 MB |
| the `Test*` of `results`, 3 cores | 3.3 s | 9.5 s | 28 MB |
| whole `results`, 1 / 2 / 4 cores | 14.4 / 8.4 / 5.4 s | 14 / 16 / 20 s | about 162 MB |
| `-race`, by hand: Schema / Every, 3 cores | 13.1 / 6.4 s | 34 / 15 s | 2.6 / 2.4 GB |
| slowest single result, on a busy machine | 49 ms (verdict), 15 ms (agreement) | - | - |

- The cost grows with the number of results. The doc's "about a second, and the general test another" is fair.
- The memory is that of 8,000 parallel subtests waiting together. It is harmless in the job. Under `-race` it takes 2.6 GB, which is worth a line in the doc if anyone ever adds that flag. 8,200 results under `-race` passed too.

## Stability

| Trial | Results tried | False reds |
| --- | --- | --- |
| both tests as shipped, 53 runs on fresh starts | 424,000 each | 0 |
| the general test, direct loop, two rounds | 1,840,511 + 1,300,776 | 0 |
| schema against reader, direct loop | 475,527 | 0 |
| schema against reader under `-race`, repeated for two minutes, then both tests four times | not counted | 0, no data race |

- **What zero proves.** By the rule of three, at 95%, a false red is under about 0.7% of runs for the general test (3.57 million results) and about 2.7% for the agreement (0.9 million). It does not prove never.
- **A count missed by chance.** I took the mean of each count over the 53 runs and the Poisson odds of none, e^-mean. A run of 8,000 cannot realistically miss any:

| Rarest names | Mean in a run | Least seen | Odds of none |
| --- | --- | --- | --- |
| a share with a decimal | 21.1 | 8 | 7e-10 |
| a pair with a run too many | 28.4 | 14 | 5e-13 |
| most refused | 48.7 | 34 | 7e-22 |
| a name that nobody can tell | 54.4 | 41 | 2e-24 |

- One red that I met was my own: I had started the test binary from the wrong folder. It is where finding 6 comes from.

## Runner-up: the same 8,000 results each time

- Its strongest case is finding 1. With fixed results a hang is done again from `seed#6284` alone, and no red ever lands on someone else's work.
- The random starts were decided, and I found no evidence against them once the start is printed first.

## Right as it is

- **The printed command works.** From `armorer/` it gave the same kind of failures on the same start, and a value that is no number is refused by name. Through `task`, the variable should pass in the environment (inferred).
- **Go prints nothing that misleads** in an ordinary run: "Failing input written to" and "To re-run" come only with `-fuzz` (`testing/fuzz.go` of Go 1.27.5, lines 374-376).
- **A panic still prints the start,** since Go runs the cleanups of the parent then.
- **Numbers and order.** The test compares exact fractions. The floats only make the text of the runs.
- **The way back.** `8ed0a11c` alone builds, passes and vets. Reverting `a219cd93` gives that tree back. Reverting the first alone would break the second, so the order is last first, as the design and the report say.
- **The agreement.** The cut in two, the random starts, the fixed list and the message are all there. Finding 1 is the one gap. No code that ships changes, so nothing touches ADR 0011 or a published interface: a two-way door.
- **My half of the checklist** (configuration, state, start, update, design system): nothing kept, deployed or drawn changes.

## The author's reports, opened last

- "A red tells who meets it the start, the exact command" is listed as agreed and marked done (point 4 of the random-results report). It is false for faults that never end, though `faults.py` has a branch for them. Neither report names the gap.
- "Its red prints the start", under "Checks" of both, has the same exception.
- "392,000 results, nothing false" agrees with my larger count. The times agree with mine.
- That the list starts from planted faults was agreed, so finding 5 is about the words only.

## Not checked

- Whether the test repeats the rules of the code, and the mutation counts: the other critic's half.
- A real CI runner, `task test:unit` from end to end, the lint on my fixes, and any run with `-fuzz`.
- That each of the 54 lines falls on the fault it is named after.
- The drafts of pieces 7 to 9 laid over this test.
`````

## Brief of critic B

`````text
You are critic B of a change of the project Armorer, the design system in the folder `armorer/` of the repository. Work from the git worktree `~/Dev/monad/.claude/worktrees/result-general-test`, branch `test/read-the-claims-of-random-results`. Doc paths below are relative to `armorer/`.

The question: "Find what is wrong. Each finding with evidence anyone can rerun."

THE WORK: two commits of tests, to become two pull requests, one after the other. `8ed0a11c`, "try the schema and the reader on random results", over `351ce23e` (main): it makes 8,000 random results at each run, from a start drawn at random, and wants the JSON schema and the Go reader of a result to agree on each. `a219cd93`, "read the claims of random results", over it: it judges the same random results with `Judge()`, works out by itself what is true, and reads what the verdict says against that. No code that ships changes. Read them with `git show 8ed0a11c -- armorer/results armorer/.ai-docs/code` and `git show a219cd93 -- armorer/results armorer/.ai-docs/code`. The code under test (`internal/result/`, `results/result.schema.json`) is reviewed already: it is the base, not the work to judge, unless you find it says something false.

WHAT WAS AGREED: piece 6 of the section "Plan" of `.ai-docs/reports/designs/2026-12-24-result-contract-2.md` (with its Goals and "Tests"): a general test on random results that must stop a false verdict and must not repeat the rules of the code. Then, decided by a session that the user delegated: the piece is cut in two, each green alone; the starts are random at each run; a fixed list, `results/testdata/found.jsonl`, is tried at each run. What was decided is decided: attack it only with new evidence.

READ FIRST: `CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/README.md`, `.ai-docs/critique.md`, `.claude/skills/revisiona/checklist.md`, "Design characteristics" of `README.md`.

YOUR BAR: `.ai-docs/principles.md`; the "Scale of gravity" of the checklist, whose words you use for each gravity; the ADRs in force of the paths touched (register `.ai-docs/decisions/README.md`; among them 0011, 0110, 0111, 0112, 0118, 0119); and these sections of the checklist, the second half by its table "The two halves": "Services", "Security", "Dependencies and cost", "Tests", "What is seen". Another critic has the other half, with the time that the test takes and whether it can go red with nothing wrong: do not spend time there.

WHERE TO LOOK HARDEST: does the test repeat the rules of the verdict, and so go wrong together with it?
- **Rule by rule.** For each thing that the test calls true (`results/truth_test.go`, `scan_test.go`, `levels_test.go`, and `breaks()` of `given_test.go`), say where it comes from: from arithmetic and from what a reader of the page can check; from an ADR or a doc; or from the code of `internal/result/` (`judge.go`, `digits.go`, `claim.go`, `ends.go`, `number.go`, `trend.go`, `words.go`), the same steps, the same constant, the same order, in other words. Put it in a table, with the lines of both sides. Read the contract first: `README.md` "A result as data", the descriptions of `results/result.schema.json`, ADRs 0110, 0111, 0112 and 0118, `.ai-docs/topics/design/data.md`; then the test; the code last.
- **Wrong together.** For each rule that comes from the code, find a result where the code and the test agree and a careful reader, with the numbers and the contract alone, would say they are both wrong; or show that there is none. Judge by hand at least fifteen results of your own, chosen where the rules are hardest: runs that touch, a median of an even number, a mean that never ends, a change exactly as large as the rule asks, a rule with a percent and a `least`, a first level of none, points of a percent, a trend with missing values and `most`, a pair, an outcome.
- **Rules changed on both sides.** Read a rule of the contract wrongly in one natural way (as "over" for "at least"), change the code so, and see whether the test falls. Do this for at least eight rules, in your copy, one at a time. Then plant at least eight small faults of a tired engineer in `internal/result/`, chosen by you, that no change of one word gives. Run only the random tests and the fixed list (`-run 'Fuzz|WasFound'`) on three starts far apart (`RESULTS_START=1000003`, `77000000`, `123456789`), then the whole of `./results ./internal/result`, and say what sees each. Do not open the author's scripts or lists of faults before you have planted yours.
- **What the generator never makes**, and so nobody will ever see: compare what it types with what the schema takes, member by member, and say which gap matters for a false claim.

THE FIDELITY OF THE DOCS TOO: read the doc of each path first (`.ai-docs/code/results.md`, "Random results", "The general test", "What no test holds"; `.ai-docs/code/internal/result.md`), write what they say, then find where the tests do otherwise.

The reports `.ai-docs/reports/reviews/2026-12-25-implementation-random-results.md` and `.ai-docs/reports/reviews/2026-12-25-implementation-general-test.md`, with their folders, are the author's own account. Open them only after your own findings are written, to check whether what they claim is true; say in your reply that you did so and when.

RULES. Change nothing in the worktree: no write, no commit, no checkout, no stash there. For trials make your own copy, by `git archive a219cd93 armorer | tar -x -C <dir>`, under `~/.claude/jobs/4c8f8c6a/tmp/p11/b` (it exists, empty). The machine is shared and has stopped twice for memory: one command at a time, nothing in parallel, and EVERY trial, loop or test starts with a cap, word for word: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice -n 15 <command>`; exit 137 or 124 means the input broke it, not to try again. Only the quick unit tests of `./internal/result` and `./results`, from `armorer/` of the copy: `GOMAXPROCS=3 GOCACHE=~/.claude/jobs/4c8f8c6a/tmp/gocache <the cap> ~/.local/share/mise/installs/go/1.27.5/bin/go test -count=1 -p 2 -timeout 60s ./internal/result ./results`; never `-fuzz`, never a long test. Never empty the Go cache. In a copy use `/usr/bin/python3 -B -I`, since the python of mise refuses to start there. No `WebFetch`, no agent of your own. Never read `../assets/`. Never open `apca-w3` or anything of `Myndex/SAPC-APCA`. A file key of Figma that you meet is never repeated in your reply.

REPLY with: the findings, the most serious first, each with its number, `file:line`, what breaks in practice and for whom, the command or the source that shows it, the fix you would make with the lines it costs (a piece has a limit of 1,000 lines to read, tests included, documents and data not: the first stands at 914, the second at 883), its gravity by the "Scale of gravity", how sure you are (verified, reproduced, inferred), and what would refute it; then the table of the rules with where each comes from; then the table of the faults you planted, each with its result; then what is right as it is, in a few lines; then what you did not check. No finding for its own sake.
`````

## Reply of critic B

`````text
- Given: the two commits, the design, the docs and ADRs of the brief, the checklist. Not given: any verdict of the author. I opened the two author reports, their folders and `faults.txt` only after my results were judged, my faults planted and my fixes tried.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.
- One slip of mine: my first two batches of faults ran at the same time for a few minutes, because the shell moved the first to the background. I stopped both, threw their results away and ran everything again one at a time. The memory cap was always on. The worktree is unchanged.
- Copy: `~/.claude/jobs/4c8f8c6a/tmp/p11/b`. `tools/plant.py` holds the last batch of faults, and `tools/plant1.out`, `plant.out` and `fixed.out` hold results. `tools/fix.py` holds the fixes, and `tools/hand*.py` the results judged by hand.

**Outcome: nothing blocking. Four important findings on the work, one important on the base, three minor. On 42 of the 51 results I judged by hand the contract settles the answer, and code and test are right on all 42. In six the contract itself is unclear (5, 6, and the row "most" of the rules). In three it is silent on the number a group needs or on whether a lone run counts.**

## Findings

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **Three false verdicts pass every test, random and listed.** The generator types a percent of 2.3 to 100 only, with one decimal, and a `least` with two (`random_test.go:393-398`). The schema takes both from 1e-12 to under 1e15. No listed case has a percent over 100 or under 1, nor a `least` of three decimals. | important | Three faults, each with `./results ./internal/result` GREEN and 0 falls on three starts. (a) A percent over 100 is taken as 100: with 150 asked, 10 to 22 would hold. (b) A percent under 1 is read as a fraction: 0.5 becomes 50%. (c) `least` is rounded to two decimals: 0.005 becomes 0.01. | reproduced | a test red on any of the three |
| 2 | **A refusal of digits is believed, not checked.** `levels_test.go:184-186` does `continue` when `Judge()` refuses a number of decimals. `obeys()` (`:234`) skips its check when the data types `digits`. `hopeless()` (`:243`) asks `Judge()` itself. So a reading that refuses honest digits passes. `results.md` says each refusal is wanted "to be right", and that the test "never asks the reading what is true". | important | "Typed digits more than computed are refused, write N": 0, 0, 0 random falls, though only the listed cases see it. "What holds as a share is asked with one digit more": 0, 0, 0, the same. | reproduced | either fault red on `-run 'Fuzz\|WasFound'` |
| 3 | **The limit of ADR 0111 is loose by half a point.** `scan_test.go:110` accepts the unit from a share of 99%. The rule is "while it rounds under 100", so 99.4% must be "+99%". `results.md` says "a share where there is one under 100%". | important | "From 99% in the unit": 0, 0, 1 falls. With the fix: 27, 27, 26. The listed cases see it. | reproduced | a case where a correct "+99%" must be told in the unit |
| 4 | **A reading that never ends goes red without its start.** `addRandomResults` prints the start in a `Cleanup` (`random_test.go:64`), which a time limit never reaches. The run is random, so whoever meets it in CI cannot do it again. `results.md` says "A red says what to do". The design already names a fault where "the program never ends". A plain panic does print the start. | important | `<=` for `<` at `judge.go:141`, with no `RESULTS_START`: `panic: test timed out`, `grep -c RESULTS_START` gives 0. | reproduced | the start in that output |
| 5 | **Base, not this work: the published contract and the verdict differ on runs that touch.** Schema, `rule/apart`: "No value of one passes a value of the other". README line 448 says the same of a trend. 12 does not pass 12, so 10, 11, 12 against 12, 13, 14 should hold. Code (`number.go:26`) and test (`truth_test.go:281`) both say "Not clear". The signed sentence "No run of one is as fast" and a listed case ("whose last value touches a first one") show that the strict reading is meant, so the words are wrong. | important | hand results 01 and 17 | reproduced; which side is meant is inferred | a sentence of the contract that says equal values mix |
| 6 | **Base: "a value written as 0" does not say which values.** Runs 0.4, 5, 5 against 9, 9, 9 with `digits` 0 are judged, "+80%". Code (`digits.go:69-78`) and test (`levels_test.go:295-303`) both look at the levels alone for `things`. Nothing false is said today. When a page writes each run, 0.4 could read as 0. | minor | hand result 50 | reproduced; the harm is inferred | a doc that gives runs decimals of their own |
| 7 | **"What no test holds" leaves out what the generator never types.** It says the listed cases see each change that the random results miss. Finding 1 shows that is false. It also does not name ends over four, groups over ten runs, or a percent with two decimals. | minor | faults F25, F26 and F28: 0 random falls, listed cases red | reproduced | those names in the section |
| 8 | **The order that leads and the search for the digits of a share are the code's own steps.** `truth_test.go:293` has the list and the loop of `judge.go:112`. `astray()` (`levels_test.go:152`) is `shortest()` of `claim.go:76`. Neither rule is in the README or the schema. Both are right by the docs of the path, so nothing false follows, but a wrong order would be wrong in both. | minor | the table below | verified | a source for the order outside the code and its doc |

**Fixes, each tried in my copy**

- **1:** in `rule()`, `from.size(10, 10, 5, 2.3, 12.5, 100, 150, 0.25)` written with 2 decimals, and 0.005 among the `least`, written with 4. Three lines change, none are added.
  - Also three lines in `found.jsonl`, which count as data: 10 to 22 with percent 150; 1000 to 1010 with percent 0.5; 1 to 1.007 with `least` 0.005. The random part alone sees (c) on two starts of three, so the lines are needed.
  - With them each fault is red on every start, and the code of today is green.
- **2:** five lines in place of the bare `continue`:

  ```go
  would := whole.reads(facts, "")
  would.hides(digits)
  would.subtracts(reading, digits)
  texts[0].says(would.fault != "", "%d of them would do, and are refused", digits)

  ```

  The first fault then falls on over 3,000 results a start, the second on 1, 1, 3.
- **3:** `rounded(found.part, 0).Cmp(big.NewRat(100, 1)) >= 0`. One line changes.
- **1 to 3 raise no false alarm:** the code of today stays green on five starts (1000003, 77000000, 123456789, 5000000, 9000000), 40,000 results. Fixes 1 and 3 were tried together, 2 alone.
- **4:** `fmt.Fprintf(os.Stdout, "%s=%d\n", startAgain, start)` before the seeds are added. Two lines, in the first pull request. The start then stands on the first line of the timed-out output. The lint was not run on it.
- **5:** "reaches" for "passes" in the schema and the README, about three lines. It belongs in a change of its own, since these two are tests alone.
- **6:** one sentence of the contract, for the piece that writes the levels.
- **7:** two lines of the doc.
- **8:** say in `results.md` that these two come from the reading's doc.
- **Size:** the first stays near 916 lines of 1,000 and the second near 888.

## Where each rule comes from

| Rule | Test | Code | Comes from | Wrong together? |
| --- | --- | --- | --- | --- |
| median, mean | `truth_test.go:70-84` | `number.go:47-67` | arithmetic, written another way | none found |
| an outcome's level is a median | `truth_test.go:81` | `number.go:57` | the code: the contract names no statistic for it | no harm: no verdict reads it |
| runs apart | `truth_test.go:272-282` | `number.go:25-28` | the contract, by another method (every pair) | yes, on equal values: finding 5 |
| at least a percent and a `least` | `truth_test.go:284-287` | `judge.go:239-260` | schema, ADRs 0110 and 0119; two limits against one larger limit | none |
| from none, no percent | `truth_test.go:138`, `:286` | `judge.go:240` | arithmetic, and the doc of the path | none |
| one run, missing | `truth_test.go:130`, `:144` | `judge.go:125`, `:137` | names from `data.md`; "either has one" from the code's doc | none; the contract does not say it |
| which verdict leads | `truth_test.go:293-304` | `judge.go:111-121` | the code: same list, same loop | cannot be told: finding 8 |
| ends of a trend, missing values passed over | `truth_test.go:122-127` | `ends.go:68-76` | README, schema, ADR 0112 | none |
| "most" | `levels_test.go:163-173` | `ends.go:36-64` | README, nearly the code's form | a first series from none (0 to 9) beside one from 1 to 5 passes in both. README exempts only the other series from none. A sensible reader agrees with the code |
| two groups, wider than each | `levels_test.go:35-46` | `judge.go:213-236` | schema, by another search | none |
| three runs in a group | `levels_test.go:21` | `judge.go:34` | the code and the design: neither README nor schema says it | 1, 1.1 against five runs near 5 is refused in both; the refusal says why |
| pairs, second less first | `truth_test.go:194-200` | `judge.go:171-180` | README | none |
| share or unit, under 100 | `scan_test.go:43-52`, `:103-111` | `digits.go:201-215` | ADR 0111 | test looser than the rule: finding 3 |
| a miss told as the larger limit | `scan_test.go:49-51` | `judge.go:257` | the code's doc, same comparison | none false: each number is true |
| more than six letters leaves the claim | `scan_test.go:73-79` | `claim.go:14`, `:44` | ADR 0111 | none |
| points for % | `scan_test.go:100` | `claim.go:62-67` | ADR 0111, a wider pattern | none |
| commas, sign | `scan_test.go:37`, `:139` | `number.go:122-135` | what a reader sees | none |
| who subtracts finds it | `levels_test.go:137-147`, `:318-355` | `digits.go:41-64` | README and ADR 0111, own arithmetic; the half and the twentieth of slack from the code's doc | none found |
| the digits a share needs | `levels_test.go:152-159` | `claim.go:76-91`, `digits.go:184-197` | the code: same loop | none found |
| four digits; one more than the runs | `levels_test.go:20`, `:179` | `digits.go:15`, `:159` | four from the schema; one more from `data.md` | none |
| a refusal of digits is right | `levels_test.go:243-259` | `digits.go:92-107` | the code itself, called again | yes: finding 2 |
| names, unit, pairs, series, claims | `given_test.go:107-184` | `read.go`, `words.go`, `trend.go` | README, written another way | none found; read only |

Judged by hand: 51 results. They cover runs that touch (01, 17, 38); even medians (02, 57); means that never end (03, 58); exactly 10% up, down and in points (04, 05, 11); percent with `least` (06 to 08); from and to none (09, 10); trends with missing values and "most" (13 to 16); pairs (18, 19); outcomes (20 to 23, 57); 99.2, 99.4, 99.5 and 99.7% (27, 28, 55, 56); percents over 100 and under 1 (25, 26, 40, 41, 52 to 54).

## Faults I planted

Falls of `FuzzEveryWordIsTrue` on starts 1000003, 77000000, 123456789; then whether the whole suite sees it.

**Rules of the contract read wrongly**

| Fault | Random | Whole |
| --- | --- | --- |
| "over" for "at least" | never ends, stopped by the time limit on all three | seen |
| runs that touch are apart | 122, 135, 149 | seen |
| percent of the second level | 653, 698, 681 | seen |
| percent or `least` is enough | 96, 91, 85 | seen |
| even median is the lower middle | 449, 504, 479 | seen |
| "most" in the unit or in percent | 18, 16, 17 | seen |
| "most" in the unit alone | 8, 8, 5 | seen |
| ends count marks, not values | 121, 111, 124 | seen |
| under 100 before rounding | 8, 6, 5 | seen |
| **from 99% in the unit** | **0, 0, 1** | listed cases |
| six letters is a long unit | 148, 139, 142 | seen |
| a cut as wide as a group | 9, 12, 17 | seen |
| two runs make a group | 27, 20, 26 | seen |
| one run only when both have one | 52, 43, 61 | seen |
| too little leads before mixed | 22, 31, 18 | seen |
| pairs, first less second | 332, 355, 343 | seen |
| a percent of a share is points | 15, 16, 15 | seen |
| from none, a percent is never reached | 56, 39, 55 | seen |
| **a percent under 1 is a fraction** | **0, 0, 0** | **GREEN** |

**Slips of a tired engineer**

| Fault | Random | Whole |
| --- | --- | --- |
| **a percent over 100 taken as 100** | **0, 0, 0** | **GREEN** |
| **`least` rounded to two decimals** | **0, 0, 0** | **GREEN** |
| **typed digits more than computed refused** | **0, 0, 0** | listed cases |
| **a share that holds asked with a digit more** | **0, 0, 0** | listed cases |
| percent rounded to a tenth | 0, 0, 0 | listed cases |
| four values at an end at most | 0, 0, 0 | listed cases |
| level of the first ten runs alone | 0, 0, 0 | listed cases |
| typed digits fewer than computed refused | 2, 2, 4 | seen |
| typed digits that hide are silently computed | 813, 829, 865 | seen |
| typed digits that hide silently grow | 827, 871, 890 | seen |
| typed digits ignored | 1007, 1036, 1042 | seen |
| "most" compares claimed series alone | 23, 31, 21 | seen |
| "most" skips what does not hold | 15, 18, 14 | seen |
| what hides, first verdict alone | 61, 58, 79 | seen |
| mean of the runs that differ | 440, 452, 428 | seen |
| one comma alone | 9, 3, 3 | seen |
| each thing against the one before | 350, 338, 364 | seen |
| a trend forgets its `least` | 5, 6, 10 | seen |
| a mean by floats | 373, 368, 388 | seen |
| too little over 100% said as holds | 5, 4, 9 | seen |
| an outcome has the mean | 221, 227, 219 | seen |
| one run says its difference | 201, 170, 219 | seen |
| verdicts sorted by size | 244, 210, 227 | seen |
| a miss written with no decimal | 30, 37, 39 | seen |

One more, which refused typed digits by the runs of the first group, stopped the program by a mistake of mine and is not counted.

## What the generator never makes

- **Matters for a false claim:** a percent over 100, under 2.3 or with two decimals, and a `least` with three (finding 1).
- **Matters, but the listed cases hold it:** `ends` over 4, groups over 10 runs.
- **Matters little:** runs of more than five decimals or with an exponent; the units ns, min, h, d, day, month.
- **Read by no verdict yet:** `source`, a mark's short form, `said` or `code` of a series beyond names.

## Runner-up

Fixed seeds, the design's first choice. The strongest case is finding 4: with fixed seeds a run that never ends can always be done again. Two lines remove that advantage, so I have no new evidence against the decision.

## The author's account, read last

- **What agrees:** its table of what survives agrees with mine where both tried the same thing. It says openly that code and test could be wrong together, and that this review should look.
- **What does not hold:** the doc's "The listed cases see each that changes what is read" is false for the three faults of finding 1. "Never asks the reading what is true" is false for refusals (finding 2).
- **What it had seen in part:** the report names "near a hundred" among what random results meet too rarely. The cause is the check itself, not rarity.

## Right as it is

- Levels, sign, difference, ends and pairs are worked out from the numbers, by other steps than the code.
- `subtracts()` is real independent work: every fault that ignored or silently changed typed digits fell on hundreds of results.
- `apart()` in the test compares every pair and cannot share a slip with the code's max and min.
- `breaks()` follows the README, and the comparison goes both ways.
- Services, Security, Dependencies, What is seen: no surface, no new dependency, nothing drawn. `RESULTS_START` is parsed strictly and reaches nothing that ships.

## Not checked

- Time taken and false reds: the other half. I saw no false alarm on the starts above.
- Mutations of the reader's words and of the schema, and the author's `faults.py`, which I did not rerun.
- The lint on my fixes.
- Whether the drafts of pieces 7 to 9 still lay over the test.
`````
