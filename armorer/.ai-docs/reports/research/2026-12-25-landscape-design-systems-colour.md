<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Research of the colours of large design systems, 2026-12-25

- Skill: /ricerca-analizza
- Commit: `8abaad91` in the worktree `.claude/worktrees/design-systems-landscape`.
- Part 1 of two. Part 2 covers what makes a system complete beyond colour.
- Builds on, and does not repeat: `2026-12-19-landscape-colour-systems-and-procedural-generation.md` (R1) and `2026-12-21-landscape-procedural-colour-engine.md` (R2), on how systems calculate their colours.

## Summary

- **The question:** how many colours do the largest design systems have, what is each one for, and what does Armorer lack beside them? Landscape, normal level.
- **Armorer shows as many hues as a large interface, and a third or less of its coloured values.** In light its interface and states show 5 hues, against a median of 5.5 in twelve systems, and 6 coloured values against a median of 18, or 23.5 with the roles of components. Its hues have 1 to 3 steps each; theirs have 4 to 19, most often 10 to 16.
- **What it has no colour for:** a ground behind a state (all twelve paint one, ten of them by a role), code, added and removed lines, a scale of values, and series told apart by hue. Series are grey by a signed choice. The three in the middle were asked on 2026-12-24 and put off until a page needs them.
- **The largest palettes are large for reasons Armorer does not have:** labels and avatars that users pick, many products, other people's brands. Of the ten palettes whose families and roles are both published, nine hold coloured steps that no role takes.

## Questions

| What must we learn? | What waits on it |
| --- | --- |
| How many hues, and how many steps in each? | The size of the richer palette (the user decided that it will be richer; the manager session chooses how much) |
| What is each step for? | Which steps the palette session signs, and the role of each |
| How are the colours of data kept apart from the states? | Whether series, code and heat maps take the hues of the states or hues of their own |
| How does a new colour enter? | The rule that keeps a richer palette from growing by itself |
| Which colours do large systems have for a reason Armorer lacks? | What to leave out |

## Method

- **Terms.** *Family*: all the steps of one hue. *Step*: one colour of a family. *Role*: the token a product reads, named by its use, as `color.state.error`. *Ground*: the colour behind something. *Coloured*: OKLCH chroma of 0.03 or more. *Categorical*: colours that tell apart things with no order. *Sequential*: one scale from low to high, as in a heat map. *Diverging*: two scales that part from a middle.
- **The systems:** 15. The ten the request names, then GOV.UK, USWDS, GitLab Pajamas, AWS Cloudscape and shadcn/ui, each for something it teaches: a small public palette, the largest public one, data hues of its own, a rule by contrast, and a default with grey charts.
- **Counted, not quoted.** The numbers come from the packages published on npm, downloaded today and checked against their SHA-512, and from the token files of Armorer. `source/pull.sh`, `count.py` and `series.py` do it again; `count.txt` and `series.txt` hold the output. Apple publishes no package, so its numbers come from its page.
- **What each step is for, and how a colour enters,** come from the guides, read as source in the public repositories, or on the page.
- **Seen:** four pages captured today, `carbon-data-palettes`, `gitlab-data-colour`, `atlassian-data-colour` and `govuk-colour`, and those of R1 and R2, all in `~/.local/share/armorer/references/`, each with its origin.
- **Thresholds of mine:** 0.03 of chroma for *coloured*; two hues are one when less than 15° apart in a chain; a series is near a state within 15°, and 20° is given beside it because some results change; a role is sorted into interface, state, code and so on by the words of its name.
- **Roles of components are counted apart.** Carbon, Primer and GitLab name them so that they can be told (`button`, `contextual`); the others do not, so a few stay in, as Cloudscape's buttons. The table leaves them out. With them, Carbon goes from 18 coloured values to 23, Primer from 13 to 24, GitLab from 28 to 61, and the medians to 23.5 in light and 23 in dark.
- **Limits.**
  - A package says what a system offers, not what its products use. Components may take steps that no role takes, as GOV.UK's tag does with the tints.
  - The 0.03 leaves out the palest grounds (Primer's `#ffebe9`), so the coloured values of the others are counted low. The count of the error hue starts at 0.01, and keeps them.
  - Chained hues merge in a dense palette: the count of hues is used only for interface and states, where they are few.
  - Semi-transparent colours are left out: Primer and Atlassian use them for some grounds and borders.
  - Material's pages are drawn by a script and gave only their title; its row comes from its package and R1. Spectrum's pages were not read; its rows come from its packages and R1.
  - No reader took part. Nothing here says that more colours read better.

## Evidence

### The palette, counted

Values in light, then dark. "Steps a role takes" counts the coloured steps whose exact value is the value of some role in the package.

| System | Coloured families × steps | Grey families | Roles | Coloured values, interface and states | Hues, the same | Values of the error hue | Coloured steps a role takes |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Material 3 | 13 × 13–14 | 4 | 48 | 18, 20 | 3, 3 | 3, 4 | 51 of 173 |
| Carbon | 9 × 10 | 3 | 312 | 18, 18 | 6, 6 | 3, 3 | 47 of 90 |
| Fluent 2 | 44 × 12–16 | 7 | 341 | 27, 35 | 4, 4 | 6, 7 | 180 of 532 |
| Primer | 26 × 10 | 2 | 915 | 13, 17 | 8, 7 | 3, 3 | 215 of 260 |
| Atlassian | 9 × 12 | 2 | 470 | 44, 45 | 6, 6 | 9, 9 | 108 of 108 |
| Polaris, archived | 11 × 16 | 1 | 225 | 63, no full dark | 6 | 11 | 85 of 176 |
| Spectrum 2 | 17 × 16 | 2 | 169 | 14, 17 | 5, 3 | 5, 6 | 57 of 272 |
| Radix Colors | 25 × 12 | 6 | none | | | | |
| Tailwind | 17 × 11 | 9 | none | | | | |
| GOV.UK | 9 × 4–8 | 1 | 21 | 8, no dark | 5 | 1 | 9 of 62 |
| USWDS | 22 × 19 | 3 | 67 | 35, no dark | 4 | 5 | 43 of 418 |
| GitLab | 5 × 11, and 5 × 11 for data | 1 | 660 | 28, 28 | 6, 5 | 7, 5 | 54 of 110 |
| Cloudscape | 9 × 10, all for data | not published | 414 | 14, 19 | 8, 6 | 3, 4 | not comparable: only the steps that are roles are published |
| shadcn/ui, Neutral theme | takes Tailwind's | | 31 | 1, 2 | 1, 2 | 1, 1 | |
| Apple | 12 colours, no steps; each in light, dark and two of higher contrast | 6 greys | named by use | not counted | not counted | not counted | |
| **Median: twelve in light, nine in dark** | | | | **18, 19** | **5.5, 5** | **4, 4** | |
| **Armorer** | **4 × 1–3, and 3 brand colours** | **1, of 22 steps** | **32** | **6, 5** | **5, 5** | **2, 1** | **10 of 11: Resonance Ember has no role** |

### What each step is for, and how it is born

| System | What the steps are for | How they are born |
| --- | --- | --- |
| Radix | 1–2 page grounds; 3–5 component grounds at rest, hover, pressed; 6–8 borders, quiet, interactive, strong; 9–10 solid fill and its hover; 11–12 quiet and strong text | by hand, with a tool that builds a new family from them (R2) |
| Primer | greys only: 0–5 grounds; 7–8 borders; 9–10 text. For the hues: not found | 8 is "the minimum contrast value for interactive control borders", 9 the minimum for text |
| GitLab | 50–400 hold 4.5:1 on the darkest grey, 500–950 on the lightest; hover is one step darker, pressed two | by a contrast target for each half |
| USWDS | the distance is the use: 40 grades apart for large text, 50 for text, 70 for AAA | each grade is a range of luminance, the same in each family |
| Carbon | ground 10 to 100 by layer; hover is a half step, outside the families; pressed is two steps | by hand today; version 12 from a rule (R2) |
| Cloudscape, data | 300 to 1200, one contrast each, from 3:1 to 12:1 | by a contrast target |
| Polaris | not by step; a role is a set of ground, border, text, icon and their states | by lightness in HSLuv: "Red 12 and Blue 12 will have identical contrast ratios" |
| Material 3 | tone 40 fill, 100 on it, 90 pale ground, 10 or 30 on it; dark 80, 20, 30, 90 | tones of a key colour (R1, R2) |
| Spectrum 2 | not found in words; in the aliases of error, 200 is the pale ground and 800 to 1100 text, line, fill, hover | a contrast target (R1) |
| Fluent 2 | not found; names say only how far from the middle, `tint60` to `shade50` | not found |
| Atlassian | not found by step; the emphasis of a role runs from "subtlest" to "boldest" | not found |
| Tailwind | none: "50 being the lightest, and 950 being the darkest" | by hand: "crafted by expert designers" |
| GOV.UK | none; tints of 25, 50, 80, 95% and shades of 25, 50% | a share of white or black |
| Apple | no steps; a second value where contrast is raised | by hand; the values "may fluctuate from release to release" |
| shadcn/ui | none of its own: Tailwind's | |
| **Armorer** | each step has one role; greys on a rule | by hand, 8 steps; greys from a rule (ADR 0024) |

### States, code, data

The last column is measured in `series.txt`: the colours of the default list within 15° of the hues of each state, as the package itself gives them, in light; where dark differs, it is said.

| System | Pale ground for states | Code, and added or removed lines | Categorical | Sequential, diverging | Series near a state |
| --- | --- | --- | --- | --- | --- |
| Material 3 | error | not found | not found | not found | |
| Carbon | 4 states | 86 roles; 2 for added and removed | 14, in a fixed order | 4 of one hue × 10; 2 diverging × 16 | error 2, warning 4, success 1, information 2; an alert palette apart |
| Fluent 2 | 3 states | not found | 40, then again | heat map takes the colours of the caller | warning 4, success 8 |
| Primer | 4 states, and more for its own | 122 roles; 24 for added and removed | 17 families, grey among them, each strong and pale | a grey and 4 greens by default, for contributions; two seasonal ones | not measured; by rule: "Do NOT use for semantic meaning" |
| Atlassian | 5 states | 15 roles; 4 for added and removed | 8; "Limit the number of colors … to 5-6" | "not currently supported" | warning 2, success 1, information 2; the second colour is the chart colour of success itself |
| Polaris | 6 states | not found | 12 in light, 14 in dark, then again | not found | success 2, information 2; in dark warning 2, information 2; a fall is grey `#616161`, a rise green |
| Spectrum 2 | 4 states | not found | 6, 12, 16 or 20 | 5 sequential, 3 diverging, each in 3 sizes | error 2, warning 3, success 1, information 2; in dark 4, 3, 3, 3 |
| GOV.UK | no role; the tag paints one, a tint of 80% | not found | not found | not found | |
| USWDS | 4 states | not found | no palette: "Use color with care" | not found | |
| GitLab | 4 states, and the brand | not found in the package | 5 hues, steps alternated | one hue from grey, in the heat map; two diverging described | error 1, warning 1, information 1, though the families are its own |
| Cloudscape | 4 states | 2 roles, the frame alone | 50, by name | not found | information 10, in dark 7; at 20° error too, 10 and 5; 7 colours for severity and 4 for thresholds apart |
| shadcn/ui | no role; the badge paints one, red at 10%, in 7 of 8 styles | not found | 5 greys; in 17 of its 24 themes, 5 steps of one colour | the same 5 | no hue in the default |
| Radix, Tailwind | steps for it, no role | no role | no role | no role | |
| Apple | not found | not found | "consistent colors", no list | not found | "Avoid using the same color to mean different things" |
| **Armorer** | **none** | **none** | **4 greys, signed (ADR 0018)** | **none; outside the brief of data** | **no hue: a label and a marker** |

### Who sees what, and how a new colour enters

| System | What the consumer sees | How a new colour enters |
| --- | --- | --- |
| Material 3 | roles, and the families beside them | a custom colour gives four roles in each theme, and may be drawn toward the key colour first (`customColor`) |
| Fluent 2 | roles; the families were taken out of the theme | by RFC, with its cost: three more roles for 49 colours were 147 variables, so it splits them by use |
| Primer | roles; base colours "never used directly in code" | in the source, with its contrast pairs added to a check of every theme, and the use written for the tools of AI |
| Atlassian | roles, by a `token()` call whose name the build checks | first whether it should exist at all, then schema, themes, docs, full build |
| GitLab | roles; families "deprecated for styling" | three questions: does one fit already, will several places use it, is it a decision of the system |
| Carbon | roles, and the families as a second package | not found |
| GOV.UK | functional colours first, the palette for the rest | not found; a service may use the palette, not a colour of its own |
| USWDS | theme roles set by each agency from the families | "avoid custom colors whenever possible" |
| Radix | the steps | "not intended to be customised": add a family beside, made by the tool |
| Tailwind, shadcn/ui | the steps; for shadcn/ui, roles in the user's own file | the user writes it, in light and in dark |
| Apple | names, never values | a custom colour comes with light, dark and a higher contrast of each |
| Polaris, Spectrum, Cloudscape | roles; Spectrum's families too | not found; Polaris is archived |
| **Armorer** | **roles only: the style sheet and the views hold no step** | **by `/sistema-progetta` and the user's signature** |

## Findings

**1. Armorer's interface has as many hues as the others, and a third or less of their coloured values.**
*Observed:* in light, 5 hues against 1 to 8, median 5.5; 6 coloured values against 1 to 63, median 18, or 23.5 with the roles of components. Two of twelve have 8 or fewer: shadcn/ui, 1, and GOV.UK, 8. In dark, 5 against a median of 19 in nine systems.
*Read:* the feeling that the colours are few is right, and it is about steps, not hues. New hues for the interface would not close the gap; steps in the hues it has would.

**2. A state is a small family, not one colour.**
*Observed:* the error hue takes 3 to 11 values in one theme in ten of the twelve, 1 in GOV.UK and shadcn/ui (whose components mix more from it), 2 in light and 1 in dark in Armorer. Between them, the values of the ten serve a pale ground, a line, a fill, text, and the hover or press of a fill.
*Read:* four or five steps a theme cover those uses: pale ground, line, fill, fill pressed, text. Armorer has text, and the fill of Delete while pressed.

**3. All twelve put a pale ground behind a state; Armorer has none.**
*Observed:* ten ship it as a role: Material (error alone), Carbon, Fluent, Primer, Atlassian, Polaris, Spectrum, USWDS, GitLab and Cloudscape. GOV.UK paints it in its tag, shadcn/ui in its badge. The seven that name an information state give it a blue or a cyan; Armorer gives it ink.
*Read:* the refusal is less signed than it looks. The chromatic steps report reads it from ADR 0080, which refuses the tint of a card around a group, and from principle 3 of the colour brief, which keeps states quieter than the violet; neither names a ground behind a state. ADR 0018 did refuse a tint for highlighted text, too faint against the page. The category is no proof that the ground helps: no source read here gives a test with readers.

**4. Systems with charts keep a list for data, and no list is clear of the states.**
*Observed:* each of the seven default lists measured holds, in both themes, a colour within 15° of at least one of error, warning, success and information; six of the seven meet two states or more. Cloudscape meets information alone, and error too at 20°. The second colour of Atlassian is its chart colour of success. What the systems do instead: a list with names of its own (all seven), chart colours for states beside it (Carbon, Atlassian, Cloudscape), a rule (Primer).
*Read:* large systems part data from states by name and order, not by hue. So there is no precedent to copy for "hues away from the states", nor one against the reuse of the state families that route C proposes. What decides is Armorer's own brief, one meaning for each colour, and its own measures.

**5. Grey series are rare, and not alone.**
*Observed:* of nine systems with a list for series, eight use hues and shadcn/ui ships five greys by default. Atlassian asks for one colour first, a neutral for what is less important, and at most five or six.
*Read:* the category goes against the four greys of ADR 0018 where series are many. For one series beside its context, Atlassian's advice and Armorer's rule are the same.

**6. Code and changed lines are colours of the systems whose products show code.**
*Observed:* three of the 15 have roles for both: Primer, Atlassian and Carbon. GitLab's package has none, though GitLab shows diffs: its product holds them, outside what was read.
*Read:* the gap is known, and was put off. The chromatic steps report lists code, a diff and a heat map as non-goals, "no signed page asks for them", and says what starts each: a signed page with more than a few lines of code, or a page that shows a diff. It advises to try first weight and the two inks for code, "+" and "−" with a rule at the side for a diff. For colour: the brand asks for "real data, code and measurements", and the three systems above do it. Against: the readers already map hues to syntax, git changes and states (colour brief), so each hue added there is one more meaning.

**7. A scale of values is most often one hue from pale to strong.**
*Observed:* four systems ship sequential colours: Carbon (four, each of one hue, ten steps), GitLab (blue, five stops from grey), Primer (green, five stops from grey) and Spectrum (five in each of three sizes, of which Viridis and Magma run through several hues). Diverging scales are in Carbon and Spectrum, and described by GitLab. Atlassian says it supports neither.
*Read:* a heat map asks for one family with even steps, not for a set of hues. The brief of data leaves it out today.

**8. A large palette is mostly unused by its own roles.**
*Observed:* of the ten palettes whose families and roles are both published, Atlassian's alone has a role for every coloured step. USWDS takes 43 of 418, Fluent 180 of 532. Fluent's code lists 14 of its families as "not used in alias tokens".
*Read:* steps with no role are normal there because strangers choose from them. Armorer has one consumer and one author, so its rule, a step enters with its role, is stricter than the category and costs it nothing.

**9. Much of the size answers needs Armorer does not have.**
*Observed:* Fluent's RFC gives 30 colours to people's avatars and 10 to calendar categories. Primer keeps 18 of its 26 families for display, as on labels. Atlassian's custom chart colours are for "experiences where end users can choose their own colors", its accents have no meaning. Radix speaks of apps where each user or label has a colour. USWDS and Material serve other people's brands.
*Read:* without such users, 9 to 44 hues are not maturity. The count that compares is the one of finding 1.

**10. The mature ones fence the palette with a rule and a check.**
*Observed:* five of the 15 say in words that a product takes no step, or publish none: Fluent, Primer, Atlassian, GitLab and Apple. Primer checks named pairs in every theme; GitLab asks three questions before a token.
*Read:* Armorer is already there: roles only, pairs measured, a signature. A richer palette needs no new process.

## The difference, use by use

| Use | Category | Armorer | What it would take |
| --- | --- | --- | --- |
| Text and icon of a state | 1 to 3 steps | has it | none |
| Line, fill and pressed fill of a state | 2 to 5 steps | the pressed Delete alone | 2 or 3 steps a hue |
| Pale ground of a state | 12 of 12, ten by role | none; read as refused, no signed line names it | 1 step a hue and theme; a yes on the reading |
| Information in a hue | 7 of 12 | ink, by brief | a hue; the card of Flux Blue refuses it |
| Words of code by kind | 3 of 15; 7 to 21 coloured values in light | none, put off | 4 or 5 colours, not the violet |
| Lines added and removed | 3 of 15; 2 to 4 grounds | none, put off | 2 pale grounds, and 2 stronger for the changed words, in the hues 150 and 27 |
| Several series | 5 to 50, by hue in 8 of 9 | 4 greys, ADR 0018 | 4 to 6 hues, or the state families as in route C; reopens 0018 |
| A scale of values | 4 of 15, 5 to 16 steps | none, put off | one family of 7 to 9 steps, grey or 274 |
| Labels, avatars, products | 9 to 44 hues | refused, ADR 0005 | nothing |

## Opportunities

Within the signed style: one violet, quiet data, colour that always means something.

1. **Give each state hue a full small family, with a described job for each step** (findings 1, 2). Radix's list of jobs is the best model read: ground, line, fill, text, each with its hover. The rule that computes the families exists as route C.
2. **Prepare the roles that were put off: added and removed lines, then code** (finding 6). Design them on a trial page, beside the version with weight and signs alone, and sign the one that reads better.
3. **If series take hues, choose by the brief, not by the category** (finding 4): hues of their own keep one meaning for each colour; the state families cost fewer steps. Grey stays for the context and for a single series.
4. **Make the heat map one family** (finding 7), from pale to strong, when a page needs it.
5. **Keep the fence** (findings 8, 10): the step enters with its role, the consumer sees roles, the pairs are measured.
6. **Leave out** hues for labels, avatars and products (finding 9).

**A size, for the choice that waits.** Mine: the steps of route C where its report names them, a count of uses where it does not. A colour needs a step in light and one in dark.

| Use | New steps | Which |
| --- | --- | --- |
| Delete under the pointer and pressed | 3 | `27.56`, `27.88`, `27.92` |
| Pale grounds of error, warning and success | 6 | `27.30`, `80.30`, `80.92`, `150.30`, `150.92`, and `80.38` for the words on it; `27.92` is counted above |
| Added and removed lines | 4 | the grounds above, and a stronger one for the changed words, in 27 and 150 |
| Code | 8 to 10 | 4 or 5 kinds of word |
| A scale of values | about 6 | the rest of 274, to seven steps; none if it is grey |
| Series by hue | 3, or 8 to 12 | `80.65`, `150.74`, `274.20` in the state families; or 4 to 6 hues of their own |

| Size | Steps, about | What it holds | What it needs |
| --- | --- | --- | --- |
| Today | 8 | the words of the states, one Delete | nothing |
| S | 21 | Delete, the grounds, added and removed lines | a yes on the ground behind a state |
| **M, recommended** | 35 | S, code, a scale of values | the same, and the kinds of word |
| L | 45 | M, and series in hues of their own | ADR 0018 and the quiet data of the brief opened again |

Changed lines need the pale 27 and 150 anyway: without grounds behind the states, S and M lose only the three steps of 80.

## Open questions

- Does a ground make a state found sooner, and does it steal from the result? A test with readers on one page with and without it, five states, time and first look.
- Do four hues beat four greys with a label at the end of each line? The distances are known (the chromatic steps report); the reading is not.
- Which kinds of word does code need to tell apart on a page of Monad? Read from the first real pages.

## To decide

| # | Question | Recommendation | Answer |
| --- | --- | --- | --- |
| 1 | How rich is the new palette: S, M or L? The user decided that it grows, against the pick of the chromatic steps report (ADR 0129, in its worktree, not yet signed by the user) | M as the size to design, in this order: S first, where the evidence is strongest (findings 1 to 3); then code and the scale, each step written when its role is signed on a trial page. The case against M: no signed page shows code or a diff today, and the report of 2026-12-24 would wait for one | Decided by the manager session on the user's delegation, 2026-12-25: more steps than M and fewer roles. Ten whole families from a rule, 133 steps, and four roles for series of equal rank. No ground behind a state: ADR 0080 is signed by the user. Code, changed lines and the scale of values wait for the first page that shows them. The palette session writes it in its own work |

Two choices meet evidence against them, the state with no ground in finding 3 and the grey series of ADR 0018 in finding 5: said, and not asked.

## Independent critique

- Level: normal, because the size of the palette is built on this landscape.
- Critic: `.claude/agents/critic.md`.
- Count: 14 findings: 14 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 162,257 tokens, 3.5 minutes.
- Brief and reply, word for word: `2026-12-25-landscape-design-systems-colour/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted | its `v.py` rerun: `categorical.2` and `chart.success` are both `#82B536` in light. `series.py` typed the hue of success by hand; it now reads each state from the package. Finding 4 is rewritten. | bar: the proposal below |
| 2 | Accepted | `series.txt`, now over four states: every list is near one. The advice to avoid 27, 80 and 150 "as GitLab does" is gone. | bar: the same |
| 3 | Accepted | the chromatic steps report, "Non-goals" and "Open points", and the colour brief, line 58. The deferral, its advice and the case against stand now in finding 6, in the Summary and beside the recommendation. One part does not hold: that the brand asks for real code has a source, the brief of the data language, line 93; it says nothing of a diff, and the text no longer does. | held: `.claude/skills/ricerca-analizza/SKILL.md`, "What a cited source says against a reading stands beside it" |
| 4 | Accepted | `tag/_mixin.scss` lines 24 to 26, and the styles of shadcn/ui read after it at `3f0c4acd`: 7 of 8 paint the badge `bg-destructive/10`. So all twelve paint one, ten by role. | held: `.claude/skills/ricerca-analizza/SKILL.md`, "in each mode and variant the source ships" |
| 5 | Accepted | `count.txt`, new line "with components": medians 23.5 and 23. Said in Method, in finding 1 and in the Summary. | bar: the same as 1 |
| 6 | Accepted | `count.py`, `cloudscape()`, fills both sides from one list. The cell says "not comparable", and finding 8 counts ten palettes. | bar: the same as 1 |
| 7 | Accepted | the chromatic steps report and its `results/pairs.txt`: three of the 12 are for series. The sizes are now a sum of named uses; M holds at 35, and what it holds is said. | work: the sizes were a sum never written out |
| 8 | Accepted | `series.txt`, now in both themes and at 15° and 20°. Cloudscape changes at 20°, and finding 4 says so. | held: `.claude/skills/ricerca-analizza/SKILL.md`, "in each mode and variant the source ships" |
| 9 | Accepted | `count.txt`: Fluent has 7 grey families and 44 coloured, 180 of 532 steps taken. | none owed, minor |
| 10 | Accepted | the criterion is now said in finding 10, and gives five. | none owed, minor |
| 11 | Accepted | ADR 0080 read again: it names no state. A search of `topics/`, `decisions/` and `README.md` for a tint or a ground behind a state found only ADR 0018, on highlighted text. Finding 3 says it. | none owed, minor |
| 12 | Accepted | the sentence is gone. | none owed, minor |
| 13 | Accepted | `count.txt`, 11 of 13 with Void and Paper: 10 of 11 coloured. | none owed, minor |
| 14 | Accepted | `light.json` of Primer: "by default" and the two seasonal scales are in the table. | none owed, minor |

**The proposal** of rows 1, 2, 5 and 6, for "Role and bar" of `.claude/skills/ricerca-analizza/SKILL.md`: "A measure that compares reads both its sides from the source, in each state and mode the source ships, never one typed by hand nor both from the same list; what it leaves out is said in Method." Answer: accepted word for word by the manager session on the user's delegation, 2026-12-25. It enters with the other lines collected, in a work of its own, and not in this one

### Rebuttal

None: no finding was rejected.

## Sources

All read on 2026-12-25 unless said.

- **Packages,** version and date of publication: `@material/web` 2.5.0 (2026-07-15), `@material/material-color-utilities` 0.4.0 (2026-01-21); `@carbon/colors` 11.64.0 and `@carbon/themes` 11.88.0 (2026-12-16), `@carbon/charts` 1.27.28 (2026-12-07); `@fluentui/tokens` 1.0.0-alpha.25 and `@fluentui/react-charts` 9.3.30 (2026-11-24); `@primer/primitives` 11.10.1 (2026-12-07); `@atlaskit/tokens` 20.17.0 (2026-12-17); `@shopify/polaris-tokens` 9.4.2 (2025-03-17), `@shopify/polaris-viz-core` 16.16.0 (2025-05-19); `@adobe/spectrum-tokens` 15.9.1 (2026-11-22), `@spectrum-charts/themes` 1.53.1 (2026-10-23); `@radix-ui/colors` 3.0.0 (2023-10-02); `tailwindcss` 4.3.5 (2026-11-06); `govuk-frontend` 6.6.0 (2026-10-15); `@uswds/uswds` 3.14.0 (2026-08-18); `@gitlab/ui` 147.1.1 (2026-12-19); `@cloudscape-design/design-tokens` 3.0.121 (2026-12-17). `shadcn-ui/ui` at `3f0c4acd` (2026-12-24).
- **Guides, as source:** `carbon-design-system/carbon-website` at `5e9cd1da` (2026-09-30), colour and data palettes; `primer/design` at `87f799f2` (2025-07-01), base scales and overview; `primer/primitives` at `4f2d11ba` (2026-12-23), token authoring; `Shopify/polaris-react-archive` at `3f7954ae` (2026-09-09); `radix-ui/website` at `7c830be1` (2026-12-23); `tailwindlabs/tailwindcss.com` at `7f92c221` (2026-09-09); `alphagov/govuk-design-system` at `8887eebf` (2026-12-23); `uswds/uswds-site` at `af13d80f` (2026-10-20); `microsoft/fluentui` at `2a7b620d` (2026-12-23), the RFC on shared colours; GitLab's `design.gitlab.com` at `5785786c` (2026-12-23), colour, data colour, tokens.
- **Pages:** Apple, Human Interface Guidelines, Color and Charting data (change log of 2025-12-16); Atlassian, Color and Data visualization color.
- **In the repository:** the two reports above; ADRs 0005, 0014, 0018, 0024, 0080; `.ai-docs/topics/colour.md`; `tokens/`; `.ai-docs/reports/research/2026-12-23-landscape-data-visualisation.md`. In the worktree `colour-families`, not in main: `.ai-docs/reports/systems/2026-12-24-chromatic-steps.md`.
- **Main,** the Figma file *Personal Brand → Main*, through the Figma MCP: Brand Foundations and Color Specification, but for its old Brand Book frame.
- **Not verified:**
  - Material's and Spectrum's guides: the pages gave no text to the reader, and no other copy was used.
  - GitLab's colours for diffs and code, which live in its product.
  - How a colour enters Carbon, Polaris, Spectrum and Cloudscape: not found in what was read.
  - What the products of these companies show, against what their systems offer.
