<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# System of the colour engine, 2026-12-21

- Skill: /sistema-progetta
- Commit: `0ad7991` in the worktree `.claude/worktrees/crit-colour-foundations-3`.
- Answers: `.ai-docs/reports/research/2026-12-21-landscape-procedural-colour-engine.md`, and the user's request to design the procedural colour engine, reopening ADRs 0008 and 0023.
- Reference: the signed foundations, `.ai-docs/reports/systems/2026-12-21-colour-foundations.md` and ADR 0018. Figma's Color Specification (`579:1150`) was read through the Figma MCP on 2026-12-21 and is byte-identical to the capture of the morning.

## Summary

- **The engine** has five stages that do not mix: decisions, generation, resolution, validation and export.
  - **Authored, in DTCG:** the decisions (five anchors, eight chromatic steps, 62 role pins, themes and contexts, contrast rules), plus one rule file.
  - **Generated:** what that rule derives, the 22 neutrals, exactly as signed; and every output after it (resolved views, the pair matrix, provenance, CSS, Figma).
- **Roles stay authored.** The constraints a solver would apply (order, distinct states, every pair on every ground) become checks that fail, never corrections that move a value. That is the user's decision, ADR 0024.
- **Level: normal.** No published name, value or pair changes. The architecture of the source changes (ADR 0024, superseding ADR 0008), and a visual critic read the comparison.

## Goals

| Goal | Met when |
| --- | --- |
| G1. The signed palette, reproduced exactly | The rule regenerates the 22 neutrals component by component (`source/engine-trials.txt`, T1: 22 of 22). The 60 role pins and the 2 Brand overrides are unchanged, and the 261 pairs stay at 0 failing |
| G2. A derived value computed, never copied (principle 9) | Only values a signed rule derives are generated: the 22 neutrals, the set of their steps (the steps the roles use), their HEX fallbacks and every output. The generated file is in line byte for byte |
| G3. Authored, generated and measured kept apart (principle 12) | Decisions and generated values in separate files, and measures only in generated outputs. No hand-written description carries a measure |
| G4. Hierarchy faults caught without moving a value | The constraints and the pairs hold on the signed values and refuse four seeded faults: two that earlier crits found, two that a variant here showed (`source/constraints.txt`) |
| G5. Deferred capabilities named, with no abstraction for them | Non-goals, each with its trigger |

Questions asked in this run, with their answers:

| Question | Answer of the user |
| --- | --- |
| The source of the colours: decisions authored in DTCG, the neutrals generated from their rule, ADR 0008 reopened and ADR 0023's line corrected | "Sì: decisioni + grigi generati" |
| Roles authored, with the solver's constraints as checks | "Decisi a mano + vincoli come controlli", given before version C was corrected (Choice C) |
| Provenance in a generated file, measures out of the descriptions | "File generato + misure fuori dalle descrizioni" |

## Non-goals

Each deferred, not rejected, and with no abstraction built for it:
- **Generation from one seed or several:**
  - the five colours are immutable (their Figma cards) and one brand covers all (ADR 0005);
  - the trigger is a palette that the preset cannot answer, such as a second brand or a product colour accepted by the model of contribution;
  - the place it would plug in is the anchors' file, which a seed generator would write.
- **Roles solved from targets:** the trigger is a surface or context the pins cannot follow, or the user reopening contrast levels. The fair solver of Choice C and its renders are the starting point.
- **Chromatic steps from a rule:** no rule fits them (Choice D). The trigger is a family of steps per hue.
- **Display P3:** later (the user decided).
- **Contrast levels and a high-contrast mode:** the user decided on none.
- **Code:** this is a design. `/progetta` designs its code.

## Foundations: the engine

### The stages

| Stage | Reads | Writes | May not |
| --- | --- | --- | --- |
| Decisions | the user, through review | anchors, chromatic steps, role pins per theme and context, the resolver document, contrast rules, constraints, the neutral rule's parameters (hand-written) | hold a measure, or a value a rule derives |
| Generation | the neutral rule, its two anchors, the steps the roles reference | `generated/neutral.tokens.json`, marked whole as generated | read a role's value, or move an anchor |
| Resolution | the DTCG files, decided and generated, by the resolver document | each permutation of theme and context | generate or correct a value |
| Validation | the resolved permutations, the contrast rules, the constraints | the pair matrix and the provenance, generated | move a value: a fault fails the build (principle 11) |
| Export | the resolved permutations | CSS, the views for other readers, Figma Variables | read anything but resolved values |

### Choice A. The line between authored and generated

- **Drivers:**
  1. reproduce the signed palette exactly;
  2. principles 9 and 12;
  3. principle 10.
- **Evidence** (`source/engine-trials.txt`):
  - the rule regenerates 22 of 22 neutrals, and the steps the roles reference are exactly the 22 that exist;
  - none of the 50 measured roles and none of the 9 chromatic uses sits at its least-contrast step;
  - the chromatic shares of the sRGB maximum chroma range from 28.10% to 64.38%.
- **Options:**

| Option | Exact | Principles 9 and 12 | Essential |
| --- | --- | --- | --- |
| All authored (ADR 0008 as it was) | yes | no: 22 derived values copied by hand, held by a test | yes |
| Generate what a signed rule derives (chosen) | yes, 22 of 22 | yes | one generator |
| Generate everything, roles from targets | no: 14 of 50 pins (Choice C) | yes | a solver |

- **Why it wins:** it generates the 22 of 97 tokens that are derived, and keeps the 75 decisions as decisions.
- **Against Carbon v12,** which computes its roles from a specification: Armorer computes only what its own signed rule derives, and so reproduces its signed values exactly.

### Choice B. The source: DTCG decisions, a rule file, a generated DTCG file (ADR 0024)

| Option | Correct | Essential | Interoperable |
| --- | --- | --- | --- |
| Status quo, all hand-written DTCG | breaks principle 9 | — | yes |
| DTCG decisions + rule file + generated DTCG (chosen) | yes | one rule file, one generated file; the DTCG reader of ADR 0023 stays | the source and the output are DTCG |
| One specification of Armorer's own, DTCG as output only (Carbon v12) | yes | rewrites 75 decisions that DTCG already expresses into a new schema; no DTCG reader | output only |

- **Why it wins:** DTCG already expresses anchors, aliases, themes and contexts, so a schema of our own would only translate them.
- **The rule file:**
  - `armorer/tokens/rules/neutral.json`, with its JSON Schema (principle 3);
  - it names its two anchors by alias, the peak of the chroma tent, the linear drift of hue, and the rounding (C to 4 decimals, H to 2);
  - it lists no steps: the generator takes the steps the role files reference ("only where a role uses one", ADR 0018).
- **The generated file:**
  - `armorer/tokens/generated/neutral.tokens.json`, committed;
  - its root `$description` says it is generated and by what;
  - it is listed among the sets of the resolver document, and a check proves it in line.
- **The runner-up,** a specification of our own, would win if most values became rule-derived, as in Carbon v12.
- **ADR 0023 keeps its shape and its reader.** ADR 0024 wins on one line: `armorer/tokens/` holds decisions, rules and generated files, each in its own folder.

### Choice C. Roles: authored, with the solver's constraints as checks (ADR 0024)

Three versions, on the same pages, each half a 1440 × 900 page at scale 1, reduced to 50% (`compare-inuse-*.png`, `compare-data-*.png`; 1:1 crops of the actions and of the footer in `actions-and-footer-light-1to1.png`):

| Version | Pins kept as signed | Failing pairs of 261 | What is seen |
| --- | --- | --- | --- |
| A. Signed, authored | all | 0 | ink actions; reverse highlight; ringed node; four distinct series |
| B. Each role at its least contrast, one pair held | 0 of the 50 measured roles (`source/variant.txt`) | 22 (light 8, dark 7, Brand 7): six role pairs, among them text inverse on every fill and the node on its ring | primary rest, hover and pressed one grey (`#9C9AA2`); highlight grey on grey; the node unringed in light; the four light series one grey. A strawman, kept to show what a solver without targets does |
| C. A target per role, hierarchy and ground constraints (`source/solver.txt`) | 14 of the 50 pins it solves; of the 36 that move, 12 move by 0.01 of L, 7 by 0.02 or 0.03, 13 by 0.05 and 4 by more | 0 | close to A: the same hierarchy, ring and reverse. The ink a little lighter (Lc 95.1 against 96.8); in light, the pressed destructive a paler red (L 0.57 against 0.42) and the disabled text fainter; in dark, the single series brighter (L 0.88 against 0.70) |

- **Targets set at the exact signed Lc reproduce 50 of 50, and so do nothing but restate the pins.** Rounded down to whole numbers, 9 roles move: the ink goes from `neutral.20` to `neutral.22` in 8 roles (`source/targets.txt`).
- **Why authored pins win:** the signed values are the reference the user set, and no set of round targets reproduced them. The method itself is sound: version C passes every pair and keeps the character of the route.
- **Version C was corrected after the user's answer.** Its first form had three faults of its script, which the user was shown as costs of the method:
  - it took the darkest pressed destructive that holds, near black, where its stated intent was the lightest;
  - it solved the control border on the page only, so the pair on the pressed surface failed;
  - it solved a ring for the node in dark, where the signed one takes the colour of the ground on purpose, and that pair failed.

  The evidence that decides did not change: 37 of 51 pins moved then, 36 of 50 move now.
- **The solver's constraints are kept as checks.** Together with the pairs, they catch the faults three crits found in the pins:
  - dark `series.1` the faintest;
  - the dark placeholder equal to secondary ink;
  - a tint failing the highlight (ADRs 0014, 0018).
- **The runner-up, from the critic: the fair solver,** stronger than its first form showed.
  - Each role gets a target, a change spreads to every role it governs, and a new surface or theme is derived rather than pinned.
  - It would win the day pins cannot follow a new surface; that is the trigger of the non-goal.

### Choice D. Chromatic steps stay authored

- **The evidence:**
  - the 8 steps are authored triples (`system.mjs`, lines 95–111 of the first round);
  - none sits at its least-contrast L;
  - their shares of the gamut's maximum are 52.58, 52.21 and 56.80 at H 27; 64.38 and 32.22 at H 80; 56.48 and 28.10 at H 150; 34.34 at H 273.81.
- **No rule fits them:** rebuilding C from the rounded shares moves 2 of 8 HEX values (the research's F4).
- **The runner-up:** one curated curve of chroma, scaled per hue, as Radix scales its own (the research's F4). It would win for a family of steps per hue. None of the five systems studied generates chroma as a share of the gamut's maximum.

### Choice E. Provenance: generated, minimal, measured apart (ADR 0024)

- **The engine writes `armorer/tokens/generated/provenance.json`** (the name is the code's). For each token it holds:
  - its kind: `anchor`, `decision`, `generated` or `role`;
  - its source file;
  - the rule and the parameters that made it, for a generated token;
  - its measured properties: in gamut, the share of the gamut's maximum chroma, and for a role each pair it serves with its Lc and its verdict.
- **The hand-written descriptions lose what is measured or derived:**
  - "53% of the sRGB maximum chroma";
  - "Aliased only by color.mark.node".

  They keep the intent.
- **Options:**

| Option | No duplication | Self-describing token files | Essential |
| --- | --- | --- | --- |
| A generated provenance file (chosen) | yes: kinds come from files, measures are recomputed | no | one generated file |
| Provenance in each token's `$extensions` (Carbon v12: the rule, its target, its status) | no: 75 of 97 tokens are written by hand, so their kind would be typed too | yes | per token |
| None | — | — | — |

- **Against Carbon,** which writes the rule and its target in the token file and leaves the measured contrast in its generator (`generate-tokens.ts`, `generate-theme.ts`): here the measure is written too, in a file no person edits. It belongs to a pair in a theme, not to a token.
- **The runner-up, `$extensions`,** would win if Figma had to read the provenance from the token file. DTCG reserves `$extensions` for that, under reverse domain names (Format 2025.10, `$extensions`).

### Choice F. Determinism and gamut

- **One function of its inputs:**
  - the generator is a pure function of the rule file and the two anchors;
  - rounding is fixed: C to 4 decimals, H to 2, L on the grid of hundredths;
  - its output is byte-identical on every run (principle 5).
- **Gamut:**
  - a value outside sRGB fails, and is never clipped (ADR 0018);
  - the tolerance is explicit, 1e-9 on linear channels, as the prototype has it (`oklch.mjs`, `inGamut`).
  - Signal Violet's linear blue is 0.999999996351 within it. `go-colorful` v1.4.1 puts it at 1.000000142510 and would refuse it (`.ai-docs/reports/designs/2026-12-21-colour-token-source-and-resolver.md`).

## Colour

- **Values:** unchanged. 30 roles in light, dark and Brand; 261 pairs, 0 failing (round 4, `source/` of its report).
- **The neutral rule, now a file:**
  - H = 273.81 + 41 × (L − 0.1015) / 0.8919;
  - C through (0.1015, 0.0087), (0.40, 0.019) and (0.9934, 0.00448);
  - steps where the roles use them.
- `neutral-ramp.png` checks the generator, not the choice: the 22 signed neutrals, and the same 22 from the rule, equal component by component.

## Tokens

- **Unchanged:** the tiers, primitive and semantic; the grammar (ADRs 0009, 0013); the format (DTCG 2025.10); the themes and contexts.
- **The files:**

| Folder | Holds | Written by |
| --- | --- | --- |
| `armorer/tokens/` | `armorer.resolver.json`, `primitive.tokens.json` (anchors and chromatic steps), `theme/{light,dark}.tokens.json`, `context/brand.tokens.json`, `contrast.json`, `constraints.json` | hand |
| `armorer/tokens/rules/` | `neutral.json` and its schema | hand |
| `armorer/tokens/generated/` | `neutral.tokens.json`, `provenance.json` | the engine |

- **An excerpt of the rule file** (its names are for `/progetta`):

```json
{
  "from": "{primitive.brand.void}",
  "to": "{primitive.brand.paper}",
  "hue": "linear",
  "chroma": { "peak": { "lightness": 0.40, "chroma": 0.019 } },
  "round": { "chroma": 4, "hue": 2 }
}
```

- **The constraints file**, authored, each threshold set just under the signed values and verified on them (`source/constraints.txt`):

| Constraint | Signed | Threshold |
| --- | --- | --- |
| `series.1` to `.4`: strictly fainter by \|Lc\| on the page | ΔLc at least 8.7 | ΔLc ≥ 8 |
| `text.primary` over `text.secondary` | ΔLc 11.4 light, 18.2 dark | ΔLc ≥ 10 |
| `text.secondary` over `text.placeholder` | ΔLc 15.6 light, 16.8 dark | ΔLc ≥ 10 |
| `action.primary` rest, hover and pressed: distinct steps | ΔL at least 0.04 | ΔL ≥ 0.04 |

  Every pair on every ground stays the contrast rules' job.

## Patterns and guidelines

- **A new role, or a new value for one:** a pin to a primitive, in the theme files. It passes the contrast rules and the constraints, or the build fails. It is never corrected.
- **A new neutral step:** referenced by a pin. The generator makes it on the rule.
- **A new chromatic step:** an authored triple, H, L and C, with the intent in its description.
- **Changing the rule:** every neutral moves, so it is a change of values, with its renders, its crit and its changelog line.

## Governance and doors

- **Version:** 0.x (ADRs 0011, 0012). No name, value or pair changes.
- **The descriptions** of the primitives lose their measures when provenance enters: a changelog line.
- **ADR 0024 supersedes ADR 0008, and wins on one line of ADR 0023.** It is a two-way door: files, with no consumer.
- **The model of contribution:** unchanged. A seed or a product palette is a need for `/sistema-progetta`.

## Pre-mortem

1. **A product needs a colour of its own and copies around the system.** Kept: the trigger of the seed non-goal, and the model of contribution.
2. **Someone edits the generated file.** Changed: the check that keeps it in line fails, and its root says it is generated.
3. **A constraint blocks a decision the user wants.** Changed: the constraints are authored data, reviewed like the decisions they guard, each with the signed value it was set against.

## Tests

| Test | Level | Where | Confirms |
| --- | --- | --- | --- |
| The rule file against its schema | unit | the unit tests, CI | principle 3 |
| The 22 generated neutrals against a literal table of the signed values | unit | same | G1 |
| The generated files in line, byte for byte | static | the fast checks, CI | G2 |
| Gamut, at the edge of 1e-9 | unit | the unit tests, CI | Choice F |
| The 60 role pins and 2 Brand overrides against the signed table (design -2) | unit | same | G1 |
| The 261 pairs | unit | same | ADR 0006 |
| Each constraint against the signed values, and four seeded faults that must fail the constraints or the pairs: dark `series.1` faintest, placeholder equal to secondary, the light ring at the node's lightness, the light border control at `neutral.66`, one step past its edge, Lc 44.4 on the pressed surface | unit | same | G4 |
| Provenance generated and in line; no measure in a hand-written description | static and unit | same | G3 |

## Plan

Each increment is green and reverted alone, in reverse order of dependency.

1. **The DTCG mechanism:** the first pull request of `.ai-docs/reports/designs/2026-12-21-colour-token-source-and-resolver-2.md`. It also reads the generated sets, and answers what the second review of that design had found when the user stopped it. That review has no report, so its points are here, each from one critic and not yet judged:
   - **The defaults are not signed:** `evidence` and `light` as defaults of the two modifiers come only from the resolver document under test. `evidence` needs the user's yes.
   - **No check asks for the changelog line:** the design says `/revisiona` reads the changelog, and nothing in that skill does.
   - **Go settings of the machine still leak in:** a `go.work` in a folder above, and `GOEXPERIMENT` (reproduced by the critic). Either `mise.toml` sets them, or the goal claims less.
   - **The role table names no combinations:** Brand must be asserted in both themes, or a lost reference to the dark theme passes.
   - **The check of the maps** could ship alone, before the module.
   - **ADR 0023** holds counts that the code will measure.
2. **Colour maths, gamut and the neutral generator:** `tokens/rules/neutral.json` and its schema, `tokens/generated/neutral.tokens.json`, its generate and check tasks, and the tests of rows 1 to 4.
3. **The token source:** the decisions, the generated set in the resolver document, the data tests, and the changelog (design -2's second pull request).
4. **Contrast and constraints:** the APCA port tested against `apca-w3` 0.1.9, the matrix, `constraints.json` with its schema, and the seeded faults.
5. **Provenance:** the generated file, and the descriptions freed of measures.
6. **Then, as planned before:** CSS, fonts, renders and audits, Figma.

## To decide and sign-offs

| Question | Recommendation | Answer of the user |
| --- | --- | --- |
| The source (ADR 0008 reopened, ADR 0023's line) | decisions in DTCG, neutrals generated from their rule | yes: ADR 0024 |
| Roles: authored, or solved from targets | authored, with constraints as checks | yes: ADR 0024 |
| Provenance | a generated file, measures out of the descriptions | yes: ADR 0024 |

No sign-off is asked: the foundations' values are unchanged, and stay signed (ADR 0018).

## Independent critique

- Level: normal, because no published name, value or pair changes (`.ai-docs/critique.md`).
- Critic: `.claude/agents/critic-visivo.md`.
- Count: 8 findings: 8 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 90,395 tokens, 3 minutes.
- Brief and reply, word for word: `.ai-docs/reports/systems/2026-12-21-colour-engine/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: version C, a target solver with hierarchy and ground constraints, rendered in light and dark; Brand is not rendered. No critic read version C | `source/solver.txt`; `compare-*` | `held:` `.ai-docs/README.md`, "An argued choice": the strongest case for the runner-up |
| 2 | Accepted: 22 of 261 failing pairs, on six role pairs | `armorer-system5v/out/matrix.json`, counted | `work:` |
| 3 | Accepted: the unringed node named | the matrix: `mark.node` on `mark.ring` at Lc 0 in light | `work:` |
| 4 | Accepted: variants B and C are measured by the matrix only, with no audit as rendered | the render audit was not rerun on them | `work:` |
| 5 | Accepted: "four series one grey" holds in light | `compare-data-dark.png` | `work:` |
| 6 | Accepted: the ramp sheet presented as a check of the generator | as above | `work:` |
| 7 | Accepted: 1:1 crops of the actions and the footer | `actions-and-footer-light-1to1.png` | `work:` |
| 8 | Accepted: the least-contrast test kept as evidence of headroom only; the comparison rests on version C | `source/solver.txt`, `targets.txt` | `held:` the same |

### Rebuttal

- None: every finding was accepted.

## Sources

- The signed foundations, ADRs 0005, 0006, 0008, 0011, 0012, 0014, 0018, 0020 and 0023, and the research report, at `0ad7991`.
- Figma *Personal Brand → Main*, Color Specification `579:1150`, through the Figma MCP, 2026-12-21.
- DTCG Format 2025.10, `$extensions`: the text saved on 2026-12-20.
- APCA `apca-w3` 0.1.9, with `fontLookupAPCA`.
- Trials, in scratch copies of round 4's source: `source/{engine-trials,variant,solver,targets,constraints,ramp}.mjs`, with their outputs. Node 22.22.1.
- Renders: Chromium 159.0.8154.58 headless, 1440 × 900, scale 1; sheets and crops by ImageMagick 7.1.2-18.

Not verified:
- variants B and C as rendered by the audit;
- version C by a critic: it was made after the critic's reply, and corrected after the user's answer;
- Brand for variants B and C;
- the engine's code, which does not exist.
