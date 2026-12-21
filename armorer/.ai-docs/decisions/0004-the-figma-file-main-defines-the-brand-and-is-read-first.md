<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0004. The Figma file Personal Brand → Main defines the brand, and every session reads it first, named without its link

- Status: Accepted
- Date: 2026-12-19
- Area: `design`
- Decided by: user

## Context

- The strategy of the brand, the selected art direction, the colour specification with
  the uses and refusals of each colour, the type and the UI kit specimens live in the
  Figma file *Personal Brand → Main*. The docs transcribed parts of it
  (`.ai-docs/topics/colour.md`, `.ai-docs/topics/design.md`), and a local transcription
  of 2026-12-12 stood in for the rest.
- On 2026-12-19 the landscape on the chromatic direction quoted that transcription for
  the Expression Dials. Read the same day through the Figma MCP, the file sets two of
  them otherwise: Light–Dark for Product is TBD, not 2, and Monochrome–Chromatic for
  Brand is 3, not 4 (`.ai-docs/reports/research/2026-12-19-landscape-chromatic-direction.md`,
  F2 and P3; Visual Alignment `596:3077`).
- The user asked that the file be read before any work, that it be named without its
  link because the repository is public (`gh repo view` reports `PUBLIC` on
  2026-12-19), and that a session stop at once when the Figma MCP or the file is not
  available.

## Drivers

1. Single source of truth, from principle 9: the brand lives in one place.
2. Current documentation first, from principle 15: the origin is read, never a copy.
3. Secure and private by default, from principle 16: the repository is public and the
   file holds the owner's strategy, objectives and audiences.
4. Essential only, from principle 10: what reading the file costs each session.

Constraints of the user: the file is named without its link; a session stops when the
Figma MCP or the file is not available.

## Options

| Option | One source | Origin read | Private | Cost per session |
| --- | --- | --- | --- | --- |
| Status quo: docs and transcriptions, the file read now and then | two places that drift (sure: two dials differ on 2026-12-19) | a copy, most of the time | yes | the lowest |
| The file read first, named without its link | one (sure) | the origin, each session | yes: no key in the repo | a read of two pages; a session stops without the MCP or the link |
| The file read first, with its link in `CLAUDE.md` | one (sure) | the origin, each session | no: the key is public once committed (sure) | the same read, no need to ask for the link |
| The whole file copied into `.ai-docs/` | two places, the copy drifts | a copy | yes | cheap to read, costly to keep in line |

## Decision

- Chosen: the file read first, named without its link (the user decided).
- Why it wins: one source, read at its origin, with no key in a public repository. It
  loses on cost: each session reads the file, and stops when the Figma MCP fails or
  the link is not given; the user accepted that.
- Details: `CLAUDE.md` and `AGENTS.md`, "What Armorer is";
  `.ai-docs/topics/design.md`, "Existing material".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | one source, origin read | the dials of the transcription differ from the file on 2026-12-19 | the file stopped changing |
| The link in `CLAUDE.md` | private | the repository is public | the repository became private |
| A copy in `.ai-docs/` | one source | any copy drifts, as the transcription did | Figma were no longer used |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The Figma MCP is down or limited, and work stops | the user accepted the stop | none: a hope |
| A session reads too much of the file | `CLAUDE.md` names two pages whole, then only the frames the task needs | none: a hope |
| A doc drifts from the file | the file wins; the session that sees the difference fixes the doc | none automated: there is no import from Figma |
| The link reaches the repository by another path | the rule says the link stays out | a search of `armorer/` for the key of the file found nothing on 2026-12-19; the key is not written here |

## Confirmation

- None automated: Armorer has no import from Figma and no check task. The search above
  shows the key is absent.

## Critique

- PENDING: recorded in the turn of the user's decision; no critic has read it yet.

## Consequences

- Every session opens the file through the Figma MCP before any work, and cites the
  nodes it read. The transcriptions in `.ai-docs/` stay only where they add a check the
  file lacks, such as the conversions of `.ai-docs/topics/colour.md`.

## Revisit when

- The repository becomes private; the brand leaves Figma; the tokens get a source in
  the repository (the open point of `.ai-docs/topics/design.md`).
