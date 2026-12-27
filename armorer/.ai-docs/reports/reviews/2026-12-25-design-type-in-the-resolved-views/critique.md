<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the design of the type in the resolved views, word for word

The briefs and the replies of the two critics. The verdicts are in the report beside this folder.

The paths of the computer are written `<repo>`, `<scratch>`, a folder that is not kept, and `<tools>`.

## Brief

What both were given:

> You review a design of the project Armorer, before any code of it exists, as a design review. Find what is wrong. Each finding with evidence anyone can rerun. Does the design do what was asked, no less and no more?
>
> THE WORK, whole
> The worktree is `<repo>/.claude/worktrees/type-resolved-views/armorer`, commit 9ff96e8e. Every path below is from there.
> - The design: `.ai-docs/reports/designs/2026-12-25-type-in-the-resolved-views.md`; its draft `.ai-docs/reports/designs/2026-12-25-type-in-the-resolved-views/source/1-views.diff`, and `reader.qml`, `reader.html`, `unset.qml` beside it, with two images above them.
> - Its ADR: `.ai-docs/decisions/0135-*.md`, and its line in `.ai-docs/decisions/README.md`; two lines of `.ai-docs/topics/design/type.md`.
> - See it all with `git show 9ff96e8e`.
>
> THE REQUEST, as the user gave it (through the session that answers for the user)
> - Increment 5 of "Plan" in `.ai-docs/reports/systems/2026-12-24-type-foundations.md`, signed: "The resolved views in JSON, with the ink of each style."
> - "The JSON file does not carry the names of the substitute fonts, as "Inter fallback": they exist only in fonts.css, and the review of the styles recommends so. If you find a strong reason against it, write it to me."
> - "In parallel a session implements increment 1 of the styles (worktree type-style-sheet): it changes the families in the tokens, README.md and CHANGELOG.md. Whoever enters second runs task generate again." The design now enters after that increment 1, which is commit 04af09ac: `git show 04af09ac`.
> - "Do not touch the space and the shape: their rules are in review."
> - Decided on the user's delegation, not to be asked again unless you prove a fact wrong: one flat object for a style; the ink by the name of a color; each length with its unit; the face of Inter written `Inter Variable`. With these conditions: say what happens if DTCG one day uses one of our five names with another meaning, who wins and how the version of the file changes; "a member that is absent asks for nothing" is said in the schema, member by member, with what the program does, since an absence read as zero or as black is a silent fault; letterSpacing and lineHeight say their unit, and the schema refuses a number with no unit where the unit is needed; the schema says that a program must notice by itself when the real face is missing.
> - The form of what people see (sizes, inks, faces) is signed and not in question.
>
> THE BAR, read whole, file by file: `CLAUDE.md`, `.ai-docs/principles.md`, `README.md` ("Design characteristics"), `.ai-docs/sources.md`, and of `.claude/skills/revisiona/checklist.md` the "Scale of gravity" and the sections named below. The ADRs in force of the area: 0011, 0038, 0099, 0101, 0102, 0117, 0120, 0123. The doc of each path the plan touches: `.ai-docs/code/internal/views.md`, `.ai-docs/code/cmd.md`, `.ai-docs/code/tokens.md`, `.ai-docs/code/tokens/tests.md`, `.ai-docs/code/fonts.md`, `.ai-docs/topics/design/type.md`.
>
> RULES
> - No WebFetch. No long test. Nothing written in the working tree, in no worktree, and no git command that changes one. Never open the Figma file, nor `../assets/`.
> - Trials go in the scratch copy that is yours alone: it holds the draft and increment 1 merged, with the views generated. `export MISE_TRUSTED_CONFIG_PATHS=<scratch>` first. Anything that may not end starts as `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 <command>`, for Go with `-timeout 60s` too; Go is `<tools>/installs/go/1.27.5/bin/go`. The tests of `./tokens` take about 30 s. Never `task check`, `task verify` or `task test:unit`.
> - The machine has `/usr/bin/python3` with fontTools 4.61.1, brotli, PyQt6 6.10.2 and Pango 1.57.0 (gi), `qml6` 6.10.2, `fc-scan`, `fc-match`, `pango-view`, and the pinned browser through `mise exec -- chrome-headless-shell --no-sandbox`. Qt runs with `QT_QPA_PLATFORM=offscreen`.
> - Answer in the shape your definition gives, in English, at most 1,500 words.

### Brief A

> YOUR HALF of the checklist: "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update", "Design system".
> Your scratch copy: `<scratch>/critic-a`
>
> ONE QUESTION MORE, from the user's side. Does the name in `fontFamily` work in the same way outside Qt (fontconfig, CoreText, DirectWrite), and for the other faces too, Barlow included? Read the names inside each file of `fonts/` that the styles use (name IDs 1, 2, 4, 6, 16, 17, 21, 22, 25 and the axes), try what can be tried here, and say plainly what cannot be proved on this machine.

### Brief B

> YOUR HALF of the checklist: "Services", "Security", "Dependencies and cost", "Tests", "What is seen".
> Your scratch copy: `<scratch>/critic-b`
>
> DO THIS FIRST, before you open the design, the README or anything else of the project. The user's side asks: can someone who reads the file from its schema alone, without the README, be wrong in silence? The folder `<scratch>/schema-only` holds the schema, the JSON file and the font files, nothing else. From those alone write a reader of a few lines (PyQt6 or QML) that draws each style of the view `{"context": "product", "medium": "wide", "theme": "light"}`, and one of a sheet or a slide, as you honestly understand the schema. Keep it, with each guess you had to make. Only then read the design and the README, compare what your reader draws with the browser (`source/reader.html` in the scratch copy, by the classes of a parallel work, needs its increment 2: use the widths and the lines that the design gives), and say where your reader was wrong with no error, which sentence of the schema let it be, and the words that would have stopped it. Give the code of the reader in your answer, short.
> Then review the design by your half.

## Reply

### Reply A

- Given: the design, its draft, ADR 0135, the request, the bar and a scratch copy with increment 1 merged. Not given: the author's conclusion, or any macOS or Windows machine. I read `code/tokens.md` and `code/tokens/tests.md` only where they name views, type or styles. I did not rerun the 30 s tests of `tokens/`, the 33 seeded faults or the browser column.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.

Paths are from `<repo>/.claude/worktrees/type-resolved-views/armorer`. "Scratch" is `<scratch>/critic-a`. "Draft" is `source/1-views.diff`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The `rem` rule shrinks every signed size in a desktop program.** `README.md` says: "Multiplies a `rem` by the size of the text of the system". The schema says the same of `rem`. A browser's 1 rem is 16 px by default, but the system font of a toolkit is usually smaller. So the signed 18 px becomes 13.5 px where Qt reports 12 px, and 16.9 px on this machine's own desktop setting (Ubuntu Sans 11, 15 px in Qt). ADR 0031 (user) sets 18 px for all that is read. Nothing warns. G4, "a program that follows `README.md` draws what a browser draws", is false. The trial missed it because `reader.qml` does not follow its own row: it has `l.value * 16`. ADR 0135 rejects pixels because "the text of the system is not always 16 px", so the gap was in sight. **Fix:** 1 rem is 16 px times the enlargement the reader asked for (the text scale), never the size of the system font. Say it in `README.md` and in the schema, make `reader.qml` do it, and try it at a system font that is not 16 px. The 75 rem sentence of `medium` has the same older fault: with 12 px, "wide" starts at 900 px. | blocking | Draft lines 156 and 730; `reader.qml`, function `px`. I replaced 16 with the pixel size of `Qt.application.font` (scratch `sys.qml`). Published reader: `type.body 177.4 28.0`. By the row: `SYS 12`, `type.body 140.5 21.0`, claim.3 619.8 for 820.6. With `QT_QPA_PLATFORMTHEME=gtk3`: `SYS 15`, `168.4 26.3` | reproduced; other desktops inferred | a sentence in the draft that fixes the base at 16 px, or a decision of the user that a program's body text follows the system font size |
| 2 | **The advice on faces lets a wrong Barlow through.** `README.md` says to load "the name inside a file of `fonts/`" and check "that it is the face drawn". Barlow is 18 files, 9 of them upright, all with the family `Barlow`. Neither `README.md` nor the schema says that the style needs `Barlow-Medium.woff2`. If a program loads Regular or Bold only, Qt draws that file and still reports family `Barlow`, weight 500, `exactMatch` true. So the check that the text asks for passes on the wrong face, for every title, name and claim. **Fix:** name the file that weight 500 needs, and say that family, weight and "exact match" as Qt reports them prove nothing: check the style of the font drawn, or that the file loaded. | important | Scratch `q2.py`: `['Barlow-Regular.woff2'] Barlow 500 exact True Regular 609.1`; `['Barlow-Bold.woff2'] Barlow 500 exact True Bold 621.5`; Medium is 613.0. The last word before the width is `QRawFont.styleName()` | reproduced | a line of the draft that names the Medium file, or a public Qt check of family or weight that fails here |
| 3 | **The files of `fonts/` do not work in Pango, so not in GTK, and nobody is told.** Pango 1.57.0 skips the WOFF2 files, though fontconfig finds them by name. It silently draws another face. Only JetBrains Mono, a TTF, loads. The report lists "any toolkit but Qt" as not verified, yet `README.md` gives "loads the first" as a general rule. **Fix:** one sentence: some toolkits do not read WOFF2, so unpack the file first; the names stay the same. | important | Scratch `p.py` with a fontconfig limited to `fonts/`: Barlow, Inter Variable and Literata all give `JetBrains Mono`, 720 px. The same files unpacked to TTF (`un.py`): `Barlow Medium` 614, `Inter Variable` 645 and 667 at 600, `Literata` 678 | reproduced | a Pango 1.57 setting that loads these WOFF2 files |
| 4 | **The rule for a DTCG collision breaks ADR 0011, unsaid.** ADR 0011 (user) keeps a renamed name as a `$deprecated` alias for one major version. ADR 0135 says that, if the format gives `ink` another meaning, ours "takes another name", a major version. In one flat object the old name then holds the new meaning, so no alias can exist. A program that reads `ink` gets the wrong thing with no transition. If the format gives the same meaning another form, the alias is impossible too. Neither the ADR nor the report says "alias" or "deprecated". This is a cost of the flat shape that its comparison leaves out: the nested form keeps both. **Fix:** state the exception and the migration, and put it with the questions the user confirms before 1.0.0. | important | `.ai-docs/decisions/0011-*.md`, "Decision"; `0135-*.md`, "When the format takes one of our names"; `grep -n -i "deprecat\|alias"` on the ADR and the report finds nothing | verified | a transition that keeps both meanings in one flat object |
| 5 | **"How the version of the file changes" has no version a program can read.** That was a condition of the delegated decision. The answer is "a major version", but the file and its schema carry no version of Armorer. `$schema` is a fixed relative path, and 2025.10 stands only in descriptions. A program that takes the file from the repository cannot tell the old meaning of `ink` from a new one. `topics/design/type.md` already says that the schema of these members needs a version before 1.0.0. The design neither adds one nor lists it as open. **Fix:** write it as an open point of ADR 0135, due before 1.0.0. A member now would be early. | important | `jq 'del(.views)' tokens/generated/armorer.views.json` gives `$schema` and `description` alone; `grep -n -i version tokens/armorer.views.schema.json` is empty | verified | a member, or an address with a version, that names the contract |
| 6 | **The table of measures in Qt describes the trial, not the advice.** It says "By the row of `README.md`" over numbers that depend on the hidden 16 of finding 1. With the rows as written, `body` is 21.0 px high, not 28.0. Correct it with the fix. | minor | Choice 7 and "A reader, tried"; the runs of finding 1 | reproduced | as finding 1 |

**The question of the user: does the name work outside Qt?**

Names inside the upright files the styles use. IDs 21 and 22 are in none of them.

| File | 1 / 2 (Windows) | 4 | 6 | 16 / 17 | 25 | Axes |
| --- | --- | --- | --- | --- | --- | --- |
| `Barlow-Medium.woff2` | Barlow Medium / Regular; its Mac records say Barlow / Medium | Barlow Medium | Barlow-Medium | Barlow / Medium | none | none |
| `InterVariable.woff2` | Inter Variable / Regular | Inter Variable | InterVariable | none | InterVariable | opsz 14–32, wght 100–900 |
| `Literata[opsz,wght].woff2` | Literata / Regular | Literata Regular | Literata-Regular | none | Literata | opsz 7–72, wght 200–900 |
| `JetBrainsMono[wght].ttf` | JetBrains Mono / Regular | JetBrains Mono Regular | JetBrainsMono-Regular | none | JetBrainsMono | wght 100–800 |

- **fontconfig: yes, tried.** All four names find their own file, with Inter at 600 and Barlow at 500. `Inter` alone finds Literata when only `fonts/` is there, so `Inter Variable` is right.
- **Pango: yes for the names, no for the WOFF2 files** (finding 3). It sets both axes by itself. It counts `opsz` in points: 75 for 100 px, where a browser takes 100.
- **DirectWrite: not proved here.** The OpenType specification says that ID 16 is the typographic family, and ID 1 where 16 is absent. By that the four names are right in the typographic model, Barlow included. In the older GDI model, families go by ID 1, so this file is `Barlow Medium` and the name `Barlow` does not reach it (inferred from Microsoft's "Font selection" page). DirectWrite lists WOFF2 as a container type; loading it was not tried.
- **CoreText: not proved here.** The names point to `Barlow` and `Inter Variable`, but Apple's page returned no text to my tool, and nothing here can run it. Loading WOFF2 there is unknown too.
- **What would prove both:** on each system, unpack the four files, register them, ask by family and weight, and print the PostScript name of the font drawn. Barlow must give `Barlow-Medium`.
- **For the ADR:** "its face by the name inside its file" is ambiguous for Barlow, whose file holds two family names. Say "the typographic family: name ID 16, or ID 1 where there is none".

- Runner-up: the nested form. It is the only shape in which a DTCG `ink` and ours can stand together, so it keeps the alias of ADR 0011 and spares a break forced from outside. It costs two levels in a file no person writes. Flat still reads better, and the format has not taken a name yet, so I would keep it with the cost of finding 4 written down.

Right as it is:
- No strong reason found to carry the substitute names: `fonts.css` alone defines them, and the schema refuses a third name.
- `Inter Variable`, against `Inter`: right for these files. ID 1 and ID 4 say so, and fontconfig confirms it.
- The ink by name: the writer stops when the view holds no such colour, and the tests of `internal/views` and `cmd/generate` pass.
- Units: a bare size or spacing is refused, and the line says that it counts font sizes.
- Absence: six members are required, and each of the other four says what its absence means, in both schemas.
- The missing face: the schema says that a program must notice it by itself. Only the way to check is wrong (finding 2).
- Weight on the axis: reproduced. Qt draws Inter 400 and 600 at the same width, 690.3 px, and reports 600.
- Generation: `cmd/generate` with increment 1 merged gives the committed views byte for byte.
- Scope: no measure of the space or the shape enters the views. One increment, reverted alone.
- State, start, storage, deployment: nothing is kept, started or migrated. A two-way door until 1.0.0.
- Changelog, and generated files with one owner: both held.

### Reply B

- Given: the brief, commit 9ff96e8e, the schema-only folder, and my scratch copy (draft plus increment 1). Not given: increment 2. My browser side is therefore a page of mine holding the file's own values, plus the widths the design gives.
- Not read whole: ADRs 0038, 0099, 0101 (not opened); 0011, 0102, 0117, 0120, 0123 (Decision only); `views.md`, `cmd.md`, `tokens.md`, `tokens/tests.md`, `fonts.md` (searched or in part); `topics/design/type.md` (only the lines the commit adds).
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.

## The reader, from the schema alone

`<scratch>/critic-b-reader/reader.py`, PyQt6. It ran on product/wide/light, evidence/slide/light and evidence/sheet/light with no error. Its core:

```python
rem = QFontInfo(app.font()).pixelSize()                    # guess 1: "the text of the system"
px  = lambda l: l['value']*(rem if l['unit']=='rem' else 1) # guess 2: px = one Qt pixel
f = QFont(s['fontFamily'][0]); f.setPixelSize(round(px(s['fontSize'])))
f.setWeight(QFont.Weight(int(s['fontWeight'])))            # guess 3: this drives the axis wght
f.setLetterSpacing(QFont.SpacingType.AbsoluteSpacing, px(s['letterSpacing']))
if s.get('figures'): f.setFeature(Tag('tnum' if tabular else 'pnum'), 1)
if s.get('ligatures')=='none': f.setFeature(Tag('liga'), 0) # guess 4: ligatures = liga
baseline = y + k*lh + (lh-ascent-descent)/2 + ascent       # guess 5: letters centred in the line
# with trim: first baseline = y + capHeight. wrap: Qt has no balance, so not done.
```

**Can it be wrong in silence? Yes, in six ways:**

| Wrong, with no error | Measured (Qt 6.10.2) | What the schema says | Words that would have stopped it |
| --- | --- | --- | --- |
| `rem` | Offscreen, `rem` is 12, so body is 14 px, not 18. With this desktop's Qt theme (Ubuntu Sans 11 pt) it is about 14.7, so body is about 16.5 | "the size of the text of the browser or of the system" | "16 px times the text scale the reader has set; never the size of the system's interface font" |
| `strong`, `label` | 345.16 px wide and the same ink count (1239) at 400, 500 and 600. With `wght` set: 349.08 and 352.77 | "on the axis wght of a file that has one": a hint, not an order | "Set the axis wght by hand: a toolkit may draw 400 and report 600" |
| `code` | `->` and `!=` stay joined. `liga` off changes no glyph; `calt` off does | "each character is drawn by itself" | "Turn off liga and calt" |
| Optical size | Inter at 18 px: 345.2 px wide; 339.1 with `opsz` 18 | nothing | "A face with an axis opsz takes there this size in pixels" |
| `wrap` | `title` is filled line by line, not balanced | names the result only | "A toolkit without it must break the lines itself" |
| Place in the line | My guess was right; the design's own reader is wrong (finding 2) | nothing | "Half of what the line has over the font's own height goes above, half below; the half may be negative" |

## Findings

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The schema alone lets a reader draw wrong text in silence.** `calt` and `opsz` stand only in `README.md`, and the order to set `wght` is explicit only there. Choice 7 compares "rows in README" with "say nothing" and never lists the third option, the schema's descriptions. Principle 3 makes the schema the source of the documentation, and an editor or a code generator shows the schema, not the README. Fix: put the words above in the descriptions, and let `README.md` keep the Qt numbers. | important | the table above; `axes.py` beside the reader; design, "7. What a program is told" | reproduced | a reader written from the schema alone that gets all four right |
| 2 | **A program that follows `README.md` puts text at the wrong height, so G4 is not met.** The `lineHeight` row says to set the height "as fixed". Qt's `FixedHeight` does not centre the letters in the line as CSS does. Baseline from the top of the box, Qt against browser: `body` 17/20, `title` 58/55, `name` 135/125, `claim.4` untrimmed 135/124. Beside an icon or a rule, a name sits 10 px low. The design's table measures only "Lines apart", which cannot show this. Fix: add the half-leading sentence to the schema and the README, and a baseline column to the trial. | important | `base.qml`, `base.html`, `cmp.py` in the same folder | reproduced, at scale 1 | equal baselines in Qt by the README rows alone |
| 3 | **The `rem` rule fails on this desktop, and the design's own reader avoids it.** `README.md` says to multiply "by the size of the text of the system". `reader.qml` writes `l.value * 16`. Choice 3 says it is "Proved wrong if programs write 16 by hand all the same": its first reader did. With `QT_QPA_PLATFORMTHEME=gtk3`, Qt reports 11 pt at 96 dpi, about 14.7 px. Every window style then shrinks by about 8%, below the signed sizes. The phrase was already in the `medium` rule, where 75 rem would become about 1100 px. The unit is not in question, only its definition. Fix: define `rem` as 16 px times the reader's text scale, in both places, and try the reader with a scale other than 1. | important | `source/reader.qml`, property `px`; `remq.py`; `gsettings get org.gnome.desktop.interface font-name` gives `Ubuntu Sans 11`, scaling 1.0 | reproduced for the font size, inferred for the drawn result on a screen | a browser on this desktop whose default text is 14.7 px |
| 4 | **`trim` and `wrap` were never tried, yet G4 reads as met.** `reader.qml` reads neither, and `reader.html` switches the trim off (`textBox='normal'`). QtQuick `Text` applied neither by itself, so a program must build both. The report's "Not verified" list omits them. The trial also covers one view, in `rem`: no slide, sheet, cover or dark view. Fix: try both members and one `px` view, or list them as not verified and narrow G4. | important | `source/reader.qml`, `source/reader.html`; design, G4 and "Not verified" | verified | a run that shows trimmed and balanced text in Qt |
| 5 | **The README advice can disappear with the tests green.** I removed `calt` from the `ligatures` row and the whole `opsz` sentence: `go test -run Readme ./tokens` still passes. The design admits that no test holds "the advice of `README.md` in Qt", but these are words, which a cheap unit test can hold. Pre-mortem 1 rests on them. Fix: a test that each row, or each schema description, names `opsz`, `wght`, `liga`, `calt`, `tnum` and `pnum` where due. | important | seeded in the scratch copy, `ok … tokens 0.573s`, then restored | reproduced | a test that turns red on that edit |
| 6 | **The state of the ADR contradicts itself.** The design says "ADR 0135 is `PENDING` until then"; the ADR says `Status: Accepted` with `Critique: PENDING`. Fix: word both the same way, and close the critique line after this review. | minor | ADR 0135, "Status" and "Critique"; design, "Independent critique" | verified | a rule that lets an accepted ADR wait for its critique |

**Does it do what was asked?** Yes on content: each view holds its styles with their inks, no substitute names, and space and shape stay out. Against the delegated conditions:
- **Units:** met.
- **Missing face:** met.
- **DTCG taking one of our names:** met, in the ADR.
- **Absence, member by member:** the meaning is there. What the program must do is only partly in the schema (finding 1).

**Runner-up**
- **Choice 7, the option never listed: instructions in the schema.** It travels with the file, a validator's user already has it, and it avoids a second text. Its cost is naming OpenType features in a neutral schema, which already names `wght`, OpenType and Qt.
- **Choice 3, pixels beside `rem`.** The first reader ever written needed a pixel value and made one up. A plain "at 16" value would have been right by default. It still loses, because a program would then ignore enlarged text, but only if `rem` is defined well enough to compute (finding 3).

**Right as it is**
- **Leaving out the substitutes:** Qt, asked for `Inter fallback`, drew Noto Sans and raised no error. I found no strong reason against the user's choice.
- **`Inter Variable`:** `fc-scan` reads that family in both Inter files, and Qt finds it.
- **Letter spacing and ligatures:** I expected "fi" to differ between Qt and the browser under negative spacing. The right edges agree within 1 px.
- **Widths:** with `wght` and `opsz` set, Qt and the browser agree within 1 px in every row I could isolate. My `code` and `proof` rows overlapped a neighbour and are not counted.
- **Tests with increment 1 merged:** `./internal/views`, `./cmd/generate` and `./tokens` pass, `tokens` in 16 s.
- **Size of the change:** 683 lines added and 97 removed, confirmed by `git apply --numstat`.
- **Services:** nothing runs or listens.
- **Security:** no secret, privilege or outside input. The writer refuses unknown members by name.
- **Dependencies and cost:** none is added. The larger file is measured and stated.
- **The name inside Inter's file, held by no test:** stated openly, with its reason and a manual command. Acceptable.
