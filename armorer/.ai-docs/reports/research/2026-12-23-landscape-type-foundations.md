<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Research of typography in design systems, 2026-12-23

- Skill: /ricerca-analizza
- Commit: `bf58af6` in the worktree `.claude/worktrees/type-foundations-landscape`.
- Decision it serves: the next brief, for the foundations of the type, which start from the route of ADR 0032. The colours (ADR 0018), the families (ADR 0028, ADR 0029), the brief and the route of the type (ADR 0030, ADR 0031, ADR 0032) are decided, and nothing here reopens them.

## Summary

- **The question:** how do design systems, as they ship today, set the roles, the scale, the line height, the tracking, the weights and the figures of text, and what of it can the foundations of Armorer follow or must they leave? Landscape, normal level.
- **Sizes:** default text is 13 to 17 px in 15 systems of 16, and 19 in GOV.UK. All 16 have smaller sizes; eight name one for captions, notes or keys, while GOV.UK keeps its tables, hints and details at the size of its text.
- **What most share:** line height falls as size grows; on a small screen none of the four that publish a second set makes its text smaller; those that give a reason for tabular figures ask for them in columns and for values that change.
- **What none gives:** a size that follows the length of the text beside it, as in the route, or a type style that holds its figures. Seven change the tracking with the size, and no two are alike.

## Questions

| What must we learn? | What waits on it |
| --- | --- |
| Roles: by what do systems name their styles, and does any have a role for a claim and its proof? | How the foundations name the styles of the route |
| Scale: how many sizes, how far apart, and what happens on a phone or when the reader enlarges the text? | The steps between 18 and 139 px, and the phone, which ADR 0032 leaves open |
| Line height: which values, on which grid? | The lines of controls, titles and claims; the text is 18 on 28 |
| Tracking: who sets it, by which rule? | The letter spacing of Barlow above 24 px; up to there ADR 0031 forbids to tighten |
| Weights: how many, and does the largest text get heavier? | The weights the foundations load and name |
| Figures: tabular when, and where is the rule kept? | Where a table, a changing value and a claim ask for which figures, and in which token |

## Method

- **Terms.** *Role*: a text style named for its job. *Scale*: the set of sizes; a *step* is one of them; the *jump* is the largest size over the default text. *Line height*: the distance between two baselines, here also over the size. *Tracking*: the space added between all letters, in *em*, a share of the size. *Cap height* and *x-height*: the height of H and of x. *Tabular figures*: digits of one width, so that columns line up; *proportional* ones each keep their own. *Slashed zero*: a zero that cannot be read as an O. *Optical size* (`opsz`): an axis that redraws a font for the size it is used at. *Token*: a named value of a design system; a *composite* token holds a whole style.
- **The set.** 16 systems, chosen by hand: the large product systems that publish their values (Material 3, Carbon, Atlassian, Fluent 2, Primer, Apple's guidelines, Spectrum 2, Polaris, Cloudscape, EUI), three that developers start from (Radix Themes, Tailwind, Geist), and three made for reading (GOV.UK, USWDS, the Guardian's Source).
- **Values.** Taken by `source/extract.mjs` from the published package of each system, or from its site when no package holds them (Apple, Geist): 393 rows, one for each style and set, in `source/scales.json`. `source/compare.mjs` and `source/counts.mjs` compute every count below. The desktop set is compared, and Apple's default size for iOS.
- **The default text** is the style the system names as its default or most used; where it names none, the base of its scale or the largest of its styles for running text (Material `body-large`, Carbon `body-02`, the Guardian `article17`). For a product system it is often the text of components: Atlassian's default is 14 on 20, and its page gives 16 on 24 for long paragraphs.
- **Pages.** The typography pages of each system but EUI, whose page had moved, were rendered at 1440 px and looked at; the images stay outside the repository.
- **Our renders.** One result with the values of all 16 systems, and the four families with their figures and with the tracking of others.
- **Tools.** Chromium 159.0.8154.58 driven over its debugging protocol (`source/shoot.mjs`), Node 22.22.1, Python 3.14.4, fontTools 4.61.1; `gh api` and `curl`, read only.
- **Limits.**
  - Published values are not use: no product of these companies was measured, so a style may exist and never appear.
  - No reader took part: nothing here says which value reads better.
  - The set leans to products of software, in English and in the Latin script; no magazine, no print system, no system of slides.
  - The set is not exhaustive. The file lists of Ant Design, Grafana, Mozilla Protocol, PatternFly and Salesforce's SLDS 2 were fetched too, and the package of the last; they were not read in full, and are in no count.
  - The classes of Geist were read from the CSS of its page, which is not kept here; `source/extract.mjs` takes them as a file.
  - "None found" means in the files and pages listed in "Sources", not that it does not exist.
  - One engine, on Linux, for our renders.

## Evidence

### The 16 systems and the route

| System | Roles, as it names them | Default text | Sizes: range, jump | Line height: text, largest | Tracking, em | Weights in its styles | Figures |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Material 3 | display, headline, title, body, label | 16 | 11 sizes: 11–57, 3.6 | 1.50, 1.12 | +0.045 at 11 to −0.004 at 57 | 400, 500 | a rule: tabular in tables and for values that change |
| Carbon | heading, body, compact, display, quotation, code, caption, label, helper, legal | 14 or 16, by set | 13 sizes: 12–156, 9.8 | 1.50, 1.05 | +0.027 at 12, 0 from 16, −0.011 at 84 | 300, 400, 600 | none found |
| Atlassian | heading, body, metric, code | 14 | 7 sizes: 12–32, 2.3 | 1.43, 1.13 | 0 for every style | 400, 653 | a role, metric; a rule: tabular in tables and lists |
| Fluent 2 | caption, body, subtitle, title, large title, display | 14 | 10 sizes: 10–68, 4.9 | 1.43, 1.35 | none | 400, 600, 700 | a token for a family of numbers, `fontFamilyNumeric` |
| Primer | display, title, subtitle, body, caption, code | 14 | 7 sizes: 12–40, 2.9 | 1.50, 1.38 | none | 400, 500, 600 | its monospace, "for tabular data" |
| Apple | large title, title, headline, body, callout, subhead, footnote, caption | 17 pt | 10 sizes: 11–34, 2.0 | 1.29, 1.21 | a table for the font: +0.019 at 9, −0.026 at 17, +0.014 at 28, 0 at 96 | 400, 600 | none found |
| Spectrum 2 | heading, title, body, detail, component, code, monospace numbers | 16 | 13 sizes: 11–73, 4.6 | 1.50, 1.15 | 0 for every style | 400, 500, 700, 800 | a style on iOS and Android; a rule: tabular and lining in components |
| Polaris | heading, body | 13 | 8 sizes: 11–36, 2.8 | 1.54, 1.33 | 0 up to 14, −0.008 to −0.015 above | 450, 650, 700 | a property of its text component |
| Cloudscape | display, heading, body | 14 | 8 sizes: 12–64, 4.6 | 1.43, 1.13 | +0.005 at 12 to −0.03 from 42 | 400, 700 | its monospace for "numeric values in a dataset" |
| EUI | sizes only; title and text are components | 14 | 8 sizes: 9–30, 2.1 | 1.43, 1.20 | −0.2 px on titles | five named, 300 to 600 | a mixin: "fixed-width numbers for tabular data" |
| Radix Themes | steps 1 to 9; text, heading, code, quote are components | 16 | 9 sizes: 12–60, 3.8 | 1.50, 1.00 | +0.0025 at 12 to −0.025 at 60 | 300, 400, 500, 700 named | none found |
| Tailwind | sizes only; a plugin for prose | 16 | 13 sizes: 12–128, 8.0 | 1.50, 1.00 | six values apart from the sizes | nine named | utilities |
| Geist | heading, button, label, copy | 14 | 13 sizes: 12–72, 5.1 | 1.43, 1.00 | headings −0.02 to −0.06; 0 for the rest | 400, 500, 600 | a variant of one label |
| GOV.UK | sizes only; heading, caption, body are classes | **19** | 7 sizes: 16–80, 4.2 | 1.32, 1.00 | none; +0.05 for a code typed in a field | regular, bold | an option of its mixin; tabular in numeric cells |
| USWDS | sizes only | 16 | 9 sizes in the default theme: 13–48, 3.0 | 1.62, not tied to a size | six values apart from the sizes, with a rule | 300, 400, 700 | a utility |
| Guardian | face, weight and size: `headlineBold34`; `article17` | 17 | 12 sizes: 12–70, 4.1 | 1.40, 1.15 | 0 for every style, on its site | 300, 400, 500, 700 | none found; one face for "numerals" |
| *Route C* | *no names yet: claims, names and tasks, text, controls, passages, code* | *18* | *8 sizes: 12–139, 7.7* | *1.56, 1.00* | *not set above 24 px* | *400, 500, 600* | *tabular in tables, proportional in claims* |

The row of the route reads ADR 0030, ADR 0031 and ADR 0032, with the styles of its pages.

### Renders

| Render | What it shows |
| --- | --- |
| `sizes.png` | each size of each system, its default text, and its jump |
| `line-height.png` | the line height of each style over its size, with the route |
| `tracking.png` | the seven systems that change the tracking with the size, and the three that set 0 |
| `one-result.png` | one result at the largest, default and smallest size of each system, in Barlow and Inter, and as the route sets it |
| `faces.png` | default and tabular figures and the slashed zero in the four families; a line of Barlow at the tracking of four systems |

They are in `.ai-docs/reports/research/2026-12-23-landscape-type-foundations/`.

### The four families, measured

At weight 400, Barlow also at 500; Inter and Literata at the optical size of 18 px.

| | Barlow | Inter | Literata | JetBrains Mono |
| --- | --- | --- | --- | --- |
| x-height, em; at 18 px | 0.506; 9.1 px | 0.539; 9.7 px | 0.508; 9.1 px | 0.550; 9.9 px |
| Cap height, em | 0.700 | 0.728 | 0.703 | 0.730 |
| Default figures | proportional | proportional | proportional | one width |
| Width of a tabular digit, em, 400 to 700 | 0.527 to 0.544 | 0.647 to 0.646 | 0.582 at each weight | 0.600 at each weight |
| Slashed zero | none | yes | in tabular figures only | yes; a mark inside the zero by default |
| Optical size | none | 14 to 32: the lowercase gets 8.7% narrower | 7 to 72 | none |
| Weights | nine files | variable | variable | variable |

## Findings

Each has what was observed, then the reading of it.

1. **Ten systems name their styles by job or level, one by face and five by size; in none does a size follow the length of the text beside it.** Observed: the Guardian names a face, a weight and a size; EUI, Radix, Tailwind, GOV.UK and USWDS publish sizes and give the names to classes or components. Five separate text on one line from running text (Material's label, Carbon's compact, Spectrum's detail and component, Geist's label, Primer's caption, for "single-line scenarios"). Two have a role for numbers: Atlassian's metric, "to emphasize certain numbers", and Spectrum's monospace numbers. Three have one for a quote (Carbon, Radix, Tailwind's plugin). In Tailwind's plugin a title follows the size of the text, never its length. Reading: the known ladder covers the text that is common to all, and has no word for a claim and its proof. The split between one line and running text is what the 16 px of controls needs.
2. **Eight systems name a smaller style for captions, notes or keys; GOV.UK keeps them at the size of its text.** Observed: all 16 have 1 to 5 sizes under their default text. Material's label is for "very small text in the content body, such as captions"; Carbon has caption, helper text and legal; Fluent, Primer and Apple have captions; Spectrum's detail is "supporting context"; Tailwind's plugin shrinks the caption of a figure. Atlassian shows as "Do" a donut chart with its key in the smallest body, and as "Don't" the same key at the size of the number. GOV.UK sets tables, hints, details, inset text and summary lists at 19 px, its default. Reading: "nothing sinks" (ADR 0030) goes against a common habit, and GOV.UK is the precedent of a system that keeps to it. Since the habit is common, the rule needs a check on the size of each role; and the 12 px of ADR 0031 needs a name that says it proves nothing.
3. **The jump of the route, 7.7, is larger than that of 14 systems.** Observed: the median jump is 3.9. Tailwind reaches 8.0, and Carbon 9.8 with the largest display of its expressive set. The three made for reading go from 3.0 to 4.2. The first claim of the route, 59 px, is 3.3 times its text. Reading: a claim of two lines is of an ordinary size; those of three and four are where the route leaves the category, on purpose, and only where a proof is long.
4. **The step of the route from 30 to 59 px is larger than any step of the 16.** Observed: it is 1.97 times; the largest elsewhere is 1.86, between two displays of Carbon. 15 systems have a size between 31 and 58 px, where the route has none on a page, though its CV uses 51 and its cover 49. Four systems state a rule for their scale: Spectrum 1.125, Atlassian 1.2, EUI "loosely" 1.2, Carbon a formula from 12 px. Reading: the scale of the route is no ratio, and should not be presented as one: its steps are counted in lines of proof. The empty stretch is what makes one thing rise; a step placed there would be the first way to lose it.
5. **On a small screen, none of the four systems that publish a second set makes its text smaller; two shrink their large sizes.** Observed: GOV.UK keeps 19 and 16 px and takes 80 to 53, 48 to 32, 36 to 27; Carbon keeps its text and takes its largest display from 156 to 42. Polaris raises its text from 13 to 16, raises three of its seven titles, lowers two and keeps two. Spectrum raises everything by about 1.2, its text to 19, and its jump stays at 4.6. Apple publishes a set for each choice of the reader: at the largest, the title over the body goes from 2.0 to 1.13, since people "don’t always want to increase the size of every word on the screen". Reading: that text does not shrink is common ground; that titles fall is one way of two. The route's rule for a narrow view, the largest of its three steps that fits, is that of GOV.UK and Carbon. For a reader who enlarges the text, Apple is the only precedent, and there the title grows less than the text.
6. **Line height falls with size, and eight systems set their default text under 1.5.** Observed: the median goes from 1.43 at 13–16 px to 1.29 at 21–29, 1.21 at 30–40 and 1.13 above 60. The eight are at 1.29 to 1.43; seven, if Atlassian's text for long paragraphs is taken. Tailwind and Geist also set 18 on 28. At 24 px every title is between 1.15 and 1.33, while the heads of the route are at 1.50; Primer has titles as loose, 20 px at 1.63 and 32 px at 1.50. Material, Atlassian, Polaris, EUI and Tailwind keep all their lines on multiples of 4 px, and Geist 27 of 30; GOV.UK states multiples of 5. Reading: 18 on 28 is common ground. Heads of two lines at 24 on 36 come apart almost as running text does, which most avoid: the foundations should look at them again, on a render. 28 and 36 share a unit of 4 px, and nothing larger.
7. **Seven systems change the tracking with the size, and no two are alike.** Observed: at about 60 px it is −0.06 in Geist, −0.03 in Cloudscape, −0.025 in Radix and 0 in Carbon. Material and Carbon open small text, Geist and Polaris do not. Apple's goes down to 17 pt, up to 28 and down again. Three set 0 for every style (Spectrum, Atlassian, the Guardian), Tailwind and USWDS offer values apart from their sizes, EUI has one value for titles, and Fluent, Primer and GOV.UK give none to their styles. USWDS writes a rule: spacing "is defined by the type designer and shouldn’t be modified", but very large text can be tighter. Reading: tracking belongs to the face, so no value can be copied. Inter already narrows by itself up to 32 px, so a negative tracking would count twice. Barlow has one drawing for all sizes: its spacing at 139 px is the one it has at 18, so the claims are where the foundations have something to decide, by eye. In `faces.png`, −0.06 closes the words of Barlow and −0.015 is hardly seen.
8. **In six systems the largest style is lighter than some smaller one.** Observed: Carbon 300 against 600, Cloudscape 400 against 700, Material 400 against 500, Apple 400 against 600, Primer 500 against 600, Fluent 600 against 700. Where the weights are tied to styles, there are 2 to 4. Atlassian, Polaris and EUI use weights between the usual ones (653; 450, 550 and 650; 450). Apple asks to avoid light weights. Reading: a claim in Barlow 500 has precedents, and "size and space over weight" (ADR 0030) is practised by large systems. Weights in between are closed to Barlow, which comes in nine fixed files.
9. **Twelve systems say something of figures, and none inside its type style.** Observed: it is a rule in the docs (Material, Atlassian, Spectrum), an option or a utility (GOV.UK, USWDS, Tailwind, EUI), a property of a component (Polaris), a variant of one label (Geist), or another family (Fluent, Cloudscape, Primer). Those that give a reason ask for tabular figures in tables, or where a value changes. Reading: the convention can be followed as it is, and it matches the route: tabular in columns and for values that change, proportional in a claim, where a tabular 1 leaves a hole (`faces.png`). The monospace for data is left to them: Inter holds measured values (ADR 0030).
10. **The four families of Armorer answer the same request for figures in different ways.** Observed: in three the figures are proportional by default. Literata has a slashed zero only among its tabular figures, so asking for the slash alone changes nothing; Barlow has none. The tabular digits of Barlow get 3.2% wider from 400 to 700; those of the other three keep their width within 0.3%. Reading: a rule for figures has to be written for each face, and tested on it. A column that mixes weights lines up in Inter and not in Barlow.
11. **The token format takes five values for a type style and refuses any other.** Observed: the DTCG 2025.10 type `typography` requires family, size, weight, letter spacing and line height, and its schema allows nothing else. Letter spacing is in px or rem, never em; line height is a multiple of the size. Its text keeps an open issue on whether the type is fit for purpose. Material's source warns that its own tracking "cannot be represented" in the CSS shorthand, and gives each value apart. Reading: tabular figures, the slashed zero, the narrower space of a unit and the trim of the line box need tokens or rules of their own. A tracking in em becomes one value in px for each size.
12. **In CSS alone the size of a claim follows its proof when the number of lines is given.** Observed: in Chromium 159, with the line box trimmed to the capitals (`text-box: trim-both cap alphabetic`), a claim and its 2, 3 or 4 lines measure the same height, 41.09, 69.09 and 97.09 px (`source/trial.json`). Written with the units `rlh` and `rcap`, the size changes with the text. Rounded to 59, 99 and 139 px, it is 0.2 px off. The trial fixes the number of lines and their breaks. Reading: the arithmetic of the route needs no script; counting the lines of a text that wraps still does, as its `unit.js` does, and enlarged text wraps to more lines.
13. **Four systems set code smaller than the text around it, and two scale each family.** Observed: Atlassian, Primer, Geist and Tailwind's plugin take 7% to 13% off; USWDS scales each family by its cap height, Radix by a factor for each face. At 18 px the x-heights of the four families of Armorer go from 9.1 to 9.9 px, all over ARC's 9; that of JetBrains Mono is 2% over Inter's. Reading: JetBrains Mono looks large for its width, not its height. Making it smaller would leave the 18 px of ADR 0031 for a matter of look.
14. **One system of 16 publishes sizes for print, and none was found with sizes for slides or covers.** Observed: GOV.UK prints its text at 14 pt. Reading: for the CV, the slide and the cover, the values of ADR 0032 rest on the route alone.

## Opportunities

- From 1: how might we keep the names everyone knows, and still make a writer see that a claim asks for its proof?
- From 2: how might we make a small proof fail a check, as a wrong pair of colours does? GOV.UK's tables, hints and details are the model to look at.
- From 4 and 5: how might we keep one thing that rises on a phone, where the claim falls and the text does not?
- From 6: how might we give titles of two lines and controls of one line their own line height, on the 4 px that 28 and 36 share?
- From 7: how might we choose the tracking of Barlow at 59, 99 and 139 px by eye, and leave the other faces as they are?
- From 9, 10 and 11: how might we keep the figures of a role beside its type token, tested in each face?

## Open questions

- When the reader enlarges the text, does the claim grow with it or stay? If it grows, it keeps the height of its lines, but on a narrow view it must shrink again to fit. If it stays, more of the proof is on the screen, as Apple does, but it is no longer as tall as its lines, which is the rule of ADR 0032. ADR 0031 asks that text reach 200% with nothing lost, and WCAG 3 asks for 200% of the default size of the platform, which a claim passes already at 59 px. The foundations render both, then the user chooses.
- Does a reader see that a claim is as tall as its proof, and does it change what they check? The task test of the type brief, when the user allows studies.
- Which tracking of Barlow reads best at 59 px and more? A comparison by eye at the size of use, in the foundations.
- Do these systems use, in their products, the styles they publish? A measure of their live pages; not needed for the brief.
- How does the route set a page of prose, which has no claim? The foundations design it (ADR 0032); no system here gives a model, and Tailwind's plugin is the nearest.

## To decide

| Question | Recommendation | Answer of the user, 2026-12-23 |
| --- | --- | --- |
| By which principle do the foundations name the styles? Left open by `.ai-docs/topics/design.md`, "Direction": the type tokens do not exist. The list itself is left to the foundations | A mix: known names for common text (title, body, label, data, code), and two new roles, claim and proof. A writer learns two names; two logics live together. By what a text states: closest to the route, but every name is new, and the first list left out the 12 px text and the tables. By level alone: known to all, but it never says that a claim wants its proof | The mix. User's decision, in ADR 0093 |
| A line for "Role and bar" of `.claude/skills/ricerca-analizza/SKILL.md`: "The title of a finding and each line of the Summary say only what was observed, with its count; what it means comes after "Reading"." It would have caught findings 1, 2 and 4 of the critique | add it: the same class was in `.ai-docs/reports/research/2026-12-23-landscape-open-source-typefaces.md`, finding 10. The next rung would be a case of an evaluation, and no evaluation exists for a research; the title is a place a critic can check alone | add it; written in this run |
| A line for "Precedence" of the same file: "Each To decide names the ADR or the doc that leaves it open; with none, it is not asked." It would have caught finding 7 of the critique | add it: the same class was in `.ai-docs/reports/research/2026-12-21-landscape-procedural-colour-engine.md`, findings 2 and 3 | add it; written in this run |

## Independent critique

- Level: normal, because a landscape informs the next brief (`.ai-docs/critique.md`).
- Critic: `.claude/agents/critic.md`.
- Count: 15 findings: 15 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 169,278 tokens, 3 minutes.
- The brief and the reply, word for word: `.ai-docs/reports/research/2026-12-23-landscape-type-foundations/critique.md`. The critic read a draft whose Summary said "the proof sinks by convention", and whose second question asked what gives way on a phone.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: finding 2 counts the systems that name a smaller style, and gives GOV.UK as the precedent; the claim from `one-result.png` is gone | rerun: `govuk-font($size: 19)` in the mixins of table, hint, details, inset text and summary list | `held:` `.claude/skills/ricerca-analizza/SKILL.md`, "Observation apart from reading"; second time, so the first proposal of "To decide" |
| 2 | Accepted: finding 5 and the Summary say what the four systems share, that text does not shrink, and who lowers the titles | `source/scales.json`: Polaris 30 to 32, 24 to 22, 20 to 18, 14 to 16, 13 to 14; Spectrum 73 to 88 over 16 to 19 | `held:` the same line of `.claude/skills/ricerca-analizza/SKILL.md` |
| 3 | Accepted: finding 12 says that the number of lines is given, and that counting them takes the script | `source/trial.html` sets n and the breaks; `unit.js` of the route counts the lines | `held:` `.ai-docs/principles.md`, principle 18 |
| 4 | Accepted: finding 3 compares the jump with the systems made for reading | `source/compare.json`: USWDS 3.0, the Guardian 4.12, GOV.UK 4.21 | `held:` the same line of `.claude/skills/ricerca-analizza/SKILL.md` |
| 5 | Accepted: finding 4 gives the step of 1.97 and no longer calls the scale regular | the steps of `source/compare.json` end at 1.86; 59 / 30 = 1.97 | `held:` `.ai-docs/principles.md`, principle 18 |
| 6 | Accepted: the question asks the principle only, with a third answer, the mix, and what each loses | `route.css` of the route: a title at 30 px and heads at 24; `.ai-docs/craft.md`, "Type" | `held:` `.ai-docs/README.md`, "An argued choice" |
| 7 | Accepted: the question is gone; what is open, the claim at 200%, is in "Open questions" with both ways | ADR 0031, "Decision"; the rule of route C for a narrow view | `held:` `.claude/skills/ricerca-analizza/SKILL.md`, "Precedence"; second time, so the second proposal of "To decide" |
| 8 | Accepted: Method says what the default text is, and finding 6 gives the count both ways | `atlassian.design`, "The default size for reading text in long paragraphs" beside 16 px | |
| 9 | Accepted: one rule for a zero, applied to all; `tracking.png` drawn again; GOV.UK's spacing for a code is in the table | `LetterSpacing0` in 14 styles of `@atlaskit/tokens`; 45 lines "0px" on the Guardian's page | |
| 10 | Accepted: finding 1 says "the length" | `styles.js` of the plugin: `em(36, 16)` | |
| 11 | Accepted: named in the limits; no reason was recorded when the set was made, and none is claimed | the file lists fetched | |
| 12 | Accepted: Geist and the 5 px of GOV.UK are in finding 6 | `source/counts.mjs`: Geist 27 of 30 | |
| 13 | Accepted: Primer is named | `source/scales.json`: 20 on 32.5, 32 on 48 | |
| 14 | Accepted: the row gives one digit, in em, and the change is 3.2% | `source/faces.json`: 0.527 and 0.544 | |
| 15 | Accepted: six systems | `source/scales.json`: Fluent's display 600, `subtitle2Stronger` 700 | |

### Rebuttal

- None: no finding was rejected.

## Sources

Read on 2026-12-23. The packages come from the npm registry, the raw files from GitHub at the commit named.

- **Material 3**: `material-components/material-web` `86a9ab8b346e`, tokens `v0_192`; `m3.material.io/styles/typography/` (type scale and tokens, applying type).
- **Carbon**: `@carbon/type` 11.73.0; `carbondesignsystem.com/elements/typography/` (overview, style strategies, type sets).
- **Atlassian**: `@atlaskit/tokens` 20.17.0; `atlassian.design/foundations/typography/` (applying typography, product typefaces and scale).
- **Fluent 2**: `@fluentui/tokens` 1.0.0-alpha.25; `fluent2.microsoft.design/typography`. The docs give 26 px of line height at 20 px, the package 28.
- **Primer**: `@primer/primitives` 11.10.1; `primer.style/product/primitives/typography/` and `.../getting-started/foundations/typography/`.
- **Apple**: `developer.apple.com/design/human-interface-guidelines/typography`, the page and its JSON.
- **Spectrum 2**: `@adobe/spectrum-tokens` 15.9.1; `spectrum.adobe.com/foundations/typography/` (typography system, applying the type system).
- **Polaris**: `@shopify/polaris-tokens` 9.4.2; `shopify.dev/docs/api/app-home/web-components/typography-and-content/text`. Its old typography page now leads elsewhere.
- **Cloudscape**: `@cloudscape-design/design-tokens` 3.0.121; `cloudscape.design/foundation/visual-foundation/typography/`.
- **EUI**: `elastic/eui` `c7619e027f78`, the Borealis theme. A comment there calls 1.2 a "Major Third"; it is a minor third.
- **Radix Themes** 3.3.0; `radix-ui.com/themes/docs/theme/typography`.
- **Tailwind** 4.3.5 and `@tailwindcss/typography` 0.5.20; `tailwindcss.com/docs/font-size`.
- **Geist**: the CSS classes and the page of `vercel.com/geist/typography`.
- **GOV.UK**: `govuk-frontend` 6.6.0; `design-system.service.gov.uk` (type scale, table).
- **USWDS**: `@uswds/uswds` 3.14.0; `designsystem.digital.gov/design-tokens/typesetting/`.
- **The Guardian**: `@guardian/source` 14.0.0; `theguardian.design`, typography presets.
- **Formats and platform**: DTCG 2025.10 in `design-tokens/community-group` `882ebd6716ab`; CSS Inline Layout 3, Editor's Draft; WCAG 3, Editor's Draft of 9 December 2026, which still has no value for line height, size or letter spacing.
- **The font files**: `google/fonts` `ba5b6e57f9ba`: Barlow 1.408, Inter 4.001, Literata 3.103, JetBrains Mono 2.211.
- **Not verified**: that the systems marked "none found" have no rule for figures elsewhere; a search of the code of Carbon, Radix and the Guardian on GitHub found no `tabular-nums`, but that search does not read every file. The scale page of EUI was not seen, since its address changed; its values come from its source.
