<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the style sheet, the fixes of its crit, 2026-12-23

- Skill: /implementa
- Commit: written on `c212c34`, in the worktree `.claude/worktrees/token-outputs`.
- Answers: `.ai-docs/reports/crits/2026-12-23-style-sheet.md`, "revise", findings 1 to 10.

## Agreed

- The ten findings of the crit, in one run. Two change the style sheet, eight are words of `README.md`.
- Not here: the JSON, pull request 2 of the design.
- Level: full. A run that makes the fixes of a crit has at least the level of that crit (`.ai-docs/critique.md`).

## Points

Every point is a two-way door: the version is 0.x, and no product reads the sheet.

| # | State | What changed | Proof |
| --- | --- | --- | --- |
| 1 | done | `internal/css/sheet.css.tmpl`: on paper a chosen dark takes the light scheme; Brand prints its ground | `tokens/browser_test.go`, on paper, fails without each of the two rules. `paper-controls.png`: the text of the page from Lc 53 to 105, an empty field from 0 to 103, a filled one from 49 to 106, a disabled one from 8 to 82 |
| 2 | done | the same file: `only` on the two themes | the same test, with a dark theme imposed on both systems, fails without `only light`. `only dark` changes what is painted and not what is computed: `TestSheetSetsNothingElse` holds it. `imposed-dark.png`: the first bar from Lc 0 to 88 with light chosen, and to 77 with dark |
| 3 | done | `README.md`: a link in the ink, with its underline | `controls-*`: Lc 96 in dark, from 54 |
| 4 | done, one part changed | `README.md`: the rules of an enabled field and of a disabled button; the edge of a native mark takes no colour | the same images. Placeholder in dark: Lc 60, from 21. Disabled button: 55, from 20 |
| 5 | done | `README.md`: the order of the layers | the browser test tries a rule in a layer before the sheet, in one after it, and in none |
| 6 | done, one part changed | `README.md`: `accent-color` and the selection | the same images, in a section of each kind |
| 7 | done | `README.md`: `@page { margin: 0 }` | `paper-brand.png`, right |
| 8 | done | `README.md`: a registered variable, and a property that children inherit | tried in the pinned browser |
| 9 | done | `README.md`: the ground and the ink together, or neither | tried in the pinned browser |
| 10 | done | `README.md`: `print-color-adjust: exact` on a mark, a bar or a filled button | `paper-dark.png`, right |

Files: `internal/css/sheet.css.tmpl`, `internal/css/css_test.go`, `tokens/generated/armorer.css`, `tokens/sheet_test.go`, `tokens/browser_test.go`, `tokens/testdata/browser/`, `README.md`, `CHANGELOG.md`; the docs of their paths, ADRs 0040 and 0036 (their "Confirmation"), `.ai-docs/topics/design.md`, `.ai-docs/sources.md`. No new decision, so no new ADR.

Where it differs from the crit:

- **The selection is `:root ::selection`, not `::selection`.** With the rule of the crit, a selection in a dark section of a light page cannot be seen: `#15161c` painted on `#121319`. The browser declares the right colour there and paints the one of the page. The images of the crit had no section inside a page. With `:root` in front, it is right in every section, in light and in dark (read from the pixels).
- **A disabled button needs one rule, not a drawing of its own.** The crit said to draw it from the roles. `color` alone reaches it: Lc 55. A checkbox, a radio button and a range do have to be drawn.
- **An enabled field takes its ink too,** `--color-text-primary`. Finding 9 asks for the ground and the ink together, and the trial saw that the field broke it.
- **`accent-color` stands on `input` and `progress`, not on `:root`.** On `:root` it freezes, as finding 8 says.

The proof of the tests:

- Before the change, the new tests failed for the reasons they name: a theme imposed, the colours on paper, the ground of Brand on paper.
- Then 33 faults, each alone in a scratch copy: 20 in the template, 2 in `README.md`, 11 in the tests and their page. 30 were caught by a test other than the literal. Of the three left, two are caught now (`only dark`, and `exact` with `!important`); the third, the rule for paper on any theme, changes nothing: a chosen light is already light.
- After the trial, 9 more: its four of the template, `only` left out twice, `exact` with `!important`, and two in the new test. All caught.

## Renders

`node source/render.mjs BROWSER OUT_DIR` makes them, twice with the same bytes. `source/before.css` is the sheet at `c212c34`, formatted. The rules of `README.md` are read from the file, word for word.

| Image | Columns | What changes |
| --- | --- | --- |
| `controls-light-page-scale-1.png`, `-2` | the browser alone; the rules of `README.md` | a light page with a dark section and a Brand one: links, fields, marks, selection |
| `controls-dark-page-scale-1.png`, `-2` | the same | a dark page with a light section |
| `imposed-dark.png` | light chosen, before and after; dark chosen, before and after | the choice holds, and the first bar is back |
| `paper-dark.png` | before; after; after with finding 10 | a chosen dark prints in light |
| `paper-brand.png` | before; after; after with finding 7 | Brand prints on Void Black |
| `paper-controls.png` | before; after; after with the rules of `README.md` | the native fields of a dark page and of a Brand section can be read |

- Looked at, all eight. No colour of a role moves on screen where nothing is imposed.
- For the crit: an unchecked box and a range in dark keep the faint edge of the browser. The native button keeps its grey.
- The face is the one of the machine: the type of Armorer has no token yet.

## Mutation trial

A subagent, on its own copy: six faults and five probes. Each survivor was run again here.

| # | Fault | First result | Now |
| --- | --- | --- | --- |
| M1 | the ground is drawn on screen alone, so Brand loses it on paper | only the literal | caught, `TestSheetSetsNothingElse` |
| M2 | the roles of Brand are `!important`, so a product cannot set its own | only the literal | the same |
| M3 | `accent-color` on `:root`, in the sheet | only the literal | the same |
| M4 | the order of the layers in `README.md`, reversed | survived | no test: words, for the review |
| M5 | the ink of the selection in `README.md`, wrong role | survived | no test: the render draws the rules of the file |
| M6 | `forced-color-adjust: none` on Brand | only the literal | caught, `TestSheetSetsNothingElse` |

It also tried every sentence of `README.md` in the browser, and found these:

- **A.** A page made dark with `color-scheme: dark`, and no attribute, prints dark. `README.md` now says to use `data-theme` for a page too.
- **B.** Only text that takes a role disappears in a part with its own `color-scheme`. Said so.
- **C.** The field had a ground and no ink. Fixed.
- **D.** A role that a product sets on `:root` does not reach a Brand section. Said so.
- **E.** A script does not always get `light-dark(…)`. Said so.
- **F.** Two sentences of `.ai-docs/code/internal/css.md` were wrong. Fixed.
- **G.** A page with no attribute follows a dark theme that the browser imposes, and on a light system its first bar almost disappears.

## Surface

- **`--allow-file-access-from-files`, in the browser of the tests.** Need: the script reads the rules of the sheet, to show the ones for paper. Threat: the page could read other files of the machine. It is ours, and no name resolves, so nothing leaves.
- Nothing else: no dependency, port, secret or permission.

## Rollout

- It takes effect at the merge, in the checks. Nothing is deployed, and no product reads the sheet.
- After the merge: `gh run list --workflow ci.yml --branch main --limit 1` reads "success".
- Signal to go back: the gate of CI red on `main` for these files.

## Checks

- The fast checks, on the final work: exit 0. One run before it failed on the form of the new test in `tokens/sheet_test.go`; rewritten, it was seen again to fail on its nine faults.
- The unit tests, `task test:unit`: exit 0, six packages.
- The title `fix(armorer): hold the chosen theme on paper and under an imposed dark`: accepted by `task lint:title`.
- Only CI shows: the browser on the runner, with the libraries of its image; and the root `task test:unit`, with every module in it.

## Verified

- The new sheet against the one the crit proposed and rendered: the same pixels in the four images that hold both.
- `only`, 2.1, and `print-color-adjust`, 4.1, in CSS Color Adjust 1; the order of the layers in Cascade 5, 6.4.3; what a highlight takes from its element, in CSS Pseudo-Elements 4; `accent-color`, in CSS UI 4.
- `forceDarkModeEnabled` and `allow-file-access-from-files`, in `chromium/src` at the tag 159.0.8154.112.

Not verified:

- Any browser but the pinned one, a phone that imposes dark, and a real printer.
- The branch does not hold the last five commits of the default branch: `/consegna` merges them.

## Way back

- Revert the commit. Nothing reads the sheet.

## Independent critique

- Level: full, because it makes the fixes of a crit at the full level.
- Critic: none in this run. The second crit follows, limited to the fixes, then `/revisiona`.
- Trials: one mutation trial, 6 faults and 5 probes. Of its six holes, 4 accepted and now caught, 2 rejected; 7 remarks, 6 accepted, 1 left open. Cost: 162,019 tokens, 7 minutes.
- The brief and the reply, word for word: `.ai-docs/reports/reviews/2026-12-23-implementation-style-sheet/critique.md`.

### Verdicts

The reply gives no gravity; the one here is the author's.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 | Accepted, important, fixed | run again: caught by the new test alone | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": a test sees only the conditions its fixture meets. The next rung, a test, is here |
| M2, M3, M6 | Accepted, minor, fixed | the same | `held:` the same line |
| M4 | Rejected, minor | the browser test proves both orders; the line of `README.md` is words, which the review reads. Named in `.ai-docs/code/tokens.md`, "What no test holds" | — |
| M5 | Rejected, minor | `source/render.mjs` draws the rules of `README.md`: the selected words would vanish from `controls-*`. A test would write the same rules twice | — |
| A | Accepted, important, fixed | printed here: a dark page with `color-scheme`, a light one with `data-theme` | `work:` the advice covered a part and not the page |
| B, C, D, E | Accepted, minor, fixed | a page in the pinned browser | `work:` |
| F | Accepted, minor, fixed | the doc, read | `work:` |
| G | Left open | run again: `#403e42` on `#1e1f26`. The user chose a page that stays free (ADR 0025), and the crit asked for `only` on the two themes alone. Written in "Open points" of `.ai-docs/code/internal/css.md` | — |

### To decide

- **The line of the bar that would have caught the selection.** The crit passed `::selection`, since its images had no section inside a page. Proposed for `.claude/skills/revisiona/checklist.md`, "What is seen": "A change of a theme or of `color-scheme` is rendered on every link and control the browser draws by itself, on the page and in a section of the other theme, on paper without the grounds and with them, and under a dark theme the browser imposes." Answer of the user: add it. Written in this run. No case of `.ai-docs/evals/` goes with it: the renders of "Commands" read "none", so `/direzione-critica eval` cannot run yet.

### Rebuttal

- None: nothing of gravity blocking or important was rejected.

## Sources

All read on 2026-12-23.

- The crit, ADRs 0018, 0025, 0038, 0040 and 0036, at `c212c34`.
- CSS Color Adjust 1, of 2025-12-16; CSS Color 5, Working Draft of 2026-12-18; CSS Cascade 5, of 2022-01-13; CSS Pseudo-Elements 4, Working Draft of 2025-06-27; CSS Basic User Interface 4, Working Draft of 2026-01-20; Media Queries 5, Working Draft of 2026-02-19.
- Chromium at the tag 159.0.8154.112: `settings.json5`, `content_switches.cc`.
- Go 1.27.5, Node 26.15.0, ImageMagick, Poppler, golangci-lint, Biome 2.6.11 and the other pinned tools of the repository, run in the worktree and in scratch copies.
