<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the crit of the dim edge and of the veil, 2026-12-31

A part of `.ai-docs/reports/crits/2026-12-31-dim-disabled-edge-and-veil.md`: the brief and the reply of the visual critic, word for word. The two commits are named there as they stood then, `5bd2f1ab` and `140b9e9a`, before the fixes were folded into each. `<repo>` and `<scratch>` stand for the folders of the machine. Each was started with a few words more: read the brief whole, then do what it says, and reply with the whole answer. The headings of a reply are some levels down.

**One of the decisions that the briefs give as of the user is not:** that a line may have its contrast on one side alone. The user had answered on the other two; that one waits, as ADR 0164.

## Brief

Work from `<repo>/armorer`; read its `CLAUDE.md` first. You judge what is seen of two changes of Armorer, a design system: how a control that does not answer is drawn, and what a page looks like behind an open dialog that stops the work.

**The renders,** in `<scratch>/crit/renders/`, drawn by the pinned browser with the rules the system gives a web page. Look at all of them first, at their size of use:
- `edge-themes-before-scale-1.png` and `-after-`: strips of controls in light, dark and Brand, on the page and on a raised ground: a live button, one that does not answer, the same pair of a text field, the same pair of a chosen mark. The size of use is scale 1; `-scale-2` is the same on a denser screen. `edge-forced-light-…`, `edge-forced-dark-…`: a system that forces its colours. `edge-paper-…`: printed.
- `dialog-light.png`, `dialog-dark.png`, `dialog-brand.png`: a page of 900 × 560 with a dialog open, at scale 1; `-before` with no dialog; `-no-rule` the same dialog without the change, under the browser's own black. `dialog-*-part-in-*`: a section of another theme behind the dialog. `dialog-*-section-in-*`: the dialog opened from inside a section of another theme, which the docs tell a product not to do. `dialog-forced-*`, `dialog-*-on-paper.png` (`no-rule-on-paper` is the print without the change). `dialog-popover.png`: a layer that does not stop the work. The mark of a choice and the page are test pages, not products: judge the edge, the veil and what they do to the page, not the layout of the sample.

**The first look.** Write it before you open anything else than the renders and the bar: for each of the two changes three lines, what it says, to whom, what makes it different. Can you tell at a glance what does not answer? Which layer answers now? Which page is behind?

**The bar:** the creative rubric, "Default design", "Character" and "Gravity and the verdict" of `.ai-docs/crit.md`; `.ai-docs/craft.md`; `.ai-docs/agency.md`; principles 19 to 21 of `.ai-docs/principles.md`; the brief `.ai-docs/reports/briefs/2026-12-23-space-and-shape.md`; the level references in the folder that "Level references" of `.ai-docs/topics/design.md` names: `form-live-radix-playground`, `form-home-linear`, `form-cover-things` for what covers, `form-home-github`, `type-linear-app`, `form-interface-things` for a control.

**Only after the first look** open the rationale: ADRs 0154, 0158 and 0164 in `.ai-docs/decisions/`, then "What covers" and "What does not answer, and what is only read" of `.ai-docs/topics/design/space.md`. The user decided on 2026-12-31 that the edge of what does not answer may have Lc 30 to 40, that a line may have its contrast on one side alone, and that the words behind an open dialog may go under the level Gold: those three are not yours to attack; the values chosen inside them, and what one sees, are. `<scratch>/crit/words.txt` gives the contrast of each word read from the pixels.

**Rules:** no `WebFetch`, no command over two minutes, nothing written in the working tree, no git command that changes anything; never open `.ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives`, never read `../assets/`, never open Figma. Crops and tiles go in `<scratch>/crit/V/`. In what you write, no path of this computer: say `<repo>` and `<scratch>`.

**The question.** Find what is wrong. Each finding with its render and place, and evidence anyone can rerun. Answer in the shape your own definition gives: the first look; each criterion of the creative rubric at a precise place; against the references; the findings V1, V2…, the gravest first, each with gravity, kind, fix, what the fix may cost the character, and how it will be seen; what must survive the fixes. End with what you could not check.

## Reply

- **Given:** the 38 renders, `words.txt`, the bar, the brief, the six references, then ADRs 0154, 0158 and 0164 and the two sections of `space.md`. **Not given:** the author's verdict, or any conclusion to reach. The brief puts three decisions of the user out of bounds, and I left them there. ADR 0158 records the user's yes to the exception; I judge the ceiling of 30 and the alphas as "values chosen inside it".
- **Order, stated plainly:** I opened `CLAUDE.md` first, as the brief says, then the renders. I wrote a short form of the first look before the bar and the ADRs; it is set out in full below. I looked at 11 renders at their own size and at most of the others in montages at scale 1, some of which reached me reduced. Of scale 2 I saw only the "after" of the themes.
- **Tools:** Read, Bash, WebSearch (not used), SubagentHandback.
- **Verdict on what is seen:** ready with fixes. Nothing is blocking. One important finding, V1; the rest are minor.

### First look

**What does not answer** (`edge-themes-after-scale-1.png`)
1. It says "this is here, but not now": the frame breaks into dashes, the ground goes, the word turns grey.
2. It speaks to someone scanning a row of controls. I can tell at a glance in all three themes, on the page and on the raised ground.
3. What makes it different is the dash and the missing ground. The dimmer grey is plain in light. In dark and Brand I had to put before and after together to see it.

**The page behind a dialog** (`dialog-light.png`, `dialog-dark.png`, `dialog-brand.png`)
1. It says "answer this first": one black or white frame at full strength, and everything else goes back into its own paper.
2. It speaks to someone stopped in the middle of work. Which layer answers is clear at once.
3. What makes it different is that nothing darkens and there is no shadow: the page fades into its own colour. Which page is behind is clear in dark and Brand. In light I still know it by its title and table, but its controls and its error have almost gone.

### Creative rubric

| Criterion | Judgment, at a place |
| --- | --- |
| Idea | Holds. "The page goes back into its own colour, one line stays in front" can be repeated after seeing `dialog-dark.png` once. |
| Distinctiveness | Holds for the veil: `dialog-light-no-rule.png` is the default grey of every browser, `dialog-light.png` is not. The dashed control is less common, and many know it as a place to drop a file. |
| Specificity | Good, not complete. A veil of the page's colour could serve another flat system. With the 2 px ink edge and no shadow it belongs to this one. |
| Fit | Holds. It is sober, and the question "Remove Inter?" is the only thing at full strength. |
| Simplicity | Holds. Two means for the dialog (veil, edge), and no shadow or blur. |
| Coherence | Weak between themes: the same rule gives a readable page in dark and a washed one in light (V1). |
| Craft | Edges are whole and on the pixel at scale 1, the dashes of the 24 px mark included. It fails on paper, where the dialog cuts a figure (V2). |

### Against the references

- **What covers.** Above `form-live-radix-playground` (ordinary), which needs a soft shadow while the page stays at full strength. In clarity of the front layer it is at least level with `form-home-linear` (good): the edge here has Lc 96 to 97 on both sides. `form-cover-things` keeps a tonal step between card and surroundings. Here the ground inside and outside is the same (`243 241 244` and `244 241 244`), so all the separation rests on 2 px. That is enough in these renders.
- **A control.** Clearer than `form-home-github` and `type-linear-app` about what can be pressed. `form-interface-things` shows its quiet icons at the foot of the window by tone alone; the dash here says more, and is also louder. Good, not excellent: a row of many disabled controls is not shown.

### Findings

| # | Finding | Gravity | Kind | Seen in | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- | --- | --- |
| V1 | **In light the veil takes away more of the page than in dark, and nothing stops it.** The ceiling is set by the strongest word, the label of a filled button. The quiet things pay: the disabled word, the edges of live controls, the hairlines, the error. The disabled button's edge is nearly gone. A reader asked "Remove Inter?" loses the state of the page the question is about. | important | composition | `dialog-light.png`: "Remove" (x 153 to 250, y 445 to 492), "Any weight", "Compare", "One file does not match". Compare `dialog-dark.png`, same places | Read from the pixels, light and dark: main words 24.6 and 24.4; disabled word 14.5 and 14.9; live edge 11.6 and 11.5; hairline 11.1 and 12.3; error 17.3 and 18.0. Disabled edge: `230 228 231` on `244 241 244`, which APCA clamps to 0 in light, and 7.3 in dark. **By Lc the two themes match; by eye they do not.** By my hand calculation the main words have a luminance ratio of about 1.6:1 in light and 3.5:1 in dark. ADR 0158 itself says "no least is held". | measured; the loss to a reader is inferred | People shown `dialog-light.png` who say, as fast as with the dark one, which button was off and that there was an error |
| V2 | **On paper the dialog cuts a figure in half, and the page no longer recedes.** The top of "386.9" is sliced, and "and what explains them" stops at "explain". The bar says a layer "covers a thing whole, or the page under it recedes"; here neither is true. The docs only say "close it before you print". | minor: documented, and better than the blank page without the rule | composition | `dialog-light-on-paper.png`, x 360 to 395, y 240 to 252; the same in `dialog-dark-on-paper.png` and `dialog-brand-on-paper.png` | `magick dialog-light-on-paper.png -crop 260x60+310+215 +repage -filter point -resize 300% cut.png` | seen | A print in which the dialog covers whole rows, or a reason why the question must be on the sheet |
| V3 | **In dark and Brand the new grey does little of the work.** The step from a live edge is 15 Lc, against 26 in light. At scale 1 the dashes and the lost ground carry the state. On the raised ground a live control has the same ground as what is around it, so only dashes and the grey of the word are left. The state is still told, so this is about the claim, not the use. | minor | execution | `edge-themes-before-scale-1.png` and `-after-`, rows dark and Brand, right half | Dark, page: 49.1 to 34.1. Dark, raised: 47.8 to 32.8. Brand, page: 49.8 to 34.8. Light, page: 58.9 to 32.6. ADR 0154 admits a related point: `neutral.58` and `neutral.60` "look the same" side by side | measured | People who sort live from disabled in dark faster with the new grey, the dashes being equal |
| V4 | **A disabled value looks like a hint.** The ink of a value in a disabled field is that of a placeholder, so "Barlow", chosen and locked, and a hint nobody filled in look alike once the field is off. Older than this change, but it is part of how what does not answer is drawn. | minor | execution | `edge-themes-after-scale-1.png`, disabled "Barlow", beside "Any weight" in `dialog-light-before.png` | Behind the veil "Remove" (disabled) and "Any weight" (hint) have the same peak pixel: `214 212 216` in light, `83 83 89` in dark, `84 83 86` in Brand | measured for the ink; the confusion is inferred, since no render shows a disabled field with a hint | A render of the two disabled fields side by side that people tell apart |
| V5 | **A fault of the sample, not of the system:** on paper "Highlighted words" prints pale grey, because the page does not apply `print-color-adjust: exact`, which `docs/web.md` asks for highlighted words. As evidence, the render shows the system failing where it does not. | minor | execution | `dialog-light-on-paper.png` and `dialog-dark-on-paper.png`, x 51 to 147, y 171 to 185 | Peak pixel `169 168 170` on white, Lc 46.7 | measured; the cause is inferred from the docs | The source of the test page with that line in it |

#### The fixes

| # | Fix | What it may cost the character | How it will be seen |
| --- | --- | --- | --- |
| V1 | Give the veil a floor as well as a ceiling. Draw light at **0.75**, the value first signed, beside 0.79. By my calculation 0.75 gives: page words 28.9, disabled word 17.7, live edge 14.3, filled label 34.3. At 0.79 the same calculation gives 24.1, 14.3, 11.5 and 28.5. This breaks the ceiling of 30 for filled labels and highlights, so the ceiling would have to be **30 for words on the page and 35 for words on a fill**. That moves a number written in ADR 0158, so it goes to the user. If the user keeps 30 for every word, 0.78 is about the weakest veil possible and gains almost nothing: then write the paleness as an accepted open point. | A little of the silence: the filled button behind gets stronger and could pull the eye from the question. At 0.70 it would, with a label at 40.8. | `dialog-light.png` at 0.79 and 0.75 side by side at scale 1, with `dialog-dark.png` beside them; then the contrast of "Remove", "Compare" and the error read again |
| V2 | In the print rule of `docs/web.md`, add `dialog:modal { display: none; }`, so that the sheet holds the page whole. A product whose dialog is the thing to print opts out. | None on screen. The sheet no longer shows that a question was open. | The three `-on-paper` renders again: "386.9" and "explains them" whole |
| V3 | Keep `neutral.60`. Say in `docs/colour.md` that the dashes and the missing ground tell the state, and the grey only quiets it. Do not darken the grey to force a difference: it would near the floor of 30. | None | Read the sentence beside the dark row; render ten disabled controls in a row in dark, before and after |
| V4 | Hide the hint once the field is off: `.field:disabled::placeholder { color: transparent; }`. Whatever is then written in a disabled field is a value. | A disabled empty field says less; its label must carry it | A render with two disabled fields, one with a value and one empty |
| V5 | Add `print-color-adjust: exact` to the highlight of the test page and print again | None | The words in reverse on the sheet, as in Brand |

### Character: what must survive the fixes

- The veil in the colour of the page, never black, and with no blur or shadow.
- The one 2 px edge of ink, whole on all four sides: the only thing at full strength.
- The dash that means "does not answer" and nothing else, with the ground taken away.
- No veil under a layer that does not stop the work: the difference between `dialog-popover.png` and `dialog-light.png` is itself the message.

### Runner-up

- **For the veil: no veil, the edge alone.** `dialog-popover.png` shows that the 2 px of ink already says which layer is in front, at Lc 97. The page stays readable, so the reader can check the row of Inter before answering, and no exception to the contrast of text is needed. It loses because the page then looks as if it still answers. Its case is strongest in light, which is why V1 matters.
- **For the edge: `neutral.58` in dark.** It is a little quieter (31.3 against 34.1 on the page), closer to the wide step that works in light. It loses fairly: the two greys look the same side by side, and 30 has a source where 25 has none.

### Right as it is

- Live and disabled are told apart in light, dark, Brand, both forced palettes and on paper, with no need of colour.
- The edge is inside its limits wherever a theme draws it: 32.6 and 38.6 in light, 34.1 and 32.8 in dark, 34.8 and 32.8 in Brand. My reading of the pixels gives the numbers of ADR 0154.
- The 40.6 on white paper is over the limit by 0.6, is written in the docs, and is not visible as a fault.
- The tick of a disabled choice stays readable at 24 px, scale 1.
- The change does not touch forced colours: before and after look the same in the strips.
- The dialog's edge has the same strength inside and outside in the three themes, 96 to 97.
- The browser's own black is worse: in `dialog-light-no-rule.png` the words behind keep Lc 82.7 and compete with the question.
- A section of another theme behind the dialog recedes too. It stays as a flat grey block, but does not compete with the question.
- The dialog opened from a section of another theme turns the page a heavy grey. It is ugly, yet the front layer stays clear (edge 70 outside, 96 inside), and the docs tell a product not to do it.
- Without the print rule the sheet comes out blank but for the dialog (`dialog-no-rule-on-paper.png`). The rule is needed.
- In forced colours the veil still works: words at 29.0 and 23.0, the dialog whole.

### What I could not check

- **The signed dialog.** `space.md` gives a dialog three outlines, with the ground of the page between them. Every render has one line. How the veil meets the two outer, thinner lines is not seen.
- A disabled filled button. By the rule in `docs/web.md` it loses its fill, so it would look like any other disabled button; no render shows it.
- Ten disabled controls in a row, the case that ADR 0146 starts from.
- A dialog at 390 or 320 px, over a dense page, or over an image or a chart.
- The dialog and the veil at scale 2: they are given at scale 1 only.
- The veil as it comes and goes, real paper, a real theme of forced colours, a poor screen in daylight (where V1 would be worst), and people.
- I computed the alphas of V1; I did not render them.

**To run the numbers again:** `<scratch>/crit/V/run.sh` and `<scratch>/crit/V/alpha.py`, started with `bash` and `python3` from `<scratch>/crit`. They use my own short APCA in `<scratch>/crit/V/apca.py`, whose results match `words.txt` where I compared them (forced colours: 29.0 and 23.0). The computed alphas differ from the browser's pixels by up to about 0.7 Lc, from rounding.
