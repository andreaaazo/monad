<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the style sheet, the fixes of its second crit, 2026-12-24

- Skill: /implementa
- Commit: written on `9364f9b`, in the worktree `.claude/worktrees/token-outputs`.
- Answers: `.ai-docs/reports/crits/2026-12-24-style-sheet.md`, "ready with fixes", findings 1 to 10.

## Agreed

- The ten findings of the crit, in one run. One changes the style sheet, one the test, eight the words and the rules of `README.md`.
- Not here: the JSON, pull request 2 of the design.
- Level: full. A run that makes the fixes of a crit has at least the level of that crit (`.ai-docs/critique.md`).

## Points

Every point is a two-way door: the version is 0.x, and no product reads the sheet.

| # | State | What changed | Proof |
| --- | --- | --- | --- |
| 1 | done | `README.md`: `@page` takes the ground of the page, and the margins stay | the same pixels as the third pair of `paper-brand-two-sheets.png`, in the folder of the crit |
| 2 | done | `internal/css/sheet.css.tmpl`: `only light dark` on `:root` | `tokens/browser_test.go` fails without `only`. `controls-imposed-dark.png`, second page; the sample page has the same pixels as `no-attribute-imposed-dark.png` of the crit: the bar at Lc 88, the button at 97 |
| 3 | done, two parts added | `README.md`: `.button` and `.field` in the roles, dashed with no fill when disabled | the browser test, in 12 choices of a section. `controls-*`: disabled words in dark from Lc 48 to 61, and one height |
| 4 | done, one part changed | `README.md`: the `<select>`, the submit, the placeholder, the progress bar, the edges a rule cannot reach | the same test and images. Disabled `<select>` in dark: Lc 61, from 28; in light 70, from 43 |
| 5 | done | `tokens/browser_test.go` and its page: the colours on paper are read while the browser prints, and light is expected wherever no Brand is | it fails when the page reads them on the screen |
| 6 | done, one part changed | `README.md`, "In forced colours" | a run of the browser test in forced colours. `controls-forced-colours.png` |
| 7 | done | `README.md`: `.field` is one class | the test draws an error class of a product, which wins |
| 8 | done | `README.md`: a proof of a Brand page before a print run | words |
| 9 | done | the browser test reads every rule of `README.md`, and the line of the layers, from the file | below, "The proof of the tests" |
| 10 | done | `README.md`: where a selection cannot be seen; an open point for the component | words |

Files: `internal/css/sheet.css.tmpl`, `internal/css/css_test.go`, `tokens/generated/armorer.css`, `tokens/browser_test.go`, `tokens/sheet_test.go`, `tokens/testdata/browser/`, `README.md`, `CHANGELOG.md`; the docs of their paths, ADR 0037 and ADR 0040 (their "Confirmation", and a risk), `.ai-docs/topics/design.md`, `.ai-docs/sources.md`; one line of `.claude/skills/revisiona/checklist.md`, by the answer below. No new decision, so no new ADR.

Where it differs from the crit:

- **A disabled control takes `opacity: 1`.** Chromium draws a disabled `<select>` at 0.7 (`html.css`). With the rules of the crit its words had the right computed colour, and were paler on the screen. The render showed it; no test did, so the test now reads `opacity`.
- **A pressed `.button` takes the two pressed roles.** The ground of the rule hides the answer of the browser: pressed, the native button changes, and the one of the crit did not change by a pixel. The roles were there, `color.surface.pressed` and `color.border.control.pressed`.
- **The rule for forced colours says `screen`.** The crit gave `@media (forced-colors: active)`. Chromium drops the forced colours as it prints, and the media query still says that they are active: a bar of Brand then printed black on Void Black, and its disabled words almost disappeared. `paper-forced-colours.png`, middle.
- **A border or a ground on a progress bar turns it green on grey.** The crit said that its edge takes no colour. `README.md` says what happens.
- **The ground of `@page` works when `<html>` itself is Brand,** not `<body>`. The date and the address that a browser prints there are black, so they cannot be seen on it. `README.md` says both.
- **A real print also says that the system prefers light.** The crit read `prefers-color-scheme` as dark there: that was a preference emulated by its tool. The conclusion of finding 5 does not change.

The proof of the tests:

- Before the change, each new check failed for the reason it names: the controls, the forced colours, a light system where dark is imposed, a disabled `<select>`, a pressed button, the rules of forced colours on paper.
- Then 69 faults, each alone in a scratch copy: in the template, in `README.md`, in the page and in the Go test. 61 were caught. The other eight:
  - two show only in pixels: `::selection` without `:root`, and the rule of `@page`. The renders hold them;
  - two are what Chromium does by itself: the `opacity` of a placeholder, and the grey of a disabled button in forced colours. They stay for other browsers, not tried;
  - one names a role of the same colour, the placeholder for the disabled text: the test compares colours;
  - an imposed dark on a dark system changes no computed value;
  - the line that takes away the last rule of the page only keeps the messages of a failure true;
  - the last takes a check out of the test itself.
- `only dark light` on `:root` is held by `tokens/sheet_test.go` alone: a browser always has a preference.

## Renders

`node source/render.mjs BROWSER OUT_DIR` makes them, six times with the same bytes. `source/before.css` and `source/before-rules.css` are the sheet and the rules at `9364f9b`; the new ones are read from the files, word for word. In each pair the left is before, the right after.

| Image | What it shows |
| --- | --- |
| `controls-light-page-scale-1.png`, `-2` | every link and control on a light page, in a dark section and in a Brand one |
| `controls-dark-page-scale-1.png`, `-2` | the same on a dark page, with a light section |
| `controls-pressed.png` | the first button held down by the mouse, in light and in dark |
| `controls-focused-field.png`, `controls-focused-button.png` | reached with Tab, in light and in dark: the ring of the browser is whole, before and after |
| `controls-forced-colours.png` | a dark palette, then a light one: the bar and the node are back, a disabled control is dashed |
| `controls-imposed-dark.png` | no theme chosen where the browser imposes dark: on a light system, then on a dark one |
| `paper-controls.png` | a dark page with a Brand section, printed without grounds, then with them |
| `paper-forced-colours.png` | printed in forced colours: before; after without `screen`; after |

- Looked at, all eleven. No colour of a role moves on the screen where nothing is imposed.
- The script also makes two images whose pixels the crit already shipped: `no-attribute-imposed-dark.png` and `paper-brand-two-sheets.png`, in `.ai-docs/reports/crits/2026-12-24-style-sheet/`. They are not copied.
- Not better: an unchecked box, a radio button and the empty part of a range or a progress bar keep the faint edge of the browser, until the components.
- The face is the one of the machine: the type of Armorer has no token yet.

## Mutation trial

A subagent, on its own copy: six faults, then every sentence of `README.md` in the browser. Each survivor was run again here.

| # | Fault | First result | Now |
| --- | --- | --- | --- |
| M1 | the comma left out of `@layer armorer, app;` | survived: the rule of the product came after the link, where it wins anyway | caught: the rule comes before the link |
| M2 | another role in the ground of `@page` | survived | no test: only pixels show it |
| M3 | `a:link` in place of `a` | survived | no test: a browser hides the colour of a visited link. The render shows it, violet (tried) |
| M4 | an edge on one side alone | survived | caught: the four sides are read |
| M5 | the rules of `README.md` left on the page before the print | survived | the line is gone: the rules are read on paper too, on purpose |
| M6 | the rule for paper after the contexts | caught | caught |

What it found in the sentences: A, forced colours on paper; B, the progress bar; C, the disabled `<select>`, found here at the same time; D, the margins; E, the pressed button. All five were made again here, and mended. Two minor ones were not: see the verdicts.

It also saw that `economy` in place of `exact`, in `README.md`, fails nothing: those are words, for the review.

It started the browser about 600 times, on one core too, with no failure. Here, 15 runs of the final test, with no failure.

## Surface

- **Gone:** `--allow-file-access-from-files`, in the browser of the tests.
- **New there:** `--enable-logging=stderr`, by which the page gives its report, and a PDF of one page in the temporary folder of the test, deleted with it. Need: a page can say what it sees during a print in no other way. Threat: none found; the page is ours, and no name resolves.
- Nothing else: no dependency, port, secret or permission.

## Rollout

- It takes effect at the merge, in the checks. Nothing is deployed, and no product reads the sheet.
- After the merge: `gh run list --workflow ci.yml --branch main --limit 1` reads "success".
- Signal to go back: the gate of CI red on `main` for these files.

## Checks

- The fast checks, on the final work: exit 0. Two runs before failed on the form of `tokens/browser_test.go`, and were mended.
- The unit tests, `task test:unit`: exit 0, six packages. The browser test takes under a second, from about 0.3.
- The title `fix(armorer): keep the theme of the system and draw the controls in the roles`: accepted by `task lint:title`.
- Only CI shows: the browser on the runner, with the libraries of its image, and its log with more noise; and the root `task test:unit`, with every module in it.

## Verified

- The Figma file, read again on 2026-12-24: no colour and no use differs, and the card of Void Black asks for the proof of finding 8.
- `only`, in CSS Color Adjust 1; `forced-colors`, in Media Queries 5; the page context, in CSS Paged Media 3; `GrayText`, `CanvasText` and `Highlight`, in CSS Color 4.
- In `chromium/src` at the tag 159.0.8154.112: the order of the print and of the dump of the page, the names of the settings, the style of a disabled `<select>`, and `Document::InForcedColorsMode`, which is false during a print.

Not verified:

- Any browser but the pinned one, a phone that imposes dark, a real printer, and a proof of a Brand page.
- A forced palette with light text, on paper.
- The open list of a `<select>`.
- The branch does not hold the last commits of the default branch, where ADRs 0033 and 0034 are of other works: `/consegna` merges them, and gives the five of this work the next free numbers.

## Way back

- Revert the commit. Nothing reads the sheet.

## Independent critique

- Level: full, because it makes the fixes of a crit at the full level.
- Critic: none in this run. `/revisiona` follows, with its two critics.
- Trials: one mutation trial, 6 faults and every new sentence. Of its five holes, 3 accepted and mended, 2 rejected; of its 7 remarks, 5 accepted and mended, 2 rejected. Cost: 160,398 tokens, 10 minutes.
- The brief and the reply, word for word: `.ai-docs/reports/reviews/2026-12-24-implementation-style-sheet/critique.md`.

### Verdicts

The reply gives no gravity; the one here is the author's.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 | Accepted, important, fixed | run again: caught | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": a fixture never gives the value that the fault would give. The next rung, a test, is here |
| M4 | Accepted, minor, fixed | the same | `work:` |
| M5 | Accepted, minor, fixed | the line is gone; a page that gives the values of the screen for those of paper is caught | `work:` |
| M2 | Rejected, minor | no page can read `@page`, and the PDF is compressed. The render draws the rule of the file | — |
| M3 | Rejected, minor | the render of a copy with `a:link`: the visited link is violet | — |
| A | Accepted, important, fixed | printed here: `paper-forced-colours.png`, middle | `bar:` the line asked below. No case of `.ai-docs/evals/` goes with it: the renders of "Commands" read "none" |
| E | Accepted, important, fixed | pressed here: 13% of the pixels of a strip of four buttons change with the native one, none with the rule of the crit | `bar:` the same line |
| C | Accepted, minor, fixed | measured here, before the reply | `work:` |
| B, D | Accepted, minor, fixed | drawn and printed here | `work:` |
| F | Rejected, minor: in light too the text of a disabled button is faint, Lc 31.6 | the floor of a disabled label is 30, by its role | — |
| G | Rejected, minor: the edge of the node makes it 4 px wider in forced colours | a node drawn by its roles has its ring at rest already, `color.mark.ring` | — |

### To decide

- **The line of the bar that would have caught A and E.** The crit gave both rules, and looked at forced colours on the screen alone and at buttons at rest. Proposed for `.claude/skills/revisiona/checklist.md`, "What is seen", in place of the line on a change of theme: "A change of a theme or of `color-scheme`, or a rule for what the browser draws by itself, is rendered on every link and control, at rest, pressed, focused and disabled, on the page and in a section of the other theme, on paper without the grounds and with them, under a dark theme the browser imposes, and under forced colours, on the screen and on paper." Answer of the user: add it. Written in this run, and the renders above follow it.

### Rebuttal

- None: nothing of gravity blocking or important was rejected.

## Sources

All read on 2026-12-24.

- The crit, ADRs 0018, 0025, 0038, 0039, 0040, 0036 and 0037, at `9364f9b`; the Figma file *Personal Brand → Main*, its Brand Foundations and its colour cards.
- CSS Color Adjust 1, of 2025-12-16; Media Queries 5, Working Draft of 2026-02-19; CSS Paged Media 3, Working Draft of 2023-09-14; CSS Color 4, Candidate Recommendation Draft of 2026-12-17.
- Chromium at the tag 159.0.8154.112: `headless_command.js`, `headless_content_main_delegate.cc`, `content_switches.cc`, `settings.json5`, `html.css`, `document.cc`.
- Go 1.27.5, Node 26.15.0, ImageMagick, Poppler, golangci-lint, Biome 2.6.11 and the other pinned tools of the repository, run in the worktree and in scratch copies.
