<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the design of the type styles, 2026-12-25

- Skill: `/revisiona`, of `.ai-docs/reports/designs/2026-12-25-type-styles.md`
- Commit: the design at `f45eff87`, over `0bd82f3e`; the default branch read at `d146086f`, which gained nothing that touches this work.
- **The author of the design and the writer of this review are the same session.** So the judgment rests on two critics that started with an empty context.

Words used here. *Hinting*: the fitting of letters to the pixels of a screen. With "medium" and "full" hinting each letter is a whole number of pixels wide. *A claim*: a measured result in large type; *its proof*: the lines beside it. *The spacing of the reader*: more space between letters, words and lines, set by who reads with effort. *An alias*: an old name that still works, and points to the new one.

## Verdict

- **Ready with fixes.** Two findings were blocking: a claim could stand over the text around it, for readers that exist (1 and 2). Both are corrected in the drafts and in ADR 0134, and critic B, who proved them, read the correction again and calls them gone.
- One class for each style, the faces in a file of their own and the box as a rule hold: neither critic could break them.
- Level: full, because it adds published names, a one-way door. This is the first review of the work.

**For who starts from nothing:** the drafts to build from are three, and they apply in this order from the root of the repository, on the default branch at `d146086f`, then `task generate` in `armorer/`. The second and third of the design are replaced.

| Increment | Draft | Fixes that join it |
| --- | --- | --- |
| 1, the faces | `.ai-docs/reports/designs/2026-12-25-type-styles/source/1-faces.diff`, unchanged | 8, 11 |
| 2, the classes | `.ai-docs/reports/reviews/2026-12-25-design-type-styles/source/2-styles.diff` | 5, 6, 9, 10: in the draft |
| 3, the claim | `.ai-docs/reports/reviews/2026-12-25-design-type-styles/source/3-claims.diff` | 1, 2, 3, 4: in the draft |

Where the design says 5.38, 98 px, 59 px and 53 px for a browser without `text-fit`, read 7.1, 74, 45 and 40.

## Findings

Gravity by the "Scale of gravity" of the checklist.

1. **With letters on whole pixels, a claim that shrinks stood over the first line of its proof, and out of its row.** Blocking: it breaks ADR 0101, "never taller". Reproduced; found by both, and by the author. Design, "Choices" 4, last line; ADR 0134.
   - It is no rare value. Of 280 random claims, 14 were wrong with full hinting and 16 with medium, up to 45 px too tall, in Evidence and in Product, with three and with four lines. The design said "one value of 36".
   - **Who meets it:** Chrome 159.0.8154.112, on Linux, on a screen at 100%, where the system asks for medium or full hinting, or for no smoothing. At more than 100% Chrome turns hinting off, and on Windows it places letters on fractions of a pixel whenever they are smoothed (`ui/gfx/font_render_params_linux.cc`, `font_render_params_win.cc`). It is inferred from these files for a desktop Chrome, and reproduced in the headless one with the same setting. With slight hinting it does not show.
   - **Why:** a fault of Chrome in the default form of `text-fit`. When the shrunk line still misses its column by 2 px, it is corrected again, and `text_fit_utils.cc:539` writes `total_scale = paint_scale`, where the other form, on line 549, multiplies. The first scale is lost, so the box keeps the height of the large letters.
   - **Fix, in the draft:** `text-fit: shrink per-line-all`. A claim is one line, so it means the same. None wrong of 280, with every hinting and with the spacing of the reader. Not chosen: `text-rendering: geometricPrecision`, which gives 0 too but which Chrome ignores without smoothing; a spacing in per cent, which leaves 14 of 280 with the spacing of the reader.
   - **A new version of Chrome can change it,** for better or worse. The browser is pinned, so its update is a pull request that this test stops.
2. **Without `text-fit`, as in Firefox and Safari, a claim could break on two lines and cover the text above and under it.** Blocking: ADR 0134 said "the first two everywhere". Reproduced with the property turned off; critic B. `cmd/generate/main.go` of the draft, `widestClaim`.
   - With the spacing of the reader, 36 of 108 claims: "123 Mbit/s" 216 px tall beside a proof of 94. Without it, a value wider than the limit: "−1,234.5 MiB/s", 167 px beside 97. The miss that the user had accepted was 5 px, at 320 px (ADR 0096).
   - **To decide, answered.** A limit of the column over 7.1; or 5.38, with the overlap accepted by name; or a height for two lines, 57 and 41 px. Recommended: 7.1. Decided by the session `manager-sessioni-claude` on the user's delegation: **7.1, since a text that covers another for who needs more space is a fault, not a limit.** "+1,234 MiB/s" is 7.03 em wide with that spacing.
   - **Its cost, in those browsers alone:** 138 and 98 px are drawn at 74 in Evidence and Brand, where the design said 98; all three steps at 45 in Product, for 59; at 320 px, 58 at 40, for 53. The user confirms it before 1.0.0.
   - Fix, in the draft and in ADR 0134. **What stays,** in a browser without `text-fit`, found by critic B on the second reading and minor:
     - until increment 4 nobody refuses a value wider or longer than "+1,234 MiB/s". One over 7.1 em breaks for everybody; a longer one, as "1 h 12 min 5 s", only with the spacing of the reader. `README.md` says 12 characters with one space;
     - while Barlow has not arrived, or where it is blocked, its substitute is wider: with the spacing of the reader "+1,234 MiB/s" breaks. A limit of 7.4 would hold it, at 71 px for 74: not taken, since the number was decided and the case is rarer still;
     - on paper, with the spacing of the reader, a claim can take two lines. Nothing is covered there.
3. **The test drew the one condition in which the fault does not show, and skipped a third of its claims.** Important; both. It started the browser with `--font-render-hinting=none`, and never compared the height of the 1,080 claims with the spacing of the reader.
   - Fix, in the draft: runs with full and medium hinting, and height and place checked with the spacing of the reader, with and without `text-fit`. Seen to fail: `shrink` alone turns 2 runs red; the limits 5.38, 6.9 and 7.4 turn 3 each.
   - It does not see letters with no smoothing, which the headless browser cannot ask for, nor Firefox and Safari.
4. **The example of `README.md` broke the rule under it.** Important; critic B. `.type-claim-3` stood beside a proof of two lines. Fix, in the draft: class 2, and the browser test reads the example. Seen to fail with class 3.
5. **The words of `README.md` for six classes were narrower than those of their tokens.** Important; critic A. `strong` lost "the name of a part inside a part", so a third level of title had no class. Fix, in the draft: each class has the `$description` of its token, and a test compares them. Seen to fail with one word changed.
6. **ADR 0133 weighed how a class is written, and never the names, which are the door.** Important; critic A. The words are the user's (ADRs 0093, 0096, 0097), so no name is a defect of the design. Weighed one by one below. Fix, in ADR 0133: the rule of the names, the other prefixes, and two questions for the user.

   | Name | Who has not read `README.md` | In a year | Verdict |
   | --- | --- | --- | --- |
   | `name` | puts it on a person in a table: 138 px | meets four descriptions that say "the name of", and `--page-names` | **the user chooses** between `name` and `opening` |
   | `claim-2`, `-3`, `-4` | takes the number for a size, or for a level as in `h2` | a translation changes the number | **the user chooses** between three classes and one |
   | `title`, `heading`, `body`, `strong`, `code` | understood | nothing to change | keep |
   | `label`, `data` | understood | a second kind of label is another role | keep |
   | `proof` | understood beside a claim | as the text in every medium: a wrong use shows nowhere until increment 4 | keep |
   | `voice` | not guessed | one meaning, four uses: `quote` or `lead` would be false for some | keep, with its words in `README.md` |
   | the prefix `type-` | "type" of letters, or "kind of" | WordPress writes `type-<kind of post>` on each post: no word of ours is one of its own | keep: `--space-` and `--page-` name no brand either |

   - **To decide, answered.** Three classes for a claim, or one that measures its proof? The user decided the three (ADRs 0097 and 0101); one draws the same in 72 pairs of 72, at 100% and 200%, and cannot be miscounted. It costs: 138 px where its box is missing, and one spacing for three sizes. Recommended: the three stay, and the user is asked. Decided by the session `manager-sessioni-claude` on the user's delegation: **the three stay; the user chooses before 1.0.0.**
   - **To decide, answered.** `name`, or `opening`? Recommended: `name` stays, and the user is asked. Decided by the same session: **`name` stays; the user chooses before 1.0.0.** `README.md` of the draft says the likeliest misuse of both.
7. **The way back from a wrong name does not work yet.** Important; critic A. ADR 0097 counts on an alias marked `$deprecated`; the reader refuses that member, and an alias without it stops the generator: "is no ink". Reproduced. Nothing is released, so nothing is lost today. Fix, done: due before 1.0.0, in the open points of `.ai-docs/topics/design/type.md`.
8. **Three more things that a page writes are one-way from 1.0.0, and the design called them two-way.** Important; critic A. The address `fonts/fonts.css`; the names of its fonts, as `Inter fallback`, for who hosts the files alone; what a claim asks of its box, `container-type` and `.type-proof`. Fix, done: "Consequences" of ADR 0133. Increment 1 writes the first two in `.ai-docs/code/fonts.md`.
9. **"No case needs a property" was false.** Important; critic A. The signed pages have two: a label in a `::before` of a narrow table, and the header of a row that is strong only where the table is stacked (`source/src/page.css` of `.ai-docs/reports/systems/2026-12-24-type-foundations.md`, lines 833 to 845). The choice holds, since a property can come later and not leave. Fix: `README.md` of the draft gives the first its form, an element; ADR 0133 leaves the second to the component of the table. No screen reader was tried.
10. **Two of these classes on one element give a third style.** Minor; critic A: `type-code type-strong` is neither. Fix, in the draft: one class for each element.
11. **Three lines that increment 1 makes incomplete were not in the plan.** Minor; critic A. The row of `fonts/` in `CLAUDE.md`, in `AGENTS.md` and in `.ai-docs/overview.md`. Fix: increment 1 adds `fonts.css` to each.
12. **"The list is closed" went against ADRs 0076 and 0097.** Minor; critic A. Fix, done in ADR 0133: a role more is a minor version.
13. **Where neither Barlow nor its substitute is there, a claim can be about 3 px taller than its proof.** Minor; critic B, in DejaVu Sans. Left, with its reason, in the risks of ADR 0134: it lasts while a font arrives, or on a page that forgot the second link.
14. **Increment 5 of the system lacks one choice.** Minor; critic A: whether the JSON file gives `Inter fallback`, a name that only `fonts.css` defines. For `/progetta` of that increment: see "Other work".
15. **The design is long for a "short report".** Minor; critic B. Left: a report is not rewritten.

Right as it is, tried and not broken: a class before a property; the ink of the text around it; `.type-body` on `<body>` and `<pre><code>`; the faces and their substitutes; the cut in three; no surface and no dependency.

**Other work.** Increment 5 of `.ai-docs/reports/systems/2026-12-24-type-foundations.md`, the styles in the JSON file, can start now, in a session of its own, beside increment 1. They share `README.md` and `CHANGELOG.md`. Increment 1 also changes the families in `tokens/primitive.tokens.json`: who comes second runs `task generate` again. Its design settles finding 14; proposed: the JSON file leaves the substitutes out, since a program with no `@font-face` would ask for a font that does not exist. Increment 4 waits for increment 3 and for the render command.

## Doors

| Change | Door | Its plan |
| --- | --- | --- |
| The thirteen names of the classes | one-way from 1.0.0 | nothing to migrate or to back up: nothing is released. The test that holds them both ways. The yes of the user, with the two choices of finding 6 |
| The address and the names of the fonts; what a claim asks of its box | one-way from 1.0.0 | the same; an alias is due before (finding 7) |
| All the rest | two-way | a revert of its pull request |

## Since the last review

None of this design: this is the first. The last review of the sheet, `.ai-docs/reports/reviews/2026-12-24-implementation-values-in-the-style-sheet.md`, asked for nothing that this design undoes.

## Checks

Not applicable: no code of the project changed. In copies: the corrected drafts apply on `0bd82f3e`, on `d146086f` and on the branch of the render command at `6151965f`; every test of Go passes with the three laid one over the other. Seven faults seeded in the corrected parts, one at a time, all caught, with a copy without faults that stays green. The linter was not run again: its points are for `/implementa`, as the design says.

The drawing: `claims-before-and-after.png`, in the folder beside this report. Evidence at 1240 px, findings 1 and 2, each before and after.

## Independent critique

- Level: full, because it adds published names, a one-way door.
- Critic: `.claude/agents/critic.md`, twice, with an empty context: A with the first half of the checklist and the names, B with the second and the claim of 9 px, as the request asked.
- Count A: 11 findings: 9 accepted, 0 rejected, 2 to decide, answered; 0 withdrawn. Cost: 160,526 tokens, 9.1 minutes.
- Count B: 10 findings: 8 accepted, 0 rejected, 2 to decide, answered; 0 withdrawn. Three of them, B8 to B10, are of its second reading. Cost: 180,063 tokens, 18.3 minutes.
- Author: findings 1 and 3 were written before either reply arrived, with another fix; that of B is better.
- The briefs and the replies, word for word: `.ai-docs/reports/reviews/2026-12-25-design-type-styles/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 6 | the options of ADR 0133, read | `held:` `.claude/skills/progetta/SKILL.md`: "Every option, now" |
| A2 | To decide, answered: finding 6 | rerun: 0 of 24 pairs differ, and 0 of 24 at 200%. Without `text-fit` 15 of 24 differ, since its class has no limit there | as A1 |
| A3 | Accepted: finding 9 | the lines of the signed page, read | `held:` `.claude/skills/progetta/SKILL.md`: "each claim that nobody measured or saw something, by a search of the reports of its subject" |
| A4 | Accepted: finding 7 | rerun: "is no ink", and "Unsupported ... $deprecated" | `held:` `.ai-docs/decisions/0097-the-tokens-of-the-type-are-named-by-role-with-one-value-for-each-medium.md`, "Risks" |
| A5 | Accepted: finding 8 | the rule of `README.md` and `fonts/fonts.css` of the draft, read | `held:` `.ai-docs/principles.md`, 17: "a published interface" |
| A6 | Accepted: finding 5 | the thirteen descriptions, read | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": "A test that compares a text with the data goes both ways". The rung is a test: `TestReadmeSaysOfEachClassTheWordsOfItsStyle` |
| A7 | To decide, answered: finding 6 | its page, rerun: 138 px | `work:` the word was signed before it was a class |
| A8 | Accepted: finding 14 | the families of the draft, read | |
| A9 | Accepted: finding 12 | the two ADRs, read | |
| A10 | Accepted: finding 10 | its page, rerun: Inter, 400 | |
| A11 | Accepted: finding 11 | the three lines, read | |
| B1 | Accepted: finding 1 | lines 539 and 549, read; 280 values of my own: 14 and 16 wrong, then 0 | `held:` `.claude/skills/progetta/SKILL.md`: "each claim of what a check sees ... was tried with one case outside it". It came back, so the next rung is a test: the runs with full and medium hinting |
| B2 | To decide, answered: finding 2 | the width of ten values, measured: 5.93 em for the first it names | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": "a value just past its edge". It came back: the rung is a test, red with 6.9 and with 7.4 |
| B3 | To decide, answered: finding 2 | drawn: `claims-before-and-after.png`, third part | as B2 |
| B4 | Accepted: finding 3 | rerun: red with full and with medium hinting | as B1 |
| B5 | Accepted: finding 4 | the example, measured by the test: two lines | `held:` `.claude/skills/revisiona/checklist.md`, "Design system": "A rule that a doc gives to copy is tried as its reader copies it". The rung is a test, which reads the example |
| B6 | Accepted: finding 13 | the family of the class, read | |
| B7 | Accepted: finding 15 | 254 lines | |
| B8 | Accepted: finding 2 | its widths, read | |
| B9 | Accepted: finding 2, and the risks of ADR 0134 | its width, read | |
| B10 | Accepted: finding 2, and the risks of ADR 0134 | the test returns before the paper when the spacing is the reader's, read | |

No line of a bar is proposed: each fault had its line, and the next rung of the two that came back is a test of the drafts.

### Rebuttal

None: no finding was rejected.

## Sources

- The design with its drafts, ADRs 0133 and 0134, at `f45eff87`; ADRs 0011, 0076, 0093 to 0102; the signed pages of the system report; the principles, the checklist.
- Chromium at the tag 159.0.8154.112, read on 2026-12-25: `third_party/blink/renderer/core/layout/inline/text_fit_utils.cc`; `third_party/blink/renderer/platform/fonts/font_platform_data.cc`; `ui/gfx/font_render_params_linux.cc`, `font_render_params_win.cc`, `font_render_params_mac.cc`.
- CSS Text 5, editor's draft, branch `main` of `w3c/csswg-drafts`, the property `text-fit`, on 2026-12-25. MDN browser-compat-data, branch `main`, the same day: `text-fit` with each keyword in Chrome from 150, in no Firefox and no Safari.
- WordPress 6.8.0, `src/wp-includes/post-template.php:517`.
- Tools, as pinned: Go 1.27.5, Chrome headless shell 159.0.8154.112. `curl` for each source.
- The Figma file was read on 2026-12-25 by this same session, before the design. Its server was not connected during this review, and no finding asked for it.

Could not be verified:

- Firefox, Safari, and a desktop Chrome with medium hinting: nothing was drawn there.
- Letters with no smoothing.
- A developer who meets the names for the first time: no test with people was made.
- A screen reader, and a printed sheet.
