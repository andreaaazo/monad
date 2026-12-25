<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of motion tokens, 2026-12-24

- Skill: `/progetta`, on increment 3 of `.ai-docs/reports/systems/2026-12-24-motion-foundations-2.md`
- Commit: `8fc753fb` of this worktree, the default branch of that day. The draft is laid over the writer of lengths and lines, which reaches the default branch before this work: the branch `worktree-sheet-measures` at `ab75ff7b`, with its code as it stood that day, not yet committed.

Words used here:

- *DTCG* is the format of the tokens, 2025.10. The *resolver document*, `tokens/armorer.resolver.json`, lists the files of the tokens and the choices a reader makes: today `theme`, `context` and `medium`. Its order matters: the last file that gives a token a value wins.
- A *view* is one choice of each. The *dose* is how much a view moves: *still* or *moving*.
- The *signed table* is the list of values written by hand in the tests of `tokens/`, which every view is compared with.
- The *guard* is the part of the generator that leaves the choice `motion` out of a generated file, and stops when that would lose something.

## Summary

- The signed values of the motion enter `tokens/` as three files under `tokens/motion/` and one curve among the primitives, with a fourth choice, `motion`: `full` or `reduced`.
- `motion` goes last in the resolver document. The style sheet and the JSON of the views leave the motion out by name, and do not change by a byte. A guard stops the generator if less motion ever changes what they hold.
- One pull request. Level: **full**, since it publishes names of tokens and a choice.

## Goals

The problem: the times, the curve and the distances of the motion are signed and exist only in reports. The style sheet of the motion (increment 4), the components (5) and the signature (6) need them as data, with one source.

| Goal | Met when | Seen in the draft |
| --- | --- | --- |
| G1. Each view holds the signed values, and no other | the signed table equals each of the 48 views, whole | 48 views, 0 differences |
| G2. With less motion every context is as still as Evidence | `reduced` equals Evidence, on a medium that moves too | both tests pass; with the order turned, the second fails |
| G3. No time under zero, no wait, nothing longer than signed | a test of the limits, apart from the table | -1, 301, a fade of 201 and a wait of 1 ms are refused, with their row of the table changed too |
| G4. What a product reads today does not change | the three files of `tokens/generated/` keep their bytes | the same bytes |
| G5. If less motion ever changes a colour, the generator stops and names the view | the test of the message, for both files | `leave out motion: no view that is kept holds the same: map[context:calm medium:sheet motion:reduced theme:dark]` |

The request, part by part:

| Part | Holds | Evidence, and what the design does |
| --- | --- | --- |
| The signed files, as they are | **no** | they were written before `medium`, and hold the signature, which is increment 6. The values stay; the lists and the words of the document are merged |
| Product and Brand name `still`, then `moving` | **not yet** | without the signature `still` does nothing there: taken out, no test fails (tried). Choice 2 |
| `contrast.schema.json` gains `motion` | **no** | no pair of colours depends on the motion. Choice 6 |
| Two choices each signed as the last | they conflict | ADRs 0053 and 0060. Choice 1, ADR 0125 |
| The reviewed draft with its guard, `motion.diff` | **in part** | it applies. With no default for `motion` it panics, `index out of range [-1]` (reproduced), and its tests read the message only up to `map[`. Choice 3 |
| "The tests that stop are 12, and two more" | yes, the count | with the signed files alone, 12 stop in `tokens/` and `TestGeneratedFilesAreInLine` in `cmd/generate`. But `TestTheViewsOfTheTestsAreEveryChoice` stays green and goes blind: without `motion` in its key, 48 choices fold into 24. And the pattern of `TestDescriptionsNameRolesThatExist` has to learn `motion`, or it skips those names |
| A test that no duration is under zero | yes | the reader takes one, and so does the official schema. Choice 5 |
| `motion` stays out of the JSON of the views | yes | ADR 0120. Choice 3 |

Questions asked: the three of "To decide".

## Non-goals

- **The style sheet of the motion**, with `prefers-reduced-motion`: increment 4. There the reduced views go back to the sheet.
- **The signature**, `motion.signature.*` and `primitive.curve.gather`: increment 6.
- **A form of the motion in the JSON of the views**: it waits for a program that reads it (ADR 0120).
- **The helper that draws the lines**: increment 5.
- **The form**: names, values and the choice are signed (ADRs 0059 and 0060). No render is made here, since nothing that is seen changes.

## Choices

The criteria, in order of weight: accessible by default (principle 21), no silent value (principle 11), one source (principles 9 and 12), the least to build (principle 10). "Tried" means in a scratch copy, in Go. What has no mark is read in the code or in the format.

### 1. Which choice goes last

| Option | Accessible by default | No silent value | Least to build |
| --- | --- | --- | --- |
| Status quo, ADR 0053: `medium` last | today yes; no once a medium gives a time or a distance | no: the lines move, with no error | nothing |
| **`motion` last, ADR 0060 (chosen)** | yes, whatever a medium gives | yes, two tests | one line, one test |
| `medium` last, and no medium may hold a motion | yes, until the rule is lifted | yes, until then | the rule is there |

- **Why it wins**: `full` names no file, so it never undoes a medium, and `reduced` only stops. Today the 48 views are the same in both orders (tried), so the reason needs a test of its own: a trial slide is given the values that move, and `reduced` must still be still.
- **Runner-up at its best**, the third: it costs nothing today, since `TestEachFileHoldsItsOwnKind` already refuses a motion in the file of a medium. But the change that gives a medium its first motion is the one that lifts the rule, and nothing then recalls the order.
- **Wrong if**: a medium must move for who asks for less motion.
- **Risk**: another choice is added after `motion`. Mitigation: `TestModifiersAreTheSignedOnes` holds the whole order.
- **Confirmation**: `TestModifiersAreTheSignedOnes`, `TestLessMotionHoldsOnAMediumThatMoves`. ADR 0125.

### 2. What Product and Brand name

| Option | No silent value | One source | Least to build |
| --- | --- | --- | --- |
| Status quo: Evidence and Product name no file | no: they would have no motion, and the table fails | — | nothing |
| As signed: `still`, then `moving` | in part: a line that no test holds (tried) | the values that move are the ones that win | two lines |
| **`moving` alone (chosen)** | yes: each line, taken out, fails four tests or more | yes | one line each |
| `still` in the set that nothing changes, for all | no: a token forgotten in `moving` becomes a cut in Product. The table sees it | yes | the least |

- **Why it wins**: every line does something. **`still.tokens.json` goes back in the lists of Product and Brand with increment 6**: it then holds the signature of 0 ms, which Product needs and Brand wins over with its own file.
- **Runner-up at its best**, as signed: increment 6 would touch only the list of Brand, and the document would equal the signed one. It would win if the signature were built next.
- **Risk**: increment 6 forgets it. Mitigation: its Plan, below, and the table, which then asks each view of Product for the signature.
- **Confirmation**: `TestTokensAreTheSignedOnes`, `TestLinesTravelInTheMovingDoseAlone`.

### 3. How the generated files leave the motion out

| Option | No silent value | Least to build |
| --- | --- | --- |
| Status quo: the group's name in `isLeftOut`, and nothing for the choice | no: the generator refuses the fourth choice, and nothing is written | — |
| The reviewed guard: each dropped view is compared with its twin of the default | in part: no default gives a panic (reproduced) | 30 lines |
| **The same guard, which looks for the view among those it keeps (chosen)** | yes: with no default nothing is kept, so it stops by name | 32 lines |
| Resolve the document without the choice, and compare nothing | no: a colour that only `reduced` changes would vanish | the least |
| Compare the bytes of two written files | yes, but it cannot name the view, as ADR 0120 asks | a second writing of each file |

- **How it works**: it keeps the views of the default and takes `motion` out of their `input`. Then each view, those with `reduced` too, must have among the kept ones a view of the same input and the same tokens, whole. If not, it stops with `errChoice` and the name of the view.
- **What it compares**: the whole tokens, once the motion is left out. The values alone would miss an alias, which the style sheet reads for paper. The cost: a description that differs also stops it. Accepted: two words for one name are a fault too.
- **Where it is called**: in `deriveSheet` and in `deriveViews`, as reviewed. One call in `resolveRoles` is five lines less. It loses because each file says for itself what it leaves out (ADR 0120), and increment 4 deletes the call of the sheet alone.
- **Risk**: a prefix too wide hides another group. Mitigation: a case with a group `motions`.
- **Confirmation**: five cases of `TestRunRefusesFaultsAndWritesNothing`, `TestRunLeavesOutTheMotionAndItsChoice`, `TestGeneratedFilesAreInLine`.

### 4. Which views the tests read

| Option | No silent value | Least to build |
| --- | --- | --- |
| Status quo: 24, with no `motion` | no: the motion of 24 views is read by nobody, and one test goes blind | nothing |
| **48, each with its `motion` (chosen)** | yes: a colour that only `reduced` changes fails the pairs too | one member of `view`; 0.45 s become 0.86 |
| 24, and the motion apart, in 12 views of its own | in part: the pairs and the gaps never see `reduced` | a second list of views |

- **Why it wins**: one list of views, the one of the document. The cost is time: the measures of contrast go from 2232 to 4464. The name of each subtest gains its `motion`, or half of them would read `#01`.
- **Runner-up at its best**: the colours are measured once, since the guard already refuses one that changes. It would win if the tests grew to several seconds.
- **Risk**: with `narrow`, of the works that follow, the views are 60. The tests then take about a second: accepted.
- **Confirmation**: `TestTheViewsOfTheTestsAreEveryChoice`, `TestEveryViewOfTheDocumentIsRead`.

### 5. What holds the values, and what their words promise

| Option | A value changed alone | A value changed with its row | Least to build |
| --- | --- | --- | --- |
| Status quo: the signed table | caught | **missed** | one table |
| **The table, and a test for each promise (chosen)** | caught | caught, but for one | seven tests, about 130 lines |
| Limits in a schema of our own | in part | in part: no schema compares two tokens | a schema and its test |

- **The table** has two columns, *still* and *moving*, and not one for each context: `reduced` and Evidence are then one dose by construction, as ADR 0060 decides. The signature will bring a third.
- **The promises**, each from a signed description or an ADR: no wait, 0 to 300 ms, 200 with less motion (ADR 0057); what leaves is never slower than what arrives; the nearest line rests as far as it is wide; the gaps between the lines narrow towards the edge, where they start and where they rest; a line travels in the moving dose alone; each motion names its curve and never writes one.
- **Not held**: `motion.line.clearance` changed with its row passes, since nothing in the data says what 4 px relate to. `motion.line.start.3` promises "one line of the text away": 28 px is the line of the reading text, and the tokens of the type are not there yet.
- **Runner-up at its best**: the table alone is one place to read. It would win if no value were ever changed in haste.
- **Risk**: the limit of 300 ms stops the signature, which lasts 2600. Increment 6 writes its exception by name (tried: the test stops).
- **Confirmation**: the seven tests of `tokens/motion_test.go`.

### 6. What `contrast.schema.json` says of `motion`

| Option | No silent value | Least to build |
| --- | --- | --- |
| Status quo: the schema is unchanged and its test compares every choice | the test fails | — |
| As signed: it gains `motion` | yes, but it offers a condition that no rule can need | four lines of schema, its edges and its faults |
| **It does not, and the test names that one exception (chosen)** | yes: a rule with `motion` is refused, and any other choice forgotten still fails (tried with `density`) | one constant |

- **Why it wins**: the guard refuses a colour that changes with less motion, so a pair for one of the two could only be a mistake.
- **Runner-up at its best**: the schema would say every choice, with no exception to know. It wins the day a colour changes with less motion, and the guard stops the generator that day.
- **Risk**: the exception hides another choice. Mitigation: it is a name, not a rule.
- **Confirmation**: `TestContrastSchemaNamesTheChoicesOfTheDocument`, whose message says "the document but for motion".

### 7. How a file says the type of its tokens

| Option | No silent value | Least to build |
| --- | --- | --- |
| Status quo, `TestEachFileTypesItsGroups`: one type on each top group | it refuses the signed files: `motion` holds times and lengths, `primitive` colours and a curve | — |
| **Every token has a `$type` in its own file, its own or of a group above it (chosen)** | yes: without it a token would take the type that another file gives | one test, one function |
| A table of prefixes and types | yes, and the type written twice | a row for each new group, in four works |

- **Why it wins**: it asks what the format needs, and names no type. That a value fits its type is refused by the reader. It also takes the signed files of the space, the type and the data as they are (tried).
- **What the old test caught and this one does not**: a group with the wrong type, when the values fit it. The signed table sees that, as each value has a Go type.
- **Risk**: none more. **Confirmation**: `TestEachFileTypesItsTokens`.

### 8. The media that never move

| Option | No silent value | One source |
| --- | --- | --- |
| Status quo: nothing says it | no | yes |
| **`README.md` says it, and `motion.md` for who draws the pieces (chosen)** | in part: words, no test | yes |
| `still` in the files of a sheet, a slide and a cover | yes | no: one dose named by three files more, and the signed form changes |

- **The case**: 12 of the 48 views are a sheet, a slide or a cover of Product or Brand, with `full`, and hold the values that move. `.ai-docs/topics/design/motion.md` says that covers, slides and A4 pages never move. No decision mentions it.
- **Why it wins**: nothing generated holds the motion yet, and the third option changes a signed form.
- **Runner-up at its best**: a program that resolves the tokens for a slide would be right without reading. It wins if one is made.
- **Risk**: such a program moves a slide. The words are the only mitigation: a hope.
- **Confirmation**: none: they are words.

## Conflicts

- **The signed document, against no line that does nothing.** The second wins, in three places of the signed file list and in no value. Each comes back with the increment that needs it.
- **One list of views, against the time of the tests.** The list wins: 0.4 s.
- **Published early, against published whole.** The names enter before the style sheet can draw them, as the measures of a canvas did. Early wins: increments 4 and 5 start from data and not from a report. The changelog says that no generated file holds them.

## Pre-mortem

Six months later, this was undone. The likeliest reasons:

1. **Increment 4 took the word `motion.` out, and the page moved for who asked it not to.** The sheet would then hold the full dose alone. Changed: the Plan says that the guard's call leaves with the word. **A hope until increment 4**, whose test reads the sheet under `prefers-reduced-motion`.
2. **The three other works met this one in the same lines.** Tried: over this draft, 2 of the 3 hunks of the type's draft, 1 of the 3 of the space's and 1 of the 4 of the data's need a hand, all in `cmd/generate/main.go`. Changed: nothing in the code, as both words stay; and Choice 7 takes their files with no row more.
3. **A slide moved.** Choice 8. Changed: `README.md` and the open point.

## Doors and blast radius

| Choice | Door | If it is wrong |
| --- | --- | --- |
| The 11 names `motion.*` | **one-way from 1.0.0** (signed, ADR 0059) | an alias with `$deprecated` for one major version |
| The choice `motion`, `full` and `reduced`, `full` with none made | **one-way from 1.0.0** (signed, ADR 0060) | a major version |
| `motion` outside the `input` of the JSON | one-way from 1.0.0 (ADR 0120, not of this work) | a major version |
| `motion` last | two-way until 1.0.0 (ADR 0125) | a revert: no value changes |
| Files, guard, tests, words | two-way | a revert |

- **Migration**: none now: no product reads them and no version is out. **Backup**: git. **Test before 1.0.0**: the reader must read `$deprecated`; until then the alias is a hope. **The yes of the user** on the names, the choice and the order is still due before 1.0.0.
- **Blast radius**: the generator and the works that follow. No page and no deployment: the generated files keep their bytes. What tells the owner: CI, red.

## Surface

None: no process, permission, network, secret or dependency. `maps` and `reflect` are of the standard library.

## Data and code

One deployment. Every value is in `tokens/`. The code of `cmd/generate` names the choice `motion` and the group `motion.`; `internal/` names neither.

## Tests

All are unit tests, in CI and on the machine of the user: `tokens` takes 0.86 s, from 0.45 (three runs each).

| Test | Confirms |
| --- | --- |
| `TestTokensAreTheSignedOnes`, 48 views | G1, Choices 2 and 5 |
| `TestLessMotionIsTheDoseOfEvidence`, new | G2, ADR 0060 |
| `TestLessMotionHoldsOnAMediumThatMoves`, new | G2, Choice 1 |
| `TestMotionsStartAtOnceAndEndInTime`, new | G3 |
| `TestWhatLeavesIsNeverSlowerThanWhatArrives`, `TestLinesCloseOnTheEdge`, `TestLinesTravelInTheMovingDoseAlone`, `TestEachMotionNamesItsCurve`, new | Choice 5 |
| `TestGeneratedFilesAreInLine` | G4 |
| `TestRunRefusesFaultsAndWritesNothing`, five cases more; `TestRunLeavesOutTheMotionAndItsChoice`, new | G5, Choice 3 |
| `TestModifiersAreTheSignedOnes` | Choice 1 |
| `TestTheViewsOfTheTestsAreEveryChoice`, `TestEveryViewOfTheDocumentIsRead` | Choice 4 |
| `TestContrastSchemaNamesTheChoicesOfTheDocument` | Choice 6 |
| `TestEachFileTypesItsTokens`, in the place of `TestEachFileTypesItsGroups`; `TestEachFileHoldsItsOwnKind` | Choice 7, the new folder |
| `TestRoleNamesFollowTheGrammar`, `TestChangelogNamesTheRoles`, `TestChangelogNamesTheChoices`, `TestDescriptionsNameRolesThatExist` | the names |
| `TestViewsAreEveryChoiceOfTheDocument`, `TestViewsSchemaTakesTheChoicesOfTheDocumentAlone`, `TestReadersOfTheViewsAreToldEachChoice` | the JSON without `motion`, and every other choice in it |
| The official schemas, on the three new files | the format |

The grammar of the names is `motion\.([a-z]+|line\.(clearance|width|(rest|start)\.[1-3]))`: an event is any word, the parts of the lines are a closed list, and `motion.full`, `motion.reduced` or `motion.arrive.evidence` are refused.

**Seeded faults**: 78, one at a time, `source/faults.py`, with their results in `source/faults.txt`. 76 fail a test. The two that do not: an arrival of 300 ms, the edge that is allowed, and the clearance changed with its row (Choice 5). One of them, a new choice, ends in a panic that hides other tests, so the names of its line change from run to run.

What went against the design on the way:

- The first draft kept the reviewed guard. `Plan` read the panic in it, and it was reproduced: the guard was written again, with its message read whole.
- The new guard then passed with its comparison of the inputs taken out. A case was added: less motion that takes the colours of dark.
- Without its `$type`, or with a time in seconds, a file is refused by the reader, and 36 tests or more fail at once: loud, but the first line is the one to read.
- `additionalItems`, a rule of the validator for lists, switched off fails no test, though a curve is such a list: `maxItems` refuses the same curve of five numbers. Nine other rules were switched off, and each fails a test.
- The test of the fonts cannot run in the scratch copy, which has no git repository.

The linter of the repository finds nothing in the Go, nor Biome in the JSON, nor the licence check.

## Plan

**One increment**: `feat(armorer): add the motion tokens`. Two were weighed, the tokens by context first and then the choice: between them the default branch would have motion with no less motion, so they ship together.

It starts from the default branch once the writer of `worktree-sheet-measures` is there. Its draft is `source/motion-tokens.diff`, with `patch -p1` from `armorer/`. It takes the place of `motion.diff` and `motion-before-values.diff` of `.ai-docs/reports/reviews/2026-12-24-design-values-in-the-style-sheet.md`. Without the writer, three of its hunks fail, all in `cmd/generate/` (tried). In this order:

1. **The tests.** `tokens/motion_test.go`, new. `tokens/tokens_test.go`: the member `motion` of `view`, its name, the grammar, the kinds of files, `TestEachFileTypesItsTokens`. `tokens/contrast_test.go`, `constraints_test.go` and `views_test.go`. `cmd/generate/main_test.go`: the six cases or tests. They fail.
2. **The data.** `tokens/motion/constant.tokens.json`, `moving.tokens.json` and `still.tokens.json`, each with its licence. `tokens/primitive.tokens.json`: `primitive.curve.arrive`. `tokens/armorer.resolver.json`: the set `constant`, after `primitive`; the choice `motion`, last; the lists of the contexts, `still` for Evidence and `moving` for Product and Brand; the words. From the signed words two things change: the group of `moving` no longer says "beside its signature", and the set `constant` names the width.
3. **The generator.** `cmd/generate/main.go`: `motionPrefix` in both lists, `leaveOutChoice`, its two calls.
4. **The words.** `CHANGELOG.md`: the choice, the 11 names, and that no generated file holds them. `README.md`: what each name is for, when to take `reduced`, and the media that never move.
5. **The docs, in the same change**, each line that becomes false:
   - `.ai-docs/code/tokens.md`: the files and their table; "Evidence and Product name no file"; `medium` "comes last in the order"; the sentence on `TestEachFileTypesItsGroups` and its row; the groups the changelog is read for; the rows of the motion in "The lines of each work" and "The tests that stop", which go.
   - `.ai-docs/code/tokens/tests.md`: 24 views; what a file of a set holds; "`evidence` … resolves as `product` does"; 2232 measures; the choices of `when`; the reason given for `additionalItems`.
   - `.ai-docs/code/cmd.md`: "the three modifiers", what is left out, "with no filter". `.ai-docs/code/internal/views.md`: one view for each choice of the document. `.ai-docs/code/internal/dtcg.md`: the open point on a time under zero.
   - `.ai-docs/overview.md`, `.ai-docs/topics/design.md`, `CLAUDE.md` and `AGENTS.md`: what `tokens/` holds.
   - `.ai-docs/topics/design/motion.md`: "not built", and the open points of this increment. ADRs 0060 and 0125: the Confirmation is now the code.

**For the others**:

- **The type, the space, the data**: their drafts meet this one in `isLeftOut`, where both words stay. `medium` is no longer last. `narrow` makes 60 views. `TestEachFileTypesItsTokens` takes their files as they are.
- **Increment 4**: takes the word and the guard's call out for the sheet, together. `internal/css` learns a fourth choice and the form of a time.
- **Increment 6**: puts `still.tokens.json` first in the list of Product, and `still` with the signature in the list of Brand. Laid over this draft, four tests stop: `TestTokensAreTheSignedOnes`, `TestRoleNamesFollowTheGrammar`, `TestChangelogNamesTheRoles` and `TestMotionsStartAtOnceAndEndInTime`, which gains the exception of the signature. A third column joins the table.

## Rollout

1. **This report first, alone**, with ADR 0125, by `/consegna`. ADRs 0120 and 0121 come with the branch of the writer: the lines of the register meet there, and all stay.
2. **Then the code**, once the writer is on the default branch.
3. **Effect**: at the merge. Nothing that a product reads changes; old and new do not coexist.
4. **After it**, from `armorer/`: `task test:unit` and `task generate:check`.
5. **Back**: revert the pull request when CI is red on the default branch. Once increment 4 reads the tokens, fix forward.

## To decide

Asked on 2026-12-24, and decided by the manager session on the user's delegation.

| Asked | Its cost, as told | Recommended | Answer |
| --- | --- | --- | --- |
| Which choice goes last, `motion` or `medium` | two decisions of the user conflict; no value changes today | `motion` | **`motion`**, with ADR 0125, which wins on that line of 0053 alone, and a test that fails if the order is turned |
| Two departures from the signed file list: `moving` alone in Product and Brand; `contrast.schema.json` without `motion` | increment 6 touches one line more; the schema has one exception to know | both | **both**; the design says that `still` comes back with increment 6, and the test names the exception |
| The one-way door: the 11 names, and the choice with its values and its default | from 1.0.0 a change is a major version | as signed | **as signed**; the yes of the user is still due before 1.0.0 |

No line of a skill is proposed: a member left out of an input, the case of the panic, is already in the bar of `/progetta`.

## Independent design

One `Plan` subagent designed the same change without seeing this one. It could write no file, so it ran no Go: its trials are a resolver of its own, in memory.

| Choice | It chose | Here |
| --- | --- | --- |
| The order | `motion` last | the same |
| Product and Brand | as signed, `still` then `moving`: increment 6 changes only the list of Brand | `moving` alone, Choice 2: by its own trial no test sees the line |
| The guard | written again, since the reviewed one panics with no default; its message read whole; a case for a group `motions` | **changed to its choice**, all three |
| Where it is called | once, in `resolveRoles` | twice, Choice 3 |
| The views of the tests | 48 | the same |
| The types | a table of prefixes and types | every token has one in its file, Choice 7: no row for each new group |
| The grammar | events open, lines closed | the same |
| `contrast.schema.json` | gains `motion`, as signed | it does not, Choice 6 |
| The media that never move | `README.md`, to confirm | **added to the list by its finding**, Choice 8 |
| The limits | also a fade of 200 with less motion | the same |

## Independent critique

- Level: full, because it adds published names of tokens and a choice. No critic ran here: the two of `/revisiona` read the design. ADR 0125 is marked `PENDING`.
- Plan: options it found and this design lacked: the guard that looks among the kept views, the message read whole, the group with almost the same name, the media that never move. Choices it changed: 3 and 8. Its two claims against the reviewed draft were rerun in Go: both hold.

## Sources

Read on 2026-12-24:

- The code of Armorer at `8fc753fb`, and the writer of `worktree-sheet-measures` at `ab75ff7b` with its changes not yet committed; its `.ai-docs/code/tokens.md`, ADRs 0120 and 0121, and `.ai-docs/reports/reviews/2026-12-24-design-values-in-the-style-sheet.md` with its drafts.
- The signed foundations: `.ai-docs/reports/systems/2026-12-24-motion-foundations.md` and `-2.md`, with their `source/tokens`; `.ai-docs/reports/crits/2026-12-24-design-systems-motion-foundations.md`; ADRs 0053 and 0055 to 0061.
- DTCG 2025.10, by its official schemas in `tokens/testdata/dtcg-2025.10/`: a duration has no lower limit, and a choice may have no default.
- `github.com/google/jsonschema-go` v0.4.4, `jsonschema/validate.go`, in the module cache.
- The Figma file *Personal Brand → Main*, read only: Brand Foundations and Color Specification, but for the old Brand Book frame. It says to use motion "to show a change, guide attention or explain how parts connect", and that the meaning stays clear when motion stops. Nothing there differs from the docs.
- Tools: Go and the browser that `mise.toml` pins, golangci-lint 2.16.0, Biome 2.6.11, REUSE 6.3.0.

Not verified:

- That CSS drops a declaration with a time under zero: it comes from `motion.md`, and was not read again at its origin.
- The full check of CI on the draft: only the Go tests but those of the fonts, the linter, Biome and the licences ran.
- The writer can still change before it is committed: the draft was laid over it as it stood at 23:06.
- Increment 4 was not tried over this draft; the signature and the signed files of the other works were.
