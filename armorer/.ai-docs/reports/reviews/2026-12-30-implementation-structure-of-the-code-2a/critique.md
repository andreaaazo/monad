<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the implementation of structure-of-the-code-2a, 2026-12-30

Word for word, but for the paths of the machine.

## Brief

You are the independent critic of one change of Armorer, the design system in `armorer/` of the repository at <repo>.

Read first, in this order: `armorer/CLAUDE.md`; the bar: `armorer/.ai-docs/principles.md`, `armorer/.claude/skills/revisiona/checklist.md`, and the ADRs in force that the change touches, `armorer/.ai-docs/decisions/0022-*.md`, `0023-*.md`, `0034-*.md` and `0035-*.md`.

The work, not committed yet: `git diff HEAD` from the root of the worktree: `armorer/tokens/tokens_test.go` and `armorer/.ai-docs/code/internal/dtcg.md`. What was agreed is proposal 2a of `armorer/.ai-docs/reports/plans/2026-12-30-structure-of-the-code.md`: the tests of `tokens/` load its files once.

The question: "Find what is wrong. Each finding with evidence anyone can rerun." The fidelity of its docs too: read `armorer/.ai-docs/code/internal/dtcg.md`, `armorer/.ai-docs/code/tokens.md` and `armorer/.ai-docs/code/tokens/tests.md` first, write what they say of how the document is loaded and resolved and of what the tests hold, then find where the code does otherwise. Does the change do what was agreed, no less and no more? What did each test hold by loading the files for itself, that no test holds now? Read `internal/dtcg/` as the code that runs under it.

How to work: change nothing in the working tree. No WebFetch, no long test: nothing over two minutes. A trial goes in a copy that you make under <scratch>/crit4 (make it; copy `armorer/` there without `.ai-docs/reports`; a link named `monados` beside it to the `monados/` of the worktree makes the test of the links pass), each with a ceiling: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 nice timeout 110 <command>`, one at a time, and `-timeout 100s` for `go test`. Go is at <go 1.27.5>; set `GOWORK=off GOFLAGS=-buildvcs=false GOTOOLCHAIN=local`. In `./tokens` leave out the tests that open a browser: `-skip 'Browser|^TestAClaim|ThePageToCopy'`. golangci-lint is at <golangci-lint 2.16.0>, its configuration at `tools/checks/config/go/golangci.yml` of the worktree. In a scratch copy call `/usr/bin/python3 -I`, never `python3`. Never read `assets/`, nor `armorer/.ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives`. Run git only inside this worktree, and only commands that read.

Return a table of findings, numbered, each with its gravity by "Scale of gravity" of the checklist (blocking, important, minor), how sure it is (verified, reproduced, inferred), the evidence with path and line or the command and its output, and the fix you would make. Then what you checked and found right, in a few lines, and what you could not check. If you find nothing wrong on a point, say so: do not fill the table.

## Reply

- Given: the uncommitted diff (`armorer/tokens/tokens_test.go`, `armorer/.ai-docs/code/internal/dtcg.md`), the bar, four ADRs, and proposal 2a of the plan. Not given: any verdict of the author. The plan states its own results ("the same 189 tests give the same outcome", "one run under the race detector found nothing"). I reran both and did not take them as given.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.

**Verdict by the scale: ready.** Nothing blocking, nothing important, two minor findings, both in the docs. I found no fault in the code.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The new open point says the wrong thing about a write of the same value.** `dtcg.md:242-244` says a change that "writes the same value again is not" seen. The tokens of the document live in Go maps (`tokenFile.tokens`, `internal/dtcg/tokens.go`), and the Go runtime stops the program when it catches a map being written while another goroutine uses it. So such a write can be seen, always or at random. In practice, whoever adds a cache to `Resolve` gets a `fatal error: concurrent map ...` in `tokens/`, sometimes only one run in many. It ends the whole test program, hides the tests that had not finished, and names no test. The doc tells them to expect silence. With one load for each test this could not happen. | minor (a fact of `.ai-docs/`) | Three changes to `Resolve` in the scratch copy, run on `./tokens` without the browser tests. (a) `file.tokens[path] = declared` for every token at each call: 3 runs of 3 end in `fatal error: concurrent map iteration and map write`, while `./internal/dtcg` stays green. (b) The resolved value of an alias kept in the map, written once: `./internal/dtcg` green, 3 full runs of 3 green, then 2 of 25 runs of a subset (`-test.run "Token\|Role\|View\|Motion\|Style\|Chromatic"`) end in a fatal error. (c) A field written again (`document.name`, `document.sets`): 3 of 3 green, so there the doc is right. | reproduced | (a) passing on `./tokens` |
| 2 | **A reason in `tests.md` no longer holds after this change.** `.ai-docs/code/tokens/tests.md:267-268` says `claim_test.go` reads the signed sizes once for each medium, since "read again for each pair, they took 80 s of processor in the place of 8". That cost was mostly the load, which is now shared. The plan lists only `dtcg.md` as the doc to change for 2a. | minor | `claimSizes` calls `stylesOf`, which calls `resolve`, which calls `load` (`claim_test.go:500`, `type_test.go:792`, `tokens_test.go:1051`). A benchmark in the scratch copy: load and resolve 8.35 ms, resolve alone 0.23 ms, about 36 times less. | The ratio is reproduced. That the 80 s would now nearly vanish is inferred: the test needs the browser, which I did not run. | A run of `TestAClaim...` with the sizes read again for each pair that still costs tens of seconds |

**Fixes**

1. Replace the sentence "A change that gives other tokens afterwards is seen, here and there; one that writes the same value again is not: no task runs the race detector." with: "A change that gives other tokens afterwards is seen, here and there. One that writes the same value again is not seen in a field; in a map of the tokens Go may stop the whole program, `fatal error: concurrent map ...`, at every run or at random, and names no test. No task runs the race detector: run it by hand on such an error."
2. Date the figure and give its cause, for example "before the document was loaded once, read again for each pair they took 80 s", or drop the reason. The code can stay as it is.

**What each test held by loading for itself, and no test holds now**
- **Isolation.** A `Resolve` that writes in the document could not reach another test. Now it can, and the doc says so, apart from finding 1. A change that keeps the alias as resolved, and so gives other tokens, is still seen: `./internal/dtcg` fails (`TestPermutationsNameTheChoiceThatLacksToken` and one more), and `./tokens` failed 3 runs of 3.
- **The files read again during the run.** This proved nothing: no test of `tokens/` writes in the folder. `motion_test.go:55-61` writes its trial in a temporary folder and still calls `dtcg.Load` there itself, rightly outside the shared load.

**Runner-up:** one load for each test, 29 s by the plan. It keeps the isolation, needs no global variable and no `nolint`, and makes finding 1 impossible between tests. It loses on the size of the edit (19 helpers and 136 calls, by the plan; I did not count them again). That criterion is stated, and the choice stands.

**Right as it is**
- **What was agreed, no less and no more:** one `sync.OnceValues`, one changed call, one import, 6 lines net as the plan says, and the doc the plan names.
- **Same outcomes:** 1,244 results with subtests, 191 of them top-level passes, identical by name and outcome before and after. The plan says 189; I did not look for the reason of the difference.
- **The gain is real:** 89.5 s of user time before, 17.9 s after; 18.7 s of clock before, 8.5 s after.
- **Safe today:** `go test -race ./tokens` without the browser tests passes in 80 s. By reading, `Resolve` builds a new map in `merge`, `choose` clones the list of the sets, `fill` and `setPart` work on copies, and `clone` copies the fonts and the extensions. `Modifiers()` returns new lists, so the `slices.DeleteFunc` of `views_test.go:1524` is safe.
- **What `dtcg.md` says is held is held:** `TestChooseSharesNothingBetweenTwoInputs`, `TestResolveGivesValuesOfItsOwn` and `TestResolveGivesTheSameTokensTwice`.
- **A broken file is still told well:** with `space.tokens.json` cut short, the tests that load fail at their own line with `dtcg: Syntax in space.tokens.json`, and none panics.
- **No task has `-race`:** none in `tools/checks`, the scripts and task file of `armorer/`, the root `Taskfile.yml` or `.github`.
- **Lint and principle 7:** golangci-lint 2.16.0 with the configuration of the project gives 0 issues on `./tokens/...`. The `nolint` is a directive with its reason on its line, and the reason is true. ADRs 0022 and 0035 are respected; 0023 and 0034 are not touched.
- **The rest of the docs:** I found nothing else in `dtcg.md`, `tokens.md` and `tests.md` about loading and resolving that the code contradicts. I did not check every claim there on colours, contrast and the browser.

**Not checked:** the tests that open a browser, on either version; `task check` whole; the race detector over the browser tests. The working tree is as I found it: `git status` shows the same two modified files. The trials are in `<scratch>/crit4`.
