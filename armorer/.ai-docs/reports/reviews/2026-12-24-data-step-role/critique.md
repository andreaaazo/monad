<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the data step role, 2026-12-24: the critics

A part of `.ai-docs/reports/reviews/2026-12-24-data-step-role.md`. It holds, word for word, the brief and the reply of each critic, but for the paths of the machine: `<worktree>` is the worktree of the work, `<scratch>` the folder of the trials, `<pinned>` the program that runs a command with the pinned Go and browser. The verdicts are in the report.

## Brief A

Find what is wrong with this change of Armorer. Each finding with evidence anyone can rerun. You are critic A of two: number your findings A1, A2 and so on.

#### The work

Worktree `<worktree>`, module in `armorer/`, branch `worktree-data-step-role`, one commit, `7fdce713`, on the default branch at `9d786ccc`: `git diff 9d786ccc..HEAD`. The same diff without the reports is in `<scratch>/change.diff` (745 lines): read it whole, and read each changed file of the data and of the docs whole where the diff is not enough (`tokens/theme/light.tokens.json` and `dark.tokens.json`, `tokens/constraints.json`, `tokens/contrast.json`, `tokens/armorer.resolver.json`, `tokens/generated/armorer.css`, `CHANGELOG.md`, `.ai-docs/code/tokens.md`, `.ai-docs/code/tokens/tests.md`).

What was asked: `<scratch>/asked.md`, the parts of the design and of its corrected plan, word for word, and ADR `.ai-docs/decisions/0105-*` (decided by the user). In short: a colour role for the data, `color.data.step`, with its words, its rule of contrast, its least gap from another role, its line in the changelog and its docs. One thing was decided after that plan, on the user's delegation: the words of the role say "on a web page" where the plan says "on a page". A section of `.ai-docs/code/tokens.md` also moved to `.ai-docs/code/tokens/tests.md`, because the first file was at its limit of lines.

The diff also holds the report of the author, `.ai-docs/reports/reviews/2026-12-24-implementation-data-step-role.md` with its folder. It has the author's own verdicts and trials: do not open it, nor its folder, nor the commit's text of them. Your scratch copy does not have them.

#### The bar

Read whole, first: `armorer/CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/sources.md`, "Design characteristics" of `README.md`. Then `.claude/skills/revisiona/checklist.md`: your half is "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update", "Design system", by the "Scale of gravity" there. Then the ADRs in force that the change touches (0009, 0011, 0018, 0023, 0024, 0053, 0064, 0105, 0106, 0108) and the docs of its paths: `.ai-docs/code/tokens.md`, `.ai-docs/code/tokens/tests.md`, `.ai-docs/code/internal/css.md`, `.ai-docs/code/internal/contrast.md`, `.ai-docs/topics/colour.md`, `.ai-docs/topics/design/data.md`. The signed drawings of the data are in `.ai-docs/reports/systems/2026-12-24-data-foundations-3/`, with their sources in `source/`.

Hold the fidelity of the docs too: read the doc of each path first, write down what it says the change does, then find where the code or the data does otherwise. Count each number again. Compare the section that moved with the text it had at `9d786ccc`.

Walk your half of the checklist section by section. Ask, among others, what someone who has the token alone would draw with it, in each medium and in each theme and context; what each sentence written for a user of the system makes them do; what happens to this role when another value beside it moves; and whether the change does what was asked, no less and no more.

#### How

- Read only. Nothing written in the worktree: no edit, no `git` command that changes anything. Your scratch copy is yours to change: `<scratch>/a/armorer` (write anything else beside it, in `.../review/a/`). Do not touch `.../review/b` or `.../review/me`.
- Tests in the copy, a few seconds: `<pinned> go -C <scratch>/a/armorer test -count=1 ./cmd/... ./internal/... ./tokens` (the package `fonts` needs the whole repository, so leave it out). `pinned` runs a command with the pinned Go and browser. The generated files: `pinned go -C <copy> run ./cmd/generate tokens generated/neutral.tokens.json`, then the same with `generated/armorer.css`; each prints to standard output.
- No `WebFetch`. No long test: nothing beyond a minute. Never open the code, tests or data of `apca-w3` or `SAPC-APCA`, copies on the machine included. Never read `../assets/` of the repository. No Figma.
- A decision of the user in an ADR is not a defect: name the better practice if there is one, and do not count it.
- Say which findings you reproduced, with the command or the edit you made, so that it can be run again word for word.

Return in the shape your own instructions give, the most serious first.

## Reply A

- Given: commit `7fdce713` on `9d786ccc`, `change.diff`, `asked.md`, the bar, my half of the checklist, and the scratch copy `review/a/armorer`. Not given: the author's report, its folder or verdict; I did not open them. In a `git diff --stat` and a `git grep` over `.ai-docs` I saw file names only.
- How far I read: ADRs 0018, 0023, 0024 and 0053 with long lines cut at 900 characters. `internal/css.md` and `internal/contrast.md` only through the diff. `2026-12-24-data-foundations-3.md` in part, and of its images `slide-too-little.png` and `readme-light.png`.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.

Paths are under `<worktree>/armorer/`. `F3` is `.ai-docs/reports/systems/2026-12-24-data-foundations-3`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| A1 | **The words of the role allow a mark that the user forbade on a canvas.** The description limits only the third mark to "on a web page". The second, "the short one that stops at what the rule asks", has no limit. With one mark limited, the reader takes the other two as valid everywhere. Someone who has the token alone draws a short step on a slide, a cover or a composed sheet. ADR 0106 says "On a canvas the short step is not drawn". The checklist asks that a description be "true in every medium that draws with it, or names those where it holds". The same words stand in ADR 0105, line 42, and in the corrected plan. Those came from the delegated session, while ADR 0106 is the user's. No test reads the meaning, and from 1.0.0 the words are a one-way door. Fix, in both themes and in ADR 0105: "The step from one level to another where the difference holds, and, on a web page, the short one that stops at what the rule asks and the line of a level that no run holds. A level is the median or the mean of the runs it stands for." | important | `tokens/theme/light.tokens.json` and `dark.tokens.json`, `color.data.step.$description`. `grep -n 'canvas the short step' .ai-docs/decisions/0106-*.md`. `F3/slide-too-little.png`: a miss by size on a slide has no short step, only thin lines of structure. `F3/source/canvas/shape.py`, `tie()`: a `step` rectangle is written only `if holds`. | verified | a signed canvas with a short step in this colour, or a later decision of the user that allows it there |
| A2 | **The reason in `constraints.json` is false for two of the three marks.** "The step is the result." By the role's own words the token also draws the short step, where the result does not hold, and the line of a level, which says nothing of the verdict. ADR 0106 names that very misreading as a risk: "The short step is taken for a result". `color.mark.node` already says it is "the result". The `why` is what the user reads when the gap fails, so it should state the protection. Fix: "The step is told from the runs it joins. In light it was seen apart from them at 14.5, and melting into them at 0; nobody has looked in between." The plan has the present words, so this is a fault of the plan carried into the data. | minor | `tokens/constraints.json`, second group of `fainter`; ADR 0106, "Risks"; the descriptions of `color.data.step` and `color.mark.node` | verified | a definition in the docs by which a short step is a result |
| A3 | **`colour.md` sends the reader to a file that does not hold the six measures.** It says the 6 pairs of the step are "in `.ai-docs/reports/systems/2026-12-24-data-foundations-3.md`". That report has none of the values: it says no pair changed and points to `source/contrast/contrast.txt`, which has all six. The motion report, named in the same sentence, does have its values in its text. Fix: name `F3/source/contrast/contrast.txt`. | minor | `grep -n '96\.8\|102\.8\|94\.7\|96\.7' .ai-docs/reports/systems/2026-12-24-data-foundations-3.md` gives nothing. `grep step F3/source/contrast/contrast.txt` gives 96.8, 102.8, −96.0, −94.7, −96.7, −94.7. | reproduced | one of those values in the `.md` |
| A4 | **The accepted limit of the colour is not where a product reads.** Against a run, the step has only Lc −11.1 in light. The foundations accepted this because the two are told apart "by weight, place and direction, never by contrast". That is written only in `.ai-docs/`. The description, `CHANGELOG.md` and `README.md` say nothing, so a product may draw a step as thick as a run, or over its runs, and meet the case accepted only on those conditions. The gap of 14 does not help: it is measured against the page. It can wait for the increment of the comparison, which brings the first rule of drawing, if it is written as an open point. | minor | `grep 'run against step' F3/source/contrast/contrast.txt`; `.ai-docs/reports/systems/2026-12-24-data-foundations.md:89`; `grep -n 'series\|data-step' README.md` finds no role of the data | verified; the misuse is inferred | a line on it in a doc that a product reads |

- **Runner-up:** an alias of `color.text.primary`. The pixels are the same today in every view. One ink would never drift from the words beside it, there would be one published name fewer, and no gap to keep if the ink moves. It loses on ADR 0105: a mark would follow a decision made for words. That is the user's choice, so it is not counted.

**Right as it is**
- **Tests:** `pinned go -C <copy> test -count=1 ./cmd/... ./internal/... ./tokens` is all ok.
- **Generated files:** both are byte for byte what `cmd/generate` prints, compared with `cmp`. The sheet gains two lines, one in the theme and one in Brand.
- **Name, value and themes:** the grammar of ADR 0009, the signed `neutral.20` and `neutral.95`, both themes complete, and Brand through dark. No new primitive.
- **The section that moved:** I ran `diff` on it against `9d786ccc`. Only 93 to 95, 1092 to 1116, 91 to 93, eight to nine (twice), 31 to 32 (three times) and one added sentence on the seeded faults changed. Nothing was lost.
- **Links to it:** those outside the reports that spoke of the tests now name `tests.md`. `tokens.md` was at 299 lines and is at 125; the new part is at 188.
- **Counts:** 39 rules (`jq '.rules|length'`), 9 seeded faults and 9 signed gaps (counted), 1116 = 93 × 12, and 31 colours in Brand (63 `--color-` lines in the sheet less the 32 roles).
- **"215 of the 279":** I measured it again with a throwaway test in the copy that skips the rounding to bytes: 279 rows, 215 changed, 5 of the 6 of the step. The test is removed.
- **The gap on the raised surface:** not a hole. From the signed rows, 102.8 − 88.3 = 14.5 in light and 94.7 − 47.8 = 46.9 in dark, as on the page.
- **When a value beside it moves:** a lighter step in light, or a stronger run, meets the gap of 14; the seeded fault at 0.22 proves the first. If the ink of the text moves, the step stays, as decided.
- **`color.data.series.1` has no gap from the step,** though it equals `series.$root` in light. The signed drawings of the data draw every run in `series.$root`, so no guard is owed today.
- **"On a web page" instead of "on a page":** it does take away the reading of a composed A4 page, which draws its levels in `color.border.structure`.
- **The new words on the changelog,** "or in the list of another category", are true: I moved `color.data.step` to the "states" list in the copy and every test of `./tokens` passed.
- **Beyond the plan:** that changelog line, and the helper `recolor` in `contrast_test.go`. Both are small, and go back with the same revert. I count neither.
- **Doors and update:** a two-way door until 1.0.0. It is additive, no data is kept, nothing is deployed, and one commit reverts it. The changelog names the role under "Added".
- **Start and storage; kept data; services:** nothing of the change touches them.

I put the scratch copy back; `diff -r` of `tokens/` with the worktree is empty.

## Brief B

Find what is wrong with this change of Armorer. Each finding with evidence anyone can rerun. You are critic B of two: number your findings B1, B2 and so on.

#### The work

Worktree `<worktree>`, module in `armorer/`, branch `worktree-data-step-role`, one commit, `7fdce713`, on the default branch at `9d786ccc`: `git diff 9d786ccc..HEAD`. The same diff without the reports is in `<scratch>/change.diff` (745 lines): read it whole, and read each changed test file whole where the diff is not enough (`tokens/tokens_test.go`, `tokens/contrast_test.go`, `tokens/constraints_test.go`), with what they test (`tokens/theme/`, `tokens/contrast.json`, `tokens/constraints.json`, `tokens/generated/armorer.css`, `CHANGELOG.md`, `internal/contrast/`) and the tests beside them (`tokens/browser_test.go`, `tokens/sheet_test.go`, `cmd/generate/main_test.go`).

What was asked: `<scratch>/asked.md`, the parts of the design and of its corrected plan, word for word, and ADR `.ai-docs/decisions/0105-*` (decided by the user). In short: a colour role for the data, `color.data.step`, with its words, its rule of contrast, its least gap from another role, its line in the changelog and its docs. One thing was decided after that plan, on the user's delegation: the words of the role say "on a web page" where the plan says "on a page". A section of `.ai-docs/code/tokens.md` also moved to `.ai-docs/code/tokens/tests.md`, because the first file was at its limit of lines.

The diff also holds the report of the author, `.ai-docs/reports/reviews/2026-12-24-implementation-data-step-role.md` with its folder. It has the author's own verdicts and trials: do not open it, nor its folder, nor the commit's text of them. Your scratch copy does not have them.

#### The bar

Read whole, first: `armorer/CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/sources.md`, "Design characteristics" of `README.md`. Then `.claude/skills/revisiona/checklist.md`: your half is "Services", "Security", "Dependencies and cost", "Tests", "What is seen", by the "Scale of gravity" there. Then the ADRs in force that the change touches (0018, 0024, 0034, 0053, 0064, 0105, 0106, 0108) and the docs of its paths: `.ai-docs/code/tokens.md`, `.ai-docs/code/tokens/tests.md`, `.ai-docs/code/internal/contrast.md`, `.ai-docs/code/internal/css.md`.

Hold the fidelity of the docs too: read the doc of each path first, write down what it says each test proves, then find where the test does not prove it. Count each number again.

Walk your half of the checklist section by section. Ask, among others, which test fails when each part of the change is reverted or slightly bent, by faults of your own choice in your copy; where an expected value comes from; what each new or changed line of the tests would let pass; which combination of theme, context and medium nothing resolves or renders; and whether the values signed in the tables are right by a calculation that is not the one of this repository's Go (the published formula is pinned in `.ai-docs/sources.md`).

#### How

- Read only. Nothing written in the worktree: no edit, no `git` command that changes anything. Your scratch copy is yours to change: `<scratch>/b/armorer` (write anything else beside it, in `.../review/b/`). Do not touch `.../review/a` or `.../review/me`.
- Tests in the copy, a few seconds: `<pinned> go -C <scratch>/b/armorer test -count=1 ./cmd/... ./internal/... ./tokens` (the package `fonts` needs the whole repository, so leave it out). `pinned` runs a command with the pinned Go and browser. The generated files: `pinned go -C <copy> run ./cmd/generate tokens generated/neutral.tokens.json`, then the same with `generated/armorer.css`; each prints to standard output, and a fault in the data needs both written again.
- No `WebFetch`. No long test: nothing beyond a minute. Never open the code, tests or data of `apca-w3` or `SAPC-APCA`, copies on the machine included. Never read `../assets/` of the repository. No Figma.
- A decision of the user in an ADR is not a defect: name the better practice if there is one, and do not count it.
- Say which findings you reproduced, with the command or the edit you made, so that it can be run again word for word.

Return in the shape your own instructions give, the most serious first.

## Reply B

- Given: commit `7fdce713` against `9d786ccc`, the diff without reports, `asked.md`, the bar, and a scratch copy. I did not open the author's report, its folder, or the commit's text of them. I was not given the lead's view, and I had no Figma. I did open two earlier reports: the data foundations and the design review `2026-12-24-design-data-step-role`.
- Tools: Read, Bash, WebSearch, SubagentHandback. WebSearch was not used.
- Summary: nothing blocking and nothing important found. There are four minor findings. B3 and B4 are limits that existed before this change.

All paths are under `<worktree>/armorer/`. Trials ran in `<scratch>/b/`: `trial.sh NAME EDIT` makes a fresh copy, applies the edit, writes both generated files again and runs the tests.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| B1 | **The `why` of the new gap is a history of the trial, not what the order is for.** The schema asks for "What the order is for, in a sentence". The text is two sentences, and the second is research provenance: "In light it was seen apart from its runs at 14.5, and melting into them at 0; nobody has looked in between." It copies the derived 14.5 into prose. That goes stale, with every test green, when a run or the page moves and the signed gap row is updated. It also says nothing of dark, where the same 14 applies and the signed gap is 46.9. The other three `why` in the file each give a purpose in one sentence. ADR 0105 already holds the history. Possible fix: "The step is the result, and never melts into the runs it joins." The words were decided by the session on the user's delegation, so changing them is a question for that session. | minor | `tokens/constraints.json`, second group of `fainter`; `tokens/constraints.schema.json:79`. Edit: replace `The step is the result. In light` with `Nothing. In light`; all tests pass. | verified; the pass reproduced | A line of the schema or docs that lets `why` hold provenance or measures |
| B2 | **The new helper `recolor` fixes one panic and leaves its twin in the same file.** It is a change to the tests that the plan does not name. `tests.md` now explains that a panic "stops the program, and hides the tests that had not ended". `inkOn` still indexes with an unchecked `slices.IndexFunc`. A signed state row on a ground with no ink row therefore panics with `index out of range [-1]` and stops the package. The doc sentence is true, since it speaks only of seeded faults, but the hazard it describes is still there. Reverting `recolor` leaves every test green, as expected of a guard in a helper. Possible fix: give `inkOn` the same guard, or leave both for a change of their own. | minor | `tokens/contrast_test.go`, `recolor` and `inkOn`. (a) Add `{"state.info", "surface.highlight", shape, 0, 0, 45, 1, 1, 1},` before the first `data.step` row of `signedPairs`: panic. (b) Put the old two lines back and misspell the role of the seed: panic. (c) Same misspelling with `recolor`: one clean failure. | reproduced | `inkOn` failing by name on edit (a) |
| B3 | **Under forced colours the step can vanish when drawn by `fill` or as a ground, and no doc a product reads says so.** The signed canvas draws it as SVG `fill`. The pinned browser does not force that property, so a chosen dark or a Brand page under a light forced palette gives a near-white step on white. Drawn as a `background-color` it becomes the ground, white on white. Drawn as a border, as on the signed web page, it is safe. In "In forced colours", `README.md` covers a highlight, a bar, a node and a disabled control, but no line and no `fill`. This holds for any role drawn that way, so this change did not cause it. No page draws the step yet. Possible fix: an open point in `data.md` beside the one on an older style sheet, for the increment of the canvases. | minor | `.ai-docs/reports/systems/2026-12-24-data-foundations-3/source/canvas/system.css:34`, `.step { fill: … }`; `README.md`, "In forced colours". Pages `page/f.html`, `g.html`, `h.html`, run with `--blink-settings=preferredColorScheme=1,inForcedColors=true --dump-dom`. With `data-theme=dark` and with `data-context=brand`: page `rgb(255, 255, 255)`, ground `rgb(255, 255, 255)`, border `rgb(0, 0, 0)`, fill `oklch(0.95 0.0055 312.81)`. | reproduced by computed values, with the browser's emulated palette; not on a real system | Canvases that are only ever exported as images, or a rule already planned for them |
| B4 | **No test reads whether the words of the role are true.** With "The line between any two runs" in place of the first clause, in both themes, every test passes. The words are the part that becomes a one-way door at 1.0.0. `tests.md` declares this ("the meaning of a role changed in both themes"), so it is a known limit and needs no fix. I read the words against `data.md`, ADRs 0064, 0105, 0106 and 0108, and the signed `data.css` and `system.css`, and found them true on each medium. | minor, declared | The edit above in `tokens/theme/light.tokens.json` and `dark.tokens.json`: all tests pass. | reproduced | A test that fails on that edit |

- Runner-up: `color.text.primary` for the step, with no new role.
  - Its case: the values are identical in all twelve views. No component draws the step yet, so the new name has no present use (principle 10). `mark.change` and `focus.ring` already hold the same colour. The role costs a published name, two signed rows, a gap and a seed.
  - It loses on the user's decision in ADR 0105: a mark must not follow a decision made for words. I do not count it.

Right as it is, each tried and not broken:

- **Signed values.** I wrote a second calculation in Python from the pinned LaTeX document, with my own OKLCH conversion (`x/calc.py`). All 279 signed values match at one decimal. The step gives 96.8, −96.0 and −96.7 on the page, and 102.8, −94.7 and −94.7 on the raised surface.
- **Gap.** The same script gives 14.497 in light, and 46.901 in dark and in Brand, so 14.5 and 46.9 are right.
- **The seed is just past the edge.** Lightness 0.215 gives 14.09 and holds; 0.22 gives 13.93 and is refused. Its chroma and hue follow the neutral rule. With the seed at 0.21, `TestSeededFaultsAreRefused` fails, as it should.
- **Counts.** 95 rows, 1116 measures (93 × 12), 32 roles, 31 in Brand, 9 gaps, 9 seeds and 279 pairs. "215 of the 279" is reproduced, with 5 of the 6 new values changing without the rounding.
- **Each part of the change has a test that fails without it:**
  - the gap removed, set to 13.9, or reversed: `TestGapsAreTheSignedOnes`;
  - the contrast rule removed: `TestEveryRoleHasPair` and `TestPairsAreTheSignedOnes`;
  - its raised ground dropped: `TestPairsAreTheSignedOnes`;
  - the changelog name removed: `TestChangelogNamesTheRoles`;
  - the step's lines, or the Brand line alone, removed from the sheet: the browser, sheet and generated-file tests;
  - the words different in one theme: `TestRolesMeanTheSameInBothThemes`.
- **Same colour, different source.** An alias of `color.text.primary` is refused by `TestTokensAreTheSignedOnes`, though the browser cannot tell the two apart.
- **Combinations.** The browser test reads the new property in all 123 combinations on screen and 117 on paper, in each system setting, and in the 117 on paper under forced colours. The two dark `sheet` views that no page prints are declared in `tokens.md`.
- **Changelog limit.** With the name moved to the "marks" list, all tests pass, exactly as the new sentence of `tokens.md` says.
- **The moved section.** A diff of the old "The tests" against `tests.md` shows only the new counts and the sentence on a missing token. Every live doc that pointed at the tests now points at the new file. The old file had 299 lines against a limit of 300.
- **`colour.md`, "the 6 of the step".** The values are in `source/contrast/contrast.txt` of the report it names, and that report points to the file.
- **Dropping the order line from `tokens_test.go`.** This is right: the gap in `constraints.json` holds both the order and the distance.
- **Services, security, dependencies.** No service, port, secret, input, privilege or dependency is added. The sheet grows by two lines.
- **Renders.** Nothing drawn today changes, so none is owed.
- **Lint.** The pinned `golangci-lint` 2.16.0 with the repository's config reports 0 issues on `./tokens`. `CLAUDE.md` and `AGENTS.md` are identical.

Not checked: the package `fonts`, the full `task check`, a real forced-colours system, and real paper.
