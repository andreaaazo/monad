<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# System of the colour engine, 2026-12-21: the critic's brief and reply

A part of `.ai-docs/reports/systems/2026-12-21-colour-engine.md`. It holds, word for word, what the visual critic was given and what it returned, the headings of the brief one level down. The verdicts are in the report. The renders it judged were the first comparison, with versions A and B; version C was added after its reply.

## Brief

You judge the renders of a design of the Armorer design system (in the Monad monorepo): a comparison for its colour engine. Change nothing; report findings.

### First look, before any other file

The renders, in `/home/andreaaazo/snap/chromium/common/armorer-system5/renders/`:
- `neutral-ramp.png`: a sheet 1440 × 330 at scale 1, two rows of 22 swatches with their step and HEX.
- `compare-inuse-light.png`, `compare-inuse-dark.png`: an interface specimen page (surfaces, ink, states, actions, focus, selection, fields) in two versions side by side; each half is a 1440 × 900 page at scale 1, reduced to 50%. Its size of use: a laptop window at 1440 × 900.
- `compare-data-light.png`, `compare-data-dark.png`: a data page (a bar chart and a four-series line chart) in the same two versions, same sizes.
- The full-size halves are beside them: `armorer-system5-*.png` (left version) and `armorer-system5v-*.png` (right version), 1440 × 900.

Write your three lines (what each version says, to whom, what makes it different) before you read anything else.

### Then the bar

Read: `/home/andreaaazo/Dev/monad/.claude/worktrees/crit-colour-foundations-3/armorer/CLAUDE.md`, `.ai-docs/crit.md`, `.ai-docs/craft.md` (Renders, Colour, Contrast, Data), principles 19 to 21 of `.ai-docs/principles.md`, the section "What is seen" of `.claude/skills/revisiona/checklist.md`, the brief `.ai-docs/reports/briefs/2026-12-19-colour-language.md`, and the route, ADR `.ai-docs/decisions/0007-*.md` (all under that `armorer/` folder). Do not read Figma.

### Only after your first look is written

The author's rationale: `/home/andreaaazo/.claude/jobs/9a68c0d3/tmp/engine/rationale.md`. The data behind the comparison: `/home/andreaaazo/snap/chromium/common/armorer-system5/work/engine-trials.txt` and `/home/andreaaazo/snap/chromium/common/armorer-system5v/work/variant.txt`.

### The question

Do the renders show what the rationale claims, no less and no more? Is the left version, the signed foundations, reproduced as signed? Is the right version a fair picture of procedural role generation, or a strawman, and what fairer variant would the renders need? Is any claim of what is seen made without a render that shows it? Give each finding its gravity by crit.md, its kind, its render and place, the evidence, the fix, and what the fix may cost the character of the route.

### Rules, by words

- No WebFetch, no long test, nothing written under `/home/andreaaazo/Dev/monad` or `/home/andreaaazo/snap/`. Scratch only under `/home/andreaaazo/.claude/jobs/9a68c0d3/tmp/critic-visivo-engine/`.
- Reply concisely in English, in the format of your agent file.

## Reply

- **What I was given:** the 5 renders, plus the 8 full-size halves beside them. The bar: CLAUDE.md, crit.md, craft.md (Renders, Colour, Contrast, Data), principles 19–21, the "What is seen" section of the revisiona checklist, the brief 2026-12-19 and ADR 0007. After my first look I also read the rationale, `engine-trials.txt` and `variant.txt`. To check fidelity I read ADRs 0014 and 0018, `topics/colour.md` and `reports/systems/2026-12-20-colour-foundations-3.md`, plus the scratch sources (`engine-trials.mjs`, `variant.mjs`, `out/matrix.json`, `out/render-audit.json`, `pages/inuse.html`).
- **What I was not given:** Figma (not read, as asked) and the level-reference images (not opened). The brief carried no author verdict to ignore.
- **Tools:** Read, Bash (ImageMagick 7.1.2-18, python3 -I), WebSearch (not used), SubagentHandback. Scratch files are in `/home/andreaaazo/.claude/jobs/9a68c0d3/tmp/critic-visivo-engine/` (`node.png`, `sel.png`, `datalight.png`, `datadark.png`).
- **First look**, written before the rationale:
  - **Left:** a quiet, cool-neutral interface, near-black ink and actions on violet-grey paper, one ringed violet node as the only accent. It says the roles are authored and the contrast is high on purpose.
  - **Right:** the same layout with the primary action, the pressed destructive state and the selection washed to mid-grey or pink. The primary looks disabled. It says "a machine that picks the minimum", and it is aimed at whoever chooses the engine.
  - **What differs:** only how far each role sits above its contrast floor. The right one loses the action hierarchy and shows 8 and 7 failing pairs on a page that claims to be solved.

| # | Finding | Gravity | Kind | Seen in | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | **The right version is a strawman of procedural role generation, not a fair picture of it.**<br>- Each role gets the least-contrast step that passes the rules where it is the foreground. Nothing constrains a role that is also a ground.<br>- There is no distance between states, and only one hierarchy pair is held.<br>- So rest, hover and pressed collapse to one step by construction, and the variant fails pairs of its own rule set.<br>- No procedural engine a reader would weigh picks floors: Leonardo-style solvers hit target contrasts, and tone systems set fixed offsets between states. The comparison only shows that an engine with no targets is bad.<br>- **Fix:** add a third column, a target solver. Per-role targets: text.primary \|Lc\| ≥ 95; action fills equal to ink; hover and pressed at a fixed ΔL from rest, toward the ground; series.1–4 strongest to faintest at equal ΔLc, the faintest at Lc ≥ 50; every pair where the role is a ground solved jointly (text.inverse ≥ 75 on every fill and on the highlight; mark.ring ≥ 45 against mark.node). Snap to the neutral grid. Render it on the same pages, in light, dark and Brand, and report how many of the 62 pins it reproduces exactly and where it departs.<br>- **Cost to the character:** none to the route. It may weaken the case for hand pins if the solver lands on them. | important | concept | all four `compare-*` renders, right halves; the caption "each role at its least contrast, one pair held" | `engine-trials.mjs` (`own = rules.filter(r => r.fg === role …)`, `least = side > 0 ? Math.min(...ok) : Math.max(...ok)`). Primary fill sampled at rest, hover and pressed in `armorer-system5v-inuse-light.png`: `9C9AA2 9C9AA2 9C9AA2`; signed: `15161C 2C2D36 41414C`. | measured | A target-contrast solver, rendered, that reproduces the same flattening |
| 2 | **The rationale's count of broken pairs is wrong.**<br>- The rationale says the variant "breaks 4 pairs whose role is also a ground".<br>- The renders' footers say 8 failing (light) and 7 (dark), and the matrix holds 22 failing of 261.<br>- They fall on six role pairs:<br>  - text.inverse on action.primary, primary.hover, primary.pressed and destructive.pressed (text and non-text);<br>  - text.inverse on surface.highlight (body);<br>  - mark.node on mark.ring at Lc 0 in light.<br>- A reader deciding the engine gets a number that matches neither the render nor the data.<br>- **Fix:** state 22 of 261 (light 8, dark 7, Brand 7), name the six role pairs, and say Brand is not rendered. | important | execution | `compare-inuse-light.png` / `-dark.png`, footer of the right half | `python3 -I` over `armorer-system5v/out/matrix.json`: 22 failing, listed. The footer text is computed from the same matrix (`pages/inuse.html:125`). | measured | none |
| 3 | **The rationale leaves out the loss that hurts the route most.**<br>- In light the node loses its ring: mark.ring moves to neutral.69, the same lightness as Signal Violet, so it measures Lc 0.<br>- The ringed node is the crest of route B (ADR 0007). The right half shows a bare pale violet dot, on the radio choice and on the chart result.<br>- The renders show more than the rationale says.<br>- **Fix:** add the node to the list of claims, with its pair. In the fair variant of #1, keep mark.ring ≥ 45 against the node. | important | composition | `armorer-system5v-inuse-light.png` "Match the system" (1092,255); `armorer-system5v-data-light.png` result node (≈1065,153) | 3× tile `node.png`: ringed on the left, no ring on the right. Matrix: `light color.mark.node on color.mark.ring nontext 0`. | seen, measured | none |
| 4 | **The variant was not audited as rendered.**<br>- `armorer-system5v/out/render-audit.json` is byte-identical to the signed one: same md5, all text runs pass, with the signed hexes (`#15161C`).<br>- The right half therefore has no as-rendered audit. Only the 261-pair matrix speaks for it, while ADR 0018 says Gold is measured where the reader meets it.<br>- **Fix:** rerun the render audit on the variant pages, and quote its count beside the matrix count. | minor | execution | `armorer-system5v/out/render-audit.json` | `md5sum` of both files: `8cc8540f…` for each | measured | A variant audit kept elsewhere and named |
| 5 | **"Four data series one grey" is shown in light but barely in dark.**<br>- The signed dark series already sit at L 0.70–0.86, against 0.69 in the variant. In `compare-data-dark.png` at 50% the two halves read almost the same. At 1:1 the signed series.1 is a little lighter, and nothing more.<br>- The claim holds in light only.<br>- **Fix:** say "in light". For dark, show the lightness-only render (criterion 3 of the brief) of both versions, or drop the claim. | minor | execution | `compare-data-dark.png`, line chart | 1:1 tile `datadark.png`; series pins in `engine-trials.txt` | seen | A lightness-only render where the dark difference is plain |
| 6 | **The ramp sheet proves reproduction, not a choice.**<br>- The signed neutrals were defined by this rule (`topics/colour.md`, "Neutrals come from one rule"), so 22 of 22 equal is a check that the code is faithful.<br>- Two identical rows of swatches show it no better than the labels do. The equality is "component by component", which a HEX label cannot show.<br>- **Fix:** add a third row with the ΔEOK per step (all 0), or a difference image, and present the sheet as a check of the generator, not as evidence for authored roles. | minor | execution | `neutral-ramp.png` | Labels read equal across both rows; T1 in `engine-trials.txt` | seen | none |
| 7 | **The proof is unreadable at the size the comparison is seen.**<br>- At 50% the footers that carry the evidence ("0 failing" / "8 failing") and the Lc labels are about 9 px.<br>- **Fix:** keep the 50% composite for the gestalt, and add a 1:1 strip of the footer and the action grid of both halves. | minor | composition | `compare-inuse-*.png`, bottom line | read at composite size | seen | none |
| 8 | **The argument rests on a test that refutes a position nobody holds.**<br>- "0 of 50 roles at their least-contrast step" only shows the pins carry headroom, which no target engine would deny. The renders add a picture of the same strawman.<br>- **Fix:** replace T2 with "distance of each signed pin from the target solver's result" (see #1). | important | concept | rationale, "The evidence"; all `compare-*` | `engine-trials.txt` T2 | inferred | A cited engine that selects floors |

- **Left version, reproduced as signed: yes.**
  - 90 hex values of the role table of `reports/systems/2026-12-20-colour-foundations-3.md` (light, dark, Brand) match `armorer-system5/out/views.json` with 0 differences. My python3 -I script parsed the table and compared each value.
  - The matrix has 261 pairs and 0 failing, the signed count.
  - The series pins (0.41, 0.50, 0.58, 0.66 in light; 0.86, 0.81, 0.76, 0.70 in dark), the placeholder at 0.52 and 0.77, and the reverse highlight all match ADRs 0014 and 0018.
- **Character:**
  - ink-black actions and text on paper that is darker than the raised face;
  - the single ringed violet node as the crest;
  - the Flux Blue hairline structure;
  - reverse selection.

  The fair variant must keep the node's ring and the ink fill of the primary, or it does not test this route.
- **Runner-up: roles solved from targets, the strongest case for it.**
  - Three crits have already found pin errors that a solver with ordering and ground constraints catches by construction: dark series.1 was the faintest, the dark placeholder equalled the secondary ink, and a tint failed the highlight (ADRs 0014, 0018).
  - Targets give Brand, a future P3 gamut or a high-contrast mode by derivation instead of 62 more pins.
  - A change to one target spreads to every role it governs, the same way everywhere.
  - If the solver lands on most signed pins, hand pins add maintenance without adding character. Only that rendered comparison can decide it, and it is missing.
- **Right as it is:**
  - The variant's flattening of primary rest, hover and pressed is real, measured at the pixel.
  - In the variant the reverse highlight reads grey on grey, in both themes (`sel.png`).
  - The signed version passes every pair it shows, and its 50% halves are the same source as the full-size ones.
  - The captions name each version honestly: the right one says "least contrast, one pair held".
  - Both halves use the same content and size, side by side, as craft.md asks.

**Verdict:** the left side is faithful to the signed foundations. The right side is a strawman, not a fair picture of procedural generation. The rationale counts fewer broken pairs than the renders show, and it leaves out the lost node ring. The comparison needs a target-solver column before it can decide the engine.
