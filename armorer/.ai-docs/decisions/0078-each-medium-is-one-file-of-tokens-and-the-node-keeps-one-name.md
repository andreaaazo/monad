<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0078. Each medium is one file of tokens, and the node keeps one name on canvases and pages

- Status: Accepted
- Date: 2026-12-24
- Area: `armorer/tokens`
- Decided by: user

## Context

- ADR 0065 gives the seven measures of a canvas to the media slide, cover and sheet, "and in no other". The data language, on its own branch, gives `mark.node` and `mark.ring` a value in a window too, and repeats those of the sheet in a second file.
- The type, the space, the data and the composition all write values for the same media. This ADR wins on that line of ADR 0065, for `mark.node` and `mark.ring` alone.
- The analysis: `.ai-docs/reports/designs/2026-12-24-canvas-tokens.md`, Choices 2 and 3.

## Drivers

1. No silent value, from principle 11: when two files of one medium declare one token, the format takes the last and says nothing.
2. One source and one name for one thing, from principle 9.
3. The least to build, from principle 10.

## Options

| Option | No silent value | One name | Least to build |
| --- | --- | --- | --- |
| Status quo: each work has its own files for a medium | no: `mark.node` of the sheet is in two, reproduced | yes | nothing |
| One file for each medium; the canvases own the node on a canvas, the data in a window (chosen) | yes: a name twice in one file is refused, reproduced | yes | one test |
| The node on canvases alone, another name on pages | yes | no: two names for one sign | the signed data changes |

## Decision

- Chosen: each choice of `medium` names one file at most, `armorer/tokens/medium/<medium>.tokens.json`, with the groups of every work in it.
- `mark.node` and `mark.ring` keep one name. On a slide, a cover and a sheet their values are those of ADR 0065; the data language adds the one of a window. `layout.*` and `mark.tie` exist on canvases alone.
- A measure says its media by the files that hold it. The list `media` in `$extensions`, of the space and of the data, is for a value that a base has and some media must not take.
- Why it wins: on drivers 1 and 2. It costs conflicts of text when two works add to one file; accepted, since those are seen.
- Details: `.ai-docs/topics/design/composition.md`, "Canvases"; as built, `.ai-docs/code/tokens.md`, "The measures".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | the last of two files wins, in the text of the format and in the reader | the reader refused a name twice in one context; Brand does it on purpose |
| Two names | driver 2 | the node is the same sign, measured with its ring in both works | the two meant different things |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A slide loses its node and takes the one of a window | the signed table reads every view | tried: 1.125rem where 24 px are signed, two tests fail |
| A canvas loses a measure and takes the same value from a file that every medium reads | a test asks the file of each canvas for all seven | tried with the ring of the sheet: `TestEachCanvasWritesItsOwnMeasures` fails |
| A work adds a second file for a medium | a test counts the files of each | tried: `TestEachMediumIsOneFile` fails |

## Confirmation

- None in the project yet. `TestEachMediumIsOneFile` and `TestTokensAreTheSignedOnes` come with the increment of the measures.

## Critique

- `.ai-docs/reports/reviews/2026-12-24-design-canvas-tokens.md`, ready with fixes. Its strongest finding: the generator of the style sheet would have dropped the node of a window in silence, the very value this ADR lets in. It now leaves the measures out on a sheet alone, and stops on any other.

## Consequences

- The data language drops its `sheet.mark.tokens.json`, and puts its measures of a medium in the file of that medium.
- The type and the space already name one file for each medium.
- From 1.0.0 a medium that is renamed keeps both names for one major version, over the same file, with the notice in the description of `medium` and in the changelog (the user decided, 2026-12-24): the format marks a token `$deprecated`, never a choice.

## Revisit when

- The format or the reader refuses a token declared twice in one context.
