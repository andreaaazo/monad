<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0113. A measure of a page names its media, a printed page is a sheet, and the node is measured with its ring

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: Claude, approved by user

## Context

- Its number was 0043 until 2026-12-24, when it met the default branch.
- A slide and a cover inherited the height, the row, the gap and the step of a page, and the node of a page was a number outside the tokens: `.ai-docs/reports/crits/2026-12-24-design-systems-data-foundations.md`, findings 18 and 19.
- Other works fixed the words since: a page that is printed is the `sheet` of the modifier `medium`, and a `print` of its own was refused (on `main`); the space says the media of its `page.*` in `$extensions`; the composition measures `mark.node` with its ring. The analysis: `.ai-docs/reports/systems/2026-12-24-data-foundations-2.md`, "Tokens".
- This ADR wins on the line of ADR 0105 about what slide and cover hold.

## Drivers

1. No silent value on the wrong medium, from principle 11.
2. One name, one meaning, in all the foundations, from principle 9.
3. The least work for the reader of the tokens, from principle 10.

## Options

| Option | Wrong use is seen | One meaning | Work for the reader |
| --- | --- | --- | --- |
| Status quo: all in the base | no: 0.125rem on a slide | no | none |
| `data.group`, `.plot`, `.row` and `.step` list `wide`, `narrow` and `sheet` in `$extensions` (chosen) | yes: no value on a slide or a cover | yes, as the space | what the type already brings |
| Files that only page media read | yes | a second way to say one thing | none |

## Decision

- Chosen: the list of media, checked against the names of the resolver, so a medium spelt wrong is refused too. `mark.node` is 1.125rem in a window and 12 px on a sheet, `mark.ring` 2 px, the ring inside the node.
- Why it wins: on driver 2. Files by medium did the same work in this round until the two ways met.
- Details: `.ai-docs/topics/design/data.md`, "System"; for the line "Confirmation", ADR 0132.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | `getComputedStyle` on the slide of the first round | a slide used the height of a page |
| Files by medium | driver 2 | the space refused it for its `page.names`, which Product changes | no context changed a measure |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A file of a medium forgets the list | the reader refuses two lists for one name | the test with the list taken away |
| The sheet has the node in two sources until the works meet | a test compares the two | it passes: 12 and 2 px |

## Confirmation

- None in the project yet: the test that asks a slide for `data.plot.height` and gets an error by name, with the increment "The measures".

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-data-foundations-2.md`, 22, from critic B: the list of values outside the tokens is not complete, with the size of the text and its line typed in the drawing. Verified, accepted. A page measure asked on a slide is refused, as this ADR says.

## Consequences

- The reader keeps `$extensions` before these tokens enter, as for the type and the space.

## Revisit when

- The reader takes a list of media on the modifier itself.
