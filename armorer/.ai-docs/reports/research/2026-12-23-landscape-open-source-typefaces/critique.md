<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Research of open-source typefaces for titles and serif passages, 2026-12-23: the critic's brief, reply and rebuttal

A part of `.ai-docs/reports/research/2026-12-23-landscape-open-source-typefaces.md`. It holds, word for word, what the critic was given and what it returned. The verdicts are in the report. The critic read the draft: its numbers on the weights, and its recommendation, are those before the revision.

## Brief

You are given a piece of desk research and the decision it serves, before they ship. Find what is wrong. Each finding with evidence anyone can rerun. The question for the report: does each insight follow from its evidence, and is any reading presented as an observation?

Work in the worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/open-source-typefaces`; the project is its folder `armorer/`, and every path below starts there. Nothing is committed yet.

Read first, whole: `CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/README.md`, `.ai-docs/sources.md`, `.ai-docs/craft.md`, `.ai-docs/topics/design.md`, `README.md`.

The work:
- the draft of the report, `.ai-docs/reports/research/2026-12-23-landscape-open-source-typefaces.md`, with its renders and `source/` in the folder of the same name;
- the ADR `.ai-docs/decisions/0028-the-title-and-serif-families-are-open-again-and-only-openly-licensed-fonts-enter-the-repository.md`, its line in `.ai-docs/decisions/README.md`, the status of ADR 0019, and the diff of `.ai-docs/topics/design.md` (`git diff`).

The bar: those files; the "Role and bar" and the mode `landscape` of `.claude/skills/ricerca-analizza/SKILL.md`; "An argued choice" and "Reports" of `.ai-docs/README.md`; ADRs 0006, 0015 and 0019; the brief `.ai-docs/reports/briefs/2026-12-19-colour-language.md`.

The request of the user, word for word: "landscape I font open source che possono sostituire DIN Next W1G (titoli) e Tiempos Text (passaggi serif) in Armorer. Cambio la mia decisione: le due famiglie non sono più fisse, perché hanno una licenza commerciale, e i loro file non entrano nel repository; registra la decisione, che supera ADR 0019 e la riga "are fixed" di design.md. Inter e JetBrains Mono restano. I candidati devono avere una licenza che permette di pubblicarli in un repository pubblico (SIL OFL 1.1 o equivalente), letta all'origine. Valutali come sistema di quattro famiglie, non uno per uno: aderenza a Controlled Performance e ai contesti Brand, Evidence e Product, armonia con Inter e JetBrains Mono, pesi, corsivi e assi variabili, cifre tabulari, copertura dei glifi, resa a 18 px e nei titoli grandi, contrasto APCA ad ARC Gold, manutenzione del progetto. Mostra i render accanto a DIN Next e Tiempos, sugli stessi testi."

To rerun the evidence:
- The font files are in `~/snap/chromium/common/armorer-typefaces/` (`gf/` the candidates, `ref/` the originals). Copy nothing of `ref/` anywhere.
- The measures: `uv run --no-project --with fonttools==4.61.1 --with pillow==12.0.0 --with numpy==2.3.5 --with uharfbuzz==0.52.0 python source/measure.py ~/snap/chromium/common/armorer-typefaces source/fonts.json <output in a scratch folder>` (12 s).
- The ARC table: `node source/arc.mjs /home/andreaaazo/.claude/jobs/70eb32ed/tmp/arc/package .ai-docs/reports/systems/2026-12-21-colour-foundations/source/pages/armorer.css source/measures.json`.
- The pages as saved, of ARC: `/home/andreaaazo/.claude/jobs/70eb32ed/tmp/arc/*.txt`; the licences and the activity of each repository: `/home/andreaaazo/.claude/jobs/70eb32ed/tmp/lic/`; the READMEs: `/home/andreaaazo/.claude/jobs/70eb32ed/tmp/readme/`. `gh api` and `curl` work, to read only.
- Look at the renders with Read.
- The Figma file cannot be read by you: take what the report says it read there as given, unless a doc of the project contradicts it.

The report has no answers of the user, no "Independent critique" and no final "Critique" of the ADR yet: they are written after your reply.

Rules: no `WebFetch`, no long test, nothing written in the working tree; a scratch folder outside it for any trial.

Return the shape your definition asks for.

## Reply

- Given: the draft report with its renders and `source/`, ADR 0028, its register line, the diff of `design.md`, the saved ARC, licence and README files, and the fonts. Not given: the Figma file, the user's answers, the measures of the long list. The brief carried no author's verdict.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.
- This reply runs past 400 words, because no important finding is dropped. Paths start in `armorer/`; "report" is `.ai-docs/reports/research/2026-12-23-landscape-open-source-typefaces.md`, and `source/` is in the folder of the same name.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The DINish and Barlow comparison is skewed by how weights were matched, so finding 3 presents a setting of the author as a trait of the family.** Stems were matched as a share of x-height, yet the renders use equal font size: DINish 850 is drawn 8% thicker than DIN Next Bold, and Barlow Bold is 5% under the ratio target the others meet. "Tighter, heavier voice", "densest of the six" and "its matching Bold is 850" partly follow from that. | important | `measures.json`, stem × x-height in em: DIN 0.140, Barlow 700 0.142, DINish 850 0.152. My rerun with the functions of `measure.py`: DINish 780 gives 0.140, and its overlap with DIN rises from 0.835 to 0.849 (Barlow 0.859). DINish 650 scores 0.845 against DIN Medium, above Barlow's 0.841. | reproduced | Renders with DINish near 640 and 780 that still look heavier than DIN Next |
| 2 | **"The lines end where those of DIN Next W1G do" is false in `titles.png`, and "line breaks can stay" rests on four sentences with no digits.** Barlow runs 1.5 to 1.8% short on the text with figures, which is what Evidence titles hold. | important | `SENTENCES["title"]` in `source/measure.py`. HarfBuzz, Barlow over DIN: "Asked after 7.34 s" 0.985 in Bold; the line with 2026-12-14 0.986 in Medium. In `titles.png` the first line ends near x = 599 against 608. | reproduced | A width test on Main's real titles, figures included, within 0.3% |
| 3 | **The large titles use the wrong ink and miss ARC Gold, while the report says the renders use "the signed colour tokens".** Text above 36 px must take `text.display`, at Lc 90 or less. The 76 and 49 px titles inherit `text.primary`, at Lc 96.8 on light and −96.7 on Brand. The report gives no contrast result for titles, although the user asked for APCA. | important | `source/pages.py`: `.hero` and `.section` set no colour, and the 31 px `.statement` in `brand()` gets `text-display`. ADR 0014 line 41; `contrast.json` line 57; ARC test page: "Maximum Contrast for fonts larger than 36px: Lc 90". | verified | A colour rule on `.hero` and `.section` that I missed |
| 4 | **Harmony with JetBrains Mono, asked by the user, is never assessed.** Mono appears only for its x-height and upkeep, and no serif is judged against Inter or Mono. "Judged as a system of four" is not delivered. | important | `grep -n -i "jetbrains\|harmon"` on the report; the systems table has only "Title apart from Inter". | verified | A finding that compares each pair with Mono |
| 5 | **The cut from 73 families to the short list cannot be checked.** The report says each was measured, but the measures are not kept and no criterion for the cut is written. The two serifs with the highest overlap, STIX Two (0.779) and Charis (0.759), enter no system; only STIX gets a reason. Overpass is left out with no stated criterion. | important | `measures.json` holds 8 title and 10 serif families, plus two Source Serif settings within those ten rows and the references; Method, "Long list" and "Short list". | verified | The long-list measures and the rule of the cut |
| 6 | **The brand-association test is applied to Plex and not to the recommended Literata.** Plex is marked down as "the voice of another company". Literata's own README says it was "Originally created as the brand typeface for Google Play Books", and the report does not say so. | important | `readme/literata.md`, first paragraph, against finding 5 and system C | verified | A stated reason why one association counts and the other does not |
| 7 | **`design.md` already states as fact what the report still asks the user.** "To decide" asks whether 9 px of x-height may replace 18 px, but the diff writes that "the size that meets them differs by family". ARC says "minimum font size ... is 18px, based on an x-height ratio of 0.5", which can also mean 18 px as a floor. The change would allow Inter at 16.6 px and Merriweather at 16.2 px, looser than the "stricter, 18 px" of ADR 0006, which the user decided. The report does not name that loosening. | important | `git diff` of `design.md`, "Open points"; ADR 0006, Risks; `ARC_.txt:340` | verified; the second reading of ARC is inferred | ARC text allowing content text under 18 px at Gold when the x-height is 9 px |
| 8 | **System A is marked as passing at 18 px, but the report's own table says it does not for one pair.** Source Serif 4 at optical size 10 needs 18.1 px for secondary ink in dark, and `craft.md` forbids rounding toward a threshold. | important | Report, ARC table, "Secondary ink, dark"; rerun of `arc.mjs`: 18.1 | reproduced | A rule that secondary ink never sets content text |
| 9 | **B's losses are missing from the table that decides.** Barlow has no Greek or Cyrillic, which DIN Next has, and Literata's repository is archived; both appear only in earlier tables. The title table has no italics, though the user asked for them. | important | Report, "The systems compared", against "Licence and upkeep" and "Titles" | verified | Those rows in the comparison |
| 10 | **"Nearest to Main" stands in for "fits Controlled Performance".** That row, under "seen in the three contexts", is the author's reading, and likeness to DIN Next is a proxy. The Limits say overlap does not measure tone. | important | Report, systems table row 2; Limits, second point | inferred | An argument from Main's own words for each system |
| 11 | JetBrains Mono was measured at 2.211 but rendered at 2.304, and Limits does not say so. | minor | `source/fonts.json`, `source/pages.py`, name tables of both files | reproduced | none |
| 12 | ADR 0028 is "Decided by: user", yet the rule that commercial-font renders ship as images is not in the request and is not marked as Claude's. | minor | ADR 0028, Decision, "Until the type brief"; the request | verified | The user's words for it |

Two more minor ones are left out: the count of "6 serifs", and STIX's reserved name "TM Math", which is not the name of the family.

- Runner-up: DINish with Literata (E). At equal stroke thickness DINish is about as near to DIN Next as Barlow, stands further from Inter (0.739 against 0.807), and is variable, with a slant axis, a width axis and Cyrillic. It had 55 commits in 24 months; Barlow had none. Its real losses are lines about 4% shorter, the missing ≤ ≥ ≈ ≠, and one author. The report recommends A as the alternative and never says why E loses.
- Right as it is:
  - `measure.py` gives a `measures.json` identical byte for byte, and `arc.mjs` gives the figures of the ARC table.
  - The reserved names, commits, issues and releases I compared match the saved licences and API output.
  - The baseline shifts of finding 10 match the files' vertical metrics.
  - The two test greys of `weight-test.png` measure Lc 90.1 and 29.9, and the serifs do look at least as dark as Barlow.
  - The FAQ reading on subsetting and WOFF2 is faithful to questions 2.2 and 2.6.
  - "Five of the nine serifs" reaching 9 px at 18 px is correct.
  - ADR 0028 carries out the user's decision, quotes both lines of the brief correctly, and calls its unproven mitigations hopes. The status of 0019 and the register line are in order.

## Rebuttal

Sent to the critic:

Finding 8, sent back in part, with its counter-evidence.

Accepted (8a): the ARC table of the report showed secondary ink at weight 400, which misleads. It now shows each ink at its signed weight.

Rejected (8b): that system A does not pass at 18 px. The signed rule for `color.text.secondary` is weight 500 or heavier: `.ai-docs/reports/systems/2026-12-21-colour-foundations/source/tokens/contrast.json`, the entry `"fg": "color.text.secondary"`, `"weight": 500`, `"why": "Secondary ink, at weight 500 or heavier."`. At 500 the lookup of `apca-w3` 0.1.9 gives 16 px in Barlow for Lc -77.9, and Source Serif 4 at optical size 10 has a ratio of 1.008: 16.1 px, under 18. Its axis `wght` runs from 200 to 900, so 500 exists. Rerun: `node source/arc.mjs /home/andreaaazo/.claude/jobs/70eb32ed/tmp/arc/package .ai-docs/reports/systems/2026-12-21-colour-foundations/source/pages/armorer.css source/measures.json`, column "dark text-secondary at 500".

Rerun it, then answer for 8b only: withdraw it and say why, or keep it with new evidence. The report is being revised on your other findings, so do not judge the rest again.

Its answer:

**8b: withdrawn.** My finding compared secondary ink at weight 400, which is not a weight the signed rule allows, so the 18.1 px was not a valid failure of system A.

Evidence, rerun:
- `source/tokens/contrast.json` of the colour foundations, lines 37 to 46: `color.text.secondary` is signed at `"size": 18, "weight": 500`.
- `arc.mjs`, dark `text-secondary`, Lc −77.9: Barlow needs 18 px at 400 and 16 px at 500. Source Serif 4 at optical size 10 needs 16.1 px at 500, under 18.
- The `fvar` table of `SourceSerif4[opsz,wght].ttf`: `wght` runs from 200 to 900, so weight 500 exists.
- Primary ink at 400 needs at most 15.6 px in the same family, so system A passes the size lookup at 18 px for both inks on the page surface.

One limit, which does not keep the finding open: the ratio 1.008 comes from the x-height at weight 400 and is applied at 500. The margin of 1.9 px is far larger than any plausible change in x-height, but I did not measure it at 500.

I judged nothing else again.
