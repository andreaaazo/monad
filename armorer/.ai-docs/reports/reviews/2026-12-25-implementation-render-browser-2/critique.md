<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The mutation trial of the fixes of render-browser, 2026-12-25

One general-purpose subagent, on a scratch copy of `1b6c4ce4`. Word for word, but for the home of the
user, which is `~`.

## Brief

> You run a mutation trial: you plant small faults in changed code, one at a time, and report which unit test sees each. You change nothing in the working tree, and you judge nothing else.
>
> The work: in the git worktree ~/Dev/monad/.claude/worktrees/render-browser, project `armorer/`, the fixes 1 to 10 of a review, `armorer/.ai-docs/reports/reviews/2026-12-25-render-browser.md`: `git show 1b6c4ce4` shows them. They touch `armorer/internal/browser/browser.go`, its tests `browser_test.go` and `crash_test.go`, one test of `armorer/tokens/browser_test.go`, and two docs. The package starts the pinned Chrome headless shell, speaks to it through a pipe, opens a page, runs a script in it and prints it.
>
> Read first, in this order: `armorer/CLAUDE.md` (its rules bind you: principles, commands), `armorer/.ai-docs/code/internal/browser.md`, that review, then the diff, `browser.go` and its two tests.
>
> What to do:
> 1. Work only in the scratch copy `~/.claude/jobs/8e24ad3e/tmp/trial2/`, which holds the project as it is in the worktree. Never write in the worktree, never use `git stash`, never push.
> 2. Before any change, see the tests pass there.
> 3. Make six small faults, one at a time, in what the diff changed: `afterFaults`, `ask`, `call`, `next`, the loop and the refusal of `Open`, the reads that take half a pair of UTF-16, all in `browser.go`; `fileAddress` in `tokens/browser_test.go`; and, for one or two of them, the helper `emptyAfter` or `fileAddress` of `internal/browser/browser_test.go`. Never in what a test asserts. A script changes every single token alone, so do not repeat those (a string, a number, a name, a comparison, a condition forced true or false, a line deleted). Think of what a tired engineer would really get wrong here: a known fault said twice, lost, or in the wrong order; a fault of one page said of the next; an error that hides its cause or can no longer be matched with `errors.Is`; an address that names the wrong page; a version read from the wrong place; a wait that never ends. Each must be a fault whose result differs for some real page or some real state of the machine: name it, and what the right and the faulty code do there.
> 4. For each, run the tests, put the file back, and note the test that failed, or "survived".
>
> How to run, always with this ceiling and this lock, one browser run at a time (the machine is shared; the lock is also mine, so a run may wait):
> `. ~/.claude/jobs/8e24ad3e/tmp/env.sh; cd ~/.claude/jobs/8e24ad3e/tmp/trial2/armorer && flock -w 110 ~/.claude/jobs/8e24ad3e/tmp/browser.lock systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 100 nice go test -vet=off -count=1 -timeout 60s ./internal/browser` and, when it stays green, the same with `-run Browser ./tokens`.
> An exit of 137 or 124 is a fault that was seen, not a trial to run again. No long or fuzz test. No WebFetch. Leave the scratch folder where it is.
>
> Report, short: for each of the six, the file and line, the change in one line (old -> new code), the page or the state it breaks with and what the right and the faulty code do, and the test that failed, or "survived". For each survivor, the smallest test that would kill it, tried: green on the right code, red on the fault. The change may add at most five lines more in all, so say how many lines each such test costs. If on the way you find a page or a state where the code as it is does something wrong, or its doc says something false, name it first.

## Reply

> All six faults survived the tests as they are. Five added lines in all kill the six: each fault was tried with only its own killer and went red. The five killing edits together were green three times on the right code, with 0 issues from golangci-lint 2.16.0 on the two packages. The baseline was green too.
>
> ## First: where the code or its doc is wrong today
> Probed on the unmodified code with the pinned browser.
>
> **1. A page that breaks the browser after it has opened is blamed on the next page.**
> - How I got there: a sound page opens, then `Page.crash` arrives between two commands. This stands in for a timer that eats the memory.
> - The next `Open` of a sound page says `wait for Emulation.setDeviceMetricsOverride: it breaks the browser, or takes too much memory`, and does not open it. The same `Open` asked again works.
> - `browser.md` says "A page that breaks the browser is said apart, and the next page opens". That is false here.
>
> **2. A page that breaks the browser while it loads is said without its address.**
> - `Open` gives only `it breaks the browser, or takes too much memory`, so nothing says which page. This is finding 1 of the review again, on the other way out (`browser.go:230`).
>
> **3. "Each later one, before a fault of its own" holds only for a command that is refused or a browser that is dead.** With a fault already known:
> - `Evaluate("throw 'own'")` and a result of the wrong type say only the old fault; their own is lost.
> - `Open("file:///gone/page.html")` says only the old fault and never names the address. The same happens when the first page throws late, from a timer.
> - `Open` of a second, sound page never navigates: `location.href` is still the first page.
> - All of these are errors, so no page passes wrongly.
>
> **4. Very rare, and loud:** `Evaluate` of an object with two names that are different halves (`{"\ud83d":1,"\ud83e":2}`) fails with `duplicate object member name`, because both become U+FFFD.
>
> ## The six faults
>
> **1. `browser.go:204`, `Open`: a new page forgets the old faults. Survived.**
> - Change: nothing -> `browser.faults = nil` as the first line of `Open`.
> - State: a page throws late (a timer, a worker), then another page is opened. Right: the next `Open` says it. Faulty: it is lost and the next page looks right.
>
> **2. `browser.go:323`, `call`: a page known to be faulty is not asked again. Survived.**
> - Change: `return browser.afterFaults(browser.ask(...))` -> the same, after `if len(browser.faults) > 0 { return browser.afterFaults(nil) }`.
> - State: a page has thrown, then a command is refused. Right: both are said. Faulty: only the old fault, and the command is never sent.
>
> **3. `browser.go:223-225`, `Open`: the refusal is read after the loop that waits for the `load`. Survived.**
> - Change: the block `if opened.ErrorText != "" {...}` moved below the `for`.
> - State: an address that the browser downloads, as `data:application/zip,`. Right: `net::ERR_ABORTED: data:application/zip,` in 10 ms. Faulty: it waits until the limit. The missing file of today's test does not show it.
>
> **4. `browser.go:194`, `Evaluate`: halves are cleaned by hand. Survived.**
> - Change: `json.Unmarshal(evaluated.Result.Value, result, jsontext.AllowInvalidUTF8(true))` -> ``json.Unmarshal(regexp.MustCompile(`\\u[dD][89a-fA-F]..`).ReplaceAll(evaluated.Result.Value, []byte(`\ufffd`)), result)``
> - State: a page that gives a whole pair, any emoji. Right: the emoji. Faulty: two U+FFFD, with no error.
>
> **5. `tokens/browser_test.go:520-527`, `fileAddress`: only the name is escaped, not the folder. Survived.**
> - Change: `url.URL{Scheme: "file", Path: path}` -> `"file://" + folder + "/" + (&url.URL{Path: name}).EscapedPath()`, with `folder` from `filepath.Abs(".")`.
> - State: a checkout in `a#b`, tried. Right: green. Faulty: `ERR_FILE_NOT_FOUND`. By the review's finding 2, `a%41b` beside `aAb` would read the wrong checkout; I did not try that.
> - The test named "...WhateverItsFolder" holds only the name. The sentence now uncommitted in `tokens/tests.md`, "a test of its own holds that", is therefore not yet true for the folder.
>
> **6. `internal/browser/browser_test.go:394-399`, `emptyAfter`: the cleanup waits for the writer before it opens the pipe. Survived.**
> - Change: `errors.Join(<-written, reader.Close())` after `OpenFile` -> `ended := <-written` before `OpenFile`.
> - State: a test that ends before the browser reads the pipe, as when the browser is killed. Right: it ends. Faulty: it hangs until the limit of the package, and the other verdicts are lost.
>
> ## The tests that kill them
>
> | Fault | Edit | Lines | Red on the fault |
> | --- | --- | --- | --- |
> | 1 and 2 | `TestBrowserNamesWhatItCannotDo`: move the `Emulation` row to the end, with a new key, after one new row | +1 | that test, on each fault |
> | 3 | same test: one row more, after the `ERR_FILE_NOT_FOUND` one | +3 | that test, hangs to the 60 s limit |
> | 4 | `TestBrowserWaitsForThePromiseOfAScript`: a half, then a whole pair | 0 | that test |
> | 5 | `TestBrowserReadsThePageOfThisCheckoutWhateverItsFolder`: an absolute name, compared whole | 0 | that test |
> | 6 | `TestBrowserWaitsForAFontAskedForAtTheLoad`: a pipe that nobody reads | +1 | that test, hangs to the 60 s limit |
>
> ```go
> // 1 and 2, last in the map
> "the page fails: Uncaught 0": opened.Evaluate("reportError(0)", nil),
> "the page fails: Uncaught 0\nthe browser refuses Emulation.setDeviceMetrics": opened.Open(
> 	"about:blank", browser.Window{Width: -1, Height: 1, Scale: 1},
> ),
> // 3
> "the page fails: net::ERR_ABORTED: data:application/zip,": opened.Open(
> 	"data:application/zip,", browser.Window{Width: 1, Height: 1, Scale: 1},
> ),
> // 4
> err := start(t).Evaluate("new Promise((ok) => setTimeout(ok, 100, '\\ud83d\U0001f600'))", &got)
> if want := "\ufffd\U0001f600"; got != want {
> // 5
> got := fileAddress(t, "/a#b/c%20d?e")
> if want := "file:///a%23b/c%2520d%3Fe"; got != want {
> 	t.Errorf("opens %s, want %s", got, want)
> // 6, right after font := emptyAfter(t, 300*time.Millisecond)
> emptyAfter(t, 0)
> ```
>
> - The key for 1 and 2 is cut at `setDeviceMetrics`, and `done` became `ok`, only to stay within the 100 columns of the lint.
> - If five lines are too many, the row of 3 can replace the `file:///gone/page.html` row at no cost. The missing file would then lose its own assertion.
>
> ## Not covered
> - No fault was planted inside `afterFaults`, `ask` or `next` themselves. Fault 2 touches `afterFaults` only through `call`.
> - I tried none on `errors.Is`: no caller or test matches an error of this package today.
>
> ## State left
> - I wrote nothing in the worktree. It now holds one uncommitted change, to `armorer/.ai-docs/code/tokens/tests.md`, which is not mine.
> - In `~/.claude/jobs/8e24ad3e/tmp/trial2/` the project files are back to what I was given.
> - I added `run-trial.sh`, `plant.py N` (plants fault N, 0 restores), `kill.py 12 3 4 5 6` (applies the killing tests) and `keep/` there. To rerun, source `env.sh` first, then use `python3 -I`.
