<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Plan of the structure of the code, 2026-12-30

- Skill: /staff-pianifica
- Commit read: `3dd7850d`, `main` of 2026-12-30. The commits after it, to `5fb6f037`, change no Go file here.
  The reader was measured on `5fa58570`: nothing in `internal/result`, `internal/register` and `results/`
  changed since

Words used here: the *reader* is `internal/result`, which reads a result, judges it and writes its
words. The *lists* are its four files of cases written by hand, `verdicts`, `sentences`, `pieces` and
`canvases`. A *fault* is one small change put in the code on purpose, to see which test turns red.

## Summary

Armorer has 9,561 lines of Go that run and 27,823 of tests. No function is dead, but 3,769 of the lines
that run, 39%, are the reader, which tests alone call until the first component.
To start first: 1, the answers of old code go; 2a, the tests of `tokens/` load the files once, a quarter
of the processor time; 2b to 2e, two double tests and most of a third go, and two files are cut by topic. No limit of lines.
3, 4 and 5 wait for the user: the words of the slides, the 54 texts, and `Check()`.

## Gap

| What was asked | State | Evidence |
| --- | --- | --- |
| Lines | partial | 2.9 of tests for one that runs. On 2026-12-23: 2,062 and 4,336 |
| Files too long | partial | six over 800 lines, all tests. Two hold more than one topic: 2c and 2d. Four hold one |
| Folders and names | partial | one package for each output, no level useless. Two names one letter apart, and the tests of the links of `README.md` in `tokens/`: 2b and 2e |
| Duplicates | done | `dupl -t 60`: 5 small groups, all in tests |
| Code nobody uses | partial | `deadcode -test ./...`: none. `deadcode ./cmd/...`: 202 functions, all of the reader. `internal/contrast` (621) and `internal/browser` (242) are called by tests alone too: they are the checks |
| By hand what a library does | done | "Left as it is", 1 |
| Tests useless or double | partial | the reader: 1 and 3. Out of it, two double tests and most of a third: 2b. The audit of 2026-12-25 tried the 226 tests of that day |
| Nothing that serves the AI alone | done | one file out of its places, `.mcp.json`, the named exception of the rule: "To decide" 2 |

### Left as it is

1. **Libraries.** For the reader, `santhosh-tekuri/jsonschema/v6` v6.0.3 refuses 364 of the 365 cases of
   `refused.jsonl` tried, 361 at the right place or above it, but says "'not' failed" where the reader
   says which word and what to write (driver 3 of ADR 0110), and lets through a run that rounds to 1e15.
   For the colours, `go-colorful` was weighed on 2026-12-23 and left out. The contrast is the user's
   (ADR 0034), the reader of the tokens ADR 0023. For `internal/css`: not checked.
2. **The general test of `results/`.** Of 41 faults planted on 2026-12-26 it sees 38.
3. **The tests that hold the documents to the data**, about 80: the rule of 2026-12-25 stands.

## Conflicts

| # | Conflict | Recommended |
| --- | --- | --- |
| C1 | The reader has no present use (principle 10, and ADR 0155 made `cmd/render` wait for the same reason); its contract is signed by the user (ADRs 0110, 0114) | it stays, with nothing added until the first component calls it |
| C2 | `published.jsonl` is in the "Confirmation" of ADR 0153, `titles.jsonl` in ADRs 0118 and 0156 | `verdicts.jsonl` and `FuzzEveryWordIsTrue` confirm 0153 after 1; the doc of the path says so |
| C3 | The signed answers are kept for the user, before 1.0.0 (`.ai-docs/topics/design/data.md`) | one rule for all: they wait for the user's yes |
| C4 | The page of the words is what ADR 0156 offers against 54 texts that can lie | it goes once the user has read them, with an ADR |
| C5 | `Check()` refuses a piece with a word missing, "yes, everywhere" of ADR 0110; no piece is typed (ADR 0114) | proposal 5, only on the user's yes |

## Dependencies

- 1 needs nothing. 2a needs nothing either: `veil-behind-a-dialog` changes `tokens/tokens_test.go` too, in lines
  far from the load.
- 2b, 2c, 2d and 2e go one after the other, since each changes `tokens/views_test.go`. They start once these are
  in `main`: `usage-rules-results-page` (`docs/docs_test.go`), `look-of-a-claim` (`tokens/sheet_test.go`) and
  `veil-behind-a-dialog` (both, and the two files to cut). 2c alone can go before the first two.
- 3 goes after 1, on the same files, and after the yes of the user.
- 4 needs the user to have read the texts, the number of an ADR, and the last two branches, which change
  `cmd/generate/main_test.go`. After 2b its red test is `TestPagesLinkToWhatIsThere`, in `docs/`.
- 5 needs the yes of the user.
- `feat/dim-disabled-edge` has a commit of 2026-12-30 that is not in `main`, on `tokens/tokens_test.go`,
  `tokens/sheet_test.go` and `docs/docs_test.go`. Whether it is still alive is asked of the manager session.

## Plan

| # | What it delivers | Before | After | Level | Command |
| --- | --- | --- | --- | --- | --- |
| 1 | `published.jsonl` goes, and the doc comments of 25 tests (ADR 0035, the user decided) | 856 rows, 210,378 bytes; 49 lines | 0 | normal | `/implementa .ai-docs/reports/plans/2026-12-30-structure-of-the-code.md 1` |
| 2a | The tests of `tokens/` load its files once | 79 to 86 s of processor | 17 to 21 s; 6 lines more | normal | `/implementa .ai-docs/reports/plans/2026-12-30-structure-of-the-code.md 2a` |
| 2b | Two double tests go, and a third that a test of `docs/` nearly repeats | 9,384 lines of tests in `tokens/` and `docs/` | 77 fewer | normal | `/implementa .ai-docs/reports/plans/2026-12-30-structure-of-the-code.md 2b` |
| 2c | The changelog has a file of its own | 1,236 lines in `tokens/tokens_test.go` | 988, and 313 | light | `/implementa .ai-docs/reports/plans/2026-12-30-structure-of-the-code.md 2c` |
| 2d | The page of a program has a file of its own | 1,527 lines in `tokens/views_test.go` | 876, and 521 | light | `/implementa .ai-docs/reports/plans/2026-12-30-structure-of-the-code.md 2d` |
| 2e | What several files share to read a document stands in one, and a name says what is inside | four files; two names one letter apart | one, 136 lines; none | light | `/implementa .ai-docs/reports/plans/2026-12-30-structure-of-the-code.md 2e` |
| 3 | `signed`, `signed.differs`, `drawn`, `titles` and their tests go, after the user's yes on the new words | 166 rows, 98,739 bytes; 228 lines of tests | 0 | normal | `/implementa .ai-docs/reports/plans/2026-12-30-structure-of-the-code.md 3` |
| 4 | `results/generated/texts.md` goes, with `internal/register`, its step and its tests, after the user has read the 54 texts | 288 lines that run, 587 of tests, 86 of the page | 0 | normal, with an ADR | `/implementa .ai-docs/reports/plans/2026-12-30-structure-of-the-code.md 4` |
| 5 | `Check()` and `ErrPiece` go | 72 lines that run, 318 of tests | 0 | normal | `/implementa .ai-docs/reports/plans/2026-12-30-structure-of-the-code.md 5` |

All are two-way: `internal/` is no public interface. 1, 3, 4 and 5 were tried in a scratch copy: the tests
of `cmd/generate`, `internal/result`, `results` and `docs` pass, and the other five generated files are
the same, byte for byte. In `tokens/`, `TestReadmeLinksToWhatIsThere` is red until `README.md` loses its
link; after 2b, the test of the links in `docs/`. The lint was not run; `gofmt` asks for two files after 5.

**Why 1.** Of 1,304 faults of the reader that build, a random sample of 454 ran on the lists: 366 seen, 88
not. On those 88 `published`, `drawn` and `titles` see 0, and `signed` 5, each seen by `results/` too. Of
the other 136 faults of the code of the numbers the lists miss 7, and the three see none of them.

**What 4 loses.** The phrases with both their words filled in, and the conditions beside each table. It
blinds a measure too: without `internal/register`, `deadcode ./cmd/...` lists nothing. Use the packages
that `go list -deps ./cmd/...` lacks. It changes `README.md`, `CLAUDE.md`, `AGENTS.md`, `../REUSE.toml` and
`Taskfile.yml` too.

**Why 5.** Nobody calls it, and a piece places what `Pieces()` returns. Lost: the named refusal of a piece
typed by hand. It comes back if a product writes its slides by hand (ADR 0114, "Revisit when").
`check_test.go` keeps one test, on the words that deny: it moves or takes another name.

### 2. One file, one topic

All five were tried together in a scratch copy: the linter of the project gives 0 issues, and the 186 tests
of `tokens/` that need no browser pass, as the 189 of today less the three of 2b. The sizes in the table of
"Plan" are those after all five.

**2a.** `resolve` in `tokens/tokens_test.go` loads the document again for each view of each test, 62% of the
time. Loaded once, behind `sync.OnceValues`, the same 189 tests give the same outcome.

- Runner-up: one load for each test, 29 s. It shares nothing between two tests, and needs no global variable
  and no `//nolint:gochecknoglobals`. It loses on the edit: the document goes through 19 helpers and 136 calls.
- What it costs: every test leans on `Resolve` changing nothing in the document. That holds today: one run
  under the race detector found nothing. No task runs that detector, so a write added later is seen by none.
  `.ai-docs/code/internal/dtcg.md` says it so: the tests of `tokens/` resolve one document at the same time,
  and no check looks for a race.

**2b.** The lines that go, and what sees their faults:

| Goes | Seen by | Tried |
| --- | --- | --- |
| `TestReadmeLinksToWhatIsThere` and `isHeadingOf`, in `tokens/views_test.go` | `TestPagesLinkToWhatIsThere` of `docs/`, once it reads `README.md` too, by the name `index` that `usage-rules-results-page` brings | a file and a heading that are not there, and no link at all: three of three |
| `TestReadmeLinksToThePathsThatItShows`, beside it | the same | a path shown that is not its target: seen. Three faults are given up: below |
| `TestThePageOfAProgramTellsEachMemberOfAStyle` | `TestThePageOfAProgramNamesWhatOneMeets` | a row out, one more, one twice, one renamed, a member more and one less in the schema: six of six |

Given up on `README.md`: the slash of a folder lost (`tokens` for `tokens/`), a `./` before a path, and a page
where no link shows its path. The first two still open the right folder, and the pages of `docs/` are held no
closer than this. The third is a way to write, and the link still has to lead somewhere.

No other test goes. What was tried, out of the reader:

- **The code:** 1,161 faults in eight packages, each against the tests of its package. 47 tests see
  nothing that one other test does not see too. The audit of 2026-12-25 weighed 39 and kept them. One of
  the other eight goes with 4; seven got the fault that their name says, and each turned red. A fault made
  by a script does not make such cases, so "another sees it" does not prove a test double.
- **The documents:** 797 faults in five of them: a name, a number or a line. 11 tests see nothing that
  another does not see; read one by one, one is double, the one above.
- **The values of `tokens/`:** 62 numbers and roles changed, on the 129 tests added since the audit. The
  57 that still load turn red three of them at most, so no wide double shows. It is a small sample.

**2c, 2d and 2e move lines, they take none away:** 47 more, the head of each new file. They are worth it for
who looks for a test, not for the count. The proof of a move: `go test -list .` and each declaration, the same
before and after.

| File, lines | Topics | What it becomes |
| --- | --- | --- |
| `tokens/tokens_test.go`, 1,230 | the signed table, the tokens held to it, and the views that the whole package reads; the changelog and its parser | 2c: `changelog_test.go`, with the four tests of the changelog that stand in three other files |
| `tokens/views_test.go`, 1,527 | the views as data and their schema; `docs/program.md`; the links of `README.md` | 2d: `program_test.go`; the links go with 2b |
| `sheet_test.go`, `type_test.go`, `tokens_test.go`, `views_test.go`, in `tokens/` | each has some of the twelve functions that read a page or a part of it, which up to seven files call | 2e: `pages_test.go` |
| `tokens/schemas_test.go`, 161 | the official schemas, beside `schema_test.go`, which has ours | 2e: `official_test.go` |
| `cmd/generate/main_test.go`, 1,045 | one: the program | stays; 4 takes 87 lines out |
| `internal/dtcg/read_test.go`, 838 | one: the reading of a file, half of it tables of cases | stays |
| `tokens/type_test.go`, 834 | one: the text | stays |
| `results/random_test.go`, 807 | one: the maker of random results | stays |

- **The rule, as in `monados`: no limit of lines.** Four of the six long files hold one topic: it would be a false
  alarm for each. The second half of that rule, a check on a shared step that one test alone uses, is not needed here:
  the linter finds a function that nobody calls, and Go builds the whole package anyway.
- **If less is wanted,** 2e is the first to leave out, then 2c: a search finds a function by its name already.
- **The docs that change with them:** 2a `code/internal/dtcg.md`; 2b `code/tokens/tests.md` and `code/docs.md`; 2c
  `code/tokens.md` and `code/tokens/tests.md`; 2d `code/docs.md`; 2e `code/tokens/tests.md`; all in `.ai-docs/`.
- **The folders.** The tests of `docs/program.md` stay in `tokens/`: they use its table, its views and its schema,
  and a test of Go cannot call a function in the tests of another package. `results/text_test.go` and
  `results/texts_test.go` are one letter apart too: the second goes with 4. `results/generated/` goes with it.

## To decide

Answered on 2026-12-30 by the session `manager-sessioni-claude`, delegated by the user, but for 2, which the user
answered, and 5.

1. Proposal 1. **Yes.**
2. `armorer/.mcp.json`, which Claude Code alone reads, out of the places of the AI. **It stays: decided by the
   user on 2026-12-30,** as the session `manager-sessioni-claude` reports, since it respects the structure. It
   is the named exception of the rule that nothing in the code serves the AI alone. No proposal removes it.
3. Proposal 3. **It waits for the user's yes on the words.**
4. Proposal 4. **It goes when the user has read the 54 texts and said yes to ADR 0156.** The number of its ADR
   is asked when it starts.
5. Proposal 5. **Open, the user's:** the manager session takes it to them, with yes as the advice.
6. The reader. **Nothing is added to it until the first component calls it.** Taking it out is the user's.

## Independent critique

- Level: normal, because the order decides what is built next.
- Critic: `.claude/agents/critic.md`, twice: on the draft before proposal 2, whose fourth and fifth rows were
  3 and 4; then B, on proposal 2 alone.
- Count: 14 findings: 14 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. 10 important, 4 minor. Cost: 244,759 tokens, 7 minutes.
- Count B: 10 findings: 10 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. 4 important, 6 minor. Cost: 169,037 tokens, 9 minutes.

### Brief

Whole in `2026-12-30-structure-of-the-code/critique.md`, "Brief" and "Brief B".

### Reply

Whole in the same file, "Reply" and "Reply B".

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted | 202 functions and 3,769 lines again; C1 and "To decide" 6 | `work:` the largest number of the Gap had no row after it |
| 2 | Accepted | `deadcode` gives 0 on the copy; "What 4 loses" | `work:` a removal can blind the measure that asked for it |
| 3 | Accepted | the same `grep` finds ADRs 0118, 0153 and 0156; C2 | `held:` `.claude/skills/revisiona/checklist.md` |
| 4 | Accepted | `.ai-docs/topics/design/data.md`, "For the user, before 1.0.0"; proposal 1 split in 1 and 3 | `work:` one of four files in the same state was held back |
| 5 | Accepted | "Why 5" | `held:` `.claude/skills/staff-pianifica/SKILL.md` |
| 6 | Accepted | ADR 0156, "Decision"; C4. A session read the 54 texts on 2026-12-29, not the user | `held:` `.claude/skills/staff-pianifica/SKILL.md` |
| 7 | Accepted | every fault of the list is in `internal/result`; the Gap says so | `held:` `.claude/skills/staff-pianifica/SKILL.md` |
| 8 | Accepted | "Left as it is" 1; `go-colorful` was weighed in `.ai-docs/reports/designs/2026-12-23-neutral-generator.md` | `work:` one library was shown for all |
| 9 | Accepted | 25 tests and 49 lines, counted again; proposal 1 | `held:` `.ai-docs/decisions/0035-in-armorer-go-the-name-of-a-test-is-its-description-and-it-carries-no-doc-comment.md` |
| 10 | Accepted | the proposal is gone, since the user keeps the file: "To decide" 2 | `work:` the way back stood in the plan alone |
| 11 | Accepted | the link test is red on the copy; the files are named | — |
| 12 | Accepted | `.ai-docs/reports/reviews/2026-12-26-result-piece.md:100`: 38 | — |
| 13 | Accepted | the whole path on each row | — |
| 14 | Accepted | the Gap, "Folders and names"; "Why 5" | — |
| B1 | Accepted | the flags of the task are `-count=1 -shuffle=on`, and no file of the CI has `-race`; 2a says what it costs | `work:` one run by hand was about to be written as a check |
| B2 | Accepted | the three faults run again: red today, green on the cut; 2b names them as given up | `held:` `.claude/skills/revisiona/checklist.md` |
| B3 | Accepted | the branch changes lines 721, 755 and 1130 of the file, 2a the imports and line 927; "Dependencies" | `work:` a file was called free by its name, not by its lines |
| B4 | Accepted | "Dependencies": the four go in a row | `held:` `.claude/skills/staff-pianifica/SKILL.md` |
| B5 | Accepted | tried again with `changelog` and `numbersTold`: 0 issues, the same declarations, 186 tests pass | — |
| B6 | Accepted | `pages_test.go` | — |
| B7 | Accepted | the constant is in `docs/home_test.go` of that branch; 2b | — |
| B8 | Accepted | "The docs that change with them". `fonts.md` stays true: `facesOfTheViews` does not move | — |
| B9 | Accepted | both branches change `cmd/generate/main_test.go`; "Dependencies" | — |
| B10 | Accepted | the row of `tokens/tokens_test.go`; the count of lines is gone | — |

### Rebuttal

None sent: no finding was rejected.

## Sources

All at `3dd7850d`, read on 2026-12-30, unless said.

- `README.md` whole, `CHANGELOG.md`, `CLAUDE.md`, `docs/`; every Go file of the module, by its functions, and
  the tests that this report names, whole.
- `.ai-docs/`: `README.md`, `overview.md`, `principles.md`, `critique.md`, `skills.md`, `sources.md`, the docs of
  `code/` of the paths above, `topics/design/data.md`; the register, and ADRs 0023, 0034, 0035, 0110, 0114, 0118,
  0153, 0155 and 0156.
- `.ai-docs/reports/quality/2026-12-25-armorer.md`, with its `inventory.csv` and `faults.csv`.
- `monados/claude_docs/reports/plans/2026-12-30-the-structure-said-with-less.md`, "6. One file, one topic".
- `santhosh-tekuri/jsonschema/v6` v6.0.3, run on 2026-12-30.
- What the branches `usage-rules-results-page`, `look-of-a-claim`, `veil-behind-a-dialog` and
  `feat/dim-disabled-edge` change, on 2026-12-30, before they are merged.
- Commands: Go 1.27.5, `deadcode` and `dupl -t 60`, golangci-lint 2.16.0 with the configuration of the
  project, all in scratch copies. The scripts of the trials are not kept: the text says what each did.

Not verified:

- The tests that need a browser, 8 of the 197 of `tokens/`, were not run on the cuts, nor `task check`. CI runs them.
- The times are from a machine that other work kept busy: the processor time was steady in three runs, the
  clock was not (25 to 36 s before, 9 to 14 after).
- Of the 1,161 faults, 123 end in a panic, which hides the tests after it: they count for no test.
- Whether each of the 129 newer tests of `tokens/` sees a fault that no other sees.
- The lint on 1, 3, 4 and 5.
