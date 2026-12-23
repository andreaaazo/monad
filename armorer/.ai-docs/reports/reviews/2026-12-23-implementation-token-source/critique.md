<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the token source, increment 1, 2026-12-23: the trial

A part of `.ai-docs/reports/reviews/2026-12-23-implementation-token-source.md`. It holds, word for word, the brief and the reply of the mutation trial. The verdicts are in the report.

## Brief M

You run a mutation trial on a small Go change. You judge whether its tests catch faults; you do not fix anything.

Read first, in the worktree /home/andreaaazo/Dev/monad/.claude/worktrees/colour-token-source (read only: never write there, nor in /home/andreaaazo/Dev/monad): `armorer/CLAUDE.md`, "Subagents" of `armorer/.ai-docs/critique.md`, Choices 1 to 4 of `armorer/.ai-docs/reports/designs/2026-12-23-token-source.md` with findings 9 and 14 of `armorer/.ai-docs/reports/reviews/2026-12-23-design-token-source.md`, then the change, not committed yet: `git diff HEAD -- armorer` and the new files `armorer/internal/dtcg/{write,write_test,declared_test}.go` and `armorer/internal/ramp/{generate,generate_test}.go`.

What it promises.
- `dtcg.Declared(dir, name, except)` returns the tokens of each file that a resolver document names, all inside `dir`, as the file writes them: a path that two files declare comes twice, an alias has no color. It never opens the file `except`, which the document must name. A file named more than once is read once. The order is by file, then by path.
- `dtcg.Write(name, description, tokens)` returns the bytes of a token file with the color of each token under the groups of its path. It refuses what the reader of the package refuses, and any token that would not read back as given: an alias, a path given twice, even with the same content. The same tokens give the same bytes.
- `ramp.Generate(rule, declared)` gives one token for each step that an alias under the group of the rule names, in order and once, with a description. It refuses, each by name: an end that is not exactly one token with a color of its own; a step whose name is not a plain integer; no step at all; and whatever `New` and `At` refuse.
- `ramp.Read` refuses a rule without `group`; `tokens/rules/neutral.schema.json` describes and checks it.

Your scratch copies, ready and your own: /home/andreaaazo/.claude/jobs/5a681279/tmp/trial/work/armorer to change, and /home/andreaaazo/.claude/jobs/5a681279/tmp/trial/clean/armorer to restore from. Write nowhere else. In the first:
- `export MISE_TRUSTED_CONFIG_PATHS=/home/andreaaazo/.claude/jobs/5a681279/tmp/trial`, for your process only: never `mise trust`, never a global setting.
- the unit tests: `mise exec -- go test -count=1 -shuffle=on ./...`, from that folder (under two seconds).

Make six small faults of your own choice, one at a time, each from the clean base, in the code or the data of the change (never in its tests). The author already removed or changed each single check and value, one after the other, and saw a test fail, so do not repeat that: prefer subtle faults that keep every check in place, such as an order that changes, a boundary, a value taken from the wrong place, a result that is wrong only for some input, a path or a file named wrongly in an error, state shared between two calls, a caller's slice changed. Each must be a plausible mistake of a person, must compile, and must change what the code does for some input: show that input for each survivor.

Run nothing long, no `task check`, no WebFetch. Independent commands may run at the same time. Stop when the six are done.

Return, in under 500 words, a table: the number (M1 to M6), the fault word for word (file, before, after), and the first test that failed with its message, or "survived". Then, for each survivor, the smallest input that shows the wrong behaviour, what the code then does, and one line on whether a user of the package would really be harmed. Then anything you saw in the unmutated change that goes against what it promises, with the input that shows it. Report what you saw, what goes against the change included.

## Reply M

**Five of six faults survived; M6 matters most, then M1.** The clean base was green. Each fault passed `go vet`, and the suite ran three times shuffled, with the same result each time. The worktree changed during the trial: its code now differs from my base only by one comment in `rule.go`.

| # | Fault | Result |
| --- | --- | --- |
| M1 | `dtcg/open.go`, `fileNames`: `append(names, reader.locate(named.file))` → `append(names, named.file)`; `return slices.Compact(names)` → `names = slices.Compact(names)`, then `for index, file := range names { names[index] = reader.locate(file) }`, `return names` | survived |
| M2 | `dtcg/open.go`, `declaredIn`: `tokens = append(tokens, file.tokens[path])` → `if token := file.tokens[path]; !slices.Contains(tokens, token) { tokens = append(tokens, token) }` | survived |
| M3 | `dtcg/write.go`: `descend(root, groups[:1])[memberType] = typeColor` → the same inside `if index == 0 { }` (`for index, token`) | `TestWriteRefusesWhatTheFileWouldNotHold/name_of_a_member,_written_over`: got `MemberType`, path `a`, detail `$type`; want `Unsupported`, path `a.$type`, "token not read back as given" |
| M4 | `dtcg/write.go`, before the loop: nothing → `slices.SortFunc(tokens, …strings.Compare(left.Path, right.Path))` | survived |
| M5 | `ramp/generate.go`: `slices.Sort(steps)` → `slices.SortFunc(steps, …strings.Compare(strconv.Itoa(left), strconv.Itoa(right)))` | survived |
| M6 | `ramp/generate.go`, `findEnd`: `return token.Path != path` → `… \|\| token.Alias != ""`; `if len(ends) != 1 \|\| ends[0].Alias != ""` → `if len(ends) != 1` | survived |

**Survivors** (each input also run on the clean code, which is right)
- **M1:** the document names `made.json` and `./made.json`, with `except` = `made.json`.
  - It opens the excluded file: `Syntax in made.json`. With `dark.json` and `./dark.json`, that file is read twice (4 tokens, not 3).
  - Harm: real but unlikely. The generator reads its own output once a document mixes spellings.
- **M2:** `base.json` and `dark.json` declare the same `r.a`, with equal content.
  - It comes once, not twice.
  - Harm: small. `Generate` would no longer see an end declared twice (inferred), but both colors are equal.
- **M4:** `Write` of `[a.2, a.1]`.
  - The bytes are right, but the caller's slice becomes `[a.1, a.2]`.
  - Harm: small, only to a caller that reuses or shares the slice.
- **M5:** aliases `a.steps.10` and `a.steps.9`, dark end at lightness 0.05.
  - It returns 10, then 9.
  - Harm: almost none. `Write` sorts anyway, and the signed steps all have two digits.
- **M6:** `a.dark` with a color, `a.dark` again as an alias of `a.light`, and an alias to `a.steps.33`.
  - It returns step 33 with no error; the clean code gives `ErrEnd`.
  - Harm: real and silent. A theme that redeclares an end as an alias gets a ramp from the other color. The tests cover an end that is only an alias, and one with two colors, never the mix.

M3 died by accident: no test writes a valid file with two top-level groups. On `[a.1, b.1]` it refuses with `MissingType at b.1`.

**The unmutated change:** I found no input that breaks a promise as worded. 150,000 random token lists through `Write`, each in two orders, gave equal bytes or two refusals, and no extra token. Four remarks:
- **"Never opens `except`" holds by name only.** If the document also names `link.json`, a symlink to `made.json`, the content is read: `Syntax in link.json`.
- **An end inside the group is generated again.** With `from` = `a.steps.10`, `group` = `a.steps` and a role naming `a.steps.10`, `Generate` also returns `a.steps.10`, already declared by hand. The schema accepts this shape (its "another ramp" case). `Load` should then refuse the duplicate if both files are in sets (inferred from `checkDeclaredOnce`).
- **`Write` with no tokens** returns a valid file without tokens, not a refusal.
- **The doc comment of `Declared`** does not state the order, by file then by path.

The scratch copy is restored and equals the clean one.
