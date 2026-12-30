<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of how a paragraph breaks into lines, 2026-12-30

- Skill: /implementa
- Commit: `feat(armorer): leave no short word alone on a last line`, on the branch `worktree-what-a-version-promises`, over the design, `a7b76b5f`.
- Answers: increment 1, the only one, of `.ai-docs/reports/designs/2026-12-30-how-a-paragraph-breaks.md` (ADR 0163).
- The critique, word for word: `critique.md` in the folder beside this file.

A *fault* is a small change made on purpose, to see whether a test fails.

## Agreed

- `type.body`, `type.proof` and `type.voice` hold `"wrap": "pretty"`, the style sheet writes it in their classes, the views say it, and the rule goes from the page of `docs/web.md`. What a reader is writing stays on its line, by one rule of the sheet.
- Level: full, because a published interface gains a value that is one-way from 1.0.0 (`.ai-docs/critique.md`). No `/revisiona` had read the design: the manager session, on the user's delegation, asked that the two critics read the design, ADR 0163 and the code in this run.

**No signed page changes,** confirmed on the finished files in the pinned browser:

| What | Drawn | Lines moved | Pixels |
| --- | --- | --- | --- |
| The page to copy of `docs/web.md` | 129 widths, 320 to 1600 px | 0 of 1548 blocks | not compared |
| `docs/slide.html`, `docs/cover.html`, `docs/sheet.html` | at their size | 0 | 0 differ |
| The three rounds of `systems/2026-12-26-space-and-shape-rules`, **which import the style sheet of the product** | 16 pages at 320, 768 and 1280 px | 0 of 7299 blocks | 0 differ in 47 pictures of 48 |
| Every other signed page | its own CSS, not touched | none can | none can |

The picture that differs, the page of the second round at 320 px, is 21 px shorter in 2 drawings of 8 with the old sheet too, and in none of 8 with the new one: it is how that page loads, and not this change.

## Points

| # | Point | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| 1 | Done. The two schemas take `balance` and `pretty` | `tokens/{extensions,armorer.views}.schema.json` | **one-way with 1.0.0.** No version is published, so no migration and no backup; the way back is the revert, and the user signs 1.0.0 | `TestExtensionsSchemaRefusesEachFault`, `TestViewsSchemaRefusesEachFaultOfAStyle`, `TestViewsSchemaAsksOfAStyleWhatTheTokensDo` |
| 2 | Done. Three styles hold it in every medium | `tokens/type.tokens.json`, `tokens/medium/{slide,cover,sheet}.tokens.json`, the generated files | two-way | `TestTokensAreTheSignedOnes`, `TestViewsHoldTheSignedColorsAndStylesAlone` |
| 3 | Done. The sheet writes it, and ends with `:is(:read-write, textarea)` | `internal/css/{styles,values}.go` | two-way | `TestWriteGivesEachStyleAClass`, `TestBrowserGivesTheSignedColorsInEveryCombination`, `TestThePageToCopyHoldsWithThePackageAlone` |
| 4 | Done. The page to copy has no rule, and the words of the docs | `docs/web.md`, `docs/program.md`, `CHANGELOG.md` | two-way | `TestThePageToCopyHoldsWithThePackageAlone`, red with the rule put back; `TestThePageOfAProgramGivesTheValuesOfEachMember` |
| 5 | Done, added (A2). The labels of the slide and of the cover say it, as the one of the sheet | `docs/{slide,cover}.html` | two-way | `TestTheLabelOfACanvasBreaksAsItsStyle`, new, red without the line in each of the three |
| 6 | Done. The docs of the paths, and ADR 0163 | `.ai-docs/` | two-way | read |

**Where the design was wrong, or changed:**

- **"Each signed file carries its own CSS" is false.** Three folders of signed pages import the sheet of the product, so they were drawn before and after: the table above.
- **It left the labels of the slide and of the cover out.** They are in: the manager session, on the user's delegation, after finding A2. A report is not written again once its run has ended, so the design stays as it is, and ADR 0163 says it.
- **The rule for fields was `:read-write` alone:** it is `:is(:read-write, textarea)` (finding B1). With no `:is` a disabled field in `.type-title` would lose it, since the name of an element weighs less than a class.
- **The words promised more than Chrome does:** they say "no short word" now (A1, B3).
- **The text around the classes, in `tokens/testdata/browser/page.html`, did hide a fault.** It gave `pretty`, now a value of three classes: with `.type-body` silent on the break the test was green. It gives `stable`, and the same fault is red.

## Mutation trial

- **By a script,** each value and condition of the change turned alone into a near one: 41 faults. 38 fall by a test, and one by the generator, which refuses a word with no form. Two pass:
  - the rule for fields asked of the styles of paper and not of the screen: the same thing, since the generator stops when the two hold other names;
  - the rule left out of a sheet with exactly one style. Armorer has thirteen. No test holds it.
- **By a subagent,** six faults on the change before the fixes, in its own copy. Each survivor was planted again:

| # | Fault | Then | Now |
| --- | --- | --- | --- |
| M1 | `docs/program.md` gives `balance` the words of `pretty`, and the other way round | survived | words alone: named in `.ai-docs/code/tokens/unheld.md` |
| M2 | `docs/web.md` names `.type-data` in the place of `.type-voice` | survived | `TestAReaderIsToldWhichStylesLeaveNoWordAlone`, new, also on `CHANGELOG.md` |
| M3 | half of the copied rule stays in the page to copy | `TestEachMistakeInATextIsSeen` | the same |
| M4 | both schemas take `pretty` and never say what it is | survived | `TestTheSchemaSaysWhatEachValueOfAStyleIs`, new |
| M5 | the rule for fields names `[contenteditable]`, and not what stands inside | survived, with the expected sheet changed too | `TestThePageToCopyHoldsWithThePackageAlone`, with a paragraph in an editable box |
| M6 | the text around the classes is `pretty` again | survived | no test: named in `unheld.md` |

## Surface

None: nothing listens, runs, asks a permission or keeps data.

## Rollout

- With the next version of the package. A page that copied the old rule keeps working: it is in no layer, so it wins, and says the same.
- After it: `grep -c 'text-wrap-style: pretty' tokens/generated/armorer.css` says 3.
- To go back: words that move as one writes, or a proof with a line more. Revert the commit.

## Checks

- The unit tests of Armorer: 581 of 581 pass, those in the browser too.
- `task check` of the whole repository, `lint:commits` and `lint:title`: green on this commit, or it is not handed over.
- Only CI can show: nothing of this change. No long test belongs to it.

## Verified

- In the pinned browser, `chrome-headless-shell` 159: the table of "Agreed"; an empty and a disabled field, an editable box and an editable title; print, on the draft.
- **Not verified:** Safari and Firefox, which nobody has seen draw it, and none was installed for it. That a long word may end a paragraph alone is measured in Chrome only. The switch of a text edited in its place was measured by critic B alone.
- Held by no test: the words of the docs; that the last line is seen with two words on a page; the time to lay out.

## Way back

Revert the commit: each page to copy gets its rule again. No product reads the value yet.

## Independent critique

- Level: full, because it changes a published interface with a door that closes with 1.0.0.
- Critic: `.claude/agents/critic.md`, twice: A the format, the doors and the docs; B the code, the tests and what is seen. Both read the design, ADR 0163 and the change before the fixes.
- Count A: 4 findings: 4 accepted, 0 rejected, 0 to decide. Cost: 108,705 tokens, 1.8 minutes.
- Count B: 4 findings: 4 accepted, 0 rejected, 0 to decide. Cost: 82,647 tokens, 2.4 minutes.
- The briefs and the replies, word for word: `critique.md` in the folder beside this file. Nothing was rejected, so there is no rebuttal. No critic read the fixes.
- Trials: M, six faults, five survivors: three have a test now, two are named among what no test holds. Cost: 188,624 tokens, 8.1 minutes.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted, important, fixed: "no short word left alone" in both schemas, `docs/web.md`, `docs/program.md`, `CHANGELOG.md` and the ADR; the third of the line is said as Chrome's | the design's own source, `score_line_breaker.cc`, has the limit | `held:` `.ai-docs/principles.md`, 15: a claim with its source, and the source said less |
| A2 | Accepted, important, fixed: one line in the slide and one in the cover, by the answer below | 0 pixels differ; the new test is red without each line | `held:` `.claude/skills/revisiona/checklist.md`, "Design system": a limit in the doc that its reader reads |
| A3 | Accepted, minor, fixed: `docs/web.md` says that inside a `.type-title` such a browser breaks the text as the title | by inheritance; Firefox not seen | |
| A4 | Accepted, minor, fixed in the ADR and in `css.md`: the first rule of the styles with no class | `grep` on the sheet | |
| B1 | Accepted, important, fixed: `:is(:read-write, textarea)` | a disabled `textarea`, and one in `.type-title`, are `stable`; red with `:read-write` alone, and with no `:is` | `work:` a field that a form disables is no longer `:read-write` |
| B2 | Accepted, minor, written in `docs/web.md` and in the ADR | critic B's count: 38 of 240, and 94 in a title | |
| B3 | Accepted, minor, fixed with A1 | as A1 | |
| B4 | Accepted, minor, written in `css.md` and in the ADR | no `@scope` of the sheet writes the break | |

### To decide

| Question | Recommendation | Answer |
| --- | --- | --- |
| A2: one line in the slide and in the cover, or a sentence on the limit? | the lines | the lines, if the pictures stay the same and neither page is a signed file (the manager session, 2026-12-30). Both hold: the signed canvases are in `.ai-docs/reports/systems/2026-12-24-composition-of-media-3` |

No proposal of a line for a skill.

## Sources

Read on 2026-12-30: those of the design, at the versions it names; HTML, "`:read-write`", by what the pinned browser does with a disabled field; `golangci-lint` and the tasks at the versions of `mise.lock`.
