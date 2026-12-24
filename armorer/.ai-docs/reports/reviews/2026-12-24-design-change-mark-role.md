<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of design-change-mark-role, 2026-12-24

- Skill: /revisiona
- Commit: `28b9757` in the worktree `.claude/worktrees/motion-landscape`; the default branch read at `6998090`.
- Reviews: `.ai-docs/reports/designs/2026-12-24-change-mark-role.md` ("the design"), with the changes of the same commit to ADRs 0045 to 0047, to `.ai-docs/README.md` and to `.ai-docs/topics/design/motion.md`.

## Verdict

- **Ready with fixes.** Nothing is blocking. Two findings are important: one is settled here, as an open point; the other is a test to tighten, with its code below.
- The plan holds. Applied from the text of the report to a copy, it passes every test, and its contrasts, counts and faults came out the same when run again.
- Level: full, as the design it reads: a published token is added. This is the first review of the work.

## Findings

Gravity by the "Scale of gravity" of the checklist. A *role* is a token that says what a colour is for; *Lc* is lightness contrast, and a line needs 45. "Tried" means on a copy with the plan applied, with Go 1.27.5 and Chrome headless shell 159.0.8154.112.

Where each one is fixed:

| Work | Findings |
| --- | --- |
| The increment, by `/implementa` | 1, 3, 5, 6, 7 |
| Done in this run | 2, 8, 9 |
| Increment 5 of the motion | 4 |

### 1. The new line of the changelog makes a test blind

- **Where:** the design, "Choice 4" and "Tests"; `tokens/tokens_test.go:498`, `namesInRelease`.
- **What breaks:** the test takes a role as named when its name is anywhere outside "Removed". Today, `color.border.structure` taken out of "Added" fails `TestChangelogNamesTheRoles`. With the plan it passes, since the name is also under "Changed". So the list of six faults that pass misses a seventh, and it is one that the plan itself brings.
- **Fix, tried:** a line under "Changed" says nothing about whether a name stands. In `namesInRelease`, `removing := false` becomes `kind := ""`, and:

  ```go
  if strings.HasPrefix(line, "### ") {
      kind = strings.TrimSpace(line)
  }

  if kind == "### Changed" {
      continue
  }

  for _, name := range names.FindAllStringSubmatch(line, -1) {
      standing, known := stands[name[1]]
      stands[name[1]] = kind != "### Removed" && (standing || !known)
  }
  ```

  In `TestNewestReleaseSaysWhichNamesStand`, the release `[1]` gets a line before its `### Removed`, and what it wants stays the same:

  ```go
  "\n### Changed\n\n- `color.a`, `color.e`.\n" +
  ```

- **Proof:** the fault is refused again, and the function of today fails the new line, with `color.e:true`. golangci-lint gives 0 issues.
- **Not chosen:** to list the fault among those for the review, as the critic proposed. A test that sees it costs a few lines (principle 4). `gofmt` puts back the tabs of the code here.
- Gravity: important, since a check weakens in silence. The critic said minor. Sure: reproduced. Found by: critic A.

### 2. The lines round a dialog depend on a ground that nobody measures

- **Where:** the design, "Non-goals", the veil; `.ai-docs/topics/design/motion.md`, "Open points".
- **What breaks:** the new words of structure promise "the lines that stay […] round a dialog". A *veil* is what dims the page behind it. Who designs the dialog reads `motion.md`, which did not say that the veil can take the line under 45, with every test green.

  | Structure on the page, under a veil | 0% | 5% | 10% | 20% |
  | --- | --- | --- | --- | --- |
  | light, a black veil | 56.5 | 49.5 | **42.6** | **29.1** |
  | light, a veil of the colour of the page, as in the trial | 56.5 | 56.5 | 56.5 | 56.5 |
  | dark, a black veil | -52.3 | -52.4 | -52.4 | -52.6 |

- **Fix, made here:** the limit is an open point of `motion.md`, for who designs the dialog. To leave the veil out of this increment is right: no role names it.
- Gravity: important; written as an open point, it no longer stands. Sure: the numbers reproduced, the later failure inferred. Found by: critic A.

### 3. A role missing in light makes a test panic

- **Where:** `tokens/tokens_test.go:224`; the design, "Tests", first row.
- **What breaks:** `TestRolesMeanTheSameInBothThemes` reads the light roles by their place in the dark list. With one fewer it stops the program: "index out of range [65] with length 65". The role is never named, and the tests that had not finished are lost. `TestEveryRoleHasPair`, which the design promises, is absent in the run kept in `source/faults.txt`, present in the next one, and absent in one of six of critic B. The build still fails, and `task generate` refuses first. The panic is older than this work, but the design leans on this test for G2 and does not say it.
- **Fix, tried:** compare by path.

  ```go
  words := func(theme string) map[string]string {
      described := make(map[string]string)
      for _, token := range resolve(t, dtcg.Input{"theme": theme}) {
          described[token.Path] = token.Description
      }

      return described
  }

  light, dark := words("light"), words("dark")
  for path := range light {
      if _, known := dark[path]; !known {
          t.Errorf("%s is in light alone", path)
      }
  }

  for path, description := range dark {
      if got, known := light[path]; !known || got != description {
          t.Errorf("%s is %q in light, %q in dark", path, got, description)
      }
  }
  ```

- **Proof:** the same fault now fails eight tests, and `color.mark.change` is named. It goes with the increment, which relies on the test, and not in a pull request of its own.
- Gravity: minor. Sure: reproduced. Found by: me and critic B.

### 4. A page with the older sheet may still draw the line

- **Where:** the design, "Rollout", "Old and new together".
- **What breaks:** the design says that such a page "draws no line in that colour". It depends on how the line is written, read in the pinned browser on a page with no such property:

  | The CSS | What is drawn |
  | --- | --- |
  | `border-left: 1px solid var(--color-mark-change)` | nothing |
  | `border-left-color: var(--color-mark-change)`, beside a width and a style | a line, in the ink of the text |

  In light the ink of the text is the colour of the role, so a missing role looks right. No page asks for it yet.
- **Fix:** in increment 5, a line that is seen does not prove that the sheet is new. Its test asks who set the value, as the browser test does today: it gives each role a red that no role has.
- Gravity: minor. Sure: reproduced. Found by: both critics.

### 5. The plan names one generated file and fixed counts

- **Where:** the design, "Plan", steps 6 and 7.
- **What breaks:** the open work `worktree-token-views` (`2ec463c`, committed after the design) adds a second generated file with every role, `tokens/generated/armorer.views.json`. If it merges first, the files of the plan leave it out of line. Tried together: no conflict in the code, two tests fail, `TestGeneratedFilesAreInLine` and `TestViewsHoldTheSignedColorsOfTheRolesAlone`; after generating every file, all pass.
- **Fix:** step 6 is "`task generate`, and every file of `tokens/generated/` that changes". The counts of step 7 are steps from the base of that day: one rule, four rows, 24 measures and one role more.
- Gravity: minor, since the tests name it. Sure: reproduced. Found by: me.

### 6. No test holds the words, and the checks of the owner show half of them

- **Where:** the design, "Choice 5" and "Rollout".
- **What breaks:** half of the increment is a meaning. The old words of structure put back in both themes, or the words of the role changed in both, pass every test. The reason given for no test is weak: it calls a test of the words "a copy", yet the design accepts the same copy for the values. The checks after the merge print the words of structure alone.
- **To decide: does a test hold the two signed sentences?** Recommended: no. No description of the 31 is held so today (principle 13), and a change of words shows in the diff. **The user: no, the review reads them.**
- **Fix:** the review of the code compares both sentences with ADR 0047 and with "Plan", step 3. The owner also runs, in `armorer/`:

  ```sh
  jq -r '.color.mark.change."$description"' tokens/theme/light.tokens.json
  ```

- Gravity: minor. Sure: reproduced. Found by: both critics.

### 7. One doc is missing from the plan

- **Where:** `.ai-docs/topics/colour.md:57`: "the 261 pairs measured are in" the third report of the colours.
- **What breaks:** after the increment the signed table holds 273 values, and the 12 new ones are not in that report.
- **Fix:** in step 7, that line also names `.ai-docs/reports/systems/2026-12-24-motion-foundations-2.md` for the 12 of the motion.
- Gravity: minor. Sure: verified. Found by: critic A.

### 8. The faults could not be run again

- **Where:** the design, "Tests": 31 faults, with no list and no script; "and five more" is true only of one form of the rule as text.
- **Fix, made here:** `source/faults.py`, beside this report, holds the 31, two of this review and two controls; `source/faults.txt` is what it said. The 31 give what the design says: 25 are refused, six pass. The text rule of the design changes `use` alone, and fails six tests; with a size and a weight it is well formed, and `TestPairsAreTheSignedOnes` alone refuses it.

  ```sh
  /usr/bin/python3 -I faults.py <a copy of armorer/ with the plan applied> <an empty folder>
  ```

  It takes about 40 seconds. From one run to the next only the row of finding 3 changes. Go and the real folder of the pinned browser come first in `PATH`: the shims of mise do not start outside the repository.
- Gravity: minor. Sure: reproduced. Found by: both critics.

### 9. Two choices have no matrix

- **Where:** the design, "Choice 3" and "Choice 5"; "An argued choice" of `.ai-docs/README.md` asks for one, with the status quo.
- **Fix, made here.** Choice 5 is answered in finding 6. Choice 3, on the drivers of the design:

  | Option | A fault caught early | Essential |
  | --- | --- | --- |
  | Status quo: no rule | none: `TestEveryRoleHasPair` refuses it | |
  | Three grounds, every view (chosen) | a value too faint on any of them, in each view | one rule, three rows |
  | Product and Brand alone, by `when` | not in Evidence | a longer rule |
  | A use of its own for lines of 1 px | the same, until its limit differs | a new use, with no measure behind it |

  The choice stands.
- Gravity: minor. Sure: verified. Found by: critic A.

## Doors

- **The names `color.mark.change` and `--color-mark-change`, and the wider meaning of `color.border.structure`:** one-way from 1.0.0. The plan is there: approved by the user (ADR 0047), a changelog line until 1.0.0, then an alias marked `$deprecated` (ADR 0011), and tests before the merge. What it lacks is said: the reader refuses `$deprecated` today, and ADR 0023 plans it before the first product.
- All the rest is two-way: a revert of one commit, tried by the design.

## Since the last review

No earlier review of this subject. The crit of the foundations, `.ai-docs/reports/crits/2026-12-24-design-systems-motion-foundations.md`, asked in its finding 15 that the colour role go alone, and first: it does.

## Checks

Not applicable: no code changed.

## Independent critique

- Level: full, because the design adds a published token.
- Critic: `.claude/agents/critic.md`, twice: A with the first half of the checklist, B with the second.
- Count A: 7 findings: 7 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 144,861 tokens, 3.1 minutes.
- Count B: 4 findings, 5 rows: 3 accepted, 1 rejected, 1 to decide; 0 withdrawn. Cost: 166,540 tokens, 4.0 minutes.
- Author: two findings, 3 and 5, written down before a reply arrived. The author of the review also wrote the design, in the same session: findings 1 and 2, the two important ones, come from a critic alone.
- The briefs and the replies, word for word: `.ai-docs/reports/reviews/2026-12-24-design-change-mark-role/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 2 | the program of the design with a veil over the grounds, run again; `motion.md` searched: no word on the contrast under a veil | `held:` `.ai-docs/README.md`, "An open point" |
| A2 | Accepted: finding 1, raised to important | run on the copy and on the code of today: refused today, passes with the plan | `bar:` the line added to the checklist, "Tests"; its case is in `source/faults.py`, "structure taken out of the list of Added" |
| A3 | Accepted: finding 4 | the page made again in the pinned browser: `none 0px`, `solid 1px` | |
| A4 | Accepted: finding 7 | the line, read | |
| A5 | Accepted: finding 8 | the folder of the designs, listed | |
| A6 | Accepted: finding 9 | "An argued choice", read | |
| A7 | Accepted: finding 6 | "Rollout", read | |
| B1 | To decide: finding 6 | both faults pass, run again; whether a copy of the words is worth it is a trade-off | |
| B2 | Accepted: finding 3 | six runs: a panic in each, with a list that changes | |
| B3 | Accepted: finding 4 | as A3 | |
| B4a | Accepted: finding 8, no list and a loose row | the rule as text run in both forms: six tests, then one | |
| B4b | Rejected: "the table […] give 30" | the script that made them, run again, holds 31 beside its controls: 25 refused, six pass | |

### Rebuttal

None: the one rejected row is minor.

### Proposal

Finding 1 is a class that no line of the bar held. Asked of the user, word for word: "A change that adds to what a test reads, as a line of a changelog, seeds again the faults that test caught there: what is added can make it pass." **Added** to `.claude/skills/revisiona/checklist.md`, "Tests". No evaluation goes with it: `.ai-docs/evals/` has no case of `/revisiona` yet.

## Sources

Read on 2026-12-24:

- The design, the foundations it serves and their crit; ADRs 0011 and 0047; `tokens/`, `CHANGELOG.md`, `scripts/generate` and the docs of their paths at `28b9757`; `worktree-token-views` at `2ec463c`.
- **The Figma file *Main*,** which the design could not reach, through its MCP server: the texts of Brand Foundations, with `707:68` and `707:79` as images, and those of the cards of Color Specification, but for the old Brand Book. It agrees with the design. Flux Blue, the colour of structure in light, expresses "structure, connectivity, computational depth and controlled motion"; what its card refuses, such as functional meanings and the series of a chart, the lines are not. `596:861` reads as `motion.md` quotes it.
- The document of the contrast formula was not opened again: the program of the design, taken from the report, gave its 18 values.
- Tools: Go 1.27.5, Chrome headless shell 159.0.8154.112 and golangci-lint 2.16.0, as pinned; Python of the machine for the trials.

Not verified:

- The swatches of Color Specification: only its texts were read, since the design takes no value from the file.
- The lines on a page: they come with increment 5.
- The whole check of the repository with the increment applied: it runs with `/implementa`, then in CI.
