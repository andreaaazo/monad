<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the strength of a colour, 2026-12-30

- Skill: `/implementa`
- Commit: over `9a113e2f`, in the worktree `strength-of-a-color`; the change is the one commit that brings this report.
- Answers: increment 1, the only one, of `.ai-docs/reports/designs/2026-12-30-strength-of-a-color.md`.

Words used here. *Alpha*: how much of what is behind it a colour covers; 1 is all. A *whole* colour covers all. The *veil*: the translucent colour behind a dialog, of the next piece. A *fault*: a small change made on purpose, to see whether a test fails.

## Agreed

- "The plan as it is", in one commit, by the session `manager-sessioni-claude`, on the user's delegation. The veil, `README.md` and the page of the web stay out.
- Level: normal, by `.ai-docs/critique.md`: every point is a two-way door until 1.0.0, and nothing listens, keeps data or starts.
- The line proposed for `/progetta`, in "To decide" of the design, stays out: it waits for the user's own yes.

## Points

| # | Point | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| 1 | Done. The reader takes an `alpha` over 0 and under 1, in a Go type of its own, `Translucent` | `internal/dtcg/color.go`, `read.go`, `value.go`, `error.go` | two-way | `TestLoadReadsAColorThatLetsSomethingThrough`, `TestLoadRefusesTokenFileByItsFault`, `TestWithAlphaTakesColorsAlone`, `TestSuiteFixturesEndAsExpected` |
| 2 | Done. The style sheet writes it after a slash | `internal/css/css.go`, `values.go` | two-way | `TestWriteSaysHowMuchAColorCovers`, `TestWriteComparesHowMuchAColorCovers`, `TestWriteRefusesAnInkThatLetsSomethingThrough` |
| 3 | Done. A view has the member `alpha`, only where the colour is not whole | `internal/views/views.go`, `tokens/armorer.views.schema.json` | two-way until 1.0.0, then one-way (ADR 0117) | `TestWriteGivesTheWholeFile`, `TestWriteRefusesAStyleThatItCannotSay`, `TestViewsSchemaRefusesEachFault`, `TestViewsSchemaTakesItsEdges`, `TestViewsSchemaDescribesEveryMember` |
| 4 | Done. The list of the roles says it in the cell | `internal/roles/roles.go` | two-way | `TestWriteGivesTheWholePage` |
| 5 | Done. Who has no form for it refuses it by name: `contrast`, an end of `ramp`, `Write` of the reader | `internal/contrast/pairs.go`; only tests in the other two | two-way | `TestMeasureRefusesEachFaultByName`, `TestMeasureRefusesEachFaultOfAConstraintByName`, `TestGenerateRefusesWhatItCannotDerive`, `TestWriteRefusesWhatTheFileWouldNotHold` |
| 6 | Done. The words for a program: the row of `alpha`, and what a reader of `hex` alone hides | `docs/program.md`, `CHANGELOG.md` | none | `TestThePageOfAProgramTellsWhatTheFileCannot`, `TestThePageAndTheChangelogNameEachMemberOfAColor` |
| 7 | Done. Six tests of `tokens/` no longer pass over such a colour in silence | `tokens/{contrast,tokens,chromatic}_test.go` | none | "The faults", `veil.py` |
| 8 | Done. The doc of each path | `.ai-docs/code/`, nine files | none | read against the code, by the critic too |

**No generated file changes:** `task generate` leaves `tokens/generated/` and `results/generated/` as they were. No ADR: 0151 decided the member, and 0158 stays free.

**What differs from the patch of the design:**

- the fixtures of `roles` and of `views` have an alpha of many digits. With 0.75, a writer that rounds to hundredths passed;
- the test of the changelog compares the whole list of the names, both ways. It only looked for each member;
- "No colour has one yet" is out of the changelog: the next piece makes it false, before any release;
- `Error` says that the detail of an alpha of 0 or 1 is its number;
- one line of `CHANGELOG.md`, on the list of the roles, was put by hand beside the new one on the pages of `docs/`.

**The old reader and the new, on the same input.** The old one refused every `alpha`, as `Unsupported`. The new one refuses 0, 1 and `1.0` by the same kind; under 0, over 1 and `1e999` as `Range`; `null`, a text and an alias as `MemberType`. Only a number between the two ends is taken. In the official suite the six files with an `alpha` that were refused still are: four for their space, one for its `hex`, one for the alias.

## The faults

| Script | What it does | Result |
| --- | --- | --- |
| `source/mutants.py`, new, in the folder beside this report | lists the faults from the difference: each line added to the Go code and to the schema taken away, each operator, number, text and truth changed alone | 149 faults: 96 caught, 50 that do not compile, 3 that pass |
| `faults.py` of the design | 42 faults chosen by hand | 41 caught; the one that passes is refused all the same, as the file is read back |
| `veil.py` of the design | lays the veil, then breaks the rule of each of the six tests of point 7, then takes it away | as in the design: the two that the veil needs as its exception turn red with it, each of the others with its fault; none without it |

The three that pass:

- `default:` with nothing in it, which a linter asks for;
- the early exit of the reader on a colour that is no object: without it the first fault, the one that is told, is the same. The line is older than this change, but for its type;
- the words of `alpha` in the schema: `.ai-docs/code/tokens/unheld.md` names them.

**Each new or changed test was red in one of these runs,** and the critic's two faults, planted again after the fix, turn `TestWriteGivesTheWholeFile` and `TestThePageAndTheChangelogNameEachMemberOfAColor` red.

From `armorer/`, with this commit checked out and `<scratch>` an empty folder outside the repo:

```sh
git show --format= --relative HEAD -- . ':!.ai-docs' > <scratch>/alpha.patch
git -C .. archive HEAD^ armorer | tar -x -C <scratch>
cp .ai-docs/reports/designs/2026-12-30-strength-of-a-color/source/*.py <scratch>
mise exec -- python3 <scratch>/faults.py <scratch>/armorer <scratch>/faults
mise exec -- python3 <scratch>/veil.py <scratch>/armorer <scratch>/veil
mise exec -- python3 .ai-docs/reports/reviews/2026-12-30-implementation-strength-of-a-color/source/mutants.py . <scratch>/alpha.patch <scratch>/mutants
```

## Surface

None: nothing listens, runs with privilege, takes a key or keeps data.

## Rollout

- Nothing is released, and no file that a product reads changes. After the push, the checks of the whole repository are green.
- The signal to go back: `task generate:check` or a test of `tokens/` red with no change of a token.

## Checks

- Go linters: 0 issues. All the tests of the module, in the repository itself, the browser ones too: green.
- Green: the licences, the formats of JavaScript, Python and JSON, `task check` of `armorer/`, the maps, the parity of `CLAUDE.md` and `AGENTS.md`, the messages of the whole history. The numbers of the ADRs are unique.
- **Left to main,** after the push: `task check` and `task test:unit` of the whole repository.

## Verified

- ADR 0151, still in force; the schema of the Design Tokens format 2025.10 that the project pins, where `alpha` is a number from 0 to 1, and 1 when it is left out.
- Not verified again here, and as the design says it: the mix in sRGB, drawn in the pinned browser and in Qt.
- **For the piece of the veil:** the proof in the browser stays green and never reads it, since the veil is no alias. The design, "Tests", says what that piece changes, and which eight tests it turns red.

## Way back

Revert the commit: no token has an `alpha`, so nothing else moves.

## Independent critique

- Level: normal, because every point is a two-way door until 1.0.0.
- Critic: `.claude/agents/critic.md`.
- Count: 6 findings: 6 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 196,062 tokens, 4 minutes.
- The brief and the reply, word for word: `2026-12-30-implementation-strength-of-a-color/critique.md`. It read the change before the rebase on `9a113e2f`. No critic read the fixes.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: the fixture has an alpha of 0.7500001 | planted again, the rounding turns `TestWriteGivesTheWholeFile` red | `held:` `.claude/skills/implementa/SKILL.md`, "Replace each with a near one too, narrower and wider": the script found the same hole in `roles`, and its twin here has no number to change. The next rung is a test: the new fixture |
| 2 | Accepted: 73 and 74 | the rows of `dtcg-2025.10.expected.json`, counted again: 147, 73 and 74 | |
| 3 | Accepted: `hex` stands twice in the wanted list, nothing is compacted, and the two docs say what is compared | the critic's edit of the changelog turns the test red | |
| 4 | Accepted: a role that is no alias is not read, and an alias with an `alpha` is red until `computed` can write one | `checkRoles` and `computed` in `tokens/browser_test.go` | |
| 5 | Accepted: "No colour has one yet" is out, and `unheld.md` names the words on the list of the roles | `CHANGELOG.md`; `.ai-docs/code/tokens/unheld.md`, "The colours" | |
| 6 | Accepted: the comment of `Error` and the doc of the reader say it. The detail stays the number: the path before it ends in `alpha` | `dtcg: Unsupported in base.json at red.alpha: 1` | |

### Rebuttal

None: no finding was rejected.

## Sources

Read or run on 2026-12-30:

- The design and its two scripts; ADRs 0117 and 0151; the code, the tests and the docs of each path named here.
- Design Tokens 2025.10, `tokens/testdata/dtcg-2025.10/format.json`, and the official suite in `internal/dtcg/testdata/`.
- Go 1.27.5 and golangci-lint, by `tools/checks/scripts/go/check`.
