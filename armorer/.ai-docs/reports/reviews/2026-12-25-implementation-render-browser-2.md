<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of render-browser, the fixes, 2026-12-25

- Skill: /implementa
- Commit: on `8ee15ad7`, `fix(armorer): mend what the review of the pinned browser found` and the one that brings this report.
- Answers: `.ai-docs/reports/reviews/2026-12-25-render-browser.md`, 1 to 10.

## Agreed

- All ten findings, approved by the session `manager-sessioni-claude`, which the user delegated, from the trial of the review, `source/fixes.diff`. With three conditions: each fix that is a test is seen red without the code it proves; finding 2 is tried on two real checkouts, and 4 on a browser of another version; the whole change stays under 1,000 lines.
- **Level: full,** that of the review whose findings it fixes.
- **995 lines of code and tests** are added since `0bd82f3e`, by `git diff --numstat` on `internal/` and `tokens/`.

## Points

Every door is two-way: a package inside the module, its tests and two docs.

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Done, **and more than the trial:** a page that breaks the browser while it loads is said with its address too | `internal/browser/browser.go` | `TestBrowserNamesWhatItCannotDo` red without the address; `TestBrowserSaysAllThatItKnowsWhenItCannotGoOn` red without the second; and a real page broken by `Page.crash` as it waited for a frame |
| 2 | Done, stronger than the trial: the test holds the whole address, folder included | `tokens/browser_test.go` | below, "Two checkouts" |
| 3 | Done, in fewer lines than the trial | `internal/browser/browser_test.go`, `emptyAfter` | the run of the review, 7 panics of 10 before: none of 10 now, with 16 verdicts of 16 |
| 4 | Done | `internal/browser/crash_test.go` | on 156.0.8078.4, the whole package: `is HeadlessChrome/156.0.8078.4, which mise.toml does not pin`, and no other red; green on 159.0.8154.112 |
| 5 | Done. `call` is the one place that adds the known faults | `browser.go`, `afterFaults` | red without it in `call`; the same in the wait of `Open`, **which no test of the trial held**: one more row, a browser that ends while a page loads |
| 6 | Done | `browser.go`, two reads | red without either; **the second had no test in the trial:** `TestBrowserWaitsForThePromiseOfAScript` now gives half a pair and a whole one |
| 7 | Done | `browser_test.go`, `fileAddress` | the package with `TMPDIR` in `t#t` and in `t%41`: green, and 9 tests red in each without it |
| 8 | Done | `TestBrowserEndsWithItsContext` | red with a browser killed from outside as the page opens, green there without the check |
| 9 | Done | `.ai-docs/code/internal/browser.md`; `code/tokens/tests.md` says why the path is escaped | read; the cases were tried by the review |
| 10 | Done | ADR 0140, "Confirmation" | read |
| — | The wrong weight of a font is in the "Open points" of `browser.md`, with the proof that is missing | the same doc | not tried here: it is due with increment 2 |

**Two checkouts** (finding 2). The work was copied to `a%41b` and to `aAb` beside it, and the sheet of the first broken, `--color-surface-page: red !important`:

| The address | The test of the signed colours, in `a%41b` | The new test |
| --- | --- | --- |
| escaped, as it is | red: `--color-surface-page is rgb(255, 0, 0)` | green |
| joined with no escape | **green: it reads the page of `aAb`** | red, with the address it opens |

That run had the first form of the new test, which held the name alone. The one that holds the folder too is red on both faults, the whole path with no escape and the folder with none.

**A correction to the report of the first implementation,** `.ai-docs/reports/reviews/2026-12-25-implementation-render-browser.md`: M6 was left there because its red "names the path". It does not, and it is not always red. It is now caught.

## Mutation trial

**By script.** `source/faults.txt` is the run on the final code of the script of the first implementation, held to the lines of `browser.go` that changed and with five faults by hand for the new code (`source/faults.diff`). **92 faults; 5 do not build; of the other 87 a test sees 76, and 11 survive.** All are of kinds that the first run named: three add a letter at the end of a message, and eight are in the first commands of a run, whose fault the next command says; the doc of the package names those.

**By a subagent,** on `1b6c4ce4`: six faults, none seen. Each is now caught, planted again on the final tests:

| # | Fault | Caught by |
| --- | --- | --- |
| M1 | a new page forgets the old faults | `TestBrowserNamesWhatItCannotDo`: a script that fails late, then a page |
| M2 | with a fault known, a command is not asked at all | the same row |
| M3 | a refused page is said only after the wait for its `load` | the same test: an address that the browser downloads, which waited for ever |
| M4 | half a pair of UTF-16 is taken away by hand, and an emoji with it | `TestBrowserWaitsForThePromiseOfAScript` |
| M5 | the name of the page is escaped, and its folder is not | `TestBrowserReadsThePageOfThisCheckoutWhateverItsFolder` |
| M6 | the cleanup of `emptyAfter` waits before it opens the pipe | `TestBrowserWaitsForAFontAskedForAtTheLoad`, by its limit: a pipe that nobody reads |

What it found in the code with no fault planted, each run again here:

| # | What | Verdict |
| --- | --- | --- |
| W1 | A page that breaks the browser once it is open is said by the next `Open`, as if it were of the page to open | the doc said that the next page opens: corrected. No page passes. For increment 2, which opens many |
| W2 | A page that breaks the browser while it loads was said without its address | mended, with finding 1 |
| W3 | After a fault, that browser opens no other page, and what a later script throws is not said | the doc said "each later one, before a fault of its own": corrected. No page passes |
| W4 | `Evaluate` of an object with two names that are two different halves is refused, as a name said twice | left: it is loud, and no page of ours gives one |

**Found by the script, and mended: a test that saw its fault only at times.** `TestBrowserWaitsForWhatThePageLinks` holds that the `load` of a quick frame is not that of the page, by a slow one. With that fault planted it was red 4 times of 8, at a load of 48: the 300 ms of the slow file began before the browser did, and were over when the page asked for it. They now begin after it: 24 of 24. The right code was never red.

## Surface

None: no switch of the browser, no pipe and no way out changed.

## Rollout

- At the merge, for whoever runs `task test:unit`, and in the job Test of CI. No reader of Armorer sees anything.
- After it, from `armorer/`: `task test:unit`.
- The signal to go back: that job red on the default branch in `internal/browser` or `tokens`. `TestBrowserIsThePinnedOne` red is no reason to go back: another browser is first in `PATH`, and `task bootstrap` installs the pinned one.
- It ships in the one pull request of the package, whose title and text are in the "Rollout" of the first implementation. One sentence more: "A test asks the browser its version, so that a run on another one fails by name."

## Checks

- `task test:unit`, on the final code: green, in 22 s at a load of 32.
- On the merge with the default branch at `0aa66843`, which has no conflict: green three times, in 20, 24 and 28 s at a load of 32 to 45. An earlier round took 36 s, at a load of 52. `CLAUDE.md` and `AGENTS.md` said 13 to 22 s, and now say 13 to 36.
- `task lint`, from `armorer/`: 0 issues.
- The fast checks, on the whole repository: green.
- Two earlier runs on that merge were red by the copy and not by the work: it lacked `../monados/`, which a link of `README.md` names, and then it was no git repository, which the test of the fonts asks. The copy above has both.

**What only CI shows:** the job Test on its own machine, with fewer cores.

## Verified

- `Browser.getVersion`, `Page.crash` and `Page.navigate` are served by the pinned binary at `/json/protocol`, and none is deprecated.
- What the doc says anew was tried on the pinned browser: a page broken while it loads and one broken after, a second page after a fault, half a pair as U+FFFD.

Not verified: the job of CI; the weight of the fonts, above.

## Way back

`git revert` of the one commit of the pull request, as for the first implementation. Nothing is kept anywhere.

## Independent critique

- Level: full, that of the review. These are the fixes of a review "ready with fixes", so no new review is due.
- Critic: none in this run; the two of the review found what is fixed here.
- Trials: M1 to M6 and W1 to W4, above: 6 faults, 0 caught, 6 survived; 6 accepted and now caught. Of the 4 things seen in the code, 1 mended, 2 corrected in the doc, 1 left. Cost: 131,856 tokens, 9.0 minutes. A first trial was stopped before it planted any fault.

### Brief

Whole in `.ai-docs/reports/reviews/2026-12-25-implementation-render-browser-2/critique.md`.

### Reply

Whole in the same file.

### Verdicts

The tables of "Mutation trial". The trial gives no gravity; by the scale of the checklist one is important:

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| W2 | Accepted, mended | `open file:///…/page.html: it breaks the browser, or takes too much memory`, on a real page | `held:` `.ai-docs/principles.md`, 5: "every message says what failed and where". The next rung is taken, a row of a test |

No line of a bar is proposed: each class is already in one.

### Rebuttal

None: nothing was rejected.

### To decide

None.

## Sources

Read on 2026-12-25:

- The review and its trial; the first implementation, its script and its faults; ADRs 0039 and 0140; `CLAUDE.md`, `.ai-docs/principles.md`, the checklist, `.ai-docs/critique.md`.
- Chrome headless shell 159.0.8154.112, pinned, and its `/json/protocol`; 156.0.8078.4, from the cache of Playwright, only to see the new test red.
- The default branch at `0aa66843`: since the review it gained an update of mise, and nothing in `armorer/`.
