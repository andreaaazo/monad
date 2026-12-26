<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of render-browser, 2026-12-25

- Skill: /revisiona
- Commit: `a9976cd7`, on `0bd82f3e` of the default branch: increment 1 of `.ai-docs/reports/designs/2026-12-25-render-command.md`, with that design and ADR 0140.
- Asked by the session `manager-sessioni-claude`, which the user delegated.

## Verdict

**Ready with fixes.** Nothing is blocking: the package does what the design lists, no test of the style sheet lost an assertion, and a browser that is missing or that dies never makes one pass. Three findings are important: an error that does not say which page, a reason for a fault left unseen that is false, and a helper of the tests that can stop them all. Each has its fix, tried in a scratch copy, and the check that proves it.

Level: full, that of the change, which the manager session named. The first review of this work.

## Findings

All ten fixes but the two of the docs (9 and 10) are written and tried together in `source/fixes.diff`: 0 issues of the lint, green four times on the pinned browser, and each new assertion red on `a9976cd7`. With them the change adds 985 lines of code and tests, still under the 1,000 agreed.

1. **A page that cannot be opened is refused without its address** (`internal/browser/browser.go:223-225`). Important. Verified. Found by both critics and by this review.
   - `Open("file:///gone/page.html")` says `the page fails: net::ERR_FILE_NOT_FOUND`, and nothing more. The first lines of the package promise "an error that names it", and principle 5 asks what failed and where. The test holds the short words (`browser_test.go:342`), so nothing sees it. It weighs more in increment 2, which opens many pages.
   - Fix: the address after the words of the browser, as the fault of a missing part has it.
   - Check: `TestBrowserNamesWhatItCannotDo` asks for `net::ERR_FILE_NOT_FOUND: file:///gone/page.html`.

2. **The fault that was left, M6, was left for a reason that is false, and it can be green on the wrong files** (`tokens/browser_test.go:508-519`; "Mutation trial" and "Rebuttal" of `.ai-docs/reports/reviews/2026-12-25-implementation-render-browser.md`). Important. Reproduced. Found by both critics; this review had the first half.
   - The code as it is is right: it escapes the path. The report says that without the escape "the test is red at once and names the path".
   - It names no path: finding 1, in folders `a#b`, `a%20b` and `a?b`.
   - It is not always red. In a checkout `a%41b` with another one in `aAb` beside it, the test reads the page and the sheet of the second: with `--color-surface-page: red !important` in the sheet of the first, it says `ok`. With the escape, the same sheet is red. Two checkouts with such names are rare, and a green on other files is the worst answer that a test can give.
   - Fix: the one assertion that the mutation trial had proposed, `fileAddress(t, "a#b%20c?d")` ends in `/a%23b%2520c%3Fd`. The report of the implementation is not rewritten: this finding corrects it, and the report of the fixes says so.
   - Check: that test, red with the fault planted.

3. **A test that already fails can stop the whole package with a panic** (`internal/browser/browser_test.go:371-377`). Important by critic A, minor by critic B: the higher is taken, since the checklist names it, "a panic stops the program, and hides the tests that had not ended". Reproduced. Found by both critics.
   - The writer of `emptyAfter` says its error from the goroutine of a timer, and `Stop` does not wait for one that has started. When its test ends early, its folder goes, and the writer then finds nothing: `panic: Fail in goroutine after TestBrowserWaitsForWhatThePageLinks has completed`, with the verdicts of the other tests lost. It never turns a right run red.
   - Rerun: 0 of 16 with the browser killed as the page opens, where critic A had 4 of 10; with the wait cut from 300 to 100 ms and the page missing, 7 of 10, with 8 to 14 verdicts of 15 printed. With the fix, 0 of 10 there.
   - Fix: the cleanup opens the pipe to read, without waiting, so that the writer ends, and takes its error from a channel.
   - Check: the run above, by hand. No test of its own: it is a helper of the tests.

4. **Nothing says that the browser is not the pinned one** (`internal/browser/browser.go:110`). Minor. Reproduced. Found by both critics and by this review.
   - `Start` takes the first `chrome-headless-shell` of `PATH`. With the 156.0.8078.4 of Playwright, in the cache of this machine, all 15 tests of the package pass; of the style sheet one is red, by a colour, and does not name the version. `task test:unit` goes through `mise exec`, which puts the pinned one first, or installs it, or stops; with its install switched off, as CI has it, a browser that is missing leaves the next one of that name. The test before had the same gap.
   - Fix: a test that asks the browser its version (`Browser.getVersion`, in the pinned protocol, not deprecated) and looks for it among the pins of `mise.toml`, so an update moves it by itself. Rather than a comparison in `Start`: the package would have to know a file of the project, and names none (principle 12). Rather than a line in the doc: the command will draw images that must be the same everywhere (ADR 0140, driver 2), and one line of a doc stops nobody.
   - Check: `TestBrowserIsThePinnedOne`, green on 159.0.8154.112 and red on 156, with the version in its words.

5. **A fault already known is still lost in two cases** (`browser.go:290-293`, `303-307`). Minor. Reproduced. Found by critic A.
   - After a page that throws, a command that the browser refuses says only the refusal, and one asked of a browser that is dead says only `broken pipe`. Both are errors, so no page passes; `.ai-docs/code/internal/browser.md` says that each later command says the fault, "also when the browser ends before it answers". The report of the implementation calls it mended (W4), and only the read was.
   - Fix: every command goes through one place, which puts the known faults before its own error. It takes less code than a case for each.
   - Check: a row more in `TestBrowserSaysAllThatItKnowsWhenItCannotGoOn`.

6. **Half a pair of UTF-16 is taken in what a page says, and not in what `Evaluate` reads** (`browser.go:194`, `312`). Minor. Reproduced. Found by critic B.
   - `Evaluate("throw 'half \\ud83d'")` says that the answer cannot be read, and not what was thrown. Loud, so nothing passes; the doc says without a limit that the reader takes it.
   - Fix: the same option on those two reads. Check: a row of `TestBrowserNamesWhatItCannotDo`.

7. **The tests of the package join their addresses with no escape** (`browser_test.go:343`, `379`, `429`). Minor. Reproduced: with a `TMPDIR` that holds `#` or `%`, 9 tests of 15 are red with nothing wrong. Found by critic B.
   - Fix: `net/url` there too. Check: the package with `TMPDIR` in `t#t` and `t%41`, green, by hand.

8. **`TestBrowserEndsWithItsContext` passes when something else ends the browser** (`browser_test.go:97-121`). Minor. Reproduced: 16 of 16 with a browser killed from outside as the page opens. Found by critic A.
   - A context that stopped nothing would still be seen, by the limit of the test. The name promises more than the test asks.
   - Fix: it asks that the context has ended too. Check: red with the browser killed from outside.

9. **"What it does not see" leaves out two silent cases** (`.ai-docs/code/internal/browser.md`). Minor. Reproduced on `<object data="gone.svg">`, `<embed>` and `<img src="data:image/png;base64,AAAA">`: no error at `Open`, at `Print` or later. Found by both critics.
   - Fix: a file missing in an `<object>` or an `<embed>`, and an image whose bytes are no image, join that list. Increment 2 refuses both by name.

10. **ADR 0140 enters as accepted with proofs that are not there yet** (its "Risks" and "Confirmation"). Minor. Verified: `cmd/render/`, `scripts/render`, `pages/`, `TestBrowserSetsTextByItsFontAlone` and `TestRunNamesAPageThatItCannotDrawAndWhy` do not exist. Found by critic A.
    - Fix, in "Confirmation", while the ADR is not on the default branch: "Increment 1 brings the package and its tests. `TestBrowserSetsTextByItsFontAlone`, the tests of the command and the limit of memory of `scripts/render` come with the command, and until then those risks have no mitigation."

**Looked at, and left:** a side of 0 in `Window` is the 800 by 600 of the browser, with no error. The doc says it, the only caller gives a constant, and the command will too.

### For increment 2, in a session of its own

- **`source/2-command.diff` must be adapted after #340,** which moved `armorer/scripts/test` and changed `Taskfile.yml`. Tried file by file on this commit, and on its merge with `b935dc14`: it does not apply on `scripts/test`, `Taskfile.yml` and `internal/browser/browser_test.go`; it does on `cmd/render/`, `CONTRIBUTING.md`, `../.github/workflows/ci.yml` and `browser.go`. With the fixes above it no longer applies on `browser.go` either. `source/3-bench.diff` comes after it.
- **The command does not notice a wrong weight of a font:** every file of Barlow declares the same range of weights, so ordinary text can be drawn in Thin and the page pass. The session that wrote the design found it and the design does not say it; this review did not try it. **It is to be tried and decided in increment 2, with its test or its refusal, and not only written.**

## Doors

None one-way. The package is internal to the module, nothing kept or published changes, and one revert brings the old test back. Blast radius: `task test:unit` and the job Test of CI.

## Since the last review

- `.ai-docs/reports/reviews/2026-12-24-one-ink-in-print.md`, 4, "half of a new test can vanish, and all stays green": its fix, the count of the combinations that differ, is still there, untouched.
- `.ai-docs/reports/reviews/2026-12-24-style-sheet.md`: its checks live in this test; each assertion is the same as before the change.
- ADR 0039 named as a risk that a call to a bare address is not stopped. ADR 0140 corrects it, and both ways out have a test, tried again by critic B, which looked for other ways out, as TURN over TCP, WebTransport and `sendBeacon`: none got out.

## Checks

- The unit tests, `task test:unit`: green, in 14.7 s at a load of 18.
- The fast checks, on the whole repository: green.
- The merge with the default branch, at `b935dc14`, has no conflict; ADR 0140 is free there, and nothing it gained ends this work. The unit tests on that merge are green, in 18 and 23 s: `results/` has new tests there, so the "13 to 22 s" of `CLAUDE.md` and `AGENTS.md` is measured again with the fixes, on the merge.
- With the race detector of Go, three rounds of the package: green. On two cores alone, four rounds of the package in 8.6 s and three of the style sheet in 10.6: green.
- Not run: the job Test of CI.

**Does a test ever pass when the browser is not the pinned one, is missing, or closes half way?** Asked by the manager session; tried by both critics and here.

| The browser | The 11 tests of the package that use it | The two of the style sheet |
| --- | --- | --- |
| none in `PATH` | red, "run task bootstrap" | red |
| a program that stops at once, with 0 or 1, or that answers nonsense | red | red |
| killed or ended after 0.1 to 0.8 s, after 1 to 40 messages, as the page opens, as it prints, or as the report is asked for | red, unless they had already ended; one exception, finding 8 | red, unless they had already ended |
| another version, 156.0.8078.4 | **all green: finding 4** | one red, by a colour |

The other four tests of the package use a program that stands in for the browser, or an empty `PATH`, and pass in each row, as they should.

## Independent critique

- Level: full, that of the change.
- Critic: `.claude/agents/critic.md`, two, each with its half of the checklist. This review wrote its own findings (1, 4 and half of 2) before either reply came.
- Count A: 8 findings: 8 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 145,890 tokens, 9.4 minutes.
- Count B: 7 findings: 7 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 143,921 tokens, 9.5 minutes.

### Brief

A and B, whole in `.ai-docs/reports/reviews/2026-12-25-render-browser/critique.md`.

### Reply

A and B, whole in the same file.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 1 | rerun: the message, on a page that is not there | `held:` `.ai-docs/principles.md`, 5: "every message says what failed and where". The next rung is in the fix: an assertion |
| A2 | Accepted: finding 3 | rerun: 7 of 10 with the shorter wait, 0 of 10 with the fix | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": "a panic stops the program, and hides the tests that had not ended" |
| A3 | Accepted: finding 5 | rerun: both messages, without `known` | |
| A4 | Accepted: finding 2 | rerun in `a#b`, `a%20b`, `a?b`, and the green beside a twin | |
| A5 | Accepted: finding 4 | rerun with 156.0.8078.4 | |
| A6 | Accepted: finding 8 | rerun: 16 of 16 green | |
| A7 | Accepted: finding 9 | rerun, on an `<embed>` too | |
| A8 | Accepted: finding 10 | the names searched: none | |
| B1 | Accepted: finding 1 | as A1 | as A1 |
| B2 | Accepted: finding 2 | rerun: `ok` on a broken sheet, with a whole twin beside; red with the escape | `held:` `.ai-docs/critique.md`, "The verdicts": a finding is rejected by "a command and its output", never by "I think". The implementation wrote what the red would say, and had not read it |
| B3 | Accepted: finding 7 | rerun: 9 red of 15 in each of the two folders | |
| B4 | Accepted: finding 3 | as A2 | |
| B5 | Accepted: finding 4 | as A5 | |
| B6 | Accepted: finding 6 | rerun: a throw and a text | |
| B7 | Accepted: finding 9 | as A7 | |

No line of a bar is proposed: each class is already in one.

### Rebuttal

None: no finding was rejected.

## Sources

Read on 2026-12-25:

- The change, at `a9976cd7`; the design, its drafts and its critique; the report of the implementation; ADRs 0020, 0035, 0039 and 0140; `.ai-docs/principles.md`, the checklist, `.ai-docs/critique.md`.
- The protocol as the pinned binary serves it, 159.0.8154.112, `/json/protocol`: `Browser.getVersion`, `Page.navigate`.
- mise 2026.12.11, run without the browser installed, with its install on and off; `../.github/actions/setup/action.yml`, `../tools/checks/scripts/go/test`.
- The default branch at `b935dc14`, then `debb0a9b`, which touches only `../monados/`.

Not verified: the job of CI; the weight of the fonts, above; the twin folders of finding 2 beyond the pair tried.
