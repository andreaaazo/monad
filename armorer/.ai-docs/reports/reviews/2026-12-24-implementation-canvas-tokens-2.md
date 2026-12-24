<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of canvas tokens, fixes, 2026-12-24

- Skill: /implementa
- Commit: written on `ae8d1fa0`, in the worktree `.claude/worktrees/canvas-tokens`.
- Answers: `.ai-docs/reports/reviews/2026-12-24-canvas-tokens.md`, "ready with fixes", findings 1 to 8.

## Agreed

- Findings 1 to 8 of that review, with its `source/fixes.diff`.
- Finding 9 was for `/consegna`. The manager session, on the user's delegation, asked to bring the default branch in now, if the rules allow it. They do: ADR 0017 has `/consegna` merge it, and forbids no earlier merge. `/consegna` still fetches and merges what comes after.
- Level: full, because a run that fixes the findings of a review has at least its level.

## Points

| Point | State | Door | Proof |
| --- | --- | --- | --- |
| 1, the README on the space beside the column | done | two-way | read against the three signed drawings |
| 2, the choices in the changelog read both ways, by heading and by release | done, and wider than the diff: below | two-way | the seven faults of the review: two refused before, all seven now |
| 3, the README on the node and its ring | done | two-way | read against the words of `mark.node` |
| 4, a renamed medium is an exception to "one file" | done, in the doc | two-way | none: words, and the test stays as strict as it was |
| 5, what the generator refuses and what it drops | done, in two docs | two-way | the two cases were run in the review |
| 6, the sums of the README among what no test holds | done, in the doc | two-way | none: words |
| 7, the sides of a measure, and a view in a name | done | two-way | six new refused names, all taken on `fe93b72e` |
| 8, a group of two types | done, in the doc | two-way | none: words |
| 9, the default branch | done: `ae8d1fa0` merges `4628cd79`, which holds #264 and #265 | two-way | one conflict, in `.ai-docs/topics/design/space.md` |

Files: `README.md`, `tokens/tokens_test.go`, `.ai-docs/code/cmd.md`, `.ai-docs/code/tokens.md` and `.ai-docs/code/tokens/tests.md`. No token, no value and no generated file changes. No new decision, so no new ADR.

**The text that conflicted** keeps what both sides mean: the reader of a line is built, so the signed files load; `medium` is built but for `narrow`; what a new group must bring is in the doc of the tokens; and where the second increment starts from.

**Where it differs from `source/fixes.diff`:** its test did not yet read the choices as the names are read. The author tried near faults on it, and six passed:

- a value with a digit, with a capital, or of two words, and a choice with a hyphen: the test read small letters alone;
- a value that does not exist, or of another choice, under "Changed", "Fixed" or any other heading.

Now `TestChangelogSpeaksOfNamesThatStand` reads the choices too, anything in backticks with no dot is a value, and `TestNewestReleaseSaysWhichChoicesStand` tries the reader on a changelog of its own, with a removal in it.

**The old check and the new one, on the same faults:**

| Faults | Before | Now |
| --- | --- | --- |
| the seven of the review on the changelog | 2 refused | 7 refused |
| 116 of the first implementation, all but those of the values | 114 refused | the same 114 |
| the near ones of `source/near.py`, 39 | not run | 37 refused |

- The two of the 116 that pass are known: a sentence of the changelog, and the name of the document. The faults of the values were not run again: nothing that reads a value changed.
- The two near ones that pass are in the doc, for the review.
- To run the near ones, from `armorer/`; `source/near.txt` holds what they gave:

  ```sh
  mise exec -- /usr/bin/python3 -I .ai-docs/reports/reviews/2026-12-24-implementation-canvas-tokens-2/source/near.py .
  ```

## Mutation trial

A subagent with an empty context, on its own copy: six faults of its own choice. **All six survived.** Three are caught now.

| # | Fault | First result | Now |
| --- | --- | --- | --- |
| M1 | "The choice `context`." under "Removed", with no value | survived | no test: the doc says so |
| M2 | a value added on a second line with no indent | survived | caught, `TestChangelogNamesTheChoices` |
| M3 | the theme `dark` names the file of `light` before its own | survived | no test: an open point |
| M4 | the colour of the node written again in the file of a slide, with other words | survived | no test: an open point |
| M5 | the test of the other headings no longer reads the choices | survived | caught, `TestChangelogSpeaksOfNamesThatStand` |
| M6 | the name of a colour may hold a theme | survived | caught, `TestRoleNamesFollowTheGrammar` |

## Surface

None.

## Rollout

- By the merge. No release, no deployment, no product. No generated file changes.
- The check of the owner, in `armorer/`: `task test:unit` passes.
- Signal to go back: that test red on a changelog that is right.

## Checks

- The fast checks, on the merged tree: exit 0, on the whole repository.
- The unit tests, `task test:unit`: exit 0, 8 packages, the browser included.
- Only CI shows: the browser on the runner, and the commit messages and the title, which `/consegna` checks first.

## Verified

- The merge changes nothing of this work in the code: the reader of #264 and the refusal of a view stand in different files, and all the tests pass.
- `CHANGELOG.md` as it is passes, and so do a value that stands named under "Fixed", and one added again in a newer release.

Not verified:

- The words of the README by a reader outside the project.
- A real second release: there is none yet. The later ones are those of the seeded changelogs.
- The merge with `7fdce713`, the colour of the step, still in review. If it enters first, `CHANGELOG.md` and four more docs conflict, and the measures of contrast are 2232, not 2184.

## Way back

- Revert the commit: the tests of `fe93b72e` come back, with their fault, and the README with its wrong sentence.

## Independent critique

- Level: full, because the review it answers was.
- Critic: none in this run: at the full level the critics are those of `/revisiona`, and a run that makes the fixes of a review "ready with fixes" asks no new one (ADR 0016).
- Trials: one mutation trial, 6 faults: 6 survived. All 6 accepted: 3 caught now, 1 left to the review by the doc, 2 written as an open point. Cost: 107,550 tokens, 4.8 minutes.
- The brief and the reply, word for word but for the paths of the machine: `.ai-docs/reports/reviews/2026-12-24-implementation-canvas-tokens-2/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 | Accepted, important, left to the review by the doc | run again: it passes. A test that refused an entry with no value would refuse a right sentence too. On the day a choice goes, the line alone is not enough: its values still stand in the older release, and the test asks for each | `work:` the one line that a whole choice needs, on the day it goes |
| M2 | Accepted, important, fixed | run again: survived, then caught. An entry now goes on to the next item or heading | `held:` `.claude/skills/implementa/SKILL.md`: "one input of the size, place and kind it meets in real use". The next rung is a test: the line with no indent in the changelog of the test |
| M3 | Accepted, minor, an open point | run again: it passes, also with a role taken out of the dark file, which alone fails seven tests. It was so before this work, and no finding asks for it | |
| M4 | Accepted, minor, an open point | run again: it passes. The colour is the same, so what is seen does not change. No finding asks for it | |
| M5 | Accepted, important, fixed | run again: survived, then caught. The reader is now inside the function that the test tries on its own changelog | `held:` the same file: "change or delete alone each value, condition and message". The author had left it as a fault that no test can hold, and was wrong. The next rung is a test: `choice.h.i` |
| M6 | Accepted, minor, fixed | run again: survived, then caught | |
| The two sentences called false | Accepted, fixed | the doc now says where an entry ends, and what is not read | |

### Rebuttal

None: nothing was rejected.

## Sources

Read on 2026-12-24:

- The review, its diff and its faults; the principles, the checklist, and the docs of the paths it touches; ADRs 0016, 0017 and 0078.
- The default branch at `4628cd79`.
- Tools: Go 1.27.5 and golangci-lint 2.16.0, as pinned; git; Python of the machine for the faults.
