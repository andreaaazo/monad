<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the resolved views as a list, 2026-12-24

- Skill: /implementa
- Commit: written on `7d11303d`, in the worktree `.claude/worktrees/token-views`, which holds the measures of a canvas at `384873c5` and, with them, `main` at `4628cd79`.
- Implements: `.ai-docs/reports/designs/2026-12-24-resolved-views-list.md`, its one increment, with the fixes of `.ai-docs/reports/reviews/2026-12-24-design-resolved-views-list.md`, "ready with fixes".

Words used here: a *view* is one choice of `theme`, `context` and `medium` with every role resolved, and that choice is its `input`. The *canvases* are `slide`, `cover` and the page of A4, `sheet`; their *measures* are the tokens `layout.*` and `mark.*`.

## Agreed

- `tokens/generated/armorer.views.json` becomes a list, one view for each choice of the resolver document, each with its `input` and its `tokens`: 24 today, with 31 roles in each.
- The five important findings of the review and its minor ones, each with its fix.
- The run was started by the session `manager-sessioni-claude` on the delegation of the user. It asked to build on the branch of the canvases, reviewed and not in `main` yet, and to stop if a rule forbids it. None does: `CLAUDE.md` asks that a worktree is made from the default branch, and `/consegna` brings that branch in again before it ships.
- Level: full, since a published interface of tokens changes; the design and its review are at the same level.

## Points

| Point | State | Files | Proof |
| --- | --- | --- | --- |
| The list, its `input`, its `tokens`; `ErrTwice` | done | `internal/views/views.go`, its test | red before the code; its lines changed one at a time |
| The schema, closed, with a sentence at each choice | done | `tokens/armorer.views.schema.json` | 59 constraints taken away alone, and the 17 rules of the validator that it uses switched off alone: a test fails each time |
| Finding 1: one filter for both files, `isLeftOut`, in `resolveRoles`, on the three canvases by name; `isUndrawn` stays with the style sheet | done | `cmd/generate/main.go`, its test | a mark in a window stops both files, by name; 19 faults in the filter, all caught; `armorer.css` keeps its bytes |
| Finding 1: `cover` and `slide` in the schema, in the sentence of `medium`, in `README.md`, in the tests | done | the schema, `README.md`, `tokens/views_test.go` | red before: "the schema takes … medium:[sheet wide], the document gives … [cover sheet slide wide]" |
| Finding 2: "On a sheet, always light" in the resolver document | done | `tokens/armorer.resolver.json`, below the words of the canvases; `.ai-docs/code/tokens.md` | `TestReadersOfTheTokensAreToldTheThemeOfASheet` |
| Finding 3: forced colours on a screen, never on a sheet | done | `README.md` | `TestReadmeTellsAProgramWhatTheFileCannot` |
| Finding 4: every sentence that a reader is told | done | `tokens/views_test.go` | 38 changes of these words, none survives |
| Finding 5: what must come before 1.0.0 | done | ADR 0117, in the review; now `.ai-docs/code/internal/views.md` too | words |
| The docs that the list makes false | done | `.ai-docs/`: `code/internal/views.md`, `code/cmd.md`, `code/tokens.md`, `code/tokens/tests.md`, `overview.md`, `topics/design.md`, `topics/design/type.md` | read against the code |

Every door is two-way today. The names `input` and `tokens`, the closed values and the rule of the sheet are one-way from 1.0.0: the plan, the backup and the test are in the design. The yes of the user is still owed, as ADR 0117 says.

What differs from the draft of the design and from the fixes of the review:

- The sentence of the resolver document was put in by hand: the canvases had written that line again.
- Three cases more in the test of the command. The first round of faults had one survivor, the name `primitive.` cut to `p`: a new group would have left both files in silence. The second is the measure in a window among the views, which only the style sheet had. The third came from the trial, M1.
- The words that M4 and M6 to M9 changed are held by the tests, beyond those the review asked for.
- `CHANGELOG.md` says "each colour role": the measures are names of the changelog too, now.

**Seeded faults**, one at a time, in a scratch copy: 137, in the writer, the command, the schema and each sentence a reader is told, those of the trial below included; none survives. The script is `source/faults.py`.

## Mutation trial

A subagent, on its own copy, with the seeded faults above unread: nine faults, one caught, eight survived. Each was seeded again here, on the tests as they are now.

| # | Fault | First result | Now |
| --- | --- | --- | --- |
| M1 | on a slide and a cover, all that is no colour is dropped in silence | survived | caught: a size on a slide alone stops the views |
| M2 | every name that contains `mark.` left out | caught | caught |
| M3 | the error of `Canonicalize` dropped | survived | no test: no input reaches it, since `json.Marshal` just made its value. It was already in "Open points" of `views.md` |
| M4 | "the components and of the HEX", at `colorSpace` in the schema | survived | caught: its words are read whole |
| M5 | a hyphen taken in the name of a role | survived | caught: `color.text.on-fill` is refused |
| M6 | a slide and a cover "in the colours of a sheet", in the resolver document | survived | caught: the test reads the end of that sentence too |
| M7 | the rows of `components` and `hex` swapped in `README.md` | survived | caught: each name is read with the start of its meaning |
| M8 | the example of `README.md` with the light view and its HEX, under words that say dark | survived | caught: the sentence is read with its input |
| M9 | the roles for one size of text sent to `tokens/medium/` | survived | caught: the two links are read |

## Surface

None: no command, dependency, port, secret or permission. The generated file grows from 1,696 lines to 6,918, 153 kB.

## Rollout

- It takes effect at the merge. No program reads the file, so nothing coexists.
- After the merge: `gh run list --workflow ci.yml --branch main --limit 1` reads "success"; and this prints `#EABFB9`:

  ```sh
  jq -r '.views[] | select(.input == {"context": "product", "medium": "wide", "theme": "dark"}) | .tokens["color.state.error"].hex' tokens/generated/armorer.views.json
  ```

- Signal to go back: `task generate:check` fails on `main` with no change to a token, or a reader finds no view, or two, for a whole input.
- **What `/consegna` meets.** It brings `main` in once the canvases are there. The colour of the step, `color.data.step`, enters first too: laid over this work in a scratch copy, `task generate` writes it in every view by itself, 32 roles, and only the changelog asks for its line, which conflicts. Its docs conflict in `tokens.md`, `tests.md`, `data.md` and `icons.md`, as they do with the canvases alone.

## Checks

- The fast checks, `task check`: exit 0; the strict lint, 0 issues.
- The unit tests, `task test:unit`: exit 0, nine packages. The browser test is among them, never skipped: on its own, with the pinned Chrome 159, its two tests pass.
- Only CI shows: the root checks and `task test:unit` with every module in it.

## Verified

- The 24 views are 6 different sets of colours: Brand, and the two themes, each in a window and on a sheet. A slide and a cover have those of a window.
- A reader in QML, with `qml6`, finds each of the 24 views by its whole input and takes 744 HEX of 744 unchanged; with a member of the input less it finds none.
- A medium more, `narrow`, in a scratch copy: 30 views, and nine tests fail, four of them of the views. None is silent.
- `armorer.css` has the same bytes as before the increment, so nothing that is seen changes, and no render is owed.

Not verified:

- A reader in C++, or a typed one, on the list.
- The canvases as `main` will hold them, if they change before they enter.

## Way back

- Revert the commit: no program and no other file reads the list.

## Independent critique

- Level: full, because a published interface of tokens changes.
- No critic ran here: at this level those of `/revisiona` read the change (`.claude/skills/implementa/SKILL.md`).
- Trials: one subagent, for the mutation trial above. Cost: 119,274 tokens, 3.3 minutes. Eight survivors: seven caught now, one with no input that reaches it.

## Sources

Read on 2026-12-24:

- The project at `7d11303d`: `CLAUDE.md`, `.ai-docs/principles.md`, the checklist, the design, its review, ADRs 0011, 0053, 0113 and 0117, the docs of each path touched.
- `github.com/google/jsonschema-go` v0.4.4, `jsonschema/validate.go`, for the rules switched off.
- The branch of the colour of the step at `396dbe93`, read and laid over a copy.
- Go 1.27.5, golangci-lint 2.16.0, Chrome 159.0.8154.112, jq 1.8.2, all pinned by the repository; Qt, `qml6`, of the machine.
