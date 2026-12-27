<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the type in the resolved views, 2026-12-25

- Skill: `/revisiona`, of the changes of the work in the worktree `.claude/worktrees/type-resolved-views`
- Commit: `7ea07e0f`. The manager session named the difference from `d4bb6a58`; read here from `3c277bfd`, which holds it, since `d4bb6a58` has the code, the schemas and the generated file, and no critic had read them.
- The default branch was read again at `9d6a26f8`: nothing there touches Armorer or ends this work.
- Started by the manager session, `manager-sessioni-claude`, on the user's delegation, which also asked for the accepted fixes in this same run. They are in the commit of this report.

Words used here. *The views*: `tokens/generated/armorer.views.json`, the file for a program that reads no CSS. *The scale*: how much a reader has asked the system to enlarge the text. *The baseline*: the line on which the letters stand. *A fault*: a small change made on purpose, to see whether a test fails; one that no test sees *survives*.

## Verdict

- **Ready with fixes, and the fixes are made.** Nothing is blocking: the Go code, the schema's form and the generated file are right, and nobody could break them. Seven findings are important, all in what a program is told: a program that followed those words drew some texts at the wrong size or height.
- The one question, the meaning of a `rem`, is answered. It is one-way from 1.0.0, and the user confirms it before then.
- Level: full, as the design and the implementation: "a published token or component interface added". The first review of this code; the design had its own.

## Findings

1. **A `rem` had one scale for every text, and Android, iOS and Windows have none.** Important, one-way from 1.0.0; both critics (A3, B1) and the author; decided and fixed.
   - `tokens/armorer.views.schema.json`, `definitions.length.properties.unit`; `README.md:438`: "16 px times the scale that the reader has set for the text".
   - Android 14: "fonts are no longer scaled with a single scalar value". Windows: "Not all text is scaled by the same factor". iOS: from the default to the largest size Body grows 3.1 times, Large Title 1.8. By our words a claim of 98 px is 196 at a scale of 2; Android leaves it near 98. The space between letters, enlarged by itself, went from 2 % of the size to 4.
   - Nor was it said which px: the pixels of a display of scale 2 draw the text at half its size. The trials never saw it, since the px of Qt and of GTK is already the one of CSS.
   - **To decide, answered:** (a) 16 px of CSS, enlarged as the system of the reader enlarges a text of that size; or (b) one scale, with the three systems written as a limit? Recommended: (a). Decided by the manager session on the user's delegation: **(a)**, with an example for each case, each worked out by a test, and the sources in ADR 0135.
   - Fix: the schema, `README.md`, `CHANGELOG.md` and ADR 0135. No value, name or form changes, and on the web and on GNOME nothing does. **Nothing was tried on Android, iOS or Windows.** Verified on their pages.
2. **The rule for the height of the letters is wrong for half of Qt.** Important; critic A (A1); fixed.
   - `README.md:440` said to move the text by half of what the line has over the font, since "Qt leaves the letters at the top". QML does. `QTextDocument`, which rich text and the printing of a document use, puts them at four fifths of the line: moved by that rule, `type.name` ends 26 px too high and `type.body` 4.6 too low.
   - Fix: the row says where the letters stand, 125.2 px of the 140 of `type.name`, and where each part of Qt puts them, so a program looks first. Reproduced: `source/baseline.py` reads the pixels of the 13 styles of a wide window, QML at the ascent and `QTextDocument` at four fifths in each. Cause: `getLineHeightParams` of `qtextdocumentlayout.cpp`, qtbase v6.10.2.
3. **Under X11 a program of Qt counted the scale twice.** Important; critic A (A2); fixed.
   - `README.md:447` sent it to `text-scaling-factor` of GNOME, which GNOME also writes in `Xft.dpi`, and which Qt turns into its `devicePixelRatio`. At 1.5 the signed 18 px are drawn at 40.5, not 27.
   - Fix: "where the toolkit has already enlarged the whole window", the size at 1. Reproduced under Xvfb with `Xft.dpi` at 96 and at 144; the half of GNOME is read in `gsd-xsettings-manager.c`, 49.0, and was not run in a session.
4. **`README.md` gave a wrong number beside its own rule.** Important; both critics (A4, minor for A; B2); fixed.
   - `README.md:440`: "10 too low in `type.name`". The rule in the same row gives 12.8, and no view gives 10. It was measured once in the review of the design, copied into the draft, and passed the implementation, its mutation trial and 627 faults.
   - Fix: each example is worked out again by a test, from the tokens and the ascent of the font. The 34 px of a proportional line, which the doc said no test could hold, is held too.
5. **Two wrong names that hide each other passed.** Important; critic B (B3); fixed.
   - In the row `ink`, `tokens` for `input`, and the other way round in the first paragraph: a program looks for a colour where there is none. `TestReadmeNamesWhatAProgramMeets` read the names of the section in one heap, and four rows of ten were held by no test of their own, against what `.ai-docs/code/tokens/tests.md` said.
   - Fix: `TestReadmeGivesAProgramTheValuesOfEachMember` holds the names of each of the ten rows.
6. **The unit of the axis `opsz` was free.** Important; critic B (B4); fixed.
   - "In points" for "in pixels", in both texts, passed. Pango does set that axis in points by itself: 18 for Literata at 24 px.
   - Fix: `TestAProgramIsToldEachRuleWhole`.
7. **Two numbers that a program copies had no test.** Important; the author and both critics, in question 3; fixed.
   - The names 16 and 1 of OpenType: with 17, `Barlow` is `Medium`, and with 2, three faces of four are `Regular`. The 98304 of `gtk-xft-dpi`: with 73728 the text is a third too large.
   - Fix: the same test, with 96 times 1024 and 16, 1, 16 as literals.
8. **Nothing said how large a canvas is.** Minor; critic A (A5) and the author; fixed.
   - Critic A drew a cover on 1920 px, and it has 1200. Fix: a line of `README.md` with the three sizes, held to `layout.canvas`.
9. **`ligatures` said to leave them on where a browser turns them off.** Minor; critic B (B6); fixed.
   - With a `letterSpacing` that is not 0, CSS Text says that a browser "should not apply optional ligatures". Qt and Pango do the same by themselves; a program that shapes a text by itself joined the `fi` of Barlow.
10. **Words that two schemas share are held by being equal alone.** Minor; critic B (B5); fixed for the features turned off and for the capitals of `trim`; the rest is named in `.ai-docs/code/tokens/unheld.md`.
11. **Three sentences of the docs said more than was true.** Minor; A6 and B7; fixed.
    - The "within 0.3 px" of the baselines compares a formula with the browser: `reader.qml` prints what it computes, and never reads a pixel. `.ai-docs/code/internal/views.md` says so now. The report of the implementation keeps the sentence, since a report is not rewritten.
    - `tests.md` and `unheld.md` did not name what the links and the head of the table escape.
12. **The script of the faults never tried a near number at the end of a sentence.** Minor; critic B (B8). `98304.` became `98304x.`. The one of this review does it right; the old one stays as it ran.
13. **Small guesses that a reader had to make.** Minor; both critics and the author; fixed: which ascent (that of the table `hhea`), which line a trimmed text ends on, that a size is never rounded, that the file is the upright one, and that `gtk-xft-dpi` may be -1.
14. **"About a second" for the unit tests, in `CLAUDE.md`, is false.** Minor, from before this change; critic B (B9). The branch of the styles has already corrected it, at `a4325ecd`: nothing to do here.

Left as they are: that a space also follows the last letter, which "after each letter" says; and that an axis stops at its end, which the format of the fonts does by itself.

### The three questions of the manager session

1. **Can the writer of a program, with the file, its schema and `README.md` alone, draw a style right without guessing?** Almost, before the fixes. Each critic wrote one from nothing. With Pango, 53 styles in four media stand within 0.2 px of the browser, and nothing was wrong. With `QTextDocument`, face, weight, size, ink, spacing and features were right at the first try, and the height of the letters was not (finding 2). They guessed eight and nine times: findings 1, 8, 9 and 13 answer those that matter.
2. **Does something fixed at 1.0.0 force a second consumer to break it?** One thing did, the meaning of a `rem`, and it is changed. The flat form, the ten names, the ink by name and the two units force nobody. The family of two names is a limit: a third face, for a script that Barlow does not draw, is a major version. No consumer known asks for it.
3. **Do any of the 53 survivors give a wrong text?** Six or seven do: the names of OpenType (finding 7). The others are words, or numbers of a trial. The list also missed what its script never tried: finding 5, the unit of finding 6 and a near 98304. Critic B showed five more words of the same kind, and `TestAProgramIsToldWhereEachValueStands` holds them now: the ink "of the same view", nothing "from another view", a line "never a multiple" of the one of the font, a space "with its unit", and the file in WOFF2 that Pango skips.

## Doors

- One-way from 1.0.0, and not before: the flat form, the ten names, the ink by name, the two units, the family of two names and **the meaning of a `rem` and of a `px`, new here**. No version is published and no program reads the file, so nothing migrates today. The user confirms them before 1.0.0: ADR 0135, "Due before 1.0.0", where the exception to ADR 0011 is still only proposed.
- Everything else is two-way: a revert of the commit.

## Since the last review

`.ai-docs/reports/reviews/2026-12-25-design-type-in-the-resolved-views.md` found twelve things in the design.

- 1, 2, 3, 4, 5, 8, 9 and 10 are in the code. Two came back in part: the answer to 1, one scale, is finding 1 here; and the fix of 2 brought the wrong 10 px of finding 4, and the rule of finding 2.
- 6 and 7, the exception to ADR 0011 and the version of the file, are open points that hold 1.0.0 back. 11 and 12 were closed before.

## Checks

- On `7ea07e0f`: the fast checks of the whole repository and the unit tests, the browser among them, green.
- With the fixes: `task check` and `task test:unit` of Armorer, green; the fast checks of the whole repository and `task generate:check`, green too. The linter had stopped the first run on four long lines and a repeated string, corrected in the tests.
- The faults of `source/faults.py`, on the words that the fixes wrote, each number moved by one step, each name changed or taken out, some words turned into their contrary, and the pairs of the critics: 243, of which 224 make a test fail. The first whole round let 24 pass. Five were pairs of the critics, four of which would draw a wrong text, and a test was written for them. The 19 left change no text that is drawn: a word in "on a slide and on a cover" and in "the line they stand on", either word of "below 0", whose sign the 125.2 px beside it still give, the version of Qt, the list of what was not tried and two words of `CHANGELOG.md`. The results: `source/faults.txt`.
- The generated file did not change.
- Only CI shows the tests of every module of the repository together.

## Independent critique

- Level: full, as the change: "a published token or component interface added".
- Critic: `.claude/agents/critic.md`, twice, with an empty context: A with the first half of the checklist and a program in Qt, B with the second half and a program in GTK.
- Count A: 6 findings: 5 accepted, 0 rejected, 1 to decide, answered; 0 withdrawn. Cost: 181,832 tokens, 5.7 minutes.
- Count B: 9 findings: 8 accepted, 0 rejected, 1 to decide, answered; 0 withdrawn. Cost: 219,752 tokens, 18.2 minutes.
- Author: finding 1, 98304 in finding 7, finding 8 and the upright file in finding 13 were written before either reply arrived.
- The briefs and the replies, word for word: `.ai-docs/reports/reviews/2026-12-25-type-in-the-resolved-views/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 2 | rerun, then `source/baseline.py`: 112 for 125.2; the source of Qt read | `held:` `.claude/skills/revisiona/checklist.md`: "A rule that a doc gives to copy is tried as its reader copies it" |
| A2 | Accepted: finding 3 | rerun under Xvfb: `devicePixelRatio` 1.5, 40.5 px; the source of GNOME read | `held:` the same line |
| A3 | To decide, answered: finding 1 | the page and the table of Android 14, read | `held:` `.ai-docs/principles.md`, 15: "Name the source of every claim" |
| A4 | Accepted: finding 4 | worked out in each medium: 2.8, 5.2, 7.0, 12.8, 25.6 | |
| A5 | Accepted: finding 8 | `tokens/medium/cover.tokens.json`: 1200 by 630 | |
| A6 | Accepted: finding 11 | `reader.qml`, `function say()`, read | |
| B1 | To decide, answered: finding 1 | the pages of Windows and of Apple, read | as A3 |
| B2 | Accepted: finding 4 | as A4 | `bar:` the line below; the case is `README.md:440` at `7ea07e0f` |
| B3 | Accepted: finding 5 | seeded again on the fixes: caught | `held:` `.claude/skills/revisiona/checklist.md`: "reads where each name stands: the entry that speaks of it" |
| B4 | Accepted: finding 6 | seeded again on the fixes: caught | `held:` `.claude/skills/implementa/SKILL.md`: "a test holds what it takes from the data or from the code" |
| B5 | Accepted: finding 10 | seeded again on the fixes: caught | |
| B6 | Accepted: finding 9 | measured: in Qt 5 glyphs become 8 with a space, and the browser drops them too | |
| B7 | Accepted: finding 11 | the lines of `faults.txt`, read | |
| B8 | Accepted: finding 12 | `faults_of_words`, read | |
| B9 | Accepted: finding 14 | already corrected in `a4325ecd` | |

**One line for a skill, waiting for the yes of the user in person.** Nothing in a skill changed. For `.claude/skills/revisiona/checklist.md`, "Tests":

> An example that a doc gives beside its rule is worked out from that rule by a test: a number measured once and copied is wrong in silence.

It would have caught finding 4. Recommended: add it. The manager session keeps it in the list of the user.

### Rebuttal

None: no finding was rejected.

## Sources

Read or run on 2026-12-25:

- The change at `7ea07e0f`; the design, its review and its draft; ADRs 0011, 0117, 0120 and 0135; the principles and the checklist; the branch of the styles at `a4325ecd`.
- DTCG 2025.10, `technical-reports/format/types.md` of `design-tokens/community-group` at `882ebd6716abef9a46d8ef5fb12e82009d6cee2e`.
- Android 14: `https://developer.android.com/about/versions/14/features`, and `FontScaleConverterFactory.java` of `platform/frameworks/base` at `android-14.0.0_r1`.
- Windows: `https://learn.microsoft.com/en-us/uwp/api/windows.ui.viewmanagement.uisettings.textscalefactor`. iOS: `https://developer.apple.com/design/human-interface-guidelines/typography`, by its data in JSON.
- CSS Values 4 and CSS Text 4, as served by `https://www.w3.org/TR/`.
- qtbase v6.10.2, `qtextdocumentlayout.cpp` and `qxcbscreen.cpp`; gnome-settings-daemon 49.0, `gsd-xsettings-manager.c`.
- The tables `hhea`, `OS/2`, `name` and `GSUB` of the four faces, with fontTools. Qt 6.10.2, Pango 1.57.0 and GTK 3.24.52 of the machine; the pinned browser, chrome-headless-shell 159.0.8154.112; Go 1.27.5.
- The Figma file was read earlier in this same session, and nothing there speaks of a program.

Could not be verified:

- Android, iOS, Windows and macOS: no such machine is here.
- A session of GNOME under X11 with a larger text: its half was read, not run.
- GTK 4 at a scale that is not 1, and KDE.
- A real program: none reads the file.
