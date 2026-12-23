<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the token source, increment 1, 2026-12-23

- Skill: /implementa
- Commit: written on `096f3af`, in the worktree `.claude/worktrees/colour-token-source`; the default branch read at `031a006`.
- Implements: `.ai-docs/reports/designs/2026-12-23-token-source.md`, pull request 1 of its Plan, with findings 9 and 14 of its review, `.ai-docs/reports/reviews/2026-12-23-design-token-source.md`, "ready with fixes".

## Agreed

- The mechanism that derives the steps of a ramp as design tokens: read what the files declare, derive the steps, write a token file. No token of Armorer enters, and no command calls it yet: both come with pull request 2.
- Level: full. A run that makes the fixes of a review has at least the level of that review (`.ai-docs/critique.md`). Alone, this is a two-way door that reaches the pipeline: normal.

## Points

| Point | State | Files | Door |
| --- | --- | --- | --- |
| `Declared`: the tokens as each file writes them, but for the generated one | done | `internal/dtcg/dtcg.go`, `open.go`, `declared_test.go` | two-way |
| `Write`: the bytes of a token file | done | `internal/dtcg/write.go`, `write_test.go` | two-way |
| `Generate`, and the group in the rule | done | `internal/ramp/generate.go`, `rule.go`, `ramp.go`, their tests | two-way |
| `group` in the neutral rule and its schema | done | `tokens/rules/neutral.json`, `neutral.schema.json`, `tokens/neutral_test.go` | two-way |
| Finding 9: `Write` refuses an alias and a path given twice | done | `internal/dtcg/write.go` | two-way |
| Finding 14: no claim that RFC 8785 fixes the indent | done | the doc comment of `Write`, `.ai-docs/code/internal/dtcg.md` | two-way |
| The docs | done | `.ai-docs/code/internal/dtcg.md`, `ramp.md`, `.ai-docs/code/tokens.md`, `.ai-docs/overview.md`, the open point of `.ai-docs/topics/design.md` | two-way |

768 lines added and 32 removed in the code, the data and the tests; 444 of the added ones are tests. No decision needs a new ADR: 0023 and 0024 hold them.

Where it differs from the design, the review or the trial they read:

- **`Write` has one rule in place of two checks:** each token must come back from the file as given, once. The fix tried in the review refused a node that already held something. It would also have refused a token outside any group, which is valid, and let the next token write over a name such as `$type`. Both tried on that fix.
- **`tokens/neutral_test.go`** also gains one case each for `from` and `to`, "inside a role". The new case for `group` showed that no test held the start of their pattern.

The proof of the tests:

- 10 new tests, and new cases in 7. With empty functions in place of the code, or with the old schema or the old rule, each was red. The three tests written later, to close a gap, were each seen red on the fault that showed it.
- Each line and condition written was undone or changed alone, in a scratch copy: 71 faults, 66 caught by a test, 2 refused by the compiler. The three that no test sees:

| Survivor | Why |
| --- | --- |
| a fault on closing the folder is dropped | the open point `internal/dtcg` had before: no test can make the folder fail to close |
| the folder is never closed | the same: nothing in the package shows it |
| the error of `Canonicalize` is dropped | nothing can cause it: its input was just made by `json.Marshal` |

- **On the real path:** this code, under the data and the command of pull request 2 in a scratch copy, makes the same bytes as the trial of the design, 22 signed neutrals. It makes them also from a broken generated file.

## Mutation trial

A subagent, on its own copy. Each fault was run again here, before and after the new tests.

| # | Fault | First result | Now |
| --- | --- | --- | --- |
| M1 | a file named in two spellings is read twice, and the excluded one is opened | survived | caught, `TestDeclaredReadsFileNamedTwiceOnce` |
| M2 | an equal token of two files comes once | survived | caught, `TestDeclaredGivesEachFileAsItIs` |
| M3 | only the first group of a file gets its type | caught, by a test of something else | caught, `TestWriteTakesTokensOfSeveralGroupsAndOfNone` |
| M4 | the tokens of the caller are put in another order | survived | caught, `TestWriteGivesTheWholeFile` |
| M5 | step 10 comes before step 9 | survived | caught, `TestGenerateOrdersStepsByNumber` |
| M6 | an end that a theme declares again, as an alias, is taken | survived | caught, `TestGenerateRefusesWhatItCannotDerive` |

It found no input that breaks a promise of the unchanged code, over 150,000 random lists given to `Write`. Its four remarks:

- **R1.** A link to the excluded file, under another name, is read. Written in `.ai-docs/code/internal/dtcg.md`: the rule is on names.
- **R2.** An end that lies in the group of the rule, and that a role names, is made again beside the one written by hand. `Load` refuses the two. Written in `.ai-docs/code/internal/ramp.md`; no rule of Armorer has this shape.
- **R3.** `Write` with no token gives a valid file with none. Right as it is: `Generate` refuses a ramp with no step.
- **R4.** The comment of `Declared` did not say the order. It does now.

## Surface

None: no command, dependency, port, secret or permission. `Declared` opens the files a document names through the same `os.Root` as `Load`, so a link that leaves the folder is refused; the test of `Load` covers the shared function.

## Rollout

- It takes effect at the merge, in the checks. Nothing is deployed, nothing calls it, and nothing old and new coexist.
- After the merge: `gh run list --workflow ci.yml --branch main --limit 1` reads "success".
- Signal to go back: the gate of CI red on `main` for a cause in these files.

## Checks

- The fast checks, on the final code: exit 0. The root check covers the strict lint, with no issue.
- The unit tests, `task test:unit`: exit 0.
- The title `feat(armorer): derive the steps of a ramp as design tokens`: accepted by `task lint:title`.
- Only CI shows: the root `task test:unit`, with every module in it.

## Verified

- The work merges with the default branch at `031a006` with no conflict (`git merge-tree`).
- This is the first increment of its design, so there is no earlier one to revert under it.
- The brand in Figma was read for this work today, by its design. This increment writes no colour, so it was not read again.

Not verified:

- That the encoder of Go keeps its indent from one version to the next. A test would show it.

## Way back

- Revert the commit: nothing uses it. Once pull request 2 merges, revert that one first.

## Independent critique

- Level: full, because it makes the fixes of a review at the full level.
- Critic: none in this run; at the full level the critics are those of `/revisiona`, which read the design. This run makes the fixes of a review "ready with fixes", so no second review follows.
- Trials: one mutation trial, 6 faults: 1 caught, 5 survived, all accepted and now caught; 4 remarks, 3 accepted and 1 rejected. Cost: 125,385 tokens, 2.7 minutes.
- The brief and the reply, word for word: `.ai-docs/reports/reviews/2026-12-23-implementation-token-source/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 | Accepted, fixed | run again: survived, then caught | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": a test sees only the conditions its fixture meets |
| M2 | Accepted, fixed | the same | `held:` the same line |
| M3 | Accepted, test added | caught for another reason: no test had two groups | `held:` the same line |
| M4 | Accepted, fixed | survived, then caught | `work:` a promise no one had written |
| M5 | Accepted, fixed | survived, then caught | `held:` the same file: "A fixture never gives the value that the fault would give" |
| M6 | Accepted, fixed | survived, then caught | `held:` the same line as M1 |
| R1 | Accepted, written in the doc | the guard compares names | `work:` a limit |
| R2 | Accepted, written in the doc | `TestLoadRefusesTokenThatTwoFilesOfTheSetsDeclare` holds the refusal | `work:` a limit |
| R3 | Rejected | `ErrNoStep` stops it before | — |
| R4 | Accepted, fixed | the comment, read | `work:` |

- These lines have come back before, in the implementation of the reader. The step after words is a test that fails on the class, and here it exists: this trial, which caught them before the commit. Nothing new is proposed.

### Rebuttal

- None: the one rejected has no gravity.

## Sources

All read on 2026-12-23.

- The design, its review, ADRs 0022, 0023 and 0024, at `096f3af`.
- Go 1.27.5: `go doc` of `encoding/json/jsontext.Value.Canonicalize`.
- golangci-lint, mise, Task and the other pinned tools of the repository, run in the worktree and in scratch copies.
