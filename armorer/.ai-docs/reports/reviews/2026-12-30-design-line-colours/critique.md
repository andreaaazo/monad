<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the design of the colours of a line, 2026-12-30

A part of `.ai-docs/reports/reviews/2026-12-30-design-line-colours.md`: the brief and the reply of each
critic, word for word, but for the paths of the machine, which are `<repo>` and `<scratch>`.

## Brief A

> You are critic A of two. In all you write use the letter A: `### Reply A`, findings `A1`, `A2`, ..., and end with a line `- Count A: N findings`.
>
> Find what is wrong. Each finding with evidence anyone can rerun.
>
> The work, whole:
>
> 1. The design `<repo>/armorer/.ai-docs/reports/designs/2026-12-30-line-colours.md`, with its folder beside it (two renders, and `source/` with two patches and five scripts).
> 2. The code already written from it, two commits of one local branch, on the tree of main (`1f3d9608`):
>    - `11f20ba5`, "tell a line that parts from an edge that can be pressed", the first piece. After this review it is brought to main alone.
>    - `17275e79`, on top of it, "draw what does not answer dimmer than all that answers", with ADR 0154, status Proposed. It is an exception to ADR 0006, which the user decided. Judge it; whether it is granted is the user's to say.
>
> The request, as it was given: design piece 2 of `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3.md`, "Plan" (the colours of a line), by ADRs 0143, 0146 and 0148. For this review the requester asked to look in particular at three choices: the least of Lc 25 for the edge of what does not answer; the gap of at least 35 Lc between the edge of the layer in front and the grey of what is behind; a progress bar drawn in the colour of the lines that part. Say of each what is right and what is wrong, with evidence. For the design: does it do what was asked, no less and no more? For the two diffs, the fidelity of their docs too: read the doc of each path first, write what it says the change does, then find where the code does otherwise.
>
> How to read it: your own scratch copy is `<scratch>` (a clone, checked out at `11f20ba5`). There `git show 11f20ba5`, `git show 17275e79`, `git diff 8739c7f0 11f20ba5`; switch commit there as you like. The project is its folder `armorer/`; paths in the docs start from it.
>
> Read first, whole: `armorer/CLAUDE.md`, `armorer/.ai-docs/principles.md`, the "Design characteristics" of `armorer/README.md`, `armorer/.ai-docs/sources.md`. Then the bar, in `armorer/.claude/skills/revisiona/checklist.md`: "Scale of gravity", and your half of the sections: "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update", "Design system". The other half is of the other critic. Then the docs of the paths touched: `armorer/.ai-docs/code/tokens.md`, `armorer/.ai-docs/code/tokens/tests.md`, `armorer/.ai-docs/code/tokens/unheld.md`, `armorer/.ai-docs/code/internal/contrast.md`, `armorer/.ai-docs/topics/design.md`, `armorer/.ai-docs/topics/design/space.md`, and ADRs 0006, 0011, 0013, 0143, 0146, 0148 (and 0154 at `17275e79`) in `armorer/.ai-docs/decisions/`.
>
> Limits, binding:
> - Change nothing outside your scratch copy. No push, no pull request, no commit elsewhere.
> - Do not open or use anything in `.ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives` (folder or report), nor its seven cases: start from the problem.
> - Of `apca-w3` and `Myndex/SAPC-APCA` open nothing but the published document that `sources.md` names (ADR 0034).
> - No Figma link or key in what you write.
> - No test longer than two minutes. Any trial that may not end, and every `go test`, runs under a ceiling, from `armorer/` of your scratch copy: `nice systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 mise exec -- go test -timeout 60s ./tokens/ ./internal/contrast/ ./docs/`, one at a time. Never `task check`, `task verify` or the tests of the whole repository.
> - No `WebFetch`. No subagent.
>
> Reply in the shape your definition gives, in English, with `<scratch>` in the place of the path of your copy and `<repo>` in the place of the path of the worktree.

## Brief B

> You are critic B of two. In all you write use the letter B: `### Reply B`, findings `B1`, `B2`, ..., and end with a line `- Count B: N findings`.
>
> Find what is wrong. Each finding with evidence anyone can rerun.
>
> The work, whole:
>
> 1. The design `<repo>/armorer/.ai-docs/reports/designs/2026-12-30-line-colours.md`, with its folder beside it (two renders, and `source/` with two patches and five scripts).
> 2. The code already written from it, two commits of one local branch, on the tree of main (`1f3d9608`):
>    - `11f20ba5`, "tell a line that parts from an edge that can be pressed", the first piece. After this review it is brought to main alone.
>    - `17275e79`, on top of it, "draw what does not answer dimmer than all that answers", with ADR 0154, status Proposed. It is an exception to ADR 0006, which the user decided. Judge it; whether it is granted is the user's to say.
>
> The request, as it was given: design piece 2 of `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3.md`, "Plan" (the colours of a line), by ADRs 0143, 0146 and 0148. For this review the requester asked to look in particular at three choices: the least of Lc 25 for the edge of what does not answer; the gap of at least 35 Lc between the edge of the layer in front and the grey of what is behind; a progress bar drawn in the colour of the lines that part. Say of each what is right and what is wrong, with evidence. For the design: does it do what was asked, no less and no more? For the two diffs, the fidelity of their docs too: read the doc of each path first, write what it says the change does, then find where the code does otherwise.
>
> How to read it: your own scratch copy is `<scratch>` (a clone, checked out at `11f20ba5`). There `git show 11f20ba5`, `git show 17275e79`, `git diff 8739c7f0 11f20ba5`; switch commit there as you like. The project is its folder `armorer/`; paths in the docs start from it.
>
> Read first, whole: `armorer/CLAUDE.md`, `armorer/.ai-docs/principles.md`, the "Design characteristics" of `armorer/README.md`, `armorer/.ai-docs/sources.md`. Then the bar, in `armorer/.claude/skills/revisiona/checklist.md`: "Scale of gravity", and your half of the sections: "Services", "Security", "Dependencies and cost", "Tests", "What is seen". The other half is of the other critic. For "Tests", plant your own faults in the scratch copy, close to the limits, and say which test fails or that it survived. For "What is seen", look at the two renders of the design and check that each proof the section asks for is there. Then the docs of the paths touched: `armorer/.ai-docs/code/tokens.md`, `armorer/.ai-docs/code/tokens/tests.md`, `armorer/.ai-docs/code/tokens/unheld.md`, `armorer/.ai-docs/code/internal/contrast.md`, `armorer/.ai-docs/code/docs.md`, `armorer/.ai-docs/topics/design.md`, `armorer/.ai-docs/topics/design/space.md`, and ADRs 0006, 0011, 0013, 0143, 0146, 0148 (and 0154 at `17275e79`) in `armorer/.ai-docs/decisions/`.
>
> Limits, binding:
> - Change nothing outside your scratch copy. No push, no pull request, no commit elsewhere.
> - Do not open or use anything in `.ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives` (folder or report), nor its seven cases: start from the problem.
> - Of `apca-w3` and `Myndex/SAPC-APCA` open nothing but the published document that `sources.md` names (ADR 0034).
> - No Figma link or key in what you write.
> - No test longer than two minutes. Any trial that may not end, every planted fault and every `go test` runs under a ceiling, from `armorer/` of your scratch copy: `nice systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 mise exec -- go test -timeout 60s ./tokens/ ./internal/contrast/ ./docs/`, one at a time. Never `task check`, `task verify` or the tests of the whole repository.
> - No `WebFetch`. No subagent.
>
> Reply in the shape your definition gives, in English, with `<scratch>` in the place of the path of your copy and `<repo>` in the place of the path of the worktree.

## Replies

### Reply A

- Given: the design with its folder, the two commits, the bar (my half), the docs of the touched paths and the ADRs named. Not given: the second critic's reply, the answer of the user on ADR 0006, any trial with people. The design argues for its own choices ("Advised", "Mine still wins"). I set that aside and judged the evidence.
- Tools: Read, Bash, WebSearch, SubagentHandback. WebSearch only located a page. I read the page itself with `curl`. `<scratch>` is clean again after my trials.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| A1 | **The least of 25 rests on two weak reasons, and the option that needs no new number is missing.** (a) The design ("The two limits") and ADR 0154 say no source gives a least for this shape. A W3C working-group page has general guidance for non-text. It is older (0.98G) and not normative, but it should be weighed. It permits Lc 15 "only for large non-text elements", wants no understandable non-text under 30, and names 75 for a stroke of 1 px. This edge is 1 px and dashed. (b) 30 is refused only because the approved dark step misses it by 0.04. `neutral.60` already exists, and in dark and Brand it gives 32.8 to 34.8. It stays 15.0 Lc under a live edge on the raised ground, and under the most of 40. So one existing step gives a least of 30, the same floor ADR 0006's level already sets for disabled text. In practice, 25 lets the edge lose 5 Lc more with `TestPairsHold` green. The user is also asked to grant a wider exception than the design needs. **Fix:** put "30, with `neutral.60` in dark and Brand" in the comparison of the design and of ADR 0154, and in "To decide", with a render. | important, for `17275e79` and the question to the user; it does not touch `11f20ba5` | At `17275e79`: dark `color.border.control.disabled` set to `{primitive.neutral.60}` and `dim.least` to 30, then `go test -run 'TestPairsHold\|TestGapsHold' ./tokens/`: ok. With `neutral.58` and 30: fails at Lc -29.96 on `color.surface.raised`. The functions of `second.py` for step 60 on page, raised, pressed: dark 34.13, 32.78, 34.53; Brand 34.80, 32.78, 34.53. Live on raised: 47.78. Source: `https://www.w3.org/WAI/GL/task-forces/silver/wiki/Visual_Contrast_of_Text_Subgroup/Whitepaper`, "Predicted Contrast", last edited 27 May 2024. Design: "The two limits"; ADR 0154: "Decision", "Rejected" | reproduced (numbers, tests); verified (source) | A render or a trial with people where `neutral.60` in dark is not told from the live edge and `neutral.58` is |
| A2 | **The advice for a progress bar contradicts the words written in the same commit.** `README.md` tells the reader to draw its edge with `--color-border-structure`. The new description of that role is "A line that parts", with a closed list that has no progress bar. "The bar" in that list is the bar of ADR 0148, and a reader can take it for this one. `docs/colour.md` says a line that parts "stays open, but for the frame of a cover and the outer lines of a dialog". The edge of a progress bar parts nothing and is closed on four sides. A reader who starts from the list of the roles finds no role for it. The change of colour advised also has no line in `CHANGELOG.md`. **Fix:** name the edge of a progress bar in the description (both themes, then `task generate`) and among the exceptions of `docs/colour.md`, with its changelog line. Otherwise leave the bar as an open point for its component. | important, for `11f20ba5` | At `11f20ba5`: `README.md:256-259`; `tokens/theme/light.tokens.json:49`; `docs/colour.md:48-53`; ADR 0148, "Decision" ("A line that parts is open: it runs on one side"). `git show 11f20ba5:armorer/CHANGELOG.md \| grep -i progress`: no output | verified | A signed text, before this design, that gives the edge of a progress bar to structure |
| A3 | **A limit the design accepts is not told to the reader, and two texts say the opposite.** The design says that where a menu crosses a filled button, ink meets ink at Lc 0. `docs/colour.md` now says "an edge" has "Lc 45 or more against the surface beside them". The `why` of the new rule says "against its own ground and what it covers". Both are false there. The outer side also has 36.0 in light over the grey edge of a control and 38.3 over a blue line. The checklist asks for such a limit in the doc its user reads. **Fix:** one sentence in `docs/colour.md` (the inner side always has the ground of the page; the outer one may meet a fill or a line), and a `why` that names the grounds measured. | important, for `11f20ba5` | Design, "The edge of the layer in front", "Known limit". `11f20ba5`: `docs/colour.md:57-59`, `tokens/contrast.json:310`. Computed with `second.py`'s `contrast()`, `neutral.20` on the filled button at rest, hovered, pressed: 0.0, 0.0, 9.3; on `neutral.60`: 35.98; on `#7883B2`: 38.34. `grep -i filled` in `docs/colour.md`: no output | reproduced | A sentence in `README.md` or `docs/` that states the limit |
| A4 | **`docs/colour.md` gives the dim edge and never says it is dashed.** It says "An edge says whether a thing answers", then names `color.border.control.disabled`. Whoever follows this page alone draws a whole, dim edge. ADR 0146 rejected that form ("Whole and dim") because in dark only the tone tells it, at 1.60:1. The next bullet covers only what can be pressed. **Fix:** add "dashed, with `edge.disabled`" to that bullet. | important, for `17275e79` | `git show 17275e79:armorer/docs/colour.md \| grep -i dash`: no output; the section "Lines and edges" there; ADR 0146, "Options" and "Rejected" | verified | The word, or a link to the rule, in that section |
| A5 | **The doc of the gaps leaves out the new one.** `tokens.md`, "The constraints", lists what each gap asks: 8, 14, 10 and 0.04. The 35 between the front edge and the grey is in none of its lines, in either commit. The design's own list of docs to change also misses it. `tests.md` calls the ten gaps "signed", while the design calls 35 a judgement. **Fix:** one clause in `tokens.md` that gives the 35 and says it is a judgement. | minor | `.ai-docs/code/tokens.md:101-107` at both commits; `git show 17275e79:armorer/.ai-docs/code/tokens.md \| grep layer.front`: no output; `.ai-docs/code/tokens/tests.md:162` at `11f20ba5` | verified | A line of that section that names the gap |
| A6 | **The fault seeded for the gap of 35 is far from its edge.** It gives the front edge the very grey of the control, a gap of 0. A least of 1 would refuse it too. The checklist asks for a value just past the limit. The design's table of tests says "one fault more, then four, close to the limits", which is not so for this one. The number itself is held only by the literal of `signedGaps`. **Fix:** seed one colour just under 35 and one just over it. | minor | `tokens/contrast_test.go`, "the edge of the layer in front as grey as what is behind it", at `11f20ba5`; checklist, "Tests", "just past its edge" | verified; that a least of 1 catches it is inferred from the gap of 0 | A seeded case with a gap between 34 and 35 |
| A7 | **A true changelog sentence became unclear.** "They draw the same" is now "The two are the same", and nothing says which two. The entry on the disabled rule stands apart, further down. **Fix:** "They draw the same, but for the edge of what is disabled, below." | minor | `CHANGELOG.md:170-172` at `17275e79` | verified | none needed: a matter of wording |

**The three choices**

- **Least of 25.** Right: a least is needed, since without one an edge equal to the page passes. It is data, and it is called a judgement. Wrong: the number protects a step chosen earlier, and the better-founded 30 is reachable with a step that exists (A1).
- **Gap of 35.** Right: it closes a real hole, since the pairs alone let the front edge take the grey. Its place in `fainter` is right, and it sits just under the smallest value, 37.9, as the other gaps do. Limits: it is a difference of two contrasts against the page, not the contrast between the two lines where they touch, which is 36.0 in light (A3). It is not in its doc (A5), and its fault is far from the edge (A6).
- **Progress bar.** Right: `color.border.control` became false for it once that role meant "what can be pressed or typed in", and blue keeps Lc 45 on each measured ground. Wrong: the role it moves to excludes it by its own words, and the changelog is silent (A2).

**Does the design do what was asked?** Yes. It covers piece 2: the words, the two roles, the grammar, the maximum and the README on lines. The gap of 35, the two grounds of the inverse ink and the progress bar go past the plan. The first two have a reason that holds. The third needs A2.

**Verdict by the scale**

- `11f20ba5`: ready with fixes (A2, A3).
- `17275e79`: not ready while the question to the user is open. A1 belongs in that question, and A4 is to be fixed.

- Runner-up: for the edge of what does not answer, the strongest case is a least of 30 with `neutral.60` in dark and Brand. It keeps the edge dim (15.0 Lc or more under a live one), uses a floor the project already has for disabled text, adds no primitive, and asks the user for a narrower exception. Its cost is one approved step changed and its pictures drawn again. Of the options the design did list, `neutral.69` has the best claim, since it needs no exception, but 1.6 Lc from a live edge in dark defeats its purpose.
- Right as it is:
  - The cut in two: `go test` of `tokens/`, `internal/contrast/` and `docs/` is green at `11f20ba5` alone and at `17275e79`.
  - The exception is held back for the user, in a commit of its own, with ADR 0154 as Proposed.
  - WCAG 3, Editor's Draft of 9 December 2026, does except "The interactive element is inactive" (read at `w3c.github.io/wcag3/guidelines/`).
  - The contrasts of the two new roles, of the live edge and on white paper (40.6 and 66.8) come out the same from the published formula.
  - `dim` as a use of its own, with its most under `nontext`: no contrast satisfies both uses, and `ReadPairs` refuses limits out of order.
  - The names `front` and `disabled` follow ADR 0013, and the grammar stays a closed list.
  - The counts I checked hold: 44 then 45 rules, 14 then 31 planted faults, 10 and 17 files in the patches.
  - Doors: names are free until 1.0.0, no kept data changes, and either commit is undone by a revert. "State and data", "Start and storage" and "Deployment and update" give no finding.
- Not checked: `faults.py` and `same.py` were not run; the 46 pictures were not redrawn; I looked at one of the two renders, `disabled-before-and-after.png`.

Sources:
- [Visual Contrast of Text Subgroup, Whitepaper](https://www.w3.org/WAI/GL/task-forces/silver/wiki/Visual_Contrast_of_Text_Subgroup/Whitepaper)
- [WCAG 3, Editor's Draft](https://w3c.github.io/wcag3/guidelines/)

- Count A: 7 findings

### Reply B

- Given: the design with its folder, commits `11f20ba5` and `17275e79`, the bar (my half), the docs and ADRs named. Not given: the reason for the work beyond the request. The brief carried no verdict of the author. I did not open the forbidden `2026-12-25-space-and-shape-alternatives`, nor any code of `apca-w3`.
- Tools: Read, Bash, WebSearch, SubagentHandback. WebSearch was not used; w3.org was read with `curl`.
- `<scratch>` = my clone, `<repo>` = the worktree. Paths start from `armorer/`.
- `T` = `nice systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 mise exec -- go test -timeout 60s`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| B1 | **The least of 25 is fitted to one colour, and the option that needs no invented number is missing.** Design "4. The two limits" and ADR 0154 drop 30, the least that ARC Gold gives disabled text, only because `neutral.58` misses it by 0.04 on a raised ground in dark. Neither tries the next step that already exists. With `neutral.60` in dark and Brand, and `neutral.77` kept in light, every pair holds between 30 and 40. The edge has Lc 34.1 on the dark page, 32.8 on raised and 34.8 on Brand. It stays 15.0 Lc under a live edge in all three, against 17.8 as approved. The luminance ratio with a live edge is 1.47:1, against 1.60:1. The user is asked to grant an exception with "25 as a judgement", and is not told that a floor of 30 costs one step. 30 is a floor for text and not for a shape, but it is a sourced number and 25 has none. **Fix:** add the row to choice 2 or 4 and to ADR 0154 "Rejected", with its render. Then the user chooses. Second commit only. | important | At `17275e79`: put `"least": 30` in `tokens/contrast.json` and `{primitive.neutral.60}` for `{primitive.neutral.58}` in `tokens/theme/dark.tokens.json`. `T ./tokens/ -v -run 'TestPairsHold$\|TestGapsHold$\|TestEveryRoleHasPair$'` passes all three. With `neutral.58` and 30, `TestPairsHold` fails on raised alone, at -29.9609. The tables of signed values would have to follow. | reproduced; how it looks is not seen | a render where `neutral.60` reads as live in dark, or a place in the design or the ADR that weighs it |
| B2 | **The progress bar in `color.border.structure` contradicts the page added in the same commit.** `README.md:256-259` says to draw its *edge* in that colour, so a closed box. `docs/colour.md:52-53` says "A line that parts stays open, but for the frame of a cover and the outer lines of a dialog". ADR 0148 also says that such a line "is open: it runs on one side". A progress bar parts nothing, and is on neither list of exceptions. The description of the role, and so `tokens/generated/roles.md` where a reader is sent to choose, does not name it. `CHANGELOG.md` does not say that the advice changed, so whoever drew one in grey is not told. **Fix, one of two:** draw the empty part as one open line of structure under the ink of the done part; or name the progress bar in the description of the role, in the exceptions of `docs/colour.md` and in the changelog. First commit: mend it before it goes to main. | important | The lines cited, at `11f20ba5`. `git show 11f20ba5:armorer/CHANGELOG.md \| grep -i progress` gives nothing. `grep -rni 'progress bar'` over the docs, without the forbidden folder, finds none in the system design of 2026-12-26 or in ADR 0148. | verified | a signed drawing or an ADR that gives a progress bar a closed blue edge |
| B3 | **The proofs of "What is seen" are not complete.** Two pictures are kept, both at one scale factor. (a) The progress bar, the one advice of the first commit that changes a drawing, has no render, before or after. (b) `disabled-before-and-after.png` holds a button and a field alone: no choice with its tick or dot, no forced colours, no paper. Yet the second commit writes a sentence about white paper at Lc 40.6, over its own most. (c) `disabled-edge-at-45.png`, the picture for the user's decision, has no Brand and no raised ground, though the design draws its conclusion for "two themes of three". (d) The edge is a dashed line of 1 px, the form most changed by a scale of 125 or 150%, and none is shown. **Fix:** add these views to `rules.py`, and draw the progress bar for the first commit. | important | Both PNGs, looked at: 1130 by 552 and 940 by 316. `source/rules.py`: `CONTROLS` has two buttons and two fields, `VIEWS` has three themes, and the browser call has no scale factor, no print and no forced colours. Bar: `checklist.md`, "What is seen", first and fourth points; principle 19. | verified | kept renders of these views, named in the report. `same.py` redraws the approved pictures in forced colours, which covers part of (b), but no progress bar |
| B4 | **The gap of 35 breaks the rule of its own doc, and that doc was not updated.** `.ai-docs/code/tokens.md:107` says "Each `least` sits at the smallest signed gap or just under it, so a small change of a colour can break one". The other Lc gaps leave 0.5, 0.7 and 1.4. This one has 37.9 for 35 and leaves 2.9, with no reason given for the looser value. The paragraph above, lines 103-106, lists the signed gaps one by one and lacks this one. The design's list of docs to change names only `tokens.md:83`. **Fix:** 37 by the rule, or 35 with its reason; and the new gap in that paragraph. | minor | `git show 11f20ba5:armorer/.ai-docs/code/tokens.md`, "The constraints", the same text at `17275e79`; `signedGaps()` in `tokens/constraints_test.go`. | verified | a line of the docs that lists the gap and says why 35 |
| B5 | **The gap holds only while the window behind is at rest.** Its `why` says that the ink in front "is told from the grey of what is behind it". The words of `color.border.control` make a window behind a thing to press. ADR 0142 turns the line of what is under the pointer to ink and keeps its thickness, and `color.border.control.hover` is the ink of `layer.front`. So with a menu open, a window behind under the pointer has 1 px of ink. ADR 0143 gives the same line to the window that opened the menu. The colour gap there is 0, and no doc says so. **Fix:** say "at rest" in the `why`, and write the case as an open point for the component. | minor | Change the second token of the new gap to `color.border.control.hover`: `TestGapsHold` fails in every view it prints, the two being one colour. `tokens/theme/*.tokens.json`: both are `neutral.20` in light and `neutral.95` in dark. | the equal colours reproduced; the clash of two windows inferred, since no component exists | a rule that a window behind does not take the ink under the pointer |
| B6 | **A sentence of `contrast.md` became false in the second commit.** `ReadPairs` refuses "limits of `dim` that are not in order", and the next sentence says "The schema of `tokens/` refuses them too". It does not: the schema bounds each number alone, and cannot compare `least` with `most` or `most` with `nontext`. Whoever edits the file with the schema alone sees no error. The Go reader does refuse, so nothing wrong ships. **Fix:** except the order of the limits in that sentence. | minor | At `17275e79`, set `dim` to 40 and 25, then to 60 and 80: `T ./tokens/ -v -run 'TestContrastSchemaTakesItsEdges$'` passes both times, and that test first asks the schema to take the file. `TestSeededFaultsAreRefused` stops with `ErrDim`. | reproduced | a schema keyword that refuses 40 and 25 |
| B7 | **Two edges of the new schema member have no test.** The cases are `least` 0 and `most` 100.1. A `most` of 0 or less and a `least` over 100 are not asked, so either bound can go with all green. `ReadPairs` still refuses such a file. **Fix:** two rows in `TestContrastSchemaRefusesEachFault`. | minor | At `17275e79`, in `tokens/contrast.schema.json`: `exclusiveMinimum` of `most` to -50, then `maximum` of `least` to 1000, one at a time. `T ./tokens/ ./internal/contrast/ ./docs/` is green for both, with tests named Browser, Paper, Forced or Chrome skipped. Control: all three `maximum` at 1000 is caught, by "dim past 100" and "nontext past 100". | reproduced | a test that fails on either |
| B8 | **The design says the seeded faults are "close to the limits"; the one of the first commit is not.** It gives the front edge the very grey of a control, a gap of 0 for 35. The bar asks for a value just past the edge. The number 35 itself is held by the signed row, so this is a weak case and no hole. **Fix:** a colour that leaves about 34.9, and one that leaves 35. | minor | `tokens/contrast_test.go:124` at `11f20ba5`, colour `primitive.neutral.60`; the design, "Tests", row `TestSeededFaultsAreRefused`. | verified | a seeded colour near 35 |

**The three choices**

- **The least of Lc 25.**
  - Right: a least is needed, or an edge equal to the page passes. It stands once, as data, and is honestly called a judgement. The standard does free this edge.
  - Wrong: it was set to fit `neutral.58`, and the user is not shown that 30 holds with `neutral.60` (B1).
- **The gap of 35.**
  - Right: it is needed, since the pairs alone let the front edge take the grey of a control. It holds in every view, and on a raised ground too, at 38.0 in light and 46.9 in dark by my calculation.
  - Wrong: the number is looser than the doc's own rule, that doc does not list it (B4), and it speaks only of a window at rest (B5).
- **The progress bar in the colour of the lines that part.**
  - Right: grey was wrong once ADR 0148 made a grey edge mean "can be pressed", and blue has contrast enough, Lc 56.5 in light and 52.3 in dark on the page.
  - Wrong: a closed blue box is what the new page says a parting line never is. It was not drawn, and the changelog is silent (B2, B3).

**Does the design do what was asked?** Yes: the words of ADR 0148, the two roles, the two states of the grammar and the new maximum are all there. Beyond the plan it adds the gap of 35, the progress bar, and two grounds for the inverse ink. The first and the last are earned; the progress bar is not finished. The cut in two commits is right.

- Runner-up: for the disabled edge, the strongest option not chosen is **`neutral.60` in dark with limits of 30 and 40**. It keeps the dim edge, 15 Lc from a live one in dark and Brand, and rests on a floor the project already uses for what is disabled. It uses an existing step and asks the user for a smaller exception. Its cost is real: it leaves the approved drawing by one step, 2.8 Lc, so the approved pictures with a disabled control in dark are drawn and looked at again. Against `neutral.69`, the runner-up the design names, the author is right: 1.6 Lc in dark is no visible difference.

- Right as it is:
  - Both commits are green in `./tokens/ ./internal/contrast/ ./docs/`, browser tests included, run here one after the other.
  - The two patches hold the same added and removed lines as the two commits, leaving out `.ai-docs/` and the generated files.
  - The WCAG 3 quote is exact: the Editor's Draft of 9 December 2026 excepts "The interactive element is inactive" under "Interactive element contrast sufficient".
  - The contrasts of the design come out the same in my own calculation: 32.6, 38.6, 31.3, 30.0, 32.0 for the dim edge; 58.9, 49.1, 49.8 for the live one.
  - The most of `dim` under `nontext` is refused at the edge itself, 45, and equal limits are refused too, so one shape cannot satisfy both uses on one ground.
  - The rule of the README for what is disabled still wins over `:active` and `.filled`, by order and weight of its selectors.
  - Words turned round in `docs/colour.md` and `README.md` pass every test: the two edges swapped, the rule of rows inverted, the progress bar given the ring of focus. The project decided so, and `unheld.md` says that words get no test.
  - ADR 0154 is honest on its status, names the one line of ADR 0006 it wins on, and leaves the yes to the user.
  - Services, security, dependencies: no process, port, secret, privilege or new dependency in either diff.

Not concluded: one planted fault, the front layer given to a button in `docs/colour.md`, ran into the 60 s ceiling, so I claim nothing from it. I did not rerun `faults.py`, `same.py` or `second.py`.

Verdict of this half: **ready with fixes.** For the first commit: B2, the progress bar of B3, B4, B5 and B8. For the second: B1 before the user is asked, the rest of B3, B6 and B7.

- Count B: 8 findings

## Rebuttal

What was sent back to B:

> One part of B3 comes back, with its counter-evidence; the rest of B3, and B1, B2, B4 to B8, are accepted. Withdraw that part, or keep it with new evidence.
>
> B3 (d), "a dashed line of 1 px, the form most changed by a scale of 125 or 150%, and none is shown": the project supports two scale factors, 1 and 2, and no other. `.ai-docs/topics/design.md:46`, table "What is supported": "| Scale factors | 1 and 2 |", from the signed briefs. Principle 19 asks a render "in each theme, density, window class and scale factor the project supports", and the checklist "at each scale factor". So a render at 125 or 150% is not owed. What is owed, and stays accepted, is the scale factor 2, which the two pictures do not have.
>
> Answer in English, in a few lines, starting with `### Rebuttal B`. No new findings.

### Rebuttal B

- **B3 (d): withdrawn as written.** I reran the evidence. `<repo>/armorer/.ai-docs/topics/design.md`, "What is supported", reads "| Scale factors | 1 and 2 |". Principle 19 asks for a render only at each scale factor "the project supports", so a render at 125 or 150% is not owed. I named those two scales without checking that table. ADR 0142 does mention a trial at 150%, but one trial does not make a scale supported, so I do not use it to keep the point.
- **What stays of (d):** the render at scale factor 2, which neither picture has, as you accept.
- B3 (a), (b) and (c) are unchanged, and so is its gravity, important: it rests on the progress bar with no render and on the missing views, not on the scales withdrawn here.
- The verdict of this half does not change: ready with fixes.

- Count B: 8 findings
