<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Crit of the composition of covers, slides, A4 pages and brand works, 2026-12-24

- Skill: /direzione-critica
- Commit: `690c824`, in the worktree `.claude/worktrees/level-references`.
- The work: `.ai-docs/reports/systems/2026-12-24-composition-of-media.md`.
- Parts, in `2026-12-24-design-systems-composition-of-media/`: the renders of this crit; `critique.md`, the briefs and replies word for word; `source/`, the trials and the faults.
- The openings hold the owner's artwork. Their sheet is outside the repository: `~/.local/share/armorer/routes/2026-12-24-crit-composition-of-media/2-opening.png`.

## Verdict

- **Revise.** Two blocking findings stand: a signed cover does not say what it compares, and the slide of the decision gives a cause that its own data contradicts.
- The seven measures, the place of the parts and the idea hold. Fourteen more findings are important, nine are minor. Most fixes are small, and nine were tried here.
- Level: full, a one-way door, the published names of the tokens. First crit of the work; the second looks only at these findings and at their fixes.

## First look

Written from the renders before the rationale was opened again. The session that made the design held this crit, so the look was not blind. The two critics had an empty context, and they count more.

- What it says: on a slide with data, a number, then a line that falls from it and grows thick where the difference is; the eye goes "36% less", violet node, black bar, and only then the reasons. It reads in two seconds at 1280. To whom: a technical reader who wants to know against what.
- What makes it different: the bar beside the text. No reference draws the length of its own claim. On a cover at 390 px it is still the thing seen second.
- What it does not say: on the worse cover, 9.6 and 5.3 of *what*: neither system is named. On the slides the value of a level is not written at its level: "5.3 days" stands at the height of one day. "17points" and "2,092litres" read as one word. The slides of words could be anybody's, and the opening has no more voice than they have.

## Against the references

| Piece | Level | By what |
| --- | --- | --- |
| A slide that proves | excellent | Finding, proof at 24 px and composition on one slide. `type-deck-figma` has the finding, with its conditions in its smallest text; `type-deck-appleton` has the composition, with no figure |
| A slide of words | ordinary | `type-deck-appleton` lets one sentence own the slide; here the title is 60 px beside names of 48, over an empty half (finding 6) |
| An A4 page | good | Its proof is read at 16 px, larger than `type-nature-page`. It has no title, and `type-resolution-page` repeats that of its report on the page (finding 9) |
| A cover with a result | good | Its proof is seen and its sample said, which `type-cover-vercel-kernel` does not do. The kernel names both ends of its line and reads in one glance (findings 1 and 21) |
| An opening, slide and cover | ordinary to good | Picture at the left, title at the right, a hard edge between: in kind it is `type-cover-cloudflare`, the ordinary one (finding 8) |
| A brand work | near `oxide-home` | One lit subject with dark around it, by the strength of the owner's artwork. The ordinary and good levels are still missing |

## Creative rubric

| Criterion | Judgment, at a place |
| --- | --- |
| Idea | Strong. `slide-water.png`, the black part on the axis is the 174 litres. Weakened by the gap before the node: 117 px there, 772 on `slide-share` (finding 4) |
| Distinctiveness | Strong on the pieces with data. With words and names covered, critic A found the four of them among nine, and took none of the four of others |
| Specificity | The slide of words and the opening could be another company's: critic A placed the first only by its ground |
| Fit | Precise and calm. The loss has the size of the win, and "Not clear" the size of both |
| Simplicity | Right. No box, no legend, no grid; the node is the only colour |
| Coherence | High from the slide to the cover to the page: one order, one axis. It breaks at the opening, whose title stands on the axis and not at the corner |
| Craft | High on size, alignment and the dark theme. Low on the values of the levels (finding 3) and on the space inside a claim (finding 17) |

## System rubric

| Row | Verdict | Proof |
| --- | --- | --- |
| Fidelity | FAIL | The seven tokens are read by every piece. The half line of the cover is in the code and in no token (finding 15). The values are not on their lines, and the step joins means, against the data language it says it follows (findings 3 and 11) |
| Completeness | FAIL | An A4 page with one "not clear" breaks its rule or its check (finding 10). Three things compared and a yes or no have no form (finding 14) |
| Generativity | FAIL | Critic B built seven pieces from results of `../monados/benchmarks/results/` with no new measure; an eighth, with "1,307" on a cover, was refused (finding 14) |
| Accessibility | FAIL on the structure, PASS on contrast | 12 pairs, 0 under Lc 45, run again. The two claims of the A4 page have different heading levels (finding 22). NOT SEEN: a screen reader, a printed page |
| Behaviour | FAIL on the longest content | A value of four digits on a cover (finding 14). Keyboard, pointer, focus and motion: NOT APPLICABLE, a piece is still |
| Words | FAIL | Findings 1, 2, 5, 7, 16, 19 and 20 |

## Findings

Who found each: L the lead, A and B the critics, with the number of their reply. "Tried" means that the fix was rendered here, in a scratch copy, from `source/`.

### Blocking

1. **A cover does not say what it compares.** L, A1, B1. Composition. `cover-worse`, first two lines. Its words are "4.3", "more dry days in 60:", "9.6 a bed, not 5.3": the controller and the timer are never named, and by the rule of covers the shape has no names. It is the smallest piece and the finding against the work, so the loss is told less clearly than the win. `cover-result` names the timer, and not what used less. It fails criteria 1 and 3 of the brief.
   - Fix: the second line of proof names both, "less water, litres a bed:" over "controller 304, timer 478", and "more days too dry, of 60:" over "controller 9.6, timer 5.3"; the build refuses a cover without both names. Tried, `covers-390-now-and-tried.png`: both lines fit the label of 614 px.
   - Cost to the character: none. Seen by: a reader who has only `cover-worse` at 390 px and names both.
2. **The slide of the decision gives a cause that is false in its data.** B2. Composition. `slide-decision`, "Why": "The controller waits until the soil is dry, and sandy beds dry in a day." The controller pours under 17% of water, and "too dry" is under 14%. Of its 113 days with too dry soil, 112 came after an evening already under 17%: it was watering, and the water was not enough. Of 336 evenings at 17% or more, one was followed by a dry day. No check reads this piece.
   - Fix: write the cause that the data shows, such as a pour of 11 litres that does not cover a hot day, and count it in `figures.py`. "What would change it" follows from the new cause: a deeper probe may no longer be the answer. Not tried.
   - Cost to the character: none; it is the character, evidence. Seen by: the count, printed by the check.

### Important

3. **The values do not stand on their levels.** L, A2. Composition. `slide-dry` and the second finding of `sheet-garden`. On the slide "9.6 days" is drawn at the height of 2.6 days, under the line of 5.3, and "5.3 days" at 1.0, on the zero (`levels.mjs`). A cold reader took the controller for 5.3. The data language says "the value stands on its line, the name under the first run".
   - Fix: as the data language says. Tried, `tie-now-joined-rival.png`, second row: 5.3 stands at 6.1 and 9.6 at 10.4. Still open, `values-still-on-runs.png`: where the runs are near their mean a value covers one, on the A4 page and on `slide-unclear`. The published check refuses both.
   - Cost to the character: none. Seen by: `levels.mjs` as a check.
4. **The line starts at the proof and not at the claim.** A5, B12. Concept. The node is 24 px from the proof on every slide, and 117 to 772 px from the claim. It reads as a bullet of "95% interval: 33 to 40%". The reason of the form is one line from the claim to its length.
   - To decide. Question: the line joined to the number, as today, or the step inside the drawing? Answer of the user: **joined to the number** (ADR 0067).
   - Fix: a thin line from the end of the claim to the node. Tried on three slides and two covers. On the A4 page, not tried. The line must stop before a letter that hangs under the baseline, as the "y" of "16% too dry".
   - Cost to the character: one more horizontal line; on a short claim it can be read as a level. Seen by: a cold reader who says that the line leaves the number.
5. **A share is compared with nothing, and "holds" has no meaning there.** A6, B6. Composition. `slide-share`: 16% of the days with the controller, and not the 9% of the timer, 5.3 of 60, that the data has. Met alone, 16% has no direction. It and `slide-trend` carry the node, which means "holds", and no document says what holds there.
   - Fix: a share names the share of the other thing, "9% with the timer: 9.6 and 5.3 days". Tried, `share-now-and-tried.png`. For a trend the first moment is the comparison: the 30% is on the slide. The rule says so, and says when a share and a trend hold.
   - Cost to the character: none. Seen by: a cold reader who says against what.
6. **The decision, the end of the deck, is its quietest slide.** L, A3. Composition. `slide-decision`: a title of 60 px beside names of 48, and nothing drawn in the left column under it. With its words covered it is any template.
   - To decide, since the layout was signed. Question: raise the decision, or as today? Answer of the user: **raise it**; the slide of a method stays (ADR 0069).
   - Fix: "The timer stays" at 117 px, a size already signed, with the condition as its proof. Tried, `decision-now-and-tried.png`. The lower half of the left column stays empty.
   - Cost to the character: none. Seen by: the blind sheet, with a decision among other brands.
7. **Two slides show the invented garden and do not say so.** B3. Composition. `slide-method` states "24 beds of 2 square metres", `slide-decision` a finding. The brief asks for "Sample: invented data" on every piece that shows it, and the design says that each does. The slide of words has no place for a source, so a real deck would lose it too.
   - Fix: the group "where it comes from" enters the slide of words, before the name. Not tried; the label has room.
   - Cost to the character: none. Seen by: a check that finds the line on every piece that shows the work.
8. **The opening is a split screen.** L, A4. Composition. `slide-open`, x 1148: lit lines cut by a hard edge, a title in the other part. The brief asks for a field that seems to go on past its edges.
   - To decide, since the opening was signed. Question: lines that die out, the work whole, or as today? Answer of the user: **lines that die out before the title** (ADR 0068). The work shown whole is stronger on the slide, but on the cover its title covers the initials, which criterion 7 forbids.
   - Fix: a new field, drawn to go dark before the axis, approved by the owner. Tried with a gradient on the wallpaper, a stand-in: the owner's artwork is never changed.
   - Cost to the character: a softer edge; the crest must stay lit. Seen by: the opening and the cover side by side.
9. **The A4 page has no title.** A7. Composition. `sheet-garden`, top edge. The title is only in the data of the PDF, so a printed page has nothing to be filed or cited by.
   - Fix: one line of 21 px over the first claim. Tried, `sheet-now-and-tried.png`: it takes 46 px from the two findings, and one blank line more would part it better.
   - Cost to the character: the claim is no longer the first line; it stays the largest. Seen by: the printed page.
10. **An A4 page with one result that is not clear has no rule.** B5. System. When the first finding is not clear and the second holds, the page has no node at all, and the check passes. When the second is not clear, a correct page is refused. "Not clear" is a result, so both pages will come.
    - Fix: the node goes on the first finding that holds. The check reads what holds from the data. Rendered by neither the design nor this crit.
    - Cost to the character: none. Seen by: the two pages, built and checked.
11. **The step joins means where the data language joins medians, and nothing says so.** B4. System. Its ADR 0034 says "a step between the two medians". The days with too dry soil of the timer have a mean of 5.25 and a median of 2.5: 4.3 days by means, 7 by medians. For the water the two agree, 36% and 37%.
    - Fix: the level is the statistic from which the claim is computed. The data gives it with its name, the piece says it, as "mean of 12 beds", and ADR 0064 stops saying that only the place of the step changes. The data foundations choose which.
    - Cost to the character: none. Seen by: the name of the statistic on each piece.
12. **Whether a result holds is typed by hand.** B10. System. `pieces.json`, `holds`. The weeds, whose interval crosses zero, were set to hold with the claim "5% fewer": the piece is built with its node, and both checks pass. The data language says that the verdict "is data the drawing reads, never a choice of who draws", and the design says that the shape gives it back.
    - Fix: the verdict and its rule stand in the data of the result, and the build reads them. Seeded fault: the weeds as holding.
    - Cost to the character: none; it protects "Not clear". Seen by: the refusal.
13. **The two checks prove less than the design says.** B7. System. Of eleven true faults put into the pages, `check.mjs` missed ten: a level moved, the tie removed, the node in another column, the claim 30 px to the right, the name removed, a run deleted, a value changed to "900 litres". `figures.py` missed five of the seven faults tried here, among them "under 41% of water", "80 litres" and "Better in 10 of the 12". Goals 3, 4 and 5 are marked as met on them.
    - Fix: the check reads levels, names and runs from the data, and refuses a number on a page that no computation gave. Each fault of `source/faults.txt` becomes one of its own.
    - Cost to the character: none. Seen by: the faults, refused.
14. **Real results of Monad meet forms that nobody designed.** B8. System. On a cover "1,307" is wider than its place, 159 px in 155, and the build refuses it. The speed results compare three things, and the shape takes two. A yes or no result has no piece.
    - Fix: a rule for a value of four digits on a cover, such as its unit changed; three things and a yes or no named in the non-goals or in the inventory.
    - Cost to the character: none. Seen by: one cover and one slide from a real result.
15. **The half line of the cover is written in the code.** B9. System. `tokens.py`, `blank.next`: `if name == "cover"`. ADR 0065 says that everything but the seven tokens is computed, and that a new medium gives values only. This value follows from none.
    - Fix: a rule that gives it, such as half a line where a whole one does not fit, or the gap handed to the space foundations as a token of theirs. An eighth name would be a one-way door, and is asked of the user.
    - Cost to the character: none. Seen by: a medium added with values alone.
16. **"Eight litres a day" is false as written.** B11. Execution. `slide-long`: "Each line is the sum of 12 beds: eight litres a day with the timer", beside 5,736. Eight a day for 60 days is 480. It is eight a bed.
    - Fix: "eight litres a bed each day". Seen by: the same check as finding 13.

### Minor

17. **A claim reads as one word**: "17points", "2,092litres". L, A9. The type foundations take 0.1 em from the space. Without it the space is 35 px and not 16, and "Not clear", the widest claim, is 1053 px in 1064. Tried. It is handed to the type foundations, whose rule it is.
18. **A short claim is torn from its sentence**: 832 px between "16%" and "of the days". A8. Fix: the claim takes its unit, "16% too dry". Tried, with finding 5.
19. **"The controller" is never explained** on a slide but `slide-long`. A10. Fix: its name of two lines, "Controller that reads the soil", wherever two groups are drawn.
20. **One limit has two names**, "1 plot" and "one garden". A11. Criterion 9 asks for no difference. One word everywhere.
21. **The cover has five lines of one size**, and the address weighs as much as the comparison. A12. It is judged again on the first real cover, without the line of the sample.
22. **The second claim of the A4 page is a section of the first**: H1, then H2 for all the rest. B13. Fix: both claims at one level, their parts one below.
23. **A reason of ADR 0064 does not hold.** A, B14. The rival was drawn without its limits, and the ADR says that they have no room. Drawn at 1270 px, with the limits at its right, all of it fits a slide: `tie-now-joined-rival.png`, third row. The user chose again on this sheet, and kept the axis (ADR 0067).
24. **The plan makes the pieces of words wait for the data foundations**, since the generator of a piece is in increment 3. B15. Fix: the generator goes to increment 2.
25. **`shoot.sh` renders `brand-phone` at the size of the wide work.** L, while making the renders again. Fix: its canvas read from `pieces.json`.

### Named and not counted

- The second finding of the A4 page has no node (ADR 0066). The better practice is a node on each: the user's decision.
- The A4 page has no single largest thing (ADR 0066), and a cover with a result has no artwork (ADR 0062): the user's decisions.

## Character

- The thick part on the axis, at the scale of the data, under the violet node, and the lack of both on "Not clear". Every fix keeps it.
- The loss at the full size of the win.
- The bare ground: no box, no card, no legend.

## Independent critique

- Level: full, because the work publishes token names, a one-way door from 1.0.0.
- Critic A: `.claude/agents/critic-visivo.md`, the renders. Critic B: `.claude/agents/critic.md`, the system.
- Count A: 12 findings: 9 accepted, 0 rejected, 3 to decide; 0 withdrawn. Cost: 175,817 tokens, 4 minutes.
- Count B: 15 findings: 14 accepted, 0 rejected, 1 to decide; 0 withdrawn. Cost: 193,166 tokens, 5 minutes.
- Critic A judged "ready with fixes", critic B "revise".
- Findings 1, 3, 6, 8 and 17 of the lead were written before either reply; finding 25 was met while the renders were made.

### Brief

Word for word in `2026-12-24-design-systems-composition-of-media/critique.md`, "Brief A" and "Brief B".

### Reply

In the same file, "Reply A" and "Reply B".

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted, with B1 | the words of the two covers in `pieces.json`; fix tried | `held:` `.ai-docs/reports/briefs/2026-12-23-composition-of-media.md`, criteria 1 and 3 |
| A2 | Accepted | `levels.mjs`: 9.6 at 2.6, 5.3 at 1.0; the data language, "Direction" | `held:` `.claude/skills/sistema-progetta/SKILL.md`, "The decisions of the area `design` in the other worktrees" |
| A3 | To decide; answered: the decision raised | the slide beside `type-deck-appleton`; fix tried. Its second half, the method in three columns, was not taken: it leaves the axis | `work:` the piece was signed as one for two uses |
| A4 | To decide; answered: lines that die out | three openings side by side; the work whole covers the initials on a cover | `work:` the rival was tried with one artwork, whose lines run under the title |
| A5 | To decide, with B12; answered: joined | `gap.mjs` of critic B: 117 to 772 px to the claim, 24 to the proof | `work:` the node was placed by the axis, and its distance from the claim never measured |
| A6 | Accepted, with B6 | 5.25 of 60 is 8.75%; fix tried | `held:` `.ai-docs/reports/briefs/2026-12-23-composition-of-media.md`, criterion 1 |
| A7 | Accepted | no such line on the page; fix tried | `work:` the title was given to the PDF alone |
| A8 | Accepted | 388 to 1220 px; fix tried | — |
| A9 | Accepted | 15.8 px of space at 197 px; the type report, "In a claim the space between figure and unit loses 0.1 em" | — |
| A10 | Accepted | the words of `slide-water`, `slide-dry`, `slide-unclear` and `slide-share` | — |
| A11 | Accepted | the words of the two covers | — |
| A12 | Accepted, as an open point | the two covers beside the kernel at 390 px | — |
| B1 | Accepted, with A1 | the same | `held:` as A1 |
| B2 | Accepted | counted again on `lib/data.json`: 113, 112, 336 and 1 | `bar:` "Each sentence of a sample is checked on its data"; the case is this slide |
| B3 | Accepted | `grep -L "Sample: invented data" *.html`: both, beside the four pieces with no data | `held:` `.ai-docs/reports/briefs/2026-12-23-composition-of-media.md`, "Mandatories" |
| B4 | Accepted | means 5.25 and 9.58, medians 2.5 and 9.5; no such word in the ADRs | `held:` as A2 |
| B5 | Accepted | the two pages built again: 0 nodes and no refusal; "thick and node do not go together" | `held:` the line on seeded faults, accepted by the user on 2026-12-24 in the worktree `type-foundations-landscape`, not merged yet |
| B6 | Accepted; for the trend, only what "holds" means | the 30% of 6 July is on the slide, and critic A read it as the comparison | `held:` as A6 |
| B7 | Accepted | run again: 12 faults, 11 missed, one of them void; `figures.py`, 5 of 7 missed. It did catch "99 beds" on `cover-result` | `held:` as B5 |
| B8 | Accepted | `shape.compare` with "1,307": "is wider than its place"; with "463" it fits | `work:` no real result was tried |
| B9 | Accepted | `tokens.py`, `blank.next` | `held:` `.claude/skills/sistema-progetta/SKILL.md`, "One source" |
| B10 | Accepted | the weeds as holding: built, one node, 0 wrong in both checks | `held:` as A2 |
| B11 | Accepted | `daily: 8` for each bed; 5,736 over 60 days is 96 | `bar:` as B2 |
| B12 | To decide, with A5; answered: joined | the same | `work:` as A5 |
| B13 | Accepted | `pdfinfo -struct-text`: H1, H2, H2, H2, H2 | — |
| B14 | Accepted | the rival drawn again with its limits | `bar:` "The runner-up the user is shown is drawn at its best layout"; the case is `tie-or-seam.png` of the design |
| B15 | Accepted | "Plan" of the design, 3 and 4 | — |

### Proposals

Two, each asked with its words, each with the answer yes, both in `.claude/skills/sistema-progetta/SKILL.md`, "Role and bar":

- "The runner-up the user is shown is drawn at its best layout, with every part the chosen one has: a part it cannot hold is shown failing, never left out."
- "Each sentence of a sample is checked on its data, a cause and a comparison as much as a figure, and the report says how."

### Rebuttal

None: no finding was rejected.

## Sources

- The design, its renders and its `source/`, at `690c824`. The fifteen pages were built again from it; five renders compared with the kept ones differ by 0 pixels.
- The brief and the route of the composition, 2026-12-23; ADRs 0030 to 0032, 0062, 0063, 0064 to 0066.
- `.ai-docs/crit.md`, `critique.md`, `craft.md`, `agency.md` and `topics/design.md`, at the same commit.
- The data language, in the worktree `data-language` at `142e253`: ADR 0034 and its topic. The type foundations, in `type-foundations-landscape` at `e0cf796`.
- The level references, in `~/.local/share/armorer/references/`, each saved on 2026-12-23.
- Tools: Chromium through the shot tool of the source, ImageMagick for the sheets, `pdfinfo`, Python 3, Node.js 22.22.1, `apca-w3` 0.1.9.

Not verified:

- A reader who is not a critic: no study with people for now (the user decided).
- The A4 page on paper, and a screen reader.
- The joined line on the A4 page; the fixes of findings 2, 7, 10 to 16, which are only described.
- The rival of the tie on a cover and on an A4 page.
- An opening with a field drawn to go dark: the trial is a gradient.
- An opening on the blind sheet: the one of this crit held none.
