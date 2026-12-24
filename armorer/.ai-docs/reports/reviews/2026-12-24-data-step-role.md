<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the data step role, 2026-12-24

- Skill: `/revisiona`
- Commit: `7fdce713`, on the default branch at `9d786ccc`, in the worktree `.claude/worktrees/data-step-role`
- Reviews: `.ai-docs/reports/reviews/2026-12-24-implementation-data-step-role.md`, the increment of `.ai-docs/reports/designs/2026-12-24-data-step-role.md`
- Parts: `2026-12-24-data-step-role/critique.md`, the briefs and the replies of the two critics; `source/fixes.diff`, the fixes of the code

**The author of the code and the reviewer are the same session.** So the judgment rests on two critics with an empty context. They had the code, what was asked and the bar; they were given no verdict of the author and no list of the faults already tried. Critic B then opened, by itself, the review of the design, which names some faults of that round. Each of their findings is below, with the answer beside it.

## Verdict

- **Ready with fixes.** Nothing is blocking. One finding is important: the words of the role allow, on a slide, a mark that the user ruled out there. The values, the rule and the gap are right: neither critic could break them.
- The fixes are decided, written and tried: `source/fixes.diff`, and one sentence in a doc.
- Level: full, because a published token is added. This is the first review of the code.

## Findings

Gravity by the "Scale of gravity" of the checklist. A *run* is one execution of a measurement; a *level*, the median or the mean that stands for some runs; the *step*, the line from one level to another; the *short step*, the one drawn when a difference is too small, which stops at what the rule asks. A *canvas* is a slide, a cover or a composed page of A4. *Lc* is lightness contrast.

| To do | Findings |
| --- | --- |
| By `/implementa` | 1, 2, 3 |
| Done in this run, in the docs | 4, 5, 6 |
| Nothing to do | 7 |

### 1. The words of the role allow a short step on a canvas

- **Where:** `tokens/theme/light.tokens.json` and `dark.tokens.json`, the description of `color.data.step`.
- **What breaks:** the words limit only the line of a level to a web page. So the short step reads as valid everywhere, and who has the token alone draws one on a slide, a cover or a page of A4. ADR 0106, decided by the user, says "On a canvas the short step is not drawn". The signed drawing obeys it: `slide-too-little.png` of the third round has none, and `source/canvas/shape.py` writes a step only `if holds`. No test reads what the words mean, and from 1.0.0 they are a one-way door.
- **Fix,** in both themes:

  > The step from one level to another where the difference holds, and, on a web page, the short one that stops at what the rule asks and the line of a level that no run holds. A level is the median or the mean of the runs it stands for.

  And in `.ai-docs/topics/design/data.md`, "System", after the item on the tokens, since ADR 0105 says "on a page", and of the level alone, and on the default branch its text no longer changes:

  > - The words of `color.data.step` keep two marks to a web page: the short step, which a canvas does not draw (ADR 0106), and the line of a level, which a canvas draws in structure. Where ADR 0105 says less, the words of the token are the ones to follow.

- **Decided** by the session `manager-sessioni-claude`, on the user's delegation: these words (1a). Offered beside them: other words, or those of today with an open point.
- **Check:** `jq -r '.color.data.step."$description"' tokens/theme/light.tokens.json tokens/theme/dark.tokens.json` gives the sentence twice; `task generate` changes no file.
- Gravity: important. Sure: verified. Found by: critic A alone. The author had missed it twice, in the review of the design and in the code. Critic B read the same ADR and found the words true: its B4.

### 2. The reason of the gap is false for one mark, and tells a history

- **Where:** `tokens/constraints.json`, the `why` of the step and its runs.
- **What is wrong:** "The step is the result" is false for the short step, drawn where there is no result: a misreading that ADR 0106 names as a risk. The schema asks for "What the order is for, in a sentence"; the rest is how the number was found, and its 14.5 grows old with every test green. ADR 0105 holds that history.
- **Fix:** "The step is seen apart from the runs it joins, and never melts into them." The least stays 14.
- **Decided** by the same session, on the user's delegation (2a). It takes the place of the words that the review of the design had signed. Offered beside it: the first sentence alone changed, or nothing.
- **Check:** the words are for a review; `TestGapsAreTheSignedOnes` holds the 14.
- Gravity: minor. Sure: verified. Found by: both critics, each one half of it.

### 3. `inkOn` stops the program as the seeded fault did

- **Where:** `tokens/contrast_test.go`, `inkOn`. **It comes from #261, not from this change.**
- **What breaks:** this change gave the seeded faults `recolor`, which names a missing role instead of stopping every test. `inkOn`, in the same file, looks a row up in the same unsafe way: a state signed on a ground that has no row for the ink of the text gives `index out of range [-1]`, and the tests that had not ended say nothing.
- **Fix:** the same guard. It is a little more than critic B says: `inkOn` needs the `t` of the test, so `signedPairs` of the view and its one caller pass it on. Tests only.
- **Decided** by the same session, on the user's delegation: in this run (3a). Offered beside it: a change of its own.
- **Check:** with the row `{"state.info", "surface.highlight", shape, 0, 0, 45, 1, 1, 1},` in `signedPairs`, `TestPairsAreTheSignedOnes` fails by saying "no row of text.primary on surface.highlight", with no panic. Tried.
- Gravity: minor. Sure: reproduced. Found by: the author of the review and critic B.

### 4. `colour.md` named a report that does not hold the six values

- **Where:** `.ai-docs/topics/colour.md`, "Foundations of the interface".
- **What was wrong:** the report of the third round gives no value of the step: it names its own file, `source/contrast/contrast.txt`, which holds all six.
- **Fix, made here:** the doc names that file.
- Gravity: minor. Sure: reproduced. Found by: critic A. The author and critic B had seen it, and held it right because the report leads there.

### 5. The limit of the colour is not where a product reads

- **Where:** `CHANGELOG.md`, `README.md` and the words of the role: none says it.
- **What breaks:** on a run the step has only Lc 12.4 in light. The foundations accept it because "weight, place and direction" tell the two apart. A product that draws the step as thick as a run meets a case that nobody accepted. The gap of 14 does not see it: it is measured against the page.
- **Fix, made here:** an open point of `data.md`, for the increment of the comparison, which brings the first rule that draws the step. Not in the token: its words say what the colour is for, and the thickness is the next increment. Nothing draws a step yet.
- Critic A gives −11.1. That is a run on the step; the step on a run is 12.4, by finding 7 of the review of the design.
- Gravity: minor. Sure: verified; the misuse is inferred. Found by: critic A.

### 6. Under forced colours a step that is filled can vanish

- **Where:** `source/canvas/system.css:34` of the third round, `.step { fill: … }`; `README.md`, "In forced colours", speaks of no `fill`.
- **What breaks:** the browser does not force a `fill`. In a chosen dark or in Brand, under a light palette, the step is near white on white. As a ground it is lost too; as a border, which is how a web page draws it, it is safe. It holds for any role drawn so, and this change did not cause it.
- **Fix, made here:** an open point of `data.md`, for the increment of the canvases.
- Gravity: minor. Sure: reproduced by computed values in the pinned browser, with its own light palette; not on a real system. Found by: critic B.

### 7. No test reads whether the words are true

- With "The line between any two runs" as the first words, in both themes, every test passes.
- **No fix:** `.ai-docs/code/tokens/tests.md` already says that a review reads them. Finding 1 is what that costs.
- Gravity: minor. Sure: reproduced. Found by: critic B.

Right as it is:

- **The values.** Critic B worked out the 279 signed values again in Python, from the pinned document and not from our Go: all agree at one decimal. The step is 14.5 from its runs in light, 46.9 in dark and in Brand.
- **Each part of the change has a test that fails without it.** Critic B tried faults of its own on the gap, the rule, the changelog, the style sheet and the themes.
- **The section that moved lost nothing,** and every count of the docs is right: counted by both.
- **What goes beyond the plan** is `recolor` and one line on the changelog. Small, true, and gone with the same revert.

## Doors

- **The names `color.data.step` and `--color-data-step`, and the words:** one-way from 1.0.0. The plan is there: approved in ADR 0105, the words of finding 1 on the user's delegation; a line of the changelog until 1.0.0, then an alias marked `$deprecated` for one major version (ADR 0011). The reader still refuses `$deprecated`, and ADR 0023 plans it before the first product.
- All the rest is two-way: a revert of one commit. Blast radius: this repository. No product and no deployment reads the role.

## Since the last review

The review of the design, `.ai-docs/reports/reviews/2026-12-24-design-data-step-role.md`, asked for four findings in the code:

- 2, 4 and 5 are made;
- 1 is made as it asked, but it mended the line of a level alone: finding 1 here is the other half.

The report of the implementation compares only the line of a level with the drawings, under "Verified". It stays as it is, a photo of its date; the critics were not given it, so its claims were read again by their author alone.

## Checks

- The fast checks and the unit tests pass, on `7fdce713` and with the docs of this run.
- The fixes of the code, in a scratch copy: the tests of `cmd/`, `internal/` and `tokens/` pass, golangci-lint finds nothing in `tokens/`, the style sheet does not change. The checks of the whole repository on them come with `/implementa`.
- **The default branch moved once in this run,** to `4628cd79`, a benchmark of `monados/`: it touches no file of `armorer/`, and the two merge with no conflict. The canvases, at `fe93b72e`, are not there yet: whoever comes second joins the two.

## Independent critique

- Level: full, because a published token is added.
- Critic: `.claude/agents/critic.md`, twice: A with the first half of the checklist, B with the second.
- Count A: 4 findings: 4 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 180,957 tokens, 2.1 minutes.
- Count B: 4 findings: 4 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 201,569 tokens, 3.7 minutes. One sentence of B4 is rejected.
- Author: finding 3 was written down after reply A had come and before reply B. Everything else comes from the critics.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 1. Not its change to ADR 0105, whose text is closed on the default branch: `data.md` says it | ADR 0106 read; `slide-too-little.png` looked at; `shape.py`, the step only `if holds` | `held:` `.claude/skills/revisiona/checklist.md`, "Design system": the description of a token is read against the signed drawing of each medium. It was, for one mark of three |
| A2 | Accepted: finding 2, in shorter words | the reason beside the words of the role, read | |
| A3 | Accepted: finding 4 | its search, run again: nothing in the report, six values in the file | |
| A4 | Accepted: finding 5, with 12.4 for its −11.1 | `README.md` searched: no role of the data | |
| B1 | Accepted: finding 2 | `constraints.schema.json`, read; the reason emptied: every test passes | |
| B2 | Accepted: finding 3, with a fix in three places | its edits (a) and (c), run again: the panic, and the one clean failure | |
| B3 | Accepted: finding 6 | its three pages, run again: the same colours | |
| B4a, no test reads the words | Accepted: finding 7 | its edit, run again: every test passes | |
| B4b, "found them true on each medium" | Rejected, minor | ADR 0106, "On a canvas the short step is not drawn" | |

### To decide

All answered on 2026-12-24 by the session `manager-sessioni-claude`, on the user's delegation: the words of the role (1a), the reason of the gap (2a), `inkOn` in this run (3a). Each is beside its finding.

### Proposal

None new. The line of the checklist on a test that looks an entry up by its name, in "Proposal" of the report of the implementation, still **waits for the user's yes**. Finding 3 is one more case for it.

The lesson of A1 asks for no proposal: it is the first time that this line of the bar was there and was not followed whole. A second time asks for more than words.

### Rebuttal

None: nothing of gravity blocking or important was rejected.

## Sources

Read on 2026-12-24:

- The diff of `7fdce713`, whole; the design and its review; ADRs 0105 and 0106; the third round of the foundations of the data, with its sources and `slide-too-little.png`; the docs of the paths; `README.md`.
- Tools: Go 1.27.5, Chrome headless shell 159.0.8154.112 and golangci-lint 2.16.0, as pinned; Python and `jq` of the machine.

Not verified:

- Forced colours on a real system, and real paper.
- How near the step can come to its runs before they melt, between Lc 0 and 14.5: nobody has looked.
- The Figma file, not read in this run: no value comes from it.
