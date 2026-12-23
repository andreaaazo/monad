<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Research of open-source typefaces for titles and serif passages, 2026-12-23

- Skill: /ricerca-analizza
- Commit: `b58f4b5` in the worktree `.claude/worktrees/open-source-typefaces`.
- Decision it serves: ADR 0028. DIN Next W1G and Tiempos are no longer fixed; Inter and JetBrains Mono stay (the user decided).

## Summary

- **The question:** which open families can take the place of DIN Next W1G in titles and Tiempos Text in serif passages, judged as a system of four with Inter and JetBrains Mono? Landscape, normal level.
- **Two title families are equally near to DIN Next W1G, in different ways.** Barlow keeps the length of Main's lines. DINish keeps the tailed "l", stands further from Inter, and is still maintained. Literata is the serif that changes a page least.
- **The size fails before the family does.** ARC Gold asks for an x-height of 9 px in content text. No family reaches it at Main's 16 px, today's four included. At 18 px, Tiempos and five of the nine serifs measured reach it with no adjustment.
- **The names of the weights do not carry over.** DIN Next W1G Medium has the stroke of Barlow SemiBold (600), and of about 630 in DINish.
- **The user's choice for the type brief:** Barlow and Literata. This report recommended DINish and Literata ("To decide").

## Questions

| What must we learn? | What waits on it |
| --- | --- |
| Which families may a public repository hold, by a licence read at its origin? | Which ones can be candidates at all (ADR 0028) |
| Which pair keeps Controlled Performance in Brand, Evidence and Product beside Inter and JetBrains Mono? | The mandatories of the type brief |
| Does the pair read at 18 px, and at ARC Gold? | The sizes of the type brief, and the open point on 18 or 16 px in `.ai-docs/topics/design.md` |
| What changes in Main if a family changes? | How much of the type specification has to be set again |

## Method

- **Terms.** *x-height*: the height of a lowercase x, as a share of the font size. *Stem*: the thickness of a vertical stroke. *Overlap*: how much of two letters coincide when both are scaled to the same height and centred, averaged over a–z, A–Z and 0–9; 1 is identical. *Optical size* (`opsz`): an axis that redraws a font for small or large sizes. *Tabular figures*: digits of one width, so that columns line up. *Reserved Font Name* (RFN): a name that the licence forbids to a modified version.
- **Long list.** 38 sans and 34 serif families, chosen by hand: DINish from its own repository, the others from the Google Fonts catalogue at commit `ba5b6e57f9ba` (2026-12-18). Each was measured against DIN Next W1G or Tiempos Text at the same nominal weight (`source/measures-long.json`); 26 sans and 28 serifs were rendered on one text.
- **The cut.** It was made by eye on those renders. Checked on the measures afterwards, it equals these rules:
  - *titles:* the four highest overlaps with DIN Next W1G Bold (Barlow 0.859, IBM Plex Sans 0.841, Overpass 0.825, DINish 0.820), and Sofia Sans, whose README names the early "technical sans serifs" as its source;
  - *serifs:* an x-height of 9 px at 18 px or less, a drawn italic and a weight 500 for the secondary ink, then the four highest overlaps with Tiempos Text (Literata, IBM Plex Serif, Merriweather, Noto Serif). Source Serif 4 is added, since its optical size can bring it to 9 px;
  - *measured in full but outside the systems:* STIX Two (0.779) and Charis (0.759), the two serifs with the highest overlap, need 19.0 and 18.7 px, and Charis has no weight 500; PT Serif has no 500; Archivo, Mona Sans and Geist show how near a recent grotesque comes to Inter. Overpass is in no system, for finding 5.
- **Matched weights.** Title weights are the ones whose stems equal, at the same font size, those of DIN Next W1G 500 and 700.
- **Systems.** Five pairs, each with Inter and JetBrains Mono, in Brand, Evidence and Product, with the signed colour tokens: `text.display` above 36 px, `text.primary` below. The numbers in them are those of the boot benchmark of monados.
- **Tools.** Chromium 159 headless at scale 1; fontTools 4.61.1, HarfBuzz through uharfbuzz 0.52.0, Pillow 12.0.0; `apca-w3` 0.1.9; `gh api` and `curl`, read only. The scripts, the hash and the origin of each measured file are in `source/`.
- **Limits.**
  - No reader took part: nothing here measures reading speed, comfort or how the brand is perceived.
  - Overlap measures the likeness of single letters, not quality, rhythm or tone.
  - One screen density (scale 1), one engine, Linux rendering.
  - The measured files are those of Google Fonts, whose version can trail the project's own: Barlow 1.408 against 1.422, Source Serif 4.004 against 4.005. JetBrains Mono is measured on the file of Google Fonts and rendered on the installed 2.304.
  - The long list was picked by hand, so a good family may be missing from it.
  - The captions in the renders keep Main's 13 px, under ARC's minimum for content text.

## Evidence

### Licence and upkeep

Each licence is the SIL Open Font License 1.1, read in the repository of the font at the commit named in "Sources"; PT Serif has no repository, and only its copy in Google Fonts was read.

| Family | Reserved name | Last commit | Commits in 24 months, by authors | Open issues | Last release |
| --- | --- | --- | --- | --- | --- |
| DINish | none | 2025-11-03 | 55 by 1 | 6 | 4.007, 2025-11-03 |
| Barlow | none | 2020-07-09 | 0 | 52 | 1.422, 2019-07-16 |
| Sofia Sans | none | 2023-01-12 | 0 | 12 | none |
| IBM Plex Sans, Serif | "Plex" | 2026-12-21 | 24 by 6 | 85 | Plex Sans 1.3.6, 2026-11-18 |
| Overpass | none | 2021-09-10 | 0 | 47 | 3.0.5, 2021-07-28 |
| Source Serif 4 | "Source" in Adobe's licence; none in the licence that Google Fonts ships | 2026-09-13 | 4 by 1 | 45 | 4.005R, 2023-01-20 |
| Literata | none | 2023-05-19, repository archived | 0 | 14 | 3.103, 2023-05-19 |
| Merriweather | "Merriweather" | 2024-01-09 | 0 | 52 | none |
| Noto Serif | none | 2026-12-17 | 64 by 7 | 169 | 2.015, 2024-11-20 |
| STIX Two Text | "TM Math" | 2026-03-19 | 6 by 1 | 114 | 2.13b171, 2021-05-26 |
| Newsreader | none | 2021-03-01 | 0 | 8 | none |
| Charis | "Charis", "SIL" | 2026-12-18 | 100 or more by 4 | 8 | 7.000, 2025-06-02 |
| Archivo | none | 2026-09-02 | 21 by 1 | 7 | none |
| Mona Sans | "Mona" | 2026-09-29 | 99 by 4 | 29 | 2.0.27, 2026-05-19 |
| Geist | none | 2026-12-10 | 100 or more by 12 | 61 | 1.10.0, 2026-12-10 |
| Inter, which stays | none | 2024-11-19 | 0 | 155 | 4.1, 2024-11-16 |
| JetBrains Mono, which stays | none | 2025-01-31 | 2 by 2 | 213 | 2.304, 2023-01-14 |

### Titles, at the weights that match DIN Next W1G

Each pair of values is Medium, then Bold.

| Family | Weights | Width of a line of words | Width of a line with figures | Overlap with DIN Next | Overlap of Bold with Inter Bold |
| --- | --- | --- | --- | --- | --- |
| DIN Next W1G | 500, 700 | 1, 1 | 1, 1 | 1, 1 | 0.805 |
| Barlow | 600, 700 | 1.000, 0.997 | 0.983, 0.981 | 0.841, 0.859 | 0.807 |
| DINish | 630, 780 | 0.961, 0.957 | 0.926, 0.926 | 0.845, 0.849 | 0.739 |
| IBM Plex Sans | 520, 660 | 1.048, 1.055 | 1.062, 1.063 | 0.799, 0.832 | 0.852 |
| Overpass | 590, 830 | 1.050, 1.071 | 1.043, 1.062 | 0.836, 0.847 | 0.825 |
| Sofia Sans | 670, 800 | 0.993, 0.992 | 0.992, 0.997 | 0.773, 0.808 | 0.840 |
| Archivo | 540, 710 | 1.027, 1.068 | 1.030, 1.066 | 0.719, 0.756 | 0.850 |
| Mona Sans | 540, 660 | 1.097, 1.105 | 1.052, 1.058 | 0.693, 0.747 | 0.856 |
| Geist | 520, 660 | 1.073, 1.093 | 1.056, 1.076 | 0.743, 0.781 | 0.878 |

| Family | Axes of the measured files | Italic | Tail on the "l" | Missing from the technical signs | Greek, Cyrillic |
| --- | --- | --- | --- | --- | --- |
| DIN Next W1G | none | drawn | yes | → ← ′ ″ | yes, yes |
| Barlow | none; nine weights | drawn | no | → ← | no, no |
| DINish | weight, width, slant | by the slant axis, 12° | yes | ≤ ≥ ≈ ≠ Ω → ← √ ∞ ∑ ∆ | no, yes |
| IBM Plex Sans | weight, width | drawn | yes | none | yes, yes |
| Overpass | weight | drawn | no | none | no, yes |
| Sofia Sans | weight | drawn | no | ′ ″ | yes, yes |

All have tabular figures; they are the default in DIN Next W1G and IBM Plex Sans, and `tnum` in the others. All have every sign of Main's type specimen, which shows no italic for titles. JetBrains Mono has the tail on the "l"; Inter has not. Barlow's README names a variable font and three widths; DINish has the width as an axis.

### Serifs, at 400 and 18 px

| Family | x-height | Size where it is 9 px | Width of a passage | Overlap with Tiempos | Angle of the italic | Axes | Missing from the technical signs |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Tiempos Text | 0.530 | 17.0 | 1.000 | 1 | 11° | none | µ → ← ′ ″ |
| Literata | 0.508 | 17.7 | 1.006 | 0.755 | 2° | optical size, weight | none |
| IBM Plex Serif | 0.517 | 17.4 | 1.011 | 0.752 | 14° | none | Ω |
| Noto Serif | 0.537 | 16.8 | 1.025 | 0.717 | 12° | weight, width | ≤ ≥ ≈ ≠ → ← √ ∞ ∑ ∆ |
| Merriweather | 0.555 | 16.2 | 1.029 | 0.738 | 7.8° | optical size, weight, width | none |
| PT Serif | 0.500 | 18.0 | 0.960 | 0.742 | 12° | none, 400 and 700 only | → ← ′ ″ |
| Source Serif 4, optical size 10 | 0.502 | 17.9 | 1.054 | 0.713 | 12° | optical size, weight | none |
| Source Serif 4, automatic optical size | 0.482 | 18.7 | 0.977 | 0.739 | 12° | as above | none |
| Charis | 0.482 | 18.7 | 0.968 | 0.759 | 11° | none, 400 and 700 only | none |
| STIX Two Text | 0.473 | 19.0 | 0.911 | 0.779 | 12° | weight | ≤ ≥ ≈ ≠ → ← √ ∞ ∑ ∆ |
| Newsreader | 0.427 | 21.1 | 0.870 | 0.674 | 17° | optical size, weight | Ω → ← √ ∞ ∑ ∆ |

All have tabular figures. Beside the two families that stay, at the same font size:

| Family | x-height, by Inter | x-height, by JetBrains Mono | Stem, in em |
| --- | --- | --- | --- |
| Inter | 1 | 0.99 | 0.088 |
| JetBrains Mono | 1.01 | 1 | 0.090 |
| Tiempos Text | 0.98 | 0.96 | 0.092 |
| Noto Serif | 0.99 | 0.98 | 0.093 |
| Literata | 0.94 | 0.92 | 0.093 |
| IBM Plex Serif | 0.95 | 0.94 | 0.083 |
| Source Serif 4, optical size 10 | 0.92 | 0.91 | 0.095 |
| Merriweather | 1.02 | 1.01 | 0.107 |

Inter reaches 9 px at 16.6 px, JetBrains Mono at 16.4 px.

### ARC Gold

- The rule: "The minimum font size for content text is 18px, based on an x-height ratio of 0.5 (minimum x-height of 9px)". The same page also says "Minimum font size 16px" in its list of values for Gold.
- The tables of APCA are written for a reference font. A font is compared with it for size, by the ratio of the x-heights, and for weight, by eye: the Font Weight Test. Barlow is one of the references: "Reference fonts for comparison currently include Helvetica Neue, Helvetica, Barlow, and Arial". The page names other fonts, without Barlow, in its instructions for the test.
- **Serif text.** The smallest size for the signed pairs, each ink at its signed weight, from the lookup of `apca-w3` 0.1.9:

| Pair, on the page | Lc | Barlow | Literata | Source Serif 4, optical size 10 | IBM Plex Serif | Noto Serif | Merriweather |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Primary ink at 400, light | 96.8 | 15.5 | 15.4 | 15.6 | 15.2 | 14.6 | 14.1 |
| Secondary ink at 500, light | 85.4 | 15.6 | 15.6 | 15.7 | 15.3 | 14.7 | 14.2 |
| Primary ink at 400, dark | −96.0 | 15.5 | 15.4 | 15.6 | 15.2 | 14.6 | 14.1 |
| Secondary ink at 500, dark | −77.9 | 16 | 15.9 | 16.1 | 15.7 | 15.1 | 14.6 |
| Primary ink at 400, Brand | −96.7 | 15.5 | 15.4 | 15.6 | 15.2 | 14.6 | 14.1 |
| Secondary ink at 500, Brand | −78.5 | 16 | 15.9 | 16.1 | 15.7 | 15.1 | 14.6 |

  The ratio of the x-heights is measured at 400 and applied at 500 too.
- **Titles.** Above 36 px, Gold caps the contrast at Lc 90: `text.display` gives 85.4 in light, −85.8 in dark and −86.5 in Brand. From 20 to 36 px, `text.primary` at 500 asks for 15 px. Every title size of Main passes in every family.
- `weight-test.png`: at equal x-height, at Lc 90 and at Lc 30, each of the six serifs at 400 looks at least as dark as Barlow 400.

### Renders

Each at its size of use, the original beside the candidate.

The 18 renders set text in DIN Next W1G or Tiempos Text beside the candidates, and the owner's licences for publishing such images are not verified. They stay outside the repository, in `~/.local/share/armorer/research/2026-12-23-landscape-open-source-typefaces/`, made again by `source/pages.py` and `source/render.sh`.

| Render | What it shows |
| --- | --- |
| `long-titles-1.png`, `long-titles-2.png` | 26 sans of the long list, at nominal weights |
| `long-serifs-1.png`, `long-serifs-2.png` | 28 serifs of the long list |
| `titles.png` | the short list of titles at 76, 49, 25 and 20 px |
| `serifs.png` | the short list of serifs, with STIX Two and Newsreader, at 31, 18 and 13 px, roman and italic, beside Inter |
| `letters.png` | the letters that tell the families apart, enlarged to 72 px, the serifs at their text cut |
| `harmony.png` | each system in one block: a title, then one sentence in the serif and in Inter, both with JetBrains Mono inside |
| `brand.png` | the six systems on Void Black |
| `evidence-a.png` to `evidence-e.png` | today's system on the left, a candidate on the right, light |
| `evidence-b-dark.png`, `evidence-e-dark.png` | the same in dark, for B and E |
| `product.png` | the six systems in a panel of a tool; no serif, as Main asks |
| `weight-test.png` | the Font Weight Test against Barlow 400 |

| System | Titles | Serif |
| --- | --- | --- |
| Today | DIN Next W1G | Tiempos Text |
| A | DINish | Source Serif 4 |
| B | Barlow | Literata |
| C | IBM Plex Sans | IBM Plex Serif |
| D | Sofia Sans | Noto Serif |
| E | DINish | Literata |

## Findings

Each has what was observed, then the reading of it.

1. **The licence does not narrow the short list; the reserved names do.** Observed: all are under the SIL Open Font License 1.1. Plex and Merriweather reserve their name; STIX Two reserves "TM Math", which is not its own; Source Serif 4 reserves one in Adobe's own licence and none in the copy of Google Fonts. SIL's FAQ counts subsetting as a modification, and allows an unchanged font to be compressed as WOFF2 under its name. Reading: with a reserved name, Armorer ships the files as they are, or renames the font to subset it.
2. **Barlow and DINish are equally near to DIN Next W1G, in different ways.** Observed: their overlaps are within 0.010 of each other, in Medium and in Bold. Barlow keeps a line of words within 0.3% and one with figures within 2%; DINish is 4% shorter, and 7% with figures. DINish has the tail on the "l" of DIN Next W1G, which `brand.png` shows twice in "Controlled"; Barlow has the straight "l" of Inter. Reading: Barlow keeps Main's layout, DINish keeps more of its character.
3. **DINish stands furthest from Inter in the short list.** Observed: the overlap of its Bold with Inter Bold is 0.739, against 0.805 for DIN Next W1G and 0.807 for Barlow. Reading: DINish tells the title from the body more than Main does today; Barlow tells it as much.
4. **The recent grotesques come close to Inter.** Observed: at matched weights Mona Sans reaches 0.856 and Geist 0.878; IBM Plex Sans is at 0.852. Reading: beside Inter they weaken the contrast between title and body, so none of the recent ones is in a system.
5. **Some families bring associations that Main refuses, or another brand's.** Observed: Saira and Exo 2 have squared curves and cut joints in `long-titles-1.png`; Main refuses "Cyberpunk or gaming-coded". Overpass cuts its strokes at an angle, visible at 76 px in `titles.png`. IBM calls Plex "our corporate typeface family" and "distinctly IBM". Literata began as "the brand typeface for Google Play Books". Reading: Saira, Exo 2 and Overpass are out. Main sets Independent at 5 of 7, which counts against both Plex and Literata; more against Plex, which its owner still presents as its voice, in titles as well as in text.
6. **Literata is the serif that changes a page least.** Observed: a passage keeps its length within 0.6%; no technical sign is missing; no name is reserved; its stem is within 0.005 em of those of Inter and JetBrains Mono; the x-height reaches 9 px at 17.7 px with no setting. Its italic leans 2°, against the 11° of Tiempos, and it joins "Th" by default. Reading: emphasis in Literata comes from the shape of the letters more than from the slant, so it is quieter.
7. **Source Serif 4 needs one setting to pass.** Observed: with its automatic optical size, the x-height at 18 px is 8.7 px; with the optical size fixed at 10 it is 9.0 px, and the passage becomes 5.4% longer than in Tiempos. Reading: it passes, but only if the setting is part of the token; without it the text falls under 9 px in silence.
8. **Noto Serif matches Inter and JetBrains Mono best, and lacks the signs of comparison.** Observed: its x-height is within 2.4% of both. In its file, as in that of STIX Two, ≤ ≥ ≈ ≠ are missing. Reading: in Evidence, a passage that states a threshold would borrow the sign from another font.
9. **16 px fails in every family.** Observed: the x-height is 9 px at 16.6 px in Inter, 16.4 px in JetBrains Mono, 17.0 px in Tiempos and 16.2 px in Merriweather, the largest. Main sets Serif Text, Body Large and Mono at 16 px. Reading: if ARC's 9 px is the rule, no choice of family saves the 16 px steps for content text; the scale has to move.
10. **The weights and the line boxes have to be set again.** Observed: see the matched weights above. The baseline, computed from the ascent and descent of each file as (line height − (ascent + descent) × size) / 2 + ascent × size, falls on a 76/84 px line 11.4 px lower in Barlow than in DIN Next W1G, 10.8 in DINish, 9.5 in IBM Plex Sans, 3.8 in Sofia Sans and 0 in Overpass; `titles.png` shows it. The serifs stay within 1 px at 18/28. Reading: Main's spacing above and below titles was tuned to a font that sits high in its box, and needs a new pass whatever the choice.
11. **Low upkeep does not separate the candidates from what stays, but it leaves the corrections to Armorer.** Observed: Barlow has had no commit since 2020 and has 52 open issues; the repository of Literata is archived; Inter had no commit in 24 months, JetBrains Mono two. Reading: a finished typeface can rest. A fault found later in Barlow or Literata is Armorer's to correct, which their licences allow under the same name, since neither reserves one.

### The systems compared

| Criterion | A: DINish, Source Serif 4 | B: Barlow, Literata | C: IBM Plex Sans, Serif | D: Sofia Sans, Noto Serif | E: DINish, Literata |
| --- | --- | --- | --- | --- | --- |
| Licence: may be corrected under its own name | yes; Source Serif 4 in doubt | yes, yes | no, no | yes, yes | yes, yes |
| Likeness to Main, measured and seen | near; lines 4% shorter; tailed "l" | near; lines as today; straight "l" | further; lines 5% longer; tailed "l" | further; lines as today; straight "l" | near; lines 4% shorter; tailed "l" |
| Controlled Performance, a reading from Main's words: "maximum visual presence, scale, and authority" for titles, "warmer, more editorial, human, and premium" for the serif | titles yes; the serif is drier than warm | both yes | titles neutral; the serif cool and light | soft corners lower the authority; the serif plain | both yes |
| Title apart from Inter (today 0.805) | 0.739 | 0.807 | 0.852 | 0.840 | 0.739 |
| With JetBrains Mono | the "l" agrees; the serif is 9% smaller | the "l" differs; the serif is 8% smaller | the "l" agrees; the serif is 6% smaller and lighter | the "l" differs; the serif is the closest | the "l" agrees; the serif is 8% smaller |
| Content text at 18 px, ARC Gold | with the optical size fixed | yes | yes | yes | yes |
| Titles, ARC Gold | yes | yes | yes | yes | yes |
| Tabular figures | yes | yes | yes, by default | yes | yes |
| Signs missing, titles; serif | ≤ ≥ ≈ ≠ and arrows; none | arrows; none | none; Ω | ′ ″; ≤ ≥ ≈ ≠ and arrows | ≤ ≥ ≈ ≠ and arrows; none |
| Greek, Cyrillic in titles (the project supports English) | no, yes | no, no | yes, yes | yes, yes | no, yes |
| Weights and axes | variable; variable | nine static weights; variable | variable; static | variable; variable | variable; variable |
| Italics: titles; serif | slanted; drawn, 12° | drawn; drawn, 2° | drawn; drawn, 14° | drawn; drawn, 12° | slanted; drawn, 2° |
| Upkeep, commits in 24 months | 55 by 1; 4 by 1 | 0; 0, archived | 24 by 6 | 0; 64 by 7 | 55 by 1; 0, archived |

## Opportunities

- From 2 and 6: how might we change two families and leave Main's lines as they are? Barlow and Literata.
- From 2: how might we give the Brand context a stronger voice with a condensed cut? Barlow and DINish both have one, and the typography reference that Main groups under Controlled Performance (`606:59`) is set in a heavy condensed sans.
- From 7 and 9: how might we keep the 18 px of ADR 0006 and also protect a family with a small x-height? 18 px stays the floor, and a family under 9 px of x-height at 18 goes up.
- From 10: how might we keep a change of family from moving a layout? Trim the line box to the capital height and the baseline, so that spacing no longer depends on the font's own metrics.
- From 11: how might we rest on projects that no longer move? Pin the files by hash, and record that Armorer may correct them.

## Open questions

- Does the serif read as "warmer, more editorial, human, and premium", as Main asks? Only people can answer: a preference test on `evidence-b.png` and `evidence-a.png`, when the owner allows studies.
- Main sets the title of its selected direction (`707:68`) in a sans close to Inter, not in DIN Next W1G. Is that intended? The owner knows.
- Does the choice hold at scale 2, on macOS and on Windows? The type brief should render it there.

## To decide

| Question | Recommendation | Answer of the user, 2026-12-23 |
| --- | --- | --- |
| Which pair goes to the type brief? | DINish and Literata (E): as near to DIN Next W1G as Barlow, with its tailed "l", further from Inter, variable and maintained. It loses on the length of the lines, on ≤ ≥ ≈ ≠ in titles, and on having one author | Barlow and Literata (B). User's decision, in ADR 0028 |
| A line for "Role and bar" of `.claude/skills/ricerca-analizza/SKILL.md`: "Every criterion the request names has its finding, or a limit that says why it has none, and its row in the table that compares the options." It would have caught findings 3, 4 and 9 of the critique | add it | add it; written in this run |

What the choice leaves to the type brief: Medium titles at SemiBold 600; arrows in titles from another font; `tnum` asked for by name, since Barlow's figures are proportional by default; the spacing around titles, since the baseline falls 11.4 px lower at 76/84; and how a straight "l" tells itself from an "I".

## Independent critique

- Level: normal, because a landscape informs the next brief (`.ai-docs/critique.md`).
- Critic: `.claude/agents/critic.md`.
- Count: 12 findings, one of them split: 12 accepted, 1 rejected, 0 to decide; 1 withdrawn after the rebuttal. Cost: 165,458 tokens, 3 minutes.
- The brief, the reply and the rebuttal, word for word: `.ai-docs/reports/research/2026-12-23-landscape-open-source-typefaces/critique.md`. The critic read a draft that recommended Barlow and Literata; its finding 1 moved the recommendation to DINish and Literata.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: weights matched by the stem at the same font size; every title remeasured and rendered again | rerun: DINish 630 and 780 give 0.110 and 0.140 em, against 0.112 and 0.140; the overlap in Bold rises from 0.835 to 0.849 | `work:` |
| 2 | Accepted: lines with figures measured apart, the claim corrected | `measures.json`: Barlow 0.983 and 0.981 with figures | `held:` `.ai-docs/principles.md`, principle 19 |
| 3 | Accepted: the 76 and 49 px titles take `text.display`; the contrast of titles is in the report | `arc.mjs`: Lc 85.4, −85.8 and −86.5, under the cap of 90 | `bar:` the line of "To decide", with this case |
| 4 | Accepted: `harmony.png`, the table beside Inter and JetBrains Mono, and a row for each system | `measures.json` | `bar:` the same line |
| 5 | Accepted: the measures of the long list are kept, and the cut is stated with its reasons | `source/measures-long.json` | `held:` `.ai-docs/README.md`, "An argued choice" |
| 6 | Accepted: Literata's origin named, one test for both | the README of `googlefonts/literata` at `0c2761b727a1`, line 5 | `held:` `.ai-docs/README.md`, "An argued choice": each option in a matrix of the same drivers |
| 7 | Accepted: `design.md` states only what the page says and leaves the rule to the type brief; the opportunity keeps 18 px as the floor | `git diff` of `.ai-docs/topics/design.md`; ADR 0006 | `held:` `.ai-docs/README.md`, "Only the facts of today" |
| 8a | Accepted: the table shows each ink at its signed weight | `contrast.json` of the colour foundations: secondary ink at 500 | `work:` |
| 8b | Rejected: system A does pass for secondary ink in dark | at 500 the lookup gives 16.1 px, under 18 | |
| 9 | Accepted: Greek, Cyrillic, italics and upkeep are rows of the comparison | "The systems compared" | `bar:` the same line |
| 10 | Accepted: likeness to Main and the reading of Controlled Performance are two rows, the second from Main's words | "The systems compared" | `held:` `.claude/skills/ricerca-analizza/SKILL.md`, "Observation apart from reading" |
| 11 | Accepted: named in the limits | "Method" | |
| 12 | Accepted: marked as Claude's reading | ADR 0028, "Decision" | |

### Rebuttal

- 8b went back once, with its counter-evidence; the critic withdrew it.

## Sources

- **Main**, the Figma file *Personal Brand → Main*, read on 2026-12-23 through the Figma MCP: Brand Foundations `580:3077`, Color Specification `579:1150`, Typography `516:255`, the references `606:59` and `616:1283`, and `707:37`.
- **Licences, activity and releases**, read on 2026-12-23 with `gh api` and `curl`, each repository at its head: `playbeing/dinish` `a5f3b2a3b932`; `jpt/barlow` `dc2940e2e04e`; `lettersoup/Sofia-Sans` `9a1f0ba30f01`; `IBM/plex` `73100777cf16`; `RedHatOfficial/Overpass` `c580d28bfab7`; `github/mona-sans` `4bc6ba8b354c`; `Omnibus-Type/Archivo` `211127690e8f`; `vercel/geist-font` `d07fbc100403`; `adobe-fonts/source-serif` `80d3f8894c09`; `googlefonts/literata` `0c2761b727a1`; `SorkinType/Merriweather` `4481226b3368`; `notofonts/latin-greek-cyrillic` `2c06cdbe75ce`; `stipub/stixfonts` `bea1dc9a3cc2`; `productiontype/Newsreader` `cfcb4f7af0e5`; `silnrsi/font-charis` `47f4d88b91dd`; `rsms/inter` `353b61b9f443`; `JetBrains/JetBrainsMono` `19371302b95d`.
- **The font files**: `google/fonts` at `ba5b6e57f9ba58c967fbe54dafb5eaa12fcc77c9`, each with its licence beside it, and the release 4.007 of DINish; hashes in `source/fonts.json`.
- **SIL's OFL FAQ**: `OFL-FAQ.txt` in `silnrsi/font-charis`, questions 2.2, 2.5 and 2.6.
- **ARC**: `https://readtech.org/ARC/` and `https://readtech.org/ARC/tests/visual-readability-contrast/`, read on 2026-12-23; `apca-w3` 0.1.9 from npm.
- **The numbers in the renders**: `../monados/docs/benchmarks/boot.md`.
- **Not verified**: the licence of PT Serif at its own origin, which has no repository; only the copy in Google Fonts was read. Whether Google Fonts may drop Adobe's reserved name. DIN Next W1G and Tiempos were measured on the files installed on the owner's machine.
