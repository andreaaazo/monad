<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The mutation trial of the dim edge and of the veil, 2026-12-31

A part of `.ai-docs/reports/reviews/2026-12-31-implementation-dim-disabled-edge.md`: the brief and the reply of the subagent, word for word, letter M. The two commits are named as they stood then, before the fixes were folded into each. `<repo>` and `<scratch>` stand for the folders of the machine. The headings of the reply are one level down, and its title is this one.

## Brief

Read `<repo>/armorer/CLAUDE.md` first, then `git show 5bd2f1ab` and `git show 140b9e9a` in `<repo>` (read only, change nothing there, no git command that changes anything).

Work in a copy of your own alone: `cp -r <scratch>/crit/base <scratch>/crit/M/`. The two commits add the role `color.border.control.disabled` with a use `dim` that has a least and a most, and the role `color.surface.veil` with two rules for `dialog:modal::backdrop`.

Make **six** small faults of your own choice, three in each commit, each alone, in what the commits wrote and not in their tests: a value changed, a condition inverted, an element left out, a sentence of `docs/` that takes a value or a name from the data turned false. Choose what you think the tests miss, not what they obviously hold. After a fault in a token file or in `tokens/contrast.json`, write the generated files again: `sh <scratch>/crit/tt.sh <absolute folder of the copy>/armorer scripts/generate`. Then run the tests, one command at a time: `sh <scratch>/crit/tt.sh <absolute folder of the copy>/armorer go test -count=1 -timeout 100s ./internal/contrast ./docs ./cmd/... ./tokens`. Run them once with no fault first. Put each fault back before the next. The machine is busy: nothing in parallel, no run over two minutes.

Reply with a table: number M1…, the fault (file, before, after), the tests that failed by name, or "survived". For each that survived, one line: what a user would see, and the test that would kill it. In what you write, no path of this computer: say `<repo>` and `<scratch>`.

## Reply

**All six faults survived.** With no fault, the four packages are green in 40 s. Each fault then ran alone with `-count=1`, one run at a time, in `<scratch>/crit/M/base`.

Paths below are under `<repo>/armorer/`. No fault touched a token file or `tokens/contrast.json`, so nothing had to be generated again. By reading, the values in those files are signed in the tests, so I aimed elsewhere.

| N. | Commit | Fault: file, before → after | Tests that failed |
| --- | --- | --- | --- |
| M1 | `5bd2f1ab` | `docs/colour.md`, "Lines and edges": once it does not answer, its edge "takes `color.border.control.disabled`, dimmer than any edge that answers" → "takes `color.border.control`, dimmer than any edge that answers" | survived |
| M2 | `5bd2f1ab` | `tokens/contrast.schema.json`, description of `use`: "… a mark or a series. dim: the edge of what does not answer." → "… a mark or a series." | survived |
| M3 | `5bd2f1ab` | `internal/contrast/pairs.go`, `ReadPairs`: `dim.Most >= pairs.Nontext` → `dim.Most == pairs.Nontext` | survived |
| M4 | `140b9e9a` | `docs/colour.md`, "Contrast": Lc 30 at the most, "on purpose, those in `color.text.primary` too" → "on purpose, but for those in `color.text.primary`" | survived |
| M5 | `140b9e9a` | `docs/web.md`: "A dialog opened in another way gets no veil, since the page behind it still answers" → "A dialog opened in another way gets the same veil, though the page behind it still answers" | survived |
| M6 | `140b9e9a` | `CHANGELOG.md`: "Two rules in `docs/web.md`, `dialog:modal::backdrop`" → "Two rules in `docs/web.md`, `dialog::backdrop`" | survived |

### What a user would see, and the test that kills it

- **M1.** Who follows the page on colour gives a disabled control the edge of a live one, which is what the commit set out to end. **Kill:** in that item, the names after "Once it does not answer" are, in order, the tokens whose descriptions start "What does not answer" and "The edge of what does not answer". `TestThePageOfSpaceTakesEachNameByItsUse` already does this for `docs/space.md`.
- **M2.** Who writes a pair in an editor is offered `dim` with no word on what it is, while the other four uses are explained. **Kill:** for each value of the `enum` of `use`, the description holds that value followed by `: `. `TestContrastSchemaDescribesEveryMember` only asks that a description exists.
- **M3.** A file with `nontext` 45 and `dim.most` 60 is read without a refusal, so a disabled edge louder than a live one passes as dim. The schema does not compare the two members. Today's file stays safe, because its 30 and 40 are signed in the tests of `tokens/`. **Kill:** one more case of `ErrDim` in `TestReadPairsRefusesWhatWouldLetPairsPass`, with `{"least":25,"most":60}` under 45. The only case there now is a most equal to 45.
- **M4.** The reader is told that the main text stays strong behind a dialog, when it recedes with the rest. **Kill:** add "those in `color.text.primary` too" to the words that `TestEveryWordBehindADialogRecedes` looks for in `docs/colour.md`. The measure in that test already covers the role.
- **M5.** The reader expects a veil behind a pane or a popover, and either looks for a fault in the rule or widens the selector to get one. **Kill:** `checkWebPageSays(t, "A dialog opened in another way gets no veil")` in `TestTheRulesOfTheWebPageHoldUnderTheseConditionsAlone`. The browser test already holds the behaviour, on `dialog+dialog::backdrop`.
- **M6.** Who updates their copy of the rules from the changelog writes the wider selector. It also veils a `<dialog popover>`, over a page that still answers. That effect is recorded in the project's own review of the veil; I did not draw it again. **Kill:** each selector with `::` that the changelog quotes opens a rule in `docs/web.md`.

### How far this is checked

- **The kills work.** I wrote the six as scratch tests. All pass with no fault, and each fails on its own fault. They are in `<scratch>/crit/M/zz_kill_test.go.txt`, as sketches and not in the style of the project.
- **The runs do see faults.** As a control outside the six, `dim.Most > pairs.Nontext` turned `TestReadPairsRefusesWhatWouldLetPairsPass/as_loud_as_what_answers` red.
- **Which gaps were already known.** `.ai-docs/code/tokens/unheld.md` does not name M2, M3 or M5. I also found no line there for the sentences of M1 and M4, nor for a selector quoted in the changelog (M6). Its own rule says a test holds "the names, the values, the lists, the links and the selectors" that a sentence takes from the data or the code. M1 and M6 fall under that rule. M4 and M5 are nearer to plain words, which the project chooses not to hold.
- **Weight.** M3 is the only one in code. The other five are texts that a reader acts on.

### State left behind

- Every fault is put back, and the copy is equal to `<scratch>/crit/base`.
- I wrote nothing in `<repo>`. It was clean at the start and now has uncommitted changes that are not mine, in `CHANGELOG.md`, `docs/space.md`, `docs/web.md`, two test files of `tokens/` and `.ai-docs/`. I read the diff of all but `.ai-docs/`, where I read only `unheld.md`. The six lines I changed still stand there, and nothing in that diff would catch any of the six. I did not run the tests on it.
