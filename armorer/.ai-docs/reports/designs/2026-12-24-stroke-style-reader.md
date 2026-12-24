<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the reader of a line, 2026-12-24

- Skill: /progetta
- Commit: `80e0b4b` in the worktree `.claude/worktrees/space-and-shape`. The code lands on the default branch, read and tried at `d33ba74`.
- Designs: increment 1 of `.ai-docs/reports/systems/2026-12-24-space-and-shape-foundations-3.md`.

## Summary

- `internal/dtcg` learns one more type of the format, `strokeStyle`, how a line is drawn: its eight names, as `dashed`. The other form of the type, an object with the lengths of the dashes, is refused by name.
- One function, called from `readToken` beside the one of the text styles; one Go type, `StrokeStyle`, with its eight names as constants. No file of tokens, generated file or published name changes.
- One pull request, after the reader of the type (`.ai-docs/reports/designs/2026-12-24-type-token-reader.md`, on the branch `worktree-type-foundations-landscape`, designed and not built). Level: normal, since every door is two-way and the change reaches only the pipeline.

## Goals

The problem: the signed foundations of space and shape hold one line that is no length. `edge.off`, "What does not answer: disabled, or behind an open dialog", is `dashed` (`source/tokens/space.tokens.json` of the third round). The reader refuses its type by name, so the file of the space does not load.

| Goal | Met when | Seen in the trial |
| --- | --- | --- |
| G1. The signed line resolves | the signed files of the space give `edge.off` = `dashed` in each view | 30 views, 30 times |
| G2. The eight names are taken, all else is refused for its own reason | each fixture of the official suite with a `strokeStyle` ends as its purpose says; no text is judged otherwise than by the official schema | 19 rows change, all end as written; 20,000 texts near the eight names, 0 differences |
| G3. A line can name a line, and never stands for another type | an alias between two lines resolves; a line that names a size, and a size that names a line, are refused | three tests |
| G4. Nothing else changes | every other test passes unchanged; the two generated files keep their bytes | both |

The request as a hypothesis:

| Part | Holds | What the design does |
| --- | --- | --- |
| Eight names; the object refused by name | yes: Format, "Stroke style": one of eight words, or an object with `dashArray` and `lineCap` | as asked |
| Five files, and 19 rows: 8 taken, 1 a wrong value, 10 not read | yes, and two docs | as asked |
| The code of the trial, `source/plan/1-reader.patch` of that report, can be built as it is | **no** | its tests passed, but the shared lint was not run: `readValue` reaches complexity 13, and 10 is the most. Two planted faults passed its tests: `none` added to the words, and the wrong name of the type. It holds a line of `valueKinds` that nothing reads. Its object was not valid by the format, for an empty list, so it did not show that the form alone is refused. `source/stroke.diff` replaces it |
| It comes after the reader of the type | yes: `Value`, `read.go` and the type rule are born there; on the default branch alone the diff does not apply | "Rollout" says what to look for before starting |

No question was open before the options: the form is signed, and the reader of the type leaves `strokeStyle` to the work that needs it. The two asked at the end are in "To decide".

## Non-goals

- **The object form:** no file of ours uses it, and a border of CSS cannot draw it.
- **Which line the system uses:** the tests of `tokens/` hold the signed value, increment 3.
- **Writing a line in the style sheet:** increment 2. `Write` of `internal/dtcg` goes on writing colours only.
- **`border`,** the type that holds a line, a colour and a width: no signed token has it.
- **Room for the types of motion:** a duration and a curve are parts of `transition`, and their own work splits `readValue` (Choice 3).

## Choices

Weights, stated once: correct to the format, refusing by name (principle 11): 30; essential only (principles 8, 10): 30; caught at the lowest level (principle 4): 25; consistent with the project (principles 3, 13): 15. Every option is internal and one revert undoes it, so "reversible" separates none and has no column.

### 1. How much of the type

| Option | Correct | Essential |
| --- | --- | --- |
| Status quo: refused | the signed file does not load | nothing to do |
| `dashed` alone, the other seven `Unsupported` | yes, and closest to the rule of the subset | more code, not less: the eight are listed anyway, to tell a wrong word from one not used |
| The eight names; the object `Unsupported`, "strokeStyle as an object" (chosen) | yes | one list, one function |
| The object read as the nearest name | the format says that a tool that cannot draw a value "should" take the closest one, with `dashed` as its example. It speaks of showing and exporting; in a reader it is a silent fallback (principle 11) | one rule more |
| Both forms | yes | a list of lengths, each maybe an alias, and three ends of a line, for a value nobody writes |

- **It departs from the letter of ADR 0023,** and says so: the subset refuses as unsupported "each unused feature", and seven of the eight names are unused today. They enter together because they are one closed list, asked whole by the signed plan. `.ai-docs/code/internal/dtcg.md` gets this sentence, or its rule would be false.
- **Risk:** a word of a style sheet that the format lacks, `none` or `hidden`, written by habit. Each has its test.
- **Confirmation:** eight fixtures of the suite, one for each name; seven refusals of ours.

### 2. What the value is in Go

| Option | Correct | Essential | Lowest level | Consistent |
| --- | --- | --- | --- | --- |
| A text type, `StrokeStyle`, its eight words in a list inside the reader | yes | 10 lines less | a wrong word in a file is found when it is read; one in our code compiles | with nothing: the 18 words of the weight are listed only to be refused |
| The same type with eight constants, and the list made of them (chosen) | yes | each constant is used, by the list | the compiler also sees a misspelt name in the generator and in the signed table, which write the word by hand | as `Unit`, with `Pixel` and `Rem`: the other closed set that becomes a value |
| A structure with room for the object | yes | room for what is refused | it can hold both forms at once | against the closed union of principle 3 |

- **Why it wins:** "an enumeration over a string" (principle 3), and the pattern of the package. The draft had chosen the first; the critic showed that its reasons did not hold.
- **The strongest case for the first:** seven of the exported names have no reader outside the package, and Go still lets any text become a `StrokeStyle`. It would win if nobody wrote the word in Go; increments 2 and 3 both do.

```go
const (
	Solid  StrokeStyle = "solid"
	Dashed StrokeStyle = "dashed"
	Dotted StrokeStyle = "dotted"
	Double StrokeStyle = "double"
	Groove StrokeStyle = "groove"
	Ridge  StrokeStyle = "ridge"
	Outset StrokeStyle = "outset"
	Inset  StrokeStyle = "inset"
)
```

### 3. Where the reader reads it

`readValue`, of the reader of the type, picks the function of each type. Its cyclomatic complexity, the count of the ways through a function, is 9; the shared lint allows 10. The four were written and linted, with the words still a list:

| Option | Lint | Lines of `read.go` | Consistent |
| --- | --- | --- | --- |
| The trial of the plan: three cases in two functions | 13: refused | +18, −5 | the rule of one type in three places |
| One case in `readValue`, and a function | 11: refused | +27 | as the other types |
| `readValue` split in two, and a function | passes | +45, −10 | as the other types, with room for more |
| A case in `readToken`, and a function (chosen) | passes | +28; +26 with the constants | as the text styles, the other type that is part of none |

- **Why:** a line, like a text style, is part of no type we read, so it needs no place among the parts. No line of the type's reader changes in `read.go`.
- **Runner-up:** the split. It wins with the next type that is a part of another: that work makes it, and may move the line there.
- **The order inside the function:** a pointer (`$ref`), the object, any other kind, then the word: what is unsupported before what is wrong, as the reader does.

### 4. In which pull request

| Option | Essential | One change, one increment |
| --- | --- | --- |
| Its own, after the reader of the type (chosen, the user decided) | one more pull request | yes |
| Inside the reader of the type | one less | no: that design leaves it out by name, "each enters with the work that needs it" |
| With the tokens of the space, increment 3 | one less | no: a revert of the tokens would take the reader back |
| Before the reader of the type, with a `Value` of its own | the union, the aliases and the type rule written twice | no |

## Conflicts

- **The subset "only what is used" against a closed list whole:** the list wins, since cutting it costs more code (Choice 1).
- **Every type read alike against the smaller change:** the smaller change, since nothing needs the room today (Choice 3).

## Pre-mortem

1. **The reader of the type was built otherwise than its draft, and this diff did not apply.** The design is the rule and the tests; the diff is a draft. "Rollout" says what must be there before starting.
2. **A disabled control lost its dashes, and nobody was told:** a reader of tokens skipped what is no colour. Whoever joins the reader of the type to the style sheet makes it refuse such a token, as in the draft of the canvases (`source/join.diff` of that design, on `worktree-level-references`). The resolved views of `worktree-token-views` read `token.Color` today, so the compiler will name that place. Changed: "Plan" says who writes the line there.
3. **Someone needed dashes of a given length.** The refusal says "strokeStyle as an object", and the doc says why.

## Doors and blast radius

| Choice | Door | If it is wrong |
| --- | --- | --- |
| 1 to 4 | two-way: an internal package, no data kept, no name published | the tests or the build of Armorer stop, before any merge |

No deployment is reached. `edge.off` and its value are signed already, and this change does not touch them.

## Surface

None: nothing listens, no permission, no new source of code, no key.

## Data and code

One deployment, none today. The value stays in `tokens/`; the reader knows the words of the format and no name of ours.

## Tests

All are unit tests, run on the machine by `task test:unit` and in CI.

| Test | Confirms |
| --- | --- |
| The official suite, 19 rows changed. 60 of 147 invalid fixtures end on their own fault, 59 with the reader of the type; 19 of 103 valid ones are read, 11 with it | Choice 1, G2 |
| `TestLoadRefusesEachValueByItsFault`: `none`, `hidden`, an empty text, `Dashed`, a valid object, a list, a `$ref`, each with its kind, path and detail | Choice 1, G2 |
| `TestResolveReadsEachType`: a line | Choice 2 |
| `TestResolveGivesTheLineThatAnotherNames` | Choice 3, G3 |
| `TestResolveRefusesAnotherType`: a line that names a size, a size that names a line | G3 |

G1 has no test here: the signed file enters with increment 3, whose `TestTokensAreTheSignedOnes` holds it. G4 is held by the tests of today and by `task generate:check`; it was not broken on purpose.

Tried on `source/stroke.diff`, beyond the tests:

- **Each word, constant and condition broken, one at a time,** with the two halves of G3 in the type rule: 45 changes, 44 seen. The one not seen adds a ninth word, `dash`: no test sees it until a file uses it. Then `TestOfficialSchemasTakeEachFile` does: tried over increment 3. Accepted: the list is eight fixed words.
- **20,000 texts made from the eight names,** a letter added, changed or lost, or braces around: taken and refused as the official schema and the rule of the braces say. The list has the words of the schema, in its order.
- **The value empty or partial:** `null`, `true`, `1`, `[]`, `{}`, the object with either member alone, `""`, `"{}"`, `"{dashed"`: each refused by name. A token with a type and no value is a group, as today.
- **Two bases:** the default branch with the reader of the type, and "one ink in print", as built at `e8f9f5a`, with it. The same diff applies on both, and the tests pass. The lint gives 0 issues on the second; on the first it gives 5, all in the few lines written here to join `internal/css` and its tests to the reader, none in `internal/dtcg`. The two generated files keep their bytes on the second.
- **Increments 2 and 3 of the plan,** over this form: on the base of the third round they apply and every test passes. On "one ink in print" as built they do not compile: `internal/css` now holds a `role` where increment 2 expects a token. This increment is not touched; the design of increment 2 starts from there.

These trials were scripts of this run, not kept. The two tests of `tokens/` that open a browser ran too, with the headless Chromium 159.0.8154.112 of the machine.

## Plan

One increment, one pull request, green and reverted alone: `feat(armorer): read how a line is drawn`.

`source/stroke.diff`, in the folder of this report, holds it whole. From the root of the repository, `git apply --unidiff-zero` or `patch -p1` applies it over the reader of the type. `/implementa` reads it as a draft, not as reviewed code. In this order:

1. **The rows of the suite,** `internal/dtcg/testdata/dtcg-2025.10.expected.json`, from the purpose of each fixture: 19 change.
2. **`internal/dtcg/`:** `value.go`, the type, its constants, its method, and the comment of `Value`; `tokens.go`, the name of the type and the list of those read; `read.go`, the function, its list, and the case in `readToken`; `read_test.go`.
3. **The docs, in the same change:**
   - `.ai-docs/code/internal/dtcg.md`, "The subset": the eight names read, and why they enter together; the object refused, and why it is not read as the nearest name; the counts, 60 of 147, 87 on a feature outside, 19 of 103;
   - `.ai-docs/topics/design.md`: the line that says `strokeStyle` is still to be read.

No ADR: ADR 0023 has the subset and foresaw a second type, and each choice is two-way. No line of the changelog: nothing published changes.

For the increments that follow: 2 is designed over "one ink in print" as built, and refuses a value it cannot write; 3, or the resolved views if they ship after it, writes the line there too.

## Rollout

- **Order** (the user decided, "To decide"): the documents of this worktree, alone, by `/consegna`; the reader of the type; then this, from the default branch, in a worktree of its own. It does not wait for "one ink in print".
- **Before starting:** `internal/dtcg/value.go` holds `Value`, and `read.go` holds `readToken` and `cutBraces`. Without them, stop: the reader of the type is not there.
- **Effect:** at the merge; nothing runs beside it.
- **After it:** CI green, and `task generate:check` from `armorer/`.
- **Back:** revert the pull request, while increments 2 and 3 are not in.

## To decide

| # | Question | Recommended | Answer of the user |
| --- | --- | --- | --- |
| 1 | The order: the documents of the space first, alone, then the reader of the type, then this; or this inside the reader of the type; or inside the tokens of the space | the documents first | the documents first |
| 2 | A line for `/progetta`, in its tests, for finding 2 of the critic: "Each goal is broken too, in the code that keeps it, even where the change does not touch that code." The class came back a third time. No case of evaluation can be seeded: `/progetta` has none | add it | added, in this change |

## Independent critique

- Level: normal, because every door is two-way and the change reaches only the pipeline.
- Critic: `.claude/agents/critic.md`.
- Count: 7 findings: 7 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 117,285 tokens, 3 minutes.

### Brief

Word for word in `.ai-docs/reports/designs/2026-12-24-stroke-style-reader/critique.md`.

### Reply

Word for word in the same file. Its counts are those of the draft: 35 conditions broken, and the words as a list.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: the eight are constants, Choice 2 is argued again | `readDimension` compares with `[]Unit{Pixel, Rem}`; the two patches of the plan write `dtcg.StrokeStyle("dashed")` by hand. Tests pass, lint 0 issues | `held:` `.ai-docs/principles.md`, principle 3: "an enumeration over a string" |
| 2 | Accepted: two rows in `TestResolveRefusesAnotherType` | both exemptions planted in `follow` passed every test; now each fails | `held:` `.claude/skills/progetta/SKILL.md`, "For each value and condition the design writes, name the test that fails". The class came back: the line of "To decide", 2 |
| 3 | Accepted: "Tests" names the two bases, "Plan" says where increment 2 starts | `internal/css/lengths.go:158:79: cannot use token (variable of struct type dtcg.Token) as role value`, rerun | minor |
| 4 | Accepted: "Goals" cites the signed file | ADR 0088 says nothing of a line | minor |
| 5 | Accepted: said in Choice 1, and in the plan of the doc | ADR 0023, "Decision" | minor |
| 6 | Accepted: the gap is said plainly, and kept | the same mutation, still not seen | minor |
| 7 | Accepted: the row says what was planted and what was there | `1-reader.patch`: `none` is not among its words | minor |

The runner-up it names, the constants, is now the choice.

### Rebuttal

None: no blocking or important finding was rejected.

## Sources

- The project, at `80e0b4b` and at `d33ba74`: `CLAUDE.md`; `.ai-docs/principles.md`; the checklist of `/revisiona`; `.ai-docs/overview.md`; `.ai-docs/sources.md`; `.ai-docs/code/internal/dtcg.md`; ADRs 0017 and 0023; the code and the tests of `internal/dtcg` and `internal/css`.
- The third round of the space foundations, with its tokens and its trial, `source/plan/`.
- The unmerged branches, read on 2026-12-24: `worktree-type-foundations-landscape` at `8640ecf`, `worktree-one-ink-in-print` at `e8f9f5a` (its next commit, `0f7c07c`, changes one doc), `worktree-level-references` at `41cba76` (the canvases), `worktree-token-views` at `8382a8a`.
- The Design Tokens Format Module, `design-tokens/community-group` at `882ebd6716abef9a46d8ef5fb12e82009d6cee2e`, `technical-reports/format/composite-types.md`, "Stroke style" and its "Fallbacks", read as a raw file with `curl`.
- The official schema of the format, 2025.10, and the official suite, as the repository holds them.
- Go 1.27.5; golangci-lint 2.16.0, with `../tools/checks/config/go/golangci.yml`.

Not verified:

- The verify of `CLAUDE.md` on the change itself: the prototype lives outside the repository. `/implementa` runs it.
- The reader of the type as it will be built: only its draft exists.
