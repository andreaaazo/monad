<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of canvas tokens, 2026-12-24

- Skill: `/progetta`, on increment 1 of `.ai-docs/reports/systems/2026-12-24-composition-of-media-3.md`
- Commit: `f8c6197` of this worktree. The code was read and tried elsewhere, since this worktree is behind: the default branch at `0179696`, "one ink in print" at `7706f22`, and the reader of the type tokens, a prototype at `8640ecf`.

Words used here: a *canvas* is a slide, a cover or a composed A4 page. A *medium* is what a view is read on, a choice of the resolver document: `wide` (a window), `sheet`, and with this design `slide` and `cover`. A *view* is one choice of theme, context and medium. A *measure* is one of the seven signed lengths of a canvas. *DTCG* is the format of the tokens, 2025.10.

ADR numbers cross between branches. A number alone is of this worktree; "main's" is said for the others.

## Summary

- The seven measures enter `armorer/tokens/medium/`, one file for each medium, and `slide` and `cover` become choices of `medium`. `type.claim.unclear` enters with the tokens of the type.
- The reader already takes a token that only some views have. What refuses it is the generator of the style sheet, which now names what it leaves out. A refusal now also names the view.
- One pull request, after "one ink in print" and the reader of the type. The style sheet does not change by a byte. Level: **full**, since it publishes names of tokens.

## Goals

The problem: the measures of the canvases are signed and exist only in a report. The pieces, increment 2, need them as data, with one source.

| Goal | Met when | Seen in the trial |
| --- | --- | --- |
| G1. The 21 signed values, on slide, cover and sheet, and nowhere else | the signed table equals each view, whole, both ways | 24 views, 0 differences |
| G2. The measures fit together | axis, label and the thick part of the tie are those of the signed table, and the ring leaves the node its core | 3 canvases, 12 numbers |
| G3. A token asked for in a view that lacks it is refused, with its name and the view | the test of the message | `map[theme:light]: dtcg: MissingTarget in base.json at role: only` |
| G4. The web page does not change | `task generate:check` | the same bytes as `7706f22` |
| G5. No published name escapes the grammar or the changelog | both tests read every view | today they read the default view alone, and stayed green with seven new names |

The request, part by part:

| Part | Holds | Evidence, and what the design does |
| --- | --- | --- |
| `tokens/medium/` gains `layout` and `mark` for three media | yes | the signed files, reproduced |
| It gains `type.claim.unclear` | yes, **later** | with the signed type tokens it resolves in the 6 views of a cover, of 30, and in no other. Its family, weight and extensions come with increment 2 of the type, so it enters there (the user decided, "To decide") |
| `internal/dtcg` learns to accept a token of some contexts only | **no: it already does** | reproduced: a token added to the sheet alone gives 66 tokens there and 65 in a window, with no error. Nothing is built for it |
| It names the token when asked for elsewhere | in part | it names the token, the file and the path, not the view, which ADR 0076 promises. Choice 4 |
| After increments 1 and 2 of the type | **no, for the seven** | they need `dimension`, from increment 1, and `medium`, from "one ink in print" |
| Tests: sums | **not as written** | the label is "what is left", so margin, thing, gutter and label always fill the canvas: that test cannot fail. Choice 6 |
| Tests: "the gap is the distance named" | not here | it needs `space.*`: it goes to increment 2 |
| Only `tokens/` and `internal/dtcg/` change | **no** | with the data alone, 7 tests fail and the generator stops: `medium cover: neither wide nor sheet` |

Questions asked: the order, and who owns `mark.node`. Both are in "To decide".

## Non-goals

- **The style sheet of the canvases, and the computed measures as values:** increment 2 of the composition.
- **`type.claim.unclear`:** increment 2 of the type.
- **`narrow`:** nothing here has a value for it. It comes with the type, and until then it is refused by name.
- **A function that asks for a token by its path:** nobody calls it yet (principle 10). It enters with its first caller, in increment 2, and refuses like Choice 4.
- **The form:** names, values and media are signed (ADR 0065).

## Choices

The criteria, in order of weight: no silent value (principle 11), one source (principle 9), the least to build (principle 10), what the format already gives (principle 8). Tried in a scratch copy: every chosen option, every status quo, and the separate files of Choice 2. The other cells are read in the code, or inferred from it.

### 1. What ships, and when

| Option | No silent value | Least to build | Waits for |
| --- | --- | --- | --- |
| Status quo: the values in a report | no: a page copies them by hand | nothing | nothing |
| **The seven first, the claim with the type (chosen, the user decided)** | yes | one small change teaches the tests and the generator `slide` and `cover`; the type, the space and the data then add files | two works, one built and one designed |
| All eight, after the tokens of the type, as signed | yes | the same work, inside the largest of the pull requests | a third work, not designed |

- **Why it wins**: the same number of pull requests, and the shared part is learnt on 21 numbers and not on the 195 of the type. The claim is tested where its formula, faces and inks are.
- **Runner-up at its best**: one pull request for one subject, and `slide` is never published without its text sizes.
- **Risk**: the type forgets the claim. Mitigation: ADR 0076 and `.ai-docs/topics/design.md` say where it enters. No test can hold it before that work: a hope.
- **Confirmation**: none; an order ends when it is done.

### 2. In which files

| Option | No silent value | One source | Least to build |
| --- | --- | --- | --- |
| Status quo: the signed `<medium>.layout.tokens.json`, beside the colours | **no**: two files of one medium that declare one token, and the last wins (`resolver/syntax.md:83` of the format) | two files a medium | three files, a rule for the names of files |
| **One file for each medium (chosen)** | yes: a name twice in one file is refused as `Syntax` | one | two new files; `sheet` gains two groups |
| A set for all, with a list of media | no value of a window exists to put in it | one | a list to read and check |

- **Why it wins**: the case is real. The data language has its own `sheet.mark.tokens.json`, with `mark.node` in it. The type and the space already name one file for each medium.
- **Runner-up at its best**: a file of its own is added and removed whole, and two works never touch the same lines. It would win if the reader refused a name twice in one context; it cannot, since Brand does so on purpose, over the dark theme.
- **Risk**: four works edit the same three files. They add groups side by side, so a conflict is of text, and the signed table catches a lost line.
- **Confirmation**: `TestEachMediumIsOneFile`. ADR 0078.

### 3. How a token says in which media it exists

| Option | No silent value | One meaning | Least to build |
| --- | --- | --- | --- |
| Status quo: nothing says it | no | no | nothing |
| **The files that hold it (chosen)** | yes | yes: absent is absent | nothing |
| The list `media` in `$extensions`, as `page.*` of the space and `data.*` | yes | the same words for two needs | the list, its check |

- **Why it wins**: the list hides a value that exists, as the one of a window on a slide. The measures have no value to hide. A list on `mark.node` would also become false when the data gives it one in windows.
- **Runner-up at its best**: one way for the whole system, and a reader of one file sees the media at once.
- **Risk**: once `mark.node` has a value in windows, a slide that forgot its own would take it. Tried: `1.125rem` where 24 px are signed, and two tests fail.
- **Confirmation**: `TestTokensAreTheSignedOnes`, every view.

### 4. What the refusal says

| Option | Who asks knows why | Least to build | Has a caller today |
| --- | --- | --- | --- |
| Status quo: `MissingTarget in type.tokens.json at other: layout.thing` | no: the token does exist, in another view | nothing | yes |
| **`Permutations` puts the view before the refusal (chosen)** | yes: `map[context:brand medium:narrow theme:dark]: dtcg: …` | one line and its comment | yes: the generator |
| The refusal says where the token does live | best: "not in wide, only in cover" | about 25 lines, not compiled | yes, but nobody names such a token |
| A function that asks by path | yes | a function | none |

- **Why it wins**: it keeps what ADR 0076 promises, for the least, and helps with every other refusal of a view. `Resolve` does not need it: who calls it chose the view.
- **Runner-up at its best**, the third: it saves the search for the right medium. It would win once a person meets this refusal often.
- **Risk**: code that compares the text of the error. None does: the tests read the `*Error` inside.
- **Confirmation**: `TestPermutationsNameTheChoiceThatLacksToken`.

### 5. What the style sheet does with them

| Option | No silent value | Least to build | The web page |
| --- | --- | --- | --- |
| Status quo | yes: it stops | nothing | none is made |
| **The generator leaves out by name: the media `cover` and `slide`, the groups `layout.`, `mark.` and `primitive.` (chosen)** | yes: any other medium or group is refused by name | 17 lines added, 6 taken away | the same bytes |
| It keeps the colours, and drops the rest by type | **no**: a new kind of token vanishes unseen | the shortest | the same bytes |
| `internal/css` learns what a canvas is | yes | a field, three checks | the same bytes |
| It writes `layout.*` when a page prints | no: every printed page would get the margins of a composed one | more | changes |

- **Why it wins**: each later work must cross out its own word from the list, on purpose.
- **Runner-up at its best**, the fourth: it would refuse a colour that only a slide changes, which the generator now leaves out. That case is held by a test instead, `TestCanvasesKeepTheColorsOfTheScreen`. The user decided the rule (main's ADR 0054); the next increment moves it into the style sheet, with the canvases.
- **Risk**: `internal/css` reading a measure as a colour, black. It must refuse a token that holds no colour. Whoever joins the reader to the style sheet does it, `source/join.diff`.
- **Confirmation**: `TestGeneratedFilesAreInLine`, and "a token with no color" in `TestWriteRefusesWhatTheSheetCannotSay`.

### 6. Who holds the computed measures

| Option | It can fail | One source | Least to build |
| --- | --- | --- | --- |
| Status quo, the sum of the plan | **no** | yes | a test that proves nothing |
| **Literals in a test: axis, label, core, step (chosen)** | yes: a measure changed together with its row of the table | the formula is in the test until increment 2 | 35 lines |
| A Go function now | yes | yes | code that nothing calls |
| Tokens of their own | yes | no | refused by ADR 0065 |

- **Why it wins**: ADR 0065 asks for this test with the tokens. Four faults that the table misses are caught by it alone.
- **Runner-up at its best**: increment 2 needs the formula, and would find it ready. It will bring it with its caller, and this test then reads it.
- **Risk, open**: the height of a canvas follows from nothing here, so a height changed with its row passes. The review reads it.
- **Confirmation**: `TestMeasuresOfEachCanvasAddUp`.

## Conflicts

- **Ship early, against publish whole.** `slide` and `cover` become public names before their text sizes. Early wins: the names are signed by the type foundations and by the user, and nothing reads them yet.
- **One file, against works apart.** One file wins, because a silent value costs more than a conflict of text.

## Pre-mortem

Six months later, this was undone. The likeliest reasons:

1. **A slide showed a node of 18 px.** The data gave `mark.node` a value in windows, and a merge lost the one of the slide. Changed: ADR 0078 says who owns which value, and the table reads every view. Tried: it fails.
2. **Someone printed a web page with the margins of a composed page.** `sheet` is both, and holds `layout.margin`, 50 px, beside `page.margin` of the space, 48. Changed: the style sheet never writes `layout.*` in print, and the docs say which page each serves: `layout.*` a page composed on a canvas, `page.*` a page whose text flows.
3. **The first real pieces needed other numbers.** Not changed: before 1.0.0 a value changes with a line of the changelog.

## Doors and blast radius

| Choice | Door | If it is wrong |
| --- | --- | --- |
| The names `layout.canvas.width`, `.height`, `layout.margin`, `layout.thing`, `mark.node`, `.ring`, `.tie` | **one-way from 1.0.0** (signed, ADR 0065) | an alias with `$deprecated` for one major version |
| The choices `slide` and `cover` of `medium` | **one-way from 1.0.0** (signed with the type; the user, today) | the same |
| Files, message, generator, tests | two-way | a revert |

- **Migration**: none now, as no product reads them and the version is 0.x. **Backup**: git. **Test before 1.0.0**: the reader must read `$deprecated`, which it refuses today; until then the alias is a hope.
- **Blast radius**: the pipeline and the next increments. No page, no deployment. What tells the owner: CI, red.

## Surface

None: no process, no permission, no network, no secret, no dependency.

## Data and code

One deployment. The measures are data; the code names no measure, only the two groups it leaves out.

## Tests

All are unit tests, in CI and on the machine of the user, under two seconds.

| Test | Confirms |
| --- | --- |
| `TestTokensAreTheSignedOnes`, now 24 views | G1, Choice 3 |
| `TestMeasuresOfEachCanvasAddUp`, new | G2, Choice 6 |
| `TestPermutationsNameTheChoiceThatLacksToken`, new | G3, Choice 4 |
| `TestGeneratedFilesAreInLine` | G4, Choice 5 |
| `TestRoleNamesFollowTheGrammar`, `TestChangelogNamesTheRoles`, now on every view | G5 |
| `TestEachMediumIsOneFile`, new | Choice 2 |
| `TestCanvasesKeepTheColorsOfTheScreen`, new | Choice 5 |
| `TestMeasuresMeanTheSameOnEachCanvas`, new | one description for one name |
| `TestEachFileHoldsItsOwnKind`, `TestEachFileTypesItsGroups` (was `…Colors`), `TestModifiersAreTheSignedOnes`, `TestContrastSchemaNamesTheChoicesOfTheDocument`, `TestEveryRoleHasPair`, now of colours alone | the new groups and media |
| The official schemas, on the two new files | the format |

**Seeded faults**: 58, one at a time, `source/faults.py`, results in `source/faults.txt`. **57 caught, 1 missed**: the height of a slide changed with its row (Choice 6). They hold each value; a member left out, an empty value, an empty file, a file gone, a wrong unit or type; each entry of the generator's list; the message.

What went against the design on the way:

- The first prototype used separate files and dropped them for the reason of Choice 2.
- It missed two faults more: a ring as wide as its node, and a measure read as black. Hence the core in the sums, and the refusal in `internal/css`.
- `TestContrastSchemaRefusesEachFault` used `slide` as its unknown medium. It says `print` now.
- With the window value of the data laid in, `TestEveryRoleHasPair` asked a length for a pair of colours. Fixed.
- `reader.diff` applies on `7706f22`, but `patch` puts one function of `tokens_test.go` inside another, and `internal/css` no longer compiles. `join.diff` repairs both.

The linter of the repository finds nothing in the Go of the prototype, nor Biome in its JSON.

## Plan

**One increment**: `feat(armorer): add the measures of a slide, a cover and a sheet`.

Its draft is `source/canvases.diff`, over `join.diff`, over the `reader.diff` of the type, over `7706f22`; each with `patch -p1` from the root. `/implementa` reads them as drafts. In this order:

1. **`tokens/tokens_test.go`, `tokens/contrast_test.go`**: the 21 literals, the views, the tests above. They fail.
2. **`tokens/medium/slide.tokens.json`, `cover.tokens.json`** with their licences, and `sheet.tokens.json`, which gains `layout` and `mark`; **`tokens/armorer.resolver.json`**: the two choices and the description of `medium`; **`tokens/contrast.schema.json`**: the two words.
3. **`internal/dtcg/permutations.go`** and its test: the view before the refusal.
4. **`cmd/generate/main.go`**: what it leaves out, by name.
5. **`CHANGELOG.md`**: the two choices, the seven names, and that the style sheet does not hold them yet.
6. **Docs, in the same change**: `.ai-docs/code/tokens.md` (the files, one for each medium; the grammar; the views and the counts of measures; what a canvas is), `.ai-docs/code/internal/dtcg.md` (`Permutations`), `.ai-docs/code/cmd.md` (the list), "Canvases" of `.ai-docs/topics/design/composition.md`, and the Confirmation of ADRs 0065 and 0078.

If the reader reached the default branch without the refusal of a token with no colour, it goes here, with its test.

**For the others**, said in ADR 0078 and in `.ai-docs/topics/design.md`:

- **The type, increment 2**: takes `type.claim.unclear` into `cover.tokens.json`. Its word spacing is 0 where the other claims have −0.1, so the test of their formula leaves it out. The signed file has no `$schema`, which our test asks for. It adds `narrow`.
- **The data, increment 2**: gives `mark.node` and `mark.ring` a value in windows, and drops its `sheet.mark.tokens.json`. Its measures go into the files of the media.
- **The space**: nothing changes.

## Rollout

1. **The documents first, alone**: this worktree holds no code. `/consegna` ships it and gives its ADRs new numbers, as 0033 to 0054 exist on the default branch with other subjects. The type foundations go the same way.
2. **Then the code**, from the default branch, in a worktree of its own, once "one ink in print" and the reader of the type are there.
3. **Effect**: at the merge. No generated file changes. Old and new do not coexist, as nothing reads the measures.
4. **After it**, from `armorer/`: `task test:unit` and `task generate:check`.
5. **Back**: revert the pull request. Once the type, the space or the data write in the files of a slide or a cover, a revert would take their choice away: from then on, fix forward.

## To decide

Asked on 2026-12-24.

| Asked | Its cost, as told | Recommended | Answer |
| --- | --- | --- | --- |
| When the seven measures ship: first and alone, or with the claim after the type | `slide` and `cover` are published before the type, a one-way door from 1.0.0 | first | **first** |
| Who owns `mark.node` and `mark.ring`: ADR 0065 says "in no other" medium, the data language gives them a value in windows | four works write in one file for each medium | one name, one place | **one name, one place** (ADR 0078) |

A line of `/sistema-progetta` was proposed too, and accepted: what a plan says of the code is tried on the code. Three rounds of this system said that the reader had to change.

## Independent design

One `Plan` subagent designed the same change, without seeing this one. It could write no file, so it ran no Go: what it says is read, or computed in memory. It found the same two false parts of the request, the same generator, the same clash on `mark.node`.

| Choice | It chose | Here |
| --- | --- | --- |
| Files | one for each medium | **changed to its choice**: the first prototype had separate files |
| The refusal | says where the token lives, 25 lines | the view, one line: ADR 0076 promises no more, and nobody names such a token yet |
| Views of the style sheet | hands over `wide` and `sheet` only | names `cover` and `slide` as left out: its way, a medium nobody listed would vanish in silence |
| The node | twice the ring is less than the node | the core as a literal, in the sums |
| Order | all after the type | the seven first (the user decided) |

## Independent critique

- Level: full, by "adds published names of tokens". No critic ran here: the two of `/revisiona` read the design. ADR 0078 is marked `PENDING`.

## Sources

Read on 2026-12-24:

- DTCG 2025.10, `design-tokens/community-group` at `882ebd6`: `technical-reports/resolver/syntax.md` lines 35, 83 and 317 (the last occurrence wins) and 323 (a context may be empty). Its two schemas, in `armorer/tokens/testdata/dtcg-2025.10/`.
- The code of Armorer at `0179696` and `7706f22`, with Go 1.27.5 through mise, golangci-lint 2.16.0 and Biome with the configuration of the default branch.
- Main's ADRs 0053 and 0054. On their branches: the type (`8640ecf`), the space (`b5a4357`), and the second round of the data, not yet committed that day.
- The Figma file was read earlier the same day for the third round; this increment has no choice of form.

Not verified:

- The second round of the data can still change: its files were read as they stood.
- That increment 2 of the type is built as its report says.
- The full check of CI: only the Go tests but those of `fonts/`, which need a git repository, the linter and Biome ran.
