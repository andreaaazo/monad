<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the general test, 2026-12-25

- Skill: /revisiona
- Commit: `8ed0a11c`, piece 6, and `a219cd93`, piece 6b, in the worktree `.claude/worktrees/result-general-test`, over `351ce23e`. The corrected commits stand on `0bd82f3e`, the default branch.
- Reviews: `.ai-docs/reports/reviews/2026-12-25-implementation-random-results.md` and `.ai-docs/reports/reviews/2026-12-25-implementation-general-test.md`, the two halves of the increment 6 of `.ai-docs/reports/designs/2026-12-24-result-contract-2.md`.
- Answers: given by the session manager-sessioni-claude, to which the user delegated the decisions.

The author of the work and of this review are the same session: what is independent here is the two critics, who had none of the talk before. The fixes were made in this run, inside the two commits, "try the schema and the reader on random results" and "read the claims of random results", so the commits above are no longer those that ship.

Words used here: a *start* is the number that a run draws its random results from. A *fault* is a change made in the code on purpose, to see whether a test falls. The *listed cases* are those of `internal/result/testdata/` and `results/testdata/`, written by hand.

## Verdict

- **Ready, both, as the commits stand now.** No finding stands without its fix or its answer. As they were read they were "ready with fixes": six findings were important, none blocking.
- No false verdict was found in the code. What was weak is the test: three false verdicts passed it and every other test, it believed the refusals of decimals, and a fault that never ends took its start away.
- Level: full, that of the change: a test with random starts reaches every pull request, and 6b answers for what a page will claim. First review of this work.

The two questions asked of this review:

- **Does the test repeat the rules of the verdict, and so err with it?** In one place it did, and it is closed: a refusal of decimals was believed (finding 2). In two it takes the same steps as the code, and says so now: which verdict leads, and the digits of a share (finding 8). Levels, differences, ends, "most", pairs, groups and the rule are worked out by other steps, or from the contract. Of 51 results judged by hand from the contract alone, it settles 42, and code and test are right on all 42.
- **Is it steady and fast with starts that are always new?** Yes. In 3.5 million verdicts and 0.9 million comparisons of the schema with the reader, on the form as read, no red was false; nor in 304,000 of each on the corrected form. Both random tests take 1.7 to 2.4 s on a loaded machine, and the whole of `results` 5 to 8 s; `tokens` is still the slowest, 16 s.

## Findings

"Tried" means in a scratch copy. The numbers of lines are those of the reviewed commits.

1. **Three false verdicts pass every test, random and listed** (`results/random_test.go:393-398`).
   - A percent over 100 taken as 100, so that 10 to 22 holds where 150% is asked. A percent under 1 read as a fraction, so that 0.5 is 50%. A `least` rounded to two decimals, so that 0.005 is 0.01.
   - The generator typed a percent from 2.3 to 100 with one decimal, and a `least` with two. The schema takes both from 1e-12 to 1e15. No listed case stood outside either.
   - Fix: the generator types 150% and 0.25%, with two decimals, and a `least` of 0.005. Four lines more in `found.jsonl`, one for each of the three and one for a percent rounded to a tenth.
   - Important. Reproduced. Found by critic B.

2. **A refusal of decimals was believed** (`results/levels_test.go:184-186`, `:234`, `:243`).
   - Where `Judge()` refused a number of decimals the test went on to the next, and `hopeless()` asked `Judge()` itself whether others would do. "Typed digits more than those computed are refused" passed 24,000 random results; the listed cases saw it.
   - Fix: `would()` works out from the numbers whether the levels say, with that many decimals, what is read with others: then who refuses them is wrong. `wouldAny()` takes the place of `hopeless()`. Both faults fall on random results alone now, the first on 3,217 of 8,000.
   - The critic's five lines close the loop alone. This closes the digits that the study types too.
   - Important. Reproduced. Found by critic B.

3. **A share was let into the unit from 99%, half a point too soon** (`results/scan_test.go:110`).
   - ADR 0111 says "while it rounds under 100": 99.4% is "+99%". Told in the unit, it passed two starts of three.
   - Fix: the share is rounded before it is compared. 27 results of 8,000 see the fault.
   - Important. Reproduced. Found by critic B.

4. **A fault that never ends took the start with it** (`results/random_test.go:64-71`).
   - The start was printed by `Cleanup`, which the time limit of `go test` never lets run. `<= 0` for `< 0` at `internal/result/judge.go:141` gave 40,262 lines and no start, so nobody could do those results again. It is the case that random starts are for, and one of the two conditions they were agreed on.
   - Fix: the command that does the results again is written before the first of them. A green run still prints `ok` alone.
   - Important. Reproduced. Found by both critics.

5. **A second figure in a text was looked at by no test** (`results/testdata/refused.jsonl`).
   - With the first figure alone looked for, at `internal/result/words.go:588`, "99 reads of 1,000" passed where the measure holds 99, and every test was green. It is older than this work, and the manager asked to close it here.
   - Fix: one row, "a second figure, after one of the measure". `TestReaderRefusesByName` and `TestRefusalSaysWhatWhereAndWhatToWrite` fall without it.
   - Important. Reproduced. Found by the author.

6. **The contract and the verdict say two things of equal values** (`results/result.schema.json:683`, `README.md:448`), in the default branch, not in this work.
   - The words ask that no value of one "passes" a value of the other. 12 does not pass 12, so 10, 11, 12 against 12, 13, 14 should hold, and it is "Not clear". The signed reading and a listed case want it so: the words are wrong, not the verdict.
   - Important. Reproduced. Found by critic B. An open point of `.ai-docs/code/internal/result.md`.
   - Question: who corrects the words, (a) piece 7, which writes "No run of one is as fast", (b) a change of its own after 6b, or (c) 6b, which would no longer be tests alone. Recommended: (a).
   - Answer: (a), by `manager-sessioni-claude` on the user's delegation, 2026-12-25. The row of piece 7 in `.ai-docs/code/results.md` has it, beside the point of finding 9.

7. **What a red says** (`results/random_test.go:64-71`, `results/truth_test.go:59-68`, `results/agree_test.go:320-339`). Minor. Reproduced. Found by critic A.
   - It did not say that the start is good only with the same `random_test.go`, nor how to tell whether the fault is older. It says both now: the same command on main answers.
   - A result that stops the program was not printed, and an ordinary one was printed for each of its false texts. It is written once, before it is read.
   - A schema that cannot be opened gave the advice for a random fault. It is read first now.

8. **What the docs said of the test was more than it did** (`.ai-docs/code/results.md`). Minor. Verified.
   - Two rules of the test have no source but the code and its doc: the order in which a verdict leads and the digits of a share. The doc says so. Found by critic B.
   - "The listed cases see each that changes what is read" was false for finding 1. The section names what the generator never writes. Found by critic B.
   - `found.jsonl` was "the random results that found a fault": all come from planted faults, and some are typed by hand. Found by critic A.
   - "The same test again and again" gave the answer of Go's cache: it says `-count=1`. Found by critic A.
   - What `-fuzz` finds is left in `results/testdata/fuzz/`, as bytes whose meaning changes with the generator: it says to take the result into `found.jsonl` and the file away. Found by the author.

9. **What piece 7 decides had no line there** (`.ai-docs/code/results.md`, "The lines of each piece"). The mean of 10, 10, 10, 11 against 12, 12, 12, 13 is refused with "write 2" where whole levels would do. The row of piece 7 names it, and the open point says it is for that piece. Minor. Verified. Asked by the manager; found by the author.

10. **`texts()` only called `verdicts()`** (`results/truth_test.go`): taken out. Minor. Verified. Found by the author.

11. **"A value written as 0" does not say whose** (`internal/result/digits.go:69-78`), in the default branch, not in this work. Runs of 0.4, 5 and 5 pass with no decimal, since the levels alone are looked at. Nothing false is said today. An open point of `.ai-docs/code/internal/result.md`, for the piece that writes each run. Minor. Reproduced. Found by critic B.

### How the fixes were tried

- **The faults of the critics, planted again on two starts:** eight, the one that never ends among them, now in the script of the first half, `faults.py`. Each is seen by the random results alone, but the percent rounded to a tenth, which one start of the two sees. Eight lines more in `found.jsonl`, 62 now, and each falls on its fault with no random result beside it.
- **The whole round of the faults planted by hand,** 223 with these eight, since the generator changed, on start 1 and with no listed case: 5 do not build, 184 are seen, 34 are not. It is in `source/faults.txt`.
  - Six that the form before missed are seen now, and three that it saw, once or twice in 8,000, are missed: two of them fall on their line of the fixed list, and "the share is judged with twelve decimals" on the listed cases.
  - Of the 34, three change nothing that is said, as the report of the second half shows. The others fall on a listed case or on a line of the fixed list.
- **The red was read** on a plain fault, on one that stops the program and on one that never ends: the command stands first, and the result once.
- **No false alarm of the new checks:** 66 runs on fresh starts, 528,000 results.
- Not run again: the round of each word of the verdict and that of the reader, of the implementation reports. No check was made looser, and the listed cases did not change but for one row more.

### Corrections to the reports of the implementation

They are photos of their day, and stay as they are. What this review makes false in them:

- "A red tells who meets it the start" and "its red prints the start" were not true of a fault that never ends: finding 4.
- "One is a hole" is closed: finding 5.
- "Never asks the reading what is true" was not true of the refusals: finding 2.
- The lines to read are those below. In the text of the first pull request, "a red prints the command that does them again" is "each run prints the command that does them again, first of all".

### Lines to read

| | As read | Now | Why |
| --- | --- | --- | --- |
| Piece 6 | 914 | 923 | findings 4 and 7 |
| Piece 6b | 883 | 901 | findings 2 and 3 |

Tests alone, documents and data apart. Each is under 1,000.

### Proposals

They go to the one work on the skills, where the user is asked: the manager keeps the list. Nothing in the skills changed here.

| Proposal | Why | Answer |
| --- | --- | --- |
| P9, in `.claude/skills/implementa/SKILL.md`, "Write and prove": "A test whose input changes at each run writes how to do it again before it starts: a time limit lets it say nothing after." | finding 4 | on the list, waits for the user's yes |
| P10, the same place: "A test that works out what is true apart from the code never takes a refusal of the code as true: it works that out too." | finding 2; the first half had met it with the reader | on the list, waits for the user's yes |

## Doors

None is one-way. No code that ships changes. Blast radius: the job `Test` of each pull request of this repository. Each half goes back with a revert, the second first, since the second reads what the first brings.

## Since the last review

First review of these tests. `.ai-docs/reports/reviews/2026-12-25-result-verdict.md` read the verdict that they hold, and closed 21 faults that no test saw. Three more of that class are finding 1. Its answers, 948 listed ones, did not move.

## Checks

- **The fast checks and the unit tests** on each of the two corrected commits, over the default branch: all passed, `task check` and `task test:unit`, with `results` at 7 s and `tokens`, the slowest, at 15 to 16 s.
- **What the default branch gained** since: #348, of monados, and #350, tests of the scripts of `tools/`, which takes the network from the unit tests in Python. Nothing there decides on this work, whose tests are in Go and ask no network.

## Independent critique

- Level: full, by the rule above.
- Critic: `.claude/agents/critic.md`, twice: A with the first half of the checklist and the question of time and steadiness, B with the second and the question whether the test repeats the rules.
- Count A: 6 findings: 6 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 168,917 tokens, 25.6 minutes.
- Count B: 8 findings: 8 accepted, 0 rejected, 1 of them with a question to decide; 0 withdrawn. Cost: 223,129 tokens, 31.7 minutes.
- Author: findings 5, 9 and 10 and the last part of 8, written before any reply.
- The briefs and the replies, word for word: `.ai-docs/reports/reviews/2026-12-25-general-test/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 4 | the fault planted again: 40,262 lines, no start; with the fix it stands first | `bar:` P9 |
| A2 | Accepted: finding 7 | read | |
| A3 | Accepted: finding 7 | a `panic` planted: the result is there now | |
| A4 | Accepted: finding 8 | read | |
| A5 | Accepted: finding 8 | read | |
| A6 | Accepted: finding 7 | the schema taken away: one line, with no advice | |
| B1 | Accepted: finding 1 | the three faults planted again on two starts and on the list: seen | `held:` `.claude/skills/implementa/SKILL.md`, "Its fixtures … stand on both sides of each limit and sign it compares" |
| B2 | Accepted: finding 2, with a wider fix | both faults planted again: seen | `bar:` P10 |
| B3 | Accepted: finding 3 | planted again: 27 of 8,000 | `held:` the same line |
| B4 | Accepted: finding 4 | as A1 | as A1 |
| B5 | Accepted: finding 6 | the words read, and `mixed` of the signed reading | `held:` the same skill, "A rule written in two places is whole in both" |
| B6 | Accepted: finding 11 | read | |
| B7 | Accepted: finding 8 | the faults of finding 1 | |
| B8 | Accepted: finding 8 | the two loops read side by side | |

### Rebuttal

None was rejected.

## Sources

Read on 2026-12-25.

- The two commits, whole; the two reports of the implementation; the design, "Plan" and "Tests"; ADRs 0110, 0111, 0112, 0118 and 0119; `.ai-docs/principles.md`, `.ai-docs/critique.md` and the checklist.
- The reading that the user signed, `source/src/result.mjs` of `.ai-docs/reports/systems/2026-12-24-data-foundations-3/`: `mixed`.
- Go 1.27.5: `go doc testing`, for `F.Add`, `F.Fuzz` and where `-fuzz` writes what fails.
- `tools/checks/scripts/go/test` and the job `Test` of `.github/workflows/ci.yml`, at `0bd82f3e`: `-count=1 -shuffle=on`, no `-race`, no `-timeout`.

Not verified: the time on a runner of CI, which only the job `Test` shows; how a person who works on another part takes the first red; the drafts of pieces 7 to 9, not laid over the corrected test.
