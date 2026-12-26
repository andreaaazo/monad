<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0148. A blue line parts, and an edge in grey or ink can be pressed

- Status: Accepted
- Date: 2026-12-26
- Area: `design`
- Decided by: the manager session, on the user's explicit delegation of 2026-12-26

## Context

- The words of `color.border.control` hold "a list row or a table rule" since 2026-12-23. So the line that parts two rows and the edge of what can be pressed are one grey.
- The idea of the colour language is "ruled in blue" (ADR 0007), but the list of what Flux Blue draws never had the lines of a table. **This is a new decision, and no return to a signed rule.** No ADR held the words of either token (ADR 0061 says it of the blue one).
- The design that draws it: `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3.md`.
- The crit that asked for it: `.ai-docs/reports/crits/2026-12-26-design-systems-space-and-shape-rules.md`, finding 5.

## Drivers

1. What parts and what can be pressed are told apart, from the design characteristics of `README.md` for Product.
2. No meaning rests on colour alone, from principle 21.
3. The figures are read before the lines, from "Evidence" in the same place.
4. A page is recognised without its name, from principle 20.

## Options

Lc on the page, in light. The ink of the figures has 96.8.

| Option | Told apart | Line of a row | A tool at rest |
| --- | --- | --- | --- |
| Status quo: grey for both | no | 58.9 | one blue line |
| Blue for every line that parts (chosen) | yes, and by form where colours are lost | 56.5 | ruled in blue |
| Blue for the bar, the head of a table and a section; a lighter grey between rows | yes | 32.6, where `tokens/contrast.json` asks 45 | two or three blue lines |

## Decision

- Chosen: `color.border.structure` draws every line that parts: rows of a table and of a list, the head of a table, the bar, sections. `color.border.control` draws the edge of what can be pressed or typed in.
- **A layer is the exception, and has a role of its own.** A window, a menu and a dialog are closed on four sides too, and are no controls: `color.border.layer`, in ink, draws the edge of the one in front and the line under its title, which belongs to that edge and parts nothing. It is told from a control because it stands over the page and holds controls. A window that is behind keeps the grey of a control, since pressing it brings it in front.
- **Blue never carries the meaning alone.** With other ways of seeing colour, in grey and in forced colours the two lines are the same. What can be pressed is known by its form: an edge closed on its four sides, a mark, an underline, or a sign beside its word. A line that parts is open: it runs on one side. A row that can be pressed is known by its name or its mark, never by its line.
- **A line is no series of data.** A line of structure is straight, as wide as the table or the plot, with no marker and no name. A series has a marker and its name beside it, always (ADR 0131). The grid is 1 px in a window, 2 on a slide and 3 on a cover; the thinnest run is 4, 8 and 8 (`data.scale.thickness`, `data.run-small.thickness`). Tried with a series in azure, hue 245, the nearest to Flux Blue at 274: `blue-lines-beside-a-chart-1440.png` of the crit, in light, grey, dark and forced colours. A series that is flat is told by its marker and its name.
- Why it wins: on 1 and 4. On 3 it is no heavier than today's grey, 56.5 for 58.9, and the figures stay far above both.
- Details: `.ai-docs/topics/design/space.md`, "One line of ink".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Grey for both | drivers 1 and 4 | `files-as-designed-and-cured-1440.png` of the crit, left | people found the blue lines a distraction |
| A lighter grey between rows | its line has less contrast than the project asks for a row, and it needs one role more | `blue-rows-and-light-rows-1440.png` of the crit, right. It is the calmer of the two: this is its real merit | people read a long table better with it, and a row were held together without its line |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Twenty blue lines tire in a long table | the runner-up is drawn and ready | none: to try with people |
| Somebody tells a button by its colour | the rule of the form | `audit.mjs` of the design fails on a parting line that is not blue, on an edge that is, and on a title line of the window in front that is not in its ink; `states.py` tells each control in forced colours |

## Confirmation

- None in code. Beside the report, `audit.mjs` and `states.py` hold the rule as "Risks" says; each was seen to fail on a planted fault. `tokens/contrast.json` already asks Lc 45 of `color.border.structure` on the page, on the raised ground and on the pressed one. No test reads the words of a token.

## Critique

- Read on 2026-12-26 by two critics, `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-2/critique.md`: nothing blocking. The strongest finding here is B3, important: a layer is closed on four sides and cannot be pressed, and no word named its ink. B10 and B11 corrected the thickness of a series and "Confirmation".

## Consequences

- The words of two tokens change, and `color.border.layer` is new, in `tokens/theme/light.tokens.json` and `dark.tokens.json`, with their line in `CHANGELOG.md`, and `README.md` where it speaks of the two.
- **It is free only until 1.0.0:** no version is published and nothing reads the tokens. After, a change of meaning is a major version (ADR 0011).

## Revisit when

- A test with people on a long table.
- A signed chart takes the hues of ADR 0131.
