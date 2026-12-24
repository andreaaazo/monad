<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Critique of the crit of one ink in print, 2026-12-24

The part "Independent critique" of `.ai-docs/reports/crits/2026-12-24-one-ink-in-print.md`: what each critic was asked and answered, word for word.

### Brief A

You are critic A of a crit of what is built, in Armorer, the design system of Monad. Find what is wrong. Each finding with evidence anyone can rerun.

The work: when a web page that uses the style sheet of Armorer is printed, the four state colours (error, warning, success, information) take the ink of the text. Nothing else in the style sheet changed. The renders were made with the pinned browser, Chrome headless shell 159, as real PDFs, then drawn as images. In each pair, the left is the commit before, the right is the change.

The renders, in `/home/andreaaazo/.claude/jobs/6a9e6d5a/tmp/crit2/renders/`:
- `product.png`: the signed sample page of Product, sheet 1 of its print on A4, no grounds, as a browser prints by default. Light. Size of use: A4 at 96 dots an inch, scale 1.
- `product-grey.png`: the same two sheets, in grey.
- `product-scale-2.png`, `product-sheet-2-scale-2.png`: sheets 1 and 2, at scale 2. Judge pixels only in tiles cut at 1:1.
- `evidence.png`, `evidence-grey.png`: the signed sample page of Evidence, sheet 1, the same way.
- `states.png`, `states-grey.png`, `states-scale-2.png`: a bench page, not a design: each state as sign and words, as the edge of a field, and as the ground of a label that asks to be printed; on the page, in a part in a chosen dark, and in a part of Brand (where icons never live).
- `forced.png`: the bench page under forced colours: on the screen on the left, printed on the right, both after the change.
- `slide.png`: a slide of 1920 × 1080 exported as a PDF by the browser, before and after.
- `a4-signed-and-built.png`: a sheet of A4 with the one ink of the signed design on the left, and with the rule as built on the right.
- `transition.png`: words and edges that have a CSS transition on their colour, printed: light before and after, then a chosen dark before and after.
On a screen, every page above was compared before and after in light and in dark: the same pixels.

How to work: look at every render first, and write your first look before you open anything else but your own definition. Then read the bar, in `/home/andreaaazo/Dev/monad/.claude/worktrees/one-ink-in-print/armorer/`: `CLAUDE.md`, `.ai-docs/crit.md` (the creative rubric is yours), `.ai-docs/craft.md`, `.ai-docs/agency.md`, principles 19 to 21 of `.ai-docs/principles.md`, `.ai-docs/topics/icons.md`, `.ai-docs/topics/design.md`, the signed brief `.ai-docs/reports/briefs/2026-12-23-icons.md`, the chosen route `.ai-docs/reports/directions/2026-12-23-icons.md`, the ADRs 0040, 0045, 0048, 0049, 0050, 0053 and 0054 in `.ai-docs/decisions/`, and "Colours in a web page" to the end of "On paper" of `README.md`, which is what a product reads. The level references are in `~/.local/share/armorer/references/`: for signs of state `icons-use-cloudscape`, `icons-use-primer-octicons` and `icons-use-govuk-warning`; for a document page `type-arxiv-page` and `type-nature-page`; for a page that proves `icons-use-nature`. Look at them.
The rationale of the author, to open only after your first look is written: `.ai-docs/reports/designs/2026-12-24-one-ink-in-print.md`, and `.ai-docs/reports/reviews/2026-12-24-implementation-one-ink-in-print.md` with its two images.

Judge: each criterion of the creative rubric, at a precise place of a render; the craft at the size of use; the level against the references; what the change improved and what it worsened, side by side; whether the character held; and whether what `README.md` tells a product matches what the renders show. A choice of the user ("the user decided", "Decided by: user") is no defect: name a better practice if you see one, and mark it "user's decision".

Rules: no web fetch of any kind; nothing written in the working tree; no git command that changes anything; work in a scratch folder of your own under `/home/andreaaazo/.claude/jobs/6a9e6d5a/tmp/crit2/a/`; Python with Pillow is `/home/andreaaazo/.claude/jobs/6a9e6d5a/tmp/venv/bin/python`; no command over a minute; never open the code, tests or data of `apca-w3` or `SAPC-APCA`, copies on this machine included; never read `../assets/`; no Figma; stop no program you did not start.

Return what your definition asks, in English.

### Reply A

- **Given:** the 14 renders, the bar, the level references, and the rationale (design and implementation reports, opened only after the first look). **Not given:** a sheet of real paper, Safari, Firefox renders, or the HTML of the sample pages. The brief gave no verdict to follow. The implementation report says "Everything agreed is done", and I gave that no weight. I read the CSS block for print, not the Go code or the tests.
- **Tools:** Read, Bash, WebSearch (not used), SubagentHandback.
- **First look, written before the bar and the rationale:**
  1. It says that on paper the state is carried by the sign and the words, no longer by a tint.
  2. It speaks to someone reading a printed Monad page, often from a grey printer.
  3. What sets it apart is the solid octagon for error against three open signs. The cost is that error no longer stands out by colour, and warning, success and information weigh the same.

Measures come from Pillow on the given files. My script is `/home/andreaaazo/.claude/jobs/6a9e6d5a/tmp/crit2/a/m.py`; run it from the renders folder.

| # | Finding | Gravity | Kind | Seen in | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | **The PDF of a slide loses its state colours, and nothing a product reads says so.** ADR 0054 (Decided by: user) says a slide's PDF keeps them. The ADR knowingly leaves the cure to the increment that brings `slide`, so the deferral is no defect. The silence is. `README.md`, "On paper", speaks only of paper, but the rule reaches every PDF a browser makes. Whoever exports a deck or saves a page as PDF finds the red and green gone. **Fix:** add to "On paper": "A PDF that a browser makes is a print too, that of a slide included: its states take the ink of the text. To keep their colours, set the four roles again on `:root`, inside `@media print`, with their values on a screen." Show the four `light-dark(…)` lines, and say in the changelog that a PDF counts as a print. **How the fix will be seen:** export the slide with that snippet; its left and right halves match. | important | execution (words) | `slide.png`, right half, rows Formats, Licences, Locks, Unit tests | Darkest pixel of "Failed: one file has no licence": (138,66,59) before, (21,22,28) after. "Passed": (55,96,64) before, (21,22,28) after. `grep -niE 'slide\|pdf\|cover' README.md CHANGELOG.md` finds one line, about a Brand cover | loss: measured; silence: seen; the snippet: inferred from the cascade, not tried | A line in `README.md` or `CHANGELOG.md` that says a PDF, or a slide, takes one ink |
| 2 | **`README.md` warns about an edge alone, but not about a ground, a dot or a bar alone.** The four labels print as one identical block. They survive only because each holds its own word. A product with a coloured status dot, or a bar by state, that keeps its ground with `print-color-adjust: exact` (which the bullet above tells it to use) prints four identical marks. **Fix:** replace "An edge alone no longer says it: put the sign and the words beside the field" with "An edge, a dot or a ground alone no longer says it: put the sign and the words beside it." **How the fix will be seen:** by reading; the bench already shows the four identical blocks. | minor | execution (words) | `states.png`, right half, third column, on the page and in the chosen dark | Label grounds before: (138,66,59), (103,82,45), (55,96,64), (21,22,28). After: (21,22,28) four times. The four state edges are also one value after, (46,47,52) | measured | A sentence in `README.md` that covers a state shown by a fill |
| 3 | **Quiet states get louder than the content they comment on.** At weight 500, in the full ink, "The result of Boot is copied." and "Same processor as Boot." now print stronger than the 400 description above them. On screen the tint offset that weight. ADR 0048 itself says a state word on a sheet "needs no heavier weight". The brief wants a sign "as quiet as its word", and only the error to call. **Fix, for the type foundations and not this change:** on a sheet, success, warning and information at the weight of the text, error at 500. It improves the rank of the error. It may worsen the match with the signed A4 sheet, which uses 500. | preference | composition | `product-grey.png`, right half, the message under the header and the rows Audio and Disks | Sum of ink in the same box: success words 635 to 842 (+33%), warning words 1211 to 1642 (+36%), plain description unchanged at 1300 | measured; the effect on reading is inferred | The type foundations keeping 500 on a sheet after a side-by-side at 400 |
| 4 | **In a colour print, error is found more slowly than before.** This is the user's decision (ADRs 0048 and 0050), so no defect. In the "after" half only the 18 px octagon separates "Not loaded" from "A newer run exists". Before, two red lines did. The heaviest mark on the sheet is now the frame of Disks, a row with no error. **Better practice, if it is ever reopened:** give the error row a second cue without colour, such as the word "Error:" first, as `icons-use-govuk-warning` lets sign and bold sentence weigh together. | preference, user's decision | concept | `product.png`, row Memory, left against right; the same image blurred by 4 px | Blurred, the red lines on the left are found at once; on the right only the dark dot remains | seen | A reader who finds the failed row as fast on the right half |
| 5 | **The Product sample does not follow the README's own advice for print, so it proves only the states.** The primary button prints a pale label in a dark frame, and the chosen run, Boot, prints an empty ring. `README.md` says both a filled button and a mark need `print-color-adjust: exact`. This was there before the change and is the same in both halves. **Fix:** in the bench copy of the page, add that property to the filled button and to the node, and render it again. The signed page stays as it is. | minor, not caused by this change | execution (evidence) | `product-sheet-2-scale-2.png`, "Compare the run"; `product.png`, the ring of Boot | Darkest pixel of the label: (169,168,170) in both halves | measured; the missing property is inferred, since I did not have the page's source | The source of the page showing the property, or showing that the button is disabled |

**The creative rubric**

| Criterion | Judgment | Place |
| --- | --- | --- |
| Idea | Holds. "Only what stops you is solid" can be repeated, and in one ink it does all the work | `states-grey.png`, right half, first row against the next three |
| Distinctiveness | Ordinary, as ADR 0045 accepts. The outlines could be any product's; the one solid sign is the only trait of its own | `a4-signed-and-built.png`, column Result |
| Specificity | The rule would hold for any brand that prints. It is a rule of use, not of character, and that is fine | `evidence.png`, "What this does not say" |
| Fit | Good. An Evidence page in one ink reads as sober proof | `evidence.png`, right half |
| Simplicity | Better than before: four inks fewer, nothing added | `product.png`, right half |
| Coherence | Better on paper. Information already had the ink of the text; now the four agree | `evidence.png`, the warning and the information |
| Craft | Holds at the size of use. The cross in the octagon stays open at scale 1, and the four outlines stay apart at scale 2 | `product.png`, Memory; tiles at 1:1 of `states-scale-2.png` |

**Against the level references**
- **Signs of state:** above `icons-use-cloudscape`, whose two banners share one circle and need their colour. It matches `icons-use-primer-octicons` in placing a sign beside its sentence, and no longer needs a tint to do it. It stays behind `icons-use-govuk-warning`, where a sign about twice as large and a bold sentence make one mass.
- **Document page:** the change moves the state lines towards the plain text of `type-arxiv-page` and `type-nature-page`. Both references keep colour for figures and links. The change neither raises nor lowers the page's level elsewhere.
- **A page that proves:** as in `icons-use-nature`, each action keeps its word beside its icon.

**What improved and what worsened**
- **Improved, in grey:** the darkest pixel of the error words goes from 47 to 0, that of the plain text. The error sign carries 168 of ink against 81 to 88 for the other three; before, it had 121 against 60 to 85. So the error is now first by ink, by about two to one.
- **Worsened:** finding a state by hue in a colour print (4), a state shown by an edge or a fill alone (2), and the PDF of a slide (1).

- **Character:** one solid octagon among three open signs, each before a sentence that says the state in words. It held, and is stronger in one ink. No fix may make a second sign solid, or bring a tint back to a sheet.
- **Runner-up:** keep the colours of the screen in print. A print then agrees with its page, a slide's PDF needs no exception, and a reader with a colour printer finds the failed row at once. In grey nothing is truly lost, since outline and words remain; only the rank is wrong. It falls on that rank: on a grey print the error was lighter than the description above it. It would win if most Monad prints were PDFs read on a screen, which nobody has measured.
- **Right as it is:**
  - The sheet as built equals the signed A4 sheet: no pixel differs between the halves of `a4-signed-and-built.png`.
  - Only the states moved: in `product.png` and `evidence.png` the differing pixels fall within the block of the state lines, and all else looks the same.
  - A part in a chosen dark prints as the page does, in dark ink on white (`states.png`).
  - Brand keeps its black, and its states take its own pale ink, not the dark one (`states.png`).
  - Forced colours do not change the print: the right side of `forced.png` shows the same inks as `states.png`.
  - A CSS transition on the colour does not freeze the old tint in the PDF (`transition.png`, second and fourth panels).
  - `README.md` is true on the edge: error, warning, success and information edges print alike, and all are darker than a field at rest, 46 against 143 in the red channel.
  - `README.md` is true on the reason it gives: in grey the coloured states were lighter than the words around them.
  - The blue rules stay blue on paper. `README.md` promises one ink for the states alone, so this contradicts nothing.
  - No meaning is left to colour alone on the two signed pages: every state there has its sign and its sentence.

### Brief B

You are critic B of a crit of what is built, in Armorer, the design system of Monad. Find what is wrong. Each finding with evidence anyone can rerun.

The work: the commit `7706f22` in the worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/one-ink-in-print` (read it with `git show 7706f22`, `git diff 0179696 7706f22 -- armorer`). When a web page that uses the style sheet is printed, the four state colours take the ink of the text; the token document gets a third choice, `medium`, `wide` or `sheet`. The module is in `armorer/` of that worktree: every path below is inside it.

Read first: `CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/crit.md` (the system rubric, "Design QA of what is built" and "Gravity and the verdict" are yours), `.claude/skills/revisiona/checklist.md`, `.ai-docs/topics/icons.md`, `.ai-docs/topics/design.md` ("What is supported" above all), the ADRs 0011, 0018, 0040, 0048, 0050, 0053 and 0054 in `.ai-docs/decisions/`. Then the docs of the paths, `.ai-docs/code/tokens.md` and `.ai-docs/code/internal/css.md`: write what they say the change does, then find where the code, the sheet or the pages do otherwise. The signed form is in `.ai-docs/reports/systems/2026-12-24-icon-foundations-2.md`, with its `source/print.css`.

The renders, made with the pinned browser, are in `/home/andreaaazo/.claude/jobs/6a9e6d5a/tmp/crit2/renders/`; in each pair the left is the commit before, the right is the change:
- `product.png`, `product-grey.png`, `evidence.png`, `evidence-grey.png`: the two signed sample pages printed on A4 with no grounds, at 96 dots an inch;
- `states.png`, `states-grey.png`: a bench page: each state as sign and words, as an edge, as the ground of a label; on the page, in a chosen dark, in Brand;
- `forced.png`: that page under forced colours, on the screen and printed, after the change;
- `slide.png`: a slide exported as a PDF; `a4-signed-and-built.png`: the signed sheet and the built one; `transition.png`: colours with a transition, printed.
The script that made them is `/home/andreaaazo/.claude/jobs/6a9e6d5a/tmp/crit2/render.py`, its output `crit.txt` beside it.
The rationale of the author, to open only after you have looked at the renders and written what you see: `.ai-docs/reports/designs/2026-12-24-one-ink-in-print.md`, `.ai-docs/reports/reviews/2026-12-24-implementation-one-ink-in-print.md`.

Judge: each row of the system rubric, PASS, FAIL, NOT SEEN with what would show it, or NOT APPLICABLE; the fidelity of the built sheet to the signed form, token by token and state by state; the tokens, their names, descriptions and changelog line; the tests, whether each proof of accessibility runs, and what no test sees; what a person who builds a page on this sheet meets and `README.md` does not tell, tried on real pages of your own in the pinned browser; what each supported medium of `.ai-docs/topics/design.md` gets. A choice of the user ("the user decided", "Decided by: user") is no defect: name a better practice if you see one, and mark it "user's decision".

Rules: no web fetch of any kind; nothing written in the working tree, and no git command that changes anything; work in a scratch folder of your own under `/home/andreaaazo/.claude/jobs/6a9e6d5a/tmp/crit2/b/`; the pinned browser is what `mise which chrome-headless-shell` gives inside `armorer/`; a small driver of it, with an example of its use, is `/home/andreaaazo/.claude/jobs/6a9e6d5a/tmp/crit2/pipe.py` and `trans.py`; Python with Pillow is `/home/andreaaazo/.claude/jobs/6a9e6d5a/tmp/venv/bin/python`; no long test, no command over a minute; never open the code, tests or data of `apca-w3` or `SAPC-APCA`, copies on this machine included; never read `../assets/`; no Figma; stop no program you did not start.

Return what your definition asks, in English, with a letter B before each number, and after the table one line for each row of the system rubric.

### Reply B

- Given: commit `7706f22`, the bar, the ADRs, the signed form, the renders, and the author's design and implementation reports. I opened the two reports after looking at the renders. Not given: a sheet of real paper, Safari, forced colours on Windows. I left the Firefox trial alone. No verdict was pressed on me.
- Tools: Read, Bash, WebSearch (not used, as the brief forbids the web), SubagentHandback.

**First look, before the rationale.** The printed page reads as one voice. The sign and the words carry the state, and in grey the error no longer sinks under its neighbours. The solid octagon is the only thing that lifts a failed row. Three things look lost: four edges are the same, four label grounds are the same, and the slide PDF lost its colours.

My trials are in `/home/andreaaazo/.claude/jobs/6a9e6d5a/tmp/crit2/b/`: `page.html`, `run.py`, and `j.png`, which shows print before, screen after, print after. Rerun them with `<venv python> run.py <pinned browser>`. Mutations ran in the copy `b/mut/`. The working tree is untouched.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| B1 | **The PDF of a slide loses its state colours, and nothing a product reads says so.** Slides of 1920 × 1080 are a supported medium, and ADR 0054 (user's decision) says their PDF keeps the colours. The sheet does the opposite. This is known internally (`css.md`, `icons.md`), but `README.md` speaks only of "paper". `CHANGELOG.md` says the sheet chooses `sheet` "by itself as a page prints", with no word that every PDF export counts. There is also no way back through a role: under print all four properties become `var(--color-text-primary)`, so a deck must copy the OKLCH literals, once for the page and once for Brand. `.claude/skills/revisiona/checklist.md`, "Design system", asks that an accepted limit be written in the doc its user reads, in the same change. The design review of this work added that line. **Kind:** execution. **Fix:** add to "On paper": "A browser makes every PDF by printing, so a slide exported as a PDF gets the same ink. To keep its colours, set the four states yourself inside `@media print`, on `:root` and on a Brand section, until the sheet has slides." Say the same in the changelog line. **Seen by:** a slide PDF made with that recipe, beside its screen. | important | `renders/slide.png`; `crit.txt`: "slide PDF … coloured pixels 10772 and 5810"; `grep -n -i "pdf\|slide" README.md CHANGELOG.md` finds nothing; `tokens/generated/armorer.css`, the `@media print` block | reproduced (the recipe itself is inferred from "prints as you set it", which the browser test holds on `:root`) | a line for the product on PDFs or slides, or a role that still holds the screen colour in print |
| B2 | **`README.md` warns about an edge only, but fills, dots and lines merge too.** A bar of passed, warned and failed runs prints as one solid black bar with no boundary. The dots of a legend and the two lines of a chart become the same. The same section tells the product to give "a bar" `print-color-adjust: exact`, which produces exactly this black bar. The words beside it cannot restore a boundary between touching segments. The design planned the wider sentence, "one shown by its colour alone is lost"; what shipped is narrower. Colour alone already breaks principle 21 on screen, so the rule is right and the warning is short. **Kind:** execution. **Fix:** "An edge, a dot, a bar or a line alone no longer says it: put the sign and the words beside it, and a gap between two fills that touch." **Seen by:** row 1 of my page with a gap and labels, printed. | important | `b/j.png`, rows 1 to 3. Printed pixels of the three segments: before `(55,96,64) (103,82,45) (138,66,59)`, after `(21,22,28)` three times. `README.md`, "On paper"; design report, "Plan", the `README.md` row | reproduced | a line of `README.md` that covers fills and marks |
| B3 | **"A state colour that you set yourself prints as you set it" hides a trap for a dark value.** A product that writes `[data-theme=dark] { --color-state-error: #ffc9c2 }`, the natural way to theme its own error, prints that pale colour on white, because the attribute still matches on paper. The text around it goes to light ink. The print was the same before this commit, but the sentence is new, and "A dark theme prints in the colours of the light one" is false for that value. **Fix:** "Write a colour of your own as `light-dark(…, …)`: one set under `[data-theme="dark"]` alone prints pale." | minor | `b/j.png`, row 7: printed `(171,135,130)` on white, after the browser's own darkening. Lc 59.4 with `internal/contrast`, where the design holds body text to Lc 75 | reproduced | a line of `README.md` on how to theme one's own state colour |
| B4 | **Whoever reads the tokens without the sheet is not told about `medium`, nor that a dark `sheet` is not for paper.** "Foundations" of `README.md` still says a role has a value "in light, in dark and in Brand". An A4 page built from the document with `theme: dark, medium: sheet` gets the pale ink of dark. ADR 0040 says dark prints light. Only `.ai-docs/code/tokens.md` says these two views are never printed. **Fix:** name `medium` in "Foundations", and say in its description that on paper outside Brand the theme is light. | minor | `README.md:36-37`; `tokens/armorer.resolver.json`, description of `medium`; the ink of dark is `oklch(0.95 …)`, about Lc 7.6 on white | verified for the texts, inferred for the consumer, since none exists | a public text that says it |
| B5 | **The table of what is supported is out of line.** In `.ai-docs/topics/design.md`, "Themes and modes" lists what is "In the tokens: the modifier `theme` … and the modifier `context`" and stops there. `medium` is missing, and so is the rule that the states print in one ink, though the same row states the print rules of dark and Brand. The commit edited this file elsewhere. | minor | `grep -n medium .ai-docs/topics/design.md` finds only lines 197, 199 and 282, none in "What is supported" | verified | the modifier named in that table |
| B6 | **The advice for a part with its own ink is prose, so no test holds it.** The other README rules a product copies are CSS blocks that the browser test reads and draws. This one matters most when missed: on a navy part the error goes from Lc -12 to Lc 0 on paper. The advice works when followed. The gap is admitted in `.ai-docs/code/tokens.md`. **Fix:** give it as a block, `@media print { .part { --color-state-error: var(--color-text-primary); … } }`, and let the browser test read it. | minor | `b/j.png`, row 4 (words gone) and row 5 (cured); error against ground `(16,42,107)`: Lc -12.2 before, 0 after | reproduced | a test that prints such a part |
| B7 | **The words of `medium` do not read well.** "a window, or a sheet, as a web page is once printed" has to be read twice. **Fix:** "What the view is read on: `wide`, a window; or `sheet`, a page of A4 or a web page that is printed, where every state takes the ink of the text." | minor | `tokens/armorer.resolver.json`, `medium.description` | verified | none, a matter of words |

- **User's decision, no defect:** one ink also removes colour from colour printers and from an A4 PDF read on a screen, where it still helped (ADRs 0048 and 0050). The practice I would weigh against it is a darker state colour on paper, of near-ink lightness, that keeps its hue.
- **Runner-up:** the strongest case is for the four names in `cmd/generate`, with no `medium` yet. It is about 60 lines less by the author's estimate and publishes no name. It would also not call every print a `sheet`, which ADR 0054 already contradicts for slides. It loses because an A4 page made from the tokens would not see the rule, and because the 12 views are now compared as data.

**Right as it is:**
- The built rule equals the signed `print.css` in selectors, layer and values; only the order of the lines differs. The signed A4 and the built one have the same pixels (`crit.txt`).
- On screen nothing changed: same pixels for all pages, light, dark and forced.
- In grey the error, warning and success no longer print lighter than the text, on both sample pages and in Brand.
- A chosen dark, Brand, forced colours on paper and colours with a transition all print in one ink.
- The tests run. In my copy `./tokens`, `./internal/css` and `./cmd/...` pass, the browser included. I seeded three faults in the generated sheet: without Brand, on every section, under a narrower `@media`. Each was caught by the browser test, the last by `TestSheetSetsNothingElse` too.
- The names `medium`, `wide` and `sheet` follow ADR 0053. The four descriptions keep what the light ones promise and name the ink. The changelog names the choice, its default and its effect.
- "Confirmation: None yet" in ADRs 0048, 0050 and 0053 looks stale, but the implementation report gives the rule that keeps it, so it is no finding.
- The pale label of a state ground without `exact` prints the same before and after, and `README.md` already covers it.

**The system rubric:**
- Fidelity: PASS for a printed page and a sheet of A4, token by token and state by state. For the PDF of a slide the sheet differs from ADR 0054: a known and deferred difference, but not told to the product (B1).
- Completeness: PASS for the four states in light, dark, Brand and forced colours, at scale 1 and 2, with one density. NOT SEEN: real paper, Safari, Windows; a printed sheet and a render on each would show it. No component exists yet.
- Generativity: FAIL. A slide that keeps its state colours cannot be made from the roles; it needs copied literals (B1). A chart that uses the states needs a rule nobody has written (B2).
- Accessibility: PASS for the tokens. The contrast of the 12 views and the 30 roles on paper, forced colours included, are proved by tests that run. NOT SEEN: that each state on a real page has its sign and words, which needs the first component and its test.
- Behaviour: NOT APPLICABLE to keyboard, pointer, focus and motion, which paper does not have. A wrapped sentence and a second sheet print right (`product.png`, `product-sheet-2-scale-2.png`).
- Words: FAIL, lightly: `README.md` and the changelog leave out the PDF, the fills and the dark value (B1 to B3), and one description reads badly (B7).

**Verdict:** ready with fixes. Nothing is blocking. B1 and B2 are important, and each is cured by one or two sentences in `README.md`.

### Verdicts

In brackets, the number of the finding in the report.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 (1) | Accepted | the pixels read again: the same values; `grep -niE 'slide\|pdf\|cover'` finds only a Brand cover and "coverage"; its rule, which A did not try, gives back the slide of before, pixel for pixel | `held:` `.claude/skills/revisiona/checklist.md`, "Design system": a limit that a design accepts is written in the doc its user reads, in the same change |
| A2 (2) | Accepted | `marks.png`: four dots, one colour | with B2 |
| A3 | Accepted, as a preference | ink summed again: 635 to 842 and 1095 to 1485, the description unchanged. It goes to the type foundations, which the signed system told | none owed |
| A4 | Accepted; the user's decision | seen in `product.png` | none owed |
| A5 (7) | Accepted; not of this change | the sample page has no `print-color-adjust` | none owed |
| B1 (1) | Accepted | as A1. In Brand too, one block with the four lines of `:root` is enough: `light-dark()` takes the dark value there. So no value is copied twice, as B feared | as A1 |
| B2 (2) | Accepted | `run.py` of B run again: the same picture; `marks.png`, with and without the fix | `held:` `.claude/skills/implementa/SKILL.md`, "complete": the plan of the design said "one shown by its colour alone is lost", and what was written names an edge |
| B3 (3) | Accepted | printed again: `(171,135,130)` on white, Lc 59.4; cured with `light-dark()` | none owed |
| B4 (5) | Accepted | the two texts read; the pale ink on white is Lc 0, not the 7.6 of the reply | none owed |
| B5 | Accepted, mended in this run | the row of `.ai-docs/topics/design.md` had no `medium` | none owed |
| B6 (4) | Accepted | Lc −12.2 before, 0 after; cured by the rule | none owed |
| B7 (6) | Accepted | the sentence, read | none owed |

### Rebuttal

None: no finding was rejected.
