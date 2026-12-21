<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Crit of the revised colour foundations, 2026-12-20: the critics' briefs and replies

A part of `.ai-docs/reports/crits/2026-12-20-design-systems-colour-foundations-2.md`. It holds, word for word, what each critic was given and what it returned. The verdicts are in the report.

## Brief A

Read first: /home/andreaaazo/Dev/monad/armorer/CLAUDE.md and /home/andreaaazo/Dev/monad/armorer/.claude/agents/critic-visivo.md. Where CLAUDE.md asks to read the Figma file first: the lead read it today; its cards and frames are given as images below; do not call the Figma MCP.

The work: the revised colour foundations of Armorer (the design system of the Monad brand), from the chosen route "B · Paper and hairline" (paper one step under Paper White, structure in Flux Blue hairlines, ink text, one ringed Signal Violet node where a rule meets what matters). It is a second round: an earlier crit asked for a revision.

FIRST LOOK, before any other file: look at these renders at their size of use and write your three lines for the whole (what it says, to whom, what makes it different). All in /home/andreaaazo/Dev/monad/armorer/.ai-docs/reports/systems/2026-12-20-colour-foundations-2/:
- inuse-light.png, inuse-dark.png: 1440x900, the colour roles in use (surfaces, actions in their states, focus, fields, highlighted text, one choice and several choices), on a laptop at scale 1.
- data-light.png, data-dark.png: 1440x900, data: one series with the result's node, and four series as lines.
- node-light.png, node-dark.png: 1440x900, the guideline "where the node goes".
- roles-light.png, roles-dark.png, roles-brand.png: 1440x1800, the documentation page of every role, scrolled.
- brand-context.png: 1920x1080, a cover in the Brand context without artwork; and, outside the repository, the same cover with the owner's artwork, route B's version and this one side by side: /home/andreaaazo/.local/share/armorer/systems/2026-12-20-colour-foundations-2/brand-art-side.png (each half a 1920x1080 cover reduced to half).
- lightness-evidence.png: route B's real Evidence page and the revised one, in lightness only, each at half size.
- ramp-compare-*.png: route B's real pages at half size, with the roles held and only the rule of the neutrals changed (pure grey, a straight line, the signed rule).
- combinations.png: the in-use page in each of 18 combinations of theme setting, system colour scheme and context, each at a quarter.
- cvd-light.png, cvd-dark.png: 1:1 crops under emulated colour vision deficiencies.
For comparison, the first round, which the earlier crit judged: /home/andreaaazo/Dev/monad/armorer/.ai-docs/reports/systems/2026-12-20-colour-foundations/ (inuse-*.png, node-*.png, roles-*.png, brand-context.png), and the chosen route as signed: /home/andreaaazo/Dev/monad/armorer/.ai-docs/reports/directions/2026-12-20-colour-language/B-evidence-light.png, B-evidence-dark.png, B-product-light.png, B-product-dark.png.

THEN the bar, each file whole: /home/andreaaazo/Dev/monad/armorer/.ai-docs/crit.md, .ai-docs/craft.md (Renders, Colour, Contrast, Data), .ai-docs/agency.md, principles 19, 20 and 21 of .ai-docs/principles.md, the signed brief .ai-docs/reports/briefs/2026-12-19-colour-language.md, the chosen route in .ai-docs/reports/directions/2026-12-20-colour-language.md (route B and its critique), ADR .ai-docs/decisions/0007-*.md, .ai-docs/topics/design.md and .ai-docs/topics/colour.md. The level references, in /home/andreaaazo/.local/share/armorer/references/: a colour specification: tailwind-colors (ordinary), geist-colors (good), atlassian-color-roles (excellent); colour in evidence: owid-life-expectancy, datawrapper-colors, distill-momentum; colour in controls: bootstrap-buttons-variants, github-primer, atlassian-color-states. The owner's cards and art direction: /home/andreaaazo/snap/chromium/common/armorer-routes/kit/refs/figma-color-cards.png, figma-visual-alignment.png, figma-strategic-foundations.png.

ONLY AFTER your first look is written: the request, the earlier crit /home/andreaaazo/Dev/monad/armorer/.ai-docs/reports/crits/2026-12-20-design-systems-colour-foundations.md (its findings 1 to 14 and 16 to 21 were to be answered; 15 the user kept), and the author's rationale, the design report /home/andreaaazo/Dev/monad/armorer/.ai-docs/reports/systems/2026-12-20-colour-foundations-2.md with its source/ folder.

The question: judge the revised foundations by the creative rubric of crit.md, against the brief, the route and the level references, at the size of use and in each view (light, dark, Brand). Does each finding of the earlier crit get a fix that holds when seen, and did any fix cost the route its character or bring a new fault? Does it do what was asked, no less and no more? Every finding with its gravity by crit.md, its kind, its render and place, the evidence, the fix, and what the fix may cost the character. Say what gives the work its character. Never a vague wish.

By words: no WebFetch, no long test, nothing written under /home/andreaaazo/Dev/monad or in /home/andreaaazo/snap/chromium/common/; scratch only under /home/andreaaazo/.cache/armorer-research/critic-visivo-foundations-2/. APCA is at /home/andreaaazo/snap/chromium/common/armorer-routes/kit/apca/package/src/apca-w3.js (apca-w3 0.1.9). Reply concisely in English, in the format of your agent file.

## Reply A

- **First line.** I was given:
  - the 2026-12-20 renders in `colour-foundations-2/`, the first round's renders and route B's signed pages;
  - the bar: `crit.md`, `craft.md`, `agency.md`, principles 19–21, the brief, the routes report, ADR 0007, `topics/design.md` and `topics/colour.md`;
  - the level references, the owner's Figma cards as images, and, only after my first look, the earlier crit, the design report and `source/`.

  I was not given the live Figma file, the `/revisiona` checklist (not read) or the earlier crit's `critique.md` part. The report's claims ("0 failing", "signed", "the node keeps its place and ring") were ignored as verdicts and checked against the renders.
- **Tools.** Read, Bash, WebSearch (not used), SubagentHandback. Grep and Glob are named in the agent file but were not available in this run. Scratch is in `/home/andreaaazo/.cache/armorer-research/critic-visivo-foundations-2/`: `s/a.mjs` runs `apca-w3` 0.1.9 `APCAcontrast` with `fontLookupAPCA`, and the 1:1 crops are `dn-all.png`, `bl-dark.png`, `fields.png`, `frl.png`, `data-gray.png` and `c-*.png`.
- **First look** (written before any rationale):
  - What it says: ink on a paper that is nearly grey does all the work, a Flux Blue hairline rules the evidence, and one Signal Violet dot marks the single thing that matters.
  - To whom: technical readers of Monad's evidence pages and product views, and the owner who signs the system.
  - What makes it different: violet is never a fill, a word or a button. It appears only as one node at a joint of a rule. Every action is ink, where most systems use an accent button.

| # | Finding | Gravity | Kind | Seen in | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | **In dark, the series that matters is the faintest line.** In light, `series.1` (Signal Violet's curve, the subject) is the strongest series and `series.4` (state.error) the weakest. In dark the order flips: the subject recedes and state.error is the brightest line. A reader of a dark Evidence chart is led to the wrong series, which goes against the brief's "the result first" and Distill's level of one meaning carried through the figure. **Fix:** split the role in two. `color.data.single` takes the route's one-series weight (light 0.41, dark 0.70). `series.1` to `series.4` are ordered by contrast in both themes: light 0.41 to 0.66, dark 0.86 down to 0.70. **Cost:** one role more (30). The single bar keeps the route's weight, so the character holds. | important | composition | `data-dark.png`, the four-series chart; `data-gray.png`, right half | `a.mjs`: `4A4954:F3F1F4` gives 82.3 and `939199:F3F1F4` 50.2 (light, `series.1` strongest); `9F9DA5:121319` gives −49.1 and `D2D0D5:121319` −77.9 (dark, `series.1` weakest). The report lists the same values (Data quieter than the result). | measured | A rule that the series ordinal carries no rank. But then the subject series needs another cue, and none is drawn. |
| 2 | **In dark, the placeholder reads as a typed value.** The dark placeholder is `neutral.86`, the same value as `text.secondary`. It sits 0.09 L under the value at the same 18 px and weight 400, against 0.30 in light. "Untitled report" next to "Monad" looks like a filled field, so a user may skip a required field. **Fix:** dark placeholder at the lowest step that passes Gold's non-fluent rule at 400. That lies between 0.77, which fails by half a pixel per the report, and 0.86, so about 0.80. Add a copy rule: a placeholder is a hint ("e.g. Q3 benchmark"), never a plausible value. **Cost:** none to the character. | important | execution | `inuse-dark.png`, Name and Owner fields; side by side in `fields.png` | `render-audit.json`: "Untitled report" `#D2D0D5` 400 18 px; "Monad" `#F0EDF1` 400 18 px. `D2D0D5:1E1F26` −76.5 against `F0EDF1:1E1F26` −94.7. | measured | A reading test where users tell the dark empty field from the filled one at a glance. |
| 3 | **The role documentation is cut off at 1800 px, in the middle of a row, in all three views.** Seven of the 29 roles are never seen documented: state.warning, success and info, and data.series.1 to 4. `state.error` is half cut. The page says "29 tokens" and shows 22. This breaks principle 19: what the descriptions say for those roles is not seen. **Fix:** render the full page height, or a second 1440×1800 tile, for light, dark and Brand. | important | execution | `roles-light.png`, `roles-dark.png`, `roles-brand.png`, bottom edge | `render-audit.json` lists 29 `color.*` rows for `roles.html#light`, the last eight from `state.error` to `series.4`. The image ends at y 1800 inside the `state.error` row. | seen | A render of the remaining rows. |
| 4 | **On the dark data page, the result is not found first in lightness alone** (brief, criterion 3). The node sits at L 0.71, the densest point of the chart, among four markers within about 20 px, and it covers Signal Violet's own marker at 0.7. In dark the node has no ring (the user's variant), and in grey it is one more grey disc. **Fix,** within the user's decision: make the node the end of a rule, the route's own joint. Draw a horizontal leader from the label "Signal Violet itself" to the node's ground gap. Set the label at the node's height, to the right of the cluster, away from the 0.7 grid. Draw the series' 0.7 marker under the node, offset or omitted with a note. **Cost:** none. It applies the route's idea more literally. | important | composition | `data-dark.png` and `data-gray.png`, right chart at 0.7; `cvd-dark.png`, tritanopia and achromatopsia | In grey, the dark node is mid-grey among light-grey markers. `dn-all.png`, fourth panel. `B184FF:9F9DA5` gives Lc 0.0 against `series.1`. | seen | A lightness-only view of the dark data page where a viewer finds the node first. |
| 5 | **The leader of "Signal Violet itself" runs about 6 px beside the 0.7 gridline.** Two near-parallel verticals read as a doubled rule. The leader also ends on the state.error diamond, not on the node. **Fix:** finding 4's horizontal leader, or end the vertical leader inside the node's gap and move it at least 12 px off the grid. | minor | execution | `data-light.png` and `data-dark.png`, x ≈ 1109 and 1115, y 220 to 340 | 1:1 crop `dn-all.png` | seen | none |
| 6 | **The combination sheet's labels contradict what it shows in 10 of its 18 tiles.** Examples: "Light · Evidence and Product", `#F3F1F4` and "82 pairs of the light theme" printed over a dark or Void page (auto with a dark system; every Brand tile). The colours are right (`combinations.json` 18 of 18), but the image that proves finding 3 of the first round cannot be read alone. **Fix:** print the resolved theme and context, and the resolved hex values, from the computed styles of each tile. | minor | execution | `combinations.png`, tiles "theme auto, system dark, …" and the whole Brand row | crops `c-autodark-ev.png` and `c-light-brand.png`; pixel 30,560 is `#030306` under a label reading `#F3F1F4`. The report admits it: "The printed labels follow the page's own hash". | seen | none |
| 7 | **On a list row, focus has no gap.** On rows the ink ring is drawn as the row's own edge. `color.focus.ring` says "outside the control, with a gap of the surface". **Fix:** either a 2 px gap on rows as on buttons, or the description names the row exception. | minor | execution | `inuse-light.png` and `inuse-dark.png`, "Evidence, dark" | `frl.png`: the row ring touches the row, the button ring has its gap | seen | none |
| 8 | **The node page with no chart has three near-aligned left edges:** "Result" and the body at x 523, the node's centre at 530, the result sentence at 551. **Fix:** either hang the sentence from the node's right edge (rule start, x 541), or align the label and body to the sentence. | minor | composition | `node-light.png` and `node-dark.png`, middle column, top | measured on the render | seen | The indent written as meant, with its reason. |
| 9 | **No disabled action is rendered.** The route showed a disabled column for each action; the in-use page shows a disabled field and a chip only. **Fix:** add a disabled column (dashed edge, no fill, `text.disabled`) to the Actions grid. | minor | execution | `inuse-*.png`, Actions; compare `B-product-*.png` | seen | seen | none |
| 10 | **The report says that under colour-vision simulation "the node keeps its place and ring".** In dark and Brand there is no ring. **Fix:** correct the sentence. | minor | execution | `cvd-dark.png` | seen | seen | none |

The earlier crit's findings, judged on the renders:

- **1:** holds. The audit has no `text.secondary` under 500; the two runs at 400 in secondary-coloured ink are the dark placeholder (finding 2) and the 26 px Brand tagline (−78.5, passes).
- **2:** holds for one series (`lightness-evidence.png`: the two pages read the same). For four series it does not hold in dark (finding 1).
- **3:** the colours hold; the labels do not (finding 6).
- **4:** holds, except the dark placeholder (finding 2).
- **5, 7, 8, 16, 17:** hold, as seen.
- **6:** holds on buttons, not on rows (finding 7).
- **18:** holds on `inuse`. The data page has two nodes with one subject, which brief principle 1 allows.
- **9 to 14, 19 to 21:** not visible in renders, so not judged here.

No fix added chroma or a second meaning for the violet.

**Character.** It holds through the fixes, and must survive the fixes above:
- the page one step under Paper White;
- every word in ink;
- Flux Blue only on the section rule, the chart grids and the cover frame;
- one ringed (in dark, grounded) violet node at a joint, and the node guideline sheet, still the strongest artefact;
- focus an ink ring, apart from selection;
- Delete ink until pressed;
- quiet states with an icon and a word.

The ADR's named risk is visible in `inuse-light.png`: in Product the identity rests on one node and one blue rule. That is the route as signed, not a defect of this round.

**Runner-up.** The strongest case for the tint highlight, which the author rejected:
- **It passes Gold at the content size.** `neutral.90` under ink measures 85.2, which needs only 16.5 px at weight 400. The author measured it at 16 px, but the pages set content at 18 px. In dark, ink on `neutral.30` gives −92.2 and passes even at 16 px.
- **Reverse ink is the primary button's form.** A selected phrase looks like an Apply button. A long selection becomes the heaviest mass on an Evidence page, and a glare block in dark.
- **A tint keeps selection light** and leaves reverse ink to mean one thing, the primary action, which is what "one role per colour" asks.

**Right as it is.**
- The violet is never text or a fill outside the "Don't" examples, and there is one node per view on `inuse` and `node`.
- Flux Blue is held to structure: `7883B2:F3F1F4` 56.5 and `9AA3C5:121319` −52.3, both over Lc 45.
- The dark node keeps a ground gap from the bar and lines, so violet never touches grey (`bl-dark.png`).
- Light primary pressed (`#41414C`) is now visibly apart from rest. Hover is a visible ΔL 0.10, though APCA clamps it to 0.0; no contrast target applies to a state change.
- The Brand cover sits on Void with the 0.90 display ink. With the artwork, both halves of `brand-art-side.png` hold the field and the node.
- States carry an icon and a word, and survive every simulation in `cvd-*.png`.
- Reverse highlight, disabled 0.52 and 0.77, and light placeholder 0.50 are each visible and distinct in light.
- The three neutral rules in `ramp-compare-*` cannot be told apart at the size of use. This is the user's rule (ADR 0010), not a defect.

## Brief B

Read first: /home/andreaaazo/Dev/monad/armorer/CLAUDE.md and /home/andreaaazo/Dev/monad/armorer/.claude/agents/critic.md. Where CLAUDE.md asks to read the Figma file first: the lead read it today; do not call the Figma MCP; the five brand colours are in /home/andreaaazo/Dev/monad/armorer/.ai-docs/topics/colour.md.

The work, whole: the revised design report /home/andreaaazo/Dev/monad/armorer/.ai-docs/reports/systems/2026-12-20-colour-foundations-2.md and its folder beside it: source/tokens/ (the DTCG 2025.10 token files, the resolver, contrast.json and its schema: the source, written by hand), source/src/ (resolve.mjs, the resolver; generate.mjs, the CSS and views; check.mjs, the pairs; compat.mjs, rule.mjs, oklch.mjs, pages-data.mjs), source/tools/ (tests.mjs, cdp.mjs for the combination and render audits and the colour-vision emulation, rules-on-list.mjs, compose.sh, render.sh), source/out/ (matrix.json, combinations.json, render-audit.json, permutations.json), source/pages/, source/fonts-installed.json; and the decisions and docs written with it: .ai-docs/decisions/0013-*.md, 0014-*.md, 0015-*.md (and 0008, 0009, 0011, 0012 that it builds on), .ai-docs/topics/design.md ("System", "What is supported", "Open points"), .ai-docs/topics/colour.md ("Foundations of the interface").

The request as the user gave it: "/sistema-progetta .ai-docs/reports/crits/2026-12-20-design-systems-colour-foundations.md 1-14,16-21": answer those findings of the earlier crit /home/andreaaazo/Dev/monad/armorer/.ai-docs/reports/crits/2026-12-20-design-systems-colour-foundations.md (finding 15 the user kept). The brief's deliverable 3 (.ai-docs/reports/briefs/2026-12-19-colour-language.md) still says what the foundations owe.

The bar, file by file: the system rubric of .ai-docs/crit.md; .claude/skills/revisiona/checklist.md (Design system, What is seen, Reversibility and blast radius, Tests, Scale of gravity); .ai-docs/principles.md (3, 4, 5, 9, 10, 11, 12, 17, 21); .ai-docs/critique.md; the brief; ADRs 0005, 0006, 0007; .ai-docs/craft.md (Colour, Contrast, Data, Renders); .ai-docs/sources.md. The DTCG 2025.10 texts as read at their origin: /home/andreaaazo/.cache/armorer-research/2026-12-20-system/sources/dtcg-format.txt, dtcg-color.txt, dtcg-resolver.txt, schema-format.json, schema-resolver.json.

To rerun anything, copy the scratch copy and work only in your copy: cp -r /home/andreaaazo/snap/chromium/common/armorer-system2 /home/andreaaazo/snap/chromium/common/critic-system2 is NOT allowed (do not write under snap); instead copy to /home/andreaaazo/.cache/armorer-research/critic-system-2/ and point the kit link again: ln -sfn /home/andreaaazo/snap/chromium/common/armorer-routes/kit <your copy>/kit . In the copy: `node src/generate.mjs`, `node src/check.mjs`, `node work/tests.mjs` (the prototypes of the planned tests) rerun. The Chromium of the machine is a snap and cannot read hidden folders, so the render audits (work/cdp.mjs) can only be rerun from the original folder; read their outputs in source/out/ instead, and their code. Python 3 with jsonschema 4.19.2 is on the machine; APCA is apca-w3 0.1.9 at kit/apca/package/src/apca-w3.js.

The question: find what is wrong. Each finding with evidence anyone can rerun. Does each answer to the earlier crit hold, and does the revision do what was asked, no less and no more? Judge each row of the system rubric, PASS, FAIL, NOT SEEN or NOT APPLICABLE with its proof. In particular: is resolve.mjs faithful to the DTCG Resolver as read, and do its refusals cover what the spec makes an error; is the contrast data complete and its check sound; do the combination and render audits prove what the report says, and could they pass while a fault stands; does each number the report and the ADRs claim match the source; are the one-way doors planned by principle 17; are the planned tests at the lowest level, and is any missing; do the docs written say what the source does. Each finding with its gravity by the checklist's scale, how sure it is (verified, reproduced, inferred), and its fix.

By words: no WebFetch, no long test, nothing written under /home/andreaaazo/Dev/monad or under /home/andreaaazo/snap/; scratch only under /home/andreaaazo/.cache/armorer-research/critic-system-2/. Reply concisely in English, in the format of your agent file.

## Reply B

- Given: the revised report `.ai-docs/reports/systems/2026-12-20-colour-foundations-2.md` and its folder (tokens, resolver, contrast data and schema, src, tools, out, pages, fonts-installed.json), ADRs 0005–0015, `topics/design.md`, `topics/colour.md`, the earlier crit, the brief, and the bar files. The DTCG texts were read as cached. The brief held no verdict from the author. Not given: the Figma file (I was told not to call it), `brand-art-side.png` (outside the repo), and the snap Chromium for the render audits. I reran one nesting trial headless from a `data:` URL, which needs no file access.
- Tools: Read, Bash, WebSearch, SubagentHandback.
- Scratch: `/home/andreaaazo/.cache/armorer-research/critic-system-2/`. `node src/generate.mjs && node src/check.mjs && node work/tests.mjs && node work/rules-on-list.mjs` reproduce what the report claims: 242 pairs with 0 failing, 13 of 13 tests, 242 pairs with 0 failing for each of the three rules, and a matrix identical byte for byte. My probes are in `scripts/` (`ra.mjs`, `cover.mjs`, `neg.mjs`, `nums.mjs`, `nest.url`).

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The fonts are a one-way door, and it is unplanned and recorded two ways.** The report keeps the "Test Tiempos" trial files out (report:245) and lists 8 Tiempos files (:152). ADR 0015 and `design.md` "System" put in every Tiempos file, including 24 Klim trial files at 1.012, on the user's "tutti i 4 font sono dentro". That sentence names four families, not the trial cuts. ADR 0015's mitigation, "stay out of any release until the owner confirms in writing", cannot hold: a commit to a public repository is the publication. Increment 4 has no steps for that door, no undo, and no licence text to put in the REUSE annotations. The door is also missing from "Governance and doors". Checklist: a one-way door without its plan, and a typeface without its licence recorded, are blocking. | blocking | report:152,245; ADR 0015 Decision and Risks; `design.md` System "Fonts"; `fonts-installed.json` holds 53 entries, 24 of them `Test Tiempos … 1.012` | verified | The user's written yes on the exact file list for a public repository; the report and ADR aligned; licence texts named for REUSE. |
| 2 | **The render audit can pass a repeat of finding 1.** `cdp.mjs:53,57` treats any run whose colour equals the disabled or placeholder hex as non-fluent. In dark and Brand, `text.placeholder` = `text.secondary` = `#D2D0D5`, so 64 secondary-ink runs were judged by the lenient rule (Lc + 20). Dark secondary at 16 px / 400 (Lc −77.9) needs 18 px by lookup, but only 15.5 px by the non-fluent rule, so it passes. In light, `series.2` = placeholder `#63626C`. Today's runs all pass the strict rule too (only the 7 disabled runs fail it), so no fault hides now. Also, inuse, data and node are never audited in Brand. | important | `out/render-audit.json`: `dark #D2D0D5 non-fluent: 59`, `brand … 5`; `node scripts/ra.mjs` | reproduced | An audit that classifies by the declared role (a class or data attribute), not by hex, with a negative fixture that must fail. |
| 3 | **`resolve.mjs` is not faithful to the Format and the Resolver.** Several forms the specs require or forbid are dropped or accepted silently: (a) a token written as a JSON Pointer `$ref` (Format 6.6.2, MUST support) vanishes: 28 roles and no error. Downstream it surfaced only as the misleading "dark/brand differs from light/brand". (b) Group `$extends` (Format 6.4) is ignored. (c) Override keys beside `$ref` (Resolver 4.2.2, MUST) are ignored. (d) The input key `constructor` passes (Resolver 6.1), and the value `toString` throws a TypeError. (e) An inline `resolutionOrder` object without `name` and `type` passes (Resolver: MUST throw). (f) Circular set references end in a RangeError (stack overflow). (g) A token named `$x` is dropped. The 7 negative tests cover none of these. | important | `src/resolve.mjs:13,24-31,48,63`; `node scripts/neg.mjs`; `dtcg-resolver.txt:1118-1126,1337-1341,1472,1893-1896`; `dtcg-format.txt` 6.4, 6.6.2 | reproduced | `neg.mjs` throwing a named error for each case. |
| 4 | **The CSS follows the Resolver only at the root.** In a nested subtree it diverges: `data-theme="light"` inside Brand gives `#F3F1F4`, though light/brand is `#030306`. `data-context="evidence"` inside Brand keeps `#030306`. The combination audit sets attributes only on `<html>`, so it cannot see this. The report's guideline ("a context is set by `data-context`") and the unanchored selector invite nesting, for example a Brand cover in an Evidence document. | important | `chromium --headless=new --dump-dom "$(cat scripts/nest.url)"` gives `{"lightInsideBrand":"#F3F1F4","evidenceInsideBrand":"#030306",…}`; `cdp.mjs:26` | reproduced (whether nesting is supported: inferred) | A written rule "attributes on the root only", checked; or generated resets plus nested cases in the audit. |
| 5 | **Finding 11 is half answered.** `check.mjs:9-14` proves that each role is named in some rule. It does not prove that each pair the pages use is listed. "The node on a raised row", which finding 11 names, is still absent from `contrast.json` (dark −46.8: it passes, but is unlisted). Non-text uses in the renders are not audited at all. | important | `tokens/contrast.json` (`mark.node` only on `mark.ring`); `node scripts/cover.mjs` | verified | A test that reads every rendered pair, text and non-text, and refuses any pair that is not in `contrast.json`. |
| 6 | **The data specimen breaks the rule it claims to meet.** The line chart draws `border.structure` at `stroke-opacity: 0.5`. Composited on the page this gives Lc 28.7 in light and −18.1 in dark, under ADR 0006's Lc 45 for graphical objects. The footer still reads "0 failing". `colour.md` asks for pairs "after compositing". | important | `pages/data.html:57`; composited `#B6BAD3` on `#F3F1F4` = 28.7, `#565B6F` on `#121319` = −18.1 (`apca-w3` 0.1.9) | reproduced | Grids declared decorative with their own rule, or drawn at full value. |
| 7 | **Finding 6 is half answered.** The ring is "measured against the gap, never the fill", but the gap's width "waits for a space token" (report:82). On the primary action, ring and fill are one ink (Lc 0.0), so the separation again rests on an unstated value. The selection lists draw focus inside the row (`outline-offset: -2px`) with no gap, against the token's own description. | important | report:82; `inuse.html:59`; `inuse-dark.png`, row "Evidence, dark" | verified | A minimum gap written into the focus rule now; list focus with the gap. |
| 8 | **The dark placeholder is secondary ink.** In dark and Brand, `text.placeholder` = `text.secondary` = `neutral.86`, near the entered value at 0.95. In `inuse-dark.png`, "Untitled report" reads like a value. Light keeps 0.50 against 0.20. This is the shape of finding 5, and no option was compared. The 0.86 is forced by measuring the non-fluent rule at 16 px and weight 400. | important | `dark.tokens.json`; `inuse-dark.png`, Name and Owner fields; `nums.mjs` (dark placeholder −76.5 to −78.5) | verified | Options compared at the content size, and a value of its own. |
| 9 | **The highlight fallback is weaker than the tint it replaced.** ADR 0014 and the pre-mortem name `neutral.86` under ink as the fallback. It measures Lc 77.9: 18 px needed at 400, 16 at 500. The rejected tint, `neutral.90`, measures 85.2: 16.5 px at 400, 15.625 at 500. The fallback switches to weight 500, but a selection cannot change the weight of the text. | important | `nums.mjs`: `fontLookupAPCA` rows for 77.9 and 85.2; ADR 0014 Risks; report:72-75,205 | verified | A criterion on which `neutral.86` beats `neutral.90`. |
| 10 | **Forced colours are not seen.** The node is a background with a box-shadow ring, and the highlight is a background. Under forced colours both are likely removed, so a single choice would lose its only mark. `craft.md` Colour asks the system to honour that mode. | important | `inuse.html:53,60`; report "Not verified" | inferred | A render with `Emulation.setEmulatedMedia` `forced-colors: active` showing the node. |
| 11 | **The grammar test cannot catch the risk ADR 0013 gives it.** It accepts `color.state.error.pressed.hover` and `color.surface.raised.selected`, because any `[a-z]+` passes as a variant. | minor | `tools/tests.mjs:25`; `node -e` regex probe, all four probes true | reproduced | A closed variant set (ordinal or enum) and a closed state enum. |
| 12 | **Generated files edited by hand, and a migration script left in the source.** `pages/armorer.css` and `pages/data.js` carry SPDX headers the generator does not write, so they are not byte-identical to its output. `tools/edit-v2.mjs` rewrote the hand-written token files, and its placeholder values (52/77) no longer match the tokens (principles 5, 9, 12; finding 12). | minor | `diff out/armorer.css …/source/pages/armorer.css` shows the two header lines; `edit-v2.mjs:23` | verified | The generator writing the header; the script removed. |
| 13 | **Numbers and wording.** (a) "the new ADRs are `PENDING`" (report:18,252), while the files read Status: Accepted and only their Critique is pending: finding 21 recurs. (b) "node against ring 47.9 light": the matrix gives −47.9. (c) "disabled failed by half a pixel at 400": dark needs 17.5 px, 1.5 px over. (d) "6 of 6 valid" has no script in `tools/`. My rerun gives 0 errors on all 6. (e) ADR 0010, now superseded, is cited as the authority (report:57, `design.md`). (f) Finding 20's "cannot be" is wrong: the roles route B has (22 mapped in `compat.mjs`) could be measured. (g) "Locked by the owner" carries information, yet is audited as non-fluent: it fails the lookup (18.5 px needed in light, 21 in dark). | minor | report lines cited; `out/matrix.json`; `nums.mjs`; `ra.mjs` | verified ((g) inferred as a use) | none |

System rubric:

| Row | Verdict | Proof |
| --- | --- | --- |
| Fidelity | FAIL | Pages hold no literal colour (grep: 0), and all 18 root combinations match the Resolver. But nested subtrees diverge (#4), and the grid uses a 0.5 alpha that no token holds (#6). |
| Completeness | FAIL | The focus gap has no value (#7); the pair list is not proven complete (#5); the dark placeholder has no value of its own (#8). |
| Generativity | FAIL | A Brand section inside an Evidence document needs a rule the system lacks (#4). Selection, highlight, disabled and placeholder are now generative. |
| Accessibility | FAIL | Contrast is computed at the unit level, and all 242 pairs pass. But the render audit is unsound for dark secondary ink (#2), non-text is not audited and the grid fails (#6), and the fallback fails (#9). |
| Behaviour | NOT SEEN | Forced colours, a user's text override and keyboard need renders with forced colours and a user stylesheet, and components (#10). |
| Words | NOT SEEN | No `/copy-scrive` pass. The footers are now true. |

How each answer to the earlier crit holds:
- Hold: 2, 3 (at the root), 7, 8, 9, 12 (apart from #12 here), 13, 14 (the render part), 17, 18, 19.
- Partly hold: 1 (#2), 4 (the specimen uses `<mark>`; no `::selection` rule is generated), 5 (#8), 6 (#7), 10 (#3), 11 (#5), 20 (#13f).
- Recurs: 21 (#13a).
- Holds as the user decided: 16 (not seen by me).
- Nothing beyond the request was added, except the fonts widened to trial cuts (#1).

Tests that are missing, each at the lowest level: the resolver's refusals of #3 (unit); the same role set in every permutation, asserted directly (unit); a static check of the layer order plus nested cases in the combination audit (render); a negative fixture for the render audit (render); a non-text render audit with compositing (render); the schema-validation script in the folder (static).

- Runner-up:
  - CSS: generate per-permutation selectors with explicit resets (`[data-context="evidence"], [data-context="product"]` re-establishing the theme values) instead of layers alone. This follows the Resolver in any subtree, and keeps the specificity-free precedence.
  - Fonts: keep the commercial families encrypted in the repository, or in a private store fetched by hash in CI (the sops-nix precedent of monados). Renders stay reproducible and nothing is published. ADR 0015 rejects "fetched in CI" on "no network without a hash", although that option was pinned by hash.
- Right as it is:
  - All 35 primitives, the 22 neutrals (C, H, hex) and the 29 × 3 role values match the report.
  - 34 rules give 242 pairs (82/80/80) with 0 failing; 644 runs and 18/18 combinations, as written.
  - The non-fluent rule matches ARC Gold (reduce by Lc 20, floor Lc 30; `arc-tests…txt:130-133`), and so do the 36 px large rule and its cap of 90.
  - The swapped order test really reads the files.
  - Tests assert literals, not `rule.mjs`; `generate` refuses colours outside sRGB.
  - Light pressed is now apart from rest; display text in dark measures −85.8.
  - The data series sit quieter than the result: light 82.3 to 50.2, dark −49.1 to −77.9.
  - The rendered pages contain no literal colour.

## Rebuttal

None: no finding of either critic was rejected.
