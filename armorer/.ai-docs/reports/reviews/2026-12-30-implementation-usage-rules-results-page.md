<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of usage-rules-results-page, 2026-12-30

- Skill: /implementa
- Commit: `docs(armorer): give a measured result and its slide a page each`, on the branch `worktree-usage-rules-results-page`.
- Answers: increment 1c of `.ai-docs/reports/designs/2026-12-25-usage-rules-structure.md`.
- The critique: `.ai-docs/reports/reviews/2026-12-30-implementation-usage-rules-results-page/critique.md`. The scripts: `source/` beside it. The renders: `docs/slide.png`, and beside the critique `slide-dark.png` and `slide-pdf.png`.

Words used here: a *fault* is a small change made on purpose, to see whether a test fails. *Seen* says that one fails. D1 or K7 is the name of a rule in the inventory, `.ai-docs/reports/plans/2026-12-25-usage-rules/rules.md`. The *homes* are `source/homes.psv` of the design, which gives each rule its place. *Foot* is where the letters stand.

## Agreed

- Increment 1c: a page on a measured result, a page on a slide that holds one, the slide to copy with its picture, the test that a rule has one home, those of the values, of the example and of the render, and the description of `mark.tie`.
- The session `manager-sessioni-claude` started the run and answers on the user's delegation. What it decided, on 2026-12-30:

| # | Question | Answer |
| --- | --- | --- |
| 1 | The picture may not come out the same on the machine of CI. How is it compared? | "If slide.png does not come out identical in CI, keep the picture and hold only what a check can prove: say which" |
| 2 | "A claim beside its proof" of `docs/web.md` has 15 fixes that wait | Not touched here: another work makes them |

- Level: normal, because each door is two-way until 1.0.0: no token is added, renamed or removed, no value changes, and nothing reaches a deployment. One critic.
- No ADR. The exact comparison of a picture is cheap to undo, and `.ai-docs/code/docs.md` says how and why. The number 0157 is free.

## Points

| # | Point | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| 1 | Done. The page on a measured result | `docs/results.md` | two-way until 1.0.0 | the roles, the differences and the result it shows are held; "Rule by rule", below |
| 2 | Done. The page on a slide | `docs/slide.md` | the same | 19 values worked out from the tokens, the room under the claim, the names of what a copy sets |
| 3 | Done. The slide to copy, and its picture | `docs/slide.html`, `docs/slide.png` | the same | the styles, the measures, the words, the lanes and each pixel; looked at whole and at 1:1, in light, in dark and as a PDF |
| 4 | Done. One home for a rule | `docs/home_test.go` | two-way | with the pages of before it is red on `README.md`, `docs/web.md` and `docs/colour.md` |
| 5 | Done. `mark.tie` speaks of its own line, in three media | `tokens/medium/` | the same: its meaning does not change | "four times as wide" is in `docs/slide.md`, where a test works out the 8 px |
| 6 | Done. The browser of the tests draws a page | `internal/browser/browser.go`, `Capture` | two-way | `TestBrowserDrawsAllThePage`, and a drawing of a page that fails |
| 7 | Done. What moved leaves its old place, and the way in | `README.md`, `docs/web.md`, `docs/colour.md` | the same | `TestTheReadmeLeadsToEachPage`, red without the two rows |
| 8 | Done. The changelog, the docs of the paths, the Map | `CHANGELOG.md`, `.ai-docs/`, `CLAUDE.md`, `AGENTS.md` | two-way | read |

**Not as the design drew it:**

- The example of a refused result, and the advice to write what was measured, wait for increment 2, with "A result as data", their home in `README.md`.
- K21, the space between the groups of a label, is not in the page, as decided before. The slide draws one blank line there, as the signed one.
- D10 puts the order of the runs at zero. The signed slide says it in the label, so the page says "there, or beside the drawing".
- The page also tells who copies the slide what to set, and the slide has the size of its sheet. The design did not name it; findings 3, 4 and 5 show that a copy goes wrong without.

## Rule by rule

Read against the homes: `docs/results.md` has D1, D2, D3, D6, D7, D8, D10, D11, D17, D21, D30, K10 and K29; `docs/slide.md` has K1, K4 to K9, K19, K22, K28 and K30. Each rule of increment 1 is on its page, but for K21.

What left its old place, and where it is today:

| Before | Today | What it binds |
| --- | --- | --- |
| `README.md`, "Foundations": the proof starts three nodes after the claim, the node in the middle of that space, the line four times as wide between the levels | `docs/slide.md`, "Its measures", with the values of a slide; a cover and a sheet are sent there, with theirs | the same |
| `README.md`: what `layout.*`, `mark.*` and `data.*` give one by one | their descriptions, which said it already | the same |
| `docs/web.md`: what each measure of a result is for | their descriptions, which said it already, the height that grows and the short step too | the same |
| `docs/web.md`: which role draws a run, the step, zero, the node | the table of `docs/results.md`, for every medium | wider: it held for a web page |
| the description of `mark.tie`: four times as wide | `docs/slide.md`, 4 × `mark.tie` | the same |
| `docs/colour.md`: the line that parts, and the edge, in two items | one item, the same rule | the same |

## The picture

**What could make it differ, and what was tried.** The browser is the pinned one, 159.0.8154.112, and the letters are ours. What is left is the machine: its processor, and what its configuration asks for the letters.

| Trial, on 2026-12-30 | Result |
| --- | --- |
| Four configurations of the fonts, one of them with full hinting, another order of the colours of the screen and embedded bitmaps; and one font installed, not many | the same bytes, with two switches: `font-render-hinting=none`, `disable-lcd-text` |
| The same, with no switch | other pixels |
| A configuration that asks for no smoothing of the letters | other pixels, with the switches too |
| No font at all on the machine | the letters of Barlow are gone, and nothing says so |
| Virtual machines with three processors, `source/processors.txt` | the same bytes: Nehalem, with SSE4.2; Haswell, with AVX2; a Ryzen AI 9, with AVX-512 |

So the comparison is exact, with no tolerance. The runner of CI has not drawn it yet.

**If it is red there, and green on another machine:** `TestTheSlideIsDrawnAsItsPicture` and `differences` go, and the picture stays. The other tests of the slide read no pixel, and hold the lengths, the styles, the words, the values, the lanes, the roles, the scale, the sheet and the data. Nothing would hold the place of each part, nor that the picture is of the page as it is.

## Faults

- **Before the change, red.** With `README.md`, the pages and the descriptions of before, three tests are red: no way to the two pages, a rule on one token alone in `docs/colour.md`, and the repeats of `README.md` and `docs/web.md`.
- **In `docs/slide.html`,** by `source/faults.py`: each number made larger and smaller, each declaration and each part taken out, each name of a property and each text changed. Of 360, 349 are seen. The other 11: seven change nothing that is seen, as the ends of the tie, which are under the node and under the step; four are in what only a print shows, the margin of the sheet and `print-color-adjust`.
- **In the pages,** by the `source/faults.py` of `.ai-docs/reports/reviews/2026-12-30-implementation-usage-rules-web-page.md`: a name, a number or an address changed, an item, a row, a block or a heading touched.

| Page | Faults | Seen |
| --- | --- | --- |
| `docs/results.md` | 50 | 24 |
| `docs/slide.md` | 109 | 86 |
| `docs/web.md`, "The measures of a result" | 39 | 33 |
| `README.md`, from "Open the page of what you make" to the item on the space and the shape | 53 | 39 |

- What is not seen there is words: the text of a rule, a heading, a number of the prose as "10%" or "three runs". `.ai-docs/code/docs.md` says so. "Four times as wide" put back in `mark.tie` is one of them: it says a rule again in new words.
- **In the Go code** of the tests and of `Capture`: 418 near values, conditions turned round, words and calls taken out. 32 do not build, 306 are seen, 80 are not. Of these, 36 are words of messages. 42 change only a message, an order, the room kept for a list, or a number read with fewer bits. Two would make a test see less, and a fault by hand shows that each line is needed: a repeat of seven words alone at the end of a page, and a scale too small, 2.1, beside one too large, 2.13.
- **After these, one function changed,** `runs` of `docs/home_test.go`: a name between backticks ends a run of words. Another work had just brought to `docs/web.md` "of `x` and of `y`, and the one", which stood there already, and the test was red on words that say no rule. Its ten near values were tried again: eight are seen, one is the room kept for a list, and one is the end of a run, held by the fault by hand of seven words alone at the end of a page. The pages of before are red with it too, and the table above was counted again with it.
- **By hand, each red:** a run of 160.4 in the place of 154.4, in the page and in the slide; another day; the rule of the scale written twice in one page; a sheet of another height; a name that the slide does not have; 95 and 101 px of room.

## Surface

None on a system. For who reads the package: two pages, a slide to copy and its picture more. Who opened "The measures of a result" of `docs/web.md` finds the names there, and what each is for one link away.

## Rollout

- It reaches its readers with the push to the default branch: no version is published, and no tag exists.
- After it, the owner looks at the job of CI that runs the tests of Armorer: `TestTheSlideIsDrawnAsItsPicture` draws the slide there for the first time. Then opens `README.md` on the forge, "A slide with a result", and sees the picture.
- The signal to go back: a picture that is not there. For a red test, "The picture" says what goes.

## Checks

- On the final tree: the unit tests of Armorer, but for those of `results/`, which it does not touch; the formats and the lints of `armorer/`, but for YAML, of which it changes no file; the licences; the parity of `CLAUDE.md` and `AGENTS.md`; the whitespace. All pass.
- The fast checks of the whole repository, all together, passed before the fixes of the critique. They were not run again: the manager session runs them on the commit that is pushed.
- The commit messages of the whole history: they pass. The numbers of the ADRs are unique.
- **Only CI can show** that its runner draws `docs/slide.png` pixel by pixel.

## Verified

- On the final tree: the tests, the links, the names, the faults, the render in light and in dark, the PDF.
- **The PDF,** by hand, with the grounds left out as a print dialog does: one page of 1440 × 810 points, with its ground, its node and its label. No test holds that it has no margin and keeps its ground.
- The Figma file, read only, on 2026-12-30: the colours of the slide are those of its cards.
- **Thrown away:** four other virtual machines, where the browser did not answer in 30 s, its limit. This computer was very busy, the likely cause and not a proved one: `source/processors.txt`. In CI the tests of `internal/browser` start the same browser with the same limit already.
- **Not seen:** the page as the forge draws it, and the picture on the runner of CI.

## Way back

Revert the commit. `README.md` and `docs/web.md` have their words again. Nothing else reads the two pages; the slide to copy is read by its tests alone.

## Independent critique

- Level: normal, because each door is two-way and no token changes its name or value.
- Critic: `.claude/agents/critic.md`.
- Count: 11 findings: 11 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 180,167 tokens, 3.8 minutes.
- The brief and the reply, word for word: `.ai-docs/reports/reviews/2026-12-30-implementation-usage-rules-results-page/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, important, fixed: "no claim, no node and no step from one level to the other", and the short step of a web page is named, with the way to its description | D2 and D9 of the inventory, the descriptions of `data.step.thickness` and `color.data.step` | `work:` two rules decided on a canvas were written for every medium |
| 2 | Accepted, important, fixed in part: the message gives the whole command, and how to tell a fault of the page from a machine that draws otherwise; it names no folder that is gone. The image of a red run in CI is still lost: to keep it asks for a step of the pipeline, which is another work. `.ai-docs/code/docs.md` says so, and what to do | the message, seeded with a dark slide | `bar:` the first proposal below |
| 3 | Accepted, important, fixed: `docs/slide.md`, "Put your result in", starts with the two links and says what a wrong address does | a copy in another folder: no drawing, no error | `held:` `.claude/skills/revisiona/checklist.md`, a rule to copy is tried as its reader copies it; the second proposal |
| 4 | Accepted, important, fixed: `@page` with the size of the canvas, held to the tokens, and `print-color-adjust: exact` | the PDF before, a Letter sheet with no label; after, `slide-pdf.png` | `held:` `.claude/skills/revisiona/checklist.md`, the same line: "a page printed without its grounds" |
| 5 | Accepted, important, fixed: the page says the room under the claim, 99 px, and what each number of the copy is. By that rule 2.12 is the largest scale, to a hundredth, and a test holds it. The signed rule was a blank line and the white over the word, and the page had left out the second | 86 + 13 px, from `gap.seen` and `fit` of the signed sources; 100.7 px in the slide, 97.8 with 2.13 | `held:` `.claude/skills/revisiona/checklist.md`, the same line |
| 6 | Accepted, important, fixed: a page is compared with itself too, which found six repeats, all older. Two descriptions with the same words still pass, and the doc says so and why | the scale rule written twice in `docs/slide.md`: red now | `work:` the sentence of the doc was wider than its test |
| 7 | Accepted, minor, fixed: `TestThePageShowsWhatItsStudyMeasured` compares the result with the entry of the study and the register, and the slide with its date | 160.4 in the place of 154.4: red | |
| 8 | Accepted, minor, fixed: the file is there | `source/processors.txt` | |
| 9 | Accepted, minor, fixed: the changelog covers the code of `docs/slide.html` | read | |
| 10 | Accepted, minor, fixed: "no code of Armorer draws a result from its data yet", in both places, and the name stands on the bottom margin | `docs/slide.png` | |
| 11 | Accepted, minor, fixed: the command of the message has `-outputdir` | read | |

**The runner-up of the critic,** the picture kept with no exact test until the runner has drawn it once. Not taken: the answer of the manager session asks to see it in CI first, the trials above say that nothing known makes it differ, and the way out is one test to take off.

### Rebuttal

None: no finding was rejected.

## Proposal

Two lines wait for the yes of the user in person: the delegation of the manager session does not reach the skills.

1. For `.claude/skills/revisiona/checklist.md`, among the lines on tests:

   > A test whose result can change with the machine says in its message how to tell that from a fault, and what the machine made can still be read after the run.

   The fault it would have caught: finding 2. The case can be seeded: the message that names a folder deleted when the test ends. Recommended: yes.

2. For the same file, "A rule that a doc gives to copy is tried as its reader copies it", after "beside the other rules that the doc gives":

   > from another folder,

   The fault it would have caught: finding 3. The case can be seeded: the page with no word on its two links. Recommended: yes.

## Sources

Read on 2026-12-30:

- The design, its `source/homes.psv`, the inventory and its `rules.psv`; the signed slide and the sources of `.ai-docs/reports/systems/2026-12-24-composition-of-media-3.md`; `CLAUDE.md`, `.ai-docs/principles.md`, the checklist, `.ai-docs/critique.md`; ADRs 0141 and 0155.
- `monados/benchmarks/results/network.jsonl`, the entry of 2026-12-25, and its copy in `results/testdata/monados/`.
- Go 1.27.5, `chromedp` and `cdproto` at the versions of `go.mod`, and the pinned Chrome headless shell 159.0.8154.112, by the tests.
