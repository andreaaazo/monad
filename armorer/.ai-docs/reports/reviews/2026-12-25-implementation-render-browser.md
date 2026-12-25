<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of render-browser, 2026-12-25

- Skill: /implementa
- Commit: `refactor(armorer): open the pinned browser from one package`, on `0bd82f3e` of the default branch, joined with `73a6ed2c`, the design.
- Answers: increment 1 of `.ai-docs/reports/designs/2026-12-25-render-command.md`.

## Agreed

- **Increment 1, "The package, and the test of the style sheet on it":** `internal/browser/`, which starts the pinned browser, speaks to it through a pipe, opens a page, reads it and prints it; and the test of the style sheet moved onto it, with each of its assertions. What only the command needs waits for increment 2.
- **Level: full,** named by the session `manager-sessioni-claude`, which the user delegated. By its doors alone it would be normal: every one is two-way, and it reaches only the pipeline. The design ran at the normal level, with its own critic, so no `/revisiona` of it was due.
- Read first, only read: the Figma file, by its MCP. Strategic Foundations, Visual Alignment and the five cards of Color Specification, whole. The design could not read them: nothing in them touches this increment, which gives no form. No doc differs from them in what this change states.

## Points

| # | Point | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| 1 | Done. The package, as in the draft `source/1-browser.diff`, which applies clean on `0bd82f3e`, with two faults mended | `internal/browser/browser.go` | two-way, an internal package | the tests of row 3; `source/faults.py` |
| 2 | Done. The test of the style sheet opens its page by the package. No assertion changed | `tokens/browser_test.go`, `tokens/testdata/browser/page.js` | two-way | old and new on the same faults, below |
| 3 | Done, **more than the draft:** its four tests are now 15 | `internal/browser/browser_test.go`, `crash_test.go` | — | each seen red on the fault it names |
| 4 | Done. The docs | `.ai-docs/code/internal/browser.md`, new; `code/scripts.md`, `code/tokens/tests.md`, `overview.md`, `sources.md`; the map and the time of the unit tests in `CLAUDE.md` and `AGENTS.md` | — | read; `cmp` |
| 5 | ADR 0140 and the design come with it, in their own words | `.ai-docs/decisions/`, `.ai-docs/reports/designs/` | — | equal to `73a6ed2c`, by `git diff`; in the register the line 0132 of the default branch stays before 0140 |

**What differs from the draft, and why.**

- **The tests that the draft left to increment 2 are here,** for what this increment already writes: this pull request ships alone, and is reverted alone. They hold the size of the window, the sheet that is printed, the wait for what a page links, for a font asked for at the load and for a promise, each fault of a page by its name, and an answer that cannot be read.
- **Three of the things that the design lists as seen by no test are seen now:** the profile, the bus and the runtime folder, by a program that stands in for the browser and says what it was given; the wait for `load` and for the fonts, by a file that comes late for certain, since it is a named pipe that nobody writes for 300 ms.
- **Whoever starts the browser joins the end of its limit to the error.** The draft said `signal: killed` alone, where the test before it said "within a minute": a limit of time looked like a lack of memory. And each test has a limit of a minute, the ones of the package too.
- **Two faults of the draft are mended,** both found by the mutation trial, W1 and W4 below: a page that throws half of a pair of UTF-16 was printed as if it were right, and a fault already known was lost when the browser ended before its answer.
- The first line of the package says what it does today, and no more that it draws.

912 lines of code and tests added and 62 taken away, under the 1,000 agreed; the design counted 616, and what is more is the tests.

**The old and the new test on the same faults** (`source/oldnew.py`): 13 declarations of the style sheet taken away, its part for paper given to the screen, the sheet emptied, two rules of `README.md`, and four faults of the page, on the final code, with their results in `source/oldnew.txt`. Both refuse the same 19. The new one refuses two more, which the old one passed: a script of the page that throws at its end, and an image that is missing.

## Mutation trial

One general-purpose subagent, on a copy of the work, with what the script had already changed named to it. **Six faults, none seen, six survived; five now seen, one left.** Each was run again here, on the final tests, by `source/faults.py`.

| # | Fault | Now |
| --- | --- | --- |
| M1 | an answer left unread is taken for the next one | caught by `TestBrowserSaysThatAPageBreaksIt`, which opens a page after the one that breaks |
| M2 | the `load` of a frame is taken for that of the page | caught by `TestBrowserWaitsForWhatThePageLinks`: its page has a font that settles early, a quick frame and a slow one |
| M3 | a frame that opens clears the faults of the page | caught by `TestBrowserNamesWhatFailsInAPage`, a page that throws before its frame |
| M4 | only the last fault is said | caught by the same test, a script that is missing and one that throws |
| M5 | `localhost` let through | caught by `TestBrowserAsksNothingOfTheNetwork`, which now asks by name too |
| M6 | the address of the page of the test, joined with no escape | left: only a checkout in a folder with a `#`, a `?` or a `%` meets it, and there the test is red at once and names the path |

**What it found in the code with no fault planted,** each run again here:

| # | What | Verdict |
| --- | --- | --- |
| W1 | A page that throws `"\ud83d"`: `Open` says that a message cannot be read, then every command is content and `Print` gives a PDF. One that only logs it is refused | mended: `AllowInvalidUTF8` on the two reads of a message. Both cases are tests, seen red before |
| W2 | A page missing inside a frame is no fault | left to increment 2, which refuses every frame by name; the doc said "a missing file", and now says which |
| W3 | `Open` ends only at the limit of the caller on a page with `alert()`, on one that goes elsewhere while it loads, and on the same page opened again at a `#fragment` | written in the doc: it is an error, never a page taken for right, and no page of ours does it |
| W4 | At that limit, a fault already known is not said | mended, and a test on a program that stands in for the browser, seen red before |
| W5 | Closing the pipe does not end a browser that waits on a named pipe that nobody writes: `Close` took 7.3 s, up to its limit, and 0.1 on a plain page | written in the doc; the tests make the pipe before the browser, so its writer ends after it |
| W6 | `TestBrowserWaitsForWhatThePageLinks` passed with no wait for the `load` | mended, by the page of M2 |
| W7 | A size of 0 is the window of the browser; a font that is no font is only a warning; an exception of a worker comes later | written in the doc; the second is refused by name in increment 2 |

### The faults, seeded by script

`source/faults.py` lists each value, condition, message and statement of `browser.go` and changes one at a time, with the six above and 17 by hand on the test of the style sheet and its page. On the final code: **493 faults; 74 do not build; of the other 419 a test sees 382, and 37 survive.** Each is in `source/faults.txt`. The 37:

| How many | What | Why it stays |
| --- | --- | --- |
| 12 | a letter added at the end of a message | the tests hold how a message begins and the name it gives, not its last letter |
| 12 | the errors of a pipe that the system refuses, and of a command that is no JSON | nothing here can cause them; the doc says so |
| 8 | the first commands of a run: the address of the page that `Open` replaces, and two that stop nothing | the next command says the same fault; the doc says so |
| 4 | the same program written otherwise: another name that resolves nowhere, two empty fields sent, an empty `default` | no difference to see |
| 1 | M6 | above |

38 of the 382 are seen by the limit of the test alone, 15 s here and a minute in the project: a wait that never ends.

## Surface

| What | Need | Threat | Test |
| --- | --- | --- | --- |
| A pipe to the browser, its files 3 and 4 | to ask it more than one thing, and to hear its errors | none from outside: both ends belong to the two programs, and no port is open | the whole package runs on it |
| One way out less: WebRTC | a page needs no peer | a page sent packets of UDP past the switch that resolves no name | `TestBrowserSendsNoPacket`, red without the switch |

No system is reached: nothing is deployed or published.

## Rollout

- It takes effect at the merge, for whoever runs `task test:unit`, and in the job Test of CI. No reader of Armorer sees anything.
- After it, from `armorer/`: `task test:unit`.
- The signal to go back: that job red on the default branch in `internal/browser` or `tokens`, or a test that names its limit of a minute.
- **The pull request:** `refactor(armorer): open the pinned browser from one package`. Its text: "The test of the style sheet started the browser by itself, and read its report from the console. A package, `internal/browser`, now does it through a pipe: it opens a page, runs a script in it and prints it. A page that throws, or that lacks a file, fails the test with the name of the fault, where the old one could pass. Nothing changes for who uses Armorer."
- **Beside it:** `armorer-stili-testo` builds the styles of the text on this change, and keeps `browse()` and the end of `page.js` as they are here (agreed with that session).

## Checks

- `task test:unit`, three runs on the final code: green, in 13, 20 and 22 s at a load of 37, with 12 to 20 of them in `tokens/`. `CLAUDE.md` and `AGENTS.md` said "about a second", and now say this.
- `task lint`, from `armorer/`: 0 issues.
- The fast checks, on the whole repository: green.
- `git diff --check` over the design of `73a6ed2c` names spaces at the end of lines in `source/1-browser.diff`: it is a diff, where they are the text.

**What only CI shows:** the job Test on its own machine, with fewer cores. Its red is a test of `internal/browser` or `tokens` that says `context deadline exceeded`, or that names a font, a colour or a packet.

## Verified

- **Every command and event of the protocol that the package names is served by the pinned binary,** 159.0.8154.112, at `/json/protocol`: none is deprecated; one, `Inspector.targetCrashed`, is of a domain marked experimental.
- **Not slower:** the style sheet in the browser took 2.2 to 3.1 s before and 1.7 to 3.0 s after, three rounds each, one after the other, at a load of 13 to 21.
- **It holds under load:** 60 starts of the browser by the test of the style sheet and 25 rounds of the package, all green at a load of 39 to 54, on 24 processors. The focus, for which that test once waited in vain, came each time.
- **A test of this work was unsteady, and is mended:** the one of the end of the context asked for the words of an error that depend on where the browser was when its 100 ms were over; it failed once in five rounds at a load of 43. The words are held on the program that stands in, which has no time in it. Then 30 rounds of the package, green at that load.

Not verified:

- The job of CI, which has not run.
- `WaitDelay`: it acts only when a stopped browser leaves a child behind. No test holds it, and the doc says so.

## Way back

`git revert` of the one commit. The test of the style sheet then starts the browser by its own switches again. Nothing is kept anywhere.

## Independent critique

- Level: full, named by the session that the user delegated. By the rule of that level the critics are those of `/revisiona`, which comes next.
- Critic: none in this run.
- Trials: M1 to M6 and W1 to W7, above: 6 faults, 0 caught, 6 survived; 5 accepted and now caught, 1 rejected with its reason. Of the 7 things seen in the code, 3 mended and 4 written in the doc. Cost: 146,618 tokens, 12.9 minutes.

### Brief

Whole in `.ai-docs/reports/reviews/2026-12-25-implementation-render-browser/critique.md`.

### Reply

Whole in the same file.

### Verdicts

The two tables of "Mutation trial". Of them two are important:

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| W1 | Accepted, mended | `TestBrowserNamesWhatFailsInAPage`, red before: the second command said nothing | `held:` `.ai-docs/principles.md`, 11: a message that cannot be read was dropped, and the page went on. The next rung is taken here, a test |
| W4 | Accepted, mended | `TestBrowserSaysAllThatItKnowsWhenItCannotGoOn`, red before: `EOF` alone | `held:` the same line; the test holds it |

No line of a bar is proposed: the principle already says it.

### Rebuttal

None: the one fault rejected, M6, is rejected on what the trial itself reports, a red that names the path.

### To decide

None: no one-way door, no line of a skill, no question left open.

## Sources

Read on 2026-12-25:

- The design and its draft, `source/1-browser.diff`, at `73a6ed2c`; ADRs 0020, 0035, 0039 and 0140; `CLAUDE.md`, `.ai-docs/principles.md`, the checklist, `.ai-docs/critique.md`.
- The protocol, as the pinned binary serves it: Chrome headless shell 159.0.8154.112, `/json/protocol`.
- Go 1.27.5, `os/exec`, the package of the pinned toolchain: what `Wait` says when its context ends.
- The Figma file, read only, by its MCP: `596:198`, `596:3077`, `579:1150`.
