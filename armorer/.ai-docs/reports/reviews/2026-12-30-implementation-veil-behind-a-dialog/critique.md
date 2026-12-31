<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the implementation of the veil behind a dialog, 2026-12-30

A part of `.ai-docs/reports/reviews/2026-12-30-implementation-veil-behind-a-dialog.md`: the brief and the
reply of the two critics and of the mutation trial, word for word, but for the paths of the machine, which
are `<repo>` and `<scratch>`, and for the headings of the last, one level down. Each was started with a
few words more: read the brief whole, then do what it says; to the critics, that another reads the other
half at the same time.

The two critics read the change as it was before their findings: `dialog::backdrop`, dark at 0.57, no rule
for paper, no ADR 0158.

## Brief

You read a change of Armorer, the design system in `armorer/` of this repository, before it is committed. Work from `<repo>/armorer`. Read its `CLAUDE.md` first, then the bar.

**The work, whole**
- The change stands in the working tree, not committed, and is still: `git diff` there, or `<scratch>/veil/change.patch`. It is three token files, what is generated from them, a rule and three notes of `docs/web.md`, `CHANGELOG.md`, a sentence of `cmd/generate`, the tests, and the docs and two ADRs in `.ai-docs/`.
- What was agreed: piece 5 of the "Plan" of `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3.md`, the veil behind a dialog, `color.surface.veil`. **Nobody read a design of this piece before: it went straight to code, so its shape is yours to attack too,** as you would a design: the role and its name, a colour written by hand three times and held to the page by a test, the rule in `docs/web.md`, where the limit lives, the options not weighed.
- Four choices were taken on the way by the session that answers for the user, on the user's delegation; the user signed none of them, so you may attack them: a rule for `dialog::backdrop` in `docs/web.md`, with a sentence on the theme of the page; a test that holds Lc 30; the three colours by hand, held to the page by the signed table; and values stronger than the signed ones (0.79 in light and 0.57 in dark, where the design said 0.75 and 0.55), since the label of a filled button and highlighted words passed Lc 30. Brand stays at 0.55.
- The renders, 900 × 560 at scale 1, one PNG for each case, in `<scratch>/veil/final`: `light`, `dark`, `brand`; the same with `-before` (no dialog) and `-no-rule` (a page without the rule); `dark-section-in-light`, `light-section-in-dark`, `brand-section-in-light` (the dialog inside a section of another theme or context); `forced-light`, `forced-dark`; and on paper `light-on-paper.pdf` and the like. `<scratch>/veil/render.mjs` makes them from the real files, and `<scratch>/veil/px.txt` holds the Lc read from their pixels.

**The bar**
- `.ai-docs/principles.md`, whole; `README.md`, "Design characteristics"; of `.claude/skills/revisiona/checklist.md`, "Scale of gravity" and your half of the sections, by its table "The two halves": **the first (A) or second (B) half**;
- the ADRs in force of the area, by `.ai-docs/decisions/README.md`: 0143 and 0151 first, then 0006, 0023, 0038, 0135, 0141;
- the docs of the paths it changes: `.ai-docs/code/tokens.md`, `.ai-docs/code/tokens/{tests,rules,unheld}.md`, `.ai-docs/code/internal/{css,dtcg,roles,views}.md`, `.ai-docs/code/docs.md`, `.ai-docs/topics/design/{space,motion}.md`. Read the doc of each path first, write what it says the change does, then find where the code does otherwise.

**The question**
Find what is wrong. Each finding with evidence anyone can rerun. Does it do what was agreed, no less and no more? Read every new line of the docs, of `docs/web.md` and of the changelog against the code and the renders; look for a line anywhere in `armorer/` that the change makes false and does not touch; and for a value, a condition or a message that no test holds and no doc names as unheld.

**Rules, by words**
- No `WebFetch`. No test or command longer than two minutes. Nothing written in the working tree, and no git command that changes anything.
- Never open `.ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives`, never read `../assets/`.
- To try something, work in `<scratch>/critA (or critB)/` alone, a folder of yours: `cp -r <scratch>/base <scratch>/critA (or critB)/` gives you the module with the change in it, without `.ai-docs/`, with beside it the one file of another project that a test reads. The other folders of `<scratch>` belong to the author.
- The machine is very busy: run few tests, named with `-run`, one at a time, always by `<scratch>/tt.sh <absolute folder of the copy>/armorer <arguments of go test>`, as `<scratch>/tt.sh <scratch>/critA (or critB)/base/armorer ./tokens/ -run TestEveryWordBehindADialogRecedes`. After a change to a token file, `<scratch>/veil/gt.sh <absolute folder of the copy>/armorer scripts/generate` writes the generated files again. In a copy, `TestTheRepositoryHoldsNoOtherFont` fails only because the copy is no git repository.
- In what you write, no path of this computer: say `<repo>` and `<scratch>`.

Answer in the shape your own definition gives, the worst first. Say for each finding what would settle it. End with what you checked and found right, in a few lines, and what you could not check.

## Reply A

- **Given:** the uncommitted change (I read the working tree), the renders, `px.txt`, `render.mjs`, and the bar, first half of the checklist. **Not given:** a design of piece 5, since none exists, or a yes of the user on the four choices.
- **Not read whole:** `code/internal/{css,dtcg,views}.md`, `tests.md`, `unheld.md`. I read the changed parts and what I searched for. Of ADRs 0023, 0038, 0135 and 0141 I read only the lines on the choice. The brief states no verdict of the author.
- **Tools:** Read, Bash, WebSearch (not used), SubagentHandback.

No finding is blocking on its own. Findings 1 to 4 are important and each has a fix. Finding 3 also needs an answer from the user.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **A page printed with a dialog open loses all its content, and the change documents this instead of mending it.** `docs/web.md` says the page "comes out blank behind it (…) the browser paints any veil white, its own too", as if nothing could be done. One rule mends it: `@media print { dialog::backdrop { background-color: transparent; } }`. Chrome whitens a ground that exists and leaves a transparent one alone. The option is weighed nowhere. The rule given to copy therefore fails on the medium as it comes by default, which the checklist, "Design system", asks to try. | important | I added that rule to the page of `render.mjs` and printed with no grounds in the pinned Chrome 159.0.8154.112. In light, dark and Brand the whole page prints, with the dialog over it. Without the rule only the dialog prints. `<scratch>/critA/r.mjs`; `<scratch>/critA/out/fix-{light,dark,brand}-on-paper.pdf` against `base-light-on-paper.pdf`; side by side in `out/sheet.png`. | reproduced | A print where the transparent rule still gives a blank page. **Settled by:** the rule in "On paper", its row in `TestTheRulesOfTheWebPageHoldUnderTheseConditionsAlone` and in the browser test, and the "blank" sentence removed. |
| 2 | **"Every word behind it at Lc 30 or less" is false on a supported page that follows the advice of `docs/web.md`.** Take a dark page with a `data-theme="light"` section, and the dialog in the theme of the page, as told. The light section behind the veil turns mid grey and its words stay dark and readable: 32.1 on a field, and about 30 on the page (29.9 by plain sum; the same pixels as the author's 30.2). `space.md` gives 32.1 only for the opposite case, a dialog in a dark section of a light page, and presents the advice as the cure. The test mixes each view with its own veil alone, so it cannot see this. `unheld.md` does not name it. | important | Render `<scratch>/critA/out/light-part-in-dark-page.png`: words `[19 20 26]` on `[115 115 119]`, field on `[119 119 124]`. These are the pixels that `px.txt` gives as 30.2 and 32.1 for `dark-section-in-light`. Computed by `TestCrit` in `<scratch>/critA/base/armorer/tokens/crit_test.go`: 32.1 for primary on raised. The false sentences: `space.md`, "The veil"; `tests.md`, "Every word behind a dialog has Lc 30 or less". | reproduced | A line that says sections of another theme are out of the limit, or that they are unsupported. `docs/web.md`, "Colours", allows them. **Settled by:** the test crossing each veil with the views a section may have, and a dark alpha that passes; or the limit written in `docs/web.md`, `space.md` and `unheld.md`. |
| 3 | **The veil contradicts a decision of the user, and nobody says so.** ADR 0006, decided by the user, takes ARC Gold for "all text, disabled, placeholder and logos", with Lc 45 for shapes and no exception. Under the veil secondary text has 18.9 in light, a placeholder 15.5, disabled text 14.3, the error 17.2, and lines about 11. `space.md`, "Open points", stops the edge of a disabled control at 32.6 for this same reason ("The two contradict each other, and neither changes before the answer"). Here the values were made stronger and the question was not put. `docs/colour.md`, "Contrast", still tells the public that a text has what Gold asks. No public page says that what is behind a dialog is exempt, or that 30 is the aim. | important | `TestCrit`, veil of light over light. `docs/colour.md`, "Contrast". `grep -niE 'veil\|dialog' docs/colour.md` finds only the lines on edges. ADR 0006, "Options" and "Decision". The open point in `space.md`, "For the user: may the edge of what does not answer be under Lc 45?". | verified for the texts, reproduced for the numbers | A decision of the user, or a line of the pinned drafts, that exempts text a modal dialog makes inert. I did not read the drafts. **Settled by:** an open point for the user in `space.md`, and one sentence in `docs/colour.md`, "Contrast". |
| 4 | **The sentence on sections in `docs/web.md` is false for two of the cases it names.** "The veil takes the theme and the context of its dialog (…) from inside a section with another, it turns the whole page grey." A Product section in an Evidence page has the same veil and nothing changes. A Brand section in a dark page darkens the ground and does not turn it grey. Only light against dark does it. As written, a product must move every dialog out of a `data-context="product"` section for no reason. The sentence also misses the real trap, finding 2. | important (a doc outside `.ai-docs/`) | `<scratch>/critA/out/product-section-in-evidence.png` has the pixels of `light`: `[196 194 198]` on `[244 241 244]`. In `brand-section-in-dark.png` the ground is about `[10 10 14]`. The author rendered only `dark-section-in-light`, `light-section-in-dark` and `brand-section-in-light`. | reproduced | A render of either case that is grey. **Settled by:** "from inside a dark or a Brand section of a light page, or a light section of a dark one, it turns the page grey". |
| 5 | **Three lines of the docs become false and are not touched.** `tokens.md` says of the theme files "the roles, each an alias of a primitive": the veil is a literal. It says of `context/brand.tokens.json` "the two roles that Brand changes": there are three now, `mark.ring`, `surface.page` and `surface.veil`. `unheld.md` says "the words of the two roles of Brand": three again. The doc of the changed path is not in the diff at all, and it is the first one the next session reads. | minor | `.ai-docs/code/tokens.md:26` and `:27`; `.ai-docs/code/tokens/unheld.md:43`; `tokens/context/brand.tokens.json`; `git diff --stat` has no `tokens.md`. | verified | None. **Settled by:** the three lines corrected. |
| 6 | **The outer lines of a dialog miss Lc 45 over a veiled filled button, and the lists of misses leave them out.** `color.border.structure` against that fill has 30.2 in light, 24.2 in dark and 26.2 in Brand. `docs/colour.md` lists the lines that miss on one side, and the open point of `space.md` tells the user "Three lines miss it". `motion.md` was rewritten to say "No rule measures them where they cross a filled button", with no number and no link to that question. | minor (no dialog is built) | `TestCrit`, "DIALOG outer line on veiled color.action.primary". `docs/colour.md`, "Contrast". `space.md`, "may a line have its Lc 45 on one side alone?". | reproduced (computed, not drawn) | A design where the outer lines never cross ink. **Settled by:** the three numbers in `motion.md`, and the line added to the question for the user. |
| 7 | **The colour of the page is copied by hand three times, and no alternative is written down.** Principle 9 says a derived value is computed, never copied. The signed table catches a drift, so this is safe today. But a change of the page needs hand edits in the theme file and in the veil. The reason given, "an alias carries no alpha", explains the format, not the choice. See "Runner-up". | minor | `tokens/theme/{light,dark}.tokens.json` and `context/brand.tokens.json`, `veil`; `.ai-docs/code/tokens/rules.md`; plan, piece 5, "a colour by hand", with no option beside it. | verified | A record that weighs a derived form. **Settled by:** two lines in `rules.md` with the options and the criterion each loses on. |
| 8 | **The limit of 30 is a literal in a test, while every other contrast limit is data.** `contrast.json` and `constraints.json` hold the rest, each with its `why`. `tests.md` says the 30 "stands in no file of data" and gives no reason (principle 12). | minor | `recedes()` in `tokens/contrast_test.go`; `.ai-docs/code/tokens/tests.md`, the item on Lc 30. | verified | A written reason why one maximum is not worth a schema member. **Settled by:** that reason, in one sentence. |

- **Runner-up:** a token for the strength alone, with the rule mixing it: `color-mix(in srgb, var(--color-surface-page) <strength>, transparent)`.
  - For it: the page is named once, so no colour is written by hand and two of the exceptions by name go away. "In the colour of the page" becomes true by construction, not by a test.
  - Against it: a program that reads the views would have to know the mix. ADR 0151 chose a whole colour with `alpha` so that it need not. I would keep the role as chosen, but the reason should be written.
  - On the values, the case for the signed 0.75 and 0.55 is that the page stays easier to recognise behind a question about it. The ADR's own target, "its strongest word", supports the stronger values.
- **Right as it is:**
  - The role, its three values and its rule do what piece 5 asked. `README.md` was in the plan and is rightly untouched, since the rules moved to `docs/web.md`.
  - 0.79, 0.57 and 0.55 pass with worst-case rounding: I ran `TestEveryWordBehindADialogRecedes` and it passes. My sums agree with `px.txt` within 0.6.
  - "In the colour of the page" is held: the signed row of the veil is derived from the row of the page.
  - "The one colour that lets something through" is held: another role with a colour by hand is refused.
  - Light, dark, Brand and paper with grounds look as described. "A faint black, under which the words stay almost as strong" is true: 96.8 becomes 82.7 in light.
  - The ADRs change only in their `Details:` line, as the rule of `.ai-docs/README.md` allows.
  - The new sentence of `roles.md`, the changelog and the counts of 34 roles agree with the generated files.
  - Two-way door: nothing is published before 1.0.0, and a revert loses nothing.
  - The sections "State and data", "Start and storage" and "Deployment and update" do not apply.
- **Could not check:** Firefox and Safari, on screen or on paper, so "the browser paints any veil white" is seen in Chrome alone; a real contrast theme; a dialog opened over a dialog, where two veils add up and no doc says so; whether 30 is right for people; the pinned drafts of WCAG 3 and ARC on inert content; the full test suite.

## Reply B

- Given: the brief, the uncommitted change, the second half of the checklist, the ADRs and docs it names, the renders, and a scratch copy. Not given: any design of this piece, and any verdict of the author. The brief says who took the four choices, and I treated them as open.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.

Nothing blocking. Three findings are important: 1, 2 and 3.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The limit of Lc 30 is broken in a supported page, with the dialog used as `docs/web.md` asks.** Take a dark page that holds a light section, with the dialog in the theme of the page. The words of a field in that section have Lc **32.1**, and the words on its ground have 30.2. By computation, a light section behind a veil of Brand gives 31.0, but nothing goes inside a Brand section, so that one is not a supported page. `space.md` says the veil "keeps every word behind it at Lc 30 or less", and `tests.md` says "Every word behind a dialog has Lc 30 or less". Both are false. `space.md` gives 32.1 only for a dialog in the wrong section. The new test lays each veil only over the pairs of its own view, so it cannot see this. **To settle it:** cross the veil of each page with the pairs of each section it may hold, then raise dark until it passes. Or write the exception in `space.md`, `tests.md` and ADR 0143. | important | Render: `render.mjs` with a `<div data-theme=light>` on the dark page and the dialog outside it, `<scratch>/critB/out/part-light-in-dark.png`. Pixels: field (19,20,26) on (119,119,124) = 32.1; words on (115,115,119) = 30.2. `<scratch>/critB/calc.py` gives 32.1 and 29.9 from the tokens. Test: `tokens/contrast_test.go`, `TestEveryWordBehindADialogRecedes`, one `shown` for both veil and pair | reproduced | A rule that forbids a light section in a dark page. `.ai-docs/topics/design.md:222` allows one |
| 2 | **`dialog::backdrop` also veils a dialog that is not modal.** `<dialog popover>` opened with `showPopover()` has a transparent backdrop in the browser. The rule paints 0.79 over the page, while the page stays live: the pointer still reaches the words under the veil. So the page looks closed and is not. ADR 0143 keeps the veil for the question that stops the work, and says a pane has none. The text of `docs/web.md` speaks only of `showModal()`, so the rule does more than its own words. No doc names this case. **To settle it:** write `dialog:modal::backdrop`. I tried it: the popover goes back to `rgba(0, 0, 0, 0)`, and the modal keeps the veil. The literals of two tests follow, and a closed dialog no longer matches, so the browser test must open its dialog. That also removes the "read on a dialog that is closed" stand-in. | important | `<scratch>/critB/r.mjs`: `popover` gives `oklch(0.96 0.0053 313.27 / 0.79)` and `elementFromPoint` gives `words`; `popover-no-rule` gives `rgba(0, 0, 0, 0)`; with `showModal()` the point gives `DIALOG`. Picture: `out/popover.png`. The narrower rule: `r2.mjs` | reproduced | A run in the pinned browser where the popover stays transparent under the shipped rule |
| 3 | **Printing with a dialog open loses the whole document, and the page only reports it.** On a page of four sheets, all four come out blank but for the dialog. The browser's own veil does this too, so it is no regression. But this change writes a rule for that same pseudo-element, and a small print rule brings every line back. `docs/web.md` gives the reader neither that rule nor an action, and no option was weighed. For the confirmation button, the same list does say "Close the confirmation before you print". **To settle it:** add `@media print { dialog::backdrop { background-color: transparent; } }`, with the selector of finding 2, or write why not. Try it on Brand too. `print-color-adjust: exact` is worse: it prints the words at their faint strength. | important | `<scratch>/critB/out/sheet.png`, grounds off, 4 sheets each: `long-paper` blank, `long-paper-clear` with all 60 lines, `long-paper-exact` pale | reproduced | A print where the rule loses something that the blank page keeps |
| 4 | **The stronger veil has a cost that nobody wrote, and the test has a ceiling only.** To bring the label of a filled button from 34.3 to 28.5, light goes to 0.79 and everything else fades too. Placeholder and disabled words fall from 17.7 to 14.3 on the page, and disabled words on `pressed` from 16.0 to 13.2. The words of the page fall from 28.9 to 24.1. ADR 0143 names "too strong, or too weak" as a risk and says that what is right for people is not known. The added sentence gives only the strongest word. **To settle it:** write the weakest word beside the strongest in `space.md`, and say that no floor is held, or set one. | minor | `<scratch>/critB/calc.py`, rows `light 0.79`, `light 0.75` | reproduced (computed; the pixels give 24.6 for the words of the page) | A line that already states the weakest word |
| 5 | **`.ai-docs/code/tokens.md` is now false and was not touched.** Line 26 says of the two theme files "the roles, each an alias of a primitive": the veil is none. Line 27 says "the two roles that Brand changes": they are three. `unheld.md` keeps "the words of the two roles of Brand". **To settle it:** correct the three lines. | minor | `.ai-docs/code/tokens.md:26-27`; `tokens/context/brand.tokens.json` holds `mark.ring`, `surface.page`, `surface.veil`; `git diff --stat -- .ai-docs/code/tokens.md` is empty | verified | The file in the diff |
| 6 | **ADR 0143 contradicts itself after the edit.** "Confirmation" still says "None in code: no component is built", but `TestEveryWordBehindADialogRecedes` now confirms the limit in code. The row of "Risks" keeps 29.5, 29.3 and 28.7 as "measured", with the correction in another section. **To settle it:** name the test under "Confirmation", and point the row to the new numbers. | minor | ADR 0143, "Confirmation" and "Risks", against its "Details" | verified | none |
| 7 | **`docs/colour.md` has no word for this colour.** It says "Put a role only on the grounds it was measured on", in `contrast.json`, and "A text has what the level Gold of ARC asks". The veil is in no pair, and every text under it is far below Gold on purpose. A reader who has only the package gets "they recede", with no limit, so who sets a role of their own cannot check it. **To settle it:** one sentence under "Contrast": behind a dialog words have Lc 30 at the most, and the veil is measured on no pair. | minor | `docs/colour.md`, "Take a role, never a colour" and "Contrast"; `grep -n veil docs/colour.md` gives nothing | verified | A sentence outside `.ai-docs/` that gives the limit |
| 8 | **The new sentence of the list of the roles breaks the one after it.** "Nothing checks them on your work" meant the roles and their colours. It now follows two clauses on the alpha, so "them" has no clear antecedent. **To settle it:** put the alpha after that sentence, or repeat the noun. | minor | `tokens/generated/roles.md:5-7`; `cmd/generate/main.go` | verified | none |

- Runner-up, for the values: keep the signed 0.75 and 0.55. The words of the page keep more strength (28.9 against 24.1 in light), and no word falls under Lc 15. What passes 30 in light is a few short labels: a filled button or highlighted words at 34.3, a hovered one at 30.9, the words of a field at 30.6. The ADR calls 30 a "target". It loses because the ADR says "for its strongest word", so the author's reading is the literal one. The signed numbers had missed the inverse.
- Runner-up, for the colour written three times: let the generator take the page and an alpha, so the three numbers are not copied (principle 9). It loses today because an alias in the format carries no alpha, and one colour does not pay for an extension. The signed row is derived from the row of the page, so a page that moves with its row and leaves the veil behind is refused.

**Right as it is**
- The role and its name fit the grammar, and light, dark and Brand each have a value.
- The style sheet, the views and the list of the roles carry the same colour and alpha. `docs/program.md` already says what `alpha` means, and that it is mixed in sRGB.
- The numbers of the table in `space.md` match `px.txt`. My own computation agrees within about half an Lc, and gives 29.8 at 0.78 as `tests.md` says.
- The dialog keeps its edge in light, dark, Brand and forced colours, in the renders I opened.
- "It turns the whole page grey" is true for a dark section in a light page and for a light one in a dark page.
- "Brand keeps its ground, and its veil" on paper is true in the PDF.
- A pair that names a colour with an alpha is refused by tests of `internal/contrast`.
- The edge of the limit is tested on both sides, 30 and 30.1.
- `TestEveryWordBehindADialogRecedes`, `TestTokensAreTheSignedOnes` and `TestEveryRoleHasPair` pass in the copy.
- The advice of `docs/web.md` on where the dialog goes, turned round, passes the tests of `docs/` and `tokens/`. `unheld.md` says so, honestly. The words of the role turned round pass too, under its general line on the meaning of a role.
- Plan piece 5 names `README.md`. The rule is in `docs/web.md`, because the web rules moved there. That is no gap.
- Services, security and dependencies: the change adds none.

**Not checked**
- Firefox and Safari: every result is of the pinned Chromium, and `docs/web.md` says "the browser" without naming it.
- A dialog printed under forced colours: no render of it exists, though the checklist asks for forced colours on paper.
- A second dialog over the first, which would lay two veils.
- Scale factors other than 1.
- Whether the strength is right for people.
- The lint and the whole verify.
- The claims of 34.5 and 28.7 in forced colours with the first veil.

Files of mine: `<scratch>/critB/calc.py`, `r.mjs`, `r2.mjs`, `out/`. I wrote nothing in the working tree.

## Brief of the mutation trial

You run a mutation trial on a change of Armorer, a design system written in Go, in a scratch copy of your own. The change adds the veil behind a dialog: a colour role `color.surface.veil` with an alpha, in three token files; what is generated from them; a rule for `dialog:modal::backdrop` and one for print in `docs/web.md`; a sentence in `docs/colour.md`; and the tests that hold them. Its patch, to read first: `<scratch>/veil/change.patch` (the parts under `.ai-docs/` are not in your copy).

What to do:
- Your copy is `<scratch>/mutM/base/armorer`. Work there alone. Write nothing anywhere else: not in the repository, not in the other folders of `<scratch>`, which belong to others.
- Make four to six small faults, one at a time, in what the change wrote: a value changed, a condition inverted, an element left out, two things swapped. Choose the ones that you think a test would miss, and not the obvious ones: read the tests first. A fault may be in the data, in a rule or a sentence of the two pages, in `cmd/generate`, or in the code of a test that is meant to catch others.
- After a change to a token file, or to `cmd/generate`, write the generated files again: `<scratch>/veil/gt.sh <scratch>/mutM/base/armorer scripts/generate`.
- On each fault run the unit tests whole: `<scratch>/veil/gt.sh <scratch>/mutM/base/armorer go test -timeout 110s ./...`. It has a cap of its own, of memory and of 115 seconds. The machine is very busy: one run at a time, and when one ends by the time limit, run again only the packages that did not finish. First run it once with no fault: `TestTheRepositoryHoldsNoOtherFont` may fail only because the copy is no git repository, and any other failure is told as it is.
- Take each fault away before the next, and see that the copy is as it was.
- No `WebFetch`, no other agent, no command longer than two minutes, no git command that changes anything.

Answer with a table: the number, the fault word for word (file, before, after), the test that failed with its message in short, or "survived". For each that survived say what a test would need to see it, and whether a user of Armorer would notice. No path of this computer in the answer: say `<scratch>`.

While it worked, one message more: one test of its copy failed with no fault, by a mistake of the author mended in the meantime; it copied the mended `docs/docs_test.go` and ran again what that test alone had caught.

## Reply M

**Six faults: one caught, five survived.** Of the five, a user of Armorer would notice three (1, 2 and 6). Fault 5 makes a test blind. Fault 4 costs nothing.

All file names are relative to the `armorer` folder of my copy, `mutM/base/armorer` in `<scratch>`.

### With no fault

- `TestThePageOfColorGivesTheLeastContrast` failed in the copy as I got it: `colour.md gives the least contrasts [["Lc 45" "45"] ["Lc 30" "30"]], want 45`. I copied in the mended `docs/docs_test.go`, and `./docs/` is green.
- `TestTheRepositoryHoldsNoOtherFont` fails because the copy is no git repository, as you foresaw.
- `TestEachFamilyHasItsLicense` fails too, which the brief did not foresee: `open ../../REUSE.toml: no such file or directory`. The copy has no `REUSE.toml` at its root.
- These last two failed in every run and are left out of the table. Every other test passed.

### The faults

| # | File | Before | After | Result |
| --- | --- | --- | --- | --- |
| 1 | `docs/colour.md` | `` `color.surface.veil` does it `` | `` `color.surface.highlight` does it `` | **survived**, with the mended test too |
| 2 | `docs/web.md` | `` `<dialog>` that `showModal()` opens `` | `` `<dialog>` that `show()` opens `` | **survived** |
| 3 | `docs/web.md`, the rule | the block `dialog:modal::backdrop { background-color: var(--color-surface-veil); }`, then the block `@media print { … transparent … }` | the same two blocks swapped, print first | **caught** by `TestBrowserGivesTheSignedColorsInEveryCombination` (all four systems) and `TestBrowserKeepsTheRulesOfTheWebPageInForcedColors`: `on paper … dialog:modal::backdrop background-color is "oklch(0.96 0.0053 313.27 / 0.79)", want "rgba(0, 0, 0, 0)"` |
| 4 | `tokens/testdata/browser/page.js` | `note.showPopover();` in `dressWithDialogs` | the line left out | **survived**, also with `-count=1` on `./tokens/` |
| 5 | `tokens/contrast_test.go`, `mostLcBehindADialog` | `most = max(` | `most = min(` | **survived** |
| 6 | `tokens/context/brand.tokens.json`, description of `veil`, then `scripts/generate` | `Over the page behind a dialog, in the colour of the page.` | `Over the page behind a menu, in the colour of the page.` | **survived** |

For fault 3, the closed lists of selectors and of conditions did not see the swap. Only the browser on paper did.

### Those that survived

**1. The wrong role in `docs/colour.md`.**
- **User:** would notice. They would take the wrong role for the veil, and `highlight` covers the page whole.
- **Why it passes:** `TestPagesNameTokensThatAreThere` asks only that the name is a token. `TestEveryWordBehindADialogRecedes` holds only the first words of the paragraph.
- **What a test needs:** make the literal `said` of that test run on to `` `color.surface.veil` does it ``.

**2. `show()` for `showModal()`.**
- **User:** would notice, and this is the worst of the six. `show()` opens a dialog that is not modal, so `:modal` does not match: no veil, and the page behind still answers.
- **What a test needs:** read the method from the sentence with a regexp, give it to `page.js` in the address, and open the question with it. The line of the veil should then go red. I did not try this.

**4. The popover never opened.**
- **User:** would not notice, and the test loses almost nothing. I also widened the rule to `dialog::backdrop`: the test refused it with the popover open and with it closed, with the same messages.
- **What a test needs:** for the setup to be true to its words, `page.js` could stop unless `note.matches(":popover-open")`. This is optional.

**5. `min` for `max`.**
- **User:** would notice nothing today, since the values are right.
- **What it does:** the measure starts at 0 and stays 0, so the test accepts any veil. With 0.1 for 0.79 in light, the whole test fails (Lc 94.7 and 96.0). With this fault it passes.
- **What still holds:** the signed table refuses an alpha changed alone. An alpha changed together with its signed row would pass.
- **What a test needs:** a seeded fault of its own. In memory, a veil with an alpha of 0.1 must give over Lc 30. Today only `recedes(30)` and `recedes(30.1)` are seeded, not the measure.

**6. Other words in Brand.**
- **User:** would notice. `tokens/generated/roles.md` then says both sentences in one cell, "behind a dialog" and "behind a menu", and the second is against the decision.
- **Why it passes:** `TestRolesMeanTheSameInBothThemes` compares light with dark, not with Brand. `.ai-docs/code/tokens/unheld.md` already lists the words of the three roles of Brand as not held.
- **What a test needs:** for `color.surface.veil`, the description in Brand must equal the one in light. The veil means the same in all three looks, so this hole is cheap to close.

### How it was run

- My first try at fault 1 was void: the tool that writes the fault did not start, and the file had not changed. I saw it from the fingerprint of the copy, and did it again.
- Fault 1 ran whole before the mended test arrived, then again on `./docs/` alone with it. Faults 2 to 6 ran whole with the mended test.
- No run ended by the time limit.
- After each fault the fingerprint of all the files was the same as before it. The copy is now as I got it, plus the mended `docs/docs_test.go`.
