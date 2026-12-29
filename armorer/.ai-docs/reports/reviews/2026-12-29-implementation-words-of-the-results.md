<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the words of the results, to read, 2026-12-29

- Skill: `/implementa`
- Commit: one, on the branch `worktree-title-from-the-data`, over `docs(armorer): design the title of a result from its data`.
- Answers: increment 1 of `.ai-docs/reports/designs/2026-12-29-result-title-from-the-data.md`, "Plan".

Words used here: the *register* is `results/monados.json`, the words that a person typed of the results of monados. The *page* is `results/generated/texts.md`, which this piece adds.

## Agreed

- Increment 1: the 54 texts by hand that will end in a title, 23 phrases, 24 conditions in short and 7 names, all in one table generated from the register, so that a new one is seen in the diff. Asked by the session `manager-sessioni-claude`, delegated by the user, on 2026-12-29.
- Level: normal, one critic: a two-way door that reaches no deployment (`.ai-docs/critique.md`, "The level of a run").

## Points

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Done. The writer of the page: three tables, each text once; a phrase with both its words and as it starts where nothing holds; a condition beside its long form and all that it is said of, each table after its study; a name as a canvas, a page and its column have it. A member of the register that nobody placed stops it by name | `internal/register/` | a literal page; 16 refusals, each with its whole message, and 5 of what is no register |
| 2 | Done. `generate results generated/texts.md`, and the script that writes and compares each generated file, each with its folder now | `cmd/generate/`, `scripts/generate`, `Taskfile.yml`, `../REUSE.toml` | `TestRunListsTheWordsOfARegister`, `TestGeneratedFilesAreInLine`, `TestScriptWritesEveryGeneratedFileInOrder`, which now looks into every `generated/`; the script by hand, in line and out of line |
| 3 | Done. The page says what is printed: its phrases on the 126 slides of the published results, its conditions in short and its names on the 126 covers, its long forms and the names of a page on 39 pages. Of the 54 texts 47 are on a canvas today, and the test names the other 7 | `results/texts_test.go` | `TestTextsAreThoseThatACanvasSays`, `TestTextsAreThoseThatAPageSays` |
| 4 | Done. `README.md` says where the words are read; the docs of each path | `README.md`, `.ai-docs/`, `CLAUDE.md` and `AGENTS.md` | `TestReadmeLinksToWhatIsThere` |

Door: two-way. The page is read by a person, and no program reads it.

**What differs from the design's trial, `source/texts.md`, and why:**

- The phrase as it is typed, `{word} time to boil`, has no column: the two forms with their words say it, and a row is shorter.
- The rows of the phrases and of the conditions are in the order of the letters, not in that of the register: a new one moves nothing else.
- A condition says all the tables, each after its study, and the measures that it is said of. "VM" has 18.
- The opening says what is not there: the phrases of a cover, the way of a run, and the phrases of a page.

**What a false text looks like,** tried on a copy of the register with two of them: "{word} time saved" for the clock changes one row, "less time saved" beside "more time saved"; "bare metal" for the laptop takes one row away and adds one, "bare metal" beside "on the simulated NVMe of a laptop".

## The faults, planted by script

`source/faults.py` changes the package line by line, then the command, the script, the register, the page and what a canvas says; `source/faults.txt` is what it said. Each run has a ceiling of 4 GB and of 100 s, two at a time.

| Result | How many |
| --- | --- |
| Red, seen first by the tests of the package | 98 |
| Red, seen first by those of the command | 14 |
| Red, seen by the comparison with what is printed alone | 6 |
| Not built | 31 |
| Seen by nothing | 0 |

- Of the 149 faults 118 are red. Those that do not build prove nothing: they take out a line that the next ones need.
- **Two were seen by nothing at first.** The error of the decoder ignored: the test wanted any refusal, and another one came in its place; it wants the words of that one now. And the doubles taken out of what a condition is said of: since each table stands after its study there are none, so that code is gone.
- Three faults were added for the findings of the critic: the study left out, and two of what a page says.

## Surface

None: nothing listens, runs with a privilege, trusts a key or keeps data.

## Rollout

- It takes effect at the push, and changes nothing for anyone but who edits the register: `task check` is red until `task generate` has run.
- After it, from `armorer/`: `task generate:check` and `task test:unit`.
- The signal to go back: either one red on the default branch.
- It goes there as one direct commit, with no pull request: the user ordered it on 2026-12-27 for the works that are done, as the session `manager-sessioni-claude` reports, which pushes it.

## Checks

- The fast checks, `cmp AGENTS.md CLAUDE.md`, `git diff --check` and `task --dir .. check`, which runs `task generate:check`: green.
- The unit tests, `task test:unit`: green.
- `task --dir .. lint:commits`, on the whole history: green.
- What only the default branch shows, after the push: the job `Test` of "Checks", with the tests of every module together, and the general test of a result with other random results.

## Verified

- The 54 texts, read here one by one: none says the contrary of its study.
- A line of the design and of ADR 0156 was not so: 54 texts can stand in a title, and 47 do today. The other 7 are of what is measured once or of three systems, whose title is the measure. The ADR is mended; the design stays as it was.
- The decoder of Go changes the words of its errors from a run to another: a test that asked for "cannot unmarshal" was red by chance here, and asks now for the part that stays. The package was then run 20 times: green.
- `scripts/generate --check` with six files: 0.92 s.
- Tools: Go 1.27.5, golangci-lint and the formatters of `tools/checks`, Python 3, all from the machine.
- The Figma file was read whole on the same day, for the work before; this piece changes nothing that is drawn.

Not verified:

- That who reads a diff reads the row that changed: a hope, and the doc says so.

## Way back

`git revert` of this commit: the page goes, with its package and its line of the script. Nothing reads it.

## Independent critique

- Level: normal, one critic on the whole diff: a two-way door that reaches no deployment.
- Critic: `.claude/agents/critic.md`.
- Count: 6 findings: 6 accepted, 0 rejected, 0 to decide; 0 withdrawn, since nothing was rejected. 0 blocking, 4 important, 2 minor. Cost: 141,000 tokens, 6 minutes.

### Brief

Whole in `2026-12-29-implementation-words-of-the-results/critique.md`, "Brief".

### Reply

Whole in the same file, "Reply".

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| C1 | Accepted, important, fixed. The page and `README.md` say what is not there: the shorter phrases of a cover, the way of a run, the phrases of a page | the opening, held whole by `TestRunListsTheWordsOfARegister` | work: the author wrote what the page leaves out in the doc that its reader does not open |
| C2 | Accepted, important, fixed. The test goes both ways, and names the 7 texts that no canvas says today. "54 end in a title" is 47 | `TestTextsAreThoseThatACanvasSays` | held: `.claude/skills/revisiona/checklist.md`, "A test that compares a text with the data goes both ways" |
| C3 | Accepted, important, fixed. Each table stands after its study, so a condition given to another study changes a row | a literal page with one table name in two studies; a planted fault | work: the author joined two tables of one name, and wrote the join in the test as right |
| C4 | Accepted, important, fixed. The names of a page and the long forms are compared with 39 pages | `TestTextsAreThoseThatAPageSays`; two planted faults in `page.go` | work: the doc said more than the test |
| C5 | Accepted, minor. The order of the conditions is an open point of the doc, with what holds it | read | none |
| C6 | Accepted, minor, fixed in the doc: `ways`, `percent` and `difference` are dropped in silence, and it says so | read | none |

The runner-up that the critic names, a row for each published title, shows only what is printed: refused for what must be read again, 126 rows in place of 54. The titles that are listed whole, one for each measure, come with the next increment.

### Rebuttal

None: no finding was rejected.

### To decide

Nothing.

## Sources

Read on 2026-12-29, at `1bcd0c94`, then at `fa617afb`:

- The design and ADR 0156; ADRs 0118, 0141 and 0152; `.ai-docs/principles.md`; `.claude/skills/revisiona/checklist.md`.
- `internal/roles/` and its doc, the model of this package; `cmd/generate/`, `scripts/generate`, `internal/result/spoken.go` and `page.go`.
- `encoding/json/v2` of Go 1.27.5, for `RejectUnknownMembers`: as `internal/result/read.go` uses it.
