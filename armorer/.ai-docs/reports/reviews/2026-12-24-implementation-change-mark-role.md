<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the change mark role, 2026-12-24

- Skill: /implementa
- Commit: written on `d33ba74`, in the worktree `.claude/worktrees/change-mark-role`.
- Answers: `.ai-docs/reports/reviews/2026-12-24-design-change-mark-role.md`, "ready with fixes", findings 1, 3, 5, 6 and 7.

## Agreed

- `.ai-docs/reports/designs/2026-12-24-change-mark-role.md`, its one increment, with the fixes of its review.
- What both call ADR 0047 is ADR 0061: the default branch had taken the number.
- Level: full, because it adds a published token.

## Points

| Point | State | Door | Proof |
| --- | --- | --- | --- |
| `color.mark.change`, in light and in dark | done | one-way from 1.0.0, signed in ADR 0061 | without it nine tests fail, the browser with the red of a missing role |
| The wider words of `color.border.structure` | done | one-way from 1.0.0, signed in ADR 0061 | equal in both themes to the sentence of the ADR, compared by a command; no test, as the user decided |
| The rule of the role on three grounds, and pressed for structure | done | two-way | `TestPairsAreTheSignedOnes` failed before the data |
| The two signed tables | done | two-way | the 18 values worked out again with the Python of the design, not with our Go |
| The changelog: the name, and "Changed" | done | two-way | `TestChangelogNamesTheRoles` |
| Finding 1: a line under "Changed" does not say that a name stands | done | two-way | structure taken out of "Added" passed in the review, and fails now |
| Finding 3: the words compared by path | done | two-way | a role missing in light no longer stops the program: eight tests fail, and the role is named |
| Finding 5: every generated file that changes | done | two-way | only `armorer.css` changes, by two lines |
| Finding 6: the words read by the review | done | | the first row of "Rollout" |
| Finding 7: `.ai-docs/topics/colour.md` | done, one part changed | two-way | below |
| `TestChangelogChangesOnlyNamesItAdds` | done, added by the user in this run | two-way | "To decide" |

Files: `tokens/tokens_test.go`, `tokens/contrast_test.go`, `tokens/theme/`, `tokens/contrast.json`, `tokens/generated/armorer.css`, `CHANGELOG.md`; the docs of `tokens`, `internal/css` and `internal/contrast`, `topics/colour.md` and `topics/design/motion.md`. No new decision, so no new ADR.

Where it differs from what was agreed:

- **Finding 7 names the wrong report.** `2026-12-24-motion-foundations-2.md` holds 10 of the 12 new values: structure on pressed is there in light alone. All 12 are in `2026-12-24-motion-foundations.md`, so the doc names that one.
- **Finding 4 is an open point of `motion.md`,** for the increment that draws the lines: only the review said it.

## Mutation trial

A subagent, on its own copy: six faults, every changed sentence and every changed number. Each survivor was run again here.

| # | Fault | First result | Now |
| --- | --- | --- | --- |
| f1 | the role as an alias of the ink of the text | caught | caught |
| f2 | the old words of structure in both themes | survived | no test: the review reads them, as the user decided |
| f3 | structure taken out of "Added" | caught | caught |
| f4 | a wrong name under "Changed" | survived | caught, `TestChangelogChangesOnlyNamesItAdds` |
| f5 | a test that compares the words of light with themselves | survived | no test holds a test: see the verdict |
| f6 | structure without pressed in its rule | caught | caught |

The faults of the author, beside it:

- The 33 of the review, run again with its script: 27 refused, six pass. The six are those its report leaves to the review.
- 30 more, `source/faults.py`, with what it said in `source/faults.txt`: 26 refused. It runs as the one of the review:

  ```sh
  /usr/bin/python3 -I faults.py <a copy of armorer/> <an empty folder>
  ```

- The four that pass:
  - f5, above;
  - any heading in C read as "Changed": the format has no other one;
  - a release that starts as "Changed": no name stands before the first heading, and no test asked it before;
  - Flux Blue lightened with pressed in no rule: it shows why the rule needs that ground. With the ground, `TestPairsHold` refuses it.

## Surface

None.

## Rollout

- By the merge. No release, no deployment, no product. A page linked to the older sheet has no `--color-mark-change`; none asks for it.
- The checks of the owner, in `armorer/`, each run here:
  - `jq -r '.color.mark.change."$description", .color.border.structure."$description"' tokens/theme/light.tokens.json` gives the two sentences of ADR 0061 and of the design;
  - `git grep -c -e '--color-mark-change' -- tokens/generated/armorer.css` says 2;
  - `task test:unit` passes.
- Signal to go back: the gate of CI red on `main` for these files.
- **The open works on `tokens/`,** each merged with this one in a scratch copy: conflicts in the docs alone. The tests pass with the orders of the roles and with one ink in print. With the views in JSON, whoever comes second runs `task generate`, then they pass.

## Checks

- The fast checks: exit 0, on the whole repository.
- The unit tests, `task test:unit`: exit 0, eight packages, the browser included.
- The title `feat(armorer): add the colour of the line that marks a change`: accepted by `task lint:title`.
- Only CI shows: the browser on the runner, and the root `task test:unit` with every module in it.

## Verified

- The Figma file *Personal Brand → Main*, its two pages whole but for the old Brand Book, agrees with the change. Flux Blue expresses "structure, connectivity, computational depth and controlled motion"; `596:861` asks a motion to show a change. No value comes from the file.
- Keep a Changelog 1.1.0, as served: "Changed for changes in existing functionality".
- The counts of the docs: 38 rules, 93 rows, 546 measures, 31 roles, 30 for Brand, 210 of 273 without the rounding. Counted by the author and by the trial.

Not verified:

- The lines on a page: nothing draws them yet. They come with increment 5 of the motion.

## Way back

- Revert the commit: the tree is the one before. Nothing reads the role.

## Independent critique

- Level: full, because it adds a published token.
- Critic: none in this run. `/revisiona` follows, with its two critics.
- Trials: one mutation trial, 6 faults and every changed sentence. Of its three survivors, 1 accepted and now caught, 2 rejected; its one remark on the docs accepted and mended. Cost: 126,664 tokens, 3 minutes.
- The brief and the reply, word for word but for the paths: `.ai-docs/reports/reviews/2026-12-24-implementation-change-mark-role/critique.md`.

### Verdicts

The reply gives no gravity; the one here is the author's.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| f2 | Rejected, minor | run again: it passes. The user decided that the review reads the words, finding 6 of the review; here they were compared with ADR 0061 | |
| f4 | Accepted, important, fixed | run again: it passes with the fix of finding 1, and `TestChangelogNamesTheRoles` refused it before. The author had found it too | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": a check that is moved keeps what it proved before. The next rung, a test, is here |
| f5 | Rejected, minor | run again: it passes. It is a fault in the test, not in what it holds: with the test as it stands, words changed in one theme are refused | |
| The sentence of `motion.md` | Accepted, minor, fixed | `color.mark.change` and `color.text.primary` have one primitive in each theme, and Brand changes neither | `work:` |

### To decide

- **Does a test refuse a name that is under "Changed" alone?** The fix of finding 1 let a wrong one pass. Recommended: yes, 21 lines, for the reason that finding gave: a test that sees it costs a few lines. **The user: add it.**

### Rebuttal

None: nothing of gravity blocking or important was rejected.

## Sources

Read on 2026-12-24:

- The design and its review, the foundations of the motion, ADRs 0004, 0009, 0011, 0018 and 0061; `tokens/`, `scripts/` and the docs of their paths at `d33ba74`.
- The Figma file, through its MCP server: the texts of Brand Foundations and of Color Specification.
- Keep a Changelog 1.1.0, by `curl`.
- Tools: Go 1.27.5, Chrome headless shell 159.0.8154.112 and golangci-lint 2.16.0, as pinned; Python of the machine for the values and the faults.
