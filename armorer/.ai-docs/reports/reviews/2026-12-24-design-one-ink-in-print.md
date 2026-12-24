<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the design of one ink in print, 2026-12-24

- Skill: `/revisiona`
- Commit: bc3c18c. The code was read at `origin/main` `3d1dd03`, merged in a scratch copy with `token-outputs` at `a5125ea`, then with the patch of the design
- Reviews: `.ai-docs/reports/designs/2026-12-24-one-ink-in-print.md`, with ADR 0053

## Verdict

- **Ready with fixes.** Nothing is blocking. Six findings are important; the user answered the two that were a choice.
- The mechanism is sound: the rule is right, small, and guarded by tests. What is weak is what surrounds it: the PDF of a slide, the work that comes next, and what `README.md` tells whoever uses the sheet.
- Level: full, as the design: a published name is added and a pair of colours changes. This is the first review of the work.

## Findings

Gravity by the "Scale of gravity" of the checklist. *The patch*: the code of the design, applied to the code as it is now. *A modifier*: a choice that the token document offers, as `theme`. *A view*: one value for each modifier.

Where each one is fixed:

| Where | Findings |
| --- | --- |
| The increment, by `/implementa` | 4 to 10, 13 |
| Done in this run: ADRs 0053 and 0054, `.ai-docs/topics/icons.md`, the folder of this report | 1, 2, 3, 11, 12, 15, 16 |
| Nothing to do | 14 |

![A page printed with no grounds: today, with the rule, then both in grey](2026-12-24-design-one-ink-in-print/printed-with-no-grounds.png)

Made by `source/print.py` with the pinned browser, at 96 dots an inch. From the left: today, with the rule, today in grey, with the rule in grey. The rule does its work: in grey the states no longer sink under the words of the page.

1. **The PDF of a slide loses its colours, and the design does not say so** (Choice 2; "Non-goals": "No colour needs them").
   - A browser makes every PDF by printing. So the rule reaches a slide or a cover too. ADRs 0048 and 0050 speak only of a sheet of A4 and of a web page, and the signed type wants the PDF of a slide equal to its screen.
   - No slide is drawn with the style sheet today, so nothing breaks yet.
   - Decided: they keep their colours (ADR 0054). No code now: the generator refuses the value `slide`, so the increment that brings it changes this rule, and tests the PDF of a slide.
   - Important. Reproduced: `slide-as-a-pdf.png`, beside this report. Found by critic A.

2. **The order with the JSON of the views is not set** ("Conflicts", "Plan").
   - The JSON is the next increment of `token-outputs`. It is designed for six views and refuses a third modifier. The design says "It must choose", and asked nobody. If the JSON came first, this increment would stop `task generate`, and its table of files would be short.
   - Decided: this increment first, then the JSON as a list of twelve views, the shape its own design names for a third modifier. Written in ADR 0053. That design is to be made again before it is built.
   - Important. Verified in the design of the outputs, lines 94, 181 and 187. Found by critic A.

3. **A name of `medium` cannot be changed as the plan says** ("Doors and blast radius").
   - "The old name stays for one major version". The generator refuses it: with `paper` beside `sheet`, "medium paper: neither wide nor sheet"; with a second modifier, "not one theme, one context and one medium".
   - Fix: the steps, now in ADR 0053. The generator learns to accept an old name in the increment of the first rename, not before: nobody needs it today (principle 10).
   - Important, and not blocking: until 1.0.0 the door is two-way. Reproduced. Found by critic A.

4. **On paper an edge no longer says which state it is, and `README.md` does not say so** ("On paper").
   - `tokens/contrast.json` allows a state as an edge. On paper the edges of a field in error, with a warning, right and pressed are all `oklch(0.2 0.0121 278.34)`. A printed form no longer shows which field is wrong. The line of `README.md` counts on "their sign and their words", and an edge has neither.
   - Fix: say it, with the text below. The colour stays: the form is signed, and principle 21 already asks for a sign or a word beside a colour.
   - Important. Reproduced: `source/print.py`, `values.json`. Found by critic B.

5. **`README.md` promises an ink that a part of the page may not have.**
   - The states take the ink of `:root`, or of Brand. In a part with an ink of its own the words print in one ink and the state in another. The design knows it ("A limit, accepted") and does not tell who meets it.
   - Fix: the text below. Setting the state again inside `@media print` works there (tried).
   - Important for critic B, minor for critic A. Reproduced. Found by both.

   The two lines, for findings 4, 5 and 7. The names and the phrase that the new test reads do not change:

   ```markdown
   - The four states, `--color-state-error`, `--color-state-warning`, `--color-state-success` and
     `--color-state-info`, print in the ink of the text: in grey a colour would stand out less than
     the words around it. Their sign and their words say which state it is. An edge alone no longer
     says it: put the sign and the words beside the field.
   - That ink is the `--color-text-primary` of `:root`, or of Brand. A part of the page with an ink
     of its own gives it to the states too, inside `@media print`. A state colour that you set
     yourself prints as you set it.
   ```

6. **The picture of the design leaves out what it should prove.**
   - The reason of the rule is grey, and nothing is in grey. The grounds are printed, while a browser leaves them out. No edge is shown. The words of a state are 13.5 px at 500, and the signed ones are 18 px at 600. Brand shows icons, which never live there (`.ai-docs/topics/icons.md`).
   - Fix: the increment brings its own renders, before and after: grounds left out, in grey, with an edge, at 18 px and 600, and Brand with words alone. The picture above is a start. `/direzione-critica` judges them before `/consegna`.
   - Important. Verified in `source/render.py` of the design. Found by critic B.

7. **The reason in `README.md` is wrong for Brand.** "Paler than the words around it": on black the words have a lightness of 0.95 and the error 0.84, so the error is darker. Fix: "would stand out less", in the text above. Minor. Verified. Found by critic B.

8. **No test reads the states on paper under forced colours, and it would cost one loop.** The page of the test already sends all 117 printed combinations; the test of forced colours drops them. Compared by colour, they pass today, and fail when the rule is turned off there. Not `shown.check` whole: its check of the native field fails there, rightly. Minor: the literal sheet already sees that fault. Reproduced. Found by both the author, before the reply, and critic B.

9. **Two refusals do not say what is wrong.** With no default for `medium`: "medium wide: neither  nor sheet", with a hole. With `sheet` as the default: "neither sheet nor sheet". Fix: `internal/css` refuses first a screen that has no name or the name of the paper, and says that the default is the fault; two more cases in its test. Not tried. Minor. Reproduced. Found by critic B.

10. **The table of the tests says more than a test holds.**
    - `TestPaperInksTheRolesTheReadmeNames` holds the four names and one phrase, not "the words of `README.md`".
    - Nine more faults were seeded here. Four were seen by nothing, all of them words: the description of the error on a sheet, the one of `medium`, the promise "prints as you set it", and the ink named in the changelog.
    - Fix: `.ai-docs/code/tokens.md` says which words only a review reads. No test repeats them: it would only copy the text.
    - Minor. Reproduced with `source/faults.py`. Found by both the author, before the reply, and critic B.

11. **A second signed work meets the refusals.** The composition gives a sheet tokens that a window does not have. The generator refuses them: "other tokens than on screen" (tried). It fails loud, and that increment changes the generator anyway. Now in ADR 0053. Minor. Reproduced. Found by critic A.

12. **`wide` will change its meaning.** Here it is any window; for the type it starts at 75 rem. So "they add values, and change none" is not exact. Harmless before 1.0.0. Now in ADR 0053: `narrow` comes before 1.0.0. Minor. Verified. Found by critic A.

13. **The plan misses a doc, and what the twelve views mean.**
    - `.ai-docs/code/internal/contrast.md` says "the six views of `tokens/`", and is not in the plan. `.ai-docs/code/tokens.md` says it twice, and `.ai-docs/topics/design.md` once.
    - Two of the twelve are never printed by a page: a dark sheet, in Evidence and in Product, since the style sheet prints a dark page in light. A reader of the tokens can still ask for them. `.ai-docs/code/tokens.md` says so, and the JSON will need it.
    - On a sheet the pairs are measured at 18 px, the size of a window. That is right for a web page that is printed. The smaller text of a sheet of A4 brings its own rows, with the type.
    - Minor. Verified. Found by the author.

14. **One value was not weighed: `currentcolor`,** the colour of the words around. It would follow every ink, and finding 5 would go away (tried). The choice still holds: the signed value is that of `color.text.primary` (ADR 0050), and the CSS would say something else than the tokens. Nothing to do. Minor. Reproduced. Found by the author.

15. **ADR 0053 rejected waiting for "time", which is none of its drivers.** The first sign of state also waits for Inter and for a page, and no product links the sheet. So waiting would cost little today. The user chose not to wait, and that stands. The ADR now says it. Minor. Verified. Found by critic A.

16. **The faults and the trials could not be run again.** The design keeps one script and names the patch by a path. Kept here: `source/faults.py`, with every fault, and `source/print.py`. The patch has 1,058 lines and the SHA-256 `4152eb1bdf0b2073ee3c01a14c668b83164bc957aa05032881daf75b6712c1df`. Minor. Found by both critics.

Right as it is:

- The scope: four states, one source, in print and on a sheet, and nothing else in the CSS.
- `medium` last in the order, compared by name and by colour; the reader untouched; one increment, since a part of it alone would not pass.
- The patch still applies to `token-outputs` after its last commit, `a5125ea`, with no conflict.

## Doors

| Change | Door | Plan |
| --- | --- | --- |
| `medium`, `wide`, `sheet` | one-way from 1.0.0 | in ADR 0053, after finding 3: its steps and its test. Nothing to back up |
| One ink for the states on paper | one-way from 1.0.0 | a major version (ADR 0050); slides and covers left out (ADR 0054) |

Everything else is a two-way door. Blast radius: this repository. No version is released, and nothing outside `armorer/` reads the tokens.

## Since the last review

No earlier review of this subject. The base moved after the design, from `889cb19` to `a5125ea`: the browser test and `README.md` changed, and the rule was not touched.

## Checks

Not applicable: no code changed. On the scratch copy, for the claims of the design:

- `internal/css`, `cmd/generate` and `tokens` pass with the patch, the browser test included. The package `fonts` fails with and without it, because the copy is not a Git repository.
- `scripts/generate --check` passes, and the Go lint finds nothing. The design had not run the first.
- The faults of the design, run again on the code as it is now: 41 seeded, 40 seen, as it says.

## Independent critique

- Level: full, because the design adds a published name and changes a pair of colours.
- Critic: `.claude/agents/critic.md`, twice: A with the first half of the checklist, B with the second.
- Count A: 8 findings: 6 accepted, 0 rejected, 2 to decide, both answered by the user; 0 withdrawn. Cost: 148,996 tokens, 2.9 minutes.
- Count B: 8 findings: 8 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 131,737 tokens, 2.8 minutes.
- Author: both replies arrived before my findings were in the draft. Findings 8 and 10 had already been tried; 13 and 14 are mine alone.
- The briefs and the replies, word for word: `.ai-docs/reports/reviews/2026-12-24-design-one-ink-in-print/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | To decide, answered: finding 1 | rerun: the same slide in PDF, with and without the rule | `bar:` the first line below |
| A2 | To decide, answered: finding 2 | the design of the outputs, read | `work:` the order of two works on one file |
| A3 | Accepted: finding 3 | rerun: both forms are refused | `held:` `.ai-docs/principles.md`, principle 17: "steps in order", "a test" |
| A4 | Accepted: finding 15 | ADR 0053 and the plan of the foundations, read | |
| A5 | Accepted: finding 12 | the type foundations of 2026-12-24, line 40 | |
| A6 | Accepted: finding 11 | rerun with one token of the sheet alone: refused | |
| A7 | Accepted: finding 5 | rerun: the state keeps the ink of the page | |
| A8 | Accepted: finding 16 | the folder of the design, read | |
| B1 | Accepted: finding 4 | rerun: four edges with one value | `held:` `.ai-docs/principles.md`, principle 21: "Colour, motion and sound never carry a meaning alone" |
| B2 | Accepted: finding 5 | as A7 | `bar:` the second line below |
| B3 | Accepted: finding 6 | `source/render.py` of the design, `tokens/contrast.json` and `.ai-docs/topics/icons.md`, read | `held:` `.ai-docs/principles.md`, principle 19: "at the size of use" |
| B4 | Accepted: finding 8 | own trial, before the reply | |
| B5 | Accepted: finding 10 | own trial, before the reply | |
| B6 | Accepted: finding 7 | `tokens/generated/armorer.css`, read | |
| B7 | Accepted: finding 9 | rerun: both messages | |
| B8 | Accepted: finding 16 | as A8 | |

Two proposals, asked of the user on 2026-12-24. Both added to `.claude/skills/revisiona/checklist.md`:

| Where | The line | What it would have caught |
| --- | --- | --- |
| "What is seen" | "Render and verify every supported combination of theme, context, medium (a window, paper, the PDF of a slide), platform preferences and explicit user preferences, including automatic mode." | finding 1 |
| "Design system" | "A limit that a design accepts, and that whoever uses the system can meet, is written in the doc they read, in the same change." | findings 4 and 5 |

No case of `.ai-docs/evals/` for either yet: a case is a fault in code of the default branch, and the rule of print is not there.

### Rebuttal

None: no finding was rejected.

## Sources

- The design, its folder and its patch; ADRs 0048, 0050 and 0053; the icon foundations of 2026-12-24, second report.
- The code: `origin/main` at `3d1dd03` and `worktree-token-outputs` at `a5125ea`, with its ADRs on the outputs and on paper and its design of 2026-12-23.
- The works not merged, read as files: the type foundations of 2026-12-24 at `960c1b6`, which replace those of 2026-12-23 and keep the same names for `medium`; the space at `4a3ec07`; the composition at `de1469b`.
- DTCG 2025.10, resolver, at `882ebd6`: `resolution-logic.md`, "Aliases"; `syntax.md`, "Modifiers" and its example of an empty context.
- Tools, all pinned: Go 1.27.5, Chrome headless shell, golangci-lint, through mise. Poppler and Pillow for the pictures.

Could not be verified:

- Firefox, Safari and a page printed on paper.
- `task check` and `reuse lint` on the patch: they need a Git repository, and run with the increment.
- The fix of finding 9 was not written.
