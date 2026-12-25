<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0130. The colours come in whole families from one rule, and a product reads only roles

- Status: Accepted
- Supersedes: 0129
- Date: 2026-12-25
- Area: `design`
- Decided by: user, that the palette is richer than the eight steps, and that others choose how («Non portarmi le tavole scegli tu»); the manager session on the user's delegation, the ten families and their names

## Context

- ADR 0129 kept the eight chromatic steps and let a step in only with its role. The user saw its images and decided against it: «serve la palette piu ricca no? piu che come oggi. Non mi pare un design system completo con 8 colori no?»
- **This ADR wins on three passages of ADR 0024**, all on the chromatic steps, and on nothing else in it: roles, constraints and pairs stay authored by hand.
  - "Authored, by hand, in DTCG: the anchors, **the chromatic steps**, …": the rule makes them.
  - "Generated: the neutral primitives, from that rule, **for the steps the roles reference**": the coloured ones are generated too, with a role or without.
  - "Deferred, not rejected: …, **chromatic steps from a rule**": no longer deferred.
- The analysis: `.ai-docs/reports/systems/2026-12-25-full-palette-2.md`, which holds the plan, and its first round, `2026-12-25-full-palette.md`. Beside other systems: `.ai-docs/reports/research/2026-12-25-landscape-design-systems-colour.md`.
- Constraints, all of the user: the palette is rich (above); one meaning for the violet and no colour for a product (ADR 0005); quiet data (ADR 0018); no tint behind a group (ADR 0080).

## Drivers

1. One source for each value (principle 9).
2. A new role finds its step ready, in a scale that was already seen.
3. Nothing speculative (principle 10). It weighs less here, since the user chose the richness.

The first driver of ADR 0129, no colour without a meaning, is no longer one for a step. It holds for a role: what a page shows still means one thing.

## Options

| Option | One source | A step is ready | Speculative |
| --- | --- | --- | --- |
| Status quo: eight steps by hand | eight values by hand | no | no; refused by the user |
| Ten whole families, 133 steps (chosen) | ten rows and thirteen lightnesses | yes | 125 steps with no role, 117 with the equal series of ADR 0131 |
| The same rule, only the steps that a role takes, 8 now and 16 later | the same rows, and a list of names | no: each role opens the primitives | no |

## Decision

- Chosen: ten families of thirteen steps, from `tokens/rules/chromatic.json`: red 27, copper 58.81, amber 80, olive 110, green 150, teal 195, azure 245, slate 273.81, violet 298.81, rose 340. The hue is constant; the chroma goes straight from Void Black to a peak and down to Paper White. The signed steps come out the same, three of them off the grid.
- A product reads roles, never steps: no generated file that a product reads holds a step.
- Copper and violet are for artwork: no role takes a step of theirs, and a test refuses it by name. Signal Violet stays the only strong signal: no other colour has over 75% of its chroma, and no coloured role is within 15 degrees of the hue of either.
- **How an artwork gets a value** is written by the first artwork that is signed. Today it has no way, since no product file holds a step.
- The word of a family is for people, the number for the tokens. Slate is the hue of Flux Blue; 245 is azure, so that no family but that one is taken for the blue of the brand.
- **Two neighbours in the list never tell two things by colour alone.** Copper and amber are under 0.04 in OKLab at every step, azure and slate at 11 of 13. A ground or a pale mark never says which family it is.
- A test lists the steps that a role takes, each with its roles: a role that takes another enters the list in the same change. No colour is written by hand but the five of the brand, and a test refuses one.
- **A family says its hue, and what is true of it whoever takes a step, never its roles**: the user decided it for every primitive on 2026-12-23 (`.ai-docs/code/tokens.md`, "The descriptions"). The system had written the roles, and neither its crit nor its author saw it; its design did.
- A new family is a new row of the rule, on the yes of the user.
- Kept from ADR 0129: Delete has one fill in its confirmation, and the lines of ADR 0092 tell its states.
- Why it wins: on driver 2, and on the wish of the user. It loses on driver 3, accepted: the unused steps cost ten rows, and the style sheet does not change by one byte.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | the constraint | the words of the user | the user changed their mind |
| Only the steps that a role takes | driver 2, and the constraint in part: it holds the eight steps of today | `options.png` of the report | the user wanted richness only in the roles |

What ADR 0129 refused, and why it no longer decides:

| Its reason | Still true? | What holds now |
| --- | --- | --- |
| Signal Violet has one meaning in a view, so no family | yes | the family has no role, and a test keeps it so; the signal stays outside it |
| The card of Resonance Ember refuses functional meanings | yes | the same: no role takes copper |
| Near the lightness of the warning, the ember could be taken for it | yes: copper 84 is 0.018 from amber 84, the warning in dark, and copper 45 is 0.024 from it in light | a page never shows copper. An artwork may: beside a warning the icon and the word tell the state (ADR 0041), and a person looks |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A page grows more coloured because the palette is | products see roles alone, and each role has its pairs signed | `TestSheet…` and the views name no primitive; the signed pages are the same, pixel by pixel (`source/results/real.txt` of the first round) |
| Steps wait for ever | the test lists the steps that are taken, so a family with none is seen there | none: a hope, see "Revisit when" |
| A reader of the tokens believes that a family has a use | the description of a family says only its hue, and the file says that no product reads a step | none for the words, which a person reads; who takes a step, `TestRolesTakeTheListedStepsOfTheFamilies` |
| Who asked for a rich palette sees no colour on a page | the plan, the changelog and the plates say that no page changes until a role takes a step | none: a person reads it |

## Confirmation

- Once its increments ship: `TestTokensAreTheSignedOnes`, `TestGeneratedFilesAreInLine`, `TestRolesTakeTheListedStepsOfTheFamilies`, `TestOnlyTheColorsOfTheBrandAreWrittenByHand`, `TestSignalVioletIsTheOnlyStrongColor`, `TestNoRoleTakesAHueOfTheArtwork`, `TestThreeFamiliesHaveTheHueOfABrandColor`, `TestLimitsOfTheColorsStandAtTheirEdge`, each seen to fail on a planted fault (`.ai-docs/reports/designs/2026-12-25-full-palette.md`, "Tests").

## Critique

- Level: full. The crit: `.ai-docs/reports/crits/2026-12-25-design-systems-full-palette.md`, ready with fixes, all made in the second round. Two critics had read the first draft before: their findings on this decision are in the first round, A2, A5, A6, A10, A11 and 4.
- Strongest finding of the crit: "ADR 0130 reverses earlier reasons in silence". Accepted: the three passages of ADR 0024 and the table under "Rejected" answer it.
- Strongest objection before it: "it serves every role the report ships, today and new, with the same rule", said of the second option: the steps with no role win only because the user asked for richness. Accepted as it is: the plate and the costs to sign now say it.

## Consequences

- The design `.ai-docs/reports/designs/2026-12-25-chromatic-step-role.md` is not implemented; its corrected words of Delete are in the new plan.
- One generated file more, of 1,492 lines.
- **The palette does not prove a heat map yet**: the steps are there, but on the sea ice the faintest band is lost on the page, and wide bands hide the change from year to year. The first page that asks for one is tried on its own data. Code, and added and removed lines, wait the same way.
- Its two increments ship first, and are reverted from the last back.

## Revisit when

- A year passes and a family has neither a role nor a signed artwork: its row leaves the rule.
- The first artwork that takes copper or violet is signed: its design writes how it gets the value.
