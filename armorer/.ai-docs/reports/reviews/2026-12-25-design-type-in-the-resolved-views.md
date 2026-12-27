<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the design of the type in the resolved views, 2026-12-25

- Skill: `/revisiona`, of `.ai-docs/reports/designs/2026-12-25-type-in-the-resolved-views.md`
- Commit: `9ff96e8e`, over `debb0a9b`. The default branch was read again at `0aa66843`: it gained one update of `mise`, and nothing there ends this work.
- Draft: the reviewed one is in the folder of the design. The corrected one, `source/1-views.diff` in the folder beside this report, is the one to build.

Words used here. *The views*: `tokens/generated/armorer.views.json`, the file for a program that reads no CSS. *The scale*: how much a reader has asked the system to enlarge the text, 1 where they asked nothing. *The baseline*: the line on which the letters stand. *An axis*: a scale inside a variable font, as `wght` for the weight and `opsz` for the size at which it is read.

## Verdict

- **Ready with fixes.** The design as written was not ready: finding 1 was blocking. Its question is answered, and its fix is in the corrected draft, tried in Qt against the browser. Eight findings are important, each fixed there or written as an open point that holds 1.0.0 back.
- The form holds: the flat object, the ink by name, the units, the names of the faces. What failed was what a program is told to do with them.
- Level: full, as the design: published names, a one-way door from 1.0.0. This is the first review of the work.

## Findings

"Design" is the report reviewed, "first draft" its `source/1-views.diff`. "Fixed" means in the corrected draft, which no code of the project holds yet.

1. **A program that follows `README.md` draws the whole text too small.** Blocking for critic A, important for critic B; fixed.
   - First draft, lines 76 and 650: a `rem` is "the size of the text of the system". A browser starts from 16 px; the font of a desktop does not. By that row Qt draws `type.body` at 13.5 px for the signed 18, 140.5 px wide for 177.4 and with lines of 21 px for 28. With the theme of this desktop it is 168.6 and 25.7. It goes against ADR 0031, of the user, and nothing warns.
   - The trial did not see it: `reader.qml`, line 21, multiplies by a 16 written by hand.
   - The sentence on `medium`, already in `README.md` and in the schema, says the same of the 75 rem of a wide window: at 12 px it would start at 900 px, not 1200.
   - **To decide, answered:** 16 px times the scale of the reader, or the font of the system? Recommended: the first. Decided by the manager session on the user's delegation: **16 px times the scale, 1 where none is set**, in the sentence on `medium` too, with its item in `CHANGELOG.md`, and with where a program reads that scale.
   - Where a program reads it:

     | Program | Where | Tried |
     | --- | --- | --- |
     | GTK 3 | `gtk-xft-dpi` over 98304, which is 96 times 1024 | yes, at 1 and at 1.5 |
     | Any, on GNOME | `text-scaling-factor` of `org.gnome.desktop.interface` | yes, at 1 and at 1.5 |
     | Qt 6.10.2 | no member of its headers gives it, and its font does not follow the setting; it can ask GNOME over D-Bus | the call works, seen at 1 alone |
     | GTK 4, KDE, Windows, macOS | not known | no: in GTK 4 the trial at 1.5 settled nothing |

   - Reproduced, before and after.
2. **The letters stand at the wrong height in their line.** Important; critic B; fixed.
   - First draft, line 78: the height of the line is set "as fixed", and nothing says where the letters go in it. Qt leaves them at the top. A browser puts half of the spare height above them and half below. The baseline of `type.body` is 3 px too high, that of `type.name` 10 px too low, that of `type.claim.4` 11.
   - The table of the design measures the distance between lines, which cannot show it.
   - Fix: the schema and `README.md` say it. Tried: the baseline is then within 0.3 px of the browser in 79 styles.
3. **Who reads the schema alone is wrong in silence, in six ways.** Important; critic B, who wrote that reader, and the author in part; fixed.
   - The size of a `rem`; `wght`, a hint and not an order; `calt`, without which `!=` and `->` stay joined; `opsz`, never named; how `balance` breaks; the place in the line. Four of these stood in `README.md` alone or nowhere.
   - The design weighed "rows in `README.md`" against "say nothing", and never the third option: the schema, which goes with the file.
   - Fix: each stands in the schema, member by member. `README.md` keeps what Qt does.
4. **The wrong file of Barlow passes the check that the text asks for.** Important; critic A and the author; fixed.
   - First draft, line 75: "the name inside a file of `fonts/`". Barlow has one file for each weight, and all of them call themselves `Barlow`. With `Barlow-Regular.woff2` alone, or with Bold alone, Qt draws that file and reports `Barlow`, 500, an exact match.
   - Fix: `README.md` names `fonts/barlow/Barlow-Medium.woff2`, and both texts say to look at the font that is drawn.
5. **Pango, and so GTK, skips three faces of four, and says nothing.** Important; critic A and the author; fixed.
   - Barlow, Inter and Literata are WOFF2 files. Pango 1.57.0 finds none of them and draws another font; JetBrains Mono, a TTF, is right. Unpacked to TTF, the other three are right too, by the same names.
   - Fix: a sentence in `README.md`.
6. **The answer to a clash with the format breaks ADR 0011, and does not say so.** Important; critic A; proposed to the user.
   - ADR 0011, of the user, keeps a renamed name as an alias for one major version. If DTCG gave `ink` another meaning, the flat form could not: the old name would already hold the new one.
   - **To decide, answered:** the flat form with an exception to ADR 0011, or our five members inside `$extensions`? Recommended: the flat form. Decided by the manager session on the user's delegation: **the flat form, and the exception only as a proposal, which the user confirms before 1.0.0.** ADR 0135 says what would change on a no.
7. **No program can see which version the file is.** Important; critic A; an open point.
   - `$schema` is a fixed path, and neither the file nor the schema names a version of Armorer. "A major version" then warns nobody who takes the file from the repository.
   - **To decide, answered:** an open point, or a member `version` now? Recommended: an open point. Decided by the manager session on the user's delegation: **an open point of ADR 0135 that holds 1.0.0 back, together with the version of `tokens/extensions.schema.json`.**
8. **G4 read as met on what was never tried.** Important; critic B, and the author in part; fixed.
   - The reader of the design took neither `trim` nor `wrap`, in one view of five media. Tried now, with the rest: see "Checks". Both can be built from the words of the schema.
   - "Widths within 1 px" was true of that view alone. On a cover it is 2.1 px, on a sheet 1.0 %.
9. **The names that the advice rests on could go with every test green.** Important; critic B; fixed in part.
   - With `calt` and the sentence on `opsz` taken out of `README.md`, the tests passed.
   - Fix: `TestAProgramIsToldWhatAToolkitLeavesOut` asks for `tnum`, `pnum`, `opsz`, `wght`, `liga`, `calt`, the ascent, the descent and the 16 px, in the schema and in `README.md`. It holds names and a value, never a sentence (`.ai-docs/code/tokens/unheld.md`): a sentence turned round is still for a review to see.
10. **"The name inside its file" is two names for Barlow.** Minor; critic A; fixed. `Barlow-Medium.woff2` says `Barlow Medium` in the name 1 and `Barlow` in the name 16. The schema and ADR 0135 now say which: the name 16 of OpenType, or 1 where there is no 16.
11. **The table of choice 7 says "by the row of `README.md`" over numbers that the row did not give.** Minor; critic A. The numbers of "Checks" replace it.
12. **ADR 0135 gave the name of the face to Claude.** Minor; the author. The manager session has decided it since: `Inter Variable`. Done in the ADR.

**The names outside Qt.** The styles take four files. With fontconfig 2.17.1 and Pango 1.57.0 the names `Inter Variable`, `Barlow`, `Literata` and `JetBrains Mono` find them, the first three once unpacked for Pango; `Inter` finds another font. CoreText and DirectWrite cannot run here. By the names in the files the same four are right where the family is the name 16. In the older model of Windows, where it is the name 1, Barlow is `Barlow Medium`: inferred. It is an open point in `.ai-docs/topics/design/type.md`.

**No strong reason was found to carry the names of the substitutes.** Asked for `Inter fallback`, Qt drew Noto Sans and raised no error.

## Doors

| Change | Door | Its plan |
| --- | --- | --- |
| The flat form, its ten names, the ink by name, the units, the family of two names | one-way from 1.0.0 | an alias for one major version (ADR 0011), but for a clash with DTCG: finding 6 |
| What a `rem` is | one-way from 1.0.0: a change of meaning | none is needed before: no program reads the file |
| `Inter Variable`, the words, the tests, the code | two-way | a revert |

No version is released, so nothing is migrated. **The yes of the user is due before 1.0.0** on the first two rows and on the exception.

## Since the last review

None of this design: this is the first. The reviews of the views, `2026-12-24-design-resolved-views-list.md` and the ones of its implementation, left the sentence on `medium` with "the size of the text of the browser or of the system": finding 1 answers it.

## Checks

Not applicable: no code of the project changed. On copies with the corrected draft:

| What | Result |
| --- | --- |
| The tests of Go, lint and the format of the two schemas | pass, 0 issues |
| `task generate:check` | the generated files are in line |
| 22 faults seeded in the words that finding 9 names, one at a time | 22 caught |
| Over increment 1 of the styles, `04af09ac` | no conflict, tests pass, the same bytes of the views |
| Over `114f0b76`, the commit after it | the diff applies, tests pass |
| Over the drafts of increments 1, 2 and 3 together | tests pass, the same bytes; the two sentences to join are the ones the design names |

It adds 736 lines by hand and takes out 103, against 683 and 97 of the first draft. One line of `tokens/space_test.go` changes with the sentence on `medium`; no rule of the space or of the shape does.

**Qt against the pinned browser,** by `source/compare.sh`, in Product, light. The reader takes the 16 from the schema:

| View, scale | Styles | Width, at most | Lines | Baseline, at most |
| --- | --- | --- | --- | --- |
| wide, 1 | 13 | 1.3 px, 0.4 % | equal | 0.2 px |
| wide, 1.5 | 13 | 1.4 px, 0.4 % | equal | 0.3 px |
| narrow, 1 | 13 | 0.9 px, 0.4 % | equal | 0.2 px |
| sheet, 1 | 13 | 1.9 px, 1.0 % | equal | 0.1 px |
| slide, 1 | 13 | 1.9 px, 0.5 % | equal | 0.1 px |
| cover, 1 | 14 | 2.1 px, 0.3 % | equal | 0.2 px |

`trim` is in these numbers. `wrap` was tried apart, on `type.title` over two lines, in a window, on a slide and on a sheet: the widest line is within 0.3 px of the browser.

From `armorer/` of a copy with the draft: `.ai-docs/reports/reviews/2026-12-25-design-type-in-the-resolved-views/source/compare.sh <a folder to write in>`.

## Independent critique

- Level: full, as the design: "a published token or component interface added".
- Critic: `.claude/agents/critic.md`, twice, with an empty context: A with the first half of the checklist and the question on the names of the fonts, B with the second half and the reader written from the schema alone.
- Count A: 6 findings: 4 accepted, 0 rejected, 2 to decide, answered; 0 withdrawn. Cost: 151,014 tokens, 2.5 minutes.
- Count B: 6 findings: 4 accepted, 1 rejected, 1 to decide, answered; 0 withdrawn. Cost: 108,585 tokens, 3.0 minutes.
- Author: findings 4, 5 and 12, and part of 3 and 8, were written before either reply arrived.
- The briefs and the replies, word for word: `.ai-docs/reports/reviews/2026-12-25-design-type-in-the-resolved-views/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted; its fix decided: finding 1 | rerun: 140.5 and 21.0 for 177.4 and 28.0; 168.6 and 25.7 with the theme of the desktop | `held:` `.claude/skills/revisiona/checklist.md`: "A rule that a doc gives to copy is tried as its reader copies it". It came back: the line below |
| A2 | Accepted: finding 4 | rerun: Regular, Medium and Bold alone all report `Barlow`, 500, exact | `held:` the same line |
| A3 | Accepted: finding 5 | rerun, and by a trial of the author: another font from WOFF2, the right one from TTF | `work:` a fact of Pango |
| A4 | To decide, answered: finding 6 | ADR 0011, read | `held:` `.claude/skills/progetta/SKILL.md`: "each consequence of its ADRs" |
| A5 | To decide, answered: finding 7 | the schema, searched: no version | `work:` the open point of the other schema was already in `.ai-docs/topics/design/type.md` |
| A6 | Accepted: finding 11 | as A1 | |
| B1 | Accepted: finding 3 | rerun: the widths, the ink and the glyphs of its reader | `held:` `.claude/skills/progetta/SKILL.md`: "Every option, now" |
| B2 | Accepted: finding 2 | rerun on the pixels: 17 for 20, 135 for 125; then 0.3 px at most | `held:` the line of A1 |
| B3 | To decide, answered: finding 1 | as A1 | as A1 |
| B4 | Accepted: finding 8 | the two files, read; then tried | `held:` `.claude/skills/progetta/SKILL.md`: "What was not tried is marked inferred" |
| B5 | Accepted for the names, not for the sentences: finding 9 | rerun: green, then 22 of 22 caught | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": which test fails when the change is reverted. The next rung is a test, and it is here |
| B6 | Rejected: an accepted ADR waits for its critique by rule | `.claude/skills/progetta/SKILL.md`: "each new ADR is marked `PENDING` in its \"Critique\"" | |

**One line for a skill, waiting for the yes of the user in person.** The delegation does not cover it, and nothing in a skill changed. For `.claude/skills/progetta/SKILL.md`, Phase 4, in the item that starts "Give its tests":

> A trial of a rule that a doc gives takes each value from the words of that rule: a value the trial writes by hand is a gap in the rule.

It would have caught finding 1. Recommended: add it, since the line of the checklist on the same class has now failed at least three times. No case of `.ai-docs/evals/` goes with it: it is a line of `/progetta`, which has none.

### Rebuttal

None: the one finding rejected is minor.

## Sources

Read or run on 2026-12-25:

- The design with its draft, ADR 0135 and `.ai-docs/topics/design/type.md` at `9ff96e8e`; ADRs 0011, 0031, 0117 and 0122; the principles and the checklist; the branch of the styles at `04af09ac` and `114f0b76`.
- The names inside the files of `fonts/`, with fontTools 4.61.1 and `fc-scan` 2.17.1.
- Qt 6.10.2, its headers `QtGui` and `QtCore`, QML and PyQt6; Pango 1.57.0; GTK 3 and 4; the settings of GNOME, from a file of our own, never those of the user.
- The pinned browser, chrome-headless-shell 159.0.8154.112; Go 1.27.5; golangci-lint; Biome 2.6.11, with the configuration of `tools/checks`.

Could not be verified:

- The names and the WOFF2 files with CoreText and DirectWrite.
- The scale in GTK 4, on KDE, Windows and macOS, and in Qt at a value other than 1.
- Qt on a screen: every drawing ran off screen, on Linux.
- A real program: none reads the file.
