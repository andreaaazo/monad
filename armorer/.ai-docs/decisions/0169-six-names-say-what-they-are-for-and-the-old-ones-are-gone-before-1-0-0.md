<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0169. Six names say what they are for, and the old ones are gone before 1.0.0

- Status: Accepted
- Date: 2026-12-31
- Area: `design`
- Decided by: user, 2026-12-31

## Context

- From 1.0.0 a published name is a one-way door (ADR 0011). `.ai-docs/reports/reviews/2026-12-30-published-names.md` read every name as who has the package alone does. Its findings 4, 5, 6, 8, 9 and 10 are on names that the user had signed, so they waited for them: three lead to a wrong drawing with no error, three say too little.
- **This ADR wins on the names alone of others,** whose values, uses and rules hold: `type.name` in ADRs 0093, 0096 and 0097, and `.type-name` in ADR 0133; `data.row` in ADRs 0105 and 0132; `color.action.destructive.pressed` in ADRs 0013, 0126 and 0142; `edge.gap` in ADRs 0092 and 0142; `layout.thing` in ADR 0065; `motion.line.width` in ADR 0059. Those ADRs, the signed reports and their sources keep the old names, as history wrote them.
- **On one line of ADR 0013 it takes away the example and not the rule:** "a role that exists in one state only is written with that state". The destructive fill exists at rest too, inside a confirmation, so the rule no longer speaks of it. No role of today is of that kind.

## Drivers

1. Who has the package alone takes the right name by reading it (principle 3).
2. A name changes for free only until 1.0.0 (principle 17), and nobody uses the package yet.
3. One word for one thing, and one thing for a word (principle 13).

## Options

| Option | Read right | Cost |
| --- | --- | --- |
| Status quo: the six as signed | no: `tr { height: var(--data-row-height) }` looks almost right, and misses the target of a touch by 2 px; `--color-action-destructive` does not exist, and a button that follows the pattern of `primary` has no fill; a small name in `.type-name` is 138 px | none |
| **The six changed, with no alias** (chosen) | yes | six names, each a line of the changelog |
| The six changed, each old one kept as a second name | yes | six names more to keep until 2.0.0, for nobody |

## Decision

- Chosen (the user decided, 2026-12-31):

  | Before | Now | It says |
  | --- | --- | --- |
  | `data.row.height` | `data.plot-small.height` | the drawing in a row of a table, 42 px, and not the row, 36 or 44. It is to `data.plot` as `data.run-small` is to `data.run`: both say a size, which driver 2 of ADR 0105 refuses to any other name |
  | `color.action.destructive.pressed` | `color.action.destructive` | the one destructive fill, at rest too inside a confirmation. Its description starts with where it may stand, since the new name invites that fill everywhere |
  | `layout.thing` | `layout.claim` | the column of the claim; a "thing" is what a result compares |
  | `motion.line.width` | `motion.line.thickness` | the word of every other line; a width is that of a column |
  | `edge.gap` | `edge.focus-gap` | the ground before the ring of the focus, and nothing else |
  | `type.name`, `.type-name` | `type.nameplate`, `.type-nameplate` | the name that opens a page; every other name is a small text |

- No old name stays: nothing is released (ADR 0162 speaks of names that a version has published).
- The group `edge` says how a line at an edge is drawn, since one of its tokens is a style and one a distance.
- **Three names that the review questioned stay** (the user decided, 2026-12-31): the three classes of the claim, `color.data.series`, `window.seam`.
- Why it wins: on the three drivers. It costs a revert until 1.0.0, and a major version after.
- Details: `.ai-docs/topics/design.md`, "System", and the part of each family in `.ai-docs/topics/design/`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | findings 4, 5, 6, 8, 9 and 10 of the review | the names were released |
| A second name for each | driver 2 | no version is published, and no product exists | one were |
| `type.opening`, of ADR 0133 | driver 3 | "an opening" is a signed piece, whose title takes another style | that piece had another name |
| `type.masthead` | driver 3 | Armorer has a top bar, which that word names elsewhere | it had none |
| `focus.gap` | driver 2 | tried by the review: a new family stops the writers of the views and of the roles until each names it | the focus had a family |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Who reads `color.action.destructive` puts the fill on every destructive button | the description opens with "Only inside a confirmation, or while pressed" | the words are a hope; `TestThePageOfSpaceTakesEachNameByItsUse` holds the page to their start |
| An old name stays somewhere | the changelog wants it under "Removed"; a description or a page that names it fails; the grammar refuses `edge.gap` and `motion.line.width` | `TestChangelogNamesTheRoles`, `TestDescriptionsNameRolesThatExist`, `TestRoleNamesFollowTheGrammar` |

## Confirmation

- `TestTokensAreTheSignedOnes` and `TestRoleNamesFollowTheGrammar` hold the names; `TestSheetHoldsTheRolesAndTheLengthsAlone` and `TestEachStyleOfAPageHasAClass` the properties and the classes.

## Critique

- `.ai-docs/reports/reviews/2026-12-31-names-and-promise.md`: ready with fixes. Its strongest finding here: ADR 0132 has a rule for `data.row.height`, and this ADR did not name it (finding 11).

## Consequences

- A page or a program that already copied an old name loses that value with no error: the changelog gives each new one.

## Revisit when

- A role exists in one state only: it takes that state in its name again, by ADR 0013.
