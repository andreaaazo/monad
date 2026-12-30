<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of structure-of-the-code-2e, 2026-12-30

- Skill: /implementa
- Commit: `test(armorer): read every document through one file of the tests of the tokens`, after `test(armorer): give the tests of the page of a program a file of their own`, on the branch `worktree-structure-of-the-armorer-code`.
- Answers: proposal 2e of `.ai-docs/reports/plans/2026-12-30-structure-of-the-code.md`.

## Agreed

- Proposal 2e: what several files share to read a document stands in one, and a name says what is inside. Lines move, none goes and no test changes. Yes by the session `manager-sessioni-claude`, delegated by the user, who asked for the files to be parted by topic, on 2026-12-30.
- Level: light, as the plan says: names, and where a test stands.

## Points

| # | Point | Files |
| --- | --- | --- |
| 1 | Done. The twelve functions that read `README.md`, a page or the changelog, whole or by a part, stand in one file, with the name of `docs/web.md`. They come from `sheet_test.go`, `type_test.go`, `tokens_test.go` and `views_test.go` | `tokens/pages_test.go`, new, 138 lines |
| 2 | Done. `schemas_test.go`, one letter from `schema_test.go`, is `official_test.go`: it holds our files to the official schemas | `tokens/official_test.go` |
| 3 | Done. The doc names both files | `.ai-docs/code/tokens/tests.md` |

Each door is two-way. `pages_test.go` holds no test. Two other files or more call each of ten of the functions; `readPage` serves three of those, and `inOneSpelling` one of them and `views_test.go`.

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

- The plan, 2e, and the docs of the paths.
- Commands: Go 1.27.5 and golangci-lint 2.16.0, with the configuration of the repository.
