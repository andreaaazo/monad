<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of structure-of-the-code-2d, 2026-12-30

- Skill: /implementa
- Commit: `test(armorer): give the tests of the page of a program a file of their own`, after `test(armorer): give the tests of the changelog a file of their own`, on the branch `worktree-structure-of-the-armorer-code`.
- Answers: proposal 2d of `.ai-docs/reports/plans/2026-12-30-structure-of-the-code.md`.

## Agreed

- Proposal 2d: the page of a program has a file of its own. Lines move, none goes and no test changes. Yes by the session `manager-sessioni-claude`, delegated by the user, who asked for the files to be parted by topic, on 2026-12-30.
- Level: light, as the plan says: names, and where a test stands.

## Points

| # | Point | Files |
| --- | --- | --- |
| 1 | Done. The 18 tests of `docs/program.md`, the four functions that they alone use and the name of the page stand in one file. 17 tests come from `views_test.go` | `tokens/program_test.go`, new, 543 lines |
| 2 | Done. `TestAProgramIsToldWhichClaimStandsBesideItsProof` comes from `claim_test.go`. It landed after the plan, with `83291ca3`, and reads the same page | the same |
| 3 | Done. The doc names the file | `.ai-docs/code/docs.md` |

Each door is two-way. `tokens/views_test.go` goes from 1,434 lines to 930: the views as data, and their schema. `claim_test.go` loses 20. The tests stay in `tokens/`, as the plan says: they use its table, its views and its schema.

**The proof of the move,** before and after, on `tokens/`:

- The same declarations, by name, and the same lines of code, sorted and compared. Only the head of a file, its imports and the form of a constant differ.
- The same 198 tests by `go test -list`, and the same 1,241 results, tests and subtests, of those that open no browser: all pass.

## Surface

None: only tests and `.ai-docs/`.

## Rollout

It takes effect with the push. Nothing for the owner to do after it, and no signal to watch: a move that breaks does not build.

## Checks

- `go test ./tokens ./docs`, those that open a browser too: pass. golangci-lint 2.16.0 on `tokens/`, with the configuration of the repository: no issue.
- Not run here, by the word of the manager session: the check of the whole repository, which it runs on what it pushes. CI runs it again, with every unit test.

## Verified

- What "The proof of the move" says, with a script and by hand on the diff. Nothing is left unverified.

## Way back

Revert the commit.

## Independent critique

- Level: light, because nothing that runs changes and no assertion is touched.

No subagent ran.

## Sources

- The plan, 2d, and the docs of the paths.
- Commands: Go 1.27.5 and golangci-lint 2.16.0, with the configuration of the repository.
