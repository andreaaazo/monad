<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the colours of a line, 2026-12-30

- Skill: `/implementa`
- Commit: over `81b372ec`, in the worktree `review-line-colours`; the change is the one commit that brings this report.
- Answers: increment 1 of `.ai-docs/reports/designs/2026-12-30-line-colours.md`, with findings 1 to 4 and 8 to 12 of its review, `.ai-docs/reports/reviews/2026-12-30-design-line-colours.md`, "ready with fixes" for this piece.

Words used here. *Lc*: the contrast that APCA gives two colours, 0 for none and about 106 for ink on white. *A gap*: how much stronger than another a colour is, in Lc. *A fault*: a small change made on purpose, to see whether a test fails; one that no test sees *survives*.

## Agreed

- The first piece alone, commit `11f20ba5` of the local branch `feat/dim-disabled-edge`, taken here without the commit under it. The second piece and ADR 0154 stay there. No line of this change speaks for them: `.ai-docs/topics/design/space.md` says that the edge of what does not answer is not built, and that its question is open.
- Level: full, by `.ai-docs/critique.md`: a published token is added.
- Started by the session `manager-sessioni-claude`, on the user's delegation. It decided these things on 2026-12-30:

| Question | Recommended | Answer |
| --- | --- | --- |
| How is a progress bar drawn? | one open line of structure under the part done in ink | the same: "It keeps one meaning for a closed edge on four sides" |
| The gap of 35, or 37 | 35, with its reason, a judgement and no measure | the same |
| The words of `color.border.structure` | the new ones, whole | the same |
| `color.action.primary` is also the accent of a native control and the part done of a progress bar: in its words? Finding A6 | yes | the same |
| `color.text.inverse` is also the icon and the line inside a fill: in its words? Finding B4 | yes | the same |
| How thick is the line of the progress bar? Finding B5 | `--edge-rest` | the same |
| The page loosened ADR 0006 for a line. Findings A1 and B1 | the whole rule again, with what misses it named, and a question for the user | the same. "ADR 0006 is theirs, so nothing in the commit answers it" |

## Points

| # | Point | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| 1 | Done. `color.border.layer.front`, with its three pairs, its gap of 35 and its name in the grammar | `tokens/theme/`, `contrast.json`, `constraints.json` | two-way until 1.0.0, then one-way (ADR 0011) | `TestTokensAreTheSignedOnes`, `TestPairsAreTheSignedOnes`, `TestGapsAreTheSignedOnes`, `TestRoleNamesFollowTheGrammar`, `TestSeededFaultsAreRefused` |
| 2 | Done. The words of eight roles: five of the design, `color.action.primary.hover` of the review, `color.action.primary` and `color.text.inverse` of the critics | `tokens/theme/` | the same | `TestRolesMeanTheSameInBothThemes`, `TestDescriptionsNameRolesThatExist`; the meaning, read |
| 3 | Done. The line inside a filled button is measured on the two fills it stands on, 101.1 to 78.3 | `contrast.json` | two-way | `TestPairsAreTheSignedOnes` |
| 4 | Done. "Lines and edges", and in "Contrast" the whole rule with what misses it | `docs/colour.md` | two-way | `TestThePageOfColorGivesWhatMissesTheLeastContrast`, new; `TestPagesNameTokensThatAreThere` |
| 5 | Done. The advice on a progress bar: its form, its two colours, its thickness, and that its ground must be kept in forced colours and on paper | `README.md`, two bullets | two-way | the names, by the tests of the sheet; the advice, seen below |
| 6 | Done. The changelog, the generated files, the docs of each path | `CHANGELOG.md`, `tokens/generated/`, `.ai-docs/` | none | `TestChangelogNamesTheRoles`, `task generate:check` |

**What differs from the draft and from the review:**

- **"Contrast" of `docs/colour.md`.** The draft asked Lc 45 "against the surface beside them", and finding 3 of the review kept it for a line and an edge. Both loosen ADR 0006, which is of the user. The page asks 45 against what is next to them, and says where a line has less today.
- **There are three such lines, not two.** The critics named the edge in front and the line of a progress bar. The line of zero under a run has the same, since the charts: 24.2 in light and 0 in dark, for a single series. The question to the user, in "Open points" of `space.md`, has all three, with the advice, yes, and what a no costs.
- The words of `color.border.structure` are given once: the table of `docs/colour.md` and the reason in `contrast.json` send to them, and no longer copy half of the list.
- The 35: the review said "two steps stronger", which is right, since the round of the neutrals is 0.01. The numbers are in `.ai-docs/code/tokens.md`: 36.5, then 35.1.

**No ADR.** The form of a progress bar follows ADR 0148 and is undone with one commit: it is in `.ai-docs/topics/design/space.md`, with its reason.

**Each test was seen to fail,** with one file put back as it was before the change:

| File put back | Red |
| --- | --- |
| the two themes and what is generated from them | twelve tests, `TestTokensAreTheSignedOnes` and `TestPairsHold` among them |
| `contrast.json` | `TestPairsAreTheSignedOnes`, `TestEveryRoleHasPair` |
| `constraints.json` | `TestGapsAreTheSignedOnes`, `TestSeededFaultsAreRefused` |
| `tokens/generated/` alone | five, `TestGeneratedFilesAreInLine` among them |
| `CHANGELOG.md` | `TestChangelogNamesTheRoles` |
| `docs/colour.md` | `TestThePageOfColorGivesWhatMissesTheLeastContrast` |
| `README.md` | none: only words change there, and `.ai-docs/code/tokens/unheld.md` names them |

The new test of the page refuses each of its three numbers changed by a tenth or by one, the two of the bar swapped, another colour of the line in dark, and says which role is missing. A condition of its first form, which left the paper out, could go with the test green: it is gone.

## The faults

`source/mutate.py`, in the folder beside this report, lists from the difference each value, ground, name and sentence that the change adds, and changes one alone in a copy.

| What | Faults | Caught by |
| --- | --- | --- |
| The two rules of `contrast.json`: left out, a ground less or more, another ink | 13 | `TestPairsAreTheSignedOnes`, all |
| The gap: left out, 0, 34, 34.9, 35.1, 36, 38, on another ground, swapped, with another role | 11 | `TestGapsAreTheSignedOnes`, all; nine by `TestSeededFaultsAreRefused` too |
| The new role: the step beside its own, darker and lighter, the grey of a control, no role, in each theme | 8 | `TestTokensAreTheSignedOnes`; with no role in one theme the generator stops |
| The grammar of a name | 3 | `TestRoleNamesFollowTheGrammar` |
| The words of a role: other in one theme, or a name in them misspelt in both | 21 | `TestRolesMeanTheSameInBothThemes`, `TestDescriptionsNameRolesThatExist` |
| Each name written in `README.md`, `CHANGELOG.md` and `docs/colour.md`, misspelt | 24 | the tests of the names of each file |

**80 faults, 80 caught;** a copy with none is green. No test sees the meaning of the words: "Mutation trial", M1, M4 and M5.

## Mutation trial

By a subagent, letter M, on six faults of its own choice.

| # | Fault | Result |
| --- | --- | --- |
| M1 | `edge.rest` and `edge.pressed` swapped in the words of `color.action.primary.pressed`, in both themes | survives, accepted: the meaning of a role changed in both themes is in `unheld.md` |
| M2 | the ordinal after the state in the grammar of a name | survived; closed: `color.border.layer.front.1` is refused, and the fault planted again turns `TestRoleNamesFollowTheGrammar` red |
| M3 | the two classes named for forced colours and for paper swapped in `README.md` | survived; closed: the sentence names no class, and sends to the two sections that hold the rules |
| M4 | the two roles swapped in "Lines and edges" | survives, accepted: a rule turned round is in "What no test holds" of `.ai-docs/code/docs.md` |
| M5 | a line of the changelog left out, on the new words of a role | survives, accepted: a test sees one state of the files, and cannot know that a meaning changed |
| M6 | the new role left out of the block of Brand in the style sheet | four tests |

## What is seen

- **The approved drawings:** `same.py` of the design, with `--color-border-layer-front` taken from the sheet of this tree: 0 of 46 pictures differ. With the grey of a control in its place, the picture of an open menu differs.
- **No rule of `README.md` draws another thing.** Its advice on a progress bar does: `progress-bar-in-a-window-in-forced-colours-and-on-paper.png`, looked at, at scale 1.
  - In a window, in light, dark and Brand, it reads as a scale with a part done.
  - In forced colours, and on paper but in Brand, the part done goes away unless it is kept: with the two rules of the next sections it stays. The closed grey box of before lost it too. The bullet says so now.
  - Beside a button, and beside the two closed forms: `progress-bar-in-three-forms.png` of the review.

## Surface

None: data, words and tests.

## Rollout

- It reaches who reads main with the push. Nothing is released, and no product reads it.
- After it, from `armorer/`: `task generate:check` shows no difference, and `task test:unit` is green.
- The signal to go back: CI red on the default branch, or a picture of the design that `same.py` finds changed.

## Checks

- **The unit tests of Armorer, on the last tree, over `81b372ec`:** green, its fifteen packages, `fonts/` and those that open the browser among them.
- **Of the fast checks, the parts that this change can turn red, each alone:** green. The check of Go of the module, 0 issues; `task check` of `armorer/`; the formats and the lint of JSON, of Python and of JavaScript; the licences; the parity of `CLAUDE.md` and `AGENTS.md`; `lint:commits` on the whole history; the numbers of the ADRs, each once.
- **Not run here:** `task check` and `task test:unit` of the whole repository. The manager session runs them before the push, and CI after it.
- Nothing of this change waits for a long test.

## Verified

- The counts that the docs give, by a script: 44 rules, 112 signed rows, ten gaps, fifteen seeded faults, 33 roles.
- Each description and each reason that speaks of a line, of an edge, of a progress bar, of an icon or of what stands inside a fill, read one under the other: none claims what another denies.
- The Figma file, read only, on the same day for the review: Flux Blue is for structure, and nothing there speaks of a progress bar or of a layer.

Not verified: anything with people; the picture at scale 2; a second browser; the two layers one over the other, since no component draws them.

## Way back

`git revert` of the commit, alone. No page of Armorer reads the new role yet, and the words go back to those of before.

## Independent critique

- Level: full, because a published token is added.
- Critic: `.claude/agents/critic.md`, twice, with an empty context, neither of which had read the design before: A with the first half of the checklist, B with the second. Then the mutation trial, above.
- Count A: 7 findings: 7 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 173,352 tokens, 3.4 minutes.
- Count B: 8 findings: 8 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 201,088 tokens, 5.2 minutes.
- Trial M: 148,700 tokens, 4.0 minutes.
- The briefs and the replies, word for word: `.ai-docs/reports/reviews/2026-12-30-implementation-line-colours/critique.md`. **No critic read the fixes.**
- Both checked, last, that the nine corrections of the review are there.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1, B1 | Accepted, important: the page loosened a rule of the user, in words that this author had proposed in the review. Mended, and the question is the user's | ADR 0006, line 49: "against each adjacent colour"; the numbers, measured again | `held:` `CLAUDE.md`: "Decided by: user" stands until the user changes it |
| A2 | Accepted: "two steps of 0.01", with 36.5 and 35.1 | measured again; `.ai-docs/code/tokens/rules.md`: "a role that names a step is what makes it" | |
| A3, B8 | Accepted: four tokens, not five | the table "The words" of the third design against `tokens/` | |
| A4 | Accepted: the four colours of piece 1 are named again | the paragraph of before | |
| A5 | Accepted: both lists send to the role | the three lists, one under the other | |
| A6 | Accepted, its words decided | the description, read | |
| A7, B7 | Accepted: `bar.py` makes the whole picture | run: the same picture | |
| B2 | Accepted, with A1 | measured again: 38.3 and 42.9 | |
| B3 | Accepted: `mutate.py` takes the commit before the change, and refuses one with no difference | run both ways | |
| B4 | Accepted, its words decided | the description, read | |
| B5 | Accepted, decided | the bullet, read | |
| B6 | Accepted: the window under its menu and the window behind are on the page | ADR 0143 | |

No line of a bar is proposed here. The two of the review wait for the user, and the first of them, on two sentences that claim opposite things, speaks of A5 and B4 too.

### Rebuttal

None: no finding was rejected.

## Sources

Read or run on 2026-12-30:

- The design, its folder and its review; ADRs 0006, 0011, 0013, 0061, 0143, 0146 and 0148; the principles and the checklist; the docs of each path.
- Tools, as pinned: Go 1.27.5, golangci-lint through `tools/checks/scripts/go/check`, Chrome Headless Shell 159.0.8154.112. Node 22.22.1, Python 3 with Pillow and `pdftoppm`, from the machine.
