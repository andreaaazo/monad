<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0095. A title or a label may be set tighter than 1.5, while no letters touch

- Status: Accepted
- Date: 2026-12-23
- Area: `design`
- Decided by: user

## Context

- Its number was 0035 until 2026-12-24, when it met the default branch.
- ADR 0031 asks "line height 1.5 or more from three lines on", with no exception. The brief it was written from says that titles and labels may be tighter, while no letters touch (`.ai-docs/reports/briefs/2026-12-23-type-language.md`, "Accessibility target"). The audit of the route fails its own title for it: three lines at 1.2, on 320 px. This ADR wins on that line of ADR 0031 only.

## Drivers

1. The words of the source: WCAG 2.2, 1.4.8, asks the spacing "within paragraphs".
2. A title reads as one block, apart from its text (ADR 0030, size and space over weight).

## Options

| Option | The source | One block |
| --- | --- | --- |
| Status quo: 1.5 for every text of three lines | more than it asks | weaker: 45 px between the lines of a title of 30 |
| Titles and labels may be tighter, while no letters touch (chosen) | as it asks | yes |

No third option was found: another number for titles would have no source.

## Decision

- Chosen (the user decided): 1.5 or more from three lines on in running text; a title or a label may be tighter, while no letters touch.
- Why it wins: it is what the source asks and what the user had signed. It loses nothing on running text.
- Details: `.ai-docs/topics/design.md`, "Accessibility target".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 2 | `source/C/audit.txt` of the route, 320 px | WCAG 3 set a value for titles |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A long title is hard to follow | the foundations set the line height of each role on a render, at 320 px too | criterion 7 of `.ai-docs/reports/briefs/2026-12-23-type-foundations.md` |

## Confirmation

- None automated yet: the tokens of the type do not exist. Until then, the audit of each render checks 1.5 on running text, and that no letters touch in a title.

## Critique

- `.ai-docs/reports/briefs/2026-12-23-type-foundations.md`, "Independent critique": the critic called the question fair, since ADR 0031 dropped the exception that the signed brief has. No objection was raised.

## Consequences

- The audit used for the route no longer fails a title of three lines for its line height alone.

## Revisit when

- WCAG 3 sets a line height for titles.
