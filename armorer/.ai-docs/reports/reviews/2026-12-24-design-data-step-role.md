<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of design-data-step-role, 2026-12-24

- Skill: `/revisiona`
- Commit: `e5b3625d`, in the worktree `.claude/worktrees/data-language`. The code was read and tried on a joined copy: `origin/main` at `edc45ec0`, `1838a504` (the line that marks a change) and `7719bdf1` (one ink in print).
- Reviews: `.ai-docs/reports/designs/2026-12-24-data-step-role.md` ("the design"), with the changes of the same commit to ADR 0035 and to `.ai-docs/topics/design/data.md`.

## Verdict

- **Ready with fixes.** Nothing is blocking. Two findings are important: the published words are false on a canvas, and a least gap was turned down for a reason that the project's own files contradict.
- Both fixes are written and tried: `source/step.diff`, beside this report, takes the place of the one of the design.
- Level: full, as the design it reads: a published token is added. This is the first review of the work.

## Findings

Gravity by the "Scale of gravity" of the checklist. A *run* is one execution of a measurement, drawn as a thick level line; a *level* is the median or the mean that stands for some runs; the *step* is the thin line from one level to another. *Lc* is lightness contrast, and what is no text needs 45. A *canvas* is a slide, a cover or a composed A4 sheet. "Tried" means on the joined copy, with Go 1.27.5 and Chrome headless shell 159.0.8154.112.

| Fixed | Findings |
| --- | --- |
| By `/implementa`, with the increment, from "The plan, corrected" | 1, 2, 4, 5 |
| In this run, in ADR 0035 and `data.md` | 2, 3, 6 |
| Here, by words: nothing else to write | 7, 8, 9 |

### 1. The words of the role are false on a canvas, and leave out the trend

- **Where:** the design, "Choice 2", "Plan" point 1 and `source/step.diff`: "and the line of a level that no run holds. A level is the median or the mean of a group."
- **What breaks:**
  - the signed canvases draw that line in `color.border.structure`: `canvas/system.css:36` of the foundations, and `src/check-canvas.js:121` refuses another ink. ADR 0035 and `data.md`, written in the same commit, both say "on a page". Who makes a slide outside the browser has the token alone, follows it, and draws the level wrong;
  - in a trend the step joins two levels of one series, the first values and the last: there is no group.

  The design marks these words "True today: yes" and its goal G4 as met. No test sees it, and from 1.0.0 the words are a one-way door.
- **Fix,** in both themes:

  > The step from one level to another where the difference holds, the short one that stops at what the rule asks, and, on a page, the line of a level that no run holds. A level is the median or the mean of the runs it stands for.

- **Decided** by the session `manager-sessioni-claude`, on the user's delegation: these words (1a). Offered beside them: "on a page" alone, or the words of the design.
- **Check:** `jq -r '.color.data.step."$description"' tokens/theme/light.tokens.json` gives the sentence above.
- Gravity: important. Sure: verified. Found by: the author of the review, before the replies, and both critics; the trend by critic A.

### 2. A least gap was turned down as "a number that nobody measured"

- **Where:** the design, "Choice 4" and "Conflicts"; ADR 0035, "Decision" and "Risks", "no one has looked at it".
- **What is wrong:**
  - both ends were seen. `options-weight.png` of the first round has the runs in their own ink, Lc 14.5 from the step in light, and in the ink of the step, at 0; the report says of the second "the step melts into them";
  - the gaps that exist came about the same way. `.ai-docs/reports/systems/2026-12-21-colour-engine.md` sets each "just under the signed values", and no render of a threshold exists for any.
- **What breaks:** with the order alone, the step in light can come from 14.5 down to 3.1 over its runs with every test green. The design says so, and gives that false reason to accept it. The session had answered on it.
- **Fix:** a gap of 14 in `constraints.json`, with its signed row and its seeded fault, in place of the line of Go in `TestRolesKeepTheOrderTheirDescriptionsSay`. Tried: every test passes, and the step at 3.1, or as weak as a run, is refused.
- **What it costs:** a paler step stops at the test, and is a question for the user, as with every other gap (ADR 0024). It is a two-way door.
- **Decided** by the same session, on the user's delegation: the gap of 14 (2a), in place of its answer to the design. Its reason says what was really seen: 14.5, 0, and nothing in between. Offered beside it: the order alone, with the reason corrected.
- **Check:** `TestGapsHold`, `TestGapsAreTheSignedOnes` and `TestSeededFaultsAreRefused`.
- Gravity: important. Sure: reproduced. Found by: critic A; critic B argued it as its runner-up.

### 3. ADR 0035 said what is not yet there, and left out its own proof

- **Where:** ADR 0035, "Risks", "Confirmation" and "Critique".
- **What breaks:** it lands before the colour does. "A test asks that it is the stronger" would have been false on the default branch, where only the status and `Details:` of an ADR may still change; "Confirmation" named no test for that risk; and a `PENDING` would have stayed for good.
- **Fix, made here:** the decision and the risk say the gap, "Confirmation" names each test as one of the increment, and "Critique" names this review.
- Gravity: minor. Sure: verified. Found by: the author of the review and critic A.

### 4. The new line of the test held an order that no description states

- **Where:** the design, "Plan" point 3. The words of the step say nothing of its strength, and "quieter than the ink of the result", in those of the series, is read by the test as the ink of the text.
- **Fix:** none of its own. With finding 2 that line goes, and the relation has its reason beside it, in `constraints.json`.
- Gravity: minor. Sure: verified. Found by: both critics.

### 5. Two sentences of the plan for the docs were wrong

- **Where:** the design, "Plan" point 7: in `colour.md`, "in the ink of the text by a name of its own" is the phrase that its own Choice 2 takes out of the token, since it is false the day either ink moves.
- **Fix:** the table of "The plan, corrected". It also drops the two lines on the order, which finding 2 takes away.
- Gravity: minor. Sure: verified. Found by: critic A.

### 6. What an older style sheet does was told for a border alone

- **Where:** the design, "Rollout" and the end of "Plan".
- **What breaks:** a canvas draws the step with `fill`. With a style sheet that lacks the colour, the browser fills with black: right on a light canvas, lost on a dark one. The advice to increment 5, the canvases, did not say it.
- **Fix, made here:** an open point of `data.md`, for the increments of the comparison and of the canvases.
- Gravity: minor. Sure: reproduced in the pinned browser. Found by: critic B.

### 7. The contrast of the step on a run was measured the wrong way round

- **Where:** the design, "Choice 3": "Lc −11.1 in light, 41.9 in dark" is that of a run on the step.
- **Right:** the step on a run is 12.4 in light, and −46.1 in dark and in Brand. So it fails in light alone, against 45. The choice stands: a rule that fails in one theme is refused, and no rule puts a mark on a mark but the node on its ring.
- Gravity: minor. Sure: reproduced, with that ground added to the rule. Found by: critic B.

### 8. "No role does it" is false once one ink in print is there

- **Where:** the design, "Choice 1", on an alias of `color.text.primary`.
- **Right:** `tokens/medium/sheet.tokens.json` of `7719bdf1` gives that alias to the four states on a sheet, where to follow the ink is the point. The choice stands on its other reason: ADR 0035 parts the ink of the words from that of the mark.
- Gravity: minor. Sure: verified. Found by: critic B.

### 9. The command of the faults asks for a program that is nowhere

- **Where:** the design, "Tests": `faults.py <the copy> <an empty folder> <the program>`.
- **Fix, here:** the program is these lines, in a file that can run; the two folders are those where mise keeps the pinned versions.

  ```sh
  #!/usr/bin/env bash
  export GOENV=off GOFLAGS= GOTOOLCHAIN=local GOWORK=off
  export PATH="$HOME/.local/share/mise/installs/go/1.27.5/bin:$HOME/.local/share/mise/installs/http-chrome-headless-shell/159.0.8154.112:$PATH"
  exec "$@"
  ```

- Gravity: minor. Sure: verified. Found by: the author of the review.

### The plan, corrected

"Plan" of the design holds, but for this:

- **Points 1 to 6:** `source/step.diff` of this review, and not that of the design. It is nine files: those of the design, `constraints.json` and `constraints_test.go`. From the root of the monorepo `git apply --unidiff-zero` takes it on the joined copy. It has no lines of context: on any other base, write each piece where the design says, then `task generate`. The group in `constraints.json` goes in `fainter`, between the two that exist, and its row in `signedGaps` goes in the same order:

  ```json
  {
    "least": 14,
    "on": "color.surface.page",
    "tokens": [
      "color.data.step",
      "color.data.series.$root"
    ],
    "why": "The step is the result. In light it was seen apart from its runs at 14.5, and melting into them at 0; nobody has looked in between."
  }
  ```

- **Point 7, the docs:** its table holds, with these changes. The numbers are those after the three works that land first.

  | Doc | Becomes |
  | --- | --- |
  | `.ai-docs/code/tokens.md`, "one series is quieter than the ink" | stays as it is |
  | the same, the list "What no test holds" | stays as it is: no new item, and its first line does not change |
  | the same, "The constraints", the gaps | after the four series: "the step is stronger than its runs by at least 14" |
  | the same, "the tightest, both in dark, are …" | "the tightest are hover to pressed in dark, 0.04 for 0.04, the step to its runs in light, 14.5 for 14, and series 2 to 3 in dark, 8.7 for 8" |
  | the same, "Eight seeded faults" | "Nine" |
  | the same, "the eight signed gaps" | "nine" |
  | `.ai-docs/topics/colour.md`, the line on the data | "The step between two levels takes `color.data.step`, a name of its own, so that it does not follow the ink of the words", with the number its ADR has by then |

- **"Nothing else changes"** no longer names `constraints.json`.

## Doors

- **The names `color.data.step` and `--color-data-step`, and the words:** one-way from 1.0.0. The plan is there: approved (the name and the values by the user, ADR 0035; the words by the session, on the user's delegation), a changelog line until 1.0.0, then an alias marked `$deprecated` for one major version (ADR 0011), and tests before the merge. What it lacks is said: the reader refuses `$deprecated` today, and ADR 0023 plans it before the first product.
- All the rest, the gap included, is two-way: a revert of one commit.

## Since the last review

No earlier review of this subject. The two crits of the foundations asked nothing of this colour that is still open.

## Checks

Not applicable: no code changed. On copies, with the pinned programs:

- The design as it is: the eight packages of tests pass on the joined copy of today, on whose `origin/main` the order of the roles has landed since. Its 37 faults give what `source/faults.txt` of the design says, line by line.
- The corrected change: the eight packages pass, Biome and golangci-lint find nothing.
- **48 faults seeded in the corrected change, and a control with none: 42 are caught, six pass every test.** `source/faults.py` holds those of the design, but for the one on the line that went, and the new ones; `source/faults.txt` is what it said. The six are for a review to see:
  - other words in both themes, and the very words of finding 1;
  - a reason that says nothing, in the rule and in the gap;
  - raised taken away from the rule together with its signed row;
  - the gap taken away together with its signed row and its seeded fault.

## Independent critique

- Level: full, because the design adds a published token.
- Critic: `.claude/agents/critic.md`, twice: A with the first half of the checklist, B with the second.
- Count A: 7 findings: 7 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 162,431 tokens, 4.0 minutes.
- Count B: 5 findings: 5 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 139,968 tokens, 6.6 minutes.
- Author: three findings, 1, 3 and 9, written down before a reply was read. The author of the review also wrote the design, in the same session: finding 2 comes from the critics alone.
- The briefs and the replies, word for word: `.ai-docs/reports/reviews/2026-12-24-design-data-step-role/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 1 | `canvas/system.css` and `check-canvas.js` of the foundations, read beside the words | `bar:` the line added to the checklist, "Design system" |
| A2 | Accepted: finding 2 | the render looked at again; the report of the colour engine and `tokens.md`, read; the gap tried, with its faults | `bar:` the line added to `/progetta`, "Role and bar" |
| A3 | Accepted: finding 3 | ADR 0035 and "Rollout", read | |
| A4 | Accepted: finding 3 | "Confirmation" beside "Risks", read | |
| A5 | Accepted: finding 4 | the pairs of the test and the words of the two roles, read | |
| A6 | Accepted: finding 5 | "Plan" beside "Choice 2", read | |
| A7 | Accepted: finding 1 | "Direction" of `data.md`, on the trend, read | |
| B1 | Accepted: finding 1 | as A1 | `bar:` the same line |
| B2 | Accepted: finding 7 | the ground added to the rule: 12.4 in the four views of light, −46.1 in the other eight | |
| B3 | Accepted: finding 6 | a page in the pinned browser: `rgb(0, 0, 0)` | |
| B4 | Accepted: finding 8 | the file, searched: four aliases | |
| B5 | Accepted: finding 4 | as A5 | |

### Rebuttal

None: no finding was rejected.

### Proposal

Two classes that no line of the bar held, each asked word for word, and **added** as asked (3a and 4a, decided by the session `manager-sessioni-claude`, on the user's delegation):

- in `.claude/skills/revisiona/checklist.md`, "Design system", for finding 1: "The description of a token is true in every medium that draws with it, or names those where it holds: it is read against the signed drawing of each.";
- in `.claude/skills/progetta/SKILL.md`, "Role and bar", for finding 2: "each claim that nobody measured or saw something, by a search of the reports of its subject". It ends a line that is on the default branch and was not yet here, so that line came with it: where the two meet, this text is the one to keep.

No evaluation goes with them: `.ai-docs/evals/` has no case of `/revisiona` yet. The case of the first is in `source/faults.py`, "words of the design, true on a page alone".

## Sources

Read on 2026-12-24:

- The design with its `source/`; ADRs 0024 and 0035; `data.md`; the three rounds of the foundations of the data, with the sources of the third and `options-weight.png` of the first; the report of the colour engine.
- `tokens/`, `CHANGELOG.md` and the docs of their paths at the three commits of the header; the checklist and `/progetta` of `origin/main`, newer than those of this branch.
- Tools: Go 1.27.5, Chrome headless shell 159.0.8154.112, golangci-lint 2.16.0 and Biome 2.6.11, as pinned; Python of the machine for the trials.

Not verified:

- `task generate`, `task check` and `task test:unit` as written, on the change: a scratch copy is not trusted by mise. What they run on `armorer/` was run with the pinned programs. The checks of the whole repository on the change come with `/implementa`, then in CI.
- How near the step can come to its runs before they melt, between Lc 0 and 14.5: nobody has looked.
- The Figma file, not read in this run: neither the design nor its fixes take a value from it.
