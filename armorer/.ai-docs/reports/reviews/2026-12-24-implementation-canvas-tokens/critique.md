<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of canvas tokens, 2026-12-24: the trial

A part of `.ai-docs/reports/reviews/2026-12-24-implementation-canvas-tokens.md`. It holds, word for word, the brief and the reply of the mutation trial, but for the paths of the machine, and the reply is laid out in lists: `<worktree>` is the worktree of the work, `<scratch>` a folder outside the repository. The verdicts are in the report.

## Brief M

You run a mutation trial on a change of a Go project (design tokens). Goal: find small faults that the unit tests do NOT catch.

The change, not committed yet, is in the git worktree `<worktree>` (project in its folder `armorer/`). Read it there with `git -C <worktree> diff HEAD -- armorer/cmd armorer/internal armorer/tokens armorer/CHANGELOG.md`, plus the new files `armorer/tokens/medium/slide.tokens.json` and `cover.tokens.json`. It adds seven measures (`layout.*`, `mark.*`) to three media of the tokens (slide, cover, sheet), makes slide and cover choices of the resolver document, leaves them out of the generated style sheet in `cmd/generate/main.go`, and makes `Permutations` in `internal/dtcg` name the view in a refusal. The docs of how the tests work: `armorer/.ai-docs/code/tokens/tests.md`, "The tests", which also lists what no test holds, and `armorer/.ai-docs/code/cmd.md`.

NEVER write in that worktree, nor in any other checkout, and run no git command that changes state. Work only in this scratch copy, already made and green: `<scratch>/trial/armorer`. Restore each file after each fault (copy it from the worktree).

Run the tests with the pinned tools through this script, from any folder:
`<scratch>/in-scratch <scratch>/trial/armorer go test -count=1 ./cmd/... ./internal/... ./tokens`
(`./fonts` is left out: it needs the whole repository and fails in a copy.) If you need Python, call `/usr/bin/python3 -I`, not `python3`.

Make six small faults, one at a time, in the code, the JSON data, the changelog or the schema of the change, not in the tests: a value changed, a condition inverted or narrowed, an element left out, a message altered. Choose those you think most likely to survive and that a real mistake could make: obvious ones (a number changed alone) are already covered, so aim at interactions, names, descriptions, order and edge cases. A fault that changes nothing any reader or program could notice is no fault: skip it. Do not repeat what the docs above already say no test holds.

Reply with plain data, at most 40 lines: for each fault M1..M6, the file and line, the exact change (old text → new text), the tests that failed, or "survived", and for a survivor one sentence on what would go wrong for a user or a maintainer, and the smallest test that would catch it. End with the command you ran, and confirm that the scratch copy is restored.

### Reply M

RESULT: 6 faults, 6 survived, no test failed for any.
M1 and M4 matter most. M2 and M6 are latent: today's generated files stay the same.
I added each test proposed below to the scratch copy for a moment: all six pass on your code, and each fails on its own fault (they are removed again).

M1 cmd/generate/main.go:148-150, isLeftOut, the condition inlined with the wrong precedence

- old: `isMeasure := HasPrefix(path,"layout.") || HasPrefix(path,"mark.")` … `HasPrefix(path,"primitive.") || isMeasure && medium == paperName`
- new: `HasPrefix(path,"primitive.") || HasPrefix(path,"layout.") || HasPrefix(path,"mark.") && medium == paperName`
- Tests: survived. The case "a measure in a window" tries `mark.node` only.
- Harm: a `layout.*` measure given to a window vanishes from the style sheet, where cmd.md says it must stop the generator.
- Test: the same case with `"layout": {"margin": …}` in colors.json, want "write the style sheet: layout.margin holds ".

M2 cmd/generate/main.go:148, the dots lost from the prefixes

- old: `"layout."`, `"mark."` → new: `"layout"`, `"mark"`
- Tests: survived.
- Harm: a new group whose name starts the same (`marks.*`, `marker.*`) is dropped on paper unseen, where cmd.md says a new group is refused by name. In the real data the grammar test refuses such a name first, so this bites only once the grammar takes it.
- Test: a case with `"marks": {"node": …}` in sheet.json, want "write the style sheet: marks.node holds ".

M3 CHANGELOG.md:41-42, a sentence left out

- old: "and none in a window. The style sheet does not hold them yet:" → new: "and none in a window:"
- Tests: survived.
- Harm: a product author writes `var(--layout-margin)`, which does not exist, and CSS drops the declaration silently. The other way round, the sentence goes stale unseen on the day the sheet holds the measures.
- Test: with white space joined, the changelog has "The style sheet does not hold them yet" exactly when generated/armorer.css has no `--layout-` and no `--mark-`.

M4 CHANGELOG.md:32, the values of two choices swapped

- old: "`theme`, `light` or `dark`, and `context`, `evidence`, `product` or `brand`" → new: "`theme`, `evidence`, `product` or `brand`, and `context`, `light` or `dark`"
- Tests: survived. TestChangelogNamesTheChoices looks for each name anywhere in the file.
- Harm: a reader sets `data-theme="brand"`, which selects nothing. A new value listed under the wrong choice passes too.
- Test: in TestChangelogNamesTheChoices, look for the contexts of each modifier only between its name and the name of the next one, in the order of Modifiers(). It passes on today's text.

M5 tokens/armorer.resolver.json:60, the old name kept

- old: `"name": "Armorer"` → new: `"name": "Armorer colour"`
- Tests: survived. No test reads `name`, and tests.md does not list it among what no test holds.
- Harm: a tool that shows the name of the document calls a set with sizes "Armorer colour".
- Test: `readFile(t, documentName)["name"] == "Armorer"`, or one line in the "no test holds" list.

M6 cmd/generate/main.go:150, paper written as "not a window"

- old: `isMeasure && medium == paperName` → new: `isMeasure && medium != "wide"`
- Tests: survived. The fixture calls its window `wide`, as the real document does.
- Harm: none until the default medium is renamed; then every measure of a window vanishes unseen. It is the copy of a default that cmd.md rules out.
- Test: a case with the medium `wide` and its default renamed `window` in the fixture, and `mark.node` in colors.json, want "write the style sheet: mark.node holds ".

COMMAND, for each fault:
`<scratch>/in-scratch <scratch>/trial/armorer go test -count=1 ./cmd/... ./internal/... ./tokens`
RESTORED: main.go, main_test.go, CHANGELOG.md, armorer.resolver.json and tokens_test.go are identical to the worktree, and the last run is green. I wrote nothing in the worktree. Its README.md and .ai-docs/code/tokens.md changed during my trial, not by me, so the scratch copy has their older text.
