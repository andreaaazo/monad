<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the reader of a transition, 2026-12-24

- Skill: /progetta
- Commit: `9d786ccc`, the head of the default branch when the run started, in the worktree `.claude/worktrees/motion-token-reader`.
- Designs: increment 2 of `.ai-docs/reports/systems/2026-12-24-motion-foundations-2.md`.

## Summary

- `internal/dtcg` learns three more types of the format: `duration`, `cubicBezier`, and `transition`, which holds a time, a wait and a curve, each written there or named from another token. The fourth of the plan, `dimension`, is read since the reader of the type.
- A time is a number of milliseconds: `s`, the other unit of the format, is refused by name. A transition and a style of text are read by one function, so the reader has one path for whatever is made of parts. No file of tokens, generated file or published name changes.
- It stays in `internal/dtcg`: one pull request. Level: normal, since every door is two-way and the change reaches only the pipeline.

## Goals

The problem: the motion foundations are signed as data, and the reader refuses that data by name, `Unsupported in primitive.tokens.json at primitive.curve: cubicBezier`. The motion tokens, their style sheet and the gesture all wait for it.

| Goal | Met when | Seen in the trial |
| --- | --- | --- |
| G1. The signed motion tokens resolve | laid over the tokens of the default branch, each has the value of the signed table in each view | 24 views, 384 values, 0 differences from a table written by hand |
| G2. A fault is refused for its own reason, an unused feature by its name | each fixture of the official suite with one of the three types ends as a row written from its purpose says; no token is taken that the official schema refuses | 20 rows change, all end as written; 20,000 random tokens, 7,751 taken, every one by the schema too |
| G3. A time, a curve or a transition never stands for another type | an alias, or a part, that ends on another type is refused where it is written | 14 cases; each of the three types exempted from the rule, on either side of the link: 6 changes, 6 seen |
| G4. Nothing else changes | the other tests pass; the signed tokens of the type and of the space give what they give today; the two generated files keep their bytes | 7,950 values in 60 views, the same before and after, 390 styles of text among them |

The request as a hypothesis:

| Part | Holds | What the design does |
| --- | --- | --- |
| Four types | three: `dimension` came with #262 | reads three |
| No token changes | yes | none |
| "The fixtures first" | yes | the 20 rows were written before the code, and all 20 matched at the first run |
| The reader takes `duration` | in milliseconds, yes: every signed time is in `ms`. In seconds nobody writes one | reads `ms`, refuses `s` by name (Choice 1) |
| A new type is a Go type, its reading and a line in the list | not for these: a time and a curve are parts of another type, and `readValue` is at the limit of the lint, as `.ai-docs/code/internal/dtcg.md` says | splits `readValue` (Choice 3) |

The crit of the foundations is "ready with fixes", and the report this design answers makes them. No question was open before the options: the names, the types and the files are signed (ADRs 0059, 0060). The two asked at the end are in "To decide". The run was started by the session `manager-sessioni-claude`, to which the user gave the answers of this work.

## Non-goals

- **The motion tokens and the choice `motion`:** increment 3. **Writing them in the style sheet:** increment 4. `Write` of `internal/dtcg` goes on writing colours only.
- **`number`, `shadow`, `border`, `gradient`,** and a line as an object: no signed file has one. They stay refused by name.
- **Rules of taste on a value:** a time under 0 is read, as a size under 0 is. The format sets no limit, and a wait under 0 has a meaning in CSS. A duration under 0 has none: "A negative value for transition-duration renders the declaration invalid" (CSS Transitions 1), so the motion would vanish in silence. The tests of the data hold it: a line for increment 3, in "Plan".

## Choices

Weights, stated once: correct to the format, refusing by name (principle 11): 30; essential only (principles 8, 10): 30; caught at the lowest level (principle 4): 25; consistent with the project (principles 3, 13): 15. Every option is internal and one revert undoes it, so "reversible" separates none and has no column.

### 1. What a time is

| Option | Correct | Essential | Lowest level | Consistent |
| --- | --- | --- | --- | --- |
| Status quo: refused | the signed files do not load | nothing to do | — | — |
| A number of milliseconds; `s` is `Unsupported`, by name (chosen) | yes: ADR 0023 refuses "each unused feature as unsupported, by its name" | one Go type | two times are compared as they are | as the weight: a number, its other form refused by name |
| A value with its unit, `ms` or `s` | yes, the whole type | two Go types and two constants, about as many lines (593 against 587) | `1.5` s is under `300` ms for who compares the values: it compiles, and says nothing | as `Dimension` |
| The same, with the units of `Dimension` | yes | one Go type less | a size in `ms` compiles | against the strictest type (principle 3) |
| Both units read, kept in milliseconds | yes, the whole type | one Go type, and an exact conversion that no file of ours needs | as the chosen | the reader gives the numbers of the file, elsewhere; here 2.5 would become 2500 |
| `time.Duration` of Go | rounds to a nanosecond, and needs a rule for what it cannot hold | one conversion, two rules | as the chosen | the same |

- **Why it wins:** no file of ours writes seconds, and ADR 0023 refuses by name what no file uses. `px` and `rem` are two measures, and both are used; `ms` and `s` are one measure written twice, so the second gives nothing.
- **What it costs:** two valid fixtures of the official suite stay refused, `format/positive/durations/seconds.json` and `format/positive/durations/fractional-seconds.json`, each as `Unsupported`, `s`.
- **Runner-up: both units, kept in milliseconds.** Its strongest case: it takes the whole `duration` of the format, still gives one number to compare, and has a precedent in the eight names of the line, which entered whole though the files use one. Written with care it changes no decimal: the decimal of the file is converted, and 1.005 s gives 1005. It loses because the conversion and its tests would serve nobody today, where a list of names costs no code. It would win with the first file in seconds: today nothing is imported, and the refusal says where to write `ms`.
- **The value with its unit** loses on the comparison: increment 3 has two tests that compare times, "leaving is never slower than coming" and "nothing over 300 ms".
- **Decided** by the manager session, delegated by the user ("To decide", 1).
- **Risk:** a time in seconds read as milliseconds, a thousand times too fast. **Confirmation:** "time in seconds" and "wait in seconds" are refused at `one.unit` and `one.delay.unit`.

### 2. What a curve and a transition are

| Option | Correct | Lowest level | Consistent |
| --- | --- | --- | --- |
| A curve as a list of numbers | its length is not in its type | a list needs a copy for each caller | as the fonts, whose length is free |
| A curve as an array of four | yes | which number is an x is known by heart | — |
| A curve with four names, `X1`, `Y1`, `X2`, `Y2` (chosen) | yes; the names of CSS Easing 1, "( x1, y1, x2, y2 )" | the writer of the sheet names what it writes | as `Color`, whose three numbers have names |

`Transition` has the three members of the format, `Duration`, `Delay` and `TimingFunction`, as `Typography` has its five. The two x go from 0 to 1, and outside they are `Range`, "x1 -0.001"; the two y are any number, as the format says.

```go
type (
	CubicBezier struct {
		X1 float64
		Y1 float64
		X2 float64
		Y2 float64
	}

	Duration float64

	Transition struct {
		TimingFunction CubicBezier
		Delay          Duration
		Duration       Duration
	}
)
```

### 3. How the parts are read

Today `readTypography` reads the parts of a style and `fill` completes them after the merge, for that type alone. In every option `readValue` is split: with a time and a curve it reaches complexity 11, and the shared lint allows 10. Both of the last two were written, linted and tested. The lines are counted by `diff` on `read.go`, `value.go`, `resolve.go` and `tokens.go`, blank ones included.

| Option | Essential | Lowest level | Consistent |
| --- | --- | --- | --- |
| Status quo | a transition with a named curve, as every signed one, stays refused | — | — |
| A second function beside the first, for the transition | 232 lines added, 66 taken away; 1,031 in the four files | the rules on a part, `$ref`, missing, unknown, alias, are written twice, so each needs its test twice | two paths |
| One function for whatever has parts, and a table of what each part is (chosen) | 249 added, 113 taken away; 1,001 in the four files | each rule once, seen by the tests of both types | one path |

- **Why it wins:** one place where a part is judged; the 30 lines less are a small gain beside it. It loses on the size of the change: it rewrites the reading of the styles of text, which works. Accepted, because G4 compares it with today's on the signed files.
- **The strongest case for the second:** it touches nothing that ships. It would win if the two types had different rules; they have the same.
- **The height of a line** is a number, and a part must be a `Value` to go through one path: `number`, not exported, is that value. It never leaves the package, since no token of that type is read.
- **The line** stays where #264 put it: it is still part of no type we read.
- **Confirmation:** G4, and the tests of the styles, unchanged but for one that took its list of members from the code and now has it as words.

### 4. Where a fault points

As for the types of the text, with no new rule: a wrong value at its part, `motion.fade.duration.unit`; a member of the wrong JSON type, missing or unknown, at what holds it. A curve is judged whole, as a colour: its numbers have no path of their own, so a text among them is `MemberType` at the curve, and three numbers are `InvalidValue`, "3 numbers". The alternative, `motion.fade.timingFunction.2`, is a path the format gives only to a JSON pointer, which the reader refuses.

## Conflicts

- **The whole format against only what is used:** only what is used, by ADR 0023 (Choice 1).
- **A small change against one path:** one path (Choice 3).

## Pre-mortem

1. **A motion ran in a blink, since its time was in seconds.** Changed: the refusal, and its two tests.
2. **A style of text changed with a work on motion.** The styles go through the new path. Changed: G4 was added, and lays the signed type tokens on both readers.
3. **The motion tokens entered, and a reader left them out in silence.** `css`, `contrast` and `ramp` refuse by name what is no colour, and so does the draft of the resolved views on `worktree-token-views`: read. Nothing to change here; increment 4 writes them.

## Doors and blast radius

| Choice | Door | If it is wrong |
| --- | --- | --- |
| 1 to 4 | two-way: an internal package, no data kept, no name published | the tests or the build of Armorer stop, before any merge |

No deployment is reached. The names of the motion tokens are doors already signed (ADRs 0059, 0060), and this change does not touch them.

## Surface

None: nothing listens, no permission, no new source of code, no key.

## Data and code

One deployment, none today. The values stay in `tokens/`; the reader knows the types of the format and no name of ours.

## Tests

All are unit tests, run on the machine by `task test:unit` and in CI.

| Test | Confirms |
| --- | --- |
| The official suite, 20 rows changed: 72 of 147 invalid fixtures end on their own fault, 60 today; 25 of 103 valid ones are read, 19 today | Choices 1 and 2, G2 |
| `TestResolveReadsEachTypeOfATransition`, 8 cases: a curve outside 0 and 1 in y, both x at both ends, a time whole, in part, 0 and under 0, a transition | Choices 1 and 2 |
| `TestResolveFillsTheNamedPartsOfATransition`: each part named, one through another alias, and a transition named whole, twice | Choice 3, G1 |
| `TestResolveFillsThePartsOfATransitionAfterTheMerge`: a context changes the time | Choice 3, G1 |
| `TestResolveRefusesAnotherTypeInATransition`, 14 cases | G3 |
| `TestLoadRefusesEachPartOfATransitionByItsFault`, 54 cases: each member left out, each one `null`, a member of another type, one more; just past each edge, `-0.001` and `1.001`; empty and partial; each with its kind, path and detail | Choices 1, 2 and 4, G2 |
| `TestDeclaredGivesNoValueToATransitionThatNamesATokenInAPart` | Choice 3 |
| Two tests of `tokens_test.go` that used `duration` as a type not read now use `number` | G2 |

G1 has no test here: the signed files enter with increment 3. G4 is held by the tests of today and by `task generate:check`.

Tried on `source/transition.diff`, beyond the tests:

- **Each value, condition and message of the added lines changed, one at a time, by program:** 256 changes; 76 do not build, 176 are seen, 4 are not. Then each added `case` and `if` taken away whole, the type rule and `Declared` broken for the new types: 40 changes, 6 do not build, 34 seen. The four not seen change no answer: the name of the type of `number`, which nobody can name; the return after a curve that is no list, and the skip of a missing part, since a second fault follows behind the first; the place of a colour, which is never a part. The critic found a fifth: whether the height of a line was taken from a token it names, since no `number` can be named.
- **20,000 random tokens of the three types against the official schema:** none taken that it refuses. Of those it takes, the reader refuses 1,320: 612 in seconds, 251 for a `$ref`, 152 aliases to nothing, 305 to another type.
- **The signed motion files over the draft, with the tests of the data.** Ten tests fail, and increment 3 changes each: `TestTokensAreTheSignedOnes`, `TestTokensAreDescribedAndInsideSRGB`, `TestModifiersAreTheSignedOnes`, `TestRoleNamesFollowTheGrammar`, `TestEachFileHoldsItsOwnKind`, `TestEachFileTypesItsColors`, `TestChangelogNamesTheRoles`, `TestEveryRoleHasPair`, `TestContrastSchemaNamesTheChoicesOfTheDocument`, and `TestGeneratedFilesAreInLine` of `cmd/generate`, which the plan does not list: the writer of the style sheet refuses a fourth choice.
- **The works in progress:** the changes of `worktree-canvas-tokens` at `fe93b72e` and `worktree-token-views` at `571e5653`, each joined with the default branch and the draft; `worktree-data-step-role` at `9d786ccc`. The tests of `internal/`, `tokens/` and `cmd/` pass on all three. The first enters soon, and changes `dtcg.md`, `design.md` and `motion.md` too, in other lines: whoever merges second joins them.
- **The shared lint:** 0 issues. The two generated files keep their bytes. The package `fonts` was not run: its test asks git, and the copy is no repository.

These trials were scripts of this run, not kept.

## Plan

One increment, one pull request, green and reverted alone: `feat(armorer): read the times and the curves of a motion`.

`source/transition.diff`, in the folder of this report, holds the code whole. From the root of the repository, `git apply --unidiff-zero` or `patch -p1` applies it on `9d786ccc`. `/implementa` reads it as a draft, not as reviewed code. In this order:

1. **The rows of the suite,** `internal/dtcg/testdata/dtcg-2025.10.expected.json`, from the purpose of each fixture: 20 change.
2. **`internal/dtcg/`:**
   - `value.go`: the three types, `number`, their methods, the comment of `Value`, and what sets a part of a transition or of a style;
   - `tokens.go`: the names of the types and the list of those read;
   - `read.go`: the time, the curve, the split of `readValue`, one function for the parts and its table; the size and the time share the reading of a number with its unit;
   - `resolve.go`: `fill` completes whatever has parts;
   - `transition_test.go`, new; `tokens_test.go`, the two tests above; `read_test.go`, the list of the members of a style, as words.
3. **The docs, in the same change:**
   - `.ai-docs/code/internal/dtcg.md`: the nine types, in its first lines, in "How it works" and in "The subset"; `s` among what is refused as `Unsupported`, and why; three rows of "The types", and the line on where a line is read, now that `readValue` is split; one path for whatever has parts, and `number`; the counts, 72 of 147, 75 on a feature outside, 25 of 103; `transition_test.go`; in "Open points", the return after a curve that is no list, and the height of a line named from a token, which the first reader of `number` tests;
   - `.ai-docs/topics/design/motion.md`: the reader takes the types of the motion, so the signed files load; in "Open points", for the tokens, the test that no duration is under 0, and `TestGeneratedFilesAreInLine`.

`.ai-docs/topics/design.md` is changed in this run already: its list of the types read had missed the line since #264, so it now points to `dtcg.md`.

Not touched: `permutations.go`, its test and `error.go`, which `worktree-canvas-tokens` changes. No ADR: ADR 0023 has the subset, ADR 0059 has the reader among its consequences, and each choice is two-way. No line of the changelog: nothing published changes.

## Rollout

- **Effect:** at the merge; nothing runs beside it. Whoever reads `token.Value` goes on as today.
- **After it:** `gh run list --workflow ci.yml --branch main --limit 1` reads "success"; `task generate:check` from `armorer/`.
- **Signal to go back:** a colour of `tokens/generated/` changes with no change to a token, or a valid file of ours is refused.
- **Back:** revert the pull request, while increment 3 is not in.

## To decide

| # | Question | Recommended | Answer |
| --- | --- | --- | --- |
| 1 | A time in seconds: refused by name; read and turned into milliseconds; or kept with its unit | refused by name | refused by name (decided by the manager session, delegated by the user) |
| 2 | A line for `/progetta`, in "Phase 4: decide", at the end of the point that starts "Then argue against it", for finding 1 of the critic: "A fault that rejects an option is tried on the best form of that option, never on the first one written." The class came back: finding 1 of the critic of `.ai-docs/reports/designs/2026-12-24-stroke-style-reader.md` was an option rejected on two reasons that did not hold. No case of evaluation can be seeded: `/progetta` has none | add it | **waiting for the yes of the user.** The manager session, delegated by the user, only said to wait: the yes or the no is the user's. The skill is not changed |

No one-way door is among them.

## Independent critique

- Level: normal, because every door is two-way and the change reaches only the pipeline.
- Critic: `.claude/agents/critic.md`.
- Count: 5 findings: 5 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 140,875 tokens, 3 minutes.

### Brief

Word for word in `.ai-docs/reports/designs/2026-12-24-transition-reader/critique.md`.

### Reply

Word for word in the same file. Its counts are those of the draft: 50 cases refused, and lines counted without the blank ones.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: Choice 1 is argued again, that option is the runner-up, and the question was asked | rerun: `1.005*1000` gives 1004.9999999999999, the written decimal by `big.Rat` gives 1005; the float product is wrong for 175 of the 9,999 times from 0.001 to 9.999 s | `bar:` the line of "To decide", 2; its case is this option |
| 2 | Accepted: `.ai-docs/topics/design.md` corrected in this run | the line read "takes colours and the four types of the text", and #264 had added the line | minor |
| 3 | Accepted: one measure, and the size is no longer the first reason | counted again: +232 −66 and +249 −113, 1,031 and 1,001 lines | minor |
| 4 | Accepted: in "Tests", and in the plan of `dtcg.md` | the same change, tried again: every test passes | minor |
| 5 | Accepted: four cases more, a time and a curve of a transition, a value and a unit, each as `null` | 54 cases pass; the two trials of the faults were run again with them, with the same counts | minor |

### Rebuttal

None: no finding was rejected.

## Sources

All read on 2026-12-24.

- The project, at `9d786ccc`: `CLAUDE.md`; `.ai-docs/principles.md`; the checklist of `/revisiona`; `.ai-docs/overview.md`; `.ai-docs/sources.md`; `.ai-docs/code/internal/dtcg.md`; `.ai-docs/topics/design/motion.md`; ADRs 0023, 0059 and 0060; the code and the tests of `internal/dtcg`; `../tools/checks/config/go/golangci.yml`.
- The designs and the reviews of the two readers before this one, `2026-12-24-type-token-reader` and `2026-12-24-stroke-style-reader`.
- The signed tokens: of the motion, `.ai-docs/reports/systems/2026-12-24-motion-foundations-2/source/tokens/`, with the curves of `2026-12-24-motion-foundations`; of the type, `2026-12-24-type-foundations`; of the space, `2026-12-24-space-and-shape-foundations-3`.
- The branches not merged: `worktree-canvas-tokens` at `fe93b72e`, `worktree-token-views` at `571e5653`, `worktree-data-step-role` at `9d786ccc`.
- The Figma file *Personal Brand → Main*, Brand Foundations and Color Specification, as images, but for its old Brand Book frame. The connection does not give the title, so the file was recognised by the IDs of its pages, the same as in `.ai-docs/topics/design.md`. "Motion With Meaning" reads as `motion.md` quotes it.
- The Design Tokens Format Module, `design-tokens/community-group` at `882ebd6716abef9a46d8ef5fb12e82009d6cee2e`, `technical-reports/format/`, as raw files with `curl`: `types.md`, "Duration" and "Cubic Bézier"; `composite-types.md`, "Transition"; `design-token.md`, "Type"; `aliases.md`. The official schema and suite, as the repository holds them.
- CSS Easing 1, of 2023-02-13, and CSS Transitions 1, of 2026-01-08, as served with `curl` at `https://www.w3.org/TR/css-easing-1/` and `https://www.w3.org/TR/css-transitions-1/`.
- Go 1.27.5; golangci-lint 2.16.0, with that configuration. Python 3 with `jsonschema` 4.19.2, for the comparison with the schema.

Not verified:

- The verify of `CLAUDE.md` on the change itself: the prototype lives outside the repository. `/implementa` runs it, with the tests of `fonts`.
- The latest text of the format after the pinned commit: not looked at.
