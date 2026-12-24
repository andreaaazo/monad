<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the reader of the type tokens, 2026-12-24

- Skill: /progetta
- Commit: `960c1b6` in the worktree `.claude/worktrees/type-foundations-landscape`. The code lands on the default branch, read and tried at `3d1dd03`; its head at the end of the run, `d2426cb`, changes nothing in `internal/`, `tokens/` or `cmd/`.
- Designs: increment 1 of `.ai-docs/reports/systems/2026-12-24-type-foundations.md`.

## Summary

- `internal/dtcg` learns four types: `dimension`, `fontFamily`, `fontWeight` and `typography`, the last with parts that may name other tokens. It keeps `$extensions` as the file writes them.
- A token no longer holds a colour but a `Value`, one of five Go types. So no code can take a style of text for a colour: today it would, and in silence, as black.
- It stays in `internal/dtcg`, with a few lines changed in `internal/contrast` and `internal/ramp`: one increment, no new dependency. Level: normal, since every door is two-way and the change reaches only the pipeline.

## Goals

The problem: the type foundations are signed as data, and the reader refuses that data by name. Every later increment (the tokens, the style sheet, the resolved views) reads through it.

| Goal | Met when | Seen in the trial |
| --- | --- | --- |
| G1. The signed type tokens resolve | laid over the colours of the default branch, each style in each view has the family, weight, size, line, spacing and extensions of its table | 30 views, 390 styles, 0 differences |
| G2. A fault is refused for its own reason, an unused feature by its name | each fixture of the official suite ends as a row written from its purpose says; each rule the suite does not reach has a fixture of ours | 250 of 250 rows; 59 of the 147 invalid ones on their own fault, 39 today |
| G3. Nothing takes a style for a colour | code that reads a colour from another type does not compile, or refuses by name | the compiler named each place; one test in `contrast` for a token and one for a ground, one in `ramp` for an end |
| G4. `$extensions` arrives whole | `Resolve` gives back the bytes of the file, in each view and each time; where the reader would drop them, it refuses | `1.50`, `9007199254740993` and a `null` inside come back; a caller that changes them changes only its copy |
| G5. The colours do not change | the tests of the colours pass with the same values; the generated file has the same bytes | both |

The request as a hypothesis, part by part:

| Part | Holds | What the design does |
| --- | --- | --- |
| It reads the four types | yes: the signed files use three, and a style is made of the fourth, `dimension` | `dimension` is read also as a token of its own: a style reads it anyway, and the signed foundations of space and of motion, on their branches, wait for it |
| It keeps `$extensions` whole | on a token, yes. On a group or a file, the reader has nowhere to give them | there they are refused by name (Choice 2) |
| The official schemas are in the default branch | yes: `tokens/testdata/dtcg-2025.10/format.json` | the trial compared the reader with it; no change to it |
| It is one increment | yes: the types without the change of `Token` cannot be given to anyone | one pull request |

No question was open before the options: the names, the files and the key of `$extensions` are signed (ADR 0097, ADR 0101, ADR 0102). The two asked at the end are in "To decide".

## Non-goals

- **The tokens, the schema of our key in `$extensions` and the check that `ink` names a colour:** increment 2. The reader gives the bytes and reads no key: it names nothing of Armorer (principle 12).
- **The style sheet and the resolved views:** increments 3 and 5.
- **`number`, `duration`, `cubicBezier`, `transition`, `strokeStyle`:** each enters with the work that needs it. They stay refused by name.
- **Writing anything but colours:** no file of the type is generated, so `Write` refuses it.
- **Rules of taste on a value,** as a size above 0, a font name that is not empty, or a family we know. The reader refuses what the format refuses, and by name what it leaves out; the values are held by the tests of the data, increment 2. So `[""]` is read as a font today.

## Choices

Weights, stated once: correct to the format, refusing by name (principle 11): 30; essential only (principles 8, 10): 25; caught at the lowest level (principle 4): 20; consistent with the project (principles 3, 13): 15; reversible (principle 17): 10. Every option below is an internal change that one revert undoes, so the last weight separates none of them and has no column.

### 1. How a token carries values of several types

| Option | Correct | Essential | Lowest level | Consistent |
| --- | --- | --- | --- | --- |
| Status quo: `Token.Color` alone | the four types stay refused | nothing to do | nothing to catch | as today |
| A. One field for each type beside `Color`, and the name of the type | a token can hold two values at once | the smallest change: every reader of colours compiles untouched | none: a style reads as black in silence, reproduced below | a free record, against "a tagged union over a free map" (principle 3) |
| B. A `Value`, one of five Go types, closed by a method no other package can write (chosen) | one value, of one type | 12 lines added in `contrast` and `ramp`, 74 in their tests and in those of the data | the compiler names each reader of colours | the tagged union of principle 3 |
| C. The value hidden, read by one method for each type: `token.Color()` gives a colour and whether it is one | one value | five methods beside the five types, and a way to build a token for the tests of other packages, which write them by hand today | the compiler, as B | a pattern no package here has |
| D. A list of tokens for each type | one value | five lists; an alias with no type, in `Declared`, belongs to none | the compiler, as B | — |

```go
type Token struct {
	Value       Value
	Path        string
	Description string
	Alias       string
	Extensions  jsontext.Value
}

type Value interface{ kind() string }

type (
	Dimension struct {
		Unit  Unit
		Value float64
	}

	FontFamily []string

	FontWeight float64

	Typography struct {
		FontFamily    FontFamily
		FontSize      Dimension
		LetterSpacing Dimension
		FontWeight    FontWeight
		LineHeight    float64
	}

	Unit string
)
```

`Color` stays as it is, and is the fifth. The names are those of the format. In the code each exported name has its doc comment (ADR 0022).

- **Why B wins:** it is the only one that is correct, caught by the compiler and free of a second set of methods. It loses to A on the size of the change, and that is accepted: with a token that has no colour, today's `contrast.Measure` says Lc 106.04 on white and "holds", and the style sheet of the unmerged branch `worktree-token-outputs` writes `--type-body: oklch(0 0 0)`. Both reproduced. Under A both would go on compiling.
- **C is the runner-up,** and the critic named it. Its strongest case: a method can hand out a copy, so no caller can change what the document keeps. B needs a copy in one place, `Resolve`, and a test of it. C would win if many packages read tokens and none built them.
- **`Value` is nil when it is not known:** in `Declared`, for an alias, and for a style that names another token in one of its parts. `Resolve` always gives a value.
- **How it is read:** `color, isColor := token.Value.(dtcg.Color)`. `Measure` keeps the colours, so a rule that names a style is refused by the rule it has, reworded "path that names no color". `ramp` refuses an end that is no colour as it refuses an alias.
- **`Token` can no longer be compared with `==`,** at compile time, because of its bytes. That is wanted: `==` on an interface that holds a list stops the program when it runs. The tests move to `reflect.DeepEqual`.
- **No switch on the type, for now.** In a switch the lint of the project, `exhaustive`, also asks for the pointers to the five types, which nobody makes: reproduced on two packages of trial. The first switch will need a `nolint` with that reason, and `//sumtype:decl` on `Value`, which does see a type left out, also from another package: reproduced. The directive enters with that switch (principle 10).
- **Risk:** a reader of tokens that skips what is no colour, and leaves a style out of a file in silence. `Measure` refuses the path when a rule names it; the writer of the style sheet must refuse what it cannot write, in its own increment.
- **Confirmation:** the compiler, and the three tests of G3.

### 2. What `$extensions` becomes

| Option | Whole | Essential |
| --- | --- | --- |
| Status quo: refused by name | the signed files do not load | — |
| The bytes of the file, on the token that has them (chosen) | yes | one field; who needs a key decodes it |
| Decoded into Go values | no: `9007199254740993` becomes another number | no more code than the bytes |
| A map from each vendor to its bytes | yes | a second shape, that nobody reads yet |
| Rewritten in canonical form | no: numbers change | one more step |

- **Why:** the format asks tools to keep the data they do not understand (Format, "Extensions"). Bytes keep it by doing nothing.
- **They belong to the token that writes them.** An alias does not take those of its target, and a context that replaces a token replaces its extensions with it, since the last token wins whole (Resolver, "Resolution logic"). So an alias of a style has the style and no ink. No signed token is one, but ADR 0097 plans an alias for each renamed role: a reader of extensions follows `Alias`. It goes into the doc.
- **On a group or on the whole file: refused,** as `Unsupported`, `$extensions`. `Resolve` gives tokens, never groups, so they would be lost in silence (principle 11). The format allows them; no file of ours has one there.
- **`Write` refuses a token that has them,** by the rule it has: each token must read back as given.
- **What `Resolve` gives is the caller's own.** The bytes and the lists of fonts are copied, because `Canonicalize` and `Indent` of `jsontext.Value` rewrite in place, and the next increments are their natural callers. Without the copy, one caller breaks every later view: reproduced by the critic, accepted.
- **Confirmation:** a test compares the bytes in two views; another clears all it got, then resolves again.

### 3. The type rule of an alias

- **The rule:** a token that has a type, its own or that of its group, must end on a value of that type. So must a part of a style. Otherwise the refusal is `TypeMismatch`, a new kind, at the token or the part that names the wrong one, with "primitive.family.inter is a fontFamily". An alias with no type at all takes that of its target, as today.
- **The format says two things** for an alias inside a group with a type. "Type" of the design token puts the target first: "If the token's value is a reference, then its type is the resolved type of the token being referenced", and only "otherwise" the group. "Type Inheritance" of the groups lists the token, then the group, with no word of references. The resolver adds: "An alias must point to the correct `$type`".

| Option | Correct | Lowest level |
| --- | --- | --- |
| Status quo: no rule, since there was one type | a colour could name a size | — |
| The target wins over the group | by the first text only | a colour slipped into the group of the weights is found where it is used, if it is |
| The group must hold (chosen) | by both texts for a token's own type; the stricter of the two for a group | where it is written |

- **Why:** a group named by its type should never hold another. It loses the files that rely on the first text; ours have none, and the one who writes such a file is told where.
- **It would be wrong if** the community group settles the two texts for the target: then the rule relaxes, with no file broken.
- **It is found by `Resolve`,** after the merge, since the target can come from another file, or from a context.
- **Confirmation:** twelve cases, among them each part of a style, a chain through a token with no type, and the type of a group; the official fixture `reference-type-mismatch.json`.

### 4. How much of the four types

| Type | Read | Refused, and as what |
| --- | --- | --- |
| `dimension` | `value`, a number, and `unit`, `px` or `rem` | another unit: `InvalidValue`; a member left out: `MissingMember`; one more: `UnknownMember`; a number as a text: `MemberType` |
| `fontFamily` | a list of one name or more | a text: `Unsupported`, "fontFamily as a text"; an empty list, or an alias inside it: `InvalidValue` |
| `fontWeight` | a number from 1 to 1000 | outside: `Range`; one of the 18 words of the format, as `bold`: `Unsupported`, "fontWeight as a text"; any other text: `InvalidValue` |
| `typography` | its five members, each a value or an alias, and `lineHeight` a number | as above, inside each part. `lineHeight` as an alias ends as `MissingTarget` or `TypeMismatch`, since no `number` can be read yet |

- **Everywhere:** a `$ref` is `Unsupported`; a `null` is `MemberType`.
- **Why a family as a text is left out,** though it is valid: our files never use it (ADR 0023), and with one brace forgotten, `"primitive.family.inter"` would become a font. The same slip inside a list, `["primitive.family.inter"]`, is still read as a font: a list holds names as they are written, and the test of the known families, increment 2, is what stops it. The price: the four valid styles of the suite stay refused for their family, so our fixtures and the signed tokens prove the style.
- **The words of the weight are listed** so that `"Bold"` is told wrong, and `"bold"` only unused, as the reader does for the spaces of colour. A first draft refused both as unused; the critic was right that it hid a fault.
- **Where a fault points:** `type.body.fontSize.unit` for a wrong value; for a member of the wrong JSON type, missing or unknown, the path is what holds it and the detail is its name, `type.body` and `lineHeight`, as today.

### 5. Where the code goes

| Option | Essential | Consistent |
| --- | --- | --- |
| All in `color.go` | one file of about 480 lines on five types | a name that says less than it holds |
| A package for the type | the resolver would be read by two, or written twice | a slice that needs the inside of another (principle 1) |
| Two new files in `internal/dtcg` (chosen) | `value.go` for the types, `read.go` for the values and the aliases | as the package is cut today |

`color.go` keeps only colours. In `resolve.go` one function follows a link, whoever holds it: a token, or a part of a style.

## Conflicts

- **A small change against a fault caught early:** early wins, by principle 11 (Choice 1).
- **All of DTCG against only what is used:** only what is used, by ADR 0023 (Choice 4).
- **Speed against isolation:** `Resolve` copies a few lists each time. Not measured, and not chosen for speed: the tests of `tokens/` run in 0.2 s.

## Pre-mortem

1. **A style is missing from a file, and nobody was told.** A later reader wrote `if color, isColor` and nothing for the rest. Changed: G3 has its tests in the readers of today, and the plan leaves the line for the style sheet.
2. **The default branch does not build.** The branch of the style sheet and this one are each green, and break together: `internal/css/css.go:283` reads `token.Color`, and eight places of its tests write or read it. Reproduced by building that branch on the new reader. Changed: "Rollout" says that the second to merge adapts, and the compiler names each place.
3. **The rows of the suite were copied from what the code answers,** and prove nothing. Changed: the rows were written first, from the purpose each fixture states, and all 43 matched at the first run.

## Doors and blast radius

| Choice | Door | If it is wrong |
| --- | --- | --- |
| 1 to 5 | two-way: an internal package, that no other module can import; no data is kept; no name is published | the tests or the build of Armorer stop, before any merge |

No deployment is reached. The names of the tokens and the key of `$extensions` are doors already signed (ADR 0097, ADR 0102), and this change does not touch them.

## Surface

None: nothing listens, no permission, no new source of code, no key.

## Data and code

One deployment, none today. The values and the names stay in `tokens/`; the reader knows the types of the format and no name of ours.

## Tests

All are unit tests, run on the machine by `task test:unit` and in CI.

| Test | Confirms |
| --- | --- |
| The official suite, 43 rows changed: 59 of 147 invalid fixtures on their own fault, 11 of 103 valid ones read | Choice 4, G2 |
| Each type read: a size, one below 0, one font and more, names with a stray brace, weights 1 and 1000, a whole style | Choice 4 |
| 46 values refused, each with its kind, path and detail: each member left out, null, of another type, one more; just past the edge, `0.999` and `1000.001` | Choice 4, G2 |
| The 18 words of the weight, one by one: the suite holds 7 of them | Choice 4 |
| A style whose parts name tokens, one through another alias, and a style that names it whole; the same after a context changed the weight | Choices 1 and 3, G1 |
| Twelve links that end on another type, on nothing, or in a circle | Choice 3 |
| The extensions in two views, on a token and on an alias; on a group, on a file, as a list, with a name twice | Choice 2, G4 |
| `Resolve` twice, with all it gave cleared in between | Choice 2, G4 |
| `Declared` gives no value to a style that names a token | Choice 1 |
| `Write` refuses extensions, a weight, and a token with no value | Choice 2 |
| `contrast`: a token that is a style, a ground that is one. `ramp`: an end that is a weight | Choice 1, G3 |
| The tests of the colours, with the same values | G5 |

What was tried beyond the tests, on the prototype:

- **Each condition broken, one at a time:** 89 changes to the reader, `contrast` and `ramp`, 88 of them seen by a test, one of which by never ending (the circle). The one not seen is the first check of `Write`, that the value is a colour: without it the rule on reading back refuses the same token with the same words. The lint asks for the check.
- **6,000 random tokens of the four types, against the official schema:** the reader took 659, and the schema takes every one. It refused 573 that the schema takes, besides 571 as `Unsupported`: 177 aliases to nothing, 213 to another type, 115 values and 68 texts with no type. The schema cannot see any of these.
- **Six faults put into the signed files,** each refused at its place: a weight that names a family, the braces forgotten, a letter lost in a name, `em` for `rem`, a size as line height, a member in small letters.
- **The shared lint:** 0 issues. `go vet`: clean. The package `fonts` was not run: its test asks git, and the copy is no repository.

These trials were scripts of this run, not kept. The prototype is, as the difference from `3d1dd03`: `source/reader.diff`, in the folder of this report.

## Plan

One increment, one pull request, green and reverted alone: `feat(armorer): read the type tokens and keep their extensions`.

`source/reader.diff` holds it whole, tried and linted; from the root of the repository, `patch -p1` applies it on `3d1dd03`. `/implementa` reads it as a draft, not as reviewed code. In this order:

1. **The rows of the suite,** `internal/dtcg/testdata/dtcg-2025.10.expected.json`, from the purpose of each fixture: 43 change.
2. **`internal/dtcg/`:**
   - `value.go`, new: the types, and the copy of a token;
   - `read.go`, new: the four types, the aliases, the 18 words, and `readToken` and `isReference`, moved from `color.go`;
   - `resolve.go`: a link from a token or a part, the type rule, the parts filled after the merge;
   - `tokens.go`: the types it reads; `$extensions` refused only outside a token; a token of a file holds its type, its file and the aliases of its parts;
   - `dtcg.go`: `Token` with `Value` and `Extensions`; `open.go`: no value for a style that names a token; `error.go`: `TypeMismatch`, and what `Path` means for a part; `write.go`: colours only;
   - the tests, with `read_test.go`, new.
3. **`internal/contrast/pairs.go` and `internal/ramp/generate.go`:** the colour read from `Value`, their tests, and those of `tokens/`.
4. **The docs, in the same change:**
   - `.ai-docs/code/internal/dtcg.md`: its first lines, `Declared`, "The subset", the type rule with the two texts of the format, whose extensions an alias has, the counts 59 of 147 and 11 of 103, and the new test files;
   - `.ai-docs/code/internal/contrast.md`: a path that is no colour is refused; `.ai-docs/code/internal/ramp.md`: an end that is no colour is too;
   - `.ai-docs/topics/design.md`: the line that says the reader refuses the types of the text.

No ADR: ADR 0023 foresaw both parts under "Revisit when", ADR 0097 has them among its consequences, and each choice here is two-way.

For the increments that follow: the tokens (2) bring the schema of our key, and the tests that each family is known and no size is 0 or less; the style sheet (3) refuses a value it cannot write.

## Rollout

- **First the documents, alone** (the user decided, "To decide"): `/consegna` ships this worktree, that holds no code. Then `/implementa` starts from the default branch, in a worktree of its own. Written here, the reader would miss `internal/contrast`, which this worktree does not have, and the merge would not build.
- **Effect:** at the merge. No token, no generated file and no published name changes, so there is no line in the changelog.
- **Old and new together:** none. With `worktree-token-outputs`, whichever merges second changes one line of `internal/css/css.go` and its tests. The foundations of space and motion, both signed on their branches, then ask the reader only for `strokeStyle`, and for `duration`, `cubicBezier` and `transition`.
- **After it:** CI green, and `task generate:check` from `armorer/`.
- **Back:** revert the pull request; nothing else depends on it until increment 2.

## To decide

| # | Question | Recommended | Answer of the user |
| --- | --- | --- | --- |
| 1 | How it reaches the default branch: the documents of the type foundations first, alone, then the reader as a new work; or all in one pull request | the documents first: two small pull requests, the second reverted alone, as the colour foundations did | the documents first |
| 2 | A line for "Tests" of the checklist of `/revisiona`, for finding 1 of the critic: "A function that returns a list, a map or bytes it keeps returns a copy: a test changes what it got, then asks again." No case of evaluation can be seeded until the reader is in the repository | add it | added, in this change |

## Independent critique

- Level: normal, because every door is two-way and the change reaches only the pipeline.
- Critic: `.claude/agents/critic.md`.
- Count: 8 findings: 8 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 137,747 tokens, 6 minutes.

### Brief

Word for word in `.ai-docs/reports/designs/2026-12-24-type-token-reader/critique.md`.

### Reply

Word for word in the same file. Its counts are those of the draft: 57 of 147 fixtures on their own fault, and 60 conditions broken.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: `Resolve` gives copies. `Declared` needs none: it reads the files again at each call and keeps nothing | `TestResolveGivesValuesOfItsOwn` in the prototype: each of the three copies taken away, it fails | `bar:` the line of "To decide", 2; its case is that test |
| 2 | Accepted: three tests in the readers of colours | the two edits of the critic, and two more, made on the prototype: all four are seen now | `held:` `.claude/skills/progetta/SKILL.md`, "For each value and condition the design writes, name the test that fails" |
| 3 | Accepted: the 18 words are listed, another text is `InvalidValue` | Format, "Font weight": such texts "are invalid and MUST be rejected"; the two fixtures end on their own fault | `held:` `.ai-docs/decisions/0023-armorer-is-one-go-module-its-tokens-data-resolved-by-a-dtcg-subset-the-official-suite-proves.md`, "each fault with a kind of its own" |
| 4 | Accepted: named in Choice 2 and in the plan of the doc | the same trial | minor |
| 5 | Accepted: Choice 4 says which kinds point where | `read.go` of the prototype | minor |
| 6 | Accepted: `contrast.md` and `ramp.md` are in the plan | `contrast.md` at `3d1dd03` says nothing of another type | minor |
| 7 | Accepted: said in Choice 4 | the same trial | minor |
| 8 | Accepted: the tables have the columns that separate the options, and the weights say why one has none | the tables | minor |

The runner-up it names, a method for each type, is now option C of Choice 1.

### Rebuttal

None: no blocking or important finding was rejected.

## Sources

- The project, at `960c1b6` and at `3d1dd03`: `CLAUDE.md`; `.ai-docs/principles.md`; the checklist of `/revisiona`; `.ai-docs/overview.md`; `.ai-docs/topics/design.md`; `.ai-docs/code/internal/dtcg.md`, `contrast.md`, `ramp.md`; ADRs 0017, 0022, 0023, 0024, 0097, 0101, 0102; the code and the tests of `internal/dtcg`, `internal/ramp`, `internal/contrast`, `cmd/generate`, `tokens/`.
- `.ai-docs/reports/systems/2026-12-24-type-foundations.md`, with its tokens and its table, `source/src/roles.json`.
- The unmerged branches, read on 2026-12-24: `worktree-token-outputs` at `889cb19` (the style sheet), `worktree-space-and-shape` at `73101e1`, `worktree-motion-landscape` at `79d6502`.
- The Design Tokens Format Module and the Resolver Module, `design-tokens/community-group` at `882ebd6716abef9a46d8ef5fb12e82009d6cee2e`, the head of its `main` on 2026-12-24: the types, the composite types, the aliases, the design token, the groups, the resolution logic, the conformance.
- The official schema of the format, 2025.10, and the official suite, as the repository holds them.
- Go 1.27.5: `encoding/json/jsontext`, `encoding/json/v2`. golangci-lint 2.16.0, with the configuration of `../tools/checks/config/go/golangci.yml`; `exhaustive` and `gochecksumtype` tried in it. Python 3.14 with `jsonschema`, for the comparison with the schema.

Not verified:

- The verify of `CLAUDE.md` on the change itself: the prototype lives outside the repository, where the tests that ask git cannot run. `/implementa` runs it.
- That the communities of other tools read an alias in a typed group as we do: only the two texts of the format were read.
