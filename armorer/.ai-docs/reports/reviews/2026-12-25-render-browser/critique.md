<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critics of the review of render-browser, 2026-12-25

Two critics, each with its half of the checklist, on `a9976cd7`. Word for word, but for the home of
the user, which is `~`.

## Brief A

> Find what is wrong. Each finding with evidence anyone can rerun.
>
> The work is one change of the project `armorer`, a design system written in Go, in the git worktree `~/Dev/monad/.claude/worktrees/render-browser` (home: ~), folder `armorer/`: W below. It is increment 1, "The package, and the test of the style sheet on it", of the design `W/.ai-docs/reports/designs/2026-12-25-render-command.md`; increments 2 and 3 of that design are not in it. It ships as one pull request, `refactor(armorer): open the pinned browser from one package`.
>
> Read first, in this order:
> 1. `W/CLAUDE.md`: its rules bind you too.
> 2. `W/.ai-docs/principles.md`, whole.
> 3. `W/.claude/skills/revisiona/checklist.md`: "Scale of gravity", and your half of its sections: "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update", "Design system".
> 4. The docs of the paths it touches, before the code: `W/.ai-docs/code/internal/browser.md` (new), then `git -C ~/Dev/monad/.claude/worktrees/render-browser diff 0bd82f3e HEAD -- armorer/.ai-docs/code armorer/.ai-docs/overview.md armorer/.ai-docs/sources.md armorer/CLAUDE.md armorer/AGENTS.md`. Write down what they say the change does, then find where the code does otherwise.
> 5. The code: `W/internal/browser/browser.go`, `browser_test.go`, `crash_test.go`, whole; `git -C ~/Dev/monad/.claude/worktrees/render-browser diff 0bd82f3e HEAD -- armorer/tokens`, with `W/tokens/browser_test.go` and `W/tokens/testdata/browser/page.js` around it.
> 6. The decisions: ADR 0140 (new, part of the change), and 0020, 0035, 0039 in `W/.ai-docs/decisions/`; the design named above, for what increment 1 must do, no less and no more.
> `W/.ai-docs/reports/reviews/2026-12-25-implementation-render-browser.md` is the report of the author, with the author's own view of the work: open it only after your findings are written, and judge then whether what it claims is true.
>
> Beside your half, answer these two:
> - Does any test of this change ever pass when the browser is not the pinned one, when it is missing, or when it closes half way? Try each: another program of that name in `PATH`, another version if the machine has one, none at all, a browser that stops after some messages, one killed while a page is open or while it prints.
> - The author left one seeded fault that no test sees: in `W/tokens/browser_test.go`, `fileAddress`, `url.URL{Scheme: "file", Path: path}` replaced by `"file://" + path`. The reason given: only a checkout in a folder with a `#`, a `?` or a `%` meets it, and there the test is red at once and names the path. Is that true, and is leaving it right?
>
> How to run things. Your own scratch copy of the whole repository at this commit is `~/.claude/jobs/8e24ad3e/tmp/crit-a/` (project in `crit-a/armorer`); the state before the change is `~/.claude/jobs/8e24ad3e/tmp/base/armorer`, to read. Change and run things only in `crit-a`. Never write in the worktree, never `git stash`, no git command that changes anything. The machine is shared, and an unbounded trial has already closed every session on it twice, so each run of a test or of a browser goes through this, one at a time:
> `. ~/.claude/jobs/8e24ad3e/tmp/env.sh; cd ~/.claude/jobs/8e24ad3e/tmp/crit-a/armorer && flock -w 100 ~/.claude/jobs/8e24ad3e/tmp/browser.lock systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice go test -vet=off -count=1 -timeout 60s ./internal/browser`
> (`env.sh` puts the pinned Go and the pinned browser in `PATH`). A trial that waits for a limit of time gets a context of a few seconds, not a minute. If a fault of yours leaves a browser running, stop that one alone, by its process id, after you see that its folder is yours. No long test, no fuzzing, no `task check` or `task verify`, no `WebFetch`. Never read `../assets/`. The protocol of the browser is what the pinned binary serves at `/json/protocol`; a copy is in `~/.claude/jobs/8e24ad3e/tmp/proto/protocol.json`. The source of Go is in the folder of the pinned toolchain.
>
> Return your reply in the shape your instructions give, in English, the most serious first, with the gravity of the scale. Say so in one line where the work is right.

## Brief B

> Find what is wrong. Each finding with evidence anyone can rerun. Your findings are numbered B1, B2 and so on.
>
> The work is one change of the project `armorer`, a design system written in Go, in the git worktree `~/Dev/monad/.claude/worktrees/render-browser` (home: ~), folder `armorer/`: W below. It is increment 1, "The package, and the test of the style sheet on it", of the design `W/.ai-docs/reports/designs/2026-12-25-render-command.md`; increments 2 and 3 of that design are not in it. It ships as one pull request, `refactor(armorer): open the pinned browser from one package`.
>
> Read first, in this order:
> 1. `W/CLAUDE.md`: its rules bind you too.
> 2. `W/.ai-docs/principles.md`, whole.
> 3. `W/.claude/skills/revisiona/checklist.md`: "Scale of gravity", and your half of its sections: "Services", "Security", "Dependencies and cost", "Tests", "What is seen".
> 4. The docs of the paths it touches, before the code: `W/.ai-docs/code/internal/browser.md` (new), then `git -C ~/Dev/monad/.claude/worktrees/render-browser diff 0bd82f3e HEAD -- armorer/.ai-docs/code armorer/.ai-docs/overview.md armorer/.ai-docs/sources.md armorer/CLAUDE.md armorer/AGENTS.md`. Write down what they say the change does, then find where the code does otherwise.
> 5. The code: `W/internal/browser/browser.go`, `browser_test.go`, `crash_test.go`, whole; `git -C ~/Dev/monad/.claude/worktrees/render-browser diff 0bd82f3e HEAD -- armorer/tokens`, with `W/tokens/browser_test.go` and `W/tokens/testdata/browser/page.js` around it.
> 6. The decisions: ADR 0140 (new, part of the change), and 0020, 0035, 0039 in `W/.ai-docs/decisions/`; the design named above, for what increment 1 must do, no less and no more.
> `W/.ai-docs/reports/reviews/2026-12-25-implementation-render-browser.md` is the report of the author, with the author's own view of the work: open it only after your findings are written, and judge then whether what it claims is true.
>
> Beside your half, answer these two:
> - Does any test of this change ever pass when the browser is not the pinned one, when it is missing, or when it closes half way? Try each: another program of that name in `PATH`, another version if the machine has one, none at all, a browser that stops after some messages, one killed while a page is open or while it prints.
> - The author left one seeded fault that no test sees: in `W/tokens/browser_test.go`, `fileAddress`, `url.URL{Scheme: "file", Path: path}` replaced by `"file://" + path`. The reason given: only a checkout in a folder with a `#`, a `?` or a `%` meets it, and there the test is red at once and names the path. Is that true, and is leaving it right?
>
> For "Tests", look also for a test that can fail with nothing wrong: on a slow machine, with few cores, or with many tests at once.
>
> How to run things. Your own scratch copy of the whole repository at this commit is `~/.claude/jobs/8e24ad3e/tmp/crit-b/` (project in `crit-b/armorer`); the state before the change is `~/.claude/jobs/8e24ad3e/tmp/base/armorer`, to read. Change and run things only in `crit-b`. Never write in the worktree, never `git stash`, no git command that changes anything. The machine is shared, and an unbounded trial has already closed every session on it twice, so each run of a test or of a browser goes through this, one at a time:
> `. ~/.claude/jobs/8e24ad3e/tmp/env.sh; cd ~/.claude/jobs/8e24ad3e/tmp/crit-b/armorer && flock -w 100 ~/.claude/jobs/8e24ad3e/tmp/browser.lock systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice go test -vet=off -count=1 -timeout 60s ./internal/browser`
> (`env.sh` puts the pinned Go and the pinned browser in `PATH`). A trial that waits for a limit of time gets a context of a few seconds, not a minute. If a fault of yours leaves a browser running, stop that one alone, by its process id, after you see that its folder is yours. No long test, no fuzzing, no `task check` or `task verify`, no `WebFetch`. Never read `../assets/`. The protocol of the browser is what the pinned binary serves at `/json/protocol`; a copy is in `~/.claude/jobs/8e24ad3e/tmp/proto/protocol.json`. The source of Go is in the folder of the pinned toolchain.
>
> Return your reply in the shape your instructions give, in English, the most serious first, with the gravity of the scale. Say so in one line where the work is right.

## Reply A

> - Given: the worktree at `a9976cd7`, the brief, the bar (first half of the checklist), the design, ADRs 0020, 0035, 0039 and 0140, a scratch copy, and the pinned browser 159.0.8154.112. Not given: a run of CI. The brief states the author's reason for the seeded fault that was left; I tested it and did not assume it. I opened the author's report only after my trials.
> - Tools: Read, Bash, WebSearch, SubagentHandback. I used only Bash.
>
> Paths are under `~/Dev/monad/.claude/worktrees/render-browser/armorer/`. The trials ran in `~/.claude/jobs/8e24ad3e/tmp/crit-a/` through the lock and the memory limit. Its `run.sh` runs the tests. Its `bin-proxy/chrome-headless-shell` stands before the real browser and ends it on a chosen command (`KILL_ON`, `DELAY`) or after N messages (`STOP_AFTER`), by SIGKILL or by exit 0 (`HOW`).
>
> **No blocking finding. Two are important, so by the scale: ready with fixes.**
>
> | # | Finding | Gravity | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- |
> | 1 | **A page that cannot be opened is refused without its address.** `Open` returns only the browser's `errorText`. The package comment promises "What a page lacks or throws is an error that names it", and principle 5 asks each message to say what failed and where. The author's reason for leaving fault M6, "red at once and names the path", rests on this and is false. Fix: put `address` in that error, and assert it in `TestBrowserNamesWhatItCannotDo`, which today fixes the prefix without an address. | important | `internal/browser/browser.go:223-225`, `browser_test.go:342`. `Open("file:///nowhere/named.html")` gives exactly `the page fails: net::ERR_FILE_NOT_FOUND`. With M6 seeded in a folder `a#b`, `a?b` or `a%41b`, the test of `tokens` prints the same line, with no path. | reproduced | an output of that branch that holds the address |
> | 2 | **When a test that uses `emptyAfter` fails early, the whole test program can panic, and tests that have not ended are lost.** The timer calls `t.Error` from its own goroutine. The cleanup calls `writing.Stop()`, which does not wait for a callback already started. One failure of the browser then reads as a panic about a finished test. The checklist, "Tests", names this fault: "a panic stops the program, and hides the tests that had not ended". Fix: have the cleanup wait for the callback when `Stop` returns false, without blocking for ever on a pipe that nobody reads. | important | `browser_test.go:371-377`. `PRE=…/bin-proxy HOW=kill KILL_ON=Page.navigate DELAY=0.02 bash run.sh -v -run Browser ./internal/browser` gave `panic: Fail in goroutine after TestBrowserWaitsForWhatThePageLinks has completed` (once `…WaitsForAFontAskedForAtTheLoad…`). It came in 4 of 10 runs: 1 of 1, 3 of 6, then 0 of 3. | reproduced; the mechanism is inferred from the code | 30 such runs with no panic |
> | 3 | **A known fault of a page is still lost in two cases, against the doc.** `browser.md` says each later command says it, "also when the browser ends before it answers". (a) If the browser is already dead, the write fails and returns without `browser.faults`. (b) If the browser refuses the command, `answer.Error` is tested before the faults. The report calls this mended (W4), but only the read path is. No page passes as right, since both cases are errors. What is lost is the cause. | minor | `browser.go:290-293` and `303-307`. After `throw 'known'`: a refused `Open` says only `the browser refuses Emulation.setDeviceMetricsOverride: …`; after a kill, `Evaluate` says only `ask Runtime.evaluate: write \|1: broken pipe`. | reproduced | either message holding `known` |
> | 4 | **The reason for leaving the seeded fault M6 is wrong in three ways.** It names no path (finding 1). The list of characters is incomplete: a folder with a backslash is red too. And it can be green on the wrong files: from `a%41b`, with another checkout in `aAb`, the test read the page of `aAb` and passed while its own `page.js` was broken. Leaving the fault with no test is still acceptable. The code in the change is right, the old code escaped the same way, and the false green needs a contrived pair of folders. Correct the reason in the report. | minor | Seeded copies in `crit-a/odd/s2-*`: red in `a#b`, `a?b`, `a%41b` and `a\b`; green in `100%` and `a b`; `ok … tokens 1.742s` in `a%41b` with the broken page beside a whole `aAb`. With a plain sibling folder `a`, `a#b` opens a listing of that folder, and the red names the wrong folder. | reproduced | a seeded run that prints the path of the page |
> | 5 | **Nothing says that the browser is not the pinned one.** All of `internal/browser` passes on Chrome 156.0.8078.4. In `tokens`, the forced colours and three of the four systems pass too. Only "light, where the browser imposes dark" fails, by its colours and not by the version. `Start` takes the first program of that name in `PATH`. It is minor because `task test:unit` runs through `mise exec`, and because the code before had the same gap. A bare `go test` has no such guard. State the limit in "What it does not see", or compare `Browser.getVersion` with the pin. | minor | `browser.go:110`; `PRE=…/crit-a/bin-pw bash run.sh ./internal/browser` gives `ok 1.762s`; `../tools/checks/scripts/go/test:155`. | reproduced | a failure on 156 that names the version |
> | 6 | **`TestBrowserEndsWithItsContext` also passes when something else kills the browser.** It accepts any error from `Open`, then `ask …` and `signal: killed`, which a kill from outside gives too. Its name says more than it proves in that case. If the context did not stop the browser, the endless script would still hang the test to its limit, so the real fault is seen. | minor | `browser_test.go:106-119`. It passes with `HOW=kill KILL_ON=Page.navigate`, where the proxy kills the browser as the page opens. | reproduced | that run in red |
> | 7 | **"What it does not see" leaves out two silent cases.** An `<object>` whose file is missing, and an image whose bytes are no image, give no fault at `Open`, at `Print` or later. The doc lists only a missing page in a frame and a font that is none. The design refuses a bad image in increment 2, but this doc describes the package that ships now. | minor | `.ai-docs/code/internal/browser.md`, "What it does not see". Trial pages `<object data=gone.svg>` and `<img src='data:image/png;base64,AAAA'>`: `open=NONE print=NONE later=NONE`. | reproduced | an error on either page |
> | 8 | **ADR 0140 enters as "Accepted" with proofs that do not exist yet.** `TestBrowserSetsTextByItsFontAlone`, `TestRunNamesAPageThatItCannotDrawAndWhy`, `cmd/render/`, `scripts/render`, `task test:render` and `pages/` are absent. The ADR says that the detail docs come "with the increments that build them", but its Risks and Confirmation do not say so of the tests. If increment 2 is late, the ADR claims mitigations that nobody has. One line fixes it. | minor | ADR 0140, "Risks" and "Confirmation"; a search for the two tests in `cmd`, `internal` and `tokens` finds 0; `cmd/` holds only `generate`. | verified | those tests in this change |
>
> **Does any test pass with the wrong, missing or dying browser?**
>
> | Browser | Result |
> | --- | --- |
> | None in `PATH` | Four tests pass, by design: `NamesTheTaskThatInstallsIt`, and the three that use a stand-in program. Every test that needs the browser fails, in both packages. |
> | Another version (156) | Yes, most pass: finding 5. |
> | Another program of that name | A program that is none, one that stops at once and one that answers nonsense are refused; the change has tests for these. A proxy that passes everything on is green, as expected. |
> | Stops after 1, 3, 7 or 12 messages, by kill or exit 0 | No browser test passes. |
> | Stops after 20 or 40 messages | Only tests that had finished their exchange pass, and `EndsWithItsContext` (finding 6). The `tokens` tests are green at 40; I infer that they end before the 40th message. |
> | Killed or ended while a page opens | The page tests fail, but for `EndsWithItsContext` (finding 6). `WaitsForThePromiseOfAScript` opens no page. Finding 2 can turn the red into a panic. |
> | Killed or ended while it prints | The print test and both `tokens` tests fail, also with exit 0. |
> | Killed or ended when the report is asked for | Both `tokens` tests fail. |
>
> So a browser that dies never makes the style sheet pass.
>
> - Runner-up: the strongest case is `puppeteer-core` through its own pipe. Findings 1 and 3 are faults of a protocol client written by hand, in how it carries errors, and someone else would keep that code. ADR 0020 had also expected JavaScript for the renders. It still loses on the stated driver: a runtime, a lock and an update rule for a module that has none. For this increment alone, keeping the old switches is the smaller option, but the author's `oldnew.txt` shows the old test green on a script that throws at its end and on a missing image. I read that result and did not rerun it.
> - Right as it is:
>   - Both packages are green on the pinned browser: 1.4 s and 2.7 s here. Two rounds of 15 of five of the package's tests were green too.
>   - The two network switches are each held by a test: without either one, its test goes red.
>   - Missing CSS imports, backgrounds, modules, fonts, videos and print-only images, and rejected promises, are all reported.
>   - `Close` ends a page that floods the console, in 0.8 s, with no deadlock on the pipe.
>   - A window side of 0 gives 800 by 600, as the doc says.
>   - The test of the style sheet keeps its assertions: the diff changes only how the page is opened and how the report is read.
>   - Scope: it is increment 1 and no more, with no method for the later command. Every door is two-way, no kept data, token or published name changes, and one revert undoes it.
>   - Design system: no token, value or description changes, so no line of the changelog is due.
>   - The author's report: its claims on the network tests hold. Its claims on M6 (findings 1 and 4) and W4 (finding 3) do not. I did not rerun its 493 seeded faults or its timings under load.

## Reply B

> - Given: the worktree `~/Dev/monad/.claude/worktrees/render-browser` at `a9976cd7`, the bar, the design, the ADRs, and a scratch copy. The brief quotes the author's reason for the surviving fault; I treated it as a claim to test. I opened the author's report only after my findings were fixed. Not given: any run of CI, or an idle machine (load was about 33 on 24 processors).
> - Tools: Read, Bash, WebSearch, SubagentHandback. I used Bash and SubagentHandback.
>
> Paths are under `~/Dev/monad/.claude/worktrees/render-browser/armorer/`. `crit-b` is `~/.claude/jobs/8e24ad3e/tmp/crit-b`. My trial file is `crit-b/armorer/internal/browser/zz_test.go` (`TestZPages`, `TestZEval`, `TestZNet`). `crit-b/r.sh`, `rt.sh` and `rd.sh` run things under the lock and the memory limit. Nothing was changed in the worktree, and no browser of mine was left running.
>
> **Verdict by the scale: ready with fixes.** Nothing is blocking. Two findings are important (B1, B2) and five are minor.
>
> | # | Finding | Gravity | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- |
> | B1 | **A page that is not there fails without its name.** `Open` returns only the browser's `errorText`, so the whole message is `the page fails: net::ERR_FILE_NOT_FOUND`, with no address. The package comment promises "What a page lacks or throws is an error that names it" (`browser.go:9`), and principle 5 asks that a message say what failed and where. The style sheet test prints just that line. It will matter more in increment 2, which opens many pages. The package's own test fixes the bare prefix as the expected text (`browser_test.go:342`), so nothing catches it. Fix: add the address at `browser.go:224`, and assert it in that test. | important | `internal/browser/browser.go:223-225`. `TestZEval` opens `file:///nowhere/gone.html` and gets `the page fails: net::ERR_FILE_NOT_FOUND`. | reproduced | the same call printing the address |
> | B2 | **The reason for leaving the `fileAddress` fault is false on both halves.** I seeded `"file://" + path` and ran `TestBrowserK*` and `TestBrowserG*` from differently named folders. (a) `p#q` and `p?q`: red, but the message is `net::ERR_FILE_NOT_FOUND` and names no path (this is B1). (b) `z#q` with a folder `z` beside it: the browser opens the listing of `z`, and the red says `start is not defined`. That names `z/`, not the page. (c) `pct%62x` with another checkout `pctbx` beside it: **green, on the other checkout's style sheet.** I had broken the sheet of `pct%62x` with `--color-surface-page: red !important`, and the test still said `ok`. With the shipped `fileAddress`, the same broken sheet is red. The shipped code is right; what is wrong is leaving it unguarded for this reason. The case is rare, but the fix is one assertion, which the author's own trial had proposed: `fileAddress(t, "a#b%20c?d")` must end in `/a%23b%2520c%3Fd` (`critique.md:100`). Correct the M6 row and the "Rebuttal" line of the report too. | important | `tokens/browser_test.go:508-519`; folders in `crit-b/d/`. Rerun: put the seeded fault back in `crit-b/d/pct%62x/tokens/browser_test.go` (I restored it for the control), then `bash crit-b/rd.sh 'pct%62x' go test -vet=off -count=1 -timeout 60s ./tokens -run 'TestBrowserK\|TestBrowserG'` | reproduced | case (c) coming out red, or (a) naming the path |
> | B3 | **The tests of the package have the fault that `fileAddress` avoids.** `write`, `emptyAfter` and `TestBrowserNamesWhatItCannotDo` join `"file://"` to a temporary path with no escape. With a `TMPDIR` that holds `#` or `%`, most browser tests go red with nothing wrong in the code, and none says why (B1 again). `TestBrowserEndsWithItsContext` then says `<nil>`. | minor | `internal/browser/browser_test.go:343, 379, 429`. `TMPDIR=crit-b/d/t#t` and `TMPDIR=crit-b/d/t%41`, with `go test ./internal/browser`: red in both | reproduced | a green run with that `TMPDIR` |
> | B4 | **A test that fails can stop the whole package with a panic.** The writer in `emptyAfter` calls `t.Error` from a timer goroutine. `Stop` does not wait for a writer that has already started. If the page never opens the pipe, the writer outlives its test and ends in `panic: Fail in goroutine after TestBrowserWaitsForWhatThePageLinks has completed`. The verdicts of the tests still running are lost, which the checklist names as a fault ("a panic stops the program, and hides the tests that had not ended"). It needs a test that is already failing, so it never turns a good run red. Fix: wait for the writer in the cleanup, or have it report through a channel. | minor | `browser_test.go:371-377`. Seen once with the shipped tests under `TMPDIR=…/t%41`, then in 0 of 6 repeats. With the page address broken and the wait cut from 300 to 100 ms: 7 panics in 8 runs, with 5 to 12 of 15 verdicts printed. | reproduced (rare as shipped, frequent with the shorter wait) | a cleanup that shows the writer has ended |
> | B5 | **Nothing checks that the browser is the pinned one.** `Start` takes whatever `chrome-headless-shell` is first in `PATH`. With Playwright's 156.0.8078.4, all of `internal/browser` is green, though the doc says "runs the pinned browser". The style sheet tests are red there, but on colours, with no word about the version. `task test:unit` goes through `mise exec`, so only a bare `go test` meets this today, and the old test had the same gap. It counts for more once the command draws images that must be the same everywhere (ADR 0140, driver 2). Either compare the version once in `Start`, or write the limit in `browser.md`. | minor | `browser.go:110`; `PATH=~/.cache/ms-playwright/chromium_headless_shell-1248/chrome-headless-shell-linux64:… go test ./internal/browser` gives `ok` | reproduced | a test that fails on 156 and names the version |
> | B6 | **The mend for half a UTF-16 pair stops short of `Evaluate`.** `next` and `note` accept such text, but `call` decodes the answer without `AllowInvalidUTF8`. So `Evaluate("throw 'half \\ud83d'")` says `read the answer to Runtime.evaluate: jsontext: invalid surrogate pair` instead of the page's exception, and a page's text that holds half a pair cannot be read. It is loud, so no wrong page passes, but the cause is hidden and `browser.md` says without limit that the reader "takes it". | minor | `browser.go:312` against `340` and `355`; `TestZEval` | reproduced | the exception named by that call |
> | B7 | **"What it does not see" is incomplete.** The doc says a missing image is an error that stays. Two more faults pass `Open`, `Print` and a later command with no error: `<object data="gone.svg">`, and an image whose bytes are no image (`<img src="data:image/png,xx">`). The style sheet page has neither. The design refuses both in increment 2, but the doc of this increment does not list them. | minor | `.ai-docs/code/internal/browser.md`, "What it does not see"; `TestZPages/object` and `TestZPages/bad_image`: `open=<nil> print=<nil> eval=<nil>` | reproduced | either one giving an error |
>
> **First question: does a test pass with the wrong browser, none, or one that closes half way?**
>
> | Browser | Tests that drive the real browser |
> | --- | --- |
> | none in `PATH` | all red, each says `run task bootstrap` |
> | `exit 0` under that name | all red |
> | a program that echoes the messages back | all red |
> | the real one, killed after 0.12 s | all red |
> | killed after 0.15, 0.2, 0.25 and 0.35 s, so while starting, loading or printing | red when the kill lands before the test's work is done. The passes I saw took less time than the limit, or about as long. |
> | another version, 156.0.8078.4 | **`internal/browser` green (B5)**, `tokens` red |
>
> The four tests that use a stand-in program, or an empty `PATH`, pass in every row, as they should. I did not find a browser that died before the work was done and still gave a green test.
>
> **Second question: is the reason true, and is leaving it right?** No to both: B2.
>
> - Runner-up: the strongest case is to leave the style sheet test on the browser's own switches until the command ships. Today the package has one caller, a test, which throws away the PDF that `Print` returns. So 388 lines of protocol client stand where about 40 lines of `exec` did, and the A4 size, the `Scale` field and the one-caller helper `draw` serve only increment 2. It loses because the old form could not see a missing file or a script that throws at its end, and because the user's answer 4 in the design accepts this split.
> - The author's report, read last:
>   - "Names the path" (M6) is false: B2.
>   - The count of 912 lines added and 62 removed is true (`git diff --numstat`).
>   - "The words are held on the program that stands in, which has no time in it" is only partly true. `TestBrowserEndsWithItsContext` still asserts `ask Runtime.evaluate: ` and `signal: killed` on the real browser after a 100 ms timer. I could not make it fail (below).
> - Right as it is:
>   - **Network:** I tried TURN over TCP and TLS, TURN over UDP, direct ICE candidates over TCP and UDP, WebTransport, `[::1]`, an address written as a number, `sendBeacon` and `preconnect`. Nothing reached my listeners. With the two switches removed, the same script reached all three.
>   - **`TestBrowserSendsNoPacket` does not pass for being slow:** with the WebRTC switch removed it stayed red on one processor among its neighbours (3 of 3) and at 20% of a processor (4 of 4).
>   - **Steadiness:** `TestBrowserEndsWithItsContext` 150 of 150; the whole package 3 of 3 and the style sheet tests 4 of 4 on a single processor. I suspected the write after a kill could still succeed; a model of it gave 0 of 3000.
>   - **`Close` does not hang** on a page that floods the console, or that loops for ever after its load: 0.03 to 0.3 s.
>   - **Faults inside frames** are reported, for `srcdoc`, sandboxed and `data:` frames, as is a file asked for only by the print.
>   - **Events:** no event parameter in the pinned protocol that shares a name with the fields of `event` has another type, so `note` cannot fail on a valid one.
>   - **The style sheet test** keeps every assertion, and gains the page's own faults.
>   - **Services, dependencies and cost:** no port, no new dependency, no lasting service. `--no-sandbox` was there before and has its reason.
>   - **What is seen:** nothing a reader sees changes, so no render is due.
>   - **Scope:** increment 1 holds what the design lists and none of the command's own functions.
