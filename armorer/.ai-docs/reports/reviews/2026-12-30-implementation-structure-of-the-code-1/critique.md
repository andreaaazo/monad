<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the implementation of structure-of-the-code-1, 2026-12-30

Word for word, but for the paths of the machine.

## Brief

You are the independent critic of one change of Armorer, the design system in `armorer/` of the repository at <repo>.

Read first, in this order: `armorer/CLAUDE.md`; the bar: `armorer/.ai-docs/principles.md`, `armorer/.claude/skills/revisiona/checklist.md`, and the ADRs in force that the change touches, `armorer/.ai-docs/decisions/0035-*.md`, `0110-*.md`, `0111-*.md`, `0112-*.md`, `0153-*.md`, and "Order" of `armorer/.ai-docs/README.md`.

The work, not committed yet: `git diff HEAD` from the root of the worktree (the deleted list is long: `git diff HEAD --stat`, then `git diff HEAD -- '*.go' '*.md'`, and `git show HEAD:armorer/internal/result/testdata/published.jsonl | head -3`). What was agreed is proposal 1 of `armorer/.ai-docs/reports/plans/2026-12-30-structure-of-the-code.md`: `internal/result/testdata/published.jsonl` goes, with its licence file, and so do the doc comments of 25 tests (ADR 0035, the user decided). The same change writes in that plan the answers that the owner's delegate gave on 2a to 2e and on two branches: "2a to 2e: yes, all five, the user asked for the files to be parted by topic, one commit each"; "feat/dim-disabled-edge and feat/veil-behind-a-dialog both wait for the user's yes on a local branch: they block nothing, they realign themselves; 2b, 2c, 2d and 2e wait only for usage-rules-results-page and look-of-a-claim".

The question: "Find what is wrong. Each finding with evidence anyone can rerun." The fidelity of its docs too: read `armorer/.ai-docs/code/internal/result.md`, `armorer/.ai-docs/code/internal/result/*.md`, `armorer/.ai-docs/code/results.md` and `armorer/.ai-docs/code/results/*.md` first, write what they say the change does and what the tests hold, then find where the code does otherwise. Does the change do what was agreed, no less and no more? What did the deleted rows and the deleted comments hold that nothing holds or says any more?

How to work: change nothing in the working tree. No WebFetch, no long test: nothing over two minutes. A trial goes in a copy that you make under <scratch>/crit3 (make it; copy `armorer/` there without `.ai-docs/reports`), each with a ceiling: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 nice timeout 110 <command>`, one at a time, and `-timeout 100s` for `go test`. Go is at <go 1.27.5>; set `GOWORK=off GOFLAGS=-buildvcs=false GOTOOLCHAIN=local`. The tests are those of `./internal/result` and `./results`; do not run those of `./tokens`, which open a browser. golangci-lint is at <golangci-lint 2.16.0>, its configuration at `tools/checks/config/go/golangci.yml` of the worktree. Never read `assets/`, nor `armorer/.ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives`. Run git only inside this worktree, and only commands that read.

Return a table of findings, numbered, each with its gravity by "Scale of gravity" of the checklist (blocking, important, minor), how sure it is (verified, reproduced, inferred), the evidence with path and line or the command and its output, and the fix you would make. Then what you checked and found right, in a few lines, and what you could not check. If you find nothing wrong on a point, say so: do not fill the table.

Then, while it read:

The diff changed while you read it: the plan is out of it. `.ai-docs/README.md`, "Reports", says that a report is never rewritten once its run has ended, so `armorer/.ai-docs/reports/plans/2026-12-30-structure-of-the-code.md` is again as committed. The answers of the owner's delegate on 2a to 2e and on the two branches go into the report of this implementation instead. Leave out any finding on the edits of the plan; the rest of the diff is the same. Read `git diff HEAD` again before your table.

Then, while it read:

The diff changed while you read it: the plan is out of it. `.ai-docs/README.md`, "Reports", says that a report is never rewritten once its run has ended, so `armorer/.ai-docs/reports/plans/2026-12-30-structure-of-the-code.md` is again as committed. The answers of the owner's delegate on 2a to 2e and on the two branches go into the report of this implementation instead. Leave out any finding on the edits of the plan; the rest of the diff is the same. Read `git diff HEAD` again before your table.

## Reply

- **Given:** the uncommitted diff, read again after your message (11 files, the plan no longer in it), the bar, the ADRs and the docs. I saw no author's verdict beyond the text of the docs. The Go files and test data I tried are identical to the current tree (`diff -rq` on `internal/result` and `results`: no output).
- **Tools:** Read, Bash, WebSearch, SubagentHandback. I used Bash and SubagentHandback.

No blocking or important finding. There are two minor ones, both in the new lines of `armorer/.ai-docs/code/internal/result.md`.

| # | Finding | Gravity | Evidence | Sure | Refuted by | Fix |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | The new sentence on `TestPieceWithAnotherWordIsReadAgainstItsForm` says the relation backwards. It reads: "the fullest form, with one word changed, is read against itself, though the next form leaves nothing of it out". The next form does leave words out. What is true is that the changed **piece** leaves out nothing of that shorter form. This is why a check counting only missing words would pick the wrong form. The deleted comment was as unclear, but the doc is now the only place that explains the test. | minor | I printed `Pieces(Cover)` of `readingOfTwo` in the copy. Form 0 has the label "Median of 3 runs, bench, VM". The first form with a shorter label, form 4, has "3 runs, bench, VM", and `forms[0].lost(&forms[4])` is `["Median" "of"]`. The piece under test is "Mean of 3 runs, bench, VM", which holds every word of form 4. In `Check()` (`internal/result/canvas.go`), `out` is `forms[index].lost(piece)`, the words of the form that the piece lacks, and the choice uses `len(out)+len(over)`. | reproduced | a form with a shorter label that lacks no word of form 0 | "…is read against that form, though it leaves out no word of a shorter one: what it adds counts too." |
| 2 | The new sentence on `TestPieceWithOneLetterChangedIsRefused` claims more than the test does and drops one reason. (a) "each letter of a form" is true only of the first and last form of each medium. (b) "its rows cut elsewhere" is only the first two rows joined into one. (c) The comment said that the test runs on a claim with no comma and on one with it. Nothing says now why the second reading, 5291, is there, so it looks like a double that can go. | minor | `internal/result/check_test.go`: `nearly(&forms[0])` and `nearly(&forms[len(forms)-1])`; `nearlyRows` joins `rows[0] + " " + rows[1]` and makes no other cut; the readings are `readingOfTwo(t)` (claim "896") and `readingBeside(t, 5291, 5290, 5300)` (a claim in the thousands). `git diff HEAD` shows the removed words "of a claim with no comma and of one with it". | verified | a doc line that says it: a search for the test name in `.ai-docs/code` and `topics` finds `result.md` alone | "each letter of the first and of the last form of each medium changed or taken away, and its first two rows made one, for a claim with no comma and for one with it" |

**Runner-up: keep `published.jsonl`.**
- Its best case is that it was the only list of real numbers in the older entries: 856 different results, 942 verdicts of one run and 98 mixed.
- It held only `levels`, `lead` and `verdicts`, and no sentence or canvas.
- My trial found no fault that it alone sees, so the case does not hold.

**Checked, and right as it is:**
- **Scope:** exactly what was agreed. The 856 rows (210,378 bytes) and the licence file go. The doc comments removed are of 25 tests, the two `Fuzz` ones included, and none is left on a test function in `armorer/`. The comments on helpers and types stay, as ADR 0035 speaks of test functions only.
- **Directives:** each of the four files that lost its last test comment now has `godoclint` in its `nolint` line, with its reason. The project's golangci-lint 2.16.0 configuration gives "0 issues" on both packages, so no directive is unused or missing.
- **Tests:** `./internal/result` and `./results` both pass in the copy.
- **What the deleted rows held:**
  - I put `published.jsonl` back in a copy and ran 151 of 285 small faults, in random order, in `digits.go`, `number.go`, `claim.go` and `judge.go`.
  - Of these, 8 did not build and 37 ended in a panic, so they say nothing.
  - Of the other 106, the deleted list saw 48. Each of those was also seen by another test of `internal/result`. None was seen by the deleted list alone.
- **"`verdicts.jsonl` and `FuzzEveryWordIsTrue` confirm it alone" (ADR 0153):** true. With the rule switched off in `warped()`, `verdicts` and `FuzzEveryWordIsTrue` turn red. So do the other four lists, `TestEveryWordIsTrueOfWhatWasFound` and `TestPublishedResultsSayWhatIsListed`.
- **The ADR still names the deleted file:** leaving it so is right. "Order" of `.ai-docs/README.md` allows only the status and the `Details:` line to change, and `result.md` says that the file is gone.
- **Numbers in the doc:** five lists, and 92 rows in `drawn.jsonl`, are right. Outside the reports, only `result.md` and ADR 0153 still name the file.
- **Other deleted comments:** I found no other loss worth a row. Most are said in `result.md`, `results.md`, `results/random.md` or `internal/register.md`, or by the test's own name. `TestPieceOfWhatHasNoneIsRefused` is in no doc, but its name and its two assertions say it.

**Before the commit, not a finding:** the two deletions are staged and the edits are not. A commit of the index alone would leave `says_test.go` reading a file that is gone, so stage everything.

**Not checked:**
- The other 134 faults, and whether the 37 that panic hide something.
- The tests of `./tokens`, the whole `task check`, REUSE and CI.
- That the answers of `drawn.jsonl` are those of the code before the review, but for 15: I took this from ADR 0153.
- The answers on 2a to 2e and on the two branches, now out of the diff.

The working tree is unchanged. The trials are in `<scratch>/crit3`: `mutate.py`, `res.jsonl`, and the copies `armorer`, `mut` and `m2`.
