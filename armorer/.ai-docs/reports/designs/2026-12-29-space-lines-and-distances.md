<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the lines and the small distances, 2026-12-29

- Skill: /progetta
- Commit: `2481a2a8`, main. The inventory and the trials are from `3436a9ef`; after it, main got the reader of the published results, and the draft was applied and tested again on top.
- Designs piece 1 of `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3.md`, "Plan"; ADRs 0142, 0144 and 0150.

## Summary

- **Five new tokens, two new names, and the words of seven others,** in `tokens/`, with their tests, the README and the changelog. Nothing that is drawn today changes.
- The draft is whole and tried: `2026-12-29-space-lines-and-distances/source/draft.patch`. `/implementa` applies it, runs `task generate`, and brings the docs of "Plan" in line.
- Level: normal, one critic, as the command asks. The form was judged at the full level in the system design, and no version is published (ADR 0011).

## Goals

| Goal | How it is told | Result on the draft |
| --- | --- | --- |
| The signed values are in the tokens, in every medium | `TestTokensAreTheSignedOnes`, `TestBrowserGivesTheSignedColorsInEveryCombination` | green |
| A value that leaves its rule is refused, even with its row | four tests, new or longer: "Tests" | 8 faults of 8 caught; three values have no rule: "Pre-mortem", 3 |
| The real tokens give the approved drawings | `same.py`: the 46 pictures of the design drawn again, with these seven names taken from the generated sheet and no longer proposed by hand | 46 of 46 the same; a wrong value of each name is seen |
| Nothing published contradicts a word that this piece publishes | a search of `tokens/`, `docs/`, `README.md` and `CHANGELOG.md` for the doubled line, and for what is chosen, current or under the pointer | the words of three colours say the old rule: choice 3 brings them here |

Questions asked: none. The names, the values and the words were decided in ADRs 0142, 0144 and 0150.

## Non-goals

- The words and the roles of colour (piece 2), but for the three of choice 3; the grid, `alpha`, the veil, the margin (3 to 6). Until piece 2, `color.border.control` still speaks of the rule of a table, which ADR 0148 gives to another colour: it says nothing of a thickness.
- A component. No rule here draws what is held down or what is current.
- The label at 7 px and the foundations: the user signs them, and can take them back until 1.0.0.

## The names, and what each says

The second column is the `$description`, word for word, as the draft writes it. Each new name can be used wrongly in one likely way, written here for the review of a product; the published text holds the `$description` alone.

| Token | What it says to who uses it | A wrong use |
| --- | --- | --- |
| `edge.attention`, was `edge.active` | Where to look now: in front, in focus, open or in error. Also the line of a round mark, which a thinner one would lose between the pixels. | Under the pointer. There the colour of the line changes, and not its thickness. |
| `edge.pressed`, new | What is held down, all round. | Round the tab in use. It stays, so it is `edge.current`. |
| `edge.current`, new | The one that is current, on one side alone. What is only chosen has its tick. | Beside each of three ticked rows. Only the one whose details are open has it. |
| `edge.disabled`, was `edge.off` | What does not answer. Nothing else is dashed. | Round a place to drop files, or a value that is only read. |
| `edge.gap`, new words | The ground left between an edge and the ring of the focus. | Between two buttons. They take a distance, `space.next` or `space.within`. |
| `edge`, the group, new words | The thickness of a line, which says what happens. Its colour is a role of the colours. | |
| `space.within-small`, new | A quarter of a line: the parts of one control. A label and its field, a mark and its word, a menu and the row it is about. | Between two fields, to pack a form. They are two of one kind: `space.next`. |
| `space.within`, new words | Half a line: the parts of one thing. A claim and its proof, a name and its value, an edge and the text it holds, the two sides of the seam. An icon keeps its own gap from its word. | Between a label and its field, as until today. |
| `space.read-row`, new | Above and under the words of a row that is only read. A row that is pressed takes target.least. | In a row that opens its details: the target falls to 36 px. |
| `mark.choice`, new | The width and height of the box, or of the circle, of a choice. | As the whole target: with its word it is one target of `target.least`. |
| `type.strong`, new words | The words a reader looks for inside running text, the name of a part inside a part, and the name of what is chosen. A word that names a state may take its ink. | On a number of the chosen row: it would look like a greater one. |
| `color.action.destructive.pressed`, new words | (…) A line inside its edge, in the ink of its words, tells the state: of edge.rest under the pointer, of edge.pressed while pressed. (the rest stays) | Two lines while pressed, as until today. |
| `color.mark.node`, new words | The one node of a view: it closes a claim with its proof, and marks no choice. (the rest stays) | On the row that is open: it has the line of `edge.current`. |
| `color.surface.raised`, new words | The faces of controls, what is chosen, and the plate of a figure: lighter than the page in light, higher in dark; never under a menu, a dialog or body text. | Under a row while the pointer is on it: it would look chosen. |

| Token | Wide, narrow | A4 | Slide | Cover |
| --- | --- | --- | --- | --- |
| `edge.attention`, `edge.pressed`, `edge.current` | 2, 3 and 4 px | the same | the same | the same |
| `edge.disabled` | `dashed` | the same | the same | the same |
| `space.within-small` | 0.4375 rem | 6.25 px | 14 px | 17.5 px |
| `space.read-row` | 0.25 rem | 3.571 px | 8 px | 10 px |
| `mark.choice` | 1.5 rem | the same: no line in the file of A4 | not for it | not for it |

`edge.rest`, 1 px, and `edge.gap`, 2 px, keep their values. In the style sheet each is `--` and its path with hyphens, as `--edge-attention`: 29 lengths for 24, and the two distances again on paper.

## Choices

Drivers, by weight: 1, a published sentence is true in every medium (principle 9 and the checklist, "Design system"); 2, one place for each value (principle 9); 3, the least to keep (principle 10).

| # | Choice | Why it wins | Runner-up, and why not | Confirmed by |
| --- | --- | --- | --- | --- |
| 1 | `mark.choice` lists its media, `wide`, `narrow` and `sheet`, as `page.*` does; the file of A4 does not write it | the table of the design says "none" on a slide and a cover, and the format cannot say that a token is absent (ADR 0088) | no list, as `target.least`: one line less, but the token would say that a cover has choices. 24 px written again on A4: a second copy of one value | the signed table; `TestTheTokensOfAPageAloneAreNamed` |
| 2 | The rules of `README.md` for a button and a field take `--edge-*` in place of 1 px, 2 px and `dashed`. **The line of what is held down stays out,** and the README says so | a literal where a token exists is a fault of the bar; the drawing is the same, so no form is designed here | the 3 px of `edge.pressed` in `.button:active` too. The approved drawing makes it with `::after`, which an `<input type="submit">`, a `.button` for the README, does not have; an outline would take the place of the ring of the focus. How it is done belongs to the first component | `TestReadmeRulesDrawTheseLinesAlone`; the browser test, for the drawing |
| 3 | The words of three colours come here from piece 2, as the system design wrote them: `color.action.destructive.pressed`, "of edge.rest under the pointer, of edge.pressed while pressed"; `color.mark.node`, which "marks no choice"; `color.surface.raised`, "what is chosen", without the node | on the day `edge.pressed` and `edge.current` are published, "two while pressed" and "the node for the one current choice" say the opposite. The search found no fourth | leave them to piece 2, as its plan has it: whoever reads the list of the roles would draw the node, and whoever reads the edges the bar | `TestDescriptionsNameRolesThatExist`, `TestRolesMeanTheSameInBothThemes`: the names and both themes. A review holds the meaning |
| 4 | The old names have no alias. The changelog has them under "Removed", and says the new ones under "Changed" | no version is published (ADR 0011). The test of the changelog reads every name under "Removed" as gone, so the new ones cannot stand in that line | a `$deprecated` alias: right from 1.0.0, and here two names for nobody | `TestChangelogNamesTheRoles`, `TestChangelogSpeaksOfNamesThatStand` |
| 5 | The comparison with the pictures is a program beside this report, run by hand once, at the end of `/implementa` | the pictures and their pages live in `.ai-docs/`, which no code may name; the Go tests hold the values from then on | a test in CI: it would hold the pages of a design as a product, and they are none | "Tests" |

Each would be wrong if: 1, a canvas drew a choice; 2, a person copied the rules and took a held button for one at rest; 3, piece 2 changed those words again; 4, somebody read the old names, and nobody does (searched in the repository: only Armorer itself).

## Conflicts

- **One pull request, one idea, against no two rules in main** (choice 3): the sentences win. They are about what a line says, the idea of this piece.
- **The README teaches the whole rule, against the form is not designed here** (choice 2): it says what is missing, in the section one reads to copy it.

## Pre-mortem

1. **Somebody reads `edge.pressed`, looks at `.button:active`, and finds no 3 px.** It holds: the README says so beside the rule.
2. **`space.within-small` becomes the distance to pack a page.** Its words say "of one control". No check reads a product: the wrong uses above are for the review of the first one.
3. **A value and its row are changed together, and every test is green.** Tried: it holds for `mark.choice`, `edge.gap` and `edge.current` past 4 px, which no rule ties to anything. A review reads them; the note goes into `.ai-docs/code/tokens/unheld.md`.

## Doors and blast radius

- **Today, two-way:** no version is published, and no product reads the tokens. A revert gives the old names back.
- **From 1.0.0, one-way for each name of the table and for its meaning:** a major version, the old name as an alias for one of them, and a test that it resolves (ADR 0011). The names were decided by the manager session on the user's delegation; the user looks at them at the sign-off of the foundations, before 1.0.0.
- If it is wrong: a page that copied the README rules without the style sheet loses its edges, since a border with an unknown name is dropped whole. It would lose its colours too, today.

## Surface

None: data, words and tests.

## Data and code

None: Armorer has no deployment.

## Tests

All are Go tests of `tokens/`, run by `task test:unit` here and in CI. **What goes red on its own,** with the tokens alone changed: five, as the plan says: `TestTokensAreTheSignedOnes`, `TestRoleNamesFollowTheGrammar`, `TestChangelogNamesTheRoles`, `TestSheetHoldsTheRolesAndTheLengthsAlone`, `TestBrowserGivesTheSignedColorsInEveryCombination`.

| Test | What changes | The fault that turns it red, seen |
| --- | --- | --- |
| `TestALineGrowsByWholePixelsWithWhatHappens` | new: rest, attention, pressed and current grow in this order, by whole px, in every view | pressed 4, current 3, attention 1, rest 1.5, each with its row |
| `TestARowIsAsHighAsWhatItDoes` | new: a line of `type.data` and twice `space.read-row` are 36 px, `target.least` is 44 | 0.3 rem; 2.5 rem; each with its row |
| `TestARowThatIsReadKeepsASeventhOfALineOnEachSide` | new: a seventh of the line in every view, to 0.0005 | 0.3 rem; 3.5 px on A4; each with its row |
| `TestDistancesAreCountedInLines` | `space.within-small` is ¼ | 0.5 rem with its row; the token left out of the file of A4 |
| `TestReadmeRulesDrawTheseLinesAlone` | new: each border and outline of the rules that the README gives, as a literal list | `2px`, `dashed`, `thin` and `0.0625rem` by hand; `--edge-gap` and `--edge-attention` one for the other, both 2 px, which no browser tells apart; a `border-width` more |
| `TestTheTokensOfAPageAloneAreNamed` | takes the place of `TestTheMeasuresOfAResultOnAPageAloneAreNamed`, which read `data.*` alone: every token with a list of media, and no other name | `mark.choice` out of the README or of the changelog; `mark.node`, `layout.margin` or `layout.thing` in; `data.step.thickness` out, which the old one caught |
| `TestTheMarksOfAWindowAreNamed`, exists | nothing: `mark.choice` is no measure of a canvas, and stays out of that sentence | `mark.choice` in it |
| `TestReadmeGivesTheDistancesFromAQuarterOfALineToFour` | was "FromHalfALine": ¼ comes first | the row without it |
| `TestRoleNamesFollowTheGrammar` | the names; `edge.active`, `edge.off`, `space.read`, `space.next-small` and `space.within-large` are refused | `off` taken back into the rule; `edge.active` kept in the tokens |
| `TestTokensAreTheSignedOnes` | the rows | `mark.choice` 1.25 rem; its media without `sheet`; `edge.disabled` dotted |
| words: `TestLengthsMeanTheSameInEachView`, `TestStylesMeanTheSameInEveryView`, `TestRolesMeanTheSameInBothThemes`, `TestDescriptionsNameRolesThatExist`, `TestChangelogSpeaksOfNamesThatStand`, `TestReadmeNamesEachLengthOfTheSheet`, exist | nothing | other words on a slide, on a cover or in dark; a name that is not there; the old name in the changelog; `--edge-current` out of the table |
| `TestBrowserGivesTheSignedColorsInEveryCombination`, exists | nothing: 1 px, 2 px and `dashed` are its literals already | the ring of 3 px; a border of 2; the gap of 1; a solid edge when disabled; the old name in a rule |

46 faults, 43 caught, each by a test of its row, and a copy with no fault green. The three that pass are those of "Pre-mortem", 3. golangci-lint 2.16.0, with the rules of the project: 0 issues.

**The approved drawings.** From the folder of this report, with Python and Pillow, Node 22 and the browser that `mise.toml` pins:

```sh
python3 source/same.py <repo>/armorer <scratch>/drawn --space-within-small --space-read-row --edge-attention --edge-pressed --edge-current --edge-disabled --mark-choice
```

- It wants "0 of 46 pictures differ", and gives it, in half a minute; `-- files-` at the end draws a part alone, and `--edge-pressed=2px` plants a fault. Each of the seven names was given a wrong value: each time the pictures that hold it differed.
- **On a busy machine the board in forced colours is not the same from one run to the next,** on main unchanged too: the box of a choice is now cyan, now white. Three quiet runs gave the kept picture, colour included. So there the program counts a pixel only when one picture has a line and the other the ground, and it found the three faults it was given there. The cause is in the pages of the design, and was not looked for.
- **Not seen in any drawing:** the values of A4, of a slide and of a cover. The Go tests hold them to the line of their medium.

## Plan

One increment, one pull request: `feat(armorer): name what a line says, and the small distances`.

| Files | What each gets |
| --- | --- |
| `tokens/space.tokens.json`, `tokens/mark.tokens.json`, `tokens/type.tokens.json`, `tokens/medium/{sheet,slide,cover}.tokens.json`, `tokens/theme/{light,dark}.tokens.json` | the tables above, and the words of choice 3 |
| `tokens/{space,data,sheet,tokens}_test.go` | "Tests" |
| `README.md`, `CHANGELOG.md` | the names, the rules of a button and a field, what the rules do not draw |
| `tokens/generated/armorer.css`, `tokens/generated/roles.md` | by `task generate`, never by the patch |

All but the last row is `draft.patch`: `git apply` from the root of the repository. Then the docs, in the same change:

- `.ai-docs/code/tokens.md`: the rows of `mark.tokens.json`, of a slide and of a cover ("the four distances"); "The result", where the set `data` has two files, "the data and the node": the second also holds the box of a choice, which is of no result; "The measures", where the style sheet holds "the node and its ring alone"; "The space", where a canvas changes the four `space.*`.
- `.ai-docs/code/tokens/tests.md`: 29 lengths for 24, the new tests, the distances from ¼. `.ai-docs/code/tokens/unheld.md`: the three values that no rule holds, and which use of a line is right.
- `.ai-docs/code/cmd.md`: `mark.choice` beside the two marks that the style sheet writes.
- `.ai-docs/topics/design/space.md`: "Nothing is built", "The tokens" (21 for 16, one of them in `mark.tokens.json`), its edges, and the open point on the rules of the README, of which the states of ADR 0142 are left. `.ai-docs/topics/design/type.md`, row `strong`: the name of what is chosen. `.ai-docs/topics/design.md`, "Densities": the token is built.
- No ADR: the three in force say what is built here, and an ADR on main changes in its status alone.

**Beside the open works,** each merged with the draft in a scratch copy, on 2026-12-29, before that work entered main: `worktree-type-classes` at `c659a6ba`, `worktree-render-command` at `f08c0002`. No conflict, the generated files in line, and the tests of `tokens/`, `docs/`, `cmd/` and `internal/css/` green. The two together were not tried.

## Rollout

Nothing is released: it reaches who reads main. After it, `task check` and `task test:unit` are green, and `same.py` gives 0. To go back, revert the commit.

## To decide

Nothing new. The one-way door of the names, from 1.0.0, is in ADRs 0142, 0144 and 0150, and waits for the sign-off of the foundations by the user.

## Independent critique

- Level: normal, because the command names one critic; the form had two crits at the full level, and nothing is published.
- Critic: `.claude/agents/critic.md`.
- Count: 6 findings: 6 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 176,910 tokens, 41 minutes, a restart of the machine included.
- The brief and the reply: `2026-12-29-space-lines-and-distances/critique.md`. The fixes are in the draft, and every check above is from after them. No critic read them.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: the words of the two colours come here, by the reason of choice 3 | the two descriptions in `tokens/theme/light.tokens.json`, lines 87 and 127, against ADR 0142; a new search of every published text | `held:` `.claude/skills/progetta/SKILL.md`, "each line it makes false is in the plan": the search had read for the doubled line alone. It came back, as in `.ai-docs/reports/designs/2026-12-25-full-palette.md`, row 4 |
| 2 | Accepted: the sentence on a canvas stays as it is today, and its test too; the README says that `mark.choice` is the one `mark.*` that is no measure of a canvas | the entry of `CHANGELOG.md` opens "with one value on a slide", and the token has none there | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": "reads where each name stands: the entry that speaks of it". The next rung, a test, is here |
| 3 | Accepted: the test holds the seven declarations as a list | its four faults planted again: caught | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": "A fixture never gives the value that the fault would give". The next rung, a test, is here |
| 4 | Accepted: the names are compared whole, both ways | `layout.thing` and `layout.margin` planted again: caught | |
| 5 | Accepted: the line of a round mark, and a name and its value, in the changelog | the two descriptions | |
| 6 | Accepted: both places are in "Plan" | the two docs | |

No new proposal for a skill. The line that would have shown finding 1 waits for the yes of the user since 2026-12-25, in the report that its row names: "The plan lists each place that the search found, by file and line, and those it leaves as they are with the reason." This is one more case for it.

## Sources

Read or run on 2026-12-29:

- The approved design and its folder; ADRs 0142, 0144 and 0150 whole, the decision of 0011, and of 0083, 0088, 0092, 0143, 0146 and 0148 the lines on these tokens; `tokens/`, `cmd/generate/`, `docs/`, and their docs.
- The Figma file, read only: Brand Foundations, the five colour cards, the selected direction and its rules. It asks for flat controls, and says nothing of the thickness of a line.
- Go 1.27.5, golangci-lint 2.16.0 and Chrome Headless Shell 159.0.8154.112, which the project pins; Node 22.22.1; Python 3.14 with Pillow; ruff, for the format of `same.py`.

Not verified: anything with people; the new values on paper, on a slide and on a cover, but by their arithmetic; `task check` on the draft, which `/implementa` runs.
