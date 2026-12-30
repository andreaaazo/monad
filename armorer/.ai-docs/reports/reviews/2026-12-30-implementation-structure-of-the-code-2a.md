<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of structure-of-the-code-2a, 2026-12-30

- Skill: /implementa
- Commit: `test(armorer): load the files of the tokens once for all their tests`, over `eb1f4b5d`, on the branch `worktree-structure-of-the-armorer-code`.
- Answers: proposal 2a of `.ai-docs/reports/plans/2026-12-30-structure-of-the-code.md`.

Words used here: the *document* is `tokens/armorer.resolver.json` with the files that it names, as `dtcg.Load()` reads them. To *resolve* it is to ask it for the tokens of one view. A *race* is two tests that touch the same memory at the same time, one of them writing.

## Agreed

- Proposal 2a: the tests of `tokens/` load the document once. Yes by the session `manager-sessioni-claude`, delegated by the user, on 2026-12-30.
- Level: normal, as the plan says: a two-way door that reaches the pipeline, since each test stands on it. One critic.

## Points

| # | Point | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| 1 | Done. `load()` gives every test the same document, read by the first that asks | `tokens/tokens_test.go`, 6 lines more | two-way | below |
| 2 | Done. The docs say that the document is shared, that no check looks for a race, and that a time of 80 s is of before | `.ai-docs/code/internal/dtcg.md`, `.ai-docs/code/tokens/tests.md` | two-way | the faults below |

No ADR: the choice and its runner-up are in the plan, 2a, and it goes back with one commit.

**The time.** Two runs each, one after the other, of the tests that open no browser:

| | Processor | Clock |
| --- | --- | --- |
| before | 90 s, 90 s | 15.3 s, 14.3 s |
| after | 18 s, 17 s | 5.1 s, 4.6 s |

The two programs list the same 201 tests, and both pass.

**The faults.** Each in a scratch copy, on `internal/dtcg` and on `tokens/` without the browser:

| Fault | `internal/dtcg` | `tokens/` |
| --- | --- | --- |
| `loadOnce` reads another folder, or another file | — | 89 tests red |
| what `Resolve` gives is not a copy | 1 red, `TestResolveGivesValuesOfItsOwn` | 81 red |
| `Resolve` lays the files on the first one, in the document | 2 red | stops: "concurrent map writes" |
| `Resolve` writes in the document the name that is there | none | none. The race detector sees it |

So a test that leaned on a change of the document would be seen, and the last row is what the doc says that no check sees. After every test had run, the document was equal, field by field, to one just read. One run of the tests without the browser under the race detector found nothing.

## Surface

None: only tests and `.ai-docs/`.

## Rollout

It takes effect with the push. Nothing for the owner to do after it. The signal to go back: a test of `tokens/` that is red in CI on one run and green on the next, with no change between.

## Checks

- `go test ./tokens ./docs ./internal/dtcg`, those that open a browser too: pass, `tokens/` in 20 s. golangci-lint 2.16.0 on `tokens/`, with the configuration of the repository: no issue.
- Not run here, by the word of the manager session: the check of the whole repository, which it runs on what it pushes. CI runs it again, with every unit test.

## Verified

- The times, the faults and the list of the tests, on this machine, in scratch copies.
- **Not verified:** the race detector on the tests that open a browser; how long the sizes of a claim would take today, read again for each pair: the browser did not open in the scratch copy.

## Way back

Revert the commit: each test loads the files for itself again.

## Independent critique

- Level: normal, because the change is two-way and each test of `tokens/` stands on it.
- Critic: `.claude/agents/critic.md`.
- Count: 2 findings: 2 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Both minor. Cost: 105,520 tokens, 6 minutes.

### Brief

Whole in `2026-12-30-implementation-structure-of-the-code-2a/critique.md`, "Brief".

### Reply

Whole in the same file, "Reply".

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted | each token written again in its map at each call: `internal/dtcg` green, `tokens/` stops in two runs of two, "concurrent map writes". `dtcg.md` says it | — |
| 2 | Accepted | the sizes are read through `load()`, by its three calls. That the 80 s would be few now is inferred by the critic and not measured, so `tests.md` says only that they are of before | — |

### Rebuttal

None: nothing was rejected.

## Sources

- The plan, 2a; `.ai-docs/code/internal/dtcg.md` and `.ai-docs/code/tokens/tests.md`.
- Commands: Go 1.27.5 and golangci-lint 2.16.0, with the configuration of the repository.
