<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of browser-on-chromedp, 2026-12-29

- Skill: /implementa
- Commit: written on `2481a2a8` and brought onto `82d43bfc`, `refactor(armorer): drive the pinned browser with chromedp`.
- Answers: `.ai-docs/reports/designs/2026-12-25-render-command.md`, whose increment 1 it builds again on a library, and whose increments 2 and 3 it holds back.

## Agreed

- With the session `manager-sessioni-claude`, by delegation of the user, who asked that day to take what already exists: `internal/browser/` on `chromedp` in place of the client written by hand, if no guarantee that counts is lost; the outcome of a trial first; only what a test uses today; ADR 0155 in place of 0140; a rule of its own in `depguard`; the docs.
- **Before it, on the same day,** increment 2 of the design, the command `render`, was written and did not enter: no component exists to draw. It is kept outside the repository. What it taught on the fonts is in "Open points" of `.ai-docs/code/internal/browser.md`.
- **Level: normal.** Every door is two-way, and the change reaches the tests and the pipeline.

## Points

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Done: the package on `chromedp` 0.24.8. 224 lines, from 392 | `internal/browser/browser.go`, `go.mod`, `go.sum` | "The trial" and "The faults", below |
| 2 | Done: only what two tests use. `Open` takes a width and no height nor scale, `Print` gives no sheet | the same; three lines of `tokens/browser_test.go` and `fonts/faces_test.go` | both pass |
| 3 | Done: what the library leaves to us. A page that goes elsewhere, one that breaks the browser, the last tab left, an exception with no object | the same | `TestBrowserNeverReadsAnotherPageForTheOneAsked`, `TestBrowserOpensAPageThatGoesToItself`, `TestBrowserSaysThatAPageBreaksItAndOpensTheNext`, `TestBrowserLeavesTheLastPage`, a row of `TestBrowserNamesWhatFailsInAPage`: each red without its code |
| 4 | Done: the fake browser of one test keeps the one row that counted, a fault already known said beside the reason why the browser stopped | `internal/browser/browser_test.go` | `TestBrowserEndsWithItsContextAndStillSaysWhatItKnows` |
| 5 | Done: `armorer-browser`, for this package alone, takes the standard library and `chromedp`; `armorer`, for the rest, is as it was | `../tools/checks/config/go/golangci.yml` | four faults, below |
| 6 | Done: `chromedp` in a pull request of its own, with the wait of seven days; `cdproto` never proposed alone | `../.github/renovate.json` | below |
| 7 | Done: ADR 0155 supersedes 0140; the docs of each path | `.ai-docs/`, `../monados/claude_docs/topics/ci/renovate.md` | read |

**The trial.** The same package, with the interface of before, on the library: every test of `tokens/` and `fonts/` passed with no change, and 12 of the 16 of `internal/browser/`. Of the four red, three asked for the words of our client; one played a browser that speaks the protocol.

| Asked | Seen |
| --- | --- |
| A missing part is an error | yes; red with the event left out |
| Nothing of the network, no UDP | yes; each red without its switch |
| Out of the desktop session | yes, the bus, the runtime folder and the profile; each red without it |
| Types of Chrome 162 on our 159 | the 24 commands that 0.25.0 sends in the tests are in the protocol that the pinned browser serves, with each parameter, none deprecated. 0.24.8 has the types of 161 |
| The time | the same: 2 to 4 s for the tests of the style sheet in the browser. An empty cache builds in 8.5 s, from 7.1 |

**Old and new on 32 pages,** in `source/pages-before.txt` and `source/pages-after.txt`. 27 have the same verdict. The other five:

| Page | Before | Now |
| --- | --- | --- |
| goes elsewhere by a timer, or by a `refresh` | the other page is read, with no word | refused, with where it goes |
| loads itself again, once | hangs to the limit | opens |
| a worker that throws, a WebSocket that is refused | said by a later command, or as a fault of the page after | said by a later command on that page; not said once it is left |

**The rule of the imports,** each fault alone: the library in `cmd/generate`, another library in the browser package, a package of Armorer there, and the rule of before on the new code. Each is red by `depguard`.

**The rules of Renovate:** its own validator, `renovate-config-validator --strict` of the image that CI pins, 44.257.9, says that the file is right. Its own code, `source/renovate-rules.mjs`, applied the old and the new file to nine names: only the two of `chromedp` change group, the wait stays, and only `cdproto` is off. An update runs `go get -t ./...` and `go mod tidy`; the same in a copy, from 0.24.8 to 0.25.0, took `cdproto` from 0.161.4 to 0.162.7, the version that 0.25.0 asks for.

## The faults

By `source/faults.py`, one at a time on the final package; `source/faults.txt` is what it said. 202 faults: 50 do not build, and of the other 152 a test sees 136, four of them by its limit of time. One of the 16 that were left, a word before those of an exception with no object, is caught since by a stricter row. The other 15:

| Left | Why |
| --- | --- |
| 5, a letter at the end of a message | the tests read the words before it |
| 2, the release of the library in `Close` and after a start that fails | the browser is gone by then; in the doc |
| 4, two guards against an order of events that no trial gave | in the doc |
| 2, a `default:` that does nothing | the lint asks for it |
| 1, a height of the window of 1 px for 0 | nothing reads the height; in the doc |
| 1, a letter more in the rule that stops the names | it stops them all the same |

Nine more by hand, of the kind that takes a block away: eight red. The ninth, a page that loads itself again taken for one that goes elsewhere, had no test: it has one now, red with that fault.

An earlier run said "does not build" of 38 faults that build: the builds failed by themselves, and why was not kept. The script now stops when a build fails with no line of Go. It did once, on a full temporary folder, and all ran again from the first.

**Also red:** the tests on a browser of another version, 156, by `TestBrowserIsThePinnedOne` alone, with its version; and with no browser, by the task that installs it.

## Surface

| What | Need | Threat | What holds it |
| --- | --- | --- | --- |
| Three modules of others in the tests: `chromedp`, `cdproto`, `go-json-experiment/json` | to drive the browser | their code runs on the machine of a developer and in CI | `go.sum`; the wait of seven days; `depguard`, which keeps them in one package |
| No port, no name, no packet, as before | | | the tests of the trial |

## Rollout

- At the merge, for whoever runs `task test:unit`, and in the job Test of CI. No reader of Armorer sees anything.
- After it, from `armorer/`: `task test:unit`. The first run downloads the three modules.
- The signal to go back: the job Test red on the default branch in `internal/browser`, `tokens` or `fonts`.

## Checks

- `task check`, on the whole repository: green on `2481a2a8`, before the last words of this report. On `82d43bfc` the session `manager-sessioni-claude` runs it, once for four works together, before the push.
- `task test:unit`, from `armorer/`: green, 21.5 s for `results/` and 20.9 for `tokens/`, at a load of 37. On `82d43bfc` the three packages that open the browser, the lint of Go and those of the scripts of this report, again: green.
- The faults and the critic read the change on `2481a2a8`. Since then the default branch gained tests of the style sheet that open the browser: they pass on the library with no change.

**What only CI shows:** the job Test on its own machine, with four processors and no desktop; the first run of Renovate with the new rules.

## Verified

- Races: found one, in the text that the browser says, read while the library wrote it. That text is gone. After it, nine runs of the package with the race detector: none.
- The order of events and answers: one queue in the library (`target.go`, `run`), and 4,700 commands with a fault, none late.
- The browser dies with a program that is killed: seen on Linux.
- The pages of the lead of the critic, `@import` of a missing file and a frame that throws: 1,092 openings on four processors at a load of 57, each said by `Open`.

Not verified: Windows and macOS, where nobody runs these tests; Renovate itself with the new rules; why the critic once saw no error on those two pages.

## Way back

`git revert` of the one commit. Nothing is kept anywhere.

## Independent critique

- Level: normal, because every door is two-way and the change reaches only the tests and the pipeline.
- Critic: `.claude/agents/critic.md`.
- Count: 9 findings: 9 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 187,204 tokens, 15.8 minutes.

### Brief

Whole in `.ai-docs/reports/reviews/2026-12-29-implementation-browser-on-chromedp/critique.md`.

### Reply

Whole in the same file.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, blocking, fixed: an exception with no object is said by its words, file and line | the same fault planted in `page.js`: a panic before, `Uncaught Error: a fault of ours (…/page.js, line 1)` now; a row of the test, red without the check | `held:` `.claude/skills/revisiona/checklist.md`, "A check that is moved or removed keeps what it proved before": the deleted test held an exception with no object. The next rung is taken: the row of a test |
| 2 | Accepted, important, fixed: each navigation of the tab is heard, and one to another address is a fault that stays | a script, a timer and a `refresh`: 36 of 36 pages said in 12 runs, none read for the one asked | `held:` `.claude/skills/implementa/SKILL.md`, "give each check one input of the size, place and kind it meets in real use": one way of three was tried. The next rung is taken: the three are in the test |
| 3 | Accepted, important, fixed: this report; "Critique" of the ADR has the objection and how it ended; "all, each with its test" is gone, and "What is lost" says what is | read | `held:` `.ai-docs/README.md`, "An argued choice" |
| 4 | Accepted, important, kept as a limit: an event of a new shape is no fault | its shape changes only with an update of the browser or of the library, and `TestBrowserNamesWhatFailsInAPage` runs on both: with either event left out it is red. A fault for each line of the log of the library was rejected, since some are no fault | `held:` `.claude/skills/implementa/SKILL.md`, "What only the old one refuses is refused again, or the doc of its path names it": the doc names it now |
| 5 | Accepted, minor, fixed: `Open` leaves the last tab | `TestBrowserLeavesTheLastPage` | |
| 6 | Accepted, minor, fixed: the first tab is heard too | an assertion of `TestBrowserWaitsForThePromiseOfAScript` | |
| 7 | Accepted, minor, fixed: `cdproto` is off, and moves with `chromedp` | "The rules of Renovate" | |
| 8 | Accepted, minor: a second `Close` and the limit of 30 s are in the doc. Half a pair of UTF-16 that a script gives is refused, loud | read | |
| 9 | Accepted, minor: the comparison of addresses is gone with finding 2; `blink-settings` is red in the test of the style sheet; the release of the context is named among what no test holds | "The faults" | |

### Rebuttal

None: nothing was rejected.

### To decide

Answered by the session `manager-sessioni-claude`, by delegation of the user, on 2026-12-29. No one-way door.

| Asked | Recommended | Answer |
| --- | --- | --- |
| The version: 0.24.8, of 8 December, or 0.25.0, four days old | 0.24.8 | **0.24.8,** and Renovate brings the next |
| The rule of the imports: for this package alone, or for all of Armorer | alone | **alone,** with one sentence in its doc: the list is no ban on libraries |
| Whether to go on | yes | **yes** |
| A group of its own in Renovate, or the common one | its own | **its own,** and not the one of the browser, whose rule has no wait |
| `cdproto` off when alone, or free to move | off | **off:** it is never proposed alone |

No line of a bar is proposed: each class is in one already.

## Sources

Read on 2026-12-29:

- `chromedp/chromedp` at 0.24.8 and 0.25.0, `chromedp/cdproto` at 0.161.4 and 0.162.7, in the module cache; the dates of their versions, from the Go proxy.
- The protocol that Chrome headless shell 159.0.8154.112 serves at `/json/protocol`.
- Renovate 44.257.9, in the image that CI pins by digest: `gomod/artifacts.js`, its presets and its package rules; the Dependency Dashboard of the repository.
- ADRs 0020, 0039, 0133, 0140; `c306a345`; `.ai-docs/principles.md`, the checklist, `.ai-docs/critique.md`.
- The Figma file, read only: Brand Foundations, and Color Specification without its old frame. It changes nothing here.
