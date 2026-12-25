<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The mutation trial of render-browser, 2026-12-25

One general-purpose subagent, on a scratch copy of the work as it was before its fixes. The home of
the user is `~`; nothing else is changed.

## Brief

> You run a mutation trial: you plant small faults in new code, one at a time, and report which unit test sees each. You change nothing in the working tree, and you judge nothing else.
>
> The work: in the git worktree ~/Dev/monad/.claude/worktrees/render-browser, project `armorer/`, a new Go package, `armorer/internal/browser/` (`browser.go`, with `browser_test.go` and `crash_test.go`), not committed yet. It starts the pinned Chrome headless shell, speaks to it through a pipe, opens a page, runs a script in it and prints it. The test of the style sheet, `armorer/tokens/browser_test.go` with its page `armorer/tokens/testdata/browser/page.js`, now uses it: `git diff HEAD -- armorer/tokens`.
>
> Read first, in this order: `armorer/CLAUDE.md` (its rules bind you: principles, commands), `armorer/.ai-docs/code/internal/browser.md`, then `browser.go`, its two tests, and the diff of `armorer/tokens`.
>
> What to do:
> 1. Work only in a new scratch folder: `mkdir -p ~/.claude/jobs/8e24ad3e/tmp/trial && cp -r ~/.claude/jobs/8e24ad3e/tmp/after/. ~/.claude/jobs/8e24ad3e/tmp/trial/`: it holds the project as it is in the worktree. Never write in the worktree, never use `git stash`, never push.
> 2. Before any change, see the tests pass there.
> 3. Make six small faults, one at a time, in `browser.go` or in the functions `browse`, `openPage`, `pageAddress` and `fileAddress` of `tokens/browser_test.go`, never in what the tests assert. A script has already changed every single token alone (each comparison, number, message, name, switch, condition forced true or false, line deleted), so do not repeat those: `~/.claude/jobs/8e24ad3e/tmp/faults2.py`. Think of what a tired engineer would really get wrong when driving a browser by its protocol: an answer taken for another one, an event of another page or that comes before it is waited for, a fault of the page that is lost or that stops nothing, a wait that ends too early, a process or a file left behind, an error that hides its cause, a page that reaches out in a way nobody closed. Each must be a fault whose result differs for some real page or some real state of the machine: name it, and what the right and the wrong code do there.
> 4. For each, run the tests, put the file back, and note the test that failed, or "survived".
>
> How to run, always with this ceiling, one process at a time (the machine is shared):
> `. ~/.claude/jobs/8e24ad3e/tmp/env.sh; cd ~/.claude/jobs/8e24ad3e/tmp/trial/armorer && nice systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 go test -vet=off -count=1 -timeout 60s ./internal/browser` and, when it stays green, the same with `-run Browser ./tokens`.
> An exit of 137 or 124 is a fault that was seen, not a trial to run again. No long or fuzz test. No WebFetch. Leave the scratch folder where it is.
>
> Report, short: for each of the six, the file and line, the change in one line (old -> new code), the page or the state it breaks with and what the right and the faulty code do, and the test that failed, or "survived". For each survivor, the smallest test that would kill it, tried: green on the right code, red on the fault. If on the way you find a page or a state where the code as it is does something wrong, or its doc says something false, name it first.

## Reply

> All six faults survive every existing test, in `./internal/browser` and in `-run Browser ./tokens`. Each now has a small test that kills it. The code as it stands also has faults of its own, and those come first.
>
> The worktree was only read. The unchanged scratch copy was green before I started, and `trial/armorer` is again identical to `after/armorer`. The kill tests and the seeding script are in `~/.claude/jobs/8e24ad3e/tmp/trial/seeds/`: `kill_test.go`, `kill_crash_test.go`, `kill_tokens_test.go`, `seed.py`, `run.sh`.
>
> ## Wrong today, with no fault planted (each one run)
>
> **1. A page that throws can print as good** (`browser.go:338`).
> - Page: `<script>throw "\ud83d"</script>`, half an emoji.
> - `Open` says `read a message of the browser: jsontext: invalid surrogate pair`. After that `Evaluate`, `Print` and the next `Open` all give nil, and `Print` returns a PDF.
> - This breaks the doc's "Every fault of the page is an error, and stays".
> - A harmless `console.log("\ud83d")` makes `Open` fail the same way.
> - Tried: `jsontext.AllowInvalidUTF8(true)` on the unmarshals at lines 338 and 353. The throw then becomes a page fault that stays.
>
> **2. A missing page in a frame is never a fault.**
> - Page: `<iframe src="gone.html">`. `Open` and `Print` give nil, even 300 ms later.
> - The doc says "a missing file" is an error.
>
> **3. `Open` waits until the caller's limit, then says only `read the browser: EOF`,** in these cases:
> - The same page opened again with a fragment (`page.html`, then `page.html#a`). I think the answer has no `loaderId` there; I did not print it.
> - A page that calls `alert()`.
> - A page whose script sets `location.href` while it loads.
>
> **4. A known fault is lost at the limit.**
> - Page: a script that throws, plus a frame that never finishes loading.
> - It says `read the browser: EOF`, and never the exception it had already received.
>
> **5. "Closing the pipe ends the browser" is not always true.**
> - With a frame on a named pipe that nobody writes to, Chrome stays blocked in the open. `Close` waits for the context, and the browser outlived a test binary that had timed out.
> - `TestBrowserWaitsForWhatThePageLinks` creates its pipe after `start(t)`, so the writer is stopped before `Close`. If that test ever goes red, it can hang for a minute. Calling `emptyAfter` before `start` avoids this.
>
> **6. `TestBrowserWaitsForWhatThePageLinks` does not hold the wait for the load.**
> - With the loop at line 227 never entered, it still passes, because `document.fonts.ready` resolved only after the load on its page.
> - Only the wording checked in `TestBrowserEndsWithItsContext` fails.
>
> **Smaller:**
> - `Window{}` silently opens at 800x600.
> - A font that does not decode is only a warning, so the page is drawn in a fallback font with no error.
> - An error thrown in a worker can arrive after `Open`, and even after a `Print` made straight away. A later command does say it.
>
> **Tried and closed:** WebRTC over TCP (`turn:` and `turns:` with `transport=tcp`, on 127.0.0.1, and `turn:` on localhost) reached no listener.
>
> ## The six faults
>
> | # | Where | Old -> new | Page or state | Right code | Faulty code | Test that failed |
> | --- | --- | --- | --- | --- | --- | --- |
> | 1 | `browser.go:296` | `for answer.ID != browser.last` -> `for answer.ID == 0` | an answer left unread, after a page that crashed or a message that could not be read | opens the next page; `Evaluate("2")` gives 2 | `Page.navigate: Target crashed`; `Evaluate("2")` gives 1, the earlier answer, with no error | survived |
> | 2 | `browser.go:218,227` | `for browser.loaded != opened.LoaderID` -> `before := browser.loaded` ahead of the navigate, then `for before == browser.loaded` (any frame's load) | a page with a font that settles early, a quick frame and a slow one | returns at `complete` | returns at `interactive` | survived |
> | 3 | `browser.go:367` | added `case ... "Page.lifecycleEvent" && told.Name == "init": browser.faults = nil` ("new page, clean slate") | a page that throws, then holds a frame | says the exception | `Open` gives nil | survived |
> | 4 | `browser.go:307` | `errors.Join(browser.faults...)` -> `browser.faults[len(browser.faults)-1]` | `<script src="gone.js"></script><script>gone();</script>` | names both faults | says only `gone is not defined`, not the missing file | survived |
> | 5 | `browser.go:130` | `MAP * ~NOTFOUND` -> `MAP * ~NOTFOUND, EXCLUDE localhost` | a style sheet at `http://localhost:port/` | a fault, and the server is never asked | nil, and the server is asked once | survived |
> | 6 | `tokens/browser_test.go:516` | `url.URL{Scheme: "file", Path: path}` -> `"file://" + path` | a checkout in a folder named `a#b` (run there) | green | `net::ERR_FILE_NOT_FOUND` | survived |
>
> ## The tests that kill them
>
> On the right code, 1 to 5 were green in five runs and 6 in three. Each was red on its own fault: 1 to 5 twice, 6 once.
>
> - **1:** in `crash_test.go`, after `Page.crash`, `opened.Open("about:blank", ...)` must give nil. A second form, `Evaluate("console.log(\"\\ud83d\"), 1", nil)` and then `Evaluate("2", &got)` wanting 2, only works until point 1 above is fixed.
> - **2:** `document.readyState` must be `complete` after opening the page below, with `late := emptyAfter(t, 300*time.Millisecond)` taken before `start(t)`. This page would also give `TestBrowserWaitsForWhatThePageLinks` its meaning back.
>   ```html
>   <style>@font-face { font-family: early; src: url("data:,"); }</style>
>   <p style="font-family: early">Words</p>
>   <iframe srcdoc=""></iframe><iframe src="LATE"></iframe>
>   ```
> - **3:** `<script>throw 0;</script><iframe srcdoc=""></iframe>` must give an error.
> - **4:** the page of row 4 must name both `/gone.js` and `gone is not defined`.
> - **5:** the existing network test, with `127.0.0.1` replaced by `localhost` in the address.
> - **6:** `fileAddress(t, "a#b%20c?d")` must end in `/a%23b%2520c%3Fd`.
>
> ## Left on the machine
>
> 18 headless browsers from 17:13 are still running with their child processes. Their folders are `/tmp/TestBrowser*`, and their switches lack `--remote-debugging-pipe` or have it renamed `pipex`, so they look like leftovers of the earlier fault script. I did not start them, so I did not stop them.
>
> Parent PIDs: 3811013 3811014 3811017 3811019 3811021 3811022 3812207 3812210 3812211 3812212 3812213 3812236 3843440 3843441 3843443 3843445 3843446 3843531.
>
> One browser of my own was left by the hang in point 5. I stopped it and removed its folders.
