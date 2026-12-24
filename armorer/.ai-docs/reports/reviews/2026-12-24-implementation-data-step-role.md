<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the data step role, 2026-12-24

- Skill: /implementa
- Commit: written on `9d786ccc`, in the worktree `.claude/worktrees/data-step-role`.
- Answers: `.ai-docs/reports/reviews/2026-12-24-design-data-step-role.md`, "ready with fixes", findings 1, 2, 4 and 5.

## Agreed

- `.ai-docs/reports/designs/2026-12-24-data-step-role.md`, its one increment, by "The plan, corrected" of its review.
- What both call ADR 0035 is ADR 0105: the default branch had taken the number.
- Level: full, because it adds a published token.

Terms, as in the design: a *run* is one execution of a measurement; a *level*, the median or the mean that stands for some runs; the *step*, the thin line from one level to another. *Lc* is lightness contrast. A *canvas* is a slide, a cover or a composed page of A4.

## Points

| Point | State | Door | Proof |
| --- | --- | --- | --- |
| `color.data.step`, in light and in dark | done | one-way from 1.0.0, signed in ADR 0105 | without it 12 tests fail, the browser with the red of a missing role |
| Its words | done, one word changed | one-way from 1.0.0, "To decide" | the same in both themes, by a test; what they say, by the review |
| Its rule, on the page and on the raised surface | done | two-way | `TestPairsAreTheSignedOnes` failed before the data |
| The least gap from its runs, Lc 14 | done | two-way | `TestGapsAreTheSignedOnes` and the seeded fault failed before the data |
| The signed rows: one colour, two pairs, one gap | done | two-way | worked out again in Python, not with our Go: 96.83, −96.04 and −96.71 on the page; 102.77, −94.68 and −94.68 on raised; the gap 14.50 in light, 46.90 in dark and in Brand |
| The changelog, "Added" | done | two-way | `TestChangelogNamesTheRoles` |
| The style sheet, by `task generate` | done | two-way | two lines more; `TestGeneratedFilesAreInLine` |
| The docs | done | | "Mutation trial" |
| `recolor`, in `tokens/contrast_test.go` | done, not in the design | two-way | below |

Files: `tokens/theme/`, `tokens/contrast.json`, `tokens/constraints.json`, `tokens/generated/armorer.css`, `CHANGELOG.md`; the tests `tokens_test.go`, `contrast_test.go` and `constraints_test.go`; the docs of `tokens`, `internal/css` and `internal/contrast`; `topics/colour.md`, `topics/design.md`, `topics/icons.md` and `topics/design/data.md`. ADR 0105 holds the decision, so no new ADR.

Where it differs from what was agreed:

- **The words say "on a web page", and no longer "on a page".**
  - It corrects the words that the review signed (its 1a). Decided by the session `manager-sessioni-claude`, on the user's delegation.
  - Why: in the words of the tokens a page of A4 is a page too. `armorer.resolver.json` describes `sheet` as "a page of A4 or a web page that is printed". By ADR 0064 a page of A4 is a canvas, and a canvas draws the line of a level in `color.border.structure`. Whoever has the token alone would have drawn it wrong: finding 1 of the review, left open for the A4.
  - No colour changes. ADR 0105 keeps "on a page": on the default branch only its status may change.
- **`recolor` is an addition to the design.**
  - A seeded fault changes one token by its name. With the role missing, the agreed test looked up place −1 and stopped the program: 29 to 46 of the 54 tests of the package had ended, other ones at each run.
  - Now it fails with the name of the token, and the 54 end. Kept by the same session: a seeded fault must fail by saying the name, not stop the other tests.
- **`source/step.diff` of the review puts one row in the wrong place.** On a base with the type tokens, the row of `signedRoles` lands above that function, and the package does not compile. It is written where the design says, after `color.data.series.4`. All its other lines are here as they were, but for the word above and the lookup.
- **Two counts of the design were those of another base.** The measures are 1116 in all, and not 1140: 93 in each of the twelve views.
- **`.ai-docs/code/tokens.md` had 299 lines of 300,** so its section "The tests" is now `.ai-docs/code/tokens/tests.md`. Nothing is lost; the open work on the canvases cuts it at the same place.

## Mutation trial

A subagent, on its own copies: six faults and two variants, every changed sentence and every changed number. Each was run again here.

| # | Fault | Result |
| --- | --- | --- |
| 1 | the role as an alias of the ink of the text, the same colours | caught |
| 2 | the gap measured on the raised surface | caught |
| 3 | the words without "on a page", in both themes | survived: the review reads them |
| 3b | the same, in dark alone | caught |
| 4 | the refusal of `recolor` taken out | survived: no test holds a test |
| 5 | the name among the marks of the changelog, not the data | survived: now in the list of what a review reads |
| 6 | the raised surface left out of the rule | caught |
| 6b | the same, with its signed row | survived: a row and its value changed together pass, as the docs say |

The faults of the author, beside it:

- **The 48 of the review,** run again with its script on the final form: 42 caught, six pass. They are the six that its report leaves to a review.
- **28 more,** `source/faults.py`, with what it said in `source/faults.txt`: 24 caught. It runs as the one of the review:

  ```sh
  /usr/bin/python3 -I faults.py <a folder that holds a copy of armorer/> <an empty folder> <the program>
  ```

  "role missing in both, with no guard" names other tests at each run: the panic stops it at another place.
- The four that pass:
  - a least of 14.4 with its signed row: a stricter gap, signed;
  - `recolor` one place short: it would refuse the first token, by its name, and no fault changes that one;
  - "on a page" in both themes: a review reads the words;
  - the name in the words of another line of "Added": the docs already say so.

## Surface

None.

## Rollout

- By the merge. No release, no deployment, no product. Nothing draws the step yet: it comes with increment 4 of the foundations of the data. So nothing seen changes, and no render or crit is due.
- A page linked to an older sheet has no `--color-data-step`: what happens then is an open point of `topics/design/data.md`.
- The checks of the owner, in `armorer/`, each run here:
  - `task test:unit` passes;
  - `git grep -c -e '--color-data-step' -- tokens/generated/armorer.css` says 2;
  - `jq -r '.color.data.step."$description"' tokens/theme/light.tokens.json` gives: "The step from one level to another where the difference holds, the short one that stops at what the rule asks, and, on a web page, the line of a level that no run holds. A level is the median or the mean of the runs it stands for."
- Signal to go back: one of those three, or the gate of CI red on `main` for these files.
- **The open works on `tokens/`,** each joined to this one file by file in a scratch folder; the tests were not run on the result:
  - the resolved views, at `f28e8b47`: no conflict. Whoever comes second runs `task generate`, which writes the step in the views too;
  - the tokens of the canvases, not committed yet: conflicts in `CHANGELOG.md` and in four docs, none in the tokens or the tests. With 24 views the measures become 2232. In `tests.md` the numbers of this change win, and the sentences of that one.

## Checks

- The fast checks: exit 0, on the whole repository.
- The unit tests, `task test:unit`: exit 0, eight packages, the browser included.
- The title `feat(armorer): add the colour of the step`: accepted by `task lint:title`.
- Only CI shows: the browser on the runner, and the root `task test:unit` with every module in it.

## Verified

- The Figma file *Personal Brand → Main*, its two pages whole but for the old Brand Book, agrees with the change. Flux Blue is not for "Default series identification in charts or data visualizations", nor Signal Violet for "Repeated low-priority or supporting elements"; the step is a neutral. No value comes from the file.
- The words of the role against the signed drawings, `.ai-docs/reports/systems/2026-12-24-data-foundations-3/source/`: `src/check.js:349` wants the line of a level in the colour of the step on a web page, `canvas/system.css:36` and `src/check-canvas.js:121` in that of structure on a canvas.
- The counts of the docs: 39 rules, 95 rows, 1116 measures, nine gaps, nine seeded faults, 32 roles, 31 for Brand, 279 pairs, 215 of them changed without the rounding. Counted by the author and by the trial.

Not verified:

- The step on a page: nothing draws it yet.
- How near the step can come to its runs before they melt, between Lc 0 and 14.5: nobody has looked. A step at a lightness of 0.21 passes, at 14.2; one at 0.22 is refused, at 13.9.

## Way back

- Revert the commit: the tree is the one before. Nothing reads the role.

## Independent critique

- Level: full, because it adds a published token.
- Critic: none in this run. `/revisiona` follows, with its two critics.
- Trials: one mutation trial, six faults, two variants and every changed sentence. Of its four survivors, 1 accepted and written in the docs, 3 rejected; its three remarks on the docs accepted and mended. Cost: 165,252 tokens, 3.4 minutes.
- The brief and the reply, word for word but for the paths: `.ai-docs/reports/reviews/2026-12-24-implementation-data-step-role/critique.md`.

### Verdicts

The reply gives no gravity; the one here is the author's.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 3 | Rejected, minor | run again: it passes. The review reads the words, by `tests.md`; reading them here found the word of "To decide" | |
| 4 | Rejected, minor | run again: it passes. It is a fault in a test, not in what the test holds: a missing role is refused with it and without it | |
| 5 | Accepted, minor | run again: it passes. Written in `code/tokens.md`, "The changelog". No test: the categories of that list are for a reader, and nothing reads them | |
| 6b | Rejected, minor | run again: it passes. `tests.md` says that a row and its value changed together pass, as in every signed table | |
| The panic "hid every other test" | Accepted, minor, fixed | its script, run again: 29 to 46 of 54 had ended | |
| "`tests.md` says what each test holds" | Accepted, minor, fixed | the tests of the changelog stay in `code/tokens.md` | |
| The link of `topics/design.md` | Accepted, minor, fixed | the test it names moved | |

### To decide

- **The words of the role, on a page of A4,** one-way from 1.0.0. Recommended: "on a web page". Offered beside it: the signed words, with the fault as an open point. **"On a web page",** decided by the session `manager-sessioni-claude`, on the user's delegation: whoever has the token alone must draw it right.

### Proposal

One line, **waiting for the user's yes**. It is not written in the skill, and it is not refused: the session `manager-sessioni-claude` brings it to the user.

- Where: `.claude/skills/revisiona/checklist.md`, "Tests".
- The text: "A test that looks an entry up by its name says that name when it is missing: a panic stops the program, and hides the tests that had not ended."
- The fault it would have caught: the lookup of the seeded fault, above. It is the second of its class: the first is finding 3 of `.ai-docs/reports/reviews/2026-12-24-design-change-mark-role.md`, and no line of the bar covers it.
- Its case for an evaluation: "role missing in both, with no guard" of `source/faults.py`. `.ai-docs/evals/` has no case of `/revisiona` yet.

### Rebuttal

None: nothing of gravity blocking or important was rejected.

## Sources

Read on 2026-12-24:

- The design and its review; the third round of the foundations of the data, with its sources; ADRs 0024, 0064 and 0105; `tokens/`, `scripts/` and the docs of their paths at `9d786ccc`.
- The Figma file, through its MCP server: the texts of Brand Foundations and of Color Specification, and an image of each.
- The formula of the contrast, by the Python of `.ai-docs/reports/designs/2026-12-24-change-mark-role.md`.
- Tools: Go 1.27.5, Chrome headless shell 159.0.8154.112 and golangci-lint 2.16.0, as pinned; Python of the machine for the values and the faults.
