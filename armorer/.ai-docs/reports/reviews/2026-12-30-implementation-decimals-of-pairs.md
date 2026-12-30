<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of decimals of pairs, 2026-12-30

- Skill: `/implementa`
- Commit: `fix(armorer): say pairs with the decimals of their runs`, over `6d19a6a8`, in the worktree `decimals-of-a-quoted-difference`
- Answers: actions 1, 2 and 3 of `.ai-docs/reports/incidents/2026-12-30-decimals-of-pairs.md`
- The critique, word for word: `critique.md` in the folder of this report. The faults: `source/faults.py` beside it.

Words used here. *The reader*: `internal/result`, which reads a result and writes its words. *The general test*: `FuzzEveryWordIsTrue`, which gives the reader 8,000 random results at each run. *Pairs*: the kind of a result that says the difference of two things, run by run. *Seed*: the number that a random result is made from. *Fault*: a small change made on purpose, to see whether a test fails. *Red*: failed.

## Agreed

- The reader counts the decimals of the runs as they were given, and no longer those of the differences of pairs. Three rows of data hold it, and the document says it.
- The session `manager-sessioni-claude` started the run on the user's delegation, and said what stays out: the wider check of the general test (2b), a final zero that is lost ("10.0" read as 10), and the line of a skill. The last two wait for the user.
- Level: normal, because it fixes an incident of SEV 2 and touches no part that `.ai-docs/overview.md` calls critical. One critic.

## Points

| # | Point | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| 1 | Done. `mostPlaces()` reads the runs as they were given, and `takes()` and `setDigits()` use it in three places | `internal/result/digits.go`: 16 lines written, 11 taken away | two ways | the seeds and the faults, below |
| 2 | Done. Three rows | one in `results/testdata/found.jsonl`, two in `internal/result/testdata/sentences.jsonl` | two ways | each is the only red one when its use is put back, below |
| 3 | Done. The runs are those that were measured, of pairs too | `.ai-docs/code/internal/result/verdict.md`; the rest of the paragraph is only wrapped again | two ways | read |

**Beyond the three actions,** in documents alone: `.ai-docs/code/results/unheld.md` says what the general test does not see of pairs, and `.ai-docs/code/results/random.md` no longer says that it does (finding 4).

**Each row alone.** One use at a time counts the differences again, and the two lists run whole:

| The use put back | The only red row |
| --- | --- |
| `takes()` | "the decimals of pairs whose differences are whole", in `found.jsonl` |
| the loop of `setDigits()` | "pairs of one decimal, whose differences are whole" |
| the start of `setDigits()` | "pairs of one decimal, whose differences are one whole number" |

**The seeds.** The general test, 8,000 results from each start, on the code before and after:

| Start | Before | After |
| --- | --- | --- |
| 6893268372970952666, the one that began it | red at `seed#6417` | green |
| each of the ten red seeds: 6893268372970959083, 6893268372971028386, 6893268372972655079, 6893268372972850693, 12365201, 30586982, 31168059, 31669813, 31949080, 34525306 | red at `seed#0`, ten of ten | green, ten of ten |

**The faults.** `source/faults.py` takes the lines that the diff adds to `digits.go`, and changes one value, call or sign at a time: 41 faults. Each is red in at least one of the two lists, `TestReadingSaysWhatIsListed` and `TestEveryWordIsTrueOfWhatWasFound`, and none by a crash. The three uses put back, one at a time and all of `setDigits()` together, stay green in the general test from start 1: the listed rows hold them, and not chance.

**What people read.** Pairs may say more decimals than before, and not only one, as the report of the incident says: runs of 10.1234 and 8.1234 were "−2 ms" and are "−2.00 ms". Two is the rule of every level under ten. No published result is of pairs, so none changes.

## Surface

None: nothing of a system changes.

## Rollout

With the next push of the default branch. No program calls the reader yet, and no version is released. The check to run after it is the unit tests of CI, green. The signal to go back: a result of pairs that says more decimals than its runs have, past the one that the rule allows.

## Checks

All on the commit rebased on `6d19a6a8`:

- `task check` of Armorer: formats, lint and generated files, green.
- The whole tests of `results/` (45 s), `internal/result/`, `internal/register/` and `cmd/generate/`: green.
- Over the whole repository: licences, Python, JSON, the parity of `CLAUDE.md` and `AGENTS.md`, the whitespace, the messages of the whole history and the title: green.
- **Not run here:** `task check` and `task test:unit` of the whole repository. The session that pushes runs them on the commit that it pushes, by its own word.

## Verified

- The fix is the one that the incident tried, byte for byte.
- Other kinds keep their words: the 856 rows of `published.jsonl` and the 92 of `drawn.jsonl` pass as they are.
- Not verified: that no other kind has a red as rare as this one was. The incident says how far its count goes.

## Way back

Revert the commit: no data is kept, and the red by chance comes back with it.

## Independent critique

- Level: normal, because it fixes an incident of SEV 2 that touches no critical part.
- Critic: `.claude/agents/critic.md`, once, with an empty context.
- Count: 4 findings: 4 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 121,005 tokens, 3.8 minutes.
- Brief and reply: `critique.md`. Only the paths of the machine are changed there. No critic read what changed after it: the script, one sentence of `random.md`, and this report.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, important, fixed: the script counts the lines of context too, and stops where the diff and the file differ or the diff adds nothing | run again on the diff of the work: 3 faults before, 41 now, the same as from a diff with no context. On the old file and on another one it stops with its reason | `held:` `.ai-docs/principles.md`, principle 11: "No silent fallback". The next rung is in the fix: the script refuses by itself |
| 2 | Accepted, fixed: the two faults cut the runs without a crash | the logs of both held a panic. Run again: red on listed rows, and no other fault had crashed | |
| 3 | Accepted, fixed: the text of the script promises values, calls and signs. Two faults were missing and are there: the levels taken from the runs, and the start held by no run | both red | |
| 4 | Accepted, fixed: the sentence of `random.md` says "of `things` alone" | `results/page_test.go`, `decimals()`, read | |

### Rebuttal

None: no finding was rejected.

## Sources

Read or run on 2026-12-30:

- The code and the documents at `5fb6f037` and `6d19a6a8`: nothing that this work touches in the code changed between them. The report of the incident, on the default branch as `876ce4fc`. ADR 0153, the principles, the checklist.
- Tools: Go 1.27.5 and golangci-lint, as pinned; Python 3 and Git of the machine. The faults and the seeds ran in `<scratch>`, copies outside `<repo>`, with a limit on their memory and time.
