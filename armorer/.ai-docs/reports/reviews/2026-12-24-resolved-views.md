<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the resolved views, 2026-12-24

- Skill: /revisiona
- Commit: `482665a` in the worktree `.claude/worktrees/token-views`, against `213b7f1`, where the branch left the default one; the default branch read at `6998090`.
- Reviews: the changes of the work, all of them: the JSON of the six views, its schema, the package that writes it, its tests, the section of `README.md` for its reader, and their docs. The report of the implementation was read as a claim, never reviewed again.

## Verdict

- **Ready with fixes.** No finding is blocking. Two are important, and both are one sentence: what a program does on paper. The schema leaves it out, and no test holds it in `README.md`.
- The colours, the generator and the shape of the file hold: no finding asks to change a value or a member.
- Level: full, because the work adds a published token interface (`.ai-docs/critique.md`). It is the first review of this code. The design had its own: `.ai-docs/reports/reviews/2026-12-23-design-css-and-json-outputs.md`.

## Findings

"Tried" means in a scratch copy of `482665a`. The fixes of findings 1, 2, 4, 5, 6 and 7 were tried there: each check below is green on them, and red on its fault.

1. **The schema gives the rule for the theme and leaves out paper** (`tokens/armorer.views.schema.json:97`).
   - It says "the choice of the reader, then the preference of the system, then light", as if that were all. `README.md:227` adds "On paper, always light", which the user decided (ADR 0040). A program written from the schema prints a chosen dark in dark: `#F0EDF1` on `#121319`, in place of `#15161C` on `#F3F1F4`. On a printer that leaves out grounds the words are almost white on white. Nothing says so.
   - Fix: "…then light. On paper, always light. The context is…", in the words of `README.md`. The other way, to take the whole rule out of the schema and leave it in one place, loses: the schema is the contract that a program is built from, and the design put the order there.
   - Check: finding 2.
   - Important. Verified; the pale words are inferred from the "Context" of ADR 0040. Found by critic A and the author of the review.

2. **No test holds the rule for paper** (`tokens/views_test.go:238`).
   - `TestReadersOfTheViewsAreToldTheDefaults` asks for the order of the theme and for the default context. With "always dark" in `README.md`, or with the sentence gone, all nine packages are green. For the CSS the browser test proves paper; here the sentence is the whole mechanism.
   - Fix: the same test asks for "then light. On paper, always light." in the schema and in `README.md`. The sentence crosses a line there, so the test joins the words of the file with one space first.
   - Check: the test is red today, for the schema; green with finding 1; red again when `README.md` says "always dark".
   - Important. Reproduced. Found by critic A, and by critic B as minor.

3. **The section for programs is silent on four things its reader needs** (`README.md:216`). A reader sent there by the first lines of `README.md` does not learn:
   - that the forced colours of the system win (ADR 0018, the user decided). Followed to the letter, the section paints its HEX over a palette that the reader asked for;
   - that Brand is dark in both themes, so the controls of the toolkit take their dark form there. In a page `color-scheme` does it; the JSON has nothing for it;
   - where the limits of a role are: `color.text.display` is for text over 36 px, `color.text.secondary` for a weight of 500 or more. They are in the descriptions of `tokens/theme/`;
   - that Brand keeps its ground on paper, with the proof before a print run, and that a PDF is paper too: ADR 0040 accepts that a dark page gives no dark PDF.
   - Fix: a line for each, and no new rule: each is already decided or written elsewhere.
   - Check: words. The three that choose a view or a palette go in the test of finding 2; the other in the list "What no test holds" of `.ai-docs/code/tokens.md`.
   - Minor: nothing said is false, and no product exists. The gaps are verified, their effect is inferred. Found by critics A and B; the second also by the author of the review.

4. **The rest of the section can go wrong with every test green** (`README.md:216`), and the doc of the tests does not say so.
   - Green today: `components` or `hex` under another name in the table, "unless you want another" for the context, and two of its links, each to a file that is not there. No shared check reads the links of a Markdown file. `.ai-docs/code/tokens.md:192` says "What a reader is told is held too", and its list "What no test holds" names none of these.
   - Fix: `TestReadmeLooksUpColorsThatTheViewsHold` compares the names in the table with `components` and `hex`, and opens the links of the section; the test of finding 2 asks for the sentence on the context whole. A check of the links of the whole repository is a wider change, not asked here.
   - Check: the five edits, each alone.
   - Minor. Reproduced. Found by critic B.

5. **The test of the three components compares two words of each** (`tokens/views_test.go:224`).
   - "The hue, in radians" and a lightness "from white to black" pass. The unit and the direction are what a conversion needs.
   - Fix: the three descriptions, whole, as literals.
   - Check: the two edits, each alone.
   - Minor. Reproduced. Found by critic B.

6. **Two edges of the schema are not edges** (`tokens/views_test.go:98`).
   - The chroma has no maximum on purpose, and the case called "the most of each number" stops at 0.5. So a maximum of 0.5 could enter the schema unseen. The same for a role name: four parts at most would pass.
   - Fix: a chroma of 5, and a role with one part more, `color.data.series.10.hover.focused`.
   - Check: both limits put in the schema, each alone.
   - Minor. Reproduced. Found by critic B.

7. **`Write` takes the same choice twice, and the last wins in silence** (`internal/views/views.go:78`).
   - `.ai-docs/code/internal/views.md` gives that very fault as the reason of `ErrInput`. The same happens with no `Levels`. `cmd/generate` cannot reach it: the document gives six different choices.
   - Fix: a view that already holds colours is refused, with `ErrInput` and the choice in the message. An empty input stays: the schema and the test of the values refuse the file it gives.
   - Check: a row in `TestWriteRefusesWhatTheFileCannotSay`.
   - Minor. Reproduced. Found by critic A and the author of the review.

## Doors

None is one-way. No version is released and no product reads the file, so a member can still change with a line in the changelog. It becomes a published interface at 1.0.0 (ADR 0038, "Consequences").

Blast radius: this repository. A fault in the writer stops the fast checks and the unit tests, here and in CI. The commit goes back alone, and the style sheet does not depend on it. The two commits of the default branch that this branch lacks touch only `../monados/` and its lines of `../REUSE.toml`.

## Since the last review

- Finding 8 of `.ai-docs/reports/reviews/2026-12-23-design-css-and-json-outputs.md`, the only one left for this increment: fixed. Its 31 faults are in `tokens/views_test.go`, with 17 more, and each is refused.
- The runner-up of the design, a list of views each with its input, is still sound: it would also take paper as data. It loses on one lookup with no search. ADR 0038 asks the question again at the first persistent consumer.

## Checks

- The fast checks: exit 0, on the commit and again with this report.
- The unit tests, `task test:unit`: exit 0, nine packages.
- The lint directives of the new files: with all of them taken away, each of the five linters they name fires. None is idle.

## Independent critique

- Level: full, because the work adds a published token interface.
- Critic: `.claude/agents/critic.md`, twice: A with the first half of the checklist, B with the second.
- Count A: 4 findings: 4 accepted, one point of A3 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 124,400 tokens, 2.1 minutes.
- Count B: 5 findings: 5 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 172,961 tokens, 4.4 minutes.
- Author: findings 1, 7 and the second line of 3. They were written down after the reply of A and before the one of B; the trials of a reader and of `Write` had been started before both. The author of the review also wrote the code, in the same session.
- The briefs and the replies, word for word: `.ai-docs/reports/reviews/2026-12-24-resolved-views/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted, important: finding 1 | no "paper" and no "print" in the schema; the reader run again | `held:` `.ai-docs/principles.md`, principle 9: a fact in two places, and one of them short. The proposal below |
| A2 | Accepted, important: finding 2 | both edits run again: nine packages green | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": which test fails when the change is reverted. The class came back a second time in this work (M1 and M5 of the implementation), so the next rung was asked: the proposal below |
| A3, forced colours, Brand on paper, the limits of a role | Accepted, minor: finding 3 | the section, read against "In forced colours" and "On paper"; `tokens/theme/light.tokens.json:129` and `:145` | — |
| A3, whether a PDF is paper | Rejected as an open question, minor | ADR 0040, "Risks": "Nobody can export a dark PDF of a dark page", the cost of the choice. The words go in finding 3 | — |
| A4 | Accepted, minor: finding 7 | own trial: the second colour, no error | — |
| B1 | Accepted, minor: findings 2 and 4 | the five edits run again: green | — |
| B2 | Accepted, minor: finding 5 | both edits run again: green | — |
| B3 | Accepted, minor: finding 6 | both limits run again: green | — |
| B4 | Accepted, minor: finding 3 | ADR 0018, "forced colours honoured" | — |
| B5 | Accepted, minor: finding 4 | the list, read | — |

### To decide

- **A line for `/implementa`, "Write and prove".** It asks to change alone each value, condition and message of the code, and never the sentences that a reader follows. Findings 1 and 2 passed there. Proposed: "The same for each sentence that tells a reader what to do, in `README.md` or in a schema: change it alone and see a test fail, or name it among what no test holds in the doc of its path. A rule written in two places is whole in both." Answer of the user: add it. Written in this run. No case of an evaluation goes with it: the evaluations seed faults for `/revisiona`, not for `/implementa`, and none exists yet.

### Rebuttal

- None: nothing of gravity blocking or important was rejected.

## Sources

All read on 2026-12-24.

- The design, its review, ADR 0038, and the lines of ADRs 0018, 0024 and 0040 named above, at `482665a`; `.ai-docs/topics/design.md`, "What is supported".
- The signed colours, `.ai-docs/reports/systems/2026-12-20-colour-foundations-3/source/out/matrix.json`: critic B compared all 180 pairs of view and role, and worked out the 180 HEX with another conversion. None differs.
- Python `jsonschema` 4.19.2, as a second reading of draft-07: it takes the file, and critic B saw it refuse the same 48 faults. It differs only on a text that ends in a line feed, by the `$` of Python.
- Qt 6.10.2, the one of the machine: QML took 180 HEX of 180 unchanged, and refused `oklch(…)`; critic B saw the same in C++. The doc of `internal/views` now says it.
- Go 1.27.5, golangci-lint 2.16.0 and the other pinned tools of the repository.

Not verified:

- The run in CI, and the verify of the whole repository.
- Qt 6.12.1 was read by the design, not run.
- Whether an editor opens the schema by its address in the file.
