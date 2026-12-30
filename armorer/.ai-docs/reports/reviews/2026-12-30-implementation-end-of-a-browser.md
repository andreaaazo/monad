<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of end-of-a-browser, 2026-12-30

- Skill: /implementa
- Commit: written on `d42899c6`, which the default branch has as `a93ace15`, and brought onto `6afbff24`, in the worktree `one-answer-once-the-context-ends`.
- Answers: `.ai-docs/reports/incidents/2026-12-30-end-of-a-browser.md`, which it never changes.

## Agreed

- Actions 1, 2 and 3 of that report, as one change. The session `manager-sessioni-claude` asked for it, by delegation of the user, with the second test as it was written again there, with no browser.
- **Level: normal.** The door is two-way, and the change reaches the tests that CI runs.
- The line proposed for the checklist waits for the user, and is not in this change.

Words used here, as in that report. *A context*: the value by which a Go program tells its parts to stop, by hand (`context canceled`) or at a limit of time (`context deadline exceeded`). *The library*: `chromedp` 0.24.8, which drives the browser. *The moment*: the instant when the context of the browser has ended and the one of its page has not.

## Points

| # | Point | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| 1 | Done: the browser keeps the context that its caller gave. Once that has ended, `explain()` says its end in place of a cancel | `internal/browser/browser.go`, six lines | two ways, a revert | the two tests of point 2; "Verified" |
| 2 | Done: two tests | `internal/browser/end_test.go`, new | two ways | each red without point 1, below |
| 3 | Done: what a command says once the context has ended, and why; what is said of a browser that dies by itself; what no test holds. The open point is gone | `.ai-docs/code/internal/browser.md` | two ways | read against the code |

**The tests, without point 1:**

| Test | It says |
| --- | --- |
| `TestBrowserSaysTheEndOfItsContextBeforeItsPageKnowsIt` opens the real browser and holds the moment | "lost the connection to the browser: read \|0: file already closed: context canceled", where it wants "context canceled": the words of the red in CI |
| `TestBrowserSaysTheEndOfItsContextForACancelAlone` gives `explain()` three errors, with no browser | "the browser dies: <nil>: context canceled", where it wants "context deadline exceeded" |

**The faults,** by `source/faults.py`, which lists them from the diff and seeds one at a time; `source/faults.txt` is what it said. Of 20, a test of the package sees 18. The two left change no reason that is said:

| Left | Why |
| --- | --- |
| the context of the library's own start, `started`, in place of the one given | it is a child of it, and ends with it |
| a limit of time said by the library is replaced too | it takes away only the place where the library waited, as "unable to execute DOM.enable" |

**Not as the diff of the incident:** the error that the second test gives carries the exit of the browser's process too, as the library makes it. So the test also holds that a death is no longer said once the context has ended (finding 1 of the critique).

## Surface

None: no system runs this code.

## Rollout

None: only the tests call the package. It takes effect with the next run of CI on the default branch.

- **After the push,** read the job `Test (Nix)` of `ci.yml`. Its red would name one of the tests above, or "lost the connection to the browser".
- **The signal to go back:** one of the two new tests red with no change to the package.

## Checks

- **The unit tests of Armorer,** `task test:unit`: green, before the last change of the second test. After it, the tests of `internal/browser/` and those of `tokens/`, `fonts/` and `docs/` that open a page are green again, as the run with no fault of `source/faults.py`.
- **The lint and the format of the Go module:** nothing found, on the final code.
- **The fast checks and the lint of the commit messages** run on the commit itself, after this report: their result is in the reply of the session.
- **Only CI can show** the tests on its own machine, where the red came: the job `Test (Nix)` of the next run on the default branch.

## Verified

- **The three commands at a real limit of time,** with the moment held, by `source/commands_test.go`. `Evaluate`, `Print` and `Capture` each say the wrong reason in 3 of 3 on the code before, and "context deadline exceeded" in 3 of 3 now.
- **The library and Go** are as the report of the incident read them: `lostError` in `browser.go` of `chromedp` 0.24.8, `cancelCtx.cancel` in `src/context/context.go` of Go 1.27.5.
- **Who uses the package:** the interface is the same. No test of `tokens/`, `fonts/` or `docs/` reads the words that changed. The session `armorer-controllo-pagine`, which works on two of them, was told of the lines and has no conflict.
- **Not verified:** the fault with the real browser and load alone. It was never seen here, in 904 tries on the code before, so its absence now proves nothing. The held moment is the proof.
- The Figma file was not read in this run: its MCP server is not in this session. The session `manager-sessioni-claude` said to go on, since nothing is drawn here. The run of the incident read it the same day.

## Way back

`git revert` of this commit. The words of before come back, and the red by chance with them. Nothing is kept anywhere.

## Independent critique

- Level: normal, because the change is a two-way door that reaches the tests of the pipeline.
- Critic: `.claude/agents/critic.md`, once, with an empty context.
- Count: 4 findings: 4 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 127,895 tokens, 6.5 minutes.
- The brief and the reply, word for word but for the paths of the machine: `.ai-docs/reports/reviews/2026-12-30-implementation-end-of-a-browser/critique.md`. **No critic read what changed after it.**

### Verdicts

All four are minor, so none owes a lesson.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: the second test holds the choice now, with no new row | its narrower condition is the twentieth fault of `source/faults.py`: the second test is red with it | |
| 2 | Accepted: the document says "unless the page broke the browser" | its trial run again: "it breaks the browser, or takes too much memory", before and after the end | |
| 3 | Accepted: the document says that the library may also call the connection lost | its two outputs read, and the goroutine after `<-browser.LostConnection` in `allocate.go` | |
| 4 | Accepted: "seen once, in CI" stands by the cancel, and "tried" by the limit | the test that was red ends its context by hand | |

The runner-up of the critic, to keep the death once the context has ended, was put aside in the report of the incident, whose fix the session `manager-sessioni-claude` agreed to. The critic does not ask to open it again.

### Rebuttal

None: no finding was rejected.

## Sources

Read or run on 2026-12-30:

- The code and the documents at `d42899c6`: `internal/browser/`, its three callers, ADR 0155, the principles, the checklist, "Design characteristics" of `README.md`.
- `chromedp` 0.24.8, in the module cache: `browser.go`, `allocate.go`. Go 1.27.5, as pinned: `src/context/context.go`.
- `source/faults.py` starts from the script of the same name in the report of 2026-12-29 on `chromedp`.
- Tools: Go and `golangci-lint` through `mise`, at the versions that the repository pins; Git and Python 3 of the machine. Every trial ran in `<scratch>`, copies outside `<repo>`, with a limit on its memory and time. `source/commands_test.go` goes in `internal/browser/` of a copy.
