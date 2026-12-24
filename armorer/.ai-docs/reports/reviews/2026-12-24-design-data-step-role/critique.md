<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of design-data-step-role, 2026-12-24: the briefs and the replies of the critics

A part of `.ai-docs/reports/reviews/2026-12-24-design-data-step-role.md`, which holds the verdicts. Here is, word for word, what each critic was given and what it returned. Only the paths of the machine are replaced: `<the worktree>`, `<the folder of A>`, `<the folder of B>` and `<the tools>`, two short programs that run a command with the pinned Go and browser. In a reply, "D" and the letters before a path are the ones the critic gave.

## Brief A

````text
You review a DESIGN before any code exists. Find what is wrong. Each finding with evidence anyone can rerun. Does it do what was asked, no less and no more?

THE WORK. The design: <the worktree>/armorer/.ai-docs/reports/designs/2026-12-24-data-step-role.md, with its folder source/ beside it (faults.py, faults.txt, step.diff), and what its commit changed in two docs: git -C <the worktree> show e5b3625d -- armorer/.ai-docs/decisions armorer/.ai-docs/topics

THE REQUEST, as the user gave it: design increment 1, "The colour of the step", of armorer/.ai-docs/reports/systems/2026-12-24-data-foundations-3.md, in the worktree data-language. The documents of the data and this design are delivered together. Work about to land on the default branch touches the same files: change-mark-role (commit 1838a50, the colour of the line that marks a change, in tokens/theme/, tokens/contrast.json, tokens/generated/): read it before choosing the name and the value of the colour of the step. The order of the roles adds tokens/constraints.json: the new colour must respect those constraints too. The user delegated the answers of this run to the session manager-sessioni-claude.

READ FIRST, whole: armorer/CLAUDE.md of that worktree, then .ai-docs/principles.md, .ai-docs/sources.md and .claude/skills/revisiona/checklist.md, taken from the folder "before" below, whose copy is newer. Then what the design rests on: ADRs 0033 to 0046 of the worktree (its numbers are not those of the default branch), .ai-docs/topics/design/data.md of the worktree, the three reports 2026-12-24-data-foundations*.md of .ai-docs/reports/systems/ and their source/.

TWO COPIES for you alone, where you may run and change anything:
- <the folder of A>/before: the default branch today (edc45ec0, the order of the roles is in it), joined with change-mark-role (1838a50) and one-ink-in-print (7719bdf). Three texts were in conflict and took one side: .ai-docs/code/tokens.md, .ai-docs/topics/design.md, .claude/skills/implementa/SKILL.md. Read the branches themselves for those: git -C <the folder of A>/before show m:<path>, mark:<path>, ink:<path>.
- <the folder of A>/after: the same with the designed step.diff applied.
Every unit test, the pinned browser included, runs in about a second: cd <the folder of A>/after/armorer && <the tools>/go.sh go test -count=1 ./...
The generated files are written again by: <the tools>/gen.sh <the folder of A>/after
Do not run mise trust. Do not run task there.

RULES, by words: no WebFetch, no long test, nothing written outside the two copies, no commit in the worktree, no other agent. A check of a claim runs in the copies.

YOUR HALF of the checklist: "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update", "Design system"; with the "Scale of gravity" and the principles. Walk each section over what the design will write. Another critic has the other half.
````

## Brief B

The same, with the folder of B, and this end in place of the last paragraph:

````text
YOUR HALF of the checklist: "Services", "Security", "Dependencies and cost", "Tests", "What is seen"; with the "Scale of gravity" and the principles. Walk each section over what the design will write; for "Tests", rerun the claims of the design and try faults of your own. Another critic has the other half.
````

## Reply A

- Given: the design `2026-12-24-data-step-role.md` with its `source/`, the doc changes of e5b3625d, the request, my half of the checklist, and the two copies. Not given: any verdict. The design itself quotes the session's approvals; I did not count them as evidence. I read ADR 0035, `data.md`, foundations round 3 in most part, and round 1 where it touches the step. The other ADRs of 0033 to 0046, and round 2, I only searched for the step, its runs and its levels. I did not rerun the 37 seeded faults; I read `faults.py` and `faults.txt` and ran my own trials.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.

Paths below: `W` = `<the worktree>/armorer/.ai-docs`, `F3` = `W/reports/systems/2026-12-24-data-foundations-3/source`, `D` = `W/reports/designs/2026-12-24-data-step-role.md`.

No finding is blocking. Two are important.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The published words of the role are false on a canvas.** The `$description` says, with no limit, "the line of a level that no run holds". On a slide, a cover or a composed sheet that line is `color.border.structure`. ADR 0035 and `data.md` both add "on a page"; the token drops it. ADR 0035 names a reader who has only the token: "a slide made outside the browser reads the number". That reader colours the level wrong, and the signed canvas check would refuse the piece. The design knows this (Non-goals, "The colour of a level on a canvas"), but leaves it to increment 5. So G4 ("Its words cover each mark") is met by words that cover too much, and Choice 2 marks them "True today: yes". From 1.0.0 the words are one-way, and `faults.txt` shows that other words in both themes pass every test. **Fix:** "..., and, on a page, the line of a level that no run holds", in both themes, in `source/step.diff` and in the text of "Plan". Check: the `jq` line of "Rollout", compared with ADR 0035. | important | `F3/canvas/system.css:36` (`.tie, .level { fill: var(--color-border-structure); }`); `F3/src/check-canvas.js:121`, "the ink of a level"; `F3/src/data.css:61-65` for the page; ADR 0035, "Decision", third bullet; `D:50`, `D:79`, `D:228` | verified | a signed canvas that draws a level in `color.data.step` |
| 2 | **Choice 4 rejects the least gap for a reason that the project's own files contradict.** It says a gap "would be a number that nobody measured", and ADR 0035 says "no one has looked at it". (a) The first round has a render of exactly this: `options-weight.png` sets the signed inks (14.5 apart) beside runs in the step's own ink (0 apart). The report concludes "the step melts into them". Only the threshold between the two is unseen. (b) The existing gaps have no better origin. The colour engine set each "just under the signed values" (8 under 8.7, 0.04 at 0.04), and `tokens.md` on the default branch states that as the rule. By that rule the gap here is 14 under 14.5. (c) ADR 0024, by the user, wants order checks that fail as authored constraints; the design adds a Go line instead. In practice, light can slide from 14.5 to 3.1 with every test green, which is the pre-mortem's own second reason. The limit is openly written, so the session may keep it. But the question was answered on a wrong premise, and the ADR would keep that premise for good. **Fix:** either add the `fainter` group with its signed row, or keep the order alone and correct the reason in `D` and in ADR 0035 to "seen at 14.5 and at 0, not between". Ask again with the render named. | important | `W/reports/systems/2026-12-24-data-foundations/options-weight.png`, first two columns, looked at; `...data-foundations.md:87`; `2026-12-21-colour-engine.md:207-214`; `git show "m:armorer/.ai-docs/code/tokens.md"`, "Each `least` sits at the smallest signed gap or just under it". My Python run of the change-mark program gives 14.50 at L 0.20, 13.93 at 0.22, 9.94 at 0.30, 3.12 at 0.38 | verified; numbers reproduced | a render showing the pair still reads apart at about Lc 3, or a record that the 8, 10 and 0.04 were chosen by looking |
| 3 | **ADR 0035 can land with a `PENDING` that nobody may close later.** Its Critique says `PENDING` for the two new lines. On the default branch only the status and `Details:` of an ADR may change. "Plan" point 8 says only "No ADR", and "Rollout" does not say to close it before the documents ship. **Fix:** one step before `/consegna` of the documents that replaces `PENDING` with this review, its strongest objection and how it ended. | minor | ADR 0035, "Critique", last bullet; `W/README.md:111`; `D:288`, `D:299` | verified | a step of `/consegna` that refuses a `PENDING`; I did not read that skill |
| 4 | **The "Confirmation" of ADR 0035 is out of date.** It lists "contrast, official schemas, fractions of the text". The new risk row relies on the order test, and the values rest on the signed table and the browser. None is named. Fix it in the same edit as 3. | minor | ADR 0035, "Confirmation" against "Risks", first row | verified | none needed |
| 5 | **The order that the test will hold is promised by no description that names the step.** The new pair goes into `TestRolesKeepTheOrderTheirDescriptionsSay`. The step's words say nothing of strength. Those of `color.data.series` say "quieter than the ink of the result", which the test has read until now as the ink of the text. The design turns down the independent designer's sentence as "a second promise", yet needs a new reading of the old one. A product cannot tell which ink is meant. **Fix:** say in `.ai-docs/code/tokens.md` that "the ink of the result" is both the text and the step, or let the order live in `constraints.json` with its own `why` (finding 2), which removes the question. | minor | `<the folder of A>/after/armorer/tokens/tokens_test.go`, the pair `{"data.step", "data.series.$root"}`; `tokens/theme/light.tokens.json`, `data.series.$root`; `D:100`, `D:325` | verified | a doc that defines "the ink of the result" as the step |
| 6 | **The planned line of `colour.md` repeats the phrase that Choice 2 rejects.** "In the ink of the text by a name of its own" becomes false the day either ink moves, and that is the stated reason to drop it from the token. No test reads that doc. **Fix:** "The step between two levels takes `color.data.step`, a name of its own, so it does not follow the ink of the words." | minor | `D:276` against `D:74` | verified | none needed |
| 7 | **"A level is the median or the mean of a group" leaves out the trend.** There the step goes from the median of the first values to that of the last values of one series: two ends, no groups. The definition is optional in the token, so it should not be narrower than the drawings. Fix it with finding 1, for example "the median or the mean of a set of runs". | minor | `W/topics/design/data.md`, "Direction", the trend; `F3/src/figure.mjs`, the `d-turn` step from `v.from` to `v.to` | verified | a doc that calls the ends of a trend groups |

- Runner-up: the strongest case is for the gap of Lc 14 in `constraints.json`. It is authored data with a `why`, as ADR 0024 asks. It follows the rule by which every existing gap was set, and names both roles and the size of the gap when it fails. It catches the likely fault, a grey moved a little, which the order alone lets through. It costs one group and one signed row for each theme. I added it to a copy: the signed values hold it, and only `TestGapsAreTheSignedOnes` fails, because its signed row is still missing. If it later blocks a wanted colour, that is by design "a question for the user", not a wall. The case against it is real but narrower than the design says: weight, place and direction also separate the two marks, and nobody has seen where between 0 and 14.5 they start to merge.

Right as it is:

- **Scope:** it does increment 1 and no more. The change adds 24 lines in seven files, and the corrections to the foundations' plan (sheet, tables, changelog) are real.
- **Name:** `color.data.step` follows the grammar; the signed name and values are kept. The same colours as `color.mark.change` are no conflict, since the two meanings differ and nothing asks two roles to differ.
- **`constraints.json`:** every existing gap still holds with the change. The design says honestly that this proves little here.
- **Tests:** `go test ./...` passes on the "after" copy, browser included.
- **Generated files:** running the generator again changes nothing. The sheet has exactly two lines of the step.
- **Values:** worked out again in Python, all six Lc match: 96.83, −96.04, −96.71, and 102.77, −94.68, −94.68.
- **Counts:** 39 rules, 95 rows, 31 colours written by Brand, and 5 of the 6 new values changing without the rounding, all as planned. 95 rows by 12 views is 1140.
- **Figures of Choice 4:** 0.02 of lightness breaks a gap of 14, and a step at 0.30 breaks a gap of 10. Both confirmed.
- **Complete in each theme and in Brand:** the alias of a primitive is the pattern of the other roles, and Brand needs no value of its own.
- **Grounds:** page and raised are the right two. Pressed has no use today, and the runs are not measured there either.
- **`series.1` to `.4`:** no order against the step is tested, and a dark step equal to `series.1` passes every test. I do not count it as a fault: the foundations draw every run in `series.$root` and say the numbered ones "are not read here".
- **One-way door:** migration plan, backup, test and approval are all there, and the missing `$deprecated` is stated. Nothing is published before 1.0.0.
- **Rollback:** `step.diff` applies in reverse on the "after" copy (checked with `git apply -R --check`). No data, state, start or storage is touched.
- **Split:** documents first, then the colour, is right. Each part is reverted alone.
- **Old sheet with a new page:** the reasoning about the dropped `border` agrees with `data.css:134`. I did not rerun it in the browser.

## Reply B

- First line: I was given the design e5b3625d with its `source/`, the changes to ADR 0035 and `data.md`, the bar, the foundations and two scratch copies. I judged only the second half: Services, Security, Dependencies and cost, Tests, What is seen, plus the principles. No verdict of the author was in the brief. I read ADR 0035 whole; the other ADRs from 0033 to 0046 I met only through `data.md` and the third foundations report. I skimmed rounds 1 and 2 by search. I did not open Figma.
- Tools: Read, Bash, WebSearch, SubagentHandback. I used only Bash and SubagentHandback.

Paths below: W = `<the worktree>/armorer`, D = `W/.ai-docs/reports/designs/2026-12-24-data-step-role.md`, F3 = `W/.ai-docs/reports/systems/2026-12-24-data-foundations-3/source`, A = `<the folder of B>/after/armorer`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The published words are false on a canvas.** The `$description` gives the role "the line of a level that no run holds" with no medium. The signed canvases draw every level in `color.border.structure`, and their check refuses any other ink. The same commit has it right elsewhere: ADR 0035 says "and **on a page** the line of a level that no run holds", and `data.md` says "on a page in the colour of the step, on a canvas in structure". The token drops that limit, and a product reads only the token. Someone composing a slide with an even number of runs would follow it and break a signed drawing. The design knows the split (its Non-goals) but still marks the words "True today: yes" in Choice 2 and says G4 is met. The words become one-way at 1.0.0. No test sees this: "other words in both themes" passes everything. Fix: "…and, on a page, the line of a level that no run holds." Put it in Choice 2, Plan point 1 and `step.diff`, in both themes. | important | `F3/canvas/system.css`: `.tie, .level { fill: var(--color-border-structure); }`. `F3/src/check-canvas.js:22` and `:121-122` ("the ink of a level"). `F3/src/data.css:65` for the page. The third report counts 2, 2 and 4 canvas values "Between two runs, for an even number", so the case is real. Compare D, Plan 1, with the ADR 0035 line in `git show e5b3625d`. | verified | A signed canvas that draws a level in the colour of the step, or a doc that products read which limits these words to a page |
| 2 | **The contrast of "the step on a run" is measured the wrong way round, and one conclusion is false.** Choice 3 says it "would fail: Lc −11.1 in light, 41.9 in dark". Those are the values of a run on the step. The step on a run is **12.4** in light and **−46.1** in dark and Brand. So it fails in light only; in dark it passes 45. The signs also contradict the design's own Terms ("above 0 for dark on light"): in dark the step is the lighter one. The choice survives, because light fails, but a rejected option is dismissed on wrong numbers. | minor | In a copy of A, add `color.data.series.$root` to `on` of the step's rule and run `go test ./tokens/...`. `TestPairsHold` fails only in the four light views (Evidence and Product, wide and sheet), `Lc:12.42989`. `TestPairsAreTheSignedOnes` prints `Lc:-46.1` elsewhere. My own APCA in Python gives 12.43 and −46.10, and −11.06 and 41.93 with the two swapped. | reproduced | A run of `internal/contrast` with token = step and ground = series that gives −11.1 and 41.9 |
| 3 | **What an older sheet does is described for borders only; a canvas behaves differently.** "Rollout" says a page with an older sheet "draws no step at all", and "Plan" warns only of `border-color`. The signed canvas draws the step with `fill`. An unknown property there gives the initial fill, **black**: close to the ink on a light canvas, so it looks right, and nearly invisible on dark or Void Black. The advice goes to increments "4 and 5", and 5 is the canvas. Fix: add the `fill` case to both sentences. | minor | `F3/canvas/system.css`: `.step { fill: var(--color-data-step); }`. In the pinned browser, with no such property: `border-top` shorthand → `0px none`; lone `border-color` → `3px solid rgb(0, 0, 0)` (the ink); `rect` with that `fill` → `rgb(0, 0, 0)`. | reproduced | The same page showing no fill, or the canvas no longer using `fill` |
| 4 | **Two rows of Choice 1 rest on a pattern claim that is false on the joined copy.** "An alias of `color.text.primary`… no role does it": `7719bdf`, which lands first, makes four roles do exactly that on a sheet. The runner-up therefore has a precedent, and the table hides it. The choice still wins on its other reason: ADR 0035 parts the two uses. Fix: "only the four states on a sheet, where following the ink is the point". | minor | `A/tokens/medium/sheet.tokens.json`: `error`, `info`, `success` and `warning` each have `"$value": "{color.text.primary}"`. | verified | `7719bdf` landing without that file |
| 5 | **The new order test holds an order that no description states.** The line goes into `TestRolesKeepTheOrderTheirDescriptionsSay`. The step's words say nothing of its strength. The design rejects the independent designer's sentence because "the words of the series already promise that order". Those words are "quieter than the ink of the **result**", and the existing test reads that as the ink of the text. The step is parted from that ink on purpose, so once the two inks differ nothing written backs the test, and a product never learns the rule. Fix: say in "Plan" that the order comes from ADR 0035, not from the words, or add the sentence. | minor | `A/tokens/theme/light.tokens.json`, `data.series.$root` and `data.step`; `A/tokens/tokens_test.go`, the pairs `{"text.primary", "data.series.$root"}` and `{"data.step", "data.series.$root"}`. | verified | A description that names the step as stronger than its runs |

- Runner-up: the strongest case is for the least gap in `constraints.json` (Choice 4).
  - The file exists for this, and its other gaps sit at or just under a signed distance that nobody rendered as a threshold either. "A number that nobody measured" therefore does not tell this gap from those.
  - The design shows its own cost: `neutral.38`, Lc 3.1 over a run and signed in every table, passes every test.
  - It does not overturn the choice. ADR 0035 records the answer as given on the user's delegation, the limit is written in the ADR and planned for `tokens.md`, and changing the colour still needs a signed row to change.

- Right as it is:
  - Trials: I reran `faults.py` on a copy of A in 44 s. The output is byte-identical to `faults.txt`: 37 faults, 32 caught, 5 passing, and the control clean.
  - Faults of my own, each caught: a sheet value that overrides the step (4 tests), the name moved from "Added" to "Changed" (2 tests), and pressed or a run added to the rule.
  - Reverting the data is caught: the signed tables, the browser and the changelog test all fail when the role is missing.
  - Expected values: my separate Python APCA gives 96.83, −96.04, −96.71 on the page and 102.77, −94.68, −94.68 on raised. The runs (82.33, −49.14, −49.81), pressed (91.0, −96.4) and `neutral.38` (85.4) also match.
  - "Five of the six change without the rounding": confirmed. Only 96.8, light on the page, stays.
  - `step.diff` applies to the "before" copy with `git apply --unidiff-zero --check`. It is seven files and 24 added lines, as stated.
  - All unit tests pass on A, `fonts` and the browser included, in 1.5 s.
  - Counts: 38→39 rules, 93→95 rows, 1116→1140 measures, 31→32 roles in three places, 30→31 for Brand and 273→279 all follow from the three branches.
  - The new colour breaks no constraint: `TestGapsHold` and `TestGapsAreTheSignedOnes` pass, and saying that this proves little is honest.
  - The value beside `color.mark.change`: same colours, different meanings, and both keep their own signed row.
  - What is seen: nothing on a page changes, so no render is due. The browser test reads the role in every combination, on paper too, and the page draws the step as a border, which needs no ground in print.
  - Services, security, dependencies: none added. No port, secret, input or package.
  - Scope: it does increment 1 and no more. The extra files are needed by tests that exist or by docs that would become false.
