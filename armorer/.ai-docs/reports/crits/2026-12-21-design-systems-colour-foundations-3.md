<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Crit of the colour foundations, third round, 2026-12-21

- Skill: /direzione-critica
- Commit: `aa317ea` (Monad), the default branch of the forge, in the worktree `.claude/worktrees/crit-colour-foundations-3`. The first look and the critics ran on 2026-12-20, in `armorer/` before it was tracked; the report was written here on 2026-12-21.
- The work: `.ai-docs/reports/systems/2026-12-20-colour-foundations-3.md`, which answers the findings of `.ai-docs/reports/crits/2026-12-20-design-systems-colour-foundations-2.md`.
- Parts: `2026-12-21-design-systems-colour-foundations-3/critique.md` holds the critics' briefs and replies, word for word.

## Verdict

- **Ready with fixes.** No blocking finding stands. Seven important findings stand, each with its fix, which `/sistema-progetta` makes with no new crit (the user decided).
- Of the second crit's 21 findings, 12 hold as seen, 8 hold in part, and one, the grid, fails as rendered.
- Level: full, for the fonts' one-way door and a published token interface. It is the third crit of the work, run because the user asked (ADR 0016, the review rounds); it looked only at the second crit's findings and their fixes, before and after.

## First look

The lead is the author, so its first look is not independent; critic A's is.

- Lead: the same paper-and-ink system, now complete in its states. One choice is marked by the node, several by a check, the empty field by a hint, a read-only value in ink, and disabled actions are dashed. In dark the subject of a chart is its brightest line. Under forced colours the marks keep a form.
- Critic A: "an achromatic page ruled in blue like a lab notebook, with the brand's colour spent once per view".

## Against the references

- Colour in controls: disabled, read-only, placeholder, one and several selections now each have a form, at the level of `atlassian-color-states`. Under forced colours the empty field looks disabled (finding 4).
- Colour in evidence: the subject leads in both themes (`ba-data-dark.png`). The grid that should rule the figure prints at half strength (finding 1), below `datawrapper-colors`, whose rules print crisp.

## Creative rubric

| Criterion | Judgment, at a place |
| --- | --- |
| Idea | Holds: one violet point per view, ink for everything else (`ba-inuse-light.png`). |
| Distinctiveness | Holds; under forced colours the node turns into a hollow circle, which may read as a radio button (finding 9). |
| Specificity | Holds where the node and the Flux rules appear. |
| Fit | Holds: the hint, the read-only value and the disabled column are what readers of a form expect. |
| Simplicity | Holds. The key strip adds a second violet node to the in-use sheet (finding 12). |
| Coherence | Holds through the fixes: no fix added chroma. |
| Craft | Fails at the grid and the leader, half-pixel lines (finding 1); the node in dark still sits in the densest part of the chart (finding 7). |

## System rubric

| Row | Verdict | Proof |
| --- | --- | --- |
| Fidelity | FAIL | Nested sections take the right custom properties and draw the page's ink (finding 2, critic B, reproduced). |
| Completeness | PASS | 30 roles, 261 pairs; disabled, read-only, placeholder and both selections have their forms. |
| Generativity | FAIL | A Brand section with text, inside a page, needs a rule the CSS lacks (finding 2). |
| Accessibility | FAIL | The grid renders at Lc 28.8 (finding 1, the lead's pixel scan); the audits pass faults of their own kind (finding 3). |
| Behaviour | PASS, in part | Forced colours honoured on two pages, with an empty field that reads disabled (finding 4); the data and brand pages are not rendered under them. |
| Words | NOT SEEN | No `/copy-scrive` pass. |

## Findings

Who found each: L the lead, A the visual critic, B the system critic (their letters and numbers in the part).

| # | Finding | Gravity | Kind | Seen in | Fix, and its cost to the character | Who |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | The horizontal grid lines and the leader to the node sit on half pixels and render as two blurred rows, at Lc 28.8 light and −18.1 dark for the grid, and 40.8 and −30.7 for the leader. The graphic audit reads the declared stroke (56.5) and passes them. | important | execution | `data-light.png` and `data-dark.png`, lines at C 0.1 and 0.2; leader at y 353 | Snap each line to the pixel grid; a line check in the audit that samples the rendered pixels across each line. No cost: the rules come back at full strength. | A-A, L (pixel scan: rows 320–321 `#B6BAD3`, `#B5BAD3`) |
| 2 | In a nested Brand or dark section, the custom properties follow the Resolver but the text keeps the page's ink, since `color` is inherited as a computed value. The 8 nested cases read variables only, on empty sections. | important | execution | critic B's `nest.html` | The generated CSS sets `color` and `background-color` on each `[data-theme]` and `[data-context]`; render each nested case with text and compare the computed colours. | B1 |
| 3 | The text and graphic audits pass faults of the kind they claim to catch: an ancestor's opacity, a colour they cannot parse (skipped silently), SVG grounds, an edge equal to its ground. Fills count only when marked; graphic pairs are listed by hex; body text is never declared, so Lc 75 is never applied as rendered. | important | execution | `source/tools/cdp.mjs` | Composite every ancestor's opacity; take the ground from the element below, SVG included; fail what cannot be parsed and an edge equal to its ground; declare body text; one fixture case per fault. | B2 |
| 4 | Under forced colours the empty, editable Name field reads as disabled: `GrayText` sits on the field, and its edge inherits it. The data and brand pages are not rendered under forced colours. | important | execution | `forced-colours.png`, Name | `GrayText` on the hint text only, the field's edge in the field colour; render data and brand under forced colours. | B3, A-B |
| 5 | The resolver deep-merges an override beside `$ref`, where the Resolver says "tools MUST flatten these shallowly", and it accepts a non-string input, which the Resolver makes an error. | important | execution | `source/src/resolve.mjs` | A shallow override, and a refusal of non-string inputs; tests against the spec's Example 12 and for both refusals. | B4 |
| 6 | The fonts' door: the hash and REUSE checks run in CI, after the push that publishes; and increment 4 bundles the door with reversible work. | important | concept | the report, "Governance and doors" and "Plan" | The checks run locally before the first push; the fonts in an increment of their own, ahead of the renders. The list and the placeholder licences stay the user's decisions. | B5 |
| 7 | In dark, read by lightness alone, the node is still a mid-grey dot in the densest cluster of the chart. | important | composition | `data-dark.png` at L 0.71 | Leave out every marker within 16 px of the node, widen its gap to 4 px; restore "C 0.177" to the label. | B6, A-D |
| 8 | The horizontal leader runs into the apex of the Resonance Ember line, so its label may read as that peak's. | minor | composition | `data-*.png` | A page-coloured casing where the leader crosses a series, or a label placed clear of every series. | B6, A-D |
| 9 | Under forced colours the node on the section rule keeps its violet (inherited `forced-color-adjust: none`), while the others become hollow circles that may read as unchecked radio buttons. | minor | execution | `ba-forced-node.png` | `forced-color-adjust: auto` on that node; a filled core in `Highlight` inside the ring. | A-C, L |
| 10 | Under forced colours the pressed Delete loses its icon. | minor | execution | `forced-colours.png`, Destructive, Pressed | The icon in `ButtonText` under forced colours. | A-E, L |
| 11 | The read-only field wears the dashed edge that the role table gives to disabled controls. | minor | execution | `inuse-*.png`, Licence | Read-only: the value in ink, a solid `border.control`, no raised face. | A-F |
| 12 | The key strip draws a second violet node in the in-use sheet, beside the selection's. | minor | composition | `inuse-light.png`, bottom band | Point to the live node, or draw the key's node as an outline. | A-G |
| 13 | Two ADRs held the number 0016; the colour one took 0017, then collided with the worktree ADR, and is now 0018. The third round's report still names it "ADR 0016". | minor | execution | the register; the third round's report | Renumbered and its references updated in this run (ADR 0014, `design.md`, `colour.md`, the register); the report, a photo of its date, keeps its text. | B7, L |
| 14 | ADR 0015's Critique and Consequences predate the door's plan: "Still owed" and "Tiempos Text" only. | minor | execution | ADR 0015 | Its next ADR or its supersession records the plan; this crit cannot change it on the default branch. | B8 |
| 15 | The report's Tests table credits the render audits with "findings 1, 5, 8" instead of 5, 8, 9. | minor | execution | the third round's report, Tests | Correct in the next report. | B9 |

To decide, with the user's answer (2026-12-21):

| Question | Recommendation | Answer of the user |
| --- | --- | --- |
| What still stands after the third crit: close with the fixes, or crit again after them? | the fixes in `/sistema-progetta`, no new crit | "Fixes, no new crit" |

No proposal: every lesson below is `held:` or `work:`.

## Character

It held through every fix, as both critics say:
- the page one step under Paper White;
- every word in ink;
- Flux Blue only on structure;
- one violet node at a joint, ringed on paper and grounded on dark, and its guideline;
- focus an ink ring, apart from selection;
- Delete in ink until pressed;
- quiet states with an icon and a word.

## Before and after

| Change | Improved | Worsened | Character |
| --- | --- | --- | --- |
| `ba-data-dark.png`, `ba-data-light.png` | the subject is the strongest series in both themes; one series keeps the route's weight | the grid at half pixels (finding 1); the node in the cluster (finding 7) | held |
| `ba-inuse-light.png`, `ba-inuse-dark.png` | hint, read-only value, Disabled column, focus with its gap on rows | a second node in the key strip (finding 12) | held |
| `ba-forced-inuse.png`, `ba-forced-node.png` | bars, rules and nodes survive forced colours where they vanished | the empty field reads disabled; the node on the rule keeps violet (findings 4, 9) | held |
| `ba-node-light.png` | one axis for label, sentence and note | none seen | held |
| `ba-roles-light.png` | all 30 roles shown | none | held |
| `ba-combinations.png` | each tile labels itself from its computed values | none | held |

## Independent critique

- Level: full, because the work holds a one-way door and a published token interface (`.ai-docs/critique.md`, "The level of a run").
- Critic A: `.claude/agents/critic-visivo.md`, the fixes as seen. Critic B: `.claude/agents/critic.md`, the fixes in the tokens, the resolver, the audits and the plan.
- Count A: 7 findings: 7 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 128,205 tokens, 5 minutes.
- Count B: 9 findings: 9 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 148,619 tokens, 8 minutes.
- Briefs and replies: `2026-12-21-design-systems-colour-foundations-3/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A-A | Accepted, important | the lead's pixel scan: `#B6BAD3`, `#B5BAD3` on two rows | held: `.ai-docs/craft.md`, Contrast, "each pair is measured as it is shown" |
| B1 | Accepted, important | critic B's `nest.html`, reproduced | held: `.claude/skills/revisiona/checklist.md`, "Token-level validation alone is insufficient" |
| B2 | Accepted, important | critic B's five seeds, each passed | work: an audit without a case for each fault it claims |
| B3 | Accepted, important, with A-B | `forced-colours.png`, the Name edge in `GrayText` | work |
| B4 | Accepted, important | `dtcg-resolver.txt`, "tools MUST flatten these shallowly" | work |
| B5 | Accepted, important | checks after the push | held: principle 17, a test that runs before the release |
| B6 | Accepted, important, with A-D | `data-dark.png` read by lightness | held: the brief, criterion 3 |
| A-B to A-G, B7 to B9 | Accepted, minor | as in the part; B7 fixed in this run | — |

### Rebuttal

None: no finding was rejected.

## Sources

- The third round's report and its folder; the second round's, for before and after.
- Figma *Personal Brand → Main*, Color Specification, through the Figma MCP on 2026-12-20.
- APCA `apca-w3` 0.1.9; Chromium 159.0.8154.58 headless with `Emulation.setEmulatedMedia` for `forced-colors` (`source/forced-before.mjs`); ImageMagick 7.1.2-18 (`source/before-after.sh`).

Not verified: forced colours on a real platform theme; the renders on the owner's displays.
