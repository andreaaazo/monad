<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the reader of the type tokens, 2026-12-24: the critique

A part of `.ai-docs/reports/reviews/2026-12-24-implementation-type-token-reader.md`. It holds, word for word, the brief and the reply of the critic. The verdicts are in the report.

## Brief

You are asked to review one change of Armorer before it ships. Find what is wrong. Each finding with evidence anyone can rerun.

THE WORK
- The change is one commit in a clone made for this review: repository `/home/andreaaazo/.claude/jobs/e1f6a51a/tmp/merge`, base `801b6e02`, head `4c9b3b21`. The whole diff, docs and tests included: `git -C /home/andreaaazo/.claude/jobs/e1f6a51a/tmp/merge diff 801b6e02 4c9b3b21`, also saved in `/home/andreaaazo/.claude/jobs/e1f6a51a/tmp/work.diff` (3385 lines). Read all of it. The module is the folder `armorer/` of that clone: read every file there, at that head, never in another checkout.
- The base is `main` joined with two other works that enter `main` first. What the base holds, its joined documents included, is not under review.
- What was agreed: the increment of `armorer/.ai-docs/reports/designs/2026-12-24-type-token-reader.md` (its prototype is in the folder of the same name). The style sheet writer (`internal/css`) and `cmd/generate` changed after that design was written, so the adaptation there is new.

READ FIRST, in the clone, under `armorer/`
1. `CLAUDE.md`
2. `.ai-docs/principles.md`, whole: part of the bar
3. `.claude/skills/revisiona/checklist.md`, whole: part of the bar
4. `.ai-docs/sources.md`, how a source is read
5. the design above
6. the ADRs in force of the area, part of the bar: `.ai-docs/decisions/` 0002, 0008, 0020, 0022, 0023, 0024, 0033, 0035, 0038, 0053, 0097, 0099

THE QUESTIONS
- What is wrong with this change, in the code, in the tests, and in what was agreed against what was done: no less and no more?
- The fidelity of its docs: for each path changed, read its doc first (`.ai-docs/code/internal/dtcg.md`, `contrast.md`, `ramp.md`, `css.md`, `.ai-docs/code/cmd.md`, `.ai-docs/topics/design.md`, `.ai-docs/topics/design/type.md`, `.ai-docs/topics/design/space.md`), write what it says the code does, then find where the code does otherwise.
- The tests: which value, condition or message of the new code could change with no test failing? Try it, and give the change and the output.
- The format is DTCG 2025.10. Its text at the commit `882ebd6716abef9a46d8ef5fb12e82009d6cee2e` of `design-tokens/community-group` is already on disk, in `/home/andreaaazo/.claude/jobs/e1f6a51a/tmp/spec/` (`types.md`, `composite-types.md`, `aliases.md`, `design-token.md`, `groups.md`); the 250 cases of the official suite are in `internal/dtcg/testdata`.

HOW TO RUN THINGS
- Write nothing in the clone, nor in `/home/andreaaazo/Dev/monad/.claude/worktrees/type-token-reader/armorer` or any other checkout. For a trial, copy `/home/andreaaazo/.claude/jobs/e1f6a51a/tmp/merge/armorer` into a new folder under `/home/andreaaazo/.claude/jobs/e1f6a51a/tmp/critic/` and change the copy.
- The clone is not trusted by `mise`, and must stay so: run Go from the trusted module, on the copy: `mise -C /home/andreaaazo/Dev/monad/.claude/worktrees/type-token-reader/armorer exec -- go -C <copy> test ./internal/... ./cmd/... ./tokens` (a second or so). Leave out `./fonts`, whose test asks git. Python is `/usr/bin/python3`.
- No `WebFetch`, no long test, no command over a minute, nothing sent to an outside service, nothing committed, pushed or stashed. Do not open the folder `assets/` of the repository, nor any repository about APCA.

RETURN what your own definition asks: the first line with what you were given and not, the tools, the table of the findings with the most serious first (number, finding, gravity, evidence, sure, refuted by), the runner-up, and what is right as it is. In English.

## Reply

- Given: the commit `801b6e02..4c9b3b21` in the clone, the design with its prototype, the bar (principles, checklist, sources, 12 ADRs), the DTCG text and the suite. No verdict of the author was in the brief. Not given: the output of the lint and of the verify. I ran neither, nor `./fonts`. I did not run the official schema against the reader, and saw no render.
- Tools: Read, Bash, WebSearch, SubagentHandback. Only Bash and SubagentHandback were used.

I found no blocking fault and no wrong result on valid input. The unchanged copy is green on `./internal/... ./cmd/... ./tokens`. The two important findings are test gaps. Each was tried in a scratch copy under `/home/andreaaazo/.claude/jobs/e1f6a51a/tmp/critic/`.

How to rerun: change a copy, then run `mise -C /home/andreaaazo/Dev/monad/.claude/worktrees/type-token-reader/armorer exec -- go -C <copy> test ./internal/... ./cmd/... ./tokens`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **No test holds `$extensions` on a style, the case the feature exists for.** The signed type tokens keep ink, figures, trim and ligatures there (`type.md:122`, ADRs 0097 and 0102). Every test of extensions uses a colour or an alias of one: the helper `extended()` in `read_test.go` fixes `"$type":"color"`. Styles have their own branch in `readToken` (`read.go:193-194`), so a fault there would lose the ink in silence. That is goal G4 of the design. | important | Copy `m2`: after `read.go:194` I added `declared.token.Extensions = nil`. All seven packages print `ok`. Fix: one `typography` token with extensions, in `TestResolveKeepsTheExtensionsOfEachToken`. | reproduced | a test that fails with that line added |
| 2 | **Where a fault inside a style points is mostly untested.** The doc promises "a wrong value, at its part" (`dtcg.md`, "The types"). For a family or a weight inside a style, and for a part that is a `$ref`, the path can fall back to the whole token with every test green. The family, text-weight and `$ref` cases are tested only on tokens of their own, where `spot.path()` equals `spot.owner`. | important | Copy `m1`: `spot.path()` became `spot.owner` at `read.go` 50, 52, 98, 109, 113 and 249, all at once. All seven packages print `ok`. The messages change from `InvalidValue ... at a.fontWeight: Bold` to `... at a: Bold`, and from `Unsupported ... at a.fontSize: $ref` to `... at a: $ref`. Each change alone survives too. Fix: in `styleCases`, a family as a text, `[]`, `["{x}"]` and `[{"$ref":…}]`; a weight `"Bold"`; and a `$ref` as a size. | reproduced | a test that fails on any one of the six |
| 3 | **The order written in `type.md` cannot be followed with each step green.** "Open points" puts the tokens before the style sheet, "which today refuses a token that is no colour". With one `type.*` token in the document, `cmd/generate` cannot make `armorer.css`, so `task generate` and its check stop. The refusal is right. What is missing is a line saying that the tokens need the sheet in the same change, or a decision in `cmd/generate` on what leaves. | minor | Copy `inc`: a `type.body` style added to `primitive.tokens.json`. `go run ./cmd/generate tokens generated/armorer.css` gives `generate: error: write the style sheet: type.body holds a value that is no color`, exit 1. The neutral file is still made. | reproduced | a step of the plan that changes `cmd/generate` or `css` with the tokens |
| 4 | **The doc understates a deliberate departure from the format.** For a token with no `$type`, `design-token.md:122-125` says its type "MUST be determined as follows": the target first, "Otherwise" the group. The reader refuses such a file as a fault, `TypeMismatch`. The choice was agreed (design, Choice 3). But `dtcg.md` leaves out the MUST and the "Otherwise", and does not list the case under "Stricter than DTCG, on purpose". It also says "The reader refuses what the format refuses, and nothing for taste", which this contradicts. ADR 0023 wants what is valid but unused refused as unsupported, by name. | minor | `{"g":{"$type":"color","a":{"$value":"{s}"}},"s":{"$type":"dimension",…}}` gives `TypeMismatch in base.json at g.a: s is a dimension`. | reproduced | a text of the format that lets the group win over a reference |
| 5 | **"Three lines of the reader can go with no test failing" is not the full count** (`dtcg.md`, "Open points"). Two more blocks can go: the `if !found { continue }` of `readTypography` (`read.go:221-223`) and the object check of `isReference` (`read.go:274-276`). Both look redundant, so the code is right and only the count is wrong. | minor | Each block deleted alone in copy `m3` (for the first, `found` became `_`): `./internal/dtcg` prints `ok` both times. | reproduced | a test that fails when either goes |
| 6 | **"No other package can add one, since its method is not exported" is false.** A struct that embeds `dtcg.Color` takes its method and is a `Value`. The same claim is in the doc comment, "never another" (`value.go:16-17`). It does no harm today: such a value is not a `dtcg.Color`, so the readers refuse it. | minor | In package `ramp`, `type fake struct{ dtcg.Color }` and `var v dtcg.Value = fake{}` compile; `v.(dtcg.Color)` gives `false`. | reproduced | a compile error on those two lines |
| 7 | **The table of the types says a `dimension` takes "any number"**, and lists only another unit as refused. A number no float holds is refused as `Range`, at the part. The code and its test are right. | minor | `read_test.go`, "value of a size no float holds": `1e999` gives `Range` at `one.value`. | verified | none: the doc and the test disagree |
| 8 | **ADR 0097 now says something false.** Its "Confirmation" reads "the reader of the tokens refuses these types today (ADR 0023)". This change makes the reader take them and leaves that line. | minor | `.ai-docs/decisions/0097-…md`, "Confirmation"; the diff touches no ADR. | verified | a rule that the Confirmation of an accepted ADR is never updated |

**Runner-up**
- For the type rule, the strongest option not chosen is "the target wins over the group". It is the only text of the two that speaks of references, and it speaks with a MUST. "Type Inheritance" in `groups.md` never mentions them, so the two need not conflict. It would accept each valid file, and a token with a `$type` of its own would still be checked. It loses on catching a colour slipped into a typed group where it is written, which is a real gain. If the choice stays, finding 4 asks only that the doc say its price.
- For the value, option C (one method for each type) hides the value and needs no claim that the interface is closed. The chosen form still fails loud in every reader of today, so I would not reopen it.

**Right as it is**
- Agreed against done: `resolve.go`, `tokens.go`, `write.go`, `open.go`, `color.go`, `error.go` and `ramp/generate.go` equal the prototype. `read.go`, `value.go` and `dtcg.go` differ by one unused map row and two doc comments. `contrast` reads colours in one shared `colorsOf`, so pairs and gaps both refuse a style, each with a test.
- The new adaptation of `css`: a style or an absent value is refused by name, and comparing alias and colour together keeps the old rule. In 145 single changes to `css.go` only three survived, all on the template's name or its error, which the doc says no test sees.
- `resolve.go` and `value.go`: every single change I generated was caught, among them cycles, the file named in a refusal, the type rule and each of the three copies.
- `contrast/pairs.go`, from the changed function on, and `ramp/generate.go`: no change survived.
- `ramp` no longer checks `Alias`. An end with both an alias and a colour now passes, but `Declared` never gives one, and a test holds that. This is what the prototype did.
- The counts of the suite: I recounted 59 of 147 invalid fixtures on their own fault, 88 unsupported, and 11 of 103 valid ones accepted.
- The 18 weight words, the range 1 to 1000, the two units, the five required members and the list of names match the text at the pinned commit.
- `$extensions` with a name twice, as a list, as `null`, on a group or on a file is refused; on a colour the bytes come back unchanged.
- `Write` refuses extensions, another type, no value and an alias.
- The docs `cmd.md`, `css.md`, `contrast.md`, `ramp.md`, `design.md` and `space.md` say what the code does on the lines changed.
- The code and its messages point to nothing in `.ai-docs/`, and no explaining comment was added.

The clone is unchanged: `git status --short` was empty at the end.
