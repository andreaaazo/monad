<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the type in the resolved views, word for word

The briefs and the replies of the two critics. The verdicts are in the report beside this folder. Both read the change at `7ea07e0f`, before any fix.

The paths of the computer are written `<repo>`, `<scratch>`, a folder that is not kept, and `<tools>`.

## Brief A

> You are critic A of two; the other has the other half of the checklist. Number your findings A1, A2, ... Find what is wrong. Each finding with evidence anyone can rerun.
>
> THE WORK: a change already committed, in the worktree `<repo>/.claude/worktrees/type-resolved-views`, branch worktree-type-resolved-views, folder armorer/, a Go module and its design tokens. It is the diff `git diff 3c277bfd 7ea07e0f`, two commits: d4bb6a58 (the code, the schemas, the generated file, README.md, CHANGELOG.md, the first tests) and 7ea07e0f (more tests, the docs of .ai-docs/, a report). It puts the styles of the text into the resolved views, the JSON file that a program outside a web page reads.
>
> FIRST, QUESTION 1, BEFORE YOU READ ANYTHING ELSE OF THE REPOSITORY. In `<scratch>/critic-a/kit` there is exactly what the writer of a real program has: README.md, tokens/generated/armorer.views.json, tokens/armorer.views.schema.json and fonts/. You are that writer, and your toolkit is **Qt 6** (`/usr/bin/python3` has PyQt6; `qml6` is there too; set QT_QPA_PLATFORM=offscreen, and QT_QUICK_BACKEND=software for QML). From nothing, write a program that draws at least five styles of different kinds (a running text, a claim, a code, a label or a data, and one of a slide or a cover) with the right face, weight, size, line, spacing, ink, figures, ligatures, trim and wrap. Read README.md only where it speaks of text and colours outside a web page, as that writer would. Render it, look at the render with Read, and measure what you can (widths, height of a line, baseline). Then list each place where you had to guess, where two sentences say different things, or where what you were told gave a wrong text. Do not open the programs `reader.qml` and `page.py` of an earlier review before yours is written and its list too; afterwards you may use them and `compare.sh` beside them, or the pinned browser, to see whether your result was right.
>
> THEN THE REVIEW. Read, whole: armorer/CLAUDE.md, armorer/.ai-docs/principles.md, armorer/.claude/skills/revisiona/checklist.md, "Design characteristics" of armorer/README.md. Your half of the checklist: "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update", "Design system", with the "Scale of gravity". What was agreed: increment 1 of armorer/.ai-docs/reports/designs/2026-12-25-type-in-the-resolved-views.md with findings 1, 2, 3, 4, 5, 8, 9 and 10 of armorer/.ai-docs/reports/reviews/2026-12-25-design-type-in-the-resolved-views.md, and the draft `source/1-views.diff` in the folder beside that review; the decision is ADR 0135 in armorer/.ai-docs/decisions/. For the fidelity of the docs: read the doc of each path first (armorer/.ai-docs/code/cmd.md, code/internal/views.md, code/tokens.md, code/fonts.md, code/tokens/unheld.md), write down what it says the change does, then find where the code does otherwise. Open the author's own report, reports/reviews/2026-12-25-implementation-type-in-the-resolved-views.md, only after your findings are written; then check its claims.
>
> QUESTION 2. From version 1.0.0 these are fixed: the flat form of a style, its ten names (fontFamily, fontSize, fontWeight, letterSpacing, lineHeight, ink, figures, ligatures, trim, wrap), the ink by name, the two units, the family of two names (a face, then its kind), and the meaning of a `rem`. Is there one that a second consumer, on the web or native (Android, iOS, macOS, Windows, a PDF writer, a terminal), would force us to break? Say which consumer, which member, and what would have to change, with a source for what that platform asks.
>
> QUESTION 3. armorer/.ai-docs/reports/reviews/2026-12-25-implementation-type-in-the-resolved-views/source/faults.txt lists seeded faults with their outcome; 53 end in SURVIVED: no test sees them. Go through all 53. Is there one that would give a wrong text to somebody who follows the schema or README.md, and is not merely a rewording? Name each such one, the wrong text it gives, and the test that would see it.
>
> THE MEANS. Read only: write nothing in the worktree, commit nothing, stash nothing, run git only to read. Trials in your own folder: `<scratch>/critic-a/` (copy/armorer is a copy of 7ea07e0f you may change; run its tests from there as `MISE_TRUSTED_CONFIG_PATHS=<scratch>/critic-a/copy <scratch>/capped.sh mise exec -- go test -count=1 -timeout 60s -skip Browser ./internal/views ./cmd/generate ./tokens`). EVERY program you start that could not end or could take much memory, a render and a test among them, starts with `<scratch>/capped.sh`, which limits it to 4 GB and 120 seconds; one at a time. Never `task check`, `task verify` or `task test:unit`, no virtual machine, no long test, no WebFetch; curl for the page of a standard is fine. Never read ../assets, never change a setting of the desktop of the user.
>
> Return your findings in the shape of your definition, then three sections, "Question 1", "Question 2" and "Question 3", with the full list each asks for. Say in question 1 where your program is, so it can be rerun.

## Reply A

> - **First line:** I was given the diff `3c277bfd..7ea07e0f`, the kit, the bar, the design, its review and ADR 0135. I had no component, no product that reads the views, no Android, iOS, Windows or macOS machine, and no session with a real screen. The brief told me to open the author's report last, and I did: findings A1 to A5 and the three lists were settled by then, and A6 comes from checking its claims.
> - **Tools:** Read, Bash, WebSearch (not used), SubagentHandback.
> - **Verdict by the scale:** ready with fixes. Nothing is blocking. A1, A2 and A3 are important. All three are words of `README.md` or of the schema. None asks for a new member or a new shape.
>
> | # | Finding | Gravity | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- |
> | A1 | **The Qt rule in the row `lineHeight` is wrong for half of Qt.** `README.md:440` says "sets that height as fixed", then "moves the text down by half…, up where it has less: Qt leaves the letters at the top". That is true of QML `Text`. `QTextDocument` is what `QTextEdit`, rich text and Qt's own printing of a document use, and it has a mode of the same name, `QTextBlockFormat::FixedHeight`. There Qt puts the baseline at 4/5 of the line, not at the top. Whoever follows the row makes the text worse. In evidence, wide: `type.name` ends 26 px too high (12.8 px without the correction), `type.claim.3` 20 px too high (9.8 without), `type.body` about 4.5 px too low (1.4 without). My first render had this fault, and I wrote it by the row. **Fix:** say that the shift is for a toolkit that puts the letters at the top, as QML `Text`; that `QTextDocument` puts the baseline at 0.8 of the line; or better, give the target alone: baseline = (line − ascent − descent) / 2 + ascent. The schema already says only the target, and is right. | important | `mine/where.py` and `mine/doclines.py`. Output for `type.name`: line 140, baseline wanted 125.2, `QTextDocument` draws 112 (99.2 after the shift), QML draws 138 (125.2 after the shift). Cause: qtbase v6.10.2, `src/gui/text/qtextdocumentlayout.cpp`, `getLineHeightParams`: `*lineAdjustment = … line.ascent() + … - ((*lineHeight * 4) / 5)`. The browser agrees with my "wanted": 125.3 in `tmp/compare/wide-1.browser` | reproduced, and verified on the Qt source | a `QTextDocument` with `FixedHeight` whose baseline is at the font's ascent |
> | A2 | **On X11 the rule for a `rem` counts the scale of the reader twice.** `README.md:438` multiplies by the scale, and lines 447-449 send a Qt program on GNOME to `text-scaling-factor`. GNOME writes that same factor into `Xft.dpi`. Qt's xcb platform reads `Xft.dpi` and turns it into `devicePixelRatio`, so the whole window is already enlarged. At 1.5, the signed 18 px is drawn at 40.5 px, not 27. The 75 rem of a wide window goes wrong too: compared with the logical width of Qt, it needs 1800 logical px, 2700 on the glass. The sentence "Qt 6.10 has no member for it" is false there: `devicePixelRatio` holds it, mixed with the scale of the screen. It is right on Wayland. **Fix:** say that the scale is asked for only where the toolkit has not applied it, and name X11. | important | `mine/rem.py` under Xvfb with `Xft.dpi: 144`: "devicePixelRatio 1.5, README size 27.0 logical px = 40.5 px on the glass; signed 18 x 1.5 = 27.0"; with 96 the ratio is 1.0. gnome-settings-daemon 49.0, `plugins/xsettings/gsd-xsettings-manager.c`: `get_dpi_from_gsettings` returns 96 × `text-scaling-factor`, and `xft_settings_set_xresources` writes `Xft.dpi`. qtbase v6.10.2, `qxcbscreen.cpp`: reads `Xft.dpi` and `Xft/DPI` | the Qt half reproduced; the GNOME half verified on its source, not run in a session | a GNOME X11 session with the text at 1.5 where `devicePixelRatio` stays 1 |
> | A3 | **"16 px times the scale" cannot be followed on Android 14 or later, and has no single number on iOS.** This meaning is one-way from 1.0.0. See Question 2. **Fix now, in words:** a `rem` is 16 px, enlarged as the platform enlarges a text of that size; one factor where the platform has one. The spacing follows the share of its own letters. | important, since it is free today and a major version after 1.0.0 | schema `definitions.length.properties.unit`; `README.md:438`; the Android and Apple sources in Question 2 | verified on the sources, not run | an Android document that keeps one factor for every size |
> | A4 | **The "10 too low in `type.name`" is true of no view.** The rule in the same row gives 12.8 px in a wide window, 2.8 in a narrow one, 5.2 on a cover, 7.0 on a sheet and 25.6 on a slide. The row does not say which view it means. A writer who checks the correction against the 10 finds a mismatch. `unheld.md` repeats it: "the 3 and the 10 px". **Fix:** 13 px in a wide window, or no number. | minor | The font asks for 1.2 of its size (hhea 1000 / −200): 138 × 1.2 = 165.6, line 140, half is 12.8. Measured in QML: 138 for 125.2 | reproduced | a view where that half is 10 |
> | A5 | **The text section gives a `px` "of the canvas" and never says how large the canvas is, nor where to read it.** The views do not hold it. It is in `layout.*` of `tokens/medium/`, named only at `README.md:43-44`. The writer of a slide or a PDF has to guess, and 36 px on the wrong canvas is a wrong size. **Fix:** one sentence with the link. | minor | `README.md:428-455`; `tokens/medium/slide.tokens.json:47-58` | verified | a sentence with the size in that section |
> | A6 | **The trial that "follows `README.md`" does not test the line rule, and its baseline in Qt is computed, not read from what is drawn.** `reader.qml` works out `base` from the metrics, places the text with `y: base - baselineOffset`, and prints `base`. The "within 0.3 px" in the implementation report, "Verified", and in `.ai-docs/code/internal/views.md:130-131` therefore compares a formula with the browser. It never touches `QTextDocument`, which is how A1 passed. The styles are drawn right in QML: I measured it on the pixels. **Fix:** say "QML, the baseline computed", or measure pixels. | minor | `.ai-docs/reports/reviews/2026-12-25-design-type-in-the-resolved-views/source/reader.qml`: `readonly property real base`, `function say()` | verified | a pixel measure in that script |
>
> - **Runner-up:** `lineHeight` as a length beside the ratio, or a `baseline` member already worked out. Every toolkit I met got the place of the letters wrong in its own way: QML at the top, `QTextDocument` at 4/5. A number ready to use would have avoided A1. It loses on "one source for each fact", since the font already holds the ascent, and once A1 is fixed it buys little.
>
> **Right as it is** (I tried to break each and could not):
> - **Reversibility.** Nothing is released, no reader exists, and a revert is enough. The one-way names are listed and wait for the user before 1.0.0. The change to the meaning of a `rem` has its line in `CHANGELOG.md`.
> - **One increment.** The new sentence on `medium` goes with the meaning of a `rem`; splitting them would leave two meanings in one file.
> - **Composition.** `isLeftOut`, `nameFaces` and `leaveOutChoice` do what `cmd.md` says. The comparison is `reflect.DeepEqual` on whole tokens, `$extensions` included.
> - **`internal/views`.** It refuses what `views.md` says it refuses, and checks the ink in its own view alone.
> - **The numbers in the docs.** 396 styles, 9 to 13 roles with the value of `color.text.primary`, 366,688 bytes, and one style more on a cover: counted again, all true.
> - **State, start, deployment.** Nothing is kept, started or deployed.
> - **The name of each face.** `Inter Variable`, `Barlow` (name 16), `JetBrains Mono` and `Literata`, read with fontTools: each is what the views say.
> - **Design system.** The style is complete in every view, the ink is a role and never a primitive, and the changelog names all ten members.
> - **The rows on `fontWeight` and `opsz`.** Both reproduced. Inter 600 set by `setWeight` alone is 126.53 px wide, the width of 400; with the axis it is 130.17. Inter at 36 px is 253.2 px wide without `opsz` and 229.4 with it.
> - **The author's report.** The counts of the faults (627, 574, 53) and the state of the tests agree with what I read and ran, but for A6.
>
> ## Question 1
>
> The program is `<scratch>/critic-a/mine/draw.py` (PyQt6 6.10.2, `QTextDocument`), written before I opened `reader.qml` or `page.py`. From that folder:
>
> `QT_QPA_PLATFORM=offscreen ../../capped.sh /usr/bin/python3 draw.py`
>
> - It writes `page.png` (name, claim.3, title, body, strong, code, data, label, voice), `slide.png` and `cover.png`.
> - The other trials are beside it: `where.py`, `doclines.py`, `axes.py`, `rem.py`. `where.py` also needs `QT_QUICK_BACKEND=software`. `rem.py` runs under `xvfb-run` with `-noreset`, `Xft.dpi: 144` loaded and `SCALE=1.5`.
> - I left the program as first written, so its render still shows A1. Its printed `baseline` is where the text should be, not where it is.
>
> **Right at the first try:** the face, weight, size, ink, spacing, tabular figures in a column, `!=` and `->` not joined, the title balanced over two lines (553 px in a place of 820), and lines 28 px apart. The baselines the README formula asks for match the pinned browser within 0.2 px.
>
> **Where I guessed, met two sentences, or got a wrong text:**
> 1. **Wrong text:** the place of the letters in the line (A1). The large styles stood 20 to 26 px too high.
> 2. **Wrong text on X11:** the scale counted twice (A2).
> 3. **Two sentences that disagree:** the rule gives 12.8 px for `type.name`, the example says 10 (A4).
> 4. **Guess:** the size of the canvas of a slide and of a cover (A5). I took 1920 px wide.
> 5. **Guess:** a size that is not whole. `QFont.setPixelSize` takes an integer, and 1.125 rem at a scale of 1.25 is 22.5 px. I used points for those. Nothing says whether to round.
> 6. **Guess:** which ascent and descent of the font. In these four files hhea and typo are the same, so it does no harm today. In Barlow the `win` pair differs (1112 / 249), and a program that reads that one is off.
> 7. **Guess:** for a trimmed text of several lines, whether the box ends at the first or the last line they stand on. I took the last.
> 8. **Guess:** a `px` "1/96 of an inch" on a printer. A pixel size in a Qt printer or PDF writer is one of the device, so it has to be converted. The row does not warn.
>
> ## Question 2
>
> **Yes: Android, on the meaning of a `rem`.** It breaks the words, not the shape.
>
> - **What Android asks.** "Android 14 features": it "applies a nonlinear scaling curve", large text "doesn't scale at the same rate as smaller text", and `fontScale` "should be used for informational purposes only because fonts are no longer scaled with a single scalar value". (developer.android.com/about/versions/14/features)
> - **The numbers.** Android 14.0.0_r1, `FontScaleConverterFactory.java`, at a scale of 2: 18 sp become 30, 24 become 36, 30 become 38, 100 stay 100.
> - **What goes wrong today.** By our words, `type.claim.3` at a scale of 2 is 196 px. Android gives about 98.
> - **The spacing too.** Each length turned from sp by itself: −1.96 sp becomes −3.92 while the letters stay near 98, so 4 % instead of 2 %.
> - **What must change.** The sentence on the `rem` (schema, `README.md`, ADR 0135), and one on `letterSpacing`: "scaled by the same share as its letters". No member changes. The format itself calls `16sp` the equivalent of 1 rem on Android (DTCG 2025.10, Dimension).
> - **iOS is the second witness.** `UIFontMetrics` is made for one text style and "automatically scales to match the current Dynamic Type settings". Apple's page names no single scale. A body and a title each go through their own metrics.
>
> **The others do not force a break:**
>
> | Consumer | Why it holds |
> | --- | --- |
> | The web | It takes `Inter` and its substitute from its own `@font-face`. The file is for programs that load the faces, and says so |
> | Windows | Text scaling is one setting, 100 to 225 %, which fits "the scale" (learn.microsoft.com, "Text scaling"). An older API may want `Barlow Medium`: a changed value, not a changed form |
> | macOS | I found no source for a scale of text that fits all apps. The rule falls back to 1. Not verified |
> | A PDF writer | Everything is there but the size of the canvas (A5), which is outside the style |
> | A terminal | It takes the ink's `hex` and the weight, and ignores the rest. Nothing breaks |
> | The family of two names | A language our faces do not draw needs a third font. The system adds one by itself, except in a PDF writer. That is a real limit, but no consumer we know of forces it (inferred) |
> | Flat form, ten names, ink by name, two units | I found no platform that asks for another form |
>
> ## Question 3
>
> I read all 53. By their number in `grep -n SURVIVED faults.txt`:
>
> **A wrong text, not a rewording:**
>
> | Fault | Wrong text | Test that would see it |
> | --- | --- | --- |
> | 38, 39, 42, 43: the name 16 of OpenType becomes 17 or 15 (schema, `fontFamily`) | The name 17 of `Barlow-Medium.woff2` is `Medium`. A program that matches files by that name does not find `Barlow`, and draws another face or stops | In the test of the kinds: the description must name 16 as the family and 1 as its substitute. The two numbers are literals of the OpenType standard, so they do not move with rewording |
> | 40, 41: the name 1 becomes 2 or 0 | The name 2 of Inter, JetBrains Mono and Literata is `Regular`: three faces of four are not found | The same test |
>
> **A gap behind the fault.** 49, 50 and 51 change "half" to "halfx", which nobody would follow. They show that the rule itself is free. I tried three real faults together in my copy: "down" and "up" swapped in `README.md`; "all above the letters" for "half above" in the schema; 17 for 16. **All tests of the three packages passed.** The first two move `type.body` by 3 to 6 px and `type.name` by 13 to 26.
> - **Test:** put a worked example in the row, for instance that the letters of `type.body` stand 20.6 px under the top of a line of 28, and work it out from the table's size and line and the font's ascent and descent. A1 needs that sentence rewritten anyway. The seeded faults never tried this, since they change names and numbers but not "up" and "down".
>
> **The rest are harmless to who follows the text:**
> - 1 to 10, 34: a link, a name or the head of a table taken out. The rest of the row still says what to do.
> - 11 to 19, 21 to 24: what Qt did in a trial, and no value to follow. Number 18 changes the 10 of A4, which is already wrong.
> - 20, 25, 47, 48, 52, 53: "below 0" as "below 1" or "−1". Every signed spacing is 0 or less, and the sum gives the same.
> - 26 to 33: names of toolkits, and 98304 made unreadable or taken out. The reader sees that something is missing. A wrong number there would double or halve the text, but none was among the survivors.
> - 35, 44: "never" and "not" as "neverx" and "notx". The words just before still give the 16 px, and the file still names the face.
> - 36, 37, 45, 46: a space of 0, and the 400 that a toolkit may draw. No action follows from them.
>
> I wrote nothing in the worktree, and `git status` there is clean. The changed files of my copy are restored.

## Brief B

> You are critic B of two; the other has the other half of the checklist. Number your findings B1, B2, ... Find what is wrong. Each finding with evidence anyone can rerun.
>
> THE WORK: a change already committed, in the worktree `<repo>/.claude/worktrees/type-resolved-views`, branch worktree-type-resolved-views, folder armorer/, a Go module and its design tokens. It is the diff `git diff 3c277bfd 7ea07e0f`, two commits: d4bb6a58 (the code, the schemas, the generated file, README.md, CHANGELOG.md, the first tests) and 7ea07e0f (more tests, the docs of .ai-docs/, a report). It puts the styles of the text into the resolved views, the JSON file that a program outside a web page reads.
>
> FIRST, QUESTION 1, BEFORE YOU READ ANYTHING ELSE OF THE REPOSITORY. In `<scratch>/critic-b/kit` there is exactly what the writer of a real program has: README.md, tokens/generated/armorer.views.json, tokens/armorer.views.schema.json and fonts/. You are that writer, and your toolkit is **GTK with Pango and Cairo** (`/usr/bin/python3` has `gi` with Gtk 4.0, Pango 1.0, PangoCairo 1.0 and PangoFc 1.0; Gtk 3.0 is there too; an image surface of Cairo needs no display). From nothing, write a program that draws at least five styles of different kinds (a running text, a claim, a code, a label or a data, and one of a slide or a cover) with the right face, weight, size, line, spacing, ink, figures, ligatures, trim and wrap. Read README.md only where it speaks of text and colours outside a web page, as that writer would. Give fontconfig a configuration of your own in your folder (FONTCONFIG_FILE), never the one of the user. Render it, look at the render with Read, and measure what you can (widths, height of a line, baseline). Then list each place where you had to guess, where two sentences say different things, or where what you were told gave a wrong text. Do not open the programs `reader.qml` and `page.py` of an earlier review before yours is written and its list too; afterwards you may use them and `compare.sh` beside them, or the pinned browser, to see whether your result was right.
>
> THEN THE REVIEW. Read, whole: armorer/CLAUDE.md, armorer/.ai-docs/principles.md, armorer/.claude/skills/revisiona/checklist.md, "Design characteristics" of armorer/README.md. Your half of the checklist: "Services", "Security", "Dependencies and cost", "Tests", "What is seen", with the "Scale of gravity". What was agreed: increment 1 of armorer/.ai-docs/reports/designs/2026-12-25-type-in-the-resolved-views.md with findings 1, 2, 3, 4, 5, 8, 9 and 10 of armorer/.ai-docs/reports/reviews/2026-12-25-design-type-in-the-resolved-views.md, and the draft `source/1-views.diff` in the folder beside that review; the decision is ADR 0135 in armorer/.ai-docs/decisions/. Attack the tests hardest: in a copy, seed faults of your own in internal/views/views.go, cmd/generate/main.go, the two schemas and README.md, of a kind that the list of question 3 does not hold (two changes that hide each other, a fault in the generated file that its schema takes, an input that no fixture has), and say which survive. For the fidelity of the docs: read armorer/.ai-docs/code/tokens/tests.md, code/tokens/unheld.md and code/internal/views.md first, write down what they say the tests hold, then find where they do not. Open the author's own report, reports/reviews/2026-12-25-implementation-type-in-the-resolved-views.md, only after your findings are written; then check its claims.
>
> QUESTION 2. From version 1.0.0 these are fixed: the flat form of a style, its ten names (fontFamily, fontSize, fontWeight, letterSpacing, lineHeight, ink, figures, ligatures, trim, wrap), the ink by name, the two units, the family of two names (a face, then its kind), and the meaning of a `rem`. Is there one that a second consumer, on the web or native (Android, iOS, macOS, Windows, a PDF writer, a terminal), would force us to break? Say which consumer, which member, and what would have to change, with a source for what that platform asks.
>
> QUESTION 3. armorer/.ai-docs/reports/reviews/2026-12-25-implementation-type-in-the-resolved-views/source/faults.txt lists seeded faults with their outcome; 53 end in SURVIVED: no test sees them. Go through all 53. Is there one that would give a wrong text to somebody who follows the schema or README.md, and is not merely a rewording? Name each such one, the wrong text it gives, and the test that would see it.
>
> THE MEANS. Read only: write nothing in the worktree, commit nothing, stash nothing, run git only to read. Trials in your own folder: `<scratch>/critic-b/` (copy/armorer is a copy of 7ea07e0f you may change; run its tests from there as `MISE_TRUSTED_CONFIG_PATHS=<scratch>/critic-b/copy <scratch>/capped.sh mise exec -- go test -count=1 -timeout 60s -skip Browser ./internal/views ./cmd/generate ./tokens`). EVERY program you start that could not end or could take much memory, a render and a test among them, starts with `<scratch>/capped.sh`, which limits it to 4 GB and 120 seconds; one at a time. Never `task check`, `task verify` or `task test:unit`, no virtual machine, no long test, no WebFetch; curl for the page of a standard is fine. Never read ../assets, never change a setting of the desktop of the user.
>
> Return your findings in the shape of your definition, then three sections, "Question 1", "Question 2" and "Question 3", with the full list each asks for. Say in question 1 where your program is, so it can be rerun.

## Reply B

> - Given: the diff `3c277bfd..7ea07e0f`, the kit, the bar (CLAUDE.md, principles, checklist), the design with its review and draft, ADR 0135, `faults.txt`. Not given: the author's verdict. I opened the author's report only after my findings were drafted. The brief states no conclusion to ignore.
> - Order: I read the earlier `reader.qml`, `page.py` and `compare.sh` only after my program had run, been looked at and been probed. The list in "Question 1" was written out at the end, from notes made before that.
> - Tools: Read, Bash, WebSearch (not used), SubagentHandback.
> - The worktree is untouched and `git status` is clean. My mutation copy is restored, byte-equal to the worktree.
>
> ## Findings
>
> | # | Finding | Gravity | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- |
> | B1 | **The meaning of a `rem` ("16 px times the scale that the reader has set for the text") assumes one linear scale. Android 14, iOS and Windows have none.** It becomes one-way at 1.0.0. A native program that follows the schema enlarges a 138 px claim as much as the 18 px body. One that follows its platform breaks the schema. A `letterSpacing` in `rem` has the same problem: scaled as a length of its own, it gets another factor than its letters. The sentence also never says which `px`: on Android a `px` is a device pixel. Only the row on `medium` says "CSS pixels". | important: free to fix now, a break after 1.0.0 | `tokens/armorer.views.schema.json`, `definitions.length.unit`; README row `fontSize`. Sources are in "Question 2". | verified on the platforms' pages; not tried on a device | A platform page that gives one factor for text of every size |
> | B2 | **`README.md` ships a wrong number: "10 too low in `type.name`". It is 13.** The rule in the same row gives it: (140 − 1.2 × 138) / 2 = −12.8. Qt 6.10.2 agrees: baseline at 138, right place 125.2. No medium gives 10: narrow 2.8, cover 5.2, sheet 7.0, wide 12.8, slide 25.6. The sentence names no view. A writer who checks a shift against it "corrects" a right program by 3 px. It was copied from the design review (B2, "135/125") and never measured again. `unheld.md` lists it as something "no test can do again", but it is arithmetic on three literals. | important: a wrong fact in a doc outside `.ai-docs/` | `README.md:440`; `.ai-docs/code/tokens/unheld.md:77`. In `…/critic-b/q1`: `QT_QPA_PLATFORM=offscreen QT_QUICK_BACKEND=software QT_FORCE_STDERR_LOGGING=1 ../../capped.sh qml6 qt.qml` prints `name baselineOffset 138 … right 125.203125`. In `qt.png` the letters end at row 138. | reproduced | A run where Qt puts that baseline at 135 with `Barlow-Medium.woff2` |
> | B3 | **Two changes that hide each other pass: in the row `ink`, `tokens` becomes `input`, and in the first paragraph `input` becomes `tokens`.** README then says to look the ink up in the `input`, which holds no colour. `type.body` and `type.name` swapped in the row `lineHeight` pass too. Cause: `TestReadmeNamesWhatAProgramMeets` pools the names of the whole section and compacts them. Only six rows are held one by one; `ink`, `lineHeight` and `letterSpacing` are not. Yet `tests.md` says "the names in a row are its values and features", with no exception. This is a fault of names, not of words, so the project's own rule asks for a test. | important: a test missing, and a doc that claims it | `mut.py m1.txt`, R1 and R4: SURVIVED | reproduced | A test that fails on R1 |
> | B4 | **The unit of `opsz` is free: "in pixels" → "in points", in README and schema together, passes.** This is a likely mistake. The font Pango gave me for Literata at 24 px already carried `opsz=18`, the size in points, before my value. No size is held for the one axis whose value is a size. For Inter at 18 px, leaving the axis alone draws 185.7 px for 182.2. `unheld.md` does not name it. | important: a unit is a value, and it fails silently | `mut.py m1.txt`, R2: SURVIVED; `draw.py` prints `Literata 18 @wght=400,opsz=18,opsz=24,wght=400`; `probe.py` | reproduced | A test that fails on R2 |
> | B5 | **The words of four members stand in two schemas and are held only by being equal, so a wrong edit made in both passes.** "liga and calt **on**. With no member, turn them off" passes. So does `trim` "at the top of its **small letters**". The first joins `!=` in code and turns joins off elsewhere. The test checks that `liga` and `calt` appear, never whether they go on or off. | minor: `unheld.md` says that words are left to a review, but not that these four are held by equality alone | `mut.py m1.txt`, S1 and S2: SURVIVED | reproduced | A test that fails on S1 |
> | B6 | **`ligatures`, "Without it, leaves them on", is not what a page does where `letterSpacing` is not 0.** That is every claim, and `type.name` but on a cover. CSS Text 3 says user agents "should not apply optional ligatures" there. Pango does the same: `fi` in `type.claim.4` is two glyphs, one glyph at spacing 0. A program that shapes by itself, such as a PDF writer, follows README, keeps the `fi` of Barlow and loses one gap, 5.5 px on a slide. | minor | `probe2.py`; https://www.w3.org/TR/css-text-3/ , `letter-spacing` | verified for CSS and Pango; inferred for a program of its own | A page that joins `fi` at that spacing |
> | B7 | **Two claims about the survivors are too wide.** `tests.md` says the section is held by its "names, values and links, both ways". Taking the links to `fonts/` and to `extensions.schema.json` out whole passes. The report says `unheld.md` "names them", all 53. It does not name the head of the table (faults.txt 185, 204). It names "a link taken out whole" only for the first lines, not for the table. | minor | `faults.txt` 170, 185, 195, 197, 204, 305; `unheld.md`, "A style outside a web page" | verified | Those lines in `unheld.md` |
> | B8 | **`faults.py` never tries a near value for a number that ends a sentence.** Its pattern takes the full stop, `isdigit()` fails, and `98304.` becomes `98304x.`. So the divisor of `gtk-xft-dpi`, and the 34, were tried only as typing errors. `6.10` meets the same path. | minor | `faults.py`, `faults_of_words`; `faults.txt` 243, 254, 286, 287 | verified | A line of `faults.txt` with 98303 or 98305 |
> | B9 | **"The unit tests … about a second" in `CLAUDE.md` is false.** `./tokens` alone took 36.8 s, 76 s of processor time. This change did not cause it: the design measured 75.4 s before and 75.5 s after. | minor, from before this change | the command of the brief | reproduced | A run near one second |
>
> **Fixes**
> - **B1:** say "16 CSS px, scaled as the reader's system scales a text of that size; where the system gives one number, times that number". Say that a spacing keeps its share of the drawn size. Give the 75 rem of a wide window a sentence of its own.
> - **B2:** write 13 and name the window, or drop both numbers.
> - **B3:** compare the names row by row for all ten members.
> - **B4:** ask for `opsz` … `pixels` in both texts, as is done for `tnum` and `pnum`.
>
> **All the faults I seeded** (`q1/m1.txt`, `m2.txt`, `m3.txt`)
>
> | Outcome | Faults |
> | --- | --- |
> | Survived, gives a wrong text, not named one by one in `unheld.md` | R1; R2; R3 (ink from "the first view"); R4; R8 ("take a missing member from another view"); S1; S2; S4 ("Always a multiple of the line that the font asks for"); T3 (spacing "in font sizes") |
> | Survived, named in `unheld.md` | R5 (which way the text moves); R6 (GTK and GNOME names swapped); R7 (the item on claims gone); T4 (the item on WOFF2 gone) |
> | Survived, harmless today | S3 (a `maximum` set at the tested edge); C1 (contrived); C2 and C4 (the names of a family); C8 (the line rounded to 4 digits); T1 (the right number, 13); T2 |
> | Caught | C3 (families cut to two); C5 (unit of the spacing); C6 (another key of `$extensions`); C7 (key misspelt); C9 (a face renamed on all media but one) |
>
> Apart from C1, C2, C4 and C8 above, I found no fault in the Go code or in the generated file that would write a wrong value unseen. The weakness is in what a program is told.
>
> - **Runner-up:** our five members inside `$extensions`, as in the tokens.
>   - It is the only form that keeps the user's ADR 0011, an alias for one major version, if DTCG takes `ink` or `trim`. The flat form needs an exception that the user has not given.
>   - It would also let one reader serve the tokens and the views. Its cost is two levels in a file that few programs read.
>   - The flat form still reads better: my program needed no special case. But the choice stands on an exception not yet in force, which ADR 0135 does say.
>
> **Right as it is**
> - Services and security: nothing listens, runs or gains a permission. The schema is closed, and the writer refuses unknown members, a missing ink and an ink of another view.
> - Dependencies: none added.
> - The signed table catches a wrong value even when the file is generated again (C9).
> - Every view holds what README promises: 13 styles, 14 on a cover.
> - The sum of the schema (1.5 on 16 is 24) and the 34 px of a proportional line are right.
> - Pango does skip WOFF2: with those files alone it gave no font for Barlow.
> - `gtk-xft-dpi` over 98304 is 1.0 in GTK 3 under Xvfb. GTK 4 has the same property and reads the same at scale 1. I did not try another scale.
> - No render in the change is right: no page and no program reads the file.
> - The author's counts hold: 627 faults, 53 survivors.
>
> ## Question 1
>
> The program is `<scratch>/critic-b/q1/draw.py`. To run it, from that folder:
>
> - `../../capped.sh /usr/bin/python3 unpack.py`
> - `FONTCONFIG_FILE=$PWD/fonts.conf ../../capped.sh /usr/bin/python3 -W ignore draw.py`
>
> It writes `wide.png`, `slide.png` and `cover.png`, all looked at. `python3-gi-cairo` is missing here, so three Cairo calls go through ctypes. `versus.py` compares it with the pinned browser.
>
> **Drawn:** title, body, voice, code, data, label, strong and claim in a wide window; claim, title, body and name on a slide; claim, name, body and code on a cover.
>
> **Result against the browser,** on 53 styles in four media:
>
> | Measure | Result |
> | --- | --- |
> | Line | equal |
> | Baseline | within 0.2 px |
> | Width, most styles | within 2 px |
> | Width, large claims and names | up to 5.4 px wider on a slide: Pango puts no spacing after the last letter |
> | Width, code | 1 to 2 px wider. My 192.0 is the exact sum; the browser rounds each letter |
> | Title, `balance` | two lines, 453.7 and 440.7 px wide |
> | Data | `1111` and `8888` both 46.6 px |
> | Code | `!=`, `>=` and `->` not joined; joined when I left the features on |
>
> **Where I had to guess, or was told two things**
>
> 1. **How far `type.name` is off.** The rule gives 13 px, the sentence beside it says 10 (B2). I followed the rule, and the browser agrees.
> 2. **Which ascent and descent.** A font has up to three pairs. For Barlow, 1000/200 and 1112/249 differ by 8.7 px of baseline on a slide's name. Pango took the first, which is right. Nothing says so.
> 3. **`opsz` past the end of its axis.** Inter stops at 32, and its text is 36 on a slide and 56 on a cover. I clamped it. Not said.
> 4. **Ligatures under a spacing that is not 0** (B6). Pango decided for me, against the words.
> 5. **"After each letter": the last one too?** A browser does, Pango does not. It moves a centred or right-aligned claim.
> 6. **`trim` over several lines.** I took the capitals of the first line and the baseline of the last. The words speak of one line.
> 7. **Which `px`.** I took the logical pixel. Not said for `rem` (B1).
> 8. **The scale of the text in GTK 4.** README says it was not tried. I used 1.
> 9. **`gtk-xft-dpi` can be −1**, "to use default value" by GTK's own description. README does not say it. I never met it.
>
> **What gave a wrong text when followed:** nothing in my render. Without two sentences of README it would have: the one on WOFF2 (no Barlow at all) and the one on `opsz` (body 3.5 px wider).
>
> ## Question 2
>
> **Yes, one: the meaning of a `rem`.** The unit's name can stay.
>
> | Consumer | What the platform asks | What would have to change |
> | --- | --- | --- |
> | Android 14 and later | "fonts are no longer scaled with a single scalar value"; "Avoid hardcoding equations using `Configuration.fontScale`"; "4sp + 20sp might not equal 24sp" (https://developer.android.com/about/versions/14/features) | "times the scale" becomes "as the system scales a text of that size". `letterSpacing` follows the drawn size, never its own conversion |
> | iOS, iPadOS | Body goes from 17 pt to 53 (3.1 times), Large Title from 34 to 60 (1.8), from the default to AX5 (https://developer.apple.com/design/human-interface-guidelines/typography) | the same |
> | Windows | "Not all text is scaled by the same factor … the larger text is, the less it's affected by scaling" (https://learn.microsoft.com/en-us/uwp/api/windows.ui.viewmanagement.uisettings.textscalefactor) | the same |
>
> The 75 rem of a wide window uses the same scale. It is no text, so it needs its own sentence.
>
> **The rest of the list.** The reasons in this table are my reasoning, not read on each platform.
>
> | Fixed thing | Forced to break? |
> | --- | --- |
> | Flat form, ten names | No platform forces it. Only a later DTCG could (ADR 0135) |
> | `ink` by name | No: one lookup |
> | `fontWeight` | No: a number, as OpenType counts it |
> | `lineHeight` | No: a program multiplies it |
> | `figures`, `ligatures` | No: OpenType features. B6 asks for words, not for another form |
> | `trim`, `wrap` | No: a program without them computes them |
> | Units `px` and `rem` | The names, no. Say that `px` is the CSS pixel |
> | Family of two names | Not forced. The older font model of Windows wants `Barlow Medium`, iOS may want a PostScript name; both come from the file. But the closed pair refuses a second face, so text in a script that Barlow lacks would be a major version |
> | A page | Needs `Inter` for `Inter Variable`. README says so, and it is a value, not the form |
> | A PDF writer | No: 1/96 inch is exact |
> | A terminal | Takes `ink` and the weight, and cannot use the rest. Not a break |
>
> ## Question 3
>
> I went through all 53. The numbers are the lines of `faults.txt`.
>
> **Those that give a wrong text to somebody who follows them**
>
> | Lines | Fault | The wrong text | The test that would see it |
> | --- | --- | --- | --- |
> | 394, 395 | the family is "the name 17", or "15", of OpenType, not 16 | Name 17 of `Barlow-Medium` is `Medium`, and it has no 15. A program that compares it with `Barlow` finds no match and draws the kind, a generic sans | One that reads the numbers in that description and expects 16, 1, 16, as literals. They are numbers, so the project's rule on words allows it |
> | 396, 397 | "or the name 2", or "0", not 1 | Inter, Literata and JetBrains Mono have no 16. Their name 2 is `Regular` and their name 0 the copyright. Three faces of four are not found | the same |
> | 399 | "1 where there is no 15" | No file has a 15, so the program takes the name 1: `Barlow Medium`, which is not `Barlow` | the same |
>
> 398 ("no 17") is harmless: the four files give the same answer.
>
> **One where the number that ships is already the wrong one:** 249 and 268, the 10 of `type.name` (B2). A test of `(line − 1.2 × size) / 2` on literals would see it. In 245 and 264 the 3 is right and the seeded values are wrong, but the rule before them decides the text.
>
> **One the list misses because of how it was made:** 286 and 300, the 98304. Only `98304x` and nothing at all were tried, and a reader sees both at once. A likely slip, such as 73728 (72 × 1024), would draw the text a third too large. Nothing holds that number: `unheld.md` says so. A test that asks for 96 × 1024 would.
>
> **The other 43 give no wrong text**
>
> | Lines | Why |
> | --- | --- |
> | 167, 168, 170, 171, 195, 197, 199, 200, 266, 305 | a link or a name gone; the sentence is visibly broken or still true |
> | 185, 204 | the head of the table |
> | 219, 222, 237, 240 | the 12 and 15 px are examples of what not to take |
> | 238, 254, 287, 301 | the version of Qt |
> | 243, 262 | the 34 px of a wrong line |
> | 245, 264 | see above |
> | 257, 272, 371, 372, 494, 495 | "below 0" or "a space of 0" moved by one; the value and its sign still decide |
> | 284, 292, 298, 304 | the version of GTK; GTK 4 has the same property |
> | 333, 413 | a typing error in "never" and "not" |
> | 398 | see above |
> | 451, 452 | the 400 that a toolkit may draw |
> | 514, 515, 516, 517, 518 | a typing error in "half", or "below 0" moved by one |
>
> The typing errors hide a real gap: "never" taken out, or "half" turned into another share, would pass too and would give a wrong text. `unheld.md` names both.
>
