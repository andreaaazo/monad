<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0094. Only its proof can make a text larger, and the words are fixed before the size

- Status: Accepted
- Date: 2026-12-23
- Area: `design`
- Decided by: user

## Context

- Its number was 0034 until 2026-12-24, when it met the default branch.
- The route of the type (ADR 0032) says how large a claim is. It does not say what may be a claim, what holds on a phone, nor who guards the rule. Outside the benchmarks, 0 of the 64 sections that Monad has written in its repository hold a measured result. The analysis: `.ai-docs/reports/briefs/2026-12-23-type-foundations.md`.

## Drivers

1. The rule of the route holds on every text of Monad, and not on one story only (ADR 0032).
2. Truth before size: "Filled with unsupported claims or generic superlatives" is what the brand should not be (Main, `596:198`).
3. The least to choose for whoever makes a page: the owner, with Claude (the user said).

Constraints of the user: ADRs 0030 to 0032 and 0093, which this one completes and does not change.

## Options

| Option | Holds on every text | Truth before size | Least to choose |
| --- | --- | --- | --- |
| Status quo: the formula alone | no: silent on a page with no result, and on a phone | no: added lines grew a title once, in the first version of the route | no |
| Only a result is a claim, and its copy is fixed first (chosen) | yes: a page with no result is calm, and that is most of them | yes | yes: what a text is, never how large |
| A short sentence with its reasons may be a claim too | yes | weaker: a slogan passes with a caption | no: which sentence deserves it |
| Each role in small, medium and large, as most systems do | yes | no: the maker makes it larger at will | no |

## Decision

- Chosen (the user decided). Proposition of the foundations: say what a text is, never how large; only its proof can make it larger. Principles:
  - quiet until proven: a calm page over a page with something large. Only a value measured or verified, with its unit, sample and method, may be a claim;
  - the rule over the picture: a claim is never taller than its proof, everywhere; it is exactly as tall only side by side, at the default size of text. On a phone the two are seen together in one view;
  - one size for a role over a size for each taste: a role takes one step of the scale in each medium and context, set by the system, with no size variant;
  - words fixed before the size over words bent to it: the copy is written from its source first, and the setting changes no word of it;
  - a check that refuses over a guide that explains.
- Why it wins: it is the only option that gives a rule to the page with no result without giving size to words. It loses on impact: most pages have nothing large. Accepted by the user.
- Details: `.ai-docs/topics/design/type.md`, "Principles".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 3 | `.ai-docs/reports/directions/2026-12-23-type-language.md`, finding 5 | never |
| A short sentence may be a claim | driver 2 | the versions with words only fell in the exploration of the route: the rule was no longer seen | most pages had to persuade, and not to prove |
| Size variants | drivers 2 and 3 | five of the six systems compared in the brief let the same text grow at will | many people made pages with needs the system cannot foresee |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A page with nothing large looks unfinished | the foundations design it first, on `CONTRIBUTING.md` | criterion 3 of the brief: a critic with an empty context lists nothing large as missing |
| On a phone the route is not recognised, the equal height being lost | the user accepted it; the claim and its proof stay in one view | criterion 5 of the brief, on renders at 390 and 320 px |
| The copy is bent before it is fixed | each fact is kept with the line of its source, and each line of a proof says what was measured, the sample, the conditions, the limits or the method | criteria 4 and 6 of the brief, on each render |

## Confirmation

- None automated yet: the tokens of the type do not exist. Once they do, a check refuses a claim with no proof and a size outside the roles.

## Critique

- `.ai-docs/reports/briefs/2026-12-23-type-foundations.md`, "Independent critique". The strongest objection, finding 1, accepted: the draft asked for the words of the source as they stand, which leaves no claim possible, since no benchmark has the lines of a proof written.

## Consequences

- The first risk of ADR 0032, the phone, has its answer; the form is left to the foundations.
- A text that needs another size asks the system for a role.
- On enlarged text the foundations show the claim that grows and the one that stays, and the user chooses.

## Revisit when

- The first ten pages made with the foundations show sizes written by hand, or words changed to fit.
