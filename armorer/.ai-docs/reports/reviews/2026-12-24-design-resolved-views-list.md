<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of design-resolved-views-list, 2026-12-24

- Skill: /revisiona
- Commit: `f28e8b47` in the worktree `.claude/worktrees/token-views`; the default branch read at `9d786ccc` (#264), which entered during this run.
- Reviews: `.ai-docs/reports/designs/2026-12-24-resolved-views-list.md` with its `source/`, ADR 0117, and the change of the same commit to `.ai-docs/topics/design.md`.

## Verdict

- **Ready with fixes.** No finding is blocking. Five are important, each with its fix and the check that proves it.
- The list, `input`, `tokens`, the writer and every value hold. What is weak is what surrounds them: the canvases, a third copy of the rule for paper, one rule with no exception for paper, and words that no test read.
- Level: full, because a published interface of tokens changes. This is the first review of this design.

## Findings

Words used here: a *view* is one choice of `theme`, `context` and `medium` with every role resolved, and that choice is its `input`. The *canvases* are the media `slide` and `cover`, with the page of A4, `sheet`; their *measures* are the tokens `layout.*` and `mark.*`. The *draft* is `source/views.diff` of the design. The *fixes* are `source/fixes.diff` of this review: they apply on `f28e8b47` with the draft on it.

With the fixes, the tests of the three packages and the lint are green, and of 109 faults seeded by `source/faults.py` none survives.

1. **The recipe for the canvases no longer holds** (the design, line 156, Choice 5).
   - It moves `isCanvas` into `deriveSheet` and says that all is then green. That was tried on their first draft. Their review, already in this base, keeps the measures on slides and covers, and the design never names it.
   - Laid over their code of today, not yet committed, `task generate` stops: `layout.canvas.height in map[context:brand medium:cover theme:dark] holds a value that is no color`.
   - Fix (decision 1): one filter in `resolveRoles`, which both files use. `isUndrawn` stays in `deriveSheet`; `isLeftOut` moves out of it, and takes this form:

     ```go
     func isLeftOut(path, medium string) bool {
         isMeasure := strings.HasPrefix(path, "layout.") || strings.HasPrefix(path, "mark.")
         isCanvas := slices.Contains([]string{coverName, paperName, slideName}, medium)

         return strings.HasPrefix(path, primitivePrefix) || isMeasure && isCanvas
     }
     ```

   - Not on every medium: a `mark.node` in a window, which ADR 0113 brings, would leave the JSON in silence (tried). With the three names it stops both files, by name (tried). Not in two places: the rule would be written twice.
   - It is **provisional**, and the design does not say so. `tokens` was chosen to hold type and measures one day: each group enters with its form. ADR 0117 now says it, the fixes say it in the schema and in `README.md`, and the open points of `.ai-docs/code/internal/views.md` owe it.
   - The canvases enter first, so this increment also does their part of the file:
     - `cover` and `slide` in the `enum` of `medium`, and in the choices of the test;
     - the sentence of `medium`, in the schema and in `README.md`: "Take wide, unless it is a page that is printed or a page of A4, its PDF too: then take sheet. A slide takes slide and a cover takes cover, their PDF too.";
     - the refused example `slide` becomes `print`;
     - `TestViewsHoldTheSignedColorsOfTheRolesAlone` passes over a token whose value is no `dtcg.Color`.
   - Check: 24 views, the bytes of `armorer.css` as before, unit tests and lint green. All tried on the two works joined, but for the browser test.
   - Important. Reproduced. Found by the author of the review and critic A.

2. **The rule for paper has a third copy, and it says less** (`tokens/armorer.resolver.json:31`; the design, line 142: "two places that cannot differ").
   - The description of `medium` says "Outside Brand, a sheet for paper takes the light theme". That is close to the option that the design rejected. Who starts from the tokens still makes a dark PDF in A4. With the sentence turned into "takes the dark theme", every test stays green.
   - `.ai-docs/code/tokens.md:40-42` keeps the dark sheets "for whoever reads the tokens without the style sheet", the very reader now told not to take them. The plan names neither.
   - Fix: the last sentence becomes "On a sheet, always light: Brand has one look in both themes.", held by `TestReadersOfTheTokensAreToldTheThemeOfASheet`, in the fixes. The canvases rewrite the same description: their words on slide and cover stay, above this sentence. In `tokens.md`, the dark sheets are there because the list holds every choice, and nobody is to take them; its "What no test holds" loses that part of `medium`.
   - Check: the test fails on "On a sheet, the theme of the reader". Tried.
   - Important: a published file out of line. Reproduced. Found by critics A and B.

3. **The new line on forced colours is wrong on paper** (the draft, `README.md`, "Colours outside a web page").
   - "Where the reader forces the colours of the system, take those, and none of the file" has no exception, and a test holds the words. On a dark palette of the system, a program that follows it makes a dark A4. The same `README.md` tells a web page to keep `screen` in that rule.
   - Fix (decision 3): "On a screen, where the reader forces the colours of the system, take those, and none of the file. On a sheet, take those of the file."
   - Check: the test holds both sentences, and fails without the second. Tried.
   - Important. Verified on the text; that a program does so is inferred, since none exists. Found by critic A.

4. **The tests hold fewer words than the design says** (the design, line 213, and G4: "each sentence").
   - Ten more changes to the section and to the schema stay green on the draft. Three weigh most: "does not force the colours"; the two lines on paper and on the size of a text deleted, half of the answer to finding 3 of the last review; and "Find a view by its place in the list", in the schema.
   - Fix: whole sentences in `TestReadmeTellsAProgramWhatTheFileCannot`, and `TestViewsSchemaSaysHowAViewIsFound`. Both are in the fixes. The three missed faults that the plan sends to `tokens.md` are then caught too, so step 7 of the plan writes none of them there.
   - Check: `source/faults.py`, 109 faults, none survives.
   - Important. Reproduced: ten green of ten. Found by critic B, and by the author of the review as nine pieces of the section that could be deleted with no test red.

5. **Two known arrivals are missing among the doors** (the design, "Doors and blast radius"; ADR 0117, "Consequences").
   - The schema is closed. From 1.0.0 it refuses the first token that is no colour, and `motion` in `input`, as it refuses a new medium; and a look-up of three members then finds no view. Only the media are named. ADR 0011 calls a new token a minor version, which for this file is true of a colour alone.
   - Fix (decision 2), done in ADR 0117 in this run: each comes before 1.0.0 or is a major version, and a new role of colour stays minor. `/implementa` says the same in `.ai-docs/code/internal/views.md`.
   - Not an open schema now: nobody reads the file, and a reader that matches the whole `input` would find no view all the same.
   - Check: a token `layout.margin` and a member `motion` are both refused by the schema, with Python `jsonschema`. Tried.
   - Important. Reproduced. Found by critic A.

6. **ADR 0117 did not say that the yes of the user is still owed.** Principle 17 asks for it on a one-way door, and these names become one at 1.0.0. Done in this run (decision 4): the ADR says that the user has not confirmed them yet. Minor. Verified. Found by critic A.

7. **The branch is behind `main`.** #263 brought ADRs 0103 to 0116. A merge conflicts in `.ai-docs/decisions/README.md` alone, and 0117 is still free. Fix: `/implementa` merges `main` first, with the canvases in it. The line of the ADR that said "not yet merged" is gone. Nothing in #263 changes the design: its tokens are not built. Its measures `data.*` will stop both files by name, until each has its form. #264 adds a kind of value, the style of a line: with its reader under the draft and its fixes the tests are green and both files keep their bytes, and a token of that kind stops the JSON by name (tried). Minor. Reproduced. Found by critic B and the author of the review.

8. **Some trials cannot be run again.** The folder of the design has the results of 96 faults without the script. Done in this run: `source/faults.py`, with those faults and thirteen more, and `source/Read.qml`, the reader in QML. The four schemas of Choice 2 are not kept: their table stands on its word. Minor. Verified. Found by critic B.

9. **"Each constraint of the schema" was more than its list showed**: 47 rows, without the pattern of `hex` or the limits of the numbers. Now true: each keyword removed alone, 59 times, and each of the 17 rules of the validator that the schema uses switched off alone: a test fails every time. Nothing to do. Minor. Reproduced. Found by the author of the review.

### To decide

Asked together of the session `manager-sessioni-claude`, which decides on the delegation of the user. All answered on 2026-12-24 with the option recommended.

| # | Question | Answer |
| --- | --- | --- |
| 1 | Where the measures are left out: one filter for both files that names the three canvases; one filter each; or on every medium | the first: it stops the generator instead of hiding a measure out of place. The canvases enter first, and `/implementa` moves their `isLeftOut` |
| 2 | What waits at 1.0.0: name every arrival in ADR 0117, or open the schema now | name them all |
| 3 | Forced colours on a sheet: the colours of the file, or those of the system | those of the file, the rule of the web pages |
| 4 | The yes of the user on the names that become one-way: owed before 1.0.0, or asked now | written as owed, not as given; the manager session carries it to the user |

## Doors

- `views` as a list, `input`, `tokens`, the rule of the sheet, and the closed values: two-way today, **one-way from 1.0.0** (ADRs 0011 and 0012). The plan, the backup and the test are in the design. The yes of the user was missing, and is now written as owed.
- Everything else is a two-way door.

## Since the last review

`.ai-docs/reports/reviews/2026-12-24-resolved-views.md` read the file of six views. What the design does with its seven findings:

| # | Now |
| --- | --- |
| 1, 2. The rule for paper, in the schema and in a test | answered in the schema and in `README.md`; the third copy is finding 2 |
| 3. The section is silent on four things | the four lines are there; one was wrong on paper (finding 3), and two were held by no test (finding 4) |
| 4. The rest of the section | answered by finding 4 and its fix |
| 5, 6. Words of each component, two edges | answered; each fails without its rule |
| 7. The same choice twice | answered in another form: `ErrTwice` |

## Checks

Not applicable: a design.

## Independent critique

- Level: full, because a published interface of tokens changes.
- Critic: `.claude/agents/critic.md`, twice: A with the first half of the checklist, B with the second.
- Count A: 5 findings: 3 accepted, 0 rejected, 2 to decide, answered; 0 withdrawn. Cost: 152,015 tokens, 2.1 minutes.
- Count B: 4 findings: 4 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 142,944 tokens, 2.5 minutes.
- Author: findings 1, 4 and 9 were noted before the first reply. Both replies came before the draft of this report was written, so what the author has beside a critic elsewhere came after reading it.
- The briefs and the replies, word for word: `.ai-docs/reports/reviews/2026-12-24-design-resolved-views-list/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 1 | rerun on the whole patch of the canvases, where the critic had one measure made by hand: the command stops; with the fix, 24 views and the same CSS | `held:` `.claude/skills/progetta/SKILL.md`, "the signed data of that work laid over the draft": it was laid, in the form before its review |
| A2 | To decide, answered: finding 5 | rerun: both refused by the schema | `held:` `.claude/skills/revisiona/checklist.md`, "Reversibility and blast radius" |
| A3 | Accepted: finding 2 | the two files, read; no test read the sentence | `held:` `.claude/skills/progetta/SKILL.md`, "Each word the design makes true" |
| A4 | Accepted: finding 3 | the draft and "In forced colours" of `README.md`, read | `held:` `.claude/skills/revisiona/checklist.md`, "under forced colours, on the screen and on paper" |
| A5 | To decide, answered: finding 6 | the form of "Decided by" is in this ADR alone, of 103 | |
| B1 | Accepted: finding 2 | as A3 | as A3 |
| B2 | Accepted: finding 4 | rerun on the draft untouched: ten green of ten; with the fixes, red | `held:` `.claude/skills/progetta/SKILL.md`, "For each value and condition the design writes, name the test that fails". Not the first of its class: the next rung is a test, and the fix is one |
| B3 | Accepted: finding 8 | the folder, listed | |
| B4 | Accepted: finding 7 | `git merge-tree`, rerun: one conflict | |

No new proposal: a line of the bar covers each fault. The one the design made for `/revisiona`, to read the default branch again before the verdict, still waits for the user; this run did it.

### Rebuttal

None: no finding was rejected.

## Sources

Read on 2026-12-24:

- The project at `f28e8b47`: `CLAUDE.md`, `.ai-docs/principles.md`, the checklist, the design and its `source/`, ADRs 0011, 0012, 0038, 0040, 0048, 0053, 0054, 0060 and 0117, `README.md`, the docs of `internal/views` and of `tokens`.
- `origin/main` at `9d786ccc`: what #264 changes in `internal/dtcg`; what #263 changes in the bar, in `.ai-docs/topics/design.md` and in the ADRs; ADRs 0105 and 0113.
- The work of the canvases, not committed, copied from its worktree and only read: `cmd/generate/main.go`, `tokens/`, `README.md`; their review of the same day.
- `github.com/google/jsonschema-go` v0.4.4, `jsonschema/validate.go`. Python `jsonschema`. golangci-lint 2.16.0 with the configuration of the repository. Qt, `qml6`: 372 HEX of 372 on the draft with its fixes.

Not verified:

- The canvases as they will enter `main`: their work may still change before its commit. The trial of finding 1 is run again on the merge.
- The browser test on the two works joined: the CSS keeps its bytes, so nothing it reads has changed.
- A reader in C++, or a typed one: only QML and Python read the list.
