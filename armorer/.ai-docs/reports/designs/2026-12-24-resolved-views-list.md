<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the resolved views as a list, 2026-12-24

- Skill: /progetta
- Commit: `72e09c73` in the worktree `.claude/worktrees/token-views`, which holds `origin/main` at `123ed705` (the reader of the type tokens, #262).
- Designs again: increment 2 of `.ai-docs/reports/designs/2026-12-23-css-and-json-outputs.md`, whose shape of six views no longer holds (ADR 0053).
- Answers: `.ai-docs/reports/reviews/2026-12-24-resolved-views.md`, its seven findings.

Words used here: a *modifier* is a choice of the resolver document `tokens/armorer.resolver.json` (`theme`, `context`, `medium`). A *view* is one context for each modifier, with every role resolved. The *input* of a view is that choice. A *role* is a colour named by its use, as `color.text.primary`. The *schema* is `tokens/armorer.views.schema.json`, the JSON Schema that says the shape of the file.

## Summary

- `tokens/generated/armorer.views.json` becomes a list: one view for each choice of the resolver document, each with its `input` and its `tokens`. Today that makes 12. No file, schema or test writes the number: a test compares the choices of the file with those of the document.
- The writer stays in `internal/views`, shorter in its rule: it nests nothing, and refuses an input given twice, a token that is no colour, and a colour outside sRGB. What a reader must know stands in the schema and in `README.md`, in the same words.
- Level: full, since a published token interface changes. One increment, no new dependency.

## Goals

The problem: a program that reads no CSS, such as one in Qt, needs each role as a value. The file built on this branch nests `views.<theme>.<context>`, which has no place for `medium`, so it leaves out the sheet: a program that makes a page of A4 would print the states in colour, against ADR 0048.

| Goal | Met when | Seen in the trial |
| --- | --- | --- |
| G1. Every choice of the document is a view, once, with its input | `TestViewsAreEveryChoiceOfTheDocument` | 12 of 12; 24 with `slide` and `cover` laid over, with no line of the writer changed |
| G2. Each role has its signed colour in each view | `TestViewsHoldTheSignedColorsOfTheRolesAlone` | 372 colours, 31 roles in 12 views, 0 differences |
| G3. A program finds one view, or knows that it found none | the example of `README.md` finds one view; the schema refuses an unknown choice | a QML program on Qt 6.10.2 took 372 of 372 HEX, and stopped on an input of two members |
| G4. Whoever reads the file knows which view to take | the sentence of each modifier, whole, in the schema and in `README.md` | 38 changes to those sentences and to the section, one at a time: 35 fail, 3 do not (see "Tests") |
| G5. A new choice cannot enter unseen | the tests fail until the schema and the sentence know it | tried with the canvases, with the type, and with `motion` |

The request as a hypothesis, part by part:

| Part | Holds | What the design does |
| --- | --- | --- |
| A list, each view with its input | yes (the user decided, ADR 0053). The format does the same: "A permutation maps 1:1 to an input" | done |
| Twelve views | **today only**: the canvases add `slide` and `cover`, so 24 | the number comes from the document (asked by the manager session) |
| `type-token-reader` enters soon | it is in `main` since #262, during this run | merged here first; `views.go` reads `Token.Value` |
| Findings 1 to 7 are still to fix | yes for six; the seventh changes form | the table below |

### The findings of the review

| # | Holds | What answers it now |
| --- | --- | --- |
| 1. The schema leaves out paper | **yes, and it weighs more**: the dark sheets are now in the file, `#F0EDF1` on `#121319` | "On a sheet, always light." at the member `theme`, in the schema and in `README.md` |
| 2. No test holds the rule for paper | yes | `TestReadersOfTheViewsAreToldEachChoice` holds the three sentences whole, in both places |
| 3. The section is silent on four things | three as they were; the fourth changed: the PDF of a slide keeps its colours (ADR 0054), so "a PDF is paper" is false | a line each: forced colours, Brand's dark controls, the limits of a role, Brand on paper; the PDF goes in the sentence of `medium` |
| 4. The rest of the section can go wrong with every test green | yes | the member names, the example and each link to a file are tested; the link to a heading is not |
| 5. Two words of each component | yes | the four descriptions whole, `hex` too |
| 6. Two edges are no edges | yes | a chroma of 5, and the role `color.data.series.10.hover.focused` |
| 7. The same choice twice, the last wins | **in another form**: a list loses nothing, but a reader finds two views | `ErrTwice` refuses it, by its input; `Levels` and `ErrInput` have no more reason and go |

## Non-goals

- **Tokens that are no colour.** The type, the measures and the motion get their form in this file with the work that brings them. Until then the writer refuses them by name.
- **Fewer views.** 12 views hold 6 different sets of colours. All are written (the user decided, ADR 0053), so that a reader needs no rule of ours to know which are equal.
- **A choice of the view for the reader:** no default and no place in the file. A default would let a program skip the preference of the system.
- **A library that reads the file** for Qt or any other: no product exists (principle 10).
- **A check of the links of the whole repository:** a wider change, not asked.

## Choices

Weights, stated once: a program takes the right colour or stops (principle 11): 35; one source for each fact (principles 9, 12): 25; essential only (principles 8, 10): 20; caught at the lowest level (principle 4): 10; reversible (principle 17): 10. Every option is two-way until 1.0.0 and one-way after, so the last separates none and has no column. "Tried" means in a scratch copy of `72e09c73`.

### 1. What a view looks like

```json
{
  "input": { "context": "product", "medium": "wide", "theme": "dark" },
  "tokens": {
    "color.state.error": { "colorSpace": "oklch", "components": [0.84, 0.05, 27], "hex": "#EABFB9" }
  }
}
```

| Option | The right colour, or a stop | One source | Essential only | Lowest level |
| --- | --- | --- | --- | --- |
| Status quo: `views.<theme>.<context>` | no: the sheet is lost | the depth is in the generator | — | a test of the six |
| **`input` and `tokens` (chosen; decided by the manager session on the user's delegation)** | one comparison of the whole `input` | the names of the format, and of `dtcg.Permutation` | one map for every type to come | the literal file |
| `input` and `colors`, a sibling for each later type | the same; a typed reader of `colors` never meets another type | the same | one public name for each type | the same |
| The three choices beside the colours, with no `input` | a new modifier can take the name of another member | the names of the document at the top of a view | one level less | the same |
| One text as key, `dark/product/wide` | a reader must know the order of the parts | an order of ours | the shortest | the same |

- **Why it wins**: with members sorted by RFC 8785, `input` comes before `tokens`, so a person who finds an input reads its own colours under it. The resolver of Terrazzo gives the same two names for each permutation.
- **Runner-up at its best**, `colors`: a reader in a typed language maps it to one type. It breaks on `tokens` the day a text style enters. It loses because every type would add a public name, and because `input` would then come after 280 lines of colours, right above those of the next view (tried). Undoing that needs another encoder (Choice 3).
- **Wrong if** the first reader is typed and cannot filter by the start of a name.
- **Rejected**: the other two lose on the first weight.
- **Risk**: a reader matches only the members it knows. With a fourth modifier laid over the file, three members found two views, and the whole input none (tried). Mitigation: `README.md` says "by its whole `input`", held by a test; that a program does so is a hope.
- **Confirmation**: `TestWriteGivesTheWholeFile`.
- **Critique**: PENDING, as for each choice below: the critics of `/revisiona` read this design.

### 2. How many views, and who says it

What each form of the schema does with one change to the real file (tried, Python `jsonschema` 4.19.2):

| Change | **No number (chosen)** | 12 as least and most | `contains`, one for each choice | Twelve fixed places |
| --- | --- | --- | --- | --- |
| A view less | **taken** | refused | refused | refused |
| The input of one view on the colours of another | **taken** | taken | refused | refused |
| A view twice, or one written over another | refused | refused | refused | refused |
| No view; an unknown medium | refused | refused | refused | refused |
| Another order, which is no fault | taken | taken | taken | refused |
| Lines of the schema | 132 | 133 | 327 | over 900 |
| When a medium enters | one word | one word and the number | six more entries | six more places |

- **Chosen** (the manager session asked that the number come from the document): the schema asks for one view at least and no two equal. `TestViewsAreEveryChoiceOfTheDocument` compares the inputs of the file with those that `Permutations` gives, one by one.
- **Why it wins**: on the second weight. A number in the schema is a copy that is false when the next medium enters.
- **It loses** on the first weight, by the two bold cells: a schema alone does not see a file cut short. Our test does, and a reader finds no view and stops. Status quo, six names at fixed places, sees it too.
- **Runner-up at its best**, `contains`: the only full promise in any order, for whoever checks a file that we did not write. Nobody does. A schema made from the document was weighed too: it would follow each mistake of the document, so the contract stays written by hand.
- **What stays by hand**: the values of each modifier, closed. A new one needs a sentence for its reader, so a person must come here. `TestViewsSchemaTakesTheChoicesOfTheDocumentAlone` says when.
- **Confirmation**: the two tests named, and `TestViewsSchemaRefusesEachFault`.

### 3. What the writer refuses, and its bytes

| Option | The right colour, or a stop | Essential only | Lowest level |
| --- | --- | --- | --- |
| Status quo: `Levels` and `ErrInput` | refuses a modifier more, less or misnamed | a list of modifiers a third time | unit |
| **Refuses an input twice, a token that is no colour, a colour outside sRGB (chosen)** | what would give a reader two answers or none stops | 3 rules | unit |
| Checks nothing, and leaves it to the schema and the tests | the schema takes an input twice with other colours | the shortest | the tests of the data |
| Skips a token that is no colour | **no**: a type would vanish in silence | short | none |

- **Why it wins**: the writer cannot know which modifiers are right (principle 12), but it knows that two views with one input have no reader.
- **What the writer lets through**, each tried: no permutation, no input, no tokens. Each gives a file that the schema refuses. A name given twice in one permutation keeps the last, but `internal/dtcg` refuses it before: a member twice, or a token inside a token.
- **The bytes** stay those of RFC 8785 with an indent, as `internal/dtcg` writes them. The runner-up writes the members in the order of the Go types, with `json.Deterministic`: the same lines in another order (tried), and one error branch less. Go says of it that the bytes are not guaranteed "across different builds of a program", so an update of Go could turn `task generate:check` red with no change of ours.
- **The views** come in the order of `Permutations`, which is no promise to a reader. The default first was weighed: a program that wrongly takes the first view would seem right on the screen. Now it gets a sheet of Brand, and sees its mistake.
- **Confirmation**: `TestWriteRefusesWhatTheFileCannotSay`, `TestRunRefusesFaultsAndWritesNothing`.

### 4. Which view a program takes, and where it reads so

| Member | The sentence, in the schema and in `README.md` |
| --- | --- |
| `theme` | Take the choice of the reader, then the preference of the system, then light. On a sheet, always light. |
| `context` | Take evidence, unless the work is a product or carries the brand. |
| `medium` | Take wide, unless it is a page that is printed or a page of A4, its PDF too: then take sheet. The PDF of a slide or of a cover is wide. |

| Option | The right colour, or a stop | One source |
| --- | --- | --- |
| Status quo: the schema says the theme, `README.md` says the rest | paper is lost to who reads the schema (finding 1) | two halves |
| The schema alone | who starts from `README.md` misses it | one place |
| **Both, the same words, held by one test (chosen)** | whoever starts from either has the rule | two places that cannot differ |
| The dark sheets left out of the file | a program cannot take one | a hole in "one view for each choice", and a rule in the generator |

- **On a sheet, always light** (decided by the manager session on the user's delegation): the rule a web page has (ADR 0040). The runner-up, light only when it is printed, leaves a dark A4 PDF to who reads on a screen; whoever makes a PDF does not know where it is read.
- The test ties each sentence to the values of its modifier: with `slide` in the document it has no sentence for `medium`, and fails (tried).
- **What stays in `README.md` alone**: the look-up, forced colours, the controls in Brand, the limits of a role, Brand on paper.
- **Confirmation**: `TestReadersOfTheViewsAreToldEachChoice`, `TestReadmeTellsAProgramWhatTheFileCannot`.

### 5. What other works bring

Each signed set of data was laid over the draft; the tests named are those of the views that fail.

| Work | What happens | What that work changes |
| --- | --- | --- |
| The canvases, `slide` and `cover` (`.ai-docs/reports/designs/2026-12-24-canvas-tokens.md`) | **its draft drops them from this file too**: `isCanvas` stands in `resolveRoles`, which both outputs use. 12 views for 24 choices, four tests fail | `isCanvas` moves into `deriveSheet`: then 24 views, and the style sheet keeps its bytes. The two values and the sentence of `medium` in the schema, in `README.md` and in the test: then all is green |
| The type (its signed files) | `task generate` stops: `type.body in map[…] holds a value that is no color` | leaves `type.` out by name in `cmd/generate`, as the canvases do with their groups, until its form in this file |
| `motion` and five media together | 60 views, 17,346 lines, 384 kB; six tests fail | decides whether `motion` belongs in a file of colours |

- **Options for what is no colour**: refuse it here and leave its group out by name in the command (chosen, and what the canvases chose); keep the colours by type, which loses a new type in silence; give it a form now, which is speculative.
- **Whoever merges second** does the first row. The test says so by itself, in either order.

### 6. How it ships

- **One increment, on this branch, now that the reader is in `main`** (decided by the manager session on the user's delegation). The runner-up, before the reader, would have made that work correct `views.go`.
- The six-view file never reached `main`, so `CHANGELOG.md` says one line under "Added", rewritten, and none under "Changed".
- The increment edits 655 lines without the generated file and the docs of Claude; the whole pull request is 1,266. It is not cut: the writer, the schema, the tests and the section fail without each other.

## Conflicts

- **A strict schema, against one source for the number.** One source wins (Choice 2); the test takes the strict part.
- **A small file, against a reader with no rule.** The reader wins: half of the views repeat another (ADR 0038).
- **Every choice in the list, against no dark sheet to take by mistake.** Every choice wins; the sentence guards the rest.

## Pre-mortem

1. **A program printed a dark sheet.** It matched the theme and never read the sentence. Changed: the sentence stands at the member `theme` itself, not in a note above it. No test of ours can see a program.
2. **Slides vanished from the file.** The two works merged, and the filter of the style sheet cut both outputs. Changed: the choices are compared with the document. Tried: it fails.
3. **The first text style stopped every generated file.** It does, on purpose: both writers refuse it. Changed: the plan writes into `.ai-docs/topics/design/type.md` that two outputs stop, not one.

## Doors and blast radius

| Choice | Door | Plan |
| --- | --- | --- |
| `views` as a list; the names `input` and `tokens`; the rule of the sheet | two-way today, **one-way from 1.0.0** (ADRs 0011 and 0012) | then a major version: the new member beside the old for that version, and the next one takes the old away. Backup: git holds each version. Test before the release: `TestWriteGivesTheWholeFile` with both members |
| The closed values of `medium` | the same: an old copy of the schema refuses a new value | `slide`, `cover` and `narrow` enter before 1.0.0 |
| No number in the schema; the refusals; the bytes | two-way | revert |

Blast radius: the repository. No program reads the file. If it is wrong, a page of ours shows a wrong colour only once a product is built on it; the tests of the data tell the owner first.

## Surface

None. The command reads the same files and prints to its output; nothing listens, runs with privilege, or keeps data.

## Data and code

One deployment. The choices, the colours and their number are data (`tokens/`). The writer names no role, theme or medium (principle 12).

## Tests

All run on the machine of the user, with `task test:unit`, and in CI.

| Test | Level | It confirms |
| --- | --- | --- |
| `TestWriteGivesTheWholeFile`, `TestWriteDoesNotDependOnTheOrderOfTheTokens` | unit, `internal/views` | Choices 1 and 3: every byte |
| `TestWriteRefusesWhatTheFileCannotSay`: an input twice, a length, no value, a colour just outside sRGB | unit | Choice 3, each whole message |
| `TestRunRefusesFaultsAndWritesNothing`, its case "a size among the views" | unit, `cmd/generate` | Choice 5 |
| `TestViewsAreEveryChoiceOfTheDocument` | data, `tokens/` | G1, Choice 2 |
| `TestViewsHoldTheSignedColorsOfTheRolesAlone` | data | G2 |
| `TestViewsSchemaRefusesEachFault`, `TestViewsSchemaTakesItsEdges`, `TestViewsSchemaTakesTheChoicesOfTheDocumentAlone`, `TestViewsSchemaSaysWhatAColorHolds` | data | Choice 2, findings 5 and 6 |
| `TestReadersOfTheViewsAreToldEachChoice`, `TestReadmeTellsAProgramWhatTheFileCannot`, `TestReadmeLooksUpAColorThatTheViewsHold`, `TestReadmeOfTheViewsLinksToWhatIsThere` | data | G4, Choice 4, findings 1 to 4 |

**Seeded faults**: 96, one at a time, in the writer, the command, each constraint of the schema and each sentence; results in `source/faults.txt`. **93 caught, 3 missed**, all words of `README.md`: the link to the heading "On paper", "may differ tomorrow", and "It may still change". They go in the list of what no test holds. A first round also left alive `"type": "string"` beside each `enum`: a keyword that said nothing, so it is gone.

**The checks of the six-view design that go**, each with its fault seeded again:

| Dropped | Its fault now | What fails |
| --- | --- | --- |
| `ErrInput`: a modifier less | `medium` taken out of each input | the writer stops: "given twice" |
| `ErrInput`: a modifier more | `motion` in the document | six tests, the schema among them |
| `ErrInput`: a modifier misnamed | `context` called `place` in the document | six tests, the schema among them |
| The schema without a dark theme, a light one, or one of the three contexts | the sheets left out of the file | `TestViewsAreEveryChoiceOfTheDocument` and two more; **no more the schema** |
| The views in another order give the same file | the views reversed | `TestViewsAreEveryChoiceOfTheDocument` |
| A theme or a context as text | a view, an input or `tokens` as text | `TestViewsSchemaRefusesEachFault` |

The linter of the repository finds nothing in the Go of the draft.

## Plan

**One increment**: `feat(armorer): write the resolved views of the colour roles`. The draft is `source/views.diff`: it applies on `72e09c73`, and lacks only the generated file, which `task generate` writes.

1. **`tokens/armorer.views.schema.json`**: the list, with the view inside `items`, `input` closed, a sentence at each of its members, `tokens` by the pattern of the names.
2. **Tests**: `internal/views/views_test.go`, `cmd/generate/main_test.go`, `tokens/views_test.go`. They fail.
3. **`internal/views/views.go`**: `File{Schema, Description}`, the types `view` and `color`, `ErrTwice`; `Levels`, `ErrInput` and `descend` go.
4. **`cmd/generate/main.go`**: `deriveViews` hands over every permutation; its filter on the screen goes.
5. **`task generate`**: 3,462 lines, 76.6 kB.
6. **`README.md`**, "Colours outside a web page", and the line of **`CHANGELOG.md`**, both in the draft.
7. **Docs, in the same change**, each line that the list makes false:
   - `.ai-docs/code/internal/views.md`: the six views, `Levels`, `ErrInput`, "found by theme, context and role", the 48 faults and the 14 keywords, the schema by name of theme, "the 180 HEX". It gains what a new medium must change (Choice 5) and which form of the schema sees what (Choice 2).
   - `.ai-docs/code/cmd.md`: "The views are those of the screen alone".
   - `.ai-docs/code/tokens.md`: "six views" in "The files"; in "What no test holds", the three sentences above. It is at 299 lines of 300: a line goes for each that enters.
   - `.ai-docs/overview.md`: "for every theme and context of a window", twice.
   - `.ai-docs/topics/design.md`: "next" in "Outputs", and the open point "Left of the outputs", which closes.
   - `.ai-docs/topics/design/type.md`: "The tokens cannot enter alone" names the style sheet; the views refuse them too.
   - `CLAUDE.md` and `AGENTS.md`: read, nothing false.
8. **ADR 0117**, written with this design, gets its critique from the review.

## Rollout

- It takes effect when the pull request is merged: a file in the repository, with no release and no consumer. Nothing runs old beside new.
- After the merge, from `armorer/`, each run as written, the last two on the draft:
  - `task generate:check`: silent, the files are in line;
  - `jq '.views | length' tokens/generated/armorer.views.json`: 12, or 24 once the canvases are in;
  - `jq -r '.views[] | select(.input == {"context": "product", "medium": "wide", "theme": "dark"}) | .tokens["color.state.error"].hex' tokens/generated/armorer.views.json`: `#EABFB9`.
- Signal to go back: a red `main` on a test of the views. Back: revert the pull request.

## To decide

Asked on 2026-12-24 to the session `manager-sessioni-claude`, which answers for the user. Each answer is decided by the manager session on the user's delegation.

| Asked | Its cost, as told | Recommended | Answer |
| --- | --- | --- | --- |
| The member that holds the colours: `tokens` or `colors` | a major version to change it from 1.0.0 | `tokens` | **`tokens`**: it holds when type and measures come; one-way from 1.0.0 |
| The theme on a sheet, for a program: always light, or light only when it is printed | a dark A4 PDF is not made; or one more rule for the reader | always light | **always light**: the rule already signed (ADR 0040), one for pages and programs |
| To ship after `type-token-reader`, or before | before, that work corrects `views.go` | after | **after**: it is in `main` with #262 |

With the answers came one request: the number of views comes from the resolver document and is written nowhere, since the canvases may add media. It is Choice 2.

**Proposal, not applied.** It changes a skill, so it waits for the user in person; the manager session brings it to them.

- Where: `.claude/skills/revisiona/SKILL.md`, "Phase 3: judge".
- Text: "Before the verdict, fetch the default branch again and read what it gained since the run began: a decision there can end the work."
- The fault: the review of the six views said "ready with fixes" at 04:30, and ADR 0053, in `main` since 04:28, had ended that design.
- No case for `.ai-docs/evals/`: a seeded diff has no default branch that moves.

## Independent design

One `Plan` subagent designed the same change without seeing this one. It ran no Go: its trials are in memory, on the committed file.

| Choice | It chose | Here |
| --- | --- | --- |
| The colours | `colors`, a map for each type | `tokens`: Choice 1 |
| The bytes | the order of the Go types, with `json.Deterministic` | RFC 8785: with `tokens` the reason for the other order is gone, and Go does not promise those bytes (Choice 3) |
| The schema | 12 as least and most, and no two views equal | no number (the manager session asked) |
| An input twice | refused by the writer | **changed to its choice**: this design had left it to the tests |
| The view in the schema | inside `items`: draft-07 ignores a description beside a `$ref` | **changed to its choice** |
| A slide until `slide` exists | takes `wide`; it asks the owner to confirm | ADR 0054 settles it (the user decided) |
| The rest: `input` as an object, the whole input to find a view, both places for the sentences, one pull request after the reader | the same | the same |

Its five failures in six months are in the pre-mortem, or in "Doors" (`narrow`).

## Independent critique

- Level: full, by "a published token or component interface added, renamed or removed". No critic ran here: the two of `/revisiona` read the design. ADR 0117 is marked `PENDING`.
- Plan: options this design did not have: an input twice refused by the writer, the choices beside the colours with no `input`, the default view first. Each is weighed above. Choices it changed: `ErrTwice`, and the view inside `items`. Cost: 223,130 tokens, 5 minutes.

## Sources

Read on 2026-12-24:

- The project at `72e09c73`: `CLAUDE.md`, `.ai-docs/principles.md`, the checklist of `/revisiona`, `.ai-docs/overview.md`, the docs of each path in the plan, ADRs 0011, 0012, 0038, 0040, 0048, 0050, 0053, 0054, 0060; the two reports it answers; the design and the draft of the canvases; the signed files of `.ai-docs/reports/systems/2026-12-24-type-foundations/source/tokens/`.
- DTCG, `design-tokens/community-group` at `882ebd6`: `technical-reports/resolver/terminology.md` ("A permutation maps 1:1 to an input"), `inputs.md`, and the Color module (`hex`, a fallback of 6 digits).
- Terrazzo at `f4418d2`: `packages/parser/src/resolver/create-resolver.ts`, whose `resolveAllPermutations` gives `input` and `tokens`.
- Go 1.27.5: `go doc encoding/json/v2.Deterministic`, `go doc encoding/json/jsontext.Value.Canonicalize`.
- `github.com/google/jsonschema-go` v0.4.4, `validate.go`: the keywords used. Python `jsonschema` 4.19.2. golangci-lint 2.16.0 with the configuration of the repository. Qt 6.10.2, `qml`.

Not verified:

- The draft in the repository itself: in the scratch copy the test of the fonts cannot ask git, and it is no part of the change. `/implementa` runs the whole verify.
- The canvases whole: their draft was cut on an older commit, so five of its files were rejected in part. What the views need of it (the document, the media, the generator, the list of views in the tests) was laid by hand; its other tests were not run.
- A typed program, and one in C++, on the list: only QML read it.
