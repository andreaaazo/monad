<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Crit of the type foundations, 2026-12-24

- Skill: /direzione-critica
- Commit: `e232683`, in the worktree `.claude/worktrees/type-foundations-landscape`. The first look and two critics ran on 2026-12-23, the rest on 2026-12-24.
- The work: `.ai-docs/reports/systems/2026-12-23-type-foundations.md`.
- Parts, in `2026-12-24-design-systems-type-foundations/`: the renders of this crit; `critique.md`, the briefs and replies word for word; `source/`, the trials.

## Verdict

- **Ready with fixes.** Nothing blocks. Thirteen important findings stand, each with its fix; six were tried here and hold.
- The idea and the sizes are right. What fails is around them: a short proof, a cover, the token files of four media, and checks that say "met" too soon.
- Level: full, a one-way door, the published names of the tokens. First crit of the work.

## First look

Written from the renders alone. This crit was held by the session that made the design, so the look was not blind; the three critics had an empty context.

- What it says: on the network page a number is as tall as the lines that prove it, so the eye goes 38, 405, then to the reasons. The size is earned by the text beside it. It reads at once at 1440 px and on the slides. To whom: a technical reader who distrusts benchmarks.
- What makes it different: the pair, value on the left and proof on the right, sharing first and last line, with one violet node. The loser is as tall as the winner. No system of the references does it.
- What it does not say: on a phone the pair is a common big number over a caption. On `CONTRIBUTING.md` the left is empty for a page and holds only the names of parts: calm, but the field seems kept for something that never comes. The cover says "in half the time" at 92 px with no proof in sight.

## Against the references

| Medium | Judgment, by a visible element |
| --- | --- |
| A page that proves | Reaches the level. Against `type-gwern-design` the result comes first, and its conditions are read at 18 px |
| A page of prose | Above `form-page-rust`, level with `form-page-tuftecss`. Behind `form-page-butterick`: there the side holds a name and its value, here only a name |
| A phone | Above `type-phone-webdev`, which shows no sample. It recomposes as `type-phone-butterick` does |
| A figure or result | Past `type-atlassian-metric`: the conditions are readable. Less dramatic than `type-owner-evidence` |
| An interface | More legible than `space-live-cloudscape-table`; the names of rows do the work that bold does in `govuk-table` |
| A page of A4 | More readable than `type-arxiv-page`; far from the information of `type-nature-page` |
| A deck | Slides 1 and 2 stand beside `type-deck-figma`, with more of the proof readable, and no picture of the data |
| A cover | `cover.png` is behind `type-cover-vercel-kernel`, which shows its before and after. `cover-claim.png` closes most of the gap |
| A type specification | **Not reached: there is none.** `geist-typography` and `carbon-type-sets` show their styles together (finding 12) |

## Creative rubric

| Criterion | Judgment, at a place |
| --- | --- |
| Idea | Strong. `network-light.png`, x 270 to 1115, y 234 to 335: a figure and four lines are one block. A stranger could repeat it |
| Distinctiveness | Strong on Evidence and on slides 1 and 2. Weak on `cover.png`, a white headline on black |
| Specificity | `cover-claim.png` cannot be another company's. `cover.png` can, with other words |
| Fit | Precise, calm, not boastful; `cover.png` is the exception |
| Simplicity | Right. Hairlines and one node are the only ornaments; nothing to remove from the network page |
| Coherence | Good across media. The node is the weak joint: it reads as a bullet of the text (finding 6) |
| Craft | High on size, line and columns of figures. Lower on the node, on commands in a list, and on breaks inside code |

**The quiet page is finished** (goal 3 of the design, criterion 3 of the brief): met on `contributing-light.png`, in light at 1440 px. Critic C, with an empty context and beside the three prose references, named the title as the first thing seen and "none" as the large things missing. It knew from the titles of the commits that the subject was type.

## System rubric

| Row | Verdict | Proof |
| --- | --- | --- |
| Fidelity | FAIL | The sizes agree: 195 values, 0 faults. The ink of the slides and covers is not the one measured (finding 8); four media lose settings (finding 4) |
| Completeness | FAIL | Each role has a value in each medium, but nine of those values are never seen (finding 12), and scale factor 2 was not rendered (finding 10) |
| Generativity | FAIL | A page of critic B needed no new role, and broke the rule of the route at 200% (finding 1) |
| Accessibility | FAIL | Contrast made again and equal: 210 rows, 11 misses, all told. Enlarged text fails on a short proof (finding 1) and splits a value (finding 7). NOT SEEN: forced colours, a screen reader, a printed sheet |
| Behaviour | FAIL | No word is lost at 320 px, at 200% or with the reader's spacing. Findings 1 and 7. Keyboard and focus: NOT APPLICABLE, no component |
| Words | FAIL | They equal their source on the two pages compared, by a check that cannot see an added sentence or a false value (finding 5) |

## Findings

Who found each: L the lead, A, B and C the critics, with the number of their reply. "Tried" means that the fix ran here, in a scratch copy, from `source/fixes.diff` or as said.

### Important

1. **A claim can be three times as tall as its proof.** Concept. `short-proof-200.png`; "Generation" of the design; ADR 0096. The formula reads the lines from the name of the class, or always takes two on a narrow window, and never the real proof. "with monados, to look up a name by cable. Median of 5 silences." has two lines at 1440 px and one at 200%: claim 81.2 px, proof 26.2. The same at 1024 px, 40.6 over 13.1, and with a substitute font, 96.6 over 69.1. It breaks "never taller, everywhere" (ADR 0094).
   - Fix: on a narrow window a proof is at most 28 rem wide, so it never loses a line there; "real proof" leaves the text, which says that the formula assumes at least its lines; a rule for a proof of one line; a trial with a substitute font. Tried but for the last two: on three pages at six combinations of width and text size, no claim passes its proof.
   - Cost to the character: none; a wider ragged edge on a tablet.
   - Seen: `gen.html` in the audits at 1024 px, at 200% and with a substitute font.
   - Who: B1.
2. **A cover raises a result with no proof.** Concept. `cover.png`, x 60 to 1132, y 75 to 262; `covers-390.png`, below. "In half the time" is the largest text, at 92 px, and the design's own guideline gives "'Half the time' as a claim" as the thing not to do. The words are those of the route.
   - Asked: which cover for a page with a result? Answer: **the one that shows the result** (ADR 0100).
   - Fix: `cover-claim.png` becomes that cover; the cover of a title alone is shown with a page that has no result.
   - Cost: a less loud headline; the character gains.
   - Seen: both at 390 px, side by side.
   - Who: L, A1.
3. **Claims without their conditions.** Execution. `slides.png`, third slide, x 528 to 825, y 822 to 965: "74 ms" and "31 ms" say neither "by cable" nor the line of 20 ms, which the source gives, and the slide has no date. `cover-claim.png`: "15 s" has no sample. Goal 4 says "met on the two pairs of the network" and is silent on the others.
   - Asked: what must the proof of a cover say? Answer: **sample and conditions**; limits and method stay on the page (ADR 0100).
   - Fix: the slide says "by cable, on a line with 20 ms of delay", in `claim.3` if it takes three lines, with its date; on the cover each value says its boots. A table lists every claim of every render with what its proof says.
   - Cost: a fuller slide.
   - Seen: the slide at 1280 px, the cover at 390, the table with no empty cell but those of ADR 0100.
   - Who: A3, B7.
4. **Four of the five media lose figures, trim and ligatures.** Execution. `tokens/medium/*`, `tokens/context/*` and `src/tokens.py` in the source of the design. In DTCG 2025.10 the last token replaces the whole of the one before, and the reader of the default branch does so (`internal/dtcg/resolve.go`, `merged[path] = mergedToken{…}`). The overrides hold only `$value`: over 15 combinations, 74 tokens lose their `$extensions`, so a table on paper loses its figures of one width, in silence. `src/check.py` hides it, since it merges the two.
   - Fix: each override holds its description and its extensions; `check.py` replaces the whole token. Tried: 0 lost, 195 values with 0 faults; with one extension removed, the count says so.
   - Cost: none.
   - Seen: `source/extensions.py`, and a test in the increment of the tokens.
   - Who: B2.
5. **The check of the words passes an invented sentence and a false result.** Execution. `src/copycheck.py`, `status or int(tag != "insert")`. With "And it is far better than every other system we tried." added, and then with "38 ms" changed to "3 ms", it exits with 0. It reads two pages of eleven. Goal 6 rests on it, and added words are what ADR 0094 is written against.
   - Fix: each insertion fails unless it is in a list with its reason; the value of each claim is compared with its cell in the source; every page is read.
   - Cost: none.
   - Seen: three seeded faults, an added sentence, a changed value and a changed sample, each refused.
   - Who: B4.
6. **The node reads as a bullet of the proof.** Composition. `node-gap.png`, above, and `network-light.png`, x 597 to 615, y 325, before "1000 packets"; the same in `slides.png`, `cv.png` and `cover-claim.png`. The gap went from 40 px in the route to 28, with no word in the report, and the node is nearer to the text than to its figure.
   - Fix: a gap of 42 px, one line and a half, with a field of 32.125 rem; on a cover, 64 px and not 48. Tried on windows: `node-gap.png`, below, and 0 faults on five pages.
   - Cost: figure and proof part by 14 px, and still read as one block; no more than this.
   - Seen: `before-after.png` made again, and the cover at 390 px.
   - Who: L, A2.
7. **At 320 px with text at 200% a value breaks in two, and the report says it stays whole.** Execution. `value-320-200.png`, left: "388" and "Mbit/s" on two lines, 157 px tall, with a hole between. The width of the claim is a share of the whole page and forgets the margins, which grow with the text; the audit does not refuse a value on two lines.
   - Fix: the size from the inner width, `(100cqi - 2 * var(--side)) / 4.9`, with the line height of the token, 1; the audit refuses a value on two lines; goal 7 and "Type" say what is true. Tried: `value-320-200.png`, right; the audit then calls 50.6 px a size outside the roles, until the sample it measures carries the class of the claim. The critic's `nowrap` is not taken: with the reader's spacing the page grows to 357 px in 320.
   - Cost: a claim of 50.6 px there, still larger than its text at 36.
   - Seen: the audit with its seeded fault. The miss already told, "123 Mbit/s" with the reader's spacing, stays: 126 px over 121.
   - Who: B3.
8. **The ink of large text differs between the rule, the matrix and the pages.** Execution. "Colour" of the design; `contrast/roles.txt`; `src/page.css`. The rule takes `text.display` over 36 px. The pages draw the title of a slide (60 px), its heading and voice (48) and the heading and proof of a cover (56) in `text.primary`; the matrix measured them in `text.display`. The rule does not say whether 36 px is drawn or seen. A slide title as drawn is Lc 96.8 on light, over the 90 that the design gives as the most for large text.
   - Fix: one rule, by the size seen; the ink of each role in each medium written in `roles.json`, read by the pages and by the matrix; a word on a title at 200%.
   - Cost: slide titles turn a little softer; the figure keeps the lead.
   - Seen: an audit of the drawn colour of each role, and a new `roles.txt`.
   - Who: B5.
9. **The kept images lost colours.** Execution. `chosen-row.png`, above, is the kept `product-light.png`, and below is its source: the ground of the chosen row and of the secondary buttons is gone, 244, 242, 245 and not 253, 251, 254. All were reduced to 255 colours. It is so in `small.png` too, on which the user left 16 and 12 px out.
   - Fix: true colours, or a palette that keeps each token; one pixel of each surface read in the kept file. `sizes-true-colours.png` shows that choice as it is: the two options lose nothing against each other, and the choice stands.
   - Cost: none.
   - Seen: the chosen row lighter than the page.
   - Who: A4.
10. **Scale factor 2 was never rendered, and it was not said.** Execution. "What is supported" names it. This crit rendered the network page at 2, `scale-2.png`: edges clean, node round, nothing moved.
    - Fix: prose, Product and a phone at 2, cut at 1:1.
    - Cost: none.
    - Seen: those renders.
    - Who: B6.
11. **The rule of the version contradicts ADR 0011**, and the user was not told. Concept. "Governance and doors": a changed size "is a minor version too"; ADR 0011: "a changed value with the same meaning is a patch".
    - Asked: which version for a changed size, from 1.0.0? Answer: **minor for the type, patch for the colours** (ADR 0099).
    - Fix: the next report names that ADR. Nothing else changes.
    - Cost: none.
    - Seen: the line in "Governance and doors".
    - Who: B8.
12. **No specimen, and nine values that nobody has seen.** Execution. No render shows the eleven roles together. On a cover `name`, `body`, `strong`, `voice`, `label`, `data` and `code` are never seen, on a slide `strong` and `data`; the design names four. Its audit knows a role by its measures, so it takes `proof`, `body` and `data` for one.
    - Fix: one sheet with the thirteen styles in each medium, with the names, the sizes and real words; the audit reads the role from the class.
    - Cost: none; it is the page the system lacks.
    - Seen: the sheet, beside `carbon-type-sets`.
    - Who: L, B9.
13. **In a list a command stands with the wrong step, and a wrapped comment looks like a command.** Composition. `commands.png`, left; `contributing-light.png`, y 1080 to 1188 and y 624. From step 1 to its command 42 px are free, from the command to step 2 only 20. "and the VMs: it must pass first" starts two characters in, as a command does.
    - Fix: half a rem between a step and its command, a line after it; a comment wraps under its own `#` where the window has room. Tried: `commands.png`, right, 0 faults.
    - Cost: none.
    - Seen: the same crop, and at 390 px, where the comment has less room.
    - Who: A5, C1, C2.

### Minor

14. At exactly 75 rem the page is narrow, and the text says wide: `threshold-1200.png`, left. Fix, tried, right: `width < 75rem`, in the two places that say it, `src/page.css` and `src/build.py`; 1199 and 1200 in the audits. Who: L, A6, B12.
15. Code breaks inside a word or an option: `commands.png` of the design, "mona" and "d.git"; `tables-wide.png`, "--force-" and "with-lease". The wrap is the user's choice, the place of the break is not settled. Fix: break after `/`, `:` or a space, inside a word only when nothing else fits; the copied text stays the same. Who: L, A8.
16. `cv.png` opens with "Experience, education and contacts are added by the owner." and shows measures with no date. Fix: the sentence leaves the sheet and goes to "Limits"; the measures take their date. Who: L, A7.
17. The head of a stacked table reads "Part" over "Rule" with nothing under them (`print.png`, "Names"), and in one size `label` at 500 and `strong` at 600 hardly differ one over the other (`phone.png`). Fix: when a table stacks, its head is read by a screen reader and not drawn, and each cell says its own column. Who: L.
18. Straight quotation marks in prose (`CONTRIBUTING.md` as set, "Re-run failed jobs"). Fix: curly in prose, straight in code; the check of the words treats the two as one. Who: A9.
19. The measures of the Font Weight Test and two seeded faults cannot be made again: no script is kept. Fix: keep them. Who: B10.
20. The resolver of the design drops the description of `theme` that the default branch has. Fix: carry it over. Who: B11.

For the space foundations, not counted here: between 391 and 1199 px a phone layout stands in the left half of the window; the column of the names in `tables-wide.png` holds 235 px of words in 528 while the fixes wrap in five lines; the empty left field of a page with no result.

### Named and not counted

- One size for all that is read makes dates and codes as loud as names in a list (`product-light.png`). Better practice: one quieter role, 16 px at 500. The user decided.
- The title of 30 px is only 1.25 times a heading; a stranger found the opening mild (C4). Better practice: about 40 px on a page with no result. The user decided: a fixed step, and a quiet page.
- `medium` names a weight in the primitives and the modifier (B14). Better practice: one word for one meaning. The user decided the modifier.

## Character

What must survive the fixes: the figure and its lines, equal in height on one axis; the losing value as tall as the winning one; one size for all that is read; Literata kept rare; names that hang left of one edge, with navigation, title, text and commands on it. Finding 6 must not turn the node into an ornament or take it far from its figure.

## Independent critique

- Level: full, because the work publishes token names, a one-way door from 1.0.0.
- Critic A: `.claude/agents/critic-visivo.md`, the renders. Critic B: `.claude/agents/critic.md`, the system. Critic C: `.claude/agents/critic-visivo.md`, only the quiet page, as criterion 3 of the brief asks.
- Count A: 11 findings: 9 accepted, 1 rejected, 1 to decide; 0 withdrawn. Cost: 232,370 tokens, 4 minutes.
- Count B: 14 findings: 11 accepted, 1 rejected, 2 to decide; 0 withdrawn. Cost: 208,538 tokens, 5 minutes.
- Count C: 4 findings: 3 accepted, 1 rejected, 0 to decide; 0 withdrawn. Cost: 25,582 tokens, 1 minute.

### Brief

Word for word in `2026-12-24-design-systems-type-foundations/critique.md`, "Brief A", "Brief B" and "Brief C".

### Reply

In the same file, "Reply A", "Reply B" and "Reply C".

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | To decide; answered: show the result | `cover.png`; the guideline of the design; finding 2 | `held:` `.ai-docs/decisions/0094-only-its-proof-can-make-a-text-larger-and-the-words-are-fixed-before-the-size.md` |
| A2 | Accepted | free pixels: 9 and 6 now, 17 and 12 in the route; finding 6, fix tried | `work:` the gap was cut to fit a field |
| A3 | Accepted | `src/pages/slide-limits.html` against `network.md`, lines 5 to 7 | `bar:` "A goal is met only…"; the case is slide 3 |
| A4 | Accepted | pixel 600, 460: 244, 242, 245 kept, 253, 251, 254 from the source | `bar:` "A kept render has the colours…"; the case is `product-light.png` |
| A5 | Accepted, minor there and important with C1 | rows of ink: 1080 to 1123, 1167 to 1188 | — |
| A6 | Accepted | the claim is 58 px at 1200 and 138 at 1201 | — |
| A7 | Accepted | `src/pages/cv.html` | — |
| A8 | Accepted | `commands.png`, `tables-wide.png` of the design | — |
| A9 | Accepted | `CONTRIBUTING.md`, lines 161, 169 and 311 | — |
| A10 | Rejected | in the 375 px of the CV the four proofs of the network take 5, 4, 3 and 3 lines, and a sheet has one claim, of two: side by side it would not be as tall as its proof, which ADR 0094 asks | — |
| A11 | Accepted, the user's decision, not counted | the fix of finding 7 leaves it: 126 px over 121 | — |
| B1 | Accepted | the page of the critic run again: 81.2 over 26.2, 40.6 over 13.1 | `bar:` "the longest text and the shortest"; the case is `source/gen.html` |
| B2 | Accepted | 74 tokens lost, 0 with the fix; the reader at `origin/main` | `held:` `.claude/skills/sistema-progetta/SKILL.md`, "The format: … read at its origin" |
| B3 | Accepted, without `nowrap` | "388 Mbit/s" on 2 rows, 157 px; with `nowrap` 357 px in 320 | `bar:` "one fault for each way the criterion can break": no value on two lines was ever seeded |
| B4 | Accepted | exit 0 with an added sentence, and with "3 ms" | `bar:` the same line; the case is these two faults |
| B5 | Accepted | the drawn colours read in the browser; `pairs.txt`, 96.8 | `held:` `.claude/skills/sistema-progetta/SKILL.md`, "One source" |
| B6 | Accepted | the one `"s"` of the jobs is 0.325 | `held:` `.ai-docs/craft.md`, "A design for several scale factors is rendered at each" |
| B7a, the slide | Accepted, with A3 | finding 3 | `bar:` as A3 |
| B7b, the cover | To decide; answered: sample and conditions | two lines of 56 px hold no more | `bar:` as A3 |
| B8 | To decide; answered: minor for the type | ADR 0011, "Decision" | `held:` `CLAUDE.md`, "Where to look", 3 |
| B9 | Accepted | `src/audit.js`, `known`, keyed by measures | — |
| B10 | Accepted | no script in `src/` or `trials/` measures a stem | — |
| B11 | Accepted | the two resolver documents side by side | — |
| B12 | Accepted, with A6 | the same; the threshold is also in `src/build.py` | — |
| B13 | Rejected | `/consegna` moves an ADR whose number the default branch holds to the next free one, with its links (`.claude/skills/consegna/SKILL.md`, "Up to date") | — |
| B14 | Accepted, the user's decision, not counted | the names were signed on 2026-12-23 | — |
| C1 | Accepted, with A5 | finding 13, fix tried | `held:` `.ai-docs/craft.md`, "Proximity carries structure" |
| C2 | Accepted | finding 13, fix tried | `work:` the hanging of two characters was made for a command, and used for a comment |
| C3 | Rejected | "Size and space over weight, capitals and boxes", signed (ADR 0030); a control that copies is a component, a non-goal of the design | — |
| C4 | Accepted, the user's decision, not counted | ADR 0032 and 0094; the title is still the first thing seen | — |

### Proposals

Four, each asked with its words and each with the answer yes:

- `.claude/skills/sistema-progetta/SKILL.md`, the line on seeded faults: "one fault for each way the criterion can break (a thing added, changed or removed)".
- The same file: "A goal is met only on the renders, states and sizes where it was checked: the report names them, and those left unchecked."
- The same file: "A kept render has the colours of its source: one pixel of each surface it shows is read in the kept file and compared with its token."
- `.ai-docs/craft.md`, "Renders": "the longest text and the shortest".

### Rebuttal

None: the three rejected findings are minor or preferences, and do not go back.

## Sources

- The design at `e232683`, its renders and its `source/`; its brief, `.ai-docs/reports/briefs/2026-12-23-type-foundations.md`; the renders of route C; ADRs 0030 to 0032, 0093 to 0098 and 0011.
- `origin/main` on 2026-12-24: `internal/dtcg/resolve.go`, `tokens/armorer.resolver.json`, the register.
- DTCG Resolver Module 2025.10, on the last occurrence of a token, from the copy read on 2026-12-23.
- `CONTRIBUTING.md` and `monados/docs/benchmarks/network.md` at `09bae16594ee`.
- The level references named above, in `~/.local/share/armorer/references/`, saved on 2026-12-23.
- Tools: Chromium 159.0.8154.58 driven by `src/shoot.mjs` of the design; ImageMagick; Python with Pillow. The trials: `source/README.md`.

Not verified:

- Forced colours on a real theme, a screen reader, a printed sheet, a projector, a browser other than Chromium.
- The fixes tried here are seen in light; the renders at scale factor 2 are of one page.
- The Font Weight Test: by eye neither the lead nor critic A saw a text face lighter than Barlow at 400 in `weight.png`; its measures were not made again.
- No person outside the work was asked: critic C is a model.
