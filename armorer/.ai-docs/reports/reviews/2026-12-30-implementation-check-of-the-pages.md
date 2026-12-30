<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of check-of-the-pages, 2026-12-30

- Skill: /implementa
- Commit: `test(armorer): hold every text and number of the page to copy`, on the branch `worktree-check-of-the-pages`. The design was read at `c011b247`, the critic read the work on `7a336656`, and it stands now on `6afbff24`, with the grid and the margin of ADR 0160.
- Implements: `.ai-docs/reports/systems/2026-12-24-type-foundations.md`, increment 4, "The check of the pages".
- Beside it, in `2026-12-30-implementation-check-of-the-pages/`: the page before and after, `critique.md`, and `source/faults.json`, the 40 faults.

Words used here: the *page to copy* is the one in "Text" of `docs/web.md`. A *fault* is a small change made on purpose, to see whether a test fails. A *sight* is a page at one width, in one context, on a screen or on paper.

## Agreed

- Increment 4: `audit.js` and `copycheck.py` of the design, written again for CI, with their seeds. It is of 2026-12-24, and the styles (ADR 0159), the space, the grid (ADR 0160) and the guides came after. So the session `manager-sessioni-claude`, which started the run and answers on the user's delegation, asked first what today's tests hold, and then only what is missing.
- What it decided on 2026-12-30:

| # | Question | Answer |
| --- | --- | --- |
| 1 | A check for the page of who uses Armorer: nothing now, a script to paste, or a command | nothing now: the list of what a program could read stands here, and it opens again with the first component (ADR 0155) |
| 2 | The numbers of the page to copy, 7.34 s and 15 s, are in no data of Armorer, and a robot rewrites the document they came from | the page takes 7.50 s and 15.20 s, from the entry already copied in `results/testdata/monados/boot.jsonl`, and a test holds them |

- Level: normal, since two numbers that people see change. Each door is two-way. One critic.
- No ADR: ADR 0155 already says when a check for readers may come, and the rest is undone by a revert. The reasons are in the docs of each path.

## What was held, and what was not

40 faults, from the seeds of the design and from the rules of `docs/type.md`: 35 on the page to copy, 5 on the slide.

| Where | Faults | Refused before | Refused now |
| --- | --- | --- | --- |
| the slide: size, inks, face, digits | 5 | 5 | 5 |
| the page: claims, pairs, width, digits, lines of a proof | 10 | 10 | 10 |
| the page: size, line, weight, spacing, face, ink of any other text, 11 px, a heading with no class | 9 | 0 | 9 |
| the page: a line too long, justified, capitals, an underline, straight marks, two texts one on the other | 6 | 0 | 6 |
| the page: a wrong number, a wrong sample, two values swapped, a false title | 6 | 0 | 6 |
| the page: a sentence added, the condition taken away | 2 | 2, by its lines | 2 |
| the page: a word taken out, a word changed | 2 | 0 | 0 |

- **Two still pass, on purpose:** "with UEFI" taken out, and "from the login" for "from the power on". Words get no test of their own, since a copy of a text turns red at each rewording (`.ai-docs/code/tokens/unheld.md`, "Why"). So the half of `copycheck.py` that read words is not written again.
- The cover and the sheet came to the default branch during the run, with their own tests of styles, words and numbers.
- No tool of accessibility is pinned in the repository, so none was there to take. What was: the pinned browser, the styles as the tests already read them, and the reader of a result.

## Points

| # | Point | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| 1 | Done. Every text of the page to copy is read, in nine sights | `tokens/texts_test.go`, `tokens/testdata/browser/texts.js` | two-way | `TestEachTextOfThePageToCopyFollowsThePageOfType`, `TestEachMistakeInATextIsSeen`, `TestEachSightOfTheTextsSeesAMistakeThatNoOtherSees` |
| 2 | Done. Its numbers are those of its study | `docs/web_test.go`, `docs/slide_test.go` | two-way | `TestThePageToCopyGivesTheNumbersOfItsStudy`, red on the page of before; `TestEachWrongNumberOfThePageToCopyIsSeen`; `TestHalfTheTimeIsWithinFiveInAHundred` |
| 3 | Done. The page has 7.50 s and 15.20 s | `docs/web.md`, `CHANGELOG.md` | two-way | `page-before-1200.png`, `page-after-1200.png`, `page-after-390.png`, looked at: no line moves, and both claims keep their size |
| 4 | Not done, by answer 1: a check for the page of a reader | none | | below |

- **It starts from the class of a text.** The audit of the design looked for the style that a text is drawn in. Today that lets two faults pass: a body at 500 is drawn as a label, and an `<h2>` with no class as the text around it.
- **The box of a line is the one of its block,** which the style of a claim already trims. A first form measured the letters on a canvas, and most of its parts could change with no test red: it went.

## What a program could read on the page of a reader

For the day of the first component (ADR 0155). Nothing of this is published.

| A program can | A program cannot |
| --- | --- |
| each text has one class, its own on a heading, a head of a table, a button, `<pre>` and `<code>`, and the whole style of it | that the style is the one for what the text is |
| its ink is one that the style may take | that the ink says what is true, as an error |
| 18 px at the least, 80 characters a line, never justified, broken by a hyphen, in capitals by a rule, or underlined out of a link | capitals that were typed, which look as an acronym does |
| no text on another, no page wider than its window at 320 px and at 200% | that two things stand near because they belong together |
| a claim no taller than its proof, of the number of its lines, not shrunk; two claims compared of one size | that a claim stands by its own proof, and that the proof says enough |
| the numbers and the words of a result, if its data is there: `Check` of `internal/result` does it for a canvas | that it was measured, on that sample, in those conditions |
| the contrast of a text on a plain ground | that a drawing says what its data says |
| that the faces arrived: `docs/web.md` gives the code already | whether motion explains something |

## Surface

None. The three tests that open the browser do it through `internal/browser`, which has no port and no network.

## Rollout

Nothing is deployed. Who copies the page after this gets the two new values. The signal to go back is a red of the tests above on the machine of CI alone.

## Checks

- Run here on the final files, under a ceiling of memory and of two minutes: the tests of `docs/` and of `tokens/` in the pinned browser, the format and the lint of Go and of JavaScript, `AGENTS.md` and `CLAUDE.md` byte for byte, `git diff --check`, the numbers of the ADRs, each one alone, the commit messages of the whole history and the title.
- `task check` of the whole repository and `task test:unit` of Armorer, on the final commit over `6afbff24`: green. After them only this line changed.
- What only CI shows: the same tests on its machine. In a loaded one here `TestEachMistakeInATextIsSeen` took 8 s of the 60 that a page has.

## Verified, and not

- Each new test was seen red without what it covers: point 2 on the page of before, point 1 on each of its mistakes, which stay in the test.
- The code of the check was then changed one value, condition, message or line at a time, in a copy. The last round, on each line that the critique changed: 110 changes, 102 stopped, 8 that do not compile, none that passes. Of the rounds before it, on the other lines, three pass: two texts that cover each other by less than a pixel, named in `unheld.md`; the count of a line that starts at 1 and not 0, which changes nothing; and the end of a message.
- One command was refused by the permissions of the session, a test program built apart and run once with no ceiling of memory. It was not tried again.
- The page to copy was looked at whole on `6afbff24`, before and after at 1,200 px, and after at 390.
- The changes to the code of the check were tried on `7a336656`. The 40 faults were run on `7a336656`, and again on `6afbff24`, whose page has other columns: the same 38 are refused.
- Not verified: Firefox and Safari, which the project does not run. The machine of CI.

## Way back

Revert the commit: the page and its tests go back together.

## Open points

- `docs/type.md` does not say that prose takes curly quotation marks and a command straight ones, which the user signed on 2026-12-24 (decision 18 of the design). Not written here: it was not agreed. `.ai-docs/topics/design/type.md` keeps it.
- `.ai-docs/code/docs.md` has more than 300 lines, the limit of `.ai-docs/README.md`: 352 before this work, 356 with it. Its parts want a folder of their own.

## Independent critique

`.ai-docs/reports/reviews/2026-12-30-implementation-check-of-the-pages/critique.md`.

9 findings, 8 accepted, 1 rejected, 0 to decide. Three were important: a text faded, scaled or hidden passed; no sight was dark, nor Product in a narrow window; and "Best of 3 boots" passed for "Median of 3 boots". The three are refused now, and what stays unseen has its line in `unheld.md`. The one rejected asked to change the risks of an accepted ADR.

## Sources

- The repository at `c011b247`, `7a336656` and `6afbff24`, 2026-12-30.
- `.ai-docs/reports/systems/2026-12-24-type-foundations/source/`: `src/audit.js`, `src/copycheck.py`, `jobs/seeds.json`, `jobs/seeds.sh`.
- The brand file in Figma, read through its connector on 2026-12-30, but for its page of type.
- The browser of `mise.toml`, chrome-headless-shell 159.0.8154.112, and Go 1.27.5.
