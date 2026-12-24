<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the style sheet, 2026-12-24

- Skill: /revisiona
- Commit: `f2fa873` in the worktree `.claude/worktrees/token-outputs`, against `ef248d1`, where the branch left the default one; the default branch read at `9813993`.
- Reviews: the changes of the work, all of them: the style sheet of the colour roles, its generator, its tests, the rules `README.md` gives a product, and their docs. The reports of the work were read as claims, never reviewed again.

## Verdict

- **Ready with fixes.** No finding is blocking. Eight are important: six in the rules of `README.md` and their tests, one in the renders, one in the numbers of the ADRs.
- The style sheet, its generator and the pinned browser hold: no finding asks to change them. What is weak is the CSS that `README.md` gives a product to copy, where two rules or two states meet.
- Level: full, because the work adds a published interface, the CSS properties, and a theme. It is the first review of this code. The design had its own: `.ai-docs/reports/reviews/2026-12-23-design-css-and-json-outputs.md`.

## Findings

"Tried" means in a scratch copy of `f2fa873`, in Chrome headless shell 159.0.8154.112. Lc is the contrast of APCA: 0 is unreadable. The images are in `.ai-docs/reports/reviews/2026-12-24-style-sheet/`, today on the left and with the fixes on the right; `source/evidence.mjs` there makes them again, from the reviewed commit.

The fixes of findings 1 to 5 were tried together. In `./tokens` one test then fails, on 24 lines, all on the `accent-color` of paper: the value that finding 3 changes. With that value put back, it passes.

1. **A link inside highlighted words disappears, with its underline** (`README.md:82`).
   - The rule gives a link `--color-text-primary`, and that ink is also the ground of `--color-surface-highlight`. In light, dark and Brand the reader sees a hole in the sentence (`states.png`). On a native `<mark>` in dark, the link is pale on yellow.
   - Fix: `a { color: inherit; }`. In plain text the link stays ink, and elsewhere it takes the colour of the words around it. A rule more for each ground would be forgotten at the next one, and a warning leaves the fault to the product.
   - Check: a link inside highlighted words in `tokens/testdata/browser/page.html`, whose colour is the inverse ink.
   - To decide. Question: change the rule the user chose on 2026-12-23? Recommendation: yes. Answer of the user: yes, the inherited colour. ADR 0036 says it.
   - Important. Reproduced. Found by the author of the review and critic A.

2. **A filled button loses its label while it is pressed** (`README.md:103`).
   - `README.md` speaks of "a filled button" and gives no rule for one. A product that fills a `.button` with `--color-action-primary` gets the ground of the empty button when it is pressed, and keeps the inverse ink: Lc 11 in light, 0 in dark and in Brand (`states.png`, last button). The roles made for it, `--color-action-primary-hover` and `-pressed`, are never named.
   - Fix: a class `.filled`, with its rest, hover and press from the three roles. It stands after `.button:active` and before the disabled rule, and each selector has one class: with `.button.filled:active` a disabled button would fill.
   - Check: a filled button at rest, hovered, pressed, and disabled and pressed, in the page of the browser test.
   - To decide. Question: the rules in `README.md`, or a sentence that `.button` is for empty buttons? Recommendation: the rules, since a test holds them. Answer of the user: the rules.
   - Important. Reproduced. Found by critic A.

3. **In forced colours, on paper, native controls lose their state** (`README.md:93`).
   - While it prints, Chromium takes the colours of the author again, but the track and the box stay in the palette of the system. The `accent-color` of the rule then meets a colour like itself: near-black on black on a page with a dark palette, white on white in a Brand section with a light one. Checked and unchecked, 60% and 100%, cannot be told apart (`paper-forced-colours.png`). Without the rule the state is readable.
   - It broke in this work, and its own image shows it: `paper-forced-colours.png` of the last implementation, third panel, Brand. The report does not say it.
   - Fix: `@media print and (forced-colors: active)`, with `accent-color: auto` for `input` and `progress`. Every state is then readable, in both palettes and in each section.
   - Check: `TestBrowserKeepsTheRulesOfTheReadmeInForcedColors` expects `auto` on paper. It fails today, and passes with the rule.
   - Important. Reproduced; the dark palette is emulated by the browser, not a real desktop. Found by critic B.

4. **In forced colours, on the screen, highlighted words look like the rest** (`README.md:135`).
   - The browser takes away the ground of the highlight. The words of `color.surface.highlight` say that this ground "is its only cue", so a reader no longer sees which words were found or marked (`states-forced-colours.png`). `README.md` gives the forced form of a bar, a node and a disabled control, and not this one.
   - Fix: in the same block, a `.highlight` with the colours of the system, `Highlight` and `HighlightText`. With finding 1, a link inside it is readable too.
   - Check: the browser test, beside the bar and the node.
   - Important. Reproduced. Found by the author of the review.

5. **A disabled button still answers a press** (`README.md:103` and `README.md:108`).
   - Chromium matches `:active` on a disabled button, and the disabled rule sets the style of the edge, not its colour. Under a real press of the mouse the dashed edge goes from the grey of a control to full ink, as if the button worked.
   - Fix: `border: 1px dashed var(--color-border-control)` in the disabled rule, in place of `border-style`. `.button:enabled:active` also works, but a link drawn as a button is never `:enabled` and would lose its press.
   - Check: a disabled button with the class `.pressed` in the page of the test.
   - Important. Reproduced. Found by critic B.

6. **No test holds the ring of focus or the underline of a link** (`tokens/browser_test.go:368`).
   - `outline: none` on `.button, .field`, the same on every `:focus-visible`, and `text-decoration: none` on `a`: with each one in `README.md`, every test passes. The first two take away the only sign of the keyboard, and the third breaks ADR 0036. Principle 21 asks for "keyboard and focus in a test".
   - Fix: the page focuses each control and reads `outline-style` and `outline-width`, and reads the `text-decoration-line` of `a`.
   - Check: the three changes above, each alone, fail.
   - Important. Reproduced. Found by critic B.

7. **The renders of the last implementation do not cover what their report says** (`.ai-docs/reports/reviews/2026-12-24-implementation-style-sheet.md`).
   - It says that they follow the line of the checklist on every link and control. Pressed is one enabled button; focus is one field and one button; and pressed, focus, the imposed dark and forced colours on the screen all use a page with no section of the other theme. Findings 1, 2 and 5 would have shown there.
   - Critic B drew focus on every control in four sections: the ring of the browser is visible in each. The gap is in the proof.
   - Fix: the run that makes these fixes draws every control in each state, with those that can meet, on the page and in a section of the other theme.
   - Important. Verified. Found by critic B.

8. **Three numbers of ADR are taken on the default branch, and part of the clash merges with no conflict.**
   - `origin/main` has its own 0033, 0034 and 0035: the open fonts, the contrast formula, the names of tests. In a trial merge both files of each number stay. `.ai-docs/code/scripts.md` merges cleanly, then cites 0035 for the names of tests and 0034 for this browser. 17 files of the work cite one of the three.
   - Seven docs conflict: `AGENTS.md`, `CLAUDE.md`, and in `.ai-docs/` `overview.md`, `sources.md`, `topics/design.md`, `code/tokens.md` and `decisions/README.md`. Two lines on the official schemas also go stale there, in `topics/design.md` and `code/tokens.md`: the default branch has them now.
   - Fix, in `/consegna`, whose skill already asks it: the three of this work move to the next free numbers, 0038 to 0040. Then search each citation of 0033 to 0035 in the merged tree, not only at the conflicts.
   - Check: one file for each number, and each citation read against its ADR.
   - Important. Reproduced. Found by the author of the review and critic A.

9. **"A role that you set on `:root` does not reach a Brand section" is false for one role** (`README.md:62`).
   - Brand writes 29 of the 30 roles. `--color-mark-node` has one value everywhere, so it is not among them, and a product that changes it on `:root` changes the node of Brand too.
   - Fix: the sentence names the exception. Writing it again in Brand would repeat a value for a case that no product has.
   - Minor. Reproduced. Found by critic A.

10. **A product copies about 60 lines of CSS, and nothing says when they change** (`CHANGELOG.md:9`).
    - The changelog covers "a name, a value or a meaning of the tokens". The fixes above change none of them.
    - Fix: its first line also names the rules that `README.md` gives, and its entry on the style sheet says that they exist.
    - Minor. Inferred: no product has copied them yet. Found by critic A.

11. **`README.md` does not say that the ring of focus stays the one of the browser** (`README.md:74`).
    - It says that its rules give controls the roles, and `--color-focus-ring` is in none. The words of that role describe another ring, with a gap of 2 px. The ring of the browser is clearly visible, so nothing is lost.
    - Fix: one line that says so, until the components.
    - Minor. Verified. Found by critic B.

12. **The browser of the test reaches the desktop session of the developer** (`tokens/browser_test.go:288`).
    - It calls the D-Bus of the session and opens the file of `dconf` in the user's `XDG_RUNTIME_DIR` to write. No effect on a result was seen.
    - Fix: two variables more in `command.Env`, over the environment of the test: `DBUS_SESSION_BUS_ADDRESS=disabled:` and an `XDG_RUNTIME_DIR` in its folder. One call to the bus of the system is left. Not an empty environment: with a new `HOME` the test takes about twice the time, 2.5 to 3.3 s against 1.3 to 1.8.
    - Minor. Reproduced. Found by critic B.

Proposals, with the answers of the user on 2026-12-24:

| Proposal | Why | Answer |
| --- | --- | --- |
| In `.claude/skills/revisiona/checklist.md`, "What is seen", in the line on every link and control: "in the states that can meet, as pressed on a disabled one, and on each ground a role puts under them, as highlighted words and a filled button" | it would have caught findings 1, 2 and 5 | added |
| The first case of `/revisiona eval`, with findings 1 to 6 as its seeded faults | that line was missed in the second crit and again here, so words are not enough | yes, after the fixes: an open point of `.ai-docs/skills.md` |

## Doors

None is one-way. No version is released and no product reads the sheet, so a name, an attribute or a layer can still change with a line in the changelog. They become a published interface at 1.0.0 (ADRs 0011 and 0012).

Blast radius: this repository. The browser enters the unit tests, so a fault in it stops the job Test of every pull request; `mise.toml` goes back with a revert.

## Since the last review

`.ai-docs/reports/reviews/2026-12-23-design-css-and-json-outputs.md` gave 14 findings on the design.

| Finding | Now |
| --- | --- |
| 1 and 2, the protected form and the 29 roles of Brand | in the sheet, and the browser test holds both |
| 3, native fields | in `README.md`, with the open point of `.ai-docs/topics/design.md` |
| 4 and 12, the update of the browser | in `../.github/renovate.json` and its doc; the first pull request of Renovate will show it |
| 5, the cost in CI | the numbers are in `.ai-docs/code/scripts.md`; the time with the browser waits for the first run of CI |
| 6, the renders | made by both implementations; finding 7 says what they still miss |
| 7, 9, 10 and 11 | in the header of the sheet, in `tokens/browser_test.go` and in `../CONTRIBUTING.md` |
| 8, the faults of the schema | belongs to the JSON, the next increment |
| 13 and 14 | followed |

## Checks

- The fast checks: exit 0, in 63 s. The unit tests: exit 0, six packages, in 1 s.
- The trial merge with `origin/main`: no conflict in the code, every Go test passes, and the lint of the repository gives 0 issues.
- 14 faults in the Go code, each alone: 9 caught. The other 5 need a name that no token file has (an empty part, a digit first, a `$root` in the middle, a group whose name only starts as `primitive`) or a third modifier, which the writer refuses. No finding (inferred).
- Browsers: `only` is in Safari 13, Firefox 96 and Chrome 98, `light-dark()` in Safari 17.5, Firefox 120 and Chrome 123.
- Left to CI: the browser on the CI image, and the whole `verify`, which `/consegna` runs.

## Independent critique

- Level: full, because the work adds a published interface and a theme.
- Critic: `.claude/agents/critic.md`, twice: A with the first half of the checklist, B with the second.
- Count A: 5 findings: 5 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 214,766 tokens, 3.7 minutes.
- Count B: 6 findings: 6 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 174,753 tokens, 4.2 minutes.
- Author: findings 1, 4 and 8, written down before either reply arrived, 1 and 4 as minor. Finding 1 takes the gravity of the critic; 4 was raised beside finding 3, which is the same loss in a rarer case. The author of the review also wrote the code, in the same session.
- The briefs and the replies, word for word: `.ai-docs/reports/reviews/2026-12-24-style-sheet/critique.md`.
- Critic A ran one `git merge-tree` in the worktree, against its brief. It left unreachable objects in the store of git, and changed no file, index or branch.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 (1) | Accepted; the form asked to the user | computed values: the ground and the link are both `oklch(0.2 0.0121 278.34)` in light, `oklch(0.95 0.0055 312.81)` in dark and Brand; `states.png` | bar: `.claude/skills/revisiona/checklist.md`, "on each ground a role puts under them", added; the case comes with the first evaluation |
| A2 (2) | Accepted; the form asked to the user | ground and label, pressed: lightness 0.93 and 0.99 in light, 0.16 and 0.19 in dark and Brand; `states.png`, under a forced `:active`; Lc 10.9 in light and 0 in the others by APCA, and with the fix 75 or more | bar: the same line, "in the states that can meet", added |
| A3 (8) | Accepted | the trial merge run again: two files for each of 0033, 0034 and 0035, and the merged `scripts.md` cites both meanings | held: `.claude/skills/consegna/SKILL.md`, "An ADR whose number the default branch already holds" |
| A4 (9) | Accepted | `--color-mark-node: rgb(1, 2, 3)` on `:root` gives that colour in Brand | — |
| A5 (10) | Accepted | `CHANGELOG.md:9` | — |
| B1 (3) | Accepted | printed again in both palettes, with and without the fix: `paper-forced-colours.png` | held: `.claude/skills/revisiona/checklist.md`, "under forced colours, on the screen and on paper"; the second time for this class, so the next rung was proposed: a case of the evaluations |
| B2 (5) | Accepted | a real press: `:active` is true, and the edge goes from `oklch(0.6 0.0141 296.73)` to `oklch(0.2 0.0121 278.34)`; with the fix it stays | bar: the same line, "as pressed on a disabled one", added |
| B3 (6) | Accepted | the three changes run again, each passes; a fourth, the dashed edge taken away, is caught | held: `.ai-docs/principles.md`, 21, "keyboard and focus in a test" |
| B4 (7) | Accepted | `source/render.mjs` of that report: `free` holds one section, `controls-pressed` presses the first button | held: `.claude/skills/revisiona/checklist.md`, the same line and the same rung as B1 |
| B5 (11) | Accepted | no "focus" in `README.md:74-130`; the words of `color.focus.ring` | — |
| B6 (12) | Accepted, with another fix | the trace run again: the session bus and `dconf` go with two variables, and an empty environment doubles the time | — |

### Rebuttal

None: no finding was rejected.

## Sources

| Source | Version | Read on |
| --- | --- | --- |
| The code, the tests and the docs of the work | `f2fa873` | 2026-12-24 |
| `origin/main` | `9813993` | 2026-12-24 |
| Chrome headless shell, run | 159.0.8154.112 | 2026-12-24 |
| `mdn/browser-compat-data`: `color-scheme`, `light-dark()`, `print-color-adjust` | `6318d05a109c` | 2026-12-24 |
| `web-platform-tests/wpt`, `css/css-color-adjust/parsing/color-scheme-valid.html` | `e87ab3510886`, the last change of the file | 2026-12-24 |

Not verified:

- Forced colours on a real desktop, and on paper from one.
- Firefox and Safari: every trial ran in Chromium.
- The browser on the CI image, and the first pull request of Renovate for it.
- The Figma file was not opened in this run: the review changes no colour, and it was read earlier in the work.
