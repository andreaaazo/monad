<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the design of the colours of a line, 2026-12-30

- Skill: `/revisiona`, of `.ai-docs/reports/designs/2026-12-30-line-colours.md` and of the two commits already written from it, both on the local branch `feat/dim-disabled-edge`.
- Commit: `1f3d9608`. Main was read again at `050722fe`: it gained changes of monados alone, and nothing there ends this work. `11f20ba5` goes on it with no conflict.
- Asked by the session `manager-sessioni-claude`, which answers for the user on their delegation.

Words used here. *Lc*: the contrast that APCA gives two colours, 0 for none and about 106 for ink on white. *The first piece*: `11f20ba5`, the words of the lines and `color.border.layer.front`. *The second piece*: `17275e79`, the dim edge of what does not answer, with ADR 0154. *A gap*: how much stronger than another a colour is, in Lc.

## Verdict

- **The first piece is ready with fixes:** 1 to 4 are important, all of words, and mended in `source/fixes.patch` of the folder beside this report. The colours, the pairs and the tests hold.
- **The second piece is not ready, and stays on its branch:** it waits for the yes of the user on ADR 0006, and finding 5 changes the question they are asked.
- Level: full, by `.ai-docs/critique.md`: a pair of colours changes and a published token is added. This is the first review of the work.

## Findings

"First" and "second" name the piece. Paths are at `11f20ba5` for the first, at `17275e79` for the second.

1. **The advice on a progress bar contradicts the page added beside it.** First; important; verified; the author of this review and both critics.
   - `README.md:256-259` says to draw its edge with `--color-border-structure`, so a closed box. `docs/colour.md:52` says that a line that parts "stays open, but for the frame of a cover and the outer lines of a dialog", and ADR 0148 that it "runs on one side". The words of the role do not name a progress bar, nor does the changelog.
   - What was right: the grey of before is false too, since a grey edge now means "can be pressed".
   - **To decide, answered:** one open line, as the axis of a chart, under the part done in ink; a closed edge written as an exception; or no advice until the component. Recommended: the first. Decided by the manager session, on the user's delegation: **one open line.** "It keeps one meaning for a closed edge on four sides."
   - Seen: `progress-bar-in-three-forms.png`, in light, dark and Brand, at scale 1. The open line reads as a scale, and nothing in it looks like the button beside it.
   - Fix: `README.md`, the words of the role, the reason of its pair, the changelog. In the patch.
2. **A limit that the design accepts is not told to who meets it, and two sentences deny it.** First; important; reproduced; the author and critic A.
   - The design says that where a menu crosses a filled button, ink meets ink at Lc 0. `docs/colour.md` says nothing of it, and gives "an edge" Lc 45 "against the surface beside them"; `tokens/contrast.json:310` says "against its own ground and what it covers".
   - Measured, the ink in front on the filled button at rest, hovered and pressed: 0, 0 and 9.3; on the grey edge of a control in light, 36.0; on a blue line, 38.3.
   - It is no fault of the colour: the inner side always meets the page, at Lc 96.0 or more. It is a fault of the words.
   - Fix: a sentence in "Lines and edges", and a reason that names surfaces alone. In the patch.
3. **`docs/colour.md:58-59` loosens the 45 for more than lines.** First; important; verified; the author alone.
   - The page said "against what is next to them" of the ring of focus, of an icon and of each part of a drawing. It now says "against the surface beside them". ADR 0006, decided by the user, asks 45 "against each adjacent colour", and two parts of a drawing that touch are no surface. The design took the words from its second reader, for edges, and does not say that they reach the rest.
   - Fix: the old words for the three, and "the surface it is drawn on" for a line and an edge. In the patch.
4. **The words of `color.border.structure` claim a line that is not its own.** First; important; verified; the author, and critic A on "the bar".
   - `tokens/theme/light.tokens.json:49` and `dark.tokens.json:49`: it draws "the lines that stay (…) round a dialog". By ADR 0143 the inner one of the three is ink, `color.border.layer.front`. Who follows the list of the roles draws it blue, and the dialog loses the sign that it is in front.
   - "The bar" is also `.bar` of `README.md`, and the 4 px of ink on what is current.
   - **To decide, answered:** new words, or as they are. Decided by the manager session, on the user's delegation: **the new words, whole:** "A line that parts: sections, rows, the head of a table, the bar at the top of a page; the grid and the axes of a chart, the scale of a progress bar, the frame of a cover, and the lines that stay beside an open answer or, outside its own edge, round a dialog. Never what can be pressed."
   - Fix: both themes, then `task generate`. In the patch.
5. **The least of 25 was set to let a chosen grey pass, and the user is not shown the other road.** Second; important; reproduced; the author and both critics.
   - The design refuses 30 because `neutral.58` has 29.96 on a raised ground in dark. It never moves the grey instead. `neutral.60` exists already, and with it every pair holds from 30 to 40.
   - 30 is the least that ARC Gold gives a text that is no content, a disabled one too: "in no case can it be under Lc 30", the page that `.ai-docs/sources.md` pins. It is a floor for a text, not for a line; 25 has no source at all.
   - The design says that no source speaks of such a shape. One does, older and binding on nobody, a page of the W3C group on contrast, of 27 May 2024: Lc 15 "only permitted for large non-text elements", no "non-text such as icons" under 30, and 75 for "a minimum stroke of 1px". A dashed line of 1 px is no reason to go under 30.
   - **To decide, open, for the user:** the exception to ADR 0006, by one of two roads.

     | | From 30 to 40, `neutral.60` in dark and Brand (advised) | From 25 to 40, as drawn |
     | --- | --- | --- |
     | Light, page and raised | 32.6, 38.6 | the same |
     | Dark, page and raised | 34.1, 32.8 | 31.3, 30.0 |
     | Brand, page and raised | 34.8, 32.8 | 32.0, 30.0 |
     | Under a live edge, in dark and Brand | 15.0 | 17.8 |
     | Luminance ratio with a live edge, in dark | 1.47:1 | 1.60:1 |
     | Where the least comes from | ARC Gold, for a disabled text | a judgement |
     | What a yes costs | one approved step changes, and its figures in dark are drawn again | the widest exception, with a number that nobody can check |

   - Seen: `disabled-edge-at-58-60-70.png` at scale 1, and `-scale-2.png` at 2. In dark and in Brand the two greys look the same, and both are dimmer than a live edge. Not seen: people, paper, a poor screen.
   - Advised by this review, and by the manager session, which puts it to the user in these words. Nobody has decided it. A "no" leaves the edge of today, dashed and as strong as a live one, as the design says.
   - Fix, after the yes: the road the user takes, in the data, in ADR 0154 ("Options", "Rejected") and in the design's place, `.ai-docs/topics/design/space.md`, whose open point already has both.
6. **`docs/colour.md:49-51` gives the dim edge and never says that it is dashed.** Second; important; verified; critic A. Who follows that page alone draws a whole, dim edge, the form that ADR 0146 rejected because in dark only the tone tells it. Fix: "dashed, with `edge.disabled`" in that sentence.
7. **The pictures of the second piece leave out what it claims.** Second; important; verified; critic B.
   - `disabled-edge-at-45.png`, made for the decision, has no Brand and no raised ground, though the design concludes for "two themes of three". `disabled-before-and-after.png` has no choice with its tick, no forced colours and no paper. Neither is at scale 2.
   - The pictures of finding 5 cover Brand, raised and scale 2 for the edge alone. Fix: the rest in `rules.py`, on the road the user takes.
8. **The doc of the gaps leaves out the new one, and does not call it a judgement.** First; minor; verified; the author and both critics.
   - `.ai-docs/code/tokens.md`, "The constraints", lists every gap but this, and says that each `least` is "at the smallest signed gap or just under it": the others leave 1.4 at the most, this one 2.9.
   - **To decide, answered:** 35, or 37 by that rule. Decided by the manager session, on the user's delegation: **35, a judgement and no measure,** with its reason: in light the grey of a live control may grow two steps stronger, to `neutral.58` at 35.1. At 37 it could not grow by one.
   - The gap itself is right: without it the edge in front could take the grey, and every pair would pass. In the patch.
9. **That gap holds only for a window at rest.** First; minor; the equal colours reproduced, the clash inferred; critic B. `tokens/constraints.json:52` says "what is behind it"; under the pointer the edge of a control is the ink of the layer in front (ADR 0142). Fix: "at rest", in the patch. What a window behind does under the pointer is an open point of the component, now in `.ai-docs/topics/design/space.md`.
10. **The fault seeded for the 35 is far from it,** a gap of 0. First; minor; verified; both critics. Fix: two colours more, at 34.9, refused, and at 35.1, taken. In the patch, and tried: a least of 34.9 fails the first, one of 35.13 the second.
11. **`docs/colour.md:31` says that Flux Blue is "the lines that part",** and loses the grid and the axes of a chart and the frame of a cover, which the role keeps. First; minor; verified; the author. In the patch.
12. **`color.action.primary.hover` does not say that it has a line.** First; minor; verified; the author. The line under the pointer is told in the words of `pressed` alone. In the patch, one sentence more; the approved words of `pressed` stay.
13. **`CHANGELOG.md:172` says "The two are the same",** and not which two. Second; minor; the author and critic A. Fix: "They draw the same, but for the edge of what is disabled, below."
14. **`.ai-docs/code/internal/contrast.md:73` says that the schema refuses limits out of order.** It cannot compare two numbers: 40 and 25 pass it, and only the reader refuses them. Second; minor; reproduced; critic B. Fix: leave the order out of that sentence.
15. **Two edges of the schema have no test:** a `most` of 0 or less, a `least` over 100. Both bounds were taken away with every test green. Second; minor; reproduced; critic B. Fix: two rows in `TestContrastSchemaRefusesEachFault`.

**The design as a design.** It does what was asked. The cut in two is right: the first piece stands alone, green, and the exception does not travel with it. The use `dim`, with its most under the 45 of every other shape, is the smallest form that keeps a second exception out, and 40 is of the approved drawings. The three things beyond the plan are the gap, which is needed, the two grounds of the line inside a filled button, which are needed, and the progress bar, finding 1.

## Doors

| Change | Door | Its plan |
| --- | --- | --- |
| `color.border.layer.front`, and the words of five roles | two-way until 1.0.0, then one-way (ADR 0011) | the changelog; no product uses Armorer |
| `color.border.control.disabled` | the same | the same |
| The exception to ADR 0006 | two-way: revert the second piece | it is of the user |

No one-way door today. Blast radius: who reads the sheet, the views or the pages, nobody yet. No deployment.

## Since the last review

- No earlier report is on this design. `.ai-docs/reports/reviews/2026-12-29-implementation-space-lines-and-distances.md` left one pair of sentences open, `color.border.control` on a row and on the rule of a table: the first piece mends it, in the role and in its three reasons.
- The line that it proposed for the checklist still waits; its class came back here: "Independent critique".

## Checks

| What | Result |
| --- | --- |
| `11f20ba5`: tests of `tokens/`, `internal/contrast/`, `docs/`, `cmd/` | green |
| `11f20ba5`: `golangci-lint` through `go/check`, `generate --check` | 0 issues, in line |
| `11f20ba5` with `source/fixes.patch`: the same tests and checks | green, 0 issues, in line after `task generate` |
| `17275e79`: tests of `tokens/`, `internal/contrast/`, `docs/` | green |
| `17275e79` with 30 and `neutral.60`: `TestPairsHold`, `TestGapsHold` | green; with 30 and `neutral.58`, refused at 29.96. The signed tables would follow |
| The 14 faults of the design for the first piece, by its `faults.py` | 13 caught, 1 survives, the progress bar, as the design says |
| `1-lines.patch` against `11f20ba5` | the same, but for the docs and the generated files |

Not run here: the 31 faults of the second piece, the 46 pictures of `same.py`, the whole repository. The last is left to main.

## Independent critique

- Level: full, because a pair of colours changes and a published token is added.
- Critic: `.claude/agents/critic.md`, twice, with an empty context: A with the first half of the checklist, B with the second.
- Count A: 7 findings: 7 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 212,875 tokens, 5.3 minutes.
- Count B: 8 findings: 8 accepted, one of them in part, 0 rejected whole, 0 to decide; one part withdrawn after the rebuttal. Cost: 178,327 tokens, 11.5 minutes.
- Author: 1 to 5, 11, 12 and 13, and part of 8, were written before either reply. In 5 the author had `neutral.59`; both critics found `neutral.60`, which exists already and is better.
- The briefs, the replies and the rebuttal, word for word: `.ai-docs/reports/reviews/2026-12-30-design-line-colours/critique.md`. The two briefs named the three choices that the requester asked to look at, and no opinion on them.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 5 | rerun: green with `neutral.60`, refused with `neutral.58`; the W3C page read | `bar:` the second line below. Its case: this design. No seeded case yet: it needs a limit and its value in one patch |
| A2 | Accepted: finding 1 | the lines, read; no "progress" in the changelog | `bar:` the first line below |
| A3 | Accepted: finding 2 | rerun: 0, 0, 9.3 and 36.0 | `held:` `.claude/skills/revisiona/checklist.md`: "A limit that a design accepts, and that whoever uses the system can meet" |
| A4 | Accepted: finding 6 | no "dash" in that page | `held:` `.ai-docs/principles.md`, 21: colour never carries a meaning alone |
| A5 | Accepted: finding 8 | the section, read | |
| A6 | Accepted: finding 10 | the fault gives a gap of 0 | |
| A7 | Accepted: finding 13 | the line, read | |
| B1 | Accepted: finding 5 | as A1 | as A1 |
| B2 | Accepted: finding 1 | as A2 | as A2 |
| B3a | Accepted, the progress bar with no picture: finding 1, drawn here | the folder of the design, listed | `held:` `.claude/skills/revisiona/checklist.md`: "A change to what is seen comes with its renders" |
| B3b | Accepted, Brand, raised, forced colours, paper, scale 2: finding 7 | the two pictures, looked at; `rules.py`, read | the same |
| B3c | Rejected, scales of 125 and 150%, then withdrawn | `.ai-docs/topics/design.md:46`: scale factors 1 and 2 | |
| B4 | Accepted: finding 8; its 37 was not chosen | the section, read | |
| B5 | Accepted: finding 9 | both roles are `neutral.20` and `neutral.95` | |
| B6 | Accepted: finding 14 | rerun: the schema takes 40 and 25 | |
| B7 | Accepted: finding 15 | rerun: green with both bounds moved | |
| B8 | Accepted: finding 10 | as A6 | |

**Two lines for a skill, waiting for the yes of the user in person.** The manager session said that its delegation does not reach the skills, and puts both to the user. Nothing in a skill changed. Both are for `.claude/skills/revisiona/checklist.md`; recommended: add both.

1. In "Design system", after the line on the description of a token in every medium. It widens the one proposed on 2026-12-29, and takes its place; it would have caught findings 1 and 4:

   > Two published sentences never claim opposite things of one thing: each one written or changed, a description, a `why`, a line of `README.md` or of `docs/`, is read beside every other that has its noun.

2. In "Tests", after the line on a value just past its edge. It would have caught finding 5:

   > A limit with no source, set so that a value already chosen passes, is compared with the nearest limit that has a source, and with the value moved to meet it.

With a yes, `/revisiona eval` is the next thing to name. Its first case could seed finding 1: two sentences in one patch.

### Rebuttal

One part of B3 went back to B, which withdrew it: `critique.md`, "Rebuttal".

## Sources

Read or run on 2026-12-30:

- The design and its folder; the two commits; `tokens/`, `internal/contrast/`, `docs/`, `README.md` and `CHANGELOG.md` at both; their docs; ADRs 0006, 0011, 0013, 0061, 0141, 0143, 0146 and 0148, and 0154 on its branch; the third design of the space and shape rules, 2026-12-26, "Colour", "Tokens", "Tests" and "Plan".
- WCAG 3, Editor's Draft of 9 December 2026, "Interactive element contrast sufficient": "Except when The interactive element is inactive". WCAG 2.2, 1.4.11: "except for inactive components". Both at w3.org, and as the design quotes them.
- ARC, "Visual Readability Contrast", the copy kept from 2026-12-23: "Non-Fluent & Incidental".
- W3C, Visual Contrast of Text Subgroup, "Whitepaper", last edited on 27 May 2024: `https://www.w3.org/WAI/GL/task-forces/silver/wiki/Visual_Contrast_of_Text_Subgroup/Whitepaper`. It is written for an older version of the formula, 0.98G.
- The Figma file, read only: the five colour cards, and the texts of Brand Foundations. Flux Blue is for "structure, connectivity"; nothing there speaks of a progress bar or of a disabled control.
- Go, golangci-lint and Chrome Headless Shell 159.0.8154.112, as `mise.toml` pins them; Python 3 for the scripts in `source/`.

Not verified: anything with people; the dim edge on real paper; a second browser; the two layers one over the other, since no component exists.
