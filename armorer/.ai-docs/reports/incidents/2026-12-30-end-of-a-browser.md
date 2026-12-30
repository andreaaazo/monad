<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Incident end of a browser, 2026-12-30

- Skill: `/sre-indaga`
- Commit: `c011b247`, in the worktree `one-answer-once-the-context-ends`
- Severity: SEV 2. The unit tests went red on the default branch, by chance, on a commit that changes documents alone.

Asked of the session `manager-sessioni-claude`, which answers on the user's delegation:

| Asked on 2026-12-30 | Recommended | Answer |
| --- | --- | --- |
| The fix: A, the package says the end of the context that its caller gave; B, a looser test; C, wait for the library | A | **A** |
| The tests: A, two; B, the first alone | A | **A.** The second was written again after the critique: the one that was asked killed a browser, and could go red by chance |
| An ADR | none | **None:** the reason goes in the document of the package |
| The line for the checklist, in "Root cause" | add it | **Waiting for the user:** the session brought it to them, word for word |

Words used here. *A context*: the value by which a Go program tells its parts to stop, by hand (`context canceled`) or at a limit of time (`context deadline exceeded`). A context may have children, which end with it. *The library*: `chromedp` 0.24.8, which drives the browser. *The pipe*: the channel by which the two speak. *A command*: a call of `internal/browser/`, as `Evaluate`. *The moment*: the instant when the context of the browser has ended and the one of its page has not.

## Summary

- `TestBrowserEndsWithItsContextAndStillSaysWhatItKnows` failed in CI: a command said "lost the connection to the browser: read |0: file already closed: context canceled" where the test wants "context canceled".
- The test is right. The package gives two answers for one fact, the end of the context, and at a limit of time the second one is wrong: "canceled", where the limit had passed.
- The cause is an order of events. Go ends a context first and its children after. In between, the library has closed the pipe and the page does not know why.
- The fix is written and tried in a scratch copy: six lines in one file, and two tests. No code has changed yet.

## Impact

- **The default branch:** run 52762345674 is red, by the job `Test (Nix)` and then `Gate`. Nothing is deployed from here, and nothing was lost.
- **Any later run** can go red with no fault in its change. How often is not known. Of the 24 failed runs of `ci.yml` since the library came in, this one alone failed in that job.
- **Who reads the package:** the tests of `tokens/`, `fonts/` and `docs/` each give a minute. When it passes, their first line may name a lost connection and a cancel. Their clean-up then says `context deadline exceeded` too, so the reason is there, one line later.

## Way back

None needed for a system: none runs this code. To make the run green, run its failed jobs again: `gh run rerun 52762345674 --failed` (the flag is in the help of the installed `gh`). A red of this test is this fault when its words hold "lost the connection to the browser" and "context canceled".

## Timeline

| When, at +01:00 | What | Source |
| --- | --- | --- |
| 2026-12-29 20:22 | The library comes in, and with it the cause and the row of the test that sees it | `54959e7a` |
| 2026-12-30 14:43:14 | `c011b247` is pushed to the default branch, and its run starts | run 52762345674 |
| 14:44:39 | The test fails | the log of `Test (Nix)`, lines 868 to 876 |
| 15:02 | This investigation starts | this run |
| 15:07 | The same words come out in a scratch copy | this run |
| 15:09:45 | `Gate` fails | run 52762345674 |

## Root cause

**The trigger:** the test ends its context 100 ms after it began to open a second page. On that machine the page was still opening, so a command was waiting for an answer.

**Why, one step at a time:**

1. Why the other words? The library makes them in `lostError`, when the pipe is lost and the context of the command has not ended. When it has, it says the end of the context: "A canceled ctx wins". *Verified:* `browser.go:325-336` of `chromedp` 0.24.8.
2. Why was the pipe lost? The library closed it itself: "file already closed" is what a read says of a file that its own program closed. Its loop stops when the context of the browser ends, and closes the pipe on its way out. *Verified:* `browser.go:338-339`, and the `ctx.Done()` of its loop.
3. Why had the context of the command not ended? Each page has a context of its own, a grandchild of the one of the browser. Go ends a context, wakes who waits for it, and only then goes on to its children. *Verified:* `cancelCtx.cancel`, `src/context/context.go:550-575` of Go 1.27.5.
4. Why did two commands in a row see it? The thread that ends the contexts was stopped in between, as on a busy machine. *Inferred* for that run; measured below.
5. **The root:** `internal/browser` gives the page a context that ends after the one of the browser, and passes on the words of the library as they are. The library compares the loss with the context of the command alone, which is not the one that closed the pipe. Nothing in the package asks the context that its caller gave, the only one that knows the reason.

**The trials:**

| Trial | Result |
| --- | --- |
| The page keeps a context that does not end, `context.WithoutCancel`; the browser's ends | the words of the log, each time, with no load. At a limit of time too: "context canceled", and `errors.Is(err, context.DeadlineExceeded)` is false |
| The test as it is, with a pause of 5 ms in Go between a context and its children (`source/pause-in-go.diff`) | red 3 times in 80, with the words of the log. With the fix, 0 in 85: too few to prove it alone |
| The same pause, the end at seven moments of the opening of a page (`source/when_test.go`) | the other words in 23 of 42: 12 of 12 at 5 and 15 ms, 9 of 12 at 30 and 60, 2 of 6 at 100, 0 of 12 at 200 and 400. With the fix, 0 of 42 |
| No browser and no change to Go: the same tree of contexts and a pipe, on two busy cores (`source/window.go`) | the moment is seen 623 times in 1,127,345 ends, and in 621 of them by a second command too |
| **The real browser on two busy cores, with no change to Go** (`source/load_test.go`) | **not seen: 0 in 485, then 0 in 419 with eight more programs on the same cores** |

So the words, the order and the moment are each shown, and the whole of it was seen in CI alone.

Why the second trial is red so seldom: once a page is loading, the library waits for the context alone, and no longer for the pipe. Both conditions are needed, a command that waits for an answer and an end caught halfway. A slow machine makes both likelier.

**What it is not.** The line "writing message: write |1: broken pipe" of the same log comes from another test, `TestBrowserKeepsItsFilesInItsFolderAndSaysWhyItStops`, whose false browser stops at once: it writes that line when run alone.

**Why the tests did not see it before:** the row that sees it is as old as the cause, and leaves the order to a clock of 100 ms. The 152 faults that a test judged when the library came in each change the code, and none the order of events.

**The skill that let it pass:** `/implementa`, in the work of 2026-12-29.

**The proposal,** for the user: in `.claude/skills/revisiona/checklist.md`, section "Tests", which `/implementa` reads too. *Waiting for the user.* No case of an evaluation goes with it: `/revisiona eval` has none yet (`.ai-docs/evals/README.md`).

> - A test that ends something while it works, as a context or a process, also sets by hand the moment before the part that waits knows it: an order that only a busy machine gives is never left to a clock.

## Detection

- **What told the owner:** CI on the default branch, 18 hours after the cause, on a commit that does not touch the package.
- **What should have:** a test that sets the moment by hand, on the first day.

## Fix

Drivers, in order: one fact has one answer, and the true one (principle 11); a test is red only for a fault (principle 14); the smallest change (principle 10).

| Option | One true answer | Red only for a fault | Size |
| --- | --- | --- | --- |
| Status quo | no | no | none |
| **A. The package says the end of the context that its caller gave, when that has ended and the error is a cancel** (chosen) | yes | yes | six lines of `browser.go` |
| B. The test takes both answers | no: "canceled" at a limit of time stays, and no test sees it | yes | one line |
| C. The library is mended, and we wait | yes | not until then | none here; 0.25.0 and its default branch at `d7f63415` have the same function |
| D. Back to the client written here | yes | yes | 392 lines, which ADR 0155 replaced |

- **A wins** on the first driver alone, and not on a harm that was seen: the error of the package is false at a limit of time. It stays right once the library is mended.
- **The case for B, the runner-up:** all three callers print the true reason one line later, so no one was misled yet. B is one line, keeps no second context, and leaves the mend where the defect is, in the library. It loses because a false error stays in the package, and the next caller may not write that line.
- **What A costs:** while the context lives, a command after the browser died by itself says "browser process exited: signal: killed", or only "context canceled" when the system takes more than a second to tell of the death. Once the context has ended, each command says its end, and no longer the death. One more condition would keep the first reason, and was tried. It was left out: every caller stops at the first error, and one rule is easier to hold.
- **What A leaves as it is:** `Close`. When the context ends while it waits for the browser to go, it gives no error; earlier, it says the end. It was so before, and the callers join the error of their context for it.
- **Its door:** two ways. A revert undoes it.

**Actions:**

1. **The package.** `source/fix.diff`, its part in `internal/browser/browser.go`: the browser keeps the context it was given, and `explain()` asks it. `git apply --unidiff-zero -p1` from the root of Armorer.
2. **The tests** of "Regression test", in the same diff.
3. **The document.** `.ai-docs/code/internal/browser.md`: once the context has ended, a command on a page names its end, and the faults of the page before it; and why. `Close` is not one of them, as its line there says. The open point that this run wrote goes.

**For the library,** if the user wants to open it at `chromedp/chromedp`. No issue there holds these words, by a search of 2026-12-30:

> **A command can return "lost the connection" and `context.Canceled` when the deadline of a parent context has passed**
>
> With v0.24.8, and the same code in v0.25.0: start a browser on a context with a deadline, then run commands on a child from `NewContext`. When the deadline passes, `context` closes the `Done` channel of the parent before it cancels the children. In between, `Browser.run` returns and closes the pipe. A command that waits on the child context then sees `LostConnection`, and `lostError(ctx)` finds `ctx.Err() == nil`. It returns `lost the connection to the browser: read |0: file already closed: context canceled`, and `errors.Is(err, context.DeadlineExceeded)` is false.
>
> The comment of `lostError` says that a canceled context wins. It could also check the context that `run` was given: when that one is done, its error is the reason.
>
> To reproduce it without a race: run the command on `context.WithoutCancel(child)`, then end the parent.

## Regression test

Two unit tests, in `internal/browser/end_test.go`, a new file:

| Test | It wants | On `c011b247` | With the fix |
| --- | --- | --- | --- |
| `TestBrowserSaysTheEndOfItsContextBeforeItsPageKnowsIt` opens the real browser and holds the moment: the page does not know the end | "context canceled" and nothing else, then the same from `Close` | red, with the words of the log | green |
| `TestBrowserSaysTheEndOfItsContextForACancelAlone` gives `explain()` three errors, with no browser | a lost pipe is the limit of time once that has passed; a fault of the page stays; a lost pipe stays while the context lives | red: "context canceled" for a limit of time | green |

- **No clock decides them.** Under eight busy programs on two cores, 150 runs of the pair are green, and so are five with the end of each process made slow.
- **The second guards the fix:** without its first condition, a command on a dead browser would give no error at all. Six faults put in the fix by hand are each caught by one of the two.
- With the fix, all the tests of the package pass three times in a random order, and the lint and the format find nothing.

## Lessons

- **Went well:** the failure printed the whole of what was said, so its words led to the line of the library.
- **Went badly:** a search of the logs of the failed runs first gave zero for the run known to be red. It had read nothing, and only that run showed it.
- **Went badly:** the first form of the second test left an order to a clock of the library, which is the fault that this report is about. The critic found it.
- **Luck:** the fault showed on a commit of documents, where no one could take it for the change.

## Independent critique

- Level: normal, because it is an incident of SEV 2, whose fix touches no part that `.ai-docs/overview.md` calls critical.
- Critic: `.claude/agents/critic.md`, once, with an empty context.
- Count: 10 findings: 10 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 168,362 tokens, 23.7 minutes.
- The brief and the reply, word for word but for the paths of the machine: `.ai-docs/reports/incidents/2026-12-30-end-of-a-browser/critique.md`. **No critic read what changed after it.**

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, important: the second test is written again with no browser and no clock | its pause run again: red 3 in 3. The new pair under the same pause: green 5 in 5 | `bar:` the line proposed in "Root cause", with this as its second case |
| 2 | Accepted, important: the first test closes its browser and has a limit of a minute; the second starts none | the tests in `source/fix.diff` | `held:` `internal/browser/crash_test.go`, which has both |
| 3 | Accepted, important: the words of that red are lost, so its cause is not known. The pair it judged is gone | the new pair, under eight busy programs on two cores, with all its words kept: 150 runs, no red | `work:` a red whose words a filter cut |
| 4 | Accepted, important: "What A leaves as it is" and action 3 leave `Close` out, and its document says why | its trial run again: of 20 ends inside `Close`, 19 with no error | `held:` `.claude/skills/sre-indaga/SKILL.md`: "Evidence names its source" |
| 5 | Accepted: "What A costs" says the second | the run of finding 1 | |
| 6 | Accepted: the trial was run 60 more times on each copy, and the table says that it proves little alone | 1 more red in 60, and none with the fix | |
| 7 | Accepted: `source/load_test.go` is in, and was run again with more load | 0 in 419 | |
| 8 | Accepted: the new test ends by a cancel, which the library says nothing of | `target.go:413-416`; no such line in the 150 runs | |
| 9 | Accepted: the document says "names its end" | its trial run again: 50 bare in 50. The other words are in `chromedp.go`, `attachTarget` | |
| 10 | Accepted: 152 | the report it names | |

No new proposal comes from the `held:`: each line is there, and the draft did not follow it.

### Rebuttal

None: no finding was rejected.

## Sources

Read or run on 2026-12-30:

- The log of `Test (Nix)`, run 52762345674, kept by the session `manager-sessioni-claude` and not in the repository. The jobs of the 24 failed runs of `ci.yml` from 2026-12-29 19:22 UTC to 2026-12-30 13:43 UTC, through `gh`, read only.
- The code and the documents at `c011b247`: `internal/browser/`, its three callers, ADR 0155, the report of 2026-12-29 that brought the library in, the principles and the checklist.
- `chromedp` 0.24.8, in the module cache: `browser.go`, `chromedp.go`, `target.go`, `allocate.go`, `nav.go`. The same function in 0.25.0 and on its default branch at `d7f63415`, through `gh`.
- Go 1.27.5, as pinned: `src/context/context.go`.
- The Figma file, through its MCP server, read only: the pages match the inventory of `.ai-docs/topics/design.md`; Strategic Foundations, Visual Alignment and the five cards of Color Specification. Nothing in it speaks of this fault.
- Every trial ran in `<scratch>`, copies of the commit outside `<repo>`, with a limit on its memory and time. The programs of `source/` go in `internal/browser/`, but for `window.go`, which runs alone; `pause-in-go.diff` is given to `go test -overlay`, and changes no installed Go.

Not verified: the whole unit tests of the repository with the fix, which `/implementa` runs. How often the fault comes in CI. That the thread was stopped in that run, which is inferred from the words.
