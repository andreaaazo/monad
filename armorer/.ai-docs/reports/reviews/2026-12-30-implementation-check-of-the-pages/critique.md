<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Independent critique of check-of-the-pages, 2026-12-30

`<repo>` is the worktree of the work, `<scratch>` a folder outside it, `<tools>` where the pinned tools are. The words are those written and received, but for the paths.

## Independent critique

- Level: normal, because two numbers that people see change, each door is two-way, and nothing reaches a deployment.
- Critic: `.claude/agents/critic.md`
- Count: 9 findings: 8 accepted, 1 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 147,550 tokens, 7 minutes.

### Brief

Find what is wrong. Each finding with evidence anyone can rerun.

The work: the last commit of the git worktree <repo> (branch worktree-check-of-the-pages), `git show HEAD`, in the project `armorer/` of that worktree. It is a diff with its docs. Read it whole, with each new file: `armorer/tokens/texts_test.go`, `armorer/tokens/testdata/browser/texts.js`, `armorer/docs/web_test.go`, and the changes to `armorer/docs/slide_test.go`, `armorer/docs/web.md`, `armorer/CHANGELOG.md` and `armorer/.ai-docs/`.

What was asked: increment 4 of `armorer/.ai-docs/reports/systems/2026-12-24-type-foundations.md` ("The check of the pages: audit.js and copycheck.py of this report, written again for CI, with their seeds"), cut down by the person who coordinates: first see what today's tests already hold, do only what is really missing, use what exists already, publish nothing new for who uses the package (a check of a reader's own page waits for the first component, ADR 0155), and let the page to copy of `docs/web.md` take its numbers from the entry already copied in `armorer/results/testdata/monados/boot.jsonl`, held by a test. The sources of the old checks are in `armorer/.ai-docs/reports/systems/2026-12-24-type-foundations/source/` (`src/audit.js`, `src/copycheck.py`, `jobs/seeds.json`).

The bar, file by file: `armorer/.ai-docs/principles.md`, `armorer/.claude/skills/revisiona/checklist.md`, the ADRs in force that the diff touches (0101, 0102, 0134, 0141, 0155, 0159 in `armorer/.ai-docs/decisions/`), `armorer/CLAUDE.md`, and the rules the tests claim to hold: `armorer/docs/type.md` and "Text" of `armorer/docs/web.md`.

Fidelity of the docs too: read the doc of each path first (`armorer/.ai-docs/code/tokens/tests.md`, `code/tokens/unheld.md`, `code/docs.md`, `topics/design/type.md`), write what it says the change does, then find where the code does otherwise. Also: which fault in a text or in a number of that page still passes and is not named among what no test holds; which honest page would be refused; what can make the tests red on a slow or different machine.

Limits, they bind you: change nothing in the working tree and run no git command that writes; no WebFetch. Try faults only in a scratch copy of `armorer/` under <scratch>/critic/ (make it; `internal`, `tokens`, `docs`, `fonts`, `results` are enough for these two packages, with `go.mod` and `go.sum`; `../monados` must stand beside it as a symlink). Every run of a test goes under this cap, at most one at a time, never without it, and no single command longer than two minutes:
`systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 nice timeout 120 go test ./tokens -count=1 -timeout 60s -run '...'`
with the pinned tools first in PATH and no mise shim: `export PATH=<tools>/go/1.27.5/bin:<tools>/http-chrome-headless-shell/159.0.8154.112:$PATH GOTOOLCHAIN=local GOWORK=off`, and `/usr/bin/python3 -I` for any script of yours. The machine is shared and busy. Do not open `armorer/.ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives`, nor `assets/`.

Give each finding a gravity (blocking, important, minor), the file and line, the evidence with the command and its output, and what would settle it. Say too what you tried and found sound. Your final message is the whole report.

### Reply

- **Given:** commit `234b4059` in the worktree, the bar files, the old checks and the brief. **Not given:** the author's verdict. An uncommitted report of the author now sits in the tree. I grepped it for a few words, ran nothing from it, and used it only for finding 6.
- **Tools:** Read, Bash, WebSearch (not used), SubagentHandback. I changed nothing in the working tree. Trials ran in `<scratch>/critic/`, under the cap.
- **Verdict by the scale:** no blocking finding. Findings 1, 2 and 3 are important, the rest minor.

**What the docs say the change does:** every text of the page to copy is read in seven sights. Each has one class, every value of its style and an allowed ink. None is justified, hyphenated, in capitals by a rule, or underlined out of a link. Each number is held with its name, sample and condition to the copied entry. What still passes is listed in `unheld.md`.

**How to rerun:** run `mut.py <name>` with `/usr/bin/python3 -I`; it rewrites the scratch `docs/web.md`. Then run `run.sh ./tokens ./docs -count=1 -timeout 60s -run 'ThePageToCopy|EachTextOf|WebPage|ThePage'`. `loop.sh <name>...` does both, with `W` exported as the scratch folder. The unchanged page (`base`) is green. That filter leaves out `TestEachMistakeInATextIsSeen`, which I ran only on the unchanged page.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **Texts that are plainly wrong or unreadable still pass, and `unheld.md` does not name them.** The check compares only the properties a style sets, plus three (`texts_test.go:135-140`). Two of these faults contradict `tests.md` directly. "In capitals by a rule" is held for `text-transform` alone, so `font-variant-caps: all-small-caps` passes. "Broken with a hyphen" is held for `hyphens` alone, so `&shy;` in a narrow paragraph passes. "Any size, face or ink" is also beaten by `zoom: 2`, `transform: scale(.5)` and `-webkit-text-fill-color: red`. | important | `mut.py style` puts these on one page: opacity .1, small-caps, zoom 2, scale .5, red fill colour, a paragraph with `text-align: end`, `display: none`, soft hyphens, line-through, a text cut by `height: 8px; overflow: hidden`, and a label in `color.text.inverse` with no ground. Output: `ok tokens 1.428s`, `ok docs 0.260s`. `mut.py valueop` (`.value { opacity: .1 }`, both claims almost invisible) shows no failure from the page; that run lacked `CHANGELOG.md` in my copy, which failed one unrelated test. `mut.py offpos` (a text at `left: -900px`) is green in both packages. | reproduced | One of these pages turning a test red. To settle it: hold `opacity`, `zoom`, `transform`, `font-variant-caps` and `-webkit-text-fill-color` to their initial values, refuse U+00AD and a text with no box, and name the rest in `unheld.md`. |
| 2 | **Whole conditions of the page are never read, and `unheld.md` does not say so.** There is no dark theme, no Product or Brand below 75 rem or on paper, and no width between 368 and 895 px. `faultsOfTexts` always uses the light view. The page changes with each of these. | important | Each of these puts figures at 40 px (the first two in red too), and none makes a test of the page fail: `dark` (`prefers-color-scheme: dark`), `darkattr` (`[data-theme="dark"] td`), `prodnarrow` (Product under 75 rem), `at700` (600 to 640 px). `at700` was rerun with `CHANGELOG.md` present: `ok` in both packages. The first three ran without that file, which failed one unrelated test. For Brand on paper I ran only the text check, which passed. | reproduced | A test that reads those views. To settle it: add a dark sight and a narrow Product sight, or list the views not read in `unheld.md`. |
| 3 | **The statistic of a result is not held.** `docs.md` says each number is held "with its name, its sample and its condition". `web_test.go:103` already matches `median of the (\d+)` in the reader's words, but keeps only the number. So the page can call a median something else. `docs/type.md` wants the method beside a claim or one link away. The general "its words" of `unheld.md` covers this only by implication. | important | `mut.py words` changes "Median of 3 boots of" to "Best of 3 boots of", "Passphrase after" to "before", and UEFI to BIOS. Output: `ok tokens`, `ok docs`. | reproduced | A red on "Best of". To settle it: put `Median of 3 boots` in the ordered list, with a seed. |
| 4 | **An honest rewording of the title is refused, with a message about something else.** The seed table says that a page with "sooner" for "in half the time" has no fault (`web_test.go:57`). Shipped with that word, the page turns the suite red, because the seeds need the old words. `unheld.md` says a word taken out or changed passes. `docs.md` does not warn of this, as `tests.md` does for the texts. "boots in a virtual machine" for "boots of" fails the same way. | minor | `mut.py sooner`: `web_test.go:60: the page to copy does not have "half the time" once`, and `FAIL docs`. `mut.py dash`: the same for `"3&nbsp;boots of"`. In both, `TestThePageToCopyGivesTheNumbersOfItsStudy` is not among the failures. | reproduced | The "sooner" page passing. To settle it: seed on a fixed small page, or say in `docs.md` and `unheld.md` which words are anchors. |
| 5 | **"Each sight has one that shows there alone" is false for the first sight.** Its mistake, `td { left: -12rem }`, shows in other sights too. `TestEachSightOfTheTextsHasAMistake` checks only that each sight is named by a mistake, not that the mistake is seen there alone. So nothing proves what the wide Evidence sight adds. | minor | `texts_test.go:380`, and `tests.md`, "the mistakes are in the test". The same rule read in all seven sights gives 12 faults, in sights 0, 1, 2, 3, 4 and on. | reproduced | A run where that fault shows in sight 0 only. To settle it: use a rule for Evidence at 75 rem or more, and assert that the other six sights are clean. |
| 6 | **The commit points to a report it does not hold.** `topics/design/type.md` sends the reader to `2026-12-30-implementation-check-of-the-pages.md` for the rules a program could read. At this commit the link is dead. The "23 of 40 faults" of `tests.md` has no source there either. | minor | `git status --short` lists the report and its folder as `??`, and `git log -- <that path>` is empty. | verified | The report committed in the same work before it ships. |
| 7 | **ADR 0134 now says two things.** Its "Details" line says the check exists for the page to copy. Its risk table still says "Until the fourth increment nobody refuses a claim that shrank" with proof "none: a hope until then", and "none: the page check of the fourth increment" for a claim with no box. | minor | `0134-*.md:64` and the last row of "Risks", against line 45. | verified | A rule that the risk rows of an accepted ADR are never updated. |
| 8 | **Some honest pages would be refused, and this is not named.** Examples: highlighted words in `color.text.inverse`, which "The ink of a style" of `docs/type.md` asks for; a command in `<pre class="type-code">` or a `<kbd>` with a straight quote, since only `<code>` is exempt; a `<script>` in the body, read as text; `3&#160;boots`, or a value in brackets. The page has none today. `tests.md` names only `.type-strong` and `.type-code` inside another size. | minor | My scratch probe of `faultsOfTexts` gave `"this" in type-body has color oklch(0.99 …), want oklch(0.2 …)`, `"echo \"x\"" has a straight quotation mark` and `"const x = \"1\";" has a straight quotation mark`. The number cases came from `wrongNumbers`. I deleted both probe files afterwards, so rerun these by adding the text before `<table>`. | reproduced | These pages passing. To settle it: one line in `tests.md`. |
| 9 | **A comment in the committed `slide_test.go` is broken across lines:** "with the words, the / rule / and the conditions". An uncommitted change in the tree already mends it. It has to enter the commit. | minor | `git show HEAD:armorer/docs/slide_test.go`, the comment over `studied`, and `git diff`. | verified | The fix committed. |

**Slow or different machine:** I could not make the tests red.
- `TestEachMistakeInATextIsSeen` is the slowest test of the package. It took 3.5 s alone, 10.8 s in the whole package under load, 11.7 s with one CPU, and 5.8 s in the whole package with two CPUs.
- One browser serves all its page loads under the single 60 s limit of `openPage`, so each added mistake uses part of that margin. The margin is about five times today.
- I did not run it on the CI machine.

- **Runner-up:** port `audit.js` as it was. It had checks this one lacks: text outside the page or with no box, a lone last word, and digits of equal width. It would have caught the `display: none` and off-window faults of finding 1. It loses because it reads `--role` variables and page classes that no longer exist, reads one state per run, and repeats what `example_test.go` and `claim_test.go` hold. The choice made is right; the "no box" and "outside the window" checks are the part worth bringing over.

**Right as it is:**
- The new values are the medians of the entry: 7.503 gives 7.50 and 15.2 gives 15.20. "Half the time" is 51% less.
- Wrong values, units, signs, samples, swapped names, an added number and "in twice the time" are all refused.
- `type.md` is right on what the tests refuse on the page to copy. I tried two classes for a pair, a claim with no box, one beside more lines than its number, and values wider than `+1,234 MiB/s`. Each was red.
- A text pushed far to the right is caught by the phone test. Generated text in the cells is caught by the row height.
- A size changed between 330 and 420 px is caught by `example_test.go`.
- The style check starts from the class: headings, buttons, `<pre>`, `<code>` and `<th>` with no class are refused, and so is a default link or a `<sub>`.
- Honest headings, quotes, lists, links with `color: inherit`, `<details>` and a filled button pass.
- The line limit is exact at 80 and 81, across inline elements and `<br>`.
- Texts that overlap are caught once their letter boxes meet. I found nothing against the "less than a pixel" exception that `unheld.md` names.
- Reading paper inside the print event works, and a fault for print alone is seen.
- Scope: nothing new is published for who uses the package, no command was added (ADR 0155), and `docs/type.md` still says that nothing checks a reader's work.
- The changelog line is true, and it points to nothing under `.ai-docs/`.
- The tests read the copied entry, not `../monados/docs/`, where a robot writes. That file says 15 s and 7.34 s today, so the separation is needed.

### Verdicts

The faults of the critic were run again with its own script, `mut.py`, on the tests of before and of after.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, important. The test now refuses `opacity`, `zoom`, `transform`, `scale`, `rotate` and `filter` on a text or around it, small capitals, another fill colour, a soft hyphen, a text hidden or past the left or top edge, and `text-align: end` out of a label, a figure or a claim. A text cut by a height, struck through, with a shadow, or in an ink its ground hides is named in `unheld.md` | `mut.py style`, `valueop` and `offpos`: green before, red now, as `"7.50 s" is changed by opacity 0.1`. Each has its mistake in `TestEachMistakeInATextIsSeen` | `work:` the list of what a style sets says nothing of what changes it afterwards |
| 2 | Accepted, important. Two sights more, dark and Product just under 75 rem: nine. The widths between, `prefers-color-scheme`, Brand under 75 rem, and Product and Brand on paper are named in `unheld.md` | `mut.py darkattr` and `prodnarrow`: red now. `dark` and `at700`: green still, and named | `held:` `.claude/skills/implementa/SKILL.md`, "with each state its input can hold". The next rung is a test, written here: each sight sees a mistake of its own |
| 3 | Accepted, important. "Median of 3 boots" is read whole, and comes from the reader of the study | `mut.py words`: `gives in order [... "Best of 3 boots" ...]`; two seeds more | `work:` a fact of this page |
| 4 | Accepted. The seeds of the numbers stand on a small page of the test, so the words of the page to copy are free | `mut.py sooner` and `dash`: red before, green now | |
| 5 | Accepted. One page holds a mistake for each sight, and each sight must see its own and no other | `TestEachSightOfTheTextsSeesAMistakeThatNoOtherSees`; each sight taken out alone is red, but for the one that then does not compile | |
| 6 | Accepted: it was being written. The report is in the commit | `git show --stat HEAD` | |
| 7 | Rejected | `.ai-docs/README.md`, "Order": "On the default branch only the status and the `Details:` line of an ADR change." The risks of ADR 0134 stay as they were accepted, and its `Details:` line says where the check is | |
| 8 | Accepted: named in `tests.md`, with what to do when the first one comes. `3&#160;boots` and a value in brackets are left out: the page writes neither | `.ai-docs/code/tokens/tests.md`, "some honest texts are refused" | |
| 9 | Accepted: mended before the reply came, and in the commit | `docs/slide_test.go`, over `studied` | |

### Rebuttal

None: the one finding rejected is minor.
