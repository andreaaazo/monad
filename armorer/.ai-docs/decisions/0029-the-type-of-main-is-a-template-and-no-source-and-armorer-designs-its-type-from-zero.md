<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0029. The type of Main is a template and no source: Armorer designs its type from zero, with four open families

- Status: Accepted
- Date: 2026-12-23
- Area: `design`
- Decided by: user

## Context

- Two lines send every session to the type of the Figma file: "the type and the UI kit specimens", among what defines the brand in ADR 0004, and "the file still wins on their roles, sizes and spacing", in ADR 0028. This ADR wins on both; the rest of the two stands.
- On 2026-12-23, asked what remains of Main's text styles, the user answered: "nothing of Figma's typography must be looked at … It was a template … do not look at it at all and do not open the page any more … We redo typography from zero, as a design agency".
- The brief is `.ai-docs/reports/briefs/2026-12-23-type-language.md`, signed the same day.

The user's choices are constraints, not drivers: nothing typographic of Main is read, and the four families stay.

## Drivers

1. One source for each fact (principle 9): a template that nobody stands behind is no source.
2. Specific, never default (principle 20): a form has its reason in the brief.

## Options

| Option | One source | A reason for each form |
| --- | --- | --- |
| Status quo: the file wins on roles, sizes and spacing | no: its owner rejects them | no: a template |
| Keep Main's scale, change its faces | no | no |
| Design the type from zero, from a signed brief (chosen) | yes: the brief, then the tokens | yes |

## Decision

- Chosen (the user decided):
  - the page Typography `516:255`, the type specimens of the UI Kit and the image `606:59` are no source and are not opened; no value of them enters Armorer;
  - the four families are fixed: Barlow, Inter, Literata, JetBrains Mono; ADR 0028 had left the first and the third to this brief. The better practice, named: prove Barlow in the routes first, since it stands as near to Inter as DIN Next W1G did (overlap 0.807 against 0.805) and has had no commit since 2020. User's decision;
  - the rest of Main still defines the brand: strategy, art direction, colours.
- Details: `CLAUDE.md` and `AGENTS.md`, "What Armorer is"; `.ai-docs/topics/design.md`, "Existing material".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | both drivers | the user's words, above | the owner designed Main's type again |
| Main's scale with new faces | both drivers | the same words | the same |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A session opens the page by habit | `CLAUDE.md` forbids it by name, and "Existing material" repeats it on its row | none: a hope |
| Main and the system show two different types | the tokens are the source of type; the sync to Figma, later, carries them there | the check of drift, once the sync exists |

## Confirmation

- None: a rule for sessions, read in `CLAUDE.md`.

## Critique

- `.ai-docs/reports/briefs/2026-12-23-type-language.md`, "Independent critique", finding 10, accepted: the draft carried the rejection to `README.md` only, and left `CLAUDE.md`, ADR 0028 and `design.md` sending sessions back to the page.

## Consequences

- Every size, weight, line height and space of text comes from the route and the foundations that follow the brief.
- With faces this near, title and text differ by size, weight and space.

## Revisit when

- The owner designs the type of Main again, from the tokens or apart.
