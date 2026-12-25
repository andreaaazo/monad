<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Crit of design systems full palette, 2026-12-25

- Skill: `/direzione-critica`
- Commit: the work at `3b0b2c6a`, read in the worktree `colour-families` at `789f5dc7`, with `main` at `933f2e1e` in it
- The work: `.ai-docs/reports/systems/2026-12-25-full-palette.md`, its twelve plates and the drafts of its four increments
- The fixes, made in this same run as the manager session asked for the user: `.ai-docs/reports/systems/2026-12-25-full-palette-2.md`
- Part: `2026-12-25-design-systems-full-palette/critique.md`, the briefs and the replies of the two critics
- Renders: none of its own. A plate named here is that of the work, in `.ai-docs/reports/systems/2026-12-25-full-palette/`; `now.png`, each plate after its fix, and every `source/results/` are in `.ai-docs/reports/systems/2026-12-25-full-palette-2/`

## Verdict

**Ready with fixes.** The palette belongs to the system and no value has to change; no finding is blocking. Twelve important ones stood, nearly all in what the work says of itself: a reader of its plates expected coloured charts, and nothing on a page changes. Each has its fix, made in the second round.

Level: full, as the work it judges. First crit of the work. **The session that holds it also drew the work**, so its own look weighs less, and the two critics more.

## First look

Written after `main` came in and before the report was opened again:

- What it says: "there are many more colours now, and your charts can be coloured". Eleven of the twelve plates speak of the four hues of a chart, or of roles that wait; one, `options.png`, speaks of the palette.
- To whom: to the person who signs, who asked for a rich palette and will look for it on a page.
- What makes it different: the one violet, still the loudest thing on every plate; the muted scales; the series told by shape and name before hue.
- What the look alone does not find: what changes for a product once the first three increments ship. No plate shows it.
- Do the families read apart? In the middle steps yes. At 24 and at 94, no. Slate reads as a grey beside blue and violet.

The visual critic, on its own: "eight scattered steps become a full muted spectrum of ten rows by thirteen, most of it openly marked 'no use yet'"; "a maintainer deciding on a palette, more than a designer picking a colour. No step says what it is good for"; "charts get four coloured series, because most plates show exactly that".

## Against the references

The references are those of "Level references" of `.ai-docs/topics/design.md`, looked at again beside the plates.

| Medium | Reference | Where the first round stood |
| --- | --- | --- |
| A colour specification | `tailwind-colors`, ordinary: rows, numbers, no purpose. `geist-colors`, good: a purpose for each step. `atlassian-color-roles`, excellent: one sentence of use for each role, beside the colour in use | **At the ordinary level.** `options.png` gave a name and a lightness, as Tailwind does. Two things were already better: the columns stand at their real lightness, and the plate says how much has no use. The second round reaches the good level: two rows say what each step can do on the page. It stays under the excellent one, since no step is shown in use beside its sentence, and cannot be before a role takes it |
| Colour in evidence | `datawrapper-colors`, `owid-life-expectancy`, `distill-momentum` | **At the good level**: names at the ends of the lines, as Our World in Data, and a shape of its own for each series, where that has one dot for all. `series.png` stays calmer than its red, blue and purple. These hues do not ship now |

Two captures of today, `carbon-data-palettes` and `atlassian-data-colour`, show the common answer: a list of ten or more vivid hues to take in order. This work gives four, quiet, and only between equals.

## Creative rubric

| Criterion | Judgment |
| --- | --- |
| Idea | One can repeat it: the whole spectrum is muted, and one violet stands outside its own row. Seen in `options.png`, Signal Violet beside the row Violet |
| Distinctiveness | The muted rows alone could be another system's; with the violet and the honest key they are not |
| Specificity | **Weak in the first round.** Without the discs of the brand the grid would serve any brand (swap test, V4). The second puts the brand and the neutrals first, and names each hue of the brand in its row |
| Fit | A tool for who makes the system, and quiet pages for who reads: as the brief asks |
| Simplicity | 125 steps with no role are more than any need: the user's decision, and not counted |
| Coherence | Constant hue, one shape of chroma, ends leaning to Void Black and Paper White, as the neutrals. The row that fitted least was "Blue", by its name and by its chroma, 0.085 beside the 0.072 of Flux Blue |
| Craft | Three reds and two slates lay on top of each other; the outer columns had no edge; three plates had titles that were missing, equal or false. All mended |

## System rubric

| Criterion | Result | Proof |
| --- | --- | --- |
| Fidelity | PASS | The eight signed values are the same; `armorer.css` and `armorer.views.json` are the same bytes after the first three increments (SHA-256 `b23bcc8b671d`, `66e2d02d80c9`) |
| Completeness | FAIL, on the words; PASS after the fixes | Findings 7 and 9 |
| Generativity | FAIL in part | A new role finds its step. Artwork has no way to its 26 (finding 9): the way is now written, not built |
| Accessibility | PASS for what ships | No role changes its value, and each signed pair holds. The weak cases of the four hues are written, and wait with them |
| Behaviour | NOT APPLICABLE | No component. For the fourth increment, NOT SEEN: a signed chart with a keyboard and long names would show it |
| Words | FAIL; PASS after the fixes | Findings 1, 2, 7, 8 and 13 |

## Findings

L is the lead, V the visual critic, S the critic of the system. L wrote its own before either reply arrived. Every fix is made in the second round; the last column says how it is seen. None costs the character anything, but where it is said.

| # | Finding | Gravity, kind | Where, and the evidence | Fix, and how it is seen | Who |
| --- | --- | --- | --- | --- | --- |
| 1 | **No plate says that no page changes.** Eleven of twelve show what waits, some as finished pages | important, composition | `page.png`, `states.png`, `places.png`, `later.png`; the headings "First" and "Second" of `options.png` read as a sequence in time. The style sheet is the same bytes after three increments | A new plate, `now.png`; the sentence at the top of the report and of `options.png`; "Chosen" and "Not chosen"; a band "Not in what ships now" above each of nine plates. The bands make the pages look less real: they stand outside the frame | L, V3 |
| 2 | **"Blue" is not the blue of the brand.** Flux Blue is in the row "Slate", which does not say so | important, composition | `options.png`, rows Blue and Slate; `rules/chromatic.json`: 273.81 is Flux Blue | 245 is "Azure"; the row Slate says "Flux Blue's hue". Decided: answer 2A | L, V1, S7 |
| 3 | **The plate says that violet is for artwork, and Signal Violet marks the result on every page.** The key counts the 26 steps that no role may take among those that wait for one | important, execution | `options.png`, "Today", row Violet; `color.mark.node` is Signal Violet in both themes | The five brand colours stand by name with their use; the key says 8, 8, 91 and 26 | L, V2 |
| 4 | **The count of today is wrong**: three brand colours of five, and no neutral | important, execution | `options.png`, first heading; 22 steps in `neutral.tokens.json` | "Today: 8 coloured steps, 22 neutrals and the 5 colours of the brand", with their rows | V6 |
| 5 | **A catalogue, not a specification**: nothing says what a step can do | important, concept | `options.png`, under the numbers; the table was in the report alone | Two rows, "In light" and "In dark". More text on a quiet plate, and the change that lifts its level | V4 |
| 6 | **Four of the ten families are hardly four**, and the report did not say it | important, concept | Copper and amber are under 0.04 at 13 steps of 13, azure and slate at 11. Measured by three hands with one result | The hues stay: four of the five are signed or of the brand. The table, the rule "never by colour alone", the sentence on the plate. "Ten" becomes more modest | L, V5, S8 |
| 7 | **The descriptions tell uses that do not exist**, and no test reads them | important, execution | 52 steps said "a series among equals", a role of increment 4; the false uses that S planted passed every test | Each says what is true with its increment; the file says "No product reads a step: take a role."; `TestFamiliesSayWhoTakesThem` fails on both false uses | L, S2, V8 |
| 8 | **The changelog hides what the user asked for**: it never says that ten families exist | important, execution | `CHANGELOG.md` of the second increment | A bullet names the ten, and says that no page changes | S1 |
| 9 | **Copper and violet are for artwork, which has no way to them**, and the condition that removes a family with no role would always remove these two | important, concept | ADR 0130, "Decision" and "Revisit when" | The first signed artwork writes the way; a family leaves after a year with neither a role nor an artwork | S3 |
| 10 | **ADR 0130 reverses reasons of ADR 0129 without a word, and wins on more of ADR 0024 than it says** | important, concept | ADR 0129 refused a family to the ember because it could be taken for the warning: copper 84 is still 0.018 from it. ADR 0024 names the chromatic steps twice | ADR 0130 answers both reasons and quotes both lines | S4 |
| 11 | **The refusal of a violet role had a hole**: a colour nearly grey went through | important, execution | Nine dark roles on `299.94` passed that test | It refuses any role on a step of the two families, by name | S5 |
| 12 | **The third increment catches nothing before the fourth** | important, concept | Of 154 sets of four greys that the signed checks let pass, none has two under 0.04. Verdict A6 of the first round, "nothing in it is unused", was true in form alone | It waits and ships just before the fourth. Decided: answer 1A | S6 |
| 13 | Small words untrue: "every family has the same steps" (red has two more), "in the order of their hue", a step "named by its lightness" | minor, execution | `chromatic.schema.json`, `internal/ramp/rule.go`, `CHANGELOG.md` | Corrected in the drafts | S9 |
| 14 | Two sentences of the report hold only with the fourth increment | minor, execution | the goal on hues that mean no state; pre-mortem 1 | Corrected in "Goals" and "Pre-mortem" | S10 |
| 15 | Three reds and two slates lie on top of each other; 42, 47 and 72 have no number | minor, execution | `options.png`, rows Red and Slate | A column of their own, with numbers | L, V9 |
| 16 | The outer columns have no edge on the page | minor, execution | `options.png`, 94 in light, 24 in dark: Lc 0 | A line of 1 px in the grey of a control | V7 |
| 17 | `artwork.png` says "this row" of two, and shows other steps in light than in dark | minor, composition | both halves | The same four steps on both; "these two families. No artwork uses them yet" | L, V10 |
| 18 | The distances of `vision.png` have no scale, and typical sight is missing | minor, composition | second line of each panel | The scale in the band; a first panel "As most people see it" | V11 |
| 19 | The titles of `signed-page.png` contradict the picture | minor, execution | "so it stays grey", over coloured lines | "all four should be grey"; "before and after: the same" | V12 |
| 20 | Three panels of `forced.png` have one title, and none says what forces the colours | minor, execution | `forced.png` | Three titles | L |

One part of a fix is not made: V5 asked for the near pairs at the size of a mark on the plate. The critic drew them (`marks.png`, not kept), and the table says the same.

**The answer to the user's question, "what does who uses Armorer see change"**: with the increments that ship now, nothing on a page, nothing in the style sheet, nothing in the JSON. Who makes Armorer sees ten families where there were eight steps.

Asked to `manager-sessioni-claude`, on the delegation of the user, on 2026-12-25:

| Question | Recommended | Answer |
| --- | --- | --- |
| Finding 12. Ship: A, 1 and 2 now, and 3 with 4; B, 1 to 3 now | A | **A**, by the manager session |
| Finding 2. The word for 245: A, "Azure", with Flux Blue named in Slate; B, "Blue" | A | **A**, by the manager session |
| Two lines for the bar of `/sistema-progetta`, below | add | **waiting for the yes of the user** |

## Character

What must survive, and did:

- The muted rows, their constant hue, and their ends leaning to Void Black and Paper White.
- One violet outside its own row, that nothing else reaches: the most vivid step has 71% of its chroma.
- Words in ink, names at the ends of the lines, a marker for each series.
- The count of what has no use, never hidden to make the palette look more useful.

## Before and after

Before, in `.ai-docs/reports/systems/2026-12-25-full-palette/`; after, in `…-2/`, under the same names.

| Plate | Improved | Worsened | The character held |
| --- | --- | --- | --- |
| `now.png`, new | says in one look what changes, for whom, and when | one plate more | yes |
| `options.png` | names, numbers, jobs, brand, neutrals, a true key | busier, and 176 px taller; the discs of the brand no longer sit inside their own row, which was the best-looking detail | yes |
| `series`, `page`, `page-2x`, `states`, `forced`, `guard`, `places` | a band says that they wait; `forced` has a title for each panel | the band breaks the look of a real page | yes: nothing under the band changed |
| `vision.png` | a scale, and typical sight to compare with | 748 px wider | yes |
| `artwork`, `signed-page`, `later` | true titles; the same steps on both grounds | nothing seen | yes |

## Independent critique

- Level: full, because the work designs four published roles.
- Critic: `.claude/agents/critic-visivo.md` for what is seen, numbers V; `.claude/agents/critic.md` for the system, the drafts of the code and the words, numbers S.
- Count V: 12 findings: 12 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 179,609 tokens, 2.8 minutes.
- Count S: 10 findings: 10 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 180,383 tokens, 4.2 minutes.
- Only the critics found 4, 5, 8 to 14, 16, 18 and 19: twelve of twenty. Only the lead found 20.

### Brief

Both, word for word, in `2026-12-25-design-systems-full-palette/critique.md`.

### Reply

Both, word for word, in the same file.

### Verdicts

Each was looked at again at its render, or run again on the drafts. S7 and S8 are minor for S and important for L and V: the higher gravity counts.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| V1, S7 | Accepted, as finding 2 | the rule file; the chroma measured again | `bar:` line 4 of the first round, waiting: a plate is read once with the report closed |
| V2 | Accepted, as 3 | `theme/light.tokens.json`, `color.mark.node` | `bar:` the same line 4 |
| V3 | Accepted, as 1 | the two hashes, taken again | `bar:` line 6 below |
| V4 | Accepted, as 5 | the reference `geist-colors` beside the plate | `held:` `.ai-docs/crit.md`, "The level references" |
| V5, S8 | Accepted, as 6 | `source/results/near.txt` of the second round: 116 pairs of 585 under 0.04, as V counted | `held:` `.claude/skills/sistema-progetta/SKILL.md`, "names each cost the report writes of what is signed" |
| V6 | Accepted, as 4 | 22 steps counted | `work:` a count on a plate is taken from the token files by the script that draws it, which now fails when it is wrong |
| V7 | Accepted, as 16 | seen | — |
| V8 | Accepted, as 7. The two lost sentences on the reds are not written back: what a red is for is in the role that takes it; the order of the families in the file is that of the formatter | the descriptions of `color.action.destructive.pressed` and `color.state.error` | — |
| V9, V10, V11, V12 | Accepted, as 15, 17, 18, 19 | the plates of the second round | — |
| S1 | Accepted, as 8 | the changelog of the draft | `held:` `CHANGELOG.md`, "every change to a name, a value or a meaning" |
| S2 | Accepted, as 7 | the false uses planted again: caught by the new test alone | `bar:` line 6 below |
| S3 | Accepted, as 9 | ADR 0130 read again | `work:` a condition that removes something is tried on each thing it can remove |
| S4 | Accepted, as 10. The 0.018 is exact; on the colours of the screen it is 0.020 | both ADRs; measured again | `bar:` line 7 below |
| S5 | Accepted, as 11 | `299.94` and `59.94` planted again: refused | `held:` the same file, "one fault for each way the criterion can break" |
| S6 | Accepted, as 12 | `source/results/greys.txt`, a wider search than the critic's, with the same end | `held:` principle 10 |
| S9, S10 | Accepted, as 13, 14 | the drafts and the second round | — |

The two lines, word for word, for "Role and bar" of `.claude/skills/sistema-progetta/SKILL.md`. They join the five of the first round, and the user decides on the seven together:

6. "- What an increment ships is true with that increment alone: a description, a changelog line or a doc never names a use that a later one brings."
7. "- An ADR that replaces another answers each reason the old one gave, and quotes each line of an ADR in force that it wins on."

### Rebuttal

None: no blocking or important finding was rejected.

## Sources

- The work, its plates and its `source/`; the drafts of its increments, in a scratch copy, before and after the fixes.
- The brief `.ai-docs/reports/briefs/2026-12-19-colour-language.md`; ADRs 0005, 0009, 0016, 0018, 0024, 0080, 0103, 0108, 0129, 0130, 0131.
- The level references captured on 2026-12-19, `tailwind-colors`, `geist-colors`, `atlassian-color-roles`, `datawrapper-colors`, `owid-life-expectancy`, and on 2026-12-25, `carbon-data-palettes`, `atlassian-data-colour`.
- Chrome Headless Shell 159.0.8154.112 for the plates; Go 1.27.5, golangci-lint 2.16.0, Python with Pillow and NumPy. No page of the web was read in this run.

Not verified:

- `distill-momentum` was not looked at again.
- A reader who does not know the work: the first look of the critics is the nearest there was.
- A person with a deficiency of colour vision, a printed sheet, and any browser but Chrome.
- The Figma file was read for its colours on 24 and 25 December, not again in this run.
