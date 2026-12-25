<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the role of a chromatic step, 2026-12-25

- Skill: `/progetta`
- Commit: `e8720f3b` of the worktree `colour-families`. Every trial starts from `e673e84e`, the default branch of this day.
- Designs: increment 1 of `.ai-docs/reports/systems/2026-12-24-chromatic-steps.md`. It wins over that report on the name and the reach of the test, on the words of the token, and on the numbers of the ember.

## Summary

- A test refuses a colour step that no role takes. The words of `color.action.destructive.pressed` say how its states are told, and no longer ask for the icon of the error.
- It goes in `tokens/tokens_test.go`, the two files of `tokens/theme/` and `CHANGELOG.md`: one pull request, 30 lines added and 2 removed. No colour, name, value or generated file changes.
- Level: normal. Every door is two-way, but the words of a token say more than before, and in doubt the higher level holds.
- **The code waits for the signature of the user** on the system report, with the words of this one.

## Goals

The problem: a chromatic step is written by hand, and nothing notices when no role needs it. A red that nobody uses, with its rows in the signed tables, leaves every test green. And the description of the filled Delete asks for the icon of the error, which ADR 0042 refuses, and does not say how its states are told.

| Goal | Met when | Seen in the trial |
| --- | --- | --- |
| G1. A step that no role takes is refused by its name | the test fails on a new step, on one in a group of another name, and on one its role leaves behind | "no role takes primitive.chromatic.27.60", and the same for `primitive.accent.60` and `27.42` |
| G2. A step that a role takes in one view alone is accepted | it passes when only a sheet of paper uses the step | passes |
| G3. The words are the same in both themes, and true in each drawing | the test of the two themes passes; a person reads them against the images | passes; `delete.png` of the system report and `delete-elsewhere.png` |
| G4. Nothing else changes | every other test passes, the one in the browser too; the generated files keep their bytes | nine packages pass, 0 bytes change, over each of the two drafts (`merge.txt`) |
| G5. The other works on the tokens go on | the drafts of the type and of the motion merge with this one | no conflict |

The request as a hypothesis:

| Part | Holds | What the design does |
| --- | --- | --- |
| A test for a step with no role | yes | Choice 1 |
| The browser test does not start in a copy | the fault is of the copy: mise does not trust the settings of a new folder | no code. With the pinned browser first in `PATH` it runs; `.ai-docs/code/scripts.md` now says so |
| Two descriptions | one text, the same in light and in dark | Choice 2 |

## Non-goals

- A rule or a generator for the chromatic steps: it waits for its trigger (ADR 0129).
- A rule of CSS for Delete in `README.md`, or a button: they come with the components.
- A test that reads whether the words are true: a person does.

## Choices

Drivers, in order: (1) a fault is seen, by name, before the merge (principles 4 and 11); (2) one place for one rule (principle 9); (3) the least code (principle 10).

### 1. Who refuses a step with no role

| Option | 1 · Seen | 2 · One place | 3 · Least code |
| --- | --- | --- | --- |
| Status quo | no: tried, all tests green | none | none |
| **A test over every colour primitive but the brand** | yes: every fault below | beside the tests of the same steps | 25 lines, none that ships |
| The same, over `primitive.chromatic.` alone | no: a red in a group of another name leaves every test green (tried) | the same | 20 lines |
| The same, over every primitive, colour or not | yes, but it refuses 7 primitives of the type and 1 of the motion that are in use inside a value made of parts (tried) | the same | the same |
| A signed table of the roles each step serves, as the brand has | yes | a third copy of the signed table of the roles | eight rows, one more for each step |
| The generator, or a new kind of rule in `constraints.json` | yes | a group written by hand gets a name in the code, or a schema and a reader | code with tests of its own (not tried) |

- **Why it wins**: it is the only one that sees every fault and accepts every step in use. The brand stays out because two of its colours serve no role on purpose, and a test of their own holds which roles they serve.
- **It covers the neutrals too.** There it is the second guard: a grey written by hand in the generated file also disappears when the file is generated.
- **The strongest case for the runner-up**, the chromatic steps alone: it says exactly what ADR 0129 says, in fewer lines. It loses because the ADR is about a step that nobody needs, and its name is not what makes it so.
- **What would prove it wrong**: a step in use that is refused. Two cases, both loud and neither there today: a role made of parts, as a border with its colour, that takes a step inside; and a primitive that takes another primitive, which a role then takes. The change that brings one follows the parts, or the link, in the test.
- Each condition has a fault: without `isRole`, a primitive that takes the red hides it (tried); with one light view alone, the four chromatic steps of dark and the neutrals that other views take are refused (tried).

### 2. The words of the filled Delete

> The only destructive fill: while pressed, or inside its confirmation, where it is the same at rest, under the pointer and pressed. Lines inside its edge, in the ink of its words, tell the state: one under the pointer, two while pressed. Elsewhere a destructive action at rest is ink with an error edge.

| Option | True in each drawing | A product can follow it |
| --- | --- | --- |
| The words of today | no: they ask for the icon of the error (ADR 0042) | no word on the states |
| The words of the system report: "and the lines inside its edge tell which" | they are silent on a Delete pressed outside its confirmation | no: which lines is in no file a product reads |
| **The words above** | yes, in both places | yes |

![Delete outside its confirmation, in three states and four modes](2026-12-25-chromatic-step-role/delete-elsewhere.png)

- ADR 0092 gives two lines to whatever is pressed, and puts them inside the edge of a filled button. Pressed, any Delete is filled: so it takes them inside, too. Nobody had drawn it before this image.
- The icon of Delete stays in the vocabulary of the icons, beside its word on each row. It is no matter of a colour.
- Under forced colours the browser gives its own fills, which do change, and the token is not painted. The lines are the same there.
- `TestRolesMeanTheSameInBothThemes` fails when one theme alone changes. Changed in both, no test can tell (tried): a review reads them.

The line of the changelog goes first under "Changed": put last, the draft of the type no longer applies over it (tried).

## Conflicts

Seeing more against being right for the works on their way: the test sees every colour, and stops there.

## Pre-mortem

1. **Someone writes a role only to let a step in.** No test can see it. The signature of the user on each role is the gate (ADR 0129).
2. **The test refuses a step in use**, by one of the two cases of Choice 1. It says the name of the step, and the doc of the tests says what to change.
3. **The user, seeing the images, wants the full families.** So the code starts only after the signature. If route C comes, the test stays: it is what keeps 28 unused steps out.

## Doors and blast radius

- One-way doors: none. The test is taken back by a revert. The words change no name, value or drawing that a product has, and no version is released.
- Reached: the checks of a pull request, and who reads the token files. If wrong, a pull request is refused with the name of a step.

## Surface

None.

## Data and code

None: the rule is a test on data that is there.

## Tests

All are unit tests, on the machine of the user and in CI.

| Test | Holds | Its planted fault |
| --- | --- | --- |
| `TestEachColorStepHasARole`, new | Choice 1 | an unused red; the same in another group; a grey by hand; a step left behind; a red that a primitive alone takes |
| `TestRolesMeanTheSameInBothThemes` | Choice 2 | the words changed in dark alone |
| `TestChangelogSpeaksOfNamesThatStand`, `TestChangelogNamesTheRoles` | the line of the changelog | the role misspelt there; the role taken out of "Added" while the new line names it |

What each fault changed and what the tests said is in `source/faults.txt`, by `faults.py`. The merges are in `source/merge.txt`, by `merge.sh`. The linter of the project has no remark on the increment. `kept.py` compares 15 pixels of the two images with their tokens: none differs, and 12 do when the images are made one per cent brighter.

## Plan

One increment, one pull request: `test(armorer): refuse a colour step that no role takes`. **It starts after the signature of the user.**

1. `git apply --unidiff-zero` of `source/increment.diff`, from the root of the repository, on the files of `e673e84e`. The patch has no context: if another work has changed one of the files, place the new lines by hand, the test after `TestChromaticStepsKeepToTheBrand` and `isColorStep` before `isRole`. What it holds: the test and `isColorStep` in `tokens/tokens_test.go`; the description in `tokens/theme/light.tokens.json` and `tokens/theme/dark.tokens.json`; the entry of `CHANGELOG.md`.
2. `.ai-docs/code/tokens/tests.md`, in "What the table cannot tell": "a colour step has a role that takes it, in one view at least (ADR 0129); the brand stays out, since its own test holds it. The test reads the step that a role names: a role made of parts, or a primitive between the two, would need it to follow them."
3. The fast checks and `task test:unit`. Then one fault by hand, a red with no role, to see the test fail in the real folder.

No new ADR: 0129 holds the decision, and its "Confirmation" names this test.

## Rollout

Nothing is released. From the merge, each pull request runs the test. To go back, revert it.

## To decide

Asked to `manager-sessioni-claude`, to which the user delegated the answers, on 2026-12-25.

| # | Question | Recommended | Answer |
| --- | --- | --- | --- |
| 1 | The words of the token: A, those of Choice 2; B, those of the system report | A | **A**, by the manager session on the user's delegation, after it looked at both images |
| 2 | One more line for the bar of `/sistema-progetta`, below | propose it | **propose it**, by the manager session on the user's delegation; the line, with the two of the system report, waits for the yes of the user |
| 3 | The signature on the system report, with these words and the numbers below | sign | **pending**: the user sees the images first |

The line, word for word, for "Role and bar" of `.claude/skills/sistema-progetta/SKILL.md`: "- A limit used to refuse an option is first run on what is already signed: one that the signed work misses refuses nothing." It would have caught finding 7.

## What the user signs

1. The eight chromatic steps and their roles stay as they are (the system report, "To decide and sign-offs").
2. The description of `color.action.destructive.pressed` becomes, word for word:

> The only destructive fill: while pressed, or inside its confirmation, where it is the same at rest, under the pointer and pressed. Lines inside its edge, in the ink of its words, tell the state: one under the pointer, two while pressed. Elsewhere a destructive action at rest is ink with an error edge.

It takes the place of the sentence quoted in "Tokens" of the system report, which is closed and is not written again.

### The violet and the ember, corrected

![The violet and the ember, had they a family, beside warning and error](2026-12-25-chromatic-step-role/violet-and-ember.png)

This image takes the place of `brand.png` of the system report. It has the legend, the numbers that were missing, and three lines of words in the colours to compare.

The system report refused a family of the ember because its steps are nearer to the warning than 0.048, the distance of the two closest greys. That limit proves nothing: in dark the signed warning and error are 0.045 apart. The right comparison, from `source/apart.txt`:

| Distance in OKLab | Light | Dark |
| --- | --- | --- |
| The signed warning from the signed error | 0.082 | 0.045 |
| The signed warning from the nearest step of the ember | 0.031 | 0.018 |

So an ember near the lightness of the warning could be taken for it. An ember of another lightness is further: 0.074 or more in light. The reason that decides is the meaning: the card of the ember refuses functional meanings, and no role takes it. For the violet too the meaning is enough: one in each view (ADR 0005). That three of its steps leave sRGB by at most 0.008 of chroma is no reason.

## Independent critique

- Level: normal, because the words of a token say more than before; every door is two-way.
- Critic: `.claude/agents/critic.md`.
- Count: 12 findings: 12 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 123,772 tokens, 3.1 minutes.
- Brief and reply, word for word: `.ai-docs/reports/designs/2026-12-25-chromatic-step-role/critique.md`. No critic saw the two new images or the wider test in its final form.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: the words are asked, and the signature names them | "To decide", 1 and 3 | `held:` `.claude/skills/progetta/SKILL.md`, "the choices the user signed there bound the design" |
| 2 | Accepted: the words say the press in both places, and the other place is drawn | `delete-elsewhere.png` | `held:` `.claude/skills/revisiona/checklist.md`, "The description of a token is true in every medium that draws with it" |
| 3 | Accepted: the test covers every colour step but the brand | rerun: `primitive.accent.60` passed every test, and is now refused; `faults.txt` | `held:` `.claude/skills/progetta/SKILL.md`, "on the best form of that option and never on the first one tried" |
| 4 | Accepted: both cases are named, here and in the line for the doc | Choice 1 | — |
| 5 | Accepted: the grey, the changelog put last and the nine packages are in the scripts | `faults.txt`, `merge.txt` | — |
| 6 | Accepted: the words drop the icon of the error, and the changelog says so | Choice 2 | — |
| 7 | Accepted: the numbers are corrected, here, in ADR 0129 and in `.ai-docs/topics/colour.md` | rerun: 0.045; `apart.txt` | `bar:` the line of "To decide" |
| 8 | Accepted: "near the lightness of the warning", "could", and the words drawn | `violet-and-ember.png` | — |
| 9 | Accepted: sRGB is no reason any more | "The violet and the ember, corrected" | — |
| 10 | Accepted: legend, numbers and rings | `violet-and-ember.png` | — |
| 11 | Accepted: the sentence says that the browser changes the fill | Choice 2 | — |
| 12 | Accepted in part: the choice on the changelog is one line and the options not tried share a row; the sections stay, since the skill asks for them | this report | — |

## Sources

- `tokens/`, `internal/dtcg/`, `scripts/test` and `CHANGELOG.md` at `e673e84e`; ADRs 0005, 0011, 0024, 0042, 0092 and 0129, read on 2026-12-25.
- The drafts of the other works: `.ai-docs/reports/designs/2026-12-24-type-tokens/source/` in the worktree `type-tokens`, at `f4de36d8`; `.ai-docs/reports/designs/2026-12-24-motion-tokens/source/` in `motion-tokens`, at `effb4abb`. Neither is merged yet.
- Tools: Go 1.27.5, golangci-lint 2.16.0, biome 2.6.11 and Chrome headless shell 159.0.8154.112, all pinned by the project; ImageMagick for the pixels.

Not verified: the increment with the type and the motion both merged, since those two still conflict with each other in `cmd/generate/main.go`; a real person reading an ember beside a warning.
