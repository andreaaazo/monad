<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the lines and the small distances, 2026-12-29

- Skill: `/implementa`
- Commit: over `82d43bfc`, in the worktree `space-lines`; the change is the one commit that brings this report.
- Answers: the one increment of `.ai-docs/reports/designs/2026-12-29-space-lines-and-distances.md`, which is piece 1 of `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3.md`.

Words used here. *A fault*: a small change made on purpose, to see whether a test fails; one that no test sees *survives*. *With its row*: the value and its line in the signed table, changed together. *The styles*: the work on the classes of the text, `6b87d8a6`, which entered main just before.

## Agreed

- The increment, from `source/draft.patch` of the design, and the docs of its "Plan".
- Level: normal, one critic, as the command asks; nothing is published.
- Started by the session `manager-sessioni-claude`, on the user's delegation. It decided these things during the run, on 2026-12-29:

| Question | Recommended | Answer |
| --- | --- | --- |
| The words of three colours come here from piece 2 | yes | yes |
| The styles say "A name in a list, in a table or in a text takes type.strong", and here `type.strong` marks the name of what is chosen. Who mends it? | this change, once the styles are in main | the same, with a sentence of its own; and where the approved pages contradict it, the pages win |
| That sentence gave `type.strong` to a name in a table that is only read. On the page "Measures" such a name has weight 500, read by the browser at 1440 and at 390 px | `type.label` in every table and list, `type.strong` once it is chosen | the same |
| `type.heading` also claims the name of a row, and the user signed that row: finding 1 | `type.name` adds "type.heading where it opens a text of its own", and `type.heading` stays as it was signed | the same |
| A fourth colour, `color.surface.pressed`, still says the old rule: finding 2 | its approved words come here from piece 2 | the same |

## Points

| # | Point | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| 1 | Done. Five new tokens, `edge.pressed`, `edge.current`, `space.within-small`, `space.read-row` and `mark.choice`; two new names, `edge.attention` and `edge.disabled`; their words, and those of `edge`, `edge.gap`, `space.within` and `type.strong` | `tokens/space.tokens.json`, `mark.tokens.json`, `type.tokens.json`, `medium/` | one-way from 1.0.0, as the design says; two-way today | `TestTokensAreTheSignedOnes`; `TestALineGrowsByWholePixelsWithWhatHappens`, `TestARowIsAsHighAsWhatItDoes`, `TestARowThatIsReadKeepsASeventhOfALineOnEachSide`, which are new; `TestDistancesAreCountedInLines` |
| 2 | Done. The README names them, and its rules for a button and a field take the names of their lines | `README.md` | two-way | `TestReadmeRulesDrawTheseLinesAlone`, new; `TestTheTokensOfAPageAloneAreNamed`; the browser test |
| 3 | Done. The words of four colours, one more than agreed: finding 2 | `tokens/theme/` | one-way from 1.0.0 | `TestRolesMeanTheSameInBothThemes`; the meaning, read |
| 4 | Done, and new. `type.name` says what any other name takes | `tokens/type.tokens.json`, `tokens/medium/` | one-way from 1.0.0 | `TestStylesMeanTheSameInEveryView`, `TestDescriptionsNameRolesThatExist`; the meaning, read |
| 5 | Done. The generated files, by `task generate` | `tokens/generated/armorer.css`, `roles.md` | two-way | `task generate:check` |
| 6 | Done. The changelog, and the docs of each path. The tests of the lengths have a part of their own, `.ai-docs/code/tokens/lengths.md`: `tests.md` was at 299 lines of 300 | `CHANGELOG.md`, `.ai-docs/` | none | the critic compared the part that moved, sentence by sentence |

**What differs from the draft:**

- The sentence of `type.name`, and the fourth colour, `color.surface.pressed`.
- `TestDistancesAreCountedInLines` compares the unit too: 0.4375 px in the place of rem, with its row, passed. `TestReadmeGivesTheDistancesFromAQuarterOfALineToFour` reads the words of each distance.
- `TestTheTokensOfAPageAloneAreNamed` refuses a group of a canvas and a name with a digit: finding 4.
- The reason of one pair in `contrast.json`, and the words of the set `data` in the resolver document: findings 3 and 5.

**Each new or changed test was seen to fail.** With the tests of the draft alone on the tokens of before, 12 went red, each for the reason that it names. `TestReadmeRulesDrawTheseLinesAlone` shows the lines written by hand, `TestARowIsAsHighAsWhatItDoes` a row of 28.0008 px for 36.

## The faults

Each alone, in a copy, two at a time.

| Script, in the folder beside this report | Faults | Caught | Survive |
| --- | --- | --- | --- |
| `source/faults.py`, written by hand | 55 | 52 | 3, each with its row: `mark.choice` at 1.25 rem, `edge.gap` at 1 px, `edge.current` at 5 px. No rule ties them to anything |
| `source/values.py`, each value and word that the change writes in the tokens, from the difference | 93 | 86 | 7, the descriptions that stand in one file alone, of `edge.*` and `mark.choice` |
| the same, each name and count that it writes in `README.md` and `CHANGELOG.md` | 81 | 44 | 37, all words: which existing token or property a sentence speaks of |

- What survives is in `.ai-docs/code/tokens/unheld.md`, for a review.
- A copy with no fault was green beside the first script. `faults.txt` and `values.txt` have what each turned red.
- **Two survived the first time, and are closed:** `README.md` could say "a third of a line" for a quarter, so its test reads the words too; and the changelog said "2 pixels" of a value, and now says that it is the same.

## The pair that no test sees

Two descriptions can each be true and cancel each other. Every test is green, since each reads one token at a time. **How a reader finds such a pair:** list every `$description`, and every `why` of `contrast.json`, that has the same noun, and read them one under the other. Done here, for each of seven nouns: row, name, what is chosen, what is pressed, what does not answer, the focus, a label or a mark.

| Thing | Now, side by side |
| --- | --- |
| A name in a table or a list | `type.name`: "it takes type.label, and type.strong once it is chosen; type.heading where it opens a text of its own". `type.strong`: "the name of what is chosen". `type.heading`: "The name of a part of a page, of a group or of a row". `type.label`: "The name of a small thing" |
| A row that is pressed | `color.surface.pressed`: "A row keeps its ground, which says whether it is chosen". `color.surface.raised`: "what is chosen". `space.read-row`: "A row that is pressed takes target.least" |
| What is current | `edge.current`: "on one side alone. What is only chosen has its tick". `color.mark.node`: "marks no choice" |

**One is left, and known:** `color.border.control` still speaks of a list row and of the rule of a table, which ADR 0148 gives to `color.border.structure`; so do three reasons of `contrast.json`. It is about a colour and no thickness, and piece 2 has it.

## Surface

None: data, words and tests.

## Rollout

- It reaches who reads main with the push. Nothing is released and no product reads it.
- After it, from `armorer/`: `task generate:check` shows no difference, and `task test:unit` is green.
- The signal to go back: CI red on the default branch, or a pixel that moves in the pictures of the design.

## Checks

- **The unit tests of Armorer, on the last tree, in the real worktree:** green, the fourteen packages, `fonts/` and the three that open the browser among them; `tokens/` takes 19 s.
- **Of the fast checks, the parts that this change can turn red, each alone:** green. golangci-lint on `tokens/`, 0 issues; the generated files; the formats of JSON and of Python; the licences; the parity of `CLAUDE.md` and `AGENTS.md`; `lint:commits` on the whole history.
- **Not run here: `task check` whole, and `task test:unit` of the whole repository.** The manager session runs them once, on the commits of four works together, before the push.
- Nothing of this change waits for a long test.

## Verified

- **The approved drawings:** `same.py` of the design, with the seven names taken from the sheet of this tree: 0 of 46 pictures differ.
- **Together with the styles:** the change stands on them; the tests of the whole module are green, those of `fonts/` in the real worktree too, which the design could not run.
- The weight of each name on the approved pages: 500 at rest, 600 once chosen, computed by the pinned browser. On the signed page "Choose the run to compare" of the type, each run opens a text of its own, and its name is a heading of 24 px.
- The Figma file, read only, on the same day, for the design: it says nothing of the thickness of a line.

Not verified: anything with people; the new values on paper, on a slide and on a cover, but by their arithmetic; a second browser.

## Way back

`git revert` of the commit, alone: no page reads the names. The words of `type.name` go back to those of the styles.

## Independent critique

- Level: normal, because the command names one critic, and nothing is published.
- Critic: `.claude/agents/critic.md`.
- Count: 5 findings: 5 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 182,475 tokens, 4.3 minutes.
- The brief and the reply: `2026-12-29-implementation-space-lines-and-distances/critique.md`. **No critic read the five fixes.** The critic could not run the browser tests in its copy: they are in "Checks".
- It read the six fixes of the design, which nobody had: four held, and two in part, mended here as findings 2, 3 and 4.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: `type.name` and `type.heading` both claimed the name of a row. Mended in another way: `type.name` says when a name is a heading, and `type.heading` keeps "or of a row" | the user signed that row: `product.png` of `.ai-docs/reports/systems/2026-12-24-type-foundations.md`, where the name of each run is a heading over its text | `bar:` the line proposed below; its case is this pair, green in every test |
| 2 | Accepted: `color.surface.pressed` loses the row, in the words of the approved design | ADR 0142; both descriptions, one under the other | `bar:` the same line. The design had said "no fourth" after a search for one idea |
| 3 | Accepted: "the core against the page and the plate of a figure" | `contrast.json`, the pair of `color.mark.node` | |
| 4 | Accepted: both faults are refused | "readme: media of a group" and "changelog: media of a line" of `source/faults.py` | |
| 5 | Accepted: "Beside them, the box of a choice" | the resolver document | |

**One line proposed,** which waits for the yes of the user. In `.claude/skills/revisiona/checklist.md`, "Design system", after the line on the description of a token in every medium: "Two descriptions never claim the same thing: each one written or changed is read beside every other that has its noun." It would have caught findings 1 and 2, and finding 1 of the design.

## Sources

- The design, its critique and its folder; the system design it comes from; ADRs 0011, 0088, 0132, 0142, 0144 and 0150; the principles and the checklist.
- The pages of the approved design, and the signed pages of the type, in this repository.
- Tools, as pinned: Go 1.27.5, golangci-lint 2.16.0, Chrome Headless Shell 159.0.8154.112. Node 22.22.1, Python 3.14 with Pillow, and ruff for the format of the scripts, from the machine.
