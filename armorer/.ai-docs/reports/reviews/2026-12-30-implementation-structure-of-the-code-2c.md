<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of structure-of-the-code-2c, 2026-12-30

- Skill: /implementa
- Commit: `test(armorer): give the tests of the changelog a file of their own`, after `test(armorer): hold each link of the readme and of the pages in one test`, on the branch `worktree-structure-of-the-armorer-code`.
- Answers: proposal 2c of `.ai-docs/reports/plans/2026-12-30-structure-of-the-code.md`.

## Agreed

- Proposal 2c: the changelog has a file of its own. Lines move, none goes and no test changes. Yes by the session `manager-sessioni-claude`, delegated by the user, who asked for the files to be parted by topic, on 2026-12-30.
- Level: light, as the plan says: names, and where a test stands.

## Points

| # | Point | Files |
| --- | --- | --- |
| 1 | Done. The eleven tests of the changelog and the six functions that read a release stand in one file. Seven tests and the functions come from `tokens_test.go`, two from `space_test.go`, one from `extensions_test.go`, one from `views_test.go` | `tokens/changelog_test.go`, new, 313 lines |
| 2 | Done. The doc names the file | `.ai-docs/code/tokens.md` |

Each door is two-way. `tokens/tokens_test.go` goes from 1,236 lines to 999. The Go of the tests gains 12 lines, the head of the new file. The other tests that read `CHANGELOG.md` stay where they are: each lays it beside another document, on its own subject. `changelog()`, which seven files call, moves with 2e.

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

- The plan, 2c, and the docs of the paths.
- Commands: Go 1.27.5 and golangci-lint 2.16.0, with the configuration of the repository.
