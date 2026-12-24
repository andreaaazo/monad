<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the rules of the README, 2026-12-24

- Skill: /implementa
- Commit: written on `889cb19`, in the worktree `.claude/worktrees/token-outputs`.
- Answers: `.ai-docs/reports/reviews/2026-12-24-style-sheet.md`, "ready with fixes", findings 1 to 7 and 9 to 12.

## Agreed

- Eleven of the twelve findings of the review, in one run: the CSS that `README.md` gives a product, its test, its images and its changelog. The style sheet, its generator and the tokens do not change.
- Not here: finding 8, the numbers of the ADRs, which belongs to `/consegna`; the JSON, pull request 2 of the design.
- Level: full. A run that fixes the findings of a review has at least its level (`.ai-docs/critique.md`).

## Points

Every point is a two-way door: no version is released, and no product has copied the rules.

| # | State | What changed | Proof |
| --- | --- | --- | --- |
| 1 | done | `README.md`: `a { color: inherit; }` | the browser test reads a link in plain text and one in highlighted words; it fails with the old colour |
| 2 | done, one part added | `README.md`: `.filled` at rest, hovered and pressed, after `.button:active` and before the disabled rule; and its ring of focus | the test reads its fills, its ink, its edge and its ring. Its label, pressed: Lc 95 in light and 78 in dark and Brand, from 11 and 0 |
| 3 | done | `README.md`: `accent-color: auto` on paper in forced colours | the test expects `auto` there. `paper-forced-colours-light.png`, `-dark.png` |
| 4 | done | `README.md`: a highlight takes `Highlight` and `HighlightText` | the test reads both, and a link inside. `forced-colours-light.png`, `-dark.png` |
| 5 | done | `README.md`: the disabled rule sets the whole edge | the test reads a button pressed while disabled, filled too |
| 6 | done | `tokens/browser_test.go` and its page: the ring of focus and the underline | each of the three changes that the review names now fails |
| 7 | done | eleven images: ten rows of links and controls in seven states | below, "Renders" |
| 9 | done | `README.md`: `--color-mark-node` is the same everywhere | a new test in `tokens/sheet_test.go` compares the sentence with the block of Brand |
| 10 | done | `CHANGELOG.md`: its first line and an entry name the rules of `README.md`; `README.md` sends there | words |
| 11 | done, one part changed | `README.md`: the ring stays the one of the browser, but on `.filled` | the browser test |
| 12 | done, one part changed | `tokens/browser_test.go`: two variables keep the browser out of the desktop session | a trace; no test holds it |

Files: `README.md`, `CHANGELOG.md`, `tokens/browser_test.go`, `tokens/sheet_test.go`, `tokens/testdata/browser/`; the docs of their paths, `.ai-docs/topics/design.md`, `.ai-docs/skills.md`, the "Confirmation" of ADR 0036. No new decision, so no new ADR.

Where it differs from the review:

- **`.filled` has a ring of its own.** The review asked for one line saying that the ring stays the one of the browser. On a filled button that line is false: the ring has the colour of the fill, with no gap. On dark, 7 pixels changed by 3:1 or more when the button took the focus. Now 308 do, as the words of `color.focus.ring` ask: 2 px of ink, with a gap of 2 px. The other form, the ring of the browser moved by 4 px, looks the same here but depends on how each browser draws it.
- **The D-Bus address is one where nothing listens,** not `disabled:`. No source read gives that word a meaning; an address with no server is in the specification.
- **The edge of an error no longer shows on a disabled field.** The whole edge of finding 5 wins over a class of the product. A disabled field takes no input, so it has no error to mend.

The proof of the tests:

- Before the change, each new check failed for the reason it names, but two. The underline and the ring of the other controls were already right, and a fault in each proves their check.
- Then 70 faults, each alone in a scratch copy, those of the trial included: 64 are caught. The other six:
  - two change nothing: `outline: none` on `.filled`, over which the rule of focus wins, and the rule of finding 3 on the screen too, where the browser already uses `auto`;
  - `:focus` in place of `:focus-visible` on `.filled` draws the ring after a click too. No test makes a click;
  - without the wait for the focus, the page fails only when the focus comes late;
  - the two variables of finding 12 show only in a trace.

## Renders

`node source/render.mjs BROWSER OUT_DIR` makes them, from the `README.md` of the working tree on the right and that of `889cb19` on the left, with the fill that a product would write for `.filled`. Two runs gave the same bytes.

| Image | What it shows |
| --- | --- |
| `light-page-scale-1.png`, `-2` | a light page, with a dark section and a Brand one |
| `dark-page-scale-1.png`, `-2` | a dark page, with a light section and a Brand one |
| `imposed-dark.png` | the light page where the browser imposes a dark theme |
| `forced-colours-light.png`, `-dark` | forced colours on the screen, in two palettes |
| `paper-without-grounds.png`, `paper-with-grounds.png` | the page printed, as a browser does by itself, then with every ground |
| `paper-forced-colours-light.png`, `-dark` | the same print in forced colours |

- Each row is a link or a control; each column is a state: rest, hover, press, focus, focus with press, disabled, disabled with press. The states are forced through the DevTools protocol; the trial also used a real mouse and Tab, with the same result.
- Looked at, all eleven. The first round already showed the ring that cannot be seen on `.filled`, and it was read as right: the trial found it.
- Measured, the ring on a link inside a highlight, whose colour is the one of its ground: 186 pixels change by 3:1 or more, against 224 for a link in plain text. It can be seen.
- Not better: an unchecked box, a radio button and the empty part of a range or a progress bar keep the faint edge of the browser, until the components.
- The face is the one of the machine: the type of Armorer has no token yet.

## Mutation trial

A subagent, on its own copy: 19 faults, then every new sentence of `README.md` in the browser. Each survivor was run again here.

| # | Fault | First result | Now |
| --- | --- | --- | --- |
| B, B2 | no ring in forced colours, or on the screen alone | survived: the rings were read at the print, where they are those of paper | caught: they are read on the screen |
| Q | no ring in Brand | survived: one section was read | caught: all 12 are |
| C | the ring of the browser read with our rules on | survived: a thing was compared with itself | caught: that ring must be `auto` |
| K | the ring of a link, moved inside | survived | caught: the offset is read |
| E, E2 | no underline on a hovered link; a transparent one | survived | caught |
| J | no edge on `.filled` | survived | caught |
| D | another ink on a hovered `.filled` | caught by the pressed one alone | caught by its own check |
| A | the rule for paper on the screen too | survived | the same: it changes nothing |
| N | the two variables taken away | survived | the same: only a trace shows it |
| L | the comparison of the rings emptied in the test | survived | the same: a check taken out of a test |
| T | `forced-color-adjust: none` on the highlight | survived | the same: its two colours are already those of the system |
| F, G, H, I, M, P | the highlight without its ink, the style of the edge alone, another role in the sentence on Brand, `:focus` for `:active`, no `screen`, no `input` | caught | caught |

- It ran the test 40 times with the machine loaded, with no failure. The final test ran 48 times here, 240 starts of the browser, with no failure.

## Surface

- **Gone:** the calls of the test browser to the D-Bus of the desktop session, and the file of `dconf` it opened there to write.
- **New:** none. No dependency, port, secret or permission.

## Rollout

- It takes effect at the merge, in the checks. Nothing is deployed, and no product reads the rules.
- After the merge: `gh run list --workflow ci.yml --branch main --limit 1` reads "success".
- Signal to go back: the gate of CI red on `main` for these files.

## Checks

- The fast checks, on the final work: exit 0.
- The unit tests, `task test:unit`: exit 0, six packages, `./tokens` in 0.9 s.
- The title `fix(armorer): keep links, filled buttons and forced colours readable`: accepted by `task lint:title`.
- Only CI shows: the browser on the runner, with the libraries of its image and no desktop session; and the root `task test:unit`, with every module in it.

## Verified

- In CSS Color Adjust 1, `accent-color` computes to `auto` in forced colours; in CSS Color 4, `Highlight` and `HighlightText` are a pair of ground and ink.
- In `html.css` of Chromium at the tag 159.0.8154.112: the ring of `:focus-visible` is `auto 1px`, and a link has an underline.
- In the D-Bus specification: the form `unix:path=`, and that an address left out may start a server.
- Lc, by the APCA formula on the values of the sheet: `.filled` at rest 105 in light and 95 in dark and Brand, hovered 101 and 86, pressed 95 and 78.
- The page has the focus late: 35 starts of 96 under load had none while the script ran, and 39 of 120 in the trial.

Not verified:

- Any browser but the pinned one, a real desktop in high contrast, a phone that imposes dark, a real printer.
- One call to the bus of the system and a read of the user's `dconf` are left in the test.
- The branch does not hold the last commits of the default branch: finding 8 stays for `/consegna`.

## Way back

- Revert the commit. Nothing reads the rules.

## Independent critique

- Level: full, because it fixes the findings of a review at the full level.
- Critic: none in this run. The review that it answers had two, and its fixes take no second one (`.claude/skills/revisiona/checklist.md`, "Scale of gravity").
- Trials: one mutation trial, 19 faults and every new sentence. Of its 13 holes, 9 accepted and mended, 4 rejected; of its 4 remarks on `README.md`, 1 accepted and mended, 1 accepted and left open by the user, 2 rejected. Cost: 174,265 tokens, 9 minutes.
- The brief and the reply, word for word: `.ai-docs/reports/reviews/2026-12-24-implementation-readme-rules/critique.md`.

### Verdicts

The reply gives no gravity; the one here is the author's.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 3.1, the ring on `.filled` | Accepted, blocking, fixed: principle 21 | drawn here with four forms of ring; 7 pixels before, 308 now | `held:` `.claude/skills/revisiona/checklist.md`, "What is seen": the line on every link and control. Missed for the third time, so the next rung is asked below |
| B, B2, Q, C, K | Accepted, important, fixed | run again: caught | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": a test runs on each value of the settings that gate what it checks. The next rung, a test, is here |
| E, E2, J, D | Accepted, minor, fixed | the same | `work:` |
| A, T | Rejected, minor | the computed values are the same with and without them | — |
| L | Rejected, minor | it takes a check out of the test itself | — |
| N | Rejected, minor | the effect is outside the page; the trace of this run shows it | — |
| 3.3, `.filled` as `.button` in forced colours | Accepted, minor, left open | `forced-colours-dark.png`: only the label tells them apart | `work:` |
| 3.2, a link has its own colour in forced colours | Rejected, minor | the browser replaces every colour there, as the section says, and the link is readable | — |
| 3.4, the underline goes with the pale words on paper | Rejected, minor | `README.md` already asks for `print-color-adjust: exact` on them, and with it both are right | — |

### To decide

- **A form for `.filled` in forced colours, now or with the component?** Recommendation: with the component, since its label says the action, and it is a choice of form. Answer of the user: the component. An open point of `.ai-docs/topics/design.md`.
- **The ring on `.filled` as a seventh fault of the first case of `/revisiona eval`?** Recommendation: yes. The line of the checklist was there, the image showed the fault, and it still passed. Answer of the user: add it. Written in the open point of `.ai-docs/skills.md`.

### Rebuttal

- None: nothing of gravity blocking or important was rejected.

## Sources

All read on 2026-12-24.

- The review and its evidence, ADRs 0018, 0038, 0039 and 0036, at `889cb19`; the words of the roles in `tokens/theme/`.
- CSS Color Adjust 1 and CSS Color 4, in `w3c/csswg-drafts` at `c097e4962215`.
- Chromium at the tag 159.0.8154.112 (`320e043c2711`): `html.css`.
- The D-Bus specification, `dbus-specification.xml` of the branch `main`.
- Go 1.27.5, Node 26.15.0, ImageMagick, Poppler, golangci-lint, Biome and the other pinned tools of the repository, run in the worktree and in scratch copies.
