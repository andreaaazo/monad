<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Crit of the revised colour foundations, 2026-12-20

- Skill: /direzione-critica
- Commit: `488526915a167c0ee7641b1c96bea971629ef0d9` (Monad). Armorer was untracked.
- The work: `.ai-docs/reports/systems/2026-12-20-colour-foundations-2.md`, the second round. The first round's crit: `.ai-docs/reports/crits/2026-12-20-design-systems-colour-foundations.md`.
- Parts: `2026-12-20-design-systems-colour-foundations-2/critique.md` holds the critics' briefs and replies, word for word.

## Verdict

- **Revise.** One blocking finding stands. Publishing the four families is a one-way door: the user has now said yes to the exact list, but the plan still lacks its steps and the licences for the REUSE annotations. Twelve important findings are open, the gravest the dark chart that leads to the wrong series.
- The first round's findings mostly hold: Gold on every rendered text, data quieter than the result, the Brand context at the root, selection in ink. The character held through every fix.
- Level: full. The work is a published token interface and a one-way door for the fonts (`.ai-docs/critique.md`).

## First look

The lead is again the author of the work, so its first look is not independent; the critics' are.

- Lead: a quiet paper-and-ink system whose one violet point marks the single choice or the result. For the people who build Monad's documents and software, and their technical readers. It differs by the blue structural hairline, the ringed node, and selection drawn in ink rather than colour.
- Critic A: "ink on a paper that is nearly grey does all the work, a Flux Blue hairline rules the evidence, and one Signal Violet dot marks the single thing that matters … violet is never a fill, a word or a button".

## Against the references

- A colour specification: the role page reaches `atlassian-color-roles` in what each row holds. It stays behind it by showing only 22 of its 29 roles (finding 4).
- Colour in controls: focus kept apart from selection, and the destructive action ink until pressed, reach `atlassian-color-states`. A disabled action is not shown (finding 17).
- Colour in evidence: one series quieter than the result now matches route B and `datawrapper-colors` (`before-after-evidence-dark-lightness.png`). Four dark series do not: the subject is the faintest line (finding 2), below `distill-momentum`, where the subject is carried through the figure.

## Creative rubric

| Criterion | Judgment, at a place |
| --- | --- |
| Idea | Holds, by both readers: violet only as one node at a joint (`node-*.png`). |
| Distinctiveness | Holds: every action ink, no accent button (`inuse-*.png`). |
| Specificity | Holds where the node and the Flux rule appear. In Product the identity rests on one node and one rule: the route's named risk, not a defect of this round. |
| Fit | Right for technical readers. The dark placeholder reads as a value (finding 3). |
| Simplicity | Good: 29 roles. The reverse highlight takes the primary button's form (finding 12). |
| Coherence | Breaks in the dark four-series chart (findings 2 and 11). |
| Craft | Pages pass Gold as rendered. The role pages are cut (finding 4), the grid is drawn at half opacity (finding 9), and the leader doubles a grid line (finding 15). |

## System rubric

| Row | Verdict | Proof |
| --- | --- | --- |
| Fidelity | FAIL | 18 of 18 root combinations match the Resolver; a nested subtree does not (finding 7), rerun: `lightInsideBrand` `#F3F1F4`. |
| Completeness | FAIL | The focus gap has no value (finding 10); pairs used in the renders are not proven listed (finding 8). |
| Generativity | FAIL | A Brand section inside an Evidence document needs a rule the system lacks (finding 7). |
| Accessibility | FAIL | The grid at half opacity measures 28.7 and −18.1 (finding 9, rerun); the audit classifies by hex (finding 5); forced colours not seen (finding 13). |
| Behaviour | NOT SEEN | Forced colours and a user's text override need their renders (finding 13). |
| Words | NOT SEEN | No `/copy-scrive` pass; the footers now tell the truth. |

## Findings

Who found each: L the lead, A the visual critic, B the system critic (their numbers in the part).

| # | Finding | Gravity | Kind | Seen in | Fix, and its cost to the character | Who |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | Publishing the fonts is a one-way door with no plan. The report keeps the trial files out, while ADR 0015 lets them in. There are no steps, no undo and no licence texts for REUSE. | blocking | concept | report, Type; ADR 0015 | Answered by the user below: all 53 files. Still owed: the exact list in the plan, `LicenseRef-` texts for DIN Next W1G and Tiempos, the door in "Governance and doors", and the report and ADR aligned. No cost. | B1 |
| 2 | In dark, the four-series chart leads to the wrong series: `series.1`, the subject, is the faintest line (−49.1), and `series.4` the brightest (−77.9). | important | composition | `data-dark.png`, right chart | A single-series role at the route's weight; `series.1` to `.4` ordered by contrast in both themes. One role more. | A1 |
| 3 | The dark placeholder is secondary ink, `neutral.86`, beside the value at 0.95: "Untitled report" reads as typed. | important | execution | `inuse-dark.png`, Name and Owner | Measure text at the 18 px content minimum (below), and give the dark placeholder its own step (about 0.77 to 0.80); a copy rule: a placeholder is a hint, never a plausible value. | A2, B8, L |
| 4 | The role pages are cut at 1,800 px: seven roles, from `state.warning` to `data.series.4`, are never seen. | important | execution | `roles-*.png`, bottom; `roles-light-beyond-1800.png` | Render the whole page in each view. | A3, L |
| 5 | The render audit classifies by hex: dark secondary ink equals the placeholder's hex and is judged by the lenient rule. The Brand view of three pages is never audited. | important | execution | `source/tools/cdp.mjs` | Classify by the declared role, with a negative fixture that must fail; audit every page in each view. | B2 |
| 6 | The resolver drops or accepts forms the specs make required or errors: `$ref` tokens, `$extends`, overrides, reserved input keys, inline objects without `name` and `type`, circular sets, `$`-names. | important | execution | `source/src/resolve.mjs` | Support each required form and refuse each error with a named message; add a negative test for each. | B3 |
| 7 | The CSS follows the Resolver only at the root: a nested Brand or theme subtree diverges. | important | execution | rerun of critic B's `nest.url` | Generate per-context resets so that a subtree resolves as the Resolver does, and add nested cases to the combination audit. | B4 |
| 8 | Finding 11 of the first round is half answered: the pairs a render uses are not proven listed (the node on a raised row is missing), and non-text is not audited. | important | execution | `source/tokens/contrast.json` | A render audit of text and non-text, composited, refusing any pair that is not listed. | B5 |
| 9 | The data page draws the grid at `stroke-opacity: 0.5`: composited, Lc 28.7 light and −18.1 dark, under Lc 45. | important | execution | `data-*.png`, right chart | The grid at full `border.structure`, or a declared decorative role with its own rule. | B6 |
| 10 | The focus gap has no value; list rows draw focus with no gap. | important | execution | `inuse-*.png`, "Evidence, dark" | A minimum gap written into the focus rule now; the same gap on rows. | B7, A7 |
| 11 | In dark, the node is not found first in lightness alone: it sits in the densest point of the chart, grey among grey markers. | important | composition | `data-dark.png` at L 0.7 | Make the node the end of a horizontal leader from its label, away from the cluster, as the route's joint. No cost. | A4 |
| 12 | The highlight's fallback (`neutral.86` under ink, 77.9) is weaker than the tint it replaced (`neutral.90`, 85.2). The reverse highlight takes the primary button's form. | important | concept | `inuse-*.png`, the highlighted phrase; ADR 0014 | Answered below: the tint, measured at 18 px. | B9, A (runner-up) |
| 13 | Forced colours are not seen: the node and the highlight are backgrounds, likely removed, so a single choice may lose its mark. | important | execution | no render | Render with `forced-colors: active`; draw the node so it survives. The brief: "the system must not block an override". | B10 |
| 14 | The combination sheet prints the hash's theme over another theme's colours in 10 of 18 tiles. | minor | execution | `combinations.png` | Print the resolved values per tile. | A6, L |
| 15 | The leader of "Signal Violet itself" runs 6 px beside the 0.7 grid line and ends on a diamond. | minor | execution | `data-*.png` | Finding 11's leader. | A5 |
| 16 | Three near-aligned left edges on the node page with no chart. | minor | composition | `node-*.png`, middle column | Hang the sentence from the node's edge, or align. | A8 |
| 17 | No disabled action is rendered. | minor | execution | `inuse-*.png` | A disabled column in the Actions grid. | A9 |
| 18 | The report says the node "keeps its ring" under simulation; in dark it has none. | minor | execution | `cvd-dark.png` | Correct the sentence. | A10 |
| 19 | The grammar test accepts any word as a variant or state. | minor | execution | `source/tools/tests.mjs` | Closed sets of variants and states. | B11 |
| 20 | Generated files carry hand-added headers; a migration script stays in the source. | minor | execution | `source/pages/armorer.css`, `source/tools/edit-v2.mjs` | The generator writes the header; the script removed. | B12 |
| 21 | Numbers and words: "the ADRs are `PENDING`"; the node's Lc sign; "half a pixel"; "6 of 6" with no script; ADR 0010 cited; route B "cannot be" measured; "Locked by the owner" is information shown as disabled. | minor | execution | the report | Correct each; a disabled field's value keeps `text.primary` when it carries information. | B13 |

To decide, with the user's answers (2026-12-20):

| Question | Recommendation | Answer of the user |
| --- | --- | --- |
| Finding 1: which files enter the public repository | the four families without the trial files | "All the fonts. Commercial included. Even if its public the people can't use it because they don't have the license. So no worries. All the fonts in the repo." The better practice, named once more: a public commit distributes the files, which most commercial licences forbid whatever others may do with them. User's decision. |
| Findings 3 and 12: the size at which text pairs are measured | 18 px, the content minimum of ADR 0006 | "I don't know you know": the agency's recommendation stands, 18 px. |
| Finding 12: the highlight | a tint (`neutral.90` light, `neutral.30` dark, under ink) | "I don't know you know": the agency's recommendation stands, the tint. |

No proposal: every lesson below is `held:` or `work:`.

## Character

What must survive the fixes, as both critics and the lead name it:
- the page one step under Paper White;
- every word in ink;
- Flux Blue only on rules, grids and the cover's frame;
- one violet node at a joint, ringed on paper and grounded on dark, and its guideline (`node-*.png`), still the strongest artefact;
- focus an ink ring, apart from selection;
- Delete ink until pressed;
- quiet states with an icon and a word.

No accepted fix adds chroma.

## Before and after

| Change | Improved | Worsened | Character |
| --- | --- | --- | --- |
| Sheets at 18 px, secondary ink at 500 (`before-after-inuse-light.png`, `-dark.png`) | every rendered text passes Gold; disabled reads apart from secondary | the strip of the node's anatomy, focus, structure and control edge left the sheet; a lower band stands empty | held |
| Data at the route's weight (`before-after-evidence-dark-lightness.png`) | one series is quieter than the result again, as route B | four dark series reversed their order of contrast (finding 2) | held |
| Selection in ink, the node for one choice (`before-after-inuse-light.png`) | several selected rows have a form | none seen | held |
| Node page at 18 px (`before-after-node-light.png`) | the counts come from the matrix | the middle column's edges near-align (finding 16) | held |

## Independent critique

- Level: full, because the work is a published token interface and a one-way door (`.ai-docs/critique.md`, "The level of a run").
- Critic A: `.claude/agents/critic-visivo.md`, the creative rubric and the craft.
- Critic B: `.claude/agents/critic.md`, the system rubric, the checklist of `/revisiona`, the tokens and the tests.
- Count A: 10 findings: 10 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 188,440 tokens, 6 minutes.
- Count B: 13 findings: 13 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 184,933 tokens, 94 minutes, with one restart after the session ended.
- The questions on findings 1, 3 and 12 went to the user: the answers above.
- Briefs and replies: `2026-12-20-design-systems-colour-foundations-2/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted, important | dark `series.1` −49.1, `series.4` −77.9 (the report's own values) | work: an order of contrast that flips between themes |
| A2 | Accepted, important | `D2D0D5:1E1F26` −76.5 against the value's −94.7 | work: a value forced by the 16 px measure |
| A3 | Accepted, important | the page ends near 2,191 px (`roles-light-beyond-1800.png`) | held: principle 19 |
| A4 | Accepted, important | the node grey among grey markers in lightness only | held: the brief, criterion 3 |
| A5 to A10 | Accepted, minor | as in the part | — |
| B1 | Accepted, blocking | the report and ADR 0015 differ; no steps for the door | held: `.claude/skills/revisiona/checklist.md`, a one-way door without its plan |
| B2 | Accepted, important | `cdp.mjs` compares hexes | work: an audit keyed on colour, not on role |
| B3 | Accepted, important | critic B's `neg.mjs` | work: a resolver written for today's files only |
| B4 | Accepted, important | rerun: `lightInsideBrand` `#F3F1F4` | held: the checklist line on every combination, added today |
| B5 | Accepted, important | `contrast.json`: the node only on its ring | work |
| B6 | Accepted, important | rerun: composited 28.7 and −18.1 | held: `.ai-docs/craft.md`, Contrast, "transparent colours composited" |
| B7 | Accepted, important | `inuse.html`, list focus at −2 px | held: the token's own description |
| B8 | Accepted, important | joined with A2 | — |
| B9 | Accepted, important | rerun: 77.9 against 85.2 | work |
| B10 | Accepted, important | no forced-colours render | held: the brief, Accessibility target, "must not block an override" |
| B11 to B13 | Accepted, minor | as in the part | — |

### Rebuttal

None: no finding was rejected.

## Sources

- The revised design report and its folder, read on 2026-12-20; the first round's renders and route B's pages for comparison.
- Figma *Personal Brand → Main*, Color Specification, through the Figma MCP on 2026-12-20, before the crit.
- The level references in `~/.local/share/armorer/references/`.
- APCA `apca-w3` 0.1.9 for every rerun Lc; Chromium 159.0.8154.58 headless for the nesting rerun; ImageMagick 7.1.2-18 for the before-and-after sheets (`source/before-after.sh`).

Not verified: forced colours; a user's override of text colour; the renders on the owner's displays; the Brand cover with artwork, seen by critic A only in its reduced side-by-side.
