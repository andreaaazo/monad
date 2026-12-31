<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of six names and of what a version promises, 2026-12-31

- Skill: /implementa
- Commits: `feat(armorer): give six names the word for what they are for`, then `docs(armorer): say what a version promises`, on the branch `worktree-armorer-names-and-promise`.
- Answers: findings 4, 5, 6, 8, 9 and 10 of `.ai-docs/reports/reviews/2026-12-30-published-names.md`, and increment 2 of `.ai-docs/reports/designs/2026-12-30-what-a-version-promises.md`. Increment 3 comes with the first release after 1.0.0.
- **The user decided both in person, 2026-12-31:** the six names, the names that stay, the list of what a version promises, and the confirmations of ADR 0170. What this run asked was answered by the manager session on the user's delegation, below.

A *fault* is a small change made on purpose, to see whether a test fails.

## Agreed

- Six names change, and no old one is left, since nothing is released (ADR 0169). The three classes of a claim, `color.data.series` and `window.seam` stay.
- `README.md` says what a version promises, in the words of choice 6 of the design, and `docs/web.md` and `docs/program.md` send there (ADR 0170). ADR 0162 wins on one line of ADR 0011 and on one of ADR 0038.
- Level: full, because a published token is renamed and a one-way door gets its text (`.ai-docs/critique.md`). The two critics are those of `/revisiona`, run in the same session once the work stands on the other two of the day.

## Points

| # | Point | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| 1 | Done. The six names in the data, with the words that say their use | `tokens/*.tokens.json`, `tokens/contrast.json` | two-way until 1.0.0 | 31 tests red with the new tests on the old data, each on its name; `TestTokensAreTheSignedOnes`, `TestRoleNamesFollowTheGrammar`, which refuses `edge.gap` and `motion.line.width` too |
| 2 | Done. The generated files, the pages, the three pages to copy | `tokens/generated/`, `README.md`, `docs/` | two-way until 1.0.0 | the style sheet, the views and the three pages are the old ones byte for byte with the names replaced (compared by a script) |
| 3 | Done. The changelog: the six under "Changed", each with its reason, the old ones under "Removed" | `CHANGELOG.md` | two-way | `TestChangelogNamesTheRoles`, `TestChangelogSpeaksOfNamesThatStand` |
| 4 | Done. "What a version promises", and the two pages that send there. "It may still change" of the views is gone, and so is what item 5 of "What comes next" asked | `README.md`, `docs/web.md`, `docs/program.md`, `CHANGELOG.md` | **one-way with 1.0.0**, which the user signs | `docs/promise_test.go`, `TestTheReadmeNamesTheRolesThatCannotChangeTheirName`, `TestThePageOfAProgramTellsWhatTheFileCannot` |
| 5 | Done. The confirmations: the status of ADRs 0118, 0131, 0133, 0135, 0150 and 0162, the open points that they close, and those that they leave | `.ai-docs/` | none | read |

**The section has the confirmed text and no other word.** Its first writing added three sentences and an item on the layers; the review took them away (`.ai-docs/reports/reviews/2026-12-31-names-and-promise.md`, finding 4). One of them is a question for the user, below.

**In the same change, for the names:** the description of `color.action.destructive` starts with "Only inside a confirmation, or while pressed", since the new name invites that fill on any button; the group `edge` says "how a line at an edge is drawn", since it holds a style and a distance beside the thicknesses.

## Mutation trial

By a subagent, six faults, on what the author would not think of. With no fault its copy was green.

| # | Fault | Then | Now |
| --- | --- | --- | --- |
| M1 | the words of `layout.claim` changed on one canvas alone | `TestMeasuresMeanTheSameOnEachCanvas` | the same |
| M2 | in `docs/cover.md`, the first cells of two rows of its measures change places | survived | accepted: they are words, and `.ai-docs/code/docs/cover-and-sheet.md` now names them. The table was so before this work |
| M3 | in `docs/space.md`, the destructive fill "where it starts a removal", for "confirms" | survived | accepted: words, named already in `unheld.md`. The description of the token says it right, and first |
| M4 | the list leaves out `fonts/fonts.css`, which the item on the families still names | survived | `TestAVersionNamesOnEachSideWhatTheUserSigned`, which holds each name as many times as it stands there |
| M5 | the three final names said to be able to change, "unlike" for "and neither can" | survived | `TestTheReadmeNamesTheRolesThatCannotChangeTheirName`, which reads the sentence around them |
| M6 | the list leaves out "and the classes" | survived | accepted: `unheld.md` names it among the items with no name to compare |

M4 and M5 were planted again, on the tests of the review too, and are red.

## The faults

`source/faults.py`, in the folder of this report, lists them and plants each alone, in a copy.

- **The six names:** 123 faults. Each place that writes a new name got the old one, or a near one (`layout.margin` for `layout.claim`, `edge.attention` for `edge.focus-gap`), alone. 119 are red. The four left are under "Changed" of the changelog, where the old names have to be.
- **One line was held by nothing in the first run:** in "On paper" of `docs/web.md`, the fill whose label misses its contrast. `TestTheWebPageNamesTheFillWhoseLabelMissesOnPaper` holds it to the data now, and was seen to fail on it.
- **The promise:** 79 faults in the section and in the files that it speaks of: each name spoiled or taken away; a layer, an attribute, a choice, an address and a file more, on each side. All red. Four of them passed before the review.
- The words that no name stands in are in `.ai-docs/code/tokens/unheld.md`.

## Surface

None: nothing listens, runs or keeps data.

## Rollout

Nothing is deployed, and no version is published. After the push: the checks of main, green. The signal to go back: `task generate` changes a file.

## Checks

- `task check` of the whole repository and `task test:unit` of `armorer/`: green, over the main of today. `lint:commits` on the whole history and both titles: green. The numbers are in "Checks" of `.ai-docs/reports/reviews/2026-12-31-names-and-promise.md`.
- Left to the push and to CI: the unit tests of the rest of the repository, and the locks.

## Verified

- Each point, by the tests and the faults above; that nothing seen changes, by point 2.
- The Figma file, read only, by the IDs of its pages: nothing in Brand Foundations or in Color Specification bears on these names.
- **Not verified:** what no test holds is in `.ai-docs/code/tokens/unheld.md` and `.ai-docs/code/docs/cover-and-sheet.md`.

## Way back

Revert the two commits, the second first. No product reads a name, and no version is published.

## Decided on the user's delegation

By the manager session, 2026-12-31:

1. `type.name` becomes `type.nameplate`, since the user named the class `.type-nameplate` and one name knows both (ADR 0133). The words of the group `edge` may change.
2. ADR 0135 is confirmed but for its exception to ADR 0011, **which stays a question for the user.**
3. The names of ADR 0161 were not in what the user confirmed: they stay as they are, **and wait for the user before 1.0.0.**
4. The two critics run in this session, on the work already over the other two.

## For the user, before 1.0.0

- The two questions above.
- Three sentences for the promise, word for word in "To decide" of `.ai-docs/reports/reviews/2026-12-31-names-and-promise.md`. The third, on `$extensions`, has to be settled before 1.0.0.
- **The list does not name `tokens/extensions.schema.json`,** the schema of the five members of a style that the Design Tokens format lacks. So by its last part that file may change in any version, while ADR 0123 calls its members a one-way door. One of the two gives way when the user answers on ADR 0123.

## Independent critique

- By `/revisiona`, in the same session, with two critics: 22 findings, four important, all accepted. `.ai-docs/reports/reviews/2026-12-31-names-and-promise.md`.

## Sources

- The reports and the ADRs named above; ADRs 0011, 0013, 0038, 0059, 0065, 0092, 0093, 0105, 0142.
- Go 1.27.5; `chrome-headless-shell` 159.0.8154.112; the linters that the repository pins.
