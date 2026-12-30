<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of structure-of-the-code-2b, 2026-12-30

- Skill: /implementa
- Commit: `test(armorer): hold each link of the readme and of the pages in one test`, over `09682e7a`, on the branch `worktree-structure-of-the-armorer-code`.
- Answers: proposal 2b of `.ai-docs/reports/plans/2026-12-30-structure-of-the-code.md`.

Words used here: a *fault* is a small change made on purpose in a document or in the code, to see whether a test fails. *Seen* says that one does.

## Agreed

- Proposal 2b: two double tests go, and a third that a test of `docs/` nearly repeats, once that one reads `README.md` too. Yes by the session `manager-sessioni-claude`, delegated by the user, on 2026-12-30.
- Three faults are given up, as the plan says: the slash of a folder lost, a `./` before a path, and a `README.md` where no link shows its path. The first two open the right place all the same.
- Level: normal, as the plan says: a two-way door that reaches the pipeline, since tests go. One critic.

## Points

| # | Point | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| 1 | Done. `TestReadmeLinksToWhatIsThere`, `isHeadingOf` and `TestReadmeLinksToThePathsThatItShows` go. `TestPagesLinkToWhatIsThere` reads `README.md` with the pages | `tokens/views_test.go`, `docs/docs_test.go` | two-way | "The links", below |
| 2 | Done, after the critic. A path that starts with a slash, a slash after a file, and a `[` before a link are refused, as the tests that went refused them | `docs/docs_test.go`: `follow`, `link` | two-way | the same |
| 3 | Done. `TestThePageOfAProgramTellsEachMemberOfAStyle` goes: `TestThePageOfAProgramNamesWhatOneMeets` sees the same | `tokens/views_test.go` | two-way | "The members", below |
| 4 | Done. The docs follow | `.ai-docs/code/docs.md`, `.ai-docs/code/tokens/tests.md` | two-way | read |

The Go of the tests loses 74 lines. No ADR: nothing here is a choice that the plan does not hold.

**The links.** Each of the 37 links of `README.md`, broken in each way that fits it, against the tests before and today. The last four columns take one piece of the new code away: `README.md` from the pages, the check of the slash that starts a path, the path that is not cleaned, the words with no `[`.

| Fault | Tried | Before | Today | no `README.md` | no check | cleaned | any words |
| --- | --- | --- | --- | --- | --- | --- | --- |
| a file that is not there | 36 | 36 | 36 | 6 | 36 | 36 | 36 |
| a heading that is not there | 7 | 7 | 7 | 0 | 7 | 7 | 7 |
| a path shown that is not its target | 19 | 19 | 19 | 0 | 19 | 19 | 19 |
| a slash before the path | 35 | 25 | 35 | 6 | **6** | 35 | 35 |
| a slash after a file | 28 | 17 | 28 | 6 | 28 | **6** | 28 |
| a `[` before the link, and a wrong path | 19 | 19 | 19 | 0 | 19 | 19 | **0** |
| a web address | 37 | 37 | 37 | 6 | 37 | 37 | 37 |
| a title | 37 | 37 | 37 | 6 | 37 | 37 | 37 |
| a link by reference | 37 | 6 | 37 | 6 | 37 | 37 | 37 |
| no link at all | 1 | 1 | 1 | 1 | 1 | 1 | 1 |
| given up: the slash of a folder lost | 8 | 8 | 0 | 0 | 0 | 0 | 0 |
| given up: a `./` before the path | 19 | 19 | 0 | 0 | 0 | 0 | 0 |
| given up: no link shows its path | 1 | 1 | 0 | 0 | 0 | 0 | 0 |

The 6 that stay red with `README.md` out are of `TestTheReadmeLeadsToEachPage`, which wants a link to each page.

**The members.** In the tables of `docs/program.md` 13 rows name a member. A row out, twice, renamed, one more after it, and one more with no words: 10 of 13 seen before and today, in each of the five. The other three rows are of the table of a colour, which has a test of its own, not run here. Each of the 10 members of a style taken out of the schema, and one more there: all seen, before and today.

## Surface

None: only tests and `.ai-docs/`.

## Rollout

It takes effect with the push. Nothing for the owner to do after it. The signal to go back: a dead link in `README.md` that reaches `main`.

## Checks

- `go test ./tokens ./docs`, those that open a browser too: pass. golangci-lint 2.16.0 on both, with the configuration of the repository: no issue.
- Not run here, by the word of the manager session: the check of the whole repository, which it runs on what it pushes. CI runs it again, with every unit test.

## Verified

- Every row of the two trials, on the final code. `go test -list`: the three names go from `tokens/`, and none comes.
- **Not verified:** how a forge opens a link with a slash too many.

## Way back

Revert the commit: the three tests come back.

## Independent critique

- Level: normal, because the change is two-way and takes tests out of the pipeline.
- Critic: `.claude/agents/critic.md`.
- Count: 3 findings: 3 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. 1 important, 2 minor. Cost: 92,873 tokens, 5 minutes.

### Brief

Whole in `2026-12-30-implementation-structure-of-the-code-2b/critique.md`, "Brief".

### Reply

Whole in the same file, "Reply".

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, with its fix | in the first draft both faults passed. Today 35 of 35 and 28 of 28 are seen, and each half of the fix has faults that it alone sees | `held:` `.claude/skills/implementa/SKILL.md`, "run the old and the new on the same faults": they were run, and the list of the faults lacked what `path.Join` takes away. The class has come back: "To decide" |
| 2 | Accepted | `docs.md` names the three faults given up | — |
| 3 | Accepted, with its fix | 19 of 19 seen, none without it | — |

### To decide

1. A line of a skill, for the user: the manager session takes it to them. It does not hold this change back. In `.claude/skills/implementa/SKILL.md`, at the end of "A check whose code changes", and in its copies: "Where the new one cleans what it reads, as `path.Join` does, each thing that it takes away is a fault of the list." It would have caught finding 1. **Open, with yes as the advice.**

### Rebuttal

None: nothing was rejected.

## Sources

- The plan, 2b; `.ai-docs/code/docs.md`, `.ai-docs/code/tokens/tests.md`, `.ai-docs/code/internal/views.md`.
- The Figma file, read only, on 2026-12-30: nothing in it touches these tests.
- Commands: Go 1.27.5 and golangci-lint 2.16.0, with the configuration of the repository, in scratch copies.
