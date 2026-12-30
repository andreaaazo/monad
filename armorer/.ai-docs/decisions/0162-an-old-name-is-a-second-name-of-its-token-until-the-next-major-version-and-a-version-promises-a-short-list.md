<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0162. An old name is a second name of its token until the next major version, and a version promises a short list

- Status: Accepted, but for the list of what a version promises: proposed, it waits for the user
- Date: 2026-12-30
- Area: `design`
- Decided by: the manager session, on the user's delegation of 2026-12-30

## Context

- ADR 0011, the user's: from 1.0.0 a changed name stays as an alias marked `$deprecated` for one major version. The generator refuses `$deprecated`, and stops on an alias of a style. So the promise cannot be kept (`.ai-docs/reports/reviews/2026-12-30-published-names.md`, finding 1).
- ADR 0011 excepts nothing, so 168 `primitive.*` and files of ours would be promised too (finding 2).
- **On one line this ADR wins on ADR 0011, once the user says yes:** "a rename, a removal or a change of meaning is a major version" is of the names in the list alone. All the rest of ADR 0011 stays, also that the rename itself is a major version. SemVer (item 7), GOV.UK Frontend and Carbon mark the old name in a minor one: the better practice, and the user's decision.
- The design, its trials and its draft: `.ai-docs/reports/designs/2026-12-30-what-a-version-promises.md`.

## Drivers

1. What a product draws does not change when it updates (principle 17).
2. A fault is loud and early (principle 11).
3. The least to keep: no machine for a case that does not exist (principle 10).
4. What exists already, before what we invent (principle 8).

## Options

Tried on a page with each property and each class, in the pinned browser: 8640 elements, 8 names changed.

| Option | Drawn the same | A fault is loud | To keep |
| --- | --- | --- | --- |
| Status quo: refused | no way back | yes | nothing |
| The alias as one more token | **no:** a style loses rules, the margin its growth | no | nothing |
| One block, `--old: var(--new)`, on the root and on each context | **no:** 144 differ where a product sets old names | no | least |
| **A second name of the token in its place** (chosen) | yes: 0 differ, read or set | yes | one file, and one check |

## Decision

- Chosen:
  - **In the token file:** `{"$value": "{new}", "$deprecated": "Use {new}."}`. The words name the target in braces, or the reader refuses them. Nothing may name an old name. An old name stands in each view where the new one does.
  - **In the style sheet:** `--old: var(--new);` beside each declaration of the new property, and `:is(.new, .old)` in each selector. No comment says it: principle 7 has no exception for one.
  - **In the views:** the old name holds what the new one holds, and an optional member at the root, `deprecated`, gives the words of each. It enters the closed schema before 1.0.0. The list of the roles leaves old names out.
  - **`color.surface.page`, `color.text.primary` and `color.text.display` cannot have an old name:** the sheet draws with them, and CSS cannot follow two names. The generator refuses it, so they are final from 1.0.0.
  - **In the changelog:** a marked token has its line under "Deprecated". The check of when it must go comes with the first release after 1.0.0, since nothing can go before 3.0.0.
- **Proposed, and for the user to confirm: what a version promises,** a short list in `README.md`: the names of the tokens except `primitive.*`; the properties, the classes, `data-theme`, `data-context` and the layers `armorer` and `armorer.paper`; the shape of the views and of a result; the families of `fonts/fonts.css`; the choices and their values; the addresses of the files that a product links. All else is named as outside. The whole text is in the design, choice 6.
- **The one-way doors close only with 1.0.0, which the user signs.** Until then each of these can change.
- Why it wins: it alone draws the same in both cases, and it is loud. It costs the most to keep, about 230 lines of code and schema.
- Details: until it is built, the design.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | the generator, run on an old name | never |
| The alias as one more token | driver 1 | `.type-code`, `.type-strong`, `.type-claim-*`, `page.margin` and `window.*`, each tried | no token had `$extensions` |
| One block | driver 1 | 144 of 8640 differ | no product set a property |
| `$deprecated: true`, or free words | driver 2 | nothing holds the words to the target | the format had a member for the new name |
| A file of old and new names | driver 3 | a second source; Primer and Atlassian keep one | a tool read that file alone |
| The mark in each entry of the views | driver 3 | 30 times for each name | an entry were read with no root |
| A sentence in the docs for the three roles | driver 2 | 3624 of 8640 differ, with no error | the sheet drew with none of them |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A real name cannot change on the day it must | each one is tried now, on a copy of the tokens | `TestEachNameOfTodayCanBecomeOld` |
| An old name stays for ever, or goes too early | the check that comes with the first release after 1.0.0 | a hope until then; an open point of `.ai-docs/topics/design.md` |
| A product sets the new name on a part and reads the old one there | the changelog says to change a name everywhere at once | a hope |
| An attribute, a font or an address changes its name, and its written way is wrong | the design says which ways were tried and which not | a hope |

## Confirmation

- `TestLoadRefusesTokenFileByItsFault`, `TestResolveRefusesAnAliasOfAnOldName`, `TestWriteReadsTheNewNameInAnOldOne`, `TestWriteGivesAnOldStyleTheRulesOfTheNewOne`, `TestWriteRefusesAnOldNameThatThePageCannotFollow`, `TestWriteGivesAnOldNameWhatTheNewOneGives`, `TestViewsSchemaTakesOldNames`, `TestEachNameOfTodayCanBecomeOld`, `TestChangelogNamesTheRoles`: they come with the first increment of the design.
- The list: none, it is words. A review holds it.

## Critique

- PENDING: the two critics of `/revisiona` read the design, at the full level.

## Consequences

- A name is changed everywhere at once in a product, and a change of meaning is a new name.
- A layer cannot have two names: `armorer` and `armorer.paper` change only with a break.
- A name that goes with nothing in its place is refused by the reader. The day one does, the reader learns to keep it; the schema of the views takes it already.
- Of a renamed medium the generator also learns the old name, or the style sheet stops (`.ai-docs/code/tokens.md`).

## Revisit when

- The first name changes after 1.0.0.
- The Design Tokens format gives the new name a member of its own, or CSS an alias of a property.
