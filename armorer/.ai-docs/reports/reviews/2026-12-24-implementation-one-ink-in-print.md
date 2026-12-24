<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of one ink in print, 2026-12-24

- Skill: `/implementa`
- Commit: 0179696
- Design: `.ai-docs/reports/designs/2026-12-24-one-ink-in-print.md`, its one increment
- Review: `.ai-docs/reports/reviews/2026-12-24-design-one-ink-in-print.md`, "ready with fixes": its findings 4 to 10 and 13 are in this change

## Agreed

- When a web page is printed, the four states (error, warning, success, information) take the ink of the text. On a screen nothing changes.
- The rule is data: a third choice of the tokens, `medium`, with `wide`, a window, and `sheet`, a page that is printed.
- Level: full, because a pair of colours changes and a published name is added.

## Points

Everything agreed is done, but for one line of the plan: the last row of the table.

| Point | Done | Where | Proof |
| --- | --- | --- | --- |
| The choice `medium`, last in the order, `wide` by default; `sheet` names one file with the four states | yes | `tokens/medium/sheet.tokens.json`, `tokens/armorer.resolver.json`, `tokens/contrast.schema.json` | `TestTokensAreTheSignedOnes` and the tests of the pairs on 12 views; `TestModifiersAreTheSignedOnes` |
| The generator compares each view on paper with the same one on screen, and writes the difference under `@media print` | yes | `internal/css/css.go`, `internal/css/sheet.css.tmpl`, `cmd/generate/main.go`; 10 lines more in `tokens/generated/armorer.css` | the literal sheet and 13 more refusals in `internal/css`; the browser test, 117 combinations on paper and 123 on screen |
| Findings 4, 5 and 7: what `README.md` says of an edge, of a part with its own ink, and why | yes, word for word | `README.md`, "On paper"; `CHANGELOG.md` | `TestPaperInksTheRolesTheReadmeNames` holds the four names and, new here, the name of the ink |
| Finding 6: renders that show what the rule must prove | yes | below | looked at, each |
| Finding 8: the states on paper under forced colours | yes | `tokens/browser_test.go` | the rule turned off there fails `TestBrowserKeepsTheRulesOfTheReadmeInForcedColors` |
| Finding 9: a default `medium` that is missing, or is the sheet, is refused by its reason | yes | `internal/css/css.go` | `TestWriteRefusesADefaultMediumThatIsNoScreen`, and three cases in `cmd/generate`; seen to fail before the code |
| Findings 10 and 13: the docs | yes | `.ai-docs/code/tokens.md`, `.ai-docs/code/internal/css.md`, `.ai-docs/code/internal/contrast.md`, `.ai-docs/code/cmd.md`, `.ai-docs/overview.md`, `.ai-docs/topics/design.md`, `.ai-docs/topics/icons.md` | read |
| "Confirmation" of ADRs 0048, 0050 and 0053 | no | their `Details:` line only | they are on the default branch, where `.ai-docs/README.md`, "Order", lets only the status and that line change. The tests that confirm them are named in the two docs it points to |

- Door: `medium`, `wide`, `sheet` and the meaning of the four states on paper are two-way today, and one-way from 1.0.0 (ADRs 0050 and 0053).
- Each new or changed test was seen to fail without what it covers: by the seeded faults below, or before the code was written.

### What is seen

![A page printed with no grounds: before, after, then both in grey](2026-12-24-implementation-one-ink-in-print/paper.png)

Four real PDFs of the pinned browser, at 144 dots an inch, grounds left out as a browser does. From the left: before, after, before in grey, after in grey.

- Before, in grey, the error is lighter than the words around it. After, it is as dark.
- An edge alone no longer says which field is wrong: the second field and the third look the same. The third says it by the words under it, as `README.md` now asks.
- A part in a chosen dark prints as the page. Brand keeps its ground, and its words are all of one ink.

![The page after the change, printed with its grounds: from a dark system, where the browser imposes a dark theme, in forced colours](2026-12-24-implementation-one-ink-in-print/paper-with-grounds.png)

- With the grounds, the three cases print the same. Coloured pixels in each print, before and after: 31,066 and 0.
- On screen, in light and in dark, the page has the same pixels before and after.
- Firefox 158 prints the same: 13,441 coloured pixels before at 96 dots an inch, 0 after.
- The contrast of a state on paper rises: the lowest was Lc 70.8, the error on a pressed surface, and is now 91.

To make them again, from `armorer/`: the four signs with `source/signs.py <folder>` of the second foundations of the icons, then `source/print.py <browser> <that folder> fonts/inter/InterVariable.woff2 <old sheet> <new sheet> <out>`, then `source/firefox.mjs <out>`. Two runs gave the same bytes.

## Mutation trial

A subagent, on its own copy: 13 faults. Each was run again here, with the tests before and after, by `source/trial.py`.

| # | Fault | First result | Now |
| --- | --- | --- | --- |
| M1 | the roles that paper changes compared between the two themes, not between contexts | survived | caught, a new case |
| M1b | on paper, a ground as dark as its ink is let through | survived | caught, a new case |
| M1c | two colours of another chroma alone count as one | survived | caught, a new case |
| M2 | only the colour compared, not the alias | caught | caught |
| M3 | the rule of print on every section | the literal alone; survived with the literal written again | caught by the browser |
| M4 | the rule of print outside the layers | the same | caught by the browser |
| M5 | the two defaults swapped in `cmd/generate` | refused | refused |
| M5b | the name in place of an empty default | survived | survives: it changes nothing, see "Verdicts" |
| M6 | information left out of the sheet | caught | caught, by the browser too |
| M6b | `medium` before `context` | refused | refused |
| M7 | at most two choices in `when` | survived | caught, the case now has all three |
| M8 | the fixture without the `$root` of its alias | survived | survives: a weaker test, see "Verdicts" |
| M8F | an alias that keeps its `$root` | caught, unless M8 is in place | the same |

- M3 and M4 mattered: a product that sets `--color-state-error` on `:root` would have lost its colour on paper, against `README.md`. The browser test now prints a page with an error and an ink of a product, in 18 combinations: the error stays as it was set, and the other three states take that ink.

My own faults, 100 with one control, by `source/faults.py`: 92 seen. The 8 left are words, and `.ai-docs/code/tokens.md` says that only a review reads them:

- the changelog without `medium`, or with another ink; the descriptions of the sheet, two faults, and of `medium`;
- `README.md` on an edge, on `@media print`, and on a state colour of a product. The last is true in the browser test, which reads no words.

## Surface

None: nothing listens, runs or is trusted that was not before.

## Rollout

- It takes effect at the merge. No version is released, and no product links the sheet.
- After the merge: `task generate:check` and `task test:unit`, both run here. Then print any page that links the sheet: the error is as dark as its text.
- Signal to go back: a printed page with a state in colour, or on a screen a state in the ink of the text.

## Checks

- The fast checks: pass, in 60 seconds. The unit tests: all 8 packages pass, in 1.3 seconds. The title of the commit passes its lint.
- Only CI can show: the same checks on its own machine, where the browser starts slower.

## Verified

- Done: all that is above.
- Not done: Safari; a sheet of real paper; forced colours on Windows; the locks and the commit messages, which the verify of `/consegna` runs.
- A conflict to know: the worktree `token-views`, at `8382a8a`, writes the JSON of the views for six views. ADR 0053 wants it after this change, as a list of twelve. It must be designed again before it ships.

## Way back

Revert the commit. Nothing is left behind.

## Independent critique

- Level: full, because a pair of colours changes and a published name is added.
- Critic: none in this run. `/direzione-critica` follows, then the two critics of `/revisiona`.
- Trials: one mutation trial, 13 faults, 8 holes: 6 accepted and now caught, 2 rejected. Cost: 175,787 tokens, 6 minutes.
- The brief and the reply, word for word: `.ai-docs/reports/reviews/2026-12-24-implementation-one-ink-in-print/critique.md`.

### Verdicts

The reply gives no gravity; the one here is the author's.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M3, M4 | Accepted, important, fixed | run again: caught by the browser test alone, with the literal written again | `held:` `.ai-docs/code/internal/css.md`, "The tests": the literal stops no fault made on purpose. The next rung, a test, is here |
| M1, M1b, M1c, M7 | Accepted, minor, fixed | run again: each caught by its new or changed case | `held:` `.claude/skills/revisiona/checklist.md`, "Tests" |
| M5b | Rejected | with no such modifier, every view is refused before that value is read: "no medium at all" in `cmd/generate` | none |
| M8 | Rejected | it weakens a test, not the code: with the fixture as it is, M8F fails three tests | none |

Nothing is left to decide, and nothing is proposed for the skills.

## Sources

- The design, its review and ADRs 0040, 0048, 0050, 0053 and 0054, at 0179696.
- The official schemas of DTCG 2025.10, in `tokens/testdata/dtcg-2025.10/`: they take the document with its third modifier.
- Tools: Go 1.27.5 and Chrome headless shell 159.0.8154.112, the pinned ones, through mise; golangci-lint, Biome, Ruff and REUSE through `task --dir .. check`; Firefox 158.0, Poppler 26.01.0 and Pillow 13.0.0 of the machine, for the renders.

Could not be verified: how a printer in grey turns the old colours into grey. The picture uses the luminance of Pillow.
