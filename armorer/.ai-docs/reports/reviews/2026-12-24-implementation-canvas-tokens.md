<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of canvas tokens, 2026-12-24

- Skill: /implementa
- Commit: written on `123ed705`, in the worktree `.claude/worktrees/canvas-tokens`, then joined with `main` at `49c40ff4`.
- Implements: `.ai-docs/reports/designs/2026-12-24-canvas-tokens.md`, its one increment.
- Answers: `.ai-docs/reports/reviews/2026-12-24-design-canvas-tokens.md`, "ready with fixes", findings 1 to 17.

Words used here: a *canvas* is a slide, a cover or a composed page of A4. A *medium* is what a view is read on: `wide` (a window), `sheet`, `slide`, `cover`. A *view* is one choice of theme, context and medium. A *measure* is one of the seven signed lengths of a canvas. The *generator* is `cmd/generate`, which writes the style sheet.

## Agreed

- The seven measures become tokens on the three canvases, one file for each medium. `slide` and `cover` become choices of `medium`. The style sheet keeps its bytes.
- Level: full, because it adds published names of tokens.
- The run was started by the session `manager-sessioni-claude`, to which the user gave the answers of this work. What it decided is marked so.

## Points

| Point | State | Door | Proof |
| --- | --- | --- | --- |
| The 21 values, in `medium/slide`, `cover` and `sheet.tokens.json` | done | one-way from 1.0.0, signed in ADR 0065 | equal to the signed files of the composition, compared by a command; `TestTokensAreTheSignedOnes` on 24 views |
| The choices `slide` and `cover` | done | one-way from 1.0.0, signed in ADR 0078 | `TestModifiersAreTheSignedOnes`, `TestEveryViewOfTheDocumentIsRead` |
| `Permutations` names the view in a refusal | done | two-way | `map[medium:slide theme:light]: dtcg: MissingTarget in base.json at role: only` |
| What the style sheet leaves out, by name | done | two-way | `TestGeneratedFilesAreInLine`: no byte of `tokens/generated/` changes |
| The sums, the shape of a slide and of A4, one file for each medium, the seven in each file, the colours of a window | done | two-way | each test red before the data, or on its fault below |
| The changelog, the README, the docs | done | two-way | `TestChangelogNamesTheRoles`, `TestChangelogNamesTheChoices` |

The findings of the review:

| # | State |
| --- | --- |
| 1, 2, 4, 6, 7, 9, 10, 13, 14, 15 | done as the review says, each with its check |
| 3 | done in the docs. Two rows of "Risks", in ADRs 0053 and 0054, still say that the generator refuses `slide`: on the default branch only the status and the `Details:` line of an ADR change. The line of 0054 now sends to `.ai-docs/code/cmd.md`, which says what is true |
| 5, 8 | nothing to build here: ADRs 0078 and 0076 hold the answers of the user |
| 11 | done: the four docs, and the function is `isUndrawn` |
| 12 | done: `.ai-docs/topics/design.md` for the views in JSON, `design/motion.md` for the motion |
| 16 | nothing to fix; the four faults it names are in `source/faults.py` |
| 17 | done: the two texts are joined by hand on `main` |

Where it differs from the drafts:

- The two filters stand in `deriveSheet`, after all 24 views are resolved. The session of the views in JSON asked for it, since the draft of that work shares the step before; nothing had to move.
- The media that no name of a token may hold come from the list of the views, not from a list of their own. `narrow` enters with the type.
- The words of `medium` in the resolver document say no size: the tokens hold them.
- Six cases of the generator are new: a size on paper alone; two groups with almost the name of `layout` and of `mark`; a measure of each of the two in a window; a medium with no form.
- `TestChangelogNamesTheChoices` reads the entry of each choice, not the whole file (M4 of the trial). So `theme` and `context` have an entry each.
- `.ai-docs/code/tokens.md` was at 299 lines of 300. Its tests are a part of their own, `.ai-docs/code/tokens/tests.md`.

Decided by the manager session, on the user's delegation: a cover with measures of the disks says "VM". It is in `.ai-docs/topics/design/composition.md`.

**"86,776" does not fit on a cover.** The claim is 442 px wide, and the column 366 (`layout.thing`). Nothing here forces it: the measure is the signed one, the four covers of that claim stay refused, and the result has its slide.

### The proof of the tests

- Before the data and the code, the new tests were red for the reason each names: an unknown context, a measure that is missing, a refusal with no view, a name the changelog lacks.
- 255 faults, one at a time, in the code, the data, the changelog and the schema, and in the tests where a value and its signed row change together: 252 refused. `source/faults.py`, with what it said on the last code in `source/faults.txt`. They hold the 58 of the design, all refused, the checks of the review, and the seven of the trial. In `armorer/`:

  ```sh
  mise exec -- /usr/bin/python3 -I .ai-docs/reports/reviews/2026-12-24-implementation-canvas-tokens/source/faults.py .
  ```

- The three that pass: the height of a cover changed with its row, and M3 and M5 of the trial. All three are left to the review.
- One gap was found by the author first: a size on paper was left out with no word. It has its case now.
- The old and the new version of each changed check ran on the same 15 faults: both refuse all 15.
- **The signed tokens of the next works,** each laid over this change in a scratch copy:

| Work | What asks for a change | What it showed |
| --- | --- | --- |
| The type | eleven tests, and the generator: `medium narrow` | each asks for a row, a name, a type or a description, but one, below |
| The space, without its strokes, which the reader does not know yet | ten tests, and the generator: `medium narrow` | the same |
| The data, third round | eight tests, and the generator: `data.group.gap holds a value that is no color` | the node and the ring of its sheet are ours, 12 and 2 px. With 1.125rem in a window, each canvas keeps its own node |

- The one that asks wrongly: `TestOfficialSchemasTakeAnUnknownFlagOnlyBesideAReference` puts a flag in `$extensions` too, and the format leaves that map open. No token has one today, so it changes with the first that does. It is in `.ai-docs/code/tokens.md`, "A group or a medium more", with every other step.

## Mutation trial

A subagent, on its own copy: six faults, chosen as those most likely to pass. All six did. Each was run again here, on the code as mended.

| # | Fault | First result | Now |
| --- | --- | --- | --- |
| M1 | `layout.*` left out in a window too | survived | caught, `TestRunRefusesFaultsAndWritesNothing` |
| M2 | `layout.` and `mark.` without their dot | survived | caught, the same test |
| M3 | the changelog no longer says that the style sheet has no measure | survived | no test: words, for the review |
| M4 | in the changelog, the values of `theme` and of `context` swapped | survived | caught, `TestChangelogNamesTheChoices` |
| M5 | the old name of the resolver document, "Armorer colour" | survived | no test: words, for the review |
| M6 | paper written as "not `wide`" | survived | caught, `TestRunRefusesFaultsAndWritesNothing` |

The author had seen M2 pass before the trial, and had set it aside as harmless. It was not: a group of a later work would vanish on paper.

## Surface

None: no command, dependency, port, secret or permission.

## Rollout

- By the merge. No release, no deployment, no product. No generated file changes.
- The checks of the owner, in `armorer/`, each run here:
  - `task test:unit` passes;
  - `task generate:check` passes, with no change in `tokens/generated/`;
  - `jq '.mark.node."$value"' tokens/medium/slide.tokens.json` says 24 px.
- Signal to go back: the gate of CI red on `main` for these files.
- **The open works:**
  - the views in JSON, `worktree-token-views`: whichever enters second adds `slide` and `cover` to the schema of the views, with their sentence there, in the README and in the test (agreed through the manager session). Its file takes only colours, so it leaves out `layout.*` and `mark.*` by name on every medium: this change leaves them out on paper alone, and only for the style sheet. Read in its design, not tried;
  - the reader of the strokes, in `internal/dtcg`, has a pull request open and enters first: this change touches `permutations.go`, its test and a comment of `error.go` there. Whoever ships this one joins `main` again and runs the unit tests.

## Checks

- The fast checks: exit 0, on the whole repository.
- The unit tests, `task test:unit`: exit 0, eight packages, the browser included.
- The title `feat(armorer): add the measures of a slide, a cover and a sheet`: accepted by `task lint:title`.
- Only CI shows: the browser on the runner, and the root `task test:unit` with every module in it.

## Verified

- The Figma file *Personal Brand → Main*, read only: Brand Foundations but for its old Brand Book, and the cards of Color Specification. The MCP does not show the title of the file, so it was known by the ids of its pages (agreed with the manager session). It gives no measure for a cover or a slide, so nothing there disagrees.
- The counts of the docs: 24 views, 38 rules, 91 pairs in each view, 2184 measures.
- The words of each measure against the signed drawing of each canvas: true on the three.

Not verified:

- The measures on a piece: nothing draws them yet. They come with increment 2 of the composition.
- **Held by no test:** the height of a cover changed with its row, since 630 follows from nothing; the words of the node and of the ring swapped in the three files; the words of `medium`. A review reads them.

## Way back

- Revert the commit: the tree is the one before. Nothing reads the measures.
- Once the type, the space or the data write in the files of a slide or a cover, a revert would take their choice away: from then on, fix forward.
- From 1.0.0, a renamed measure keeps an alias marked `$deprecated` for one major version, which the reader must learn first; a renamed medium keeps two names over one file (ADR 0078).

## Independent critique

- Level: full, because it adds published names of tokens.
- Critic: none in this run. `/revisiona` follows, with its two critics. The fixes made here are those of the review of the design, and at the full level the code has a review of its own.
- Trials: one mutation trial, 6 faults, 6 survivors: 5 accepted, of which 4 now caught and 1 written in the doc; 1 rejected. Cost: 110,193 tokens, 3.5 minutes.
- The brief and the reply, word for word but for the paths: `.ai-docs/reports/reviews/2026-12-24-implementation-canvas-tokens/critique.md`.

### Verdicts

The reply gives no gravity; the one here is the author's.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 | Accepted, important, fixed | run again: it passes on the first code, and is refused now. It is the fault of finding 1 of the review, on the other group | `held:` `.claude/skills/implementa/SKILL.md`: "Replace each with a near one too, narrower and wider". The next rung is a test: the new case |
| M2 | Accepted, minor, fixed | run again, each prefix alone | |
| M3 | Rejected, minor | run again: it passes. It is a sentence, true today, and `README.md` says it too. A test of its words would ask for one wording. The increment that writes the measures in the style sheet changes this entry | |
| M4 | Accepted, important, fixed | run again: a reader would write `data-theme="brand"`, which selects nothing | `bar:` the line under "To decide". No case can hold it: `.ai-docs/evals/` has no seeded change yet. M4 in `source/faults.py` proves it: the first test let it pass |
| M5 | Accepted, minor, fixed in the doc | run again: it passes. No output reads the name; `.ai-docs/code/tokens/tests.md` lists it among what no test holds | |
| M6 | Accepted, minor, fixed | run again, with the window of the fixture under another name | |

### To decide

- **Does "Tests" of `.claude/skills/revisiona/checklist.md` gain a line on names looked for in a text?** The fault is M4: it had already passed the fix of finding 7 of the review. Recommended: yes. **Waiting for the yes of the user,** and not refused: the manager session takes the lines of the skills to the user together, and left this one out until then. It holds nothing of this change back: the test is mended here. The line, word for word:

  ```markdown
  - A test that looks for a name in a text reads the entry that speaks of it: found anywhere
    in the file, a name passes under the wrong one.
  ```

- The other answers this work needed were given before it: ADRs 0076 and 0078, and the "VM" above.

### Rebuttal

None: nothing of gravity blocking or important was rejected.

## Sources

Read on 2026-12-24:

- The design, its review and their drafts; ADRs 0011, 0053, 0054, 0065, 0076 and 0078; the third round of the composition, of the space and of the data, and the foundations of the type; `tokens/`, `internal/`, `cmd/` and their docs at `123ed705`.
- The design of the views in JSON at `f28e8b47`.
- DTCG 2025.10, by its two schemas in `tokens/testdata/dtcg-2025.10/`: a context is a list of files, and `$extensions` is open.
- Tools, as pinned: Go 1.27.5, golangci-lint 2.16.0, Biome, Chrome headless shell 159.0.8154.112; Python of the machine for the faults and the overlays.
