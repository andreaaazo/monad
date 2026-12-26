<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0142. The thickness of one line of ink says what happens to a control, and what passes never takes the mark of what lasts

- Status: Accepted
- Supersedes: 0092
- Date: 2026-12-26
- Area: `design`
- Decided by: the manager session, on the user's explicit delegation of 2026-12-26

## Context

- ADR 0092 drew what is pressed as two lines of 2 px. It is the drawing of the focus with the pointer, so the two could not be told apart.
- `.ai-docs/reports/accessibility/2026-12-25-space-and-shape-controls.md`, findings 1, 6 and 7: under the rules signed until today a state that passes erases one that lasts, 10 times in light, 11 in dark and 17 in forced colours, and 21 pairs of states look the same.
- The node said two things: "this one is chosen" and "this sentence has its proof". **This ADR wins on the lines that give it the first**: "The node stays for the one current choice" of ADR 0014, kept by ADR 0018, and "or marks the current choice" of ADR 0032.
- The design and its renders: `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3.md`, which makes the fixes of the two crits below.

## Drivers

1. Each state is told from each other, in light, dark and forced colours, from principle 21.
2. One rule for every control, from principle 9.
3. It adds no colour and moves nothing, from the signed colours and principle 20.

## Options

| Option | Told apart | One rule | Moves nothing |
| --- | --- | --- | --- |
| Status quo: pressed is two lines, chosen is the node | no: pressed is the focus with the pointer | no: a mark for each control | no: the node moves the word by 25 px |
| One line, four thicknesses: 1 at rest, 2 where you are, 3 pressed, 4 chosen (chosen) | yes, on 29 controls, but for the one of "Risks" | yes | yes |
| A bracket for what is chosen | no: it touches the ring of the focus and the line of the row | a second form | yes |
| A box for what is chosen | no: it is the drawing of the focus | yes | yes |

## Decision

- Chosen, for every control:
  - **1 px at rest; 2 px where to look now**: in front, in focus, open, or in error in its own colour; **3 px pressed; 4 px on the one that is current**, on one side alone;
  - **the pointer** changes the colour of the line to ink and not its thickness. Where a control has no line it adds one of 1 px, inside a filled button in the ink of its words; and in forced colours, where colour says nothing, on every control. A row keeps its ground when it is pressed, since the raised one says that it is chosen;
  - **what is chosen** has the raised ground, and its name the weight 600 of `type.strong`, the word beside a mark too. A number in its row keeps its weight, since a heavier number looks like a greater one. The width of the heavy name is kept from the start, and so is that of the 500 a word takes when it does not answer, in a field too, so neither moves anything;
  - **the bar of 4 px is only on what is current**: the tab, the option or the entry in use, and the row whose details are open. Of several rows chosen each has its tick;
  - **one first button for each task.** A task is a part that stands alone, a page, a pane or a layer: never two filled in the same one. While what it opened is open, it gives up its fill and has the 2 px of what is open, so that the first button of the form is the only one filled;
  - **the first button pressed** keeps its own ground, `color.action.primary.pressed`, with the 3 px inside it in the inverse ink. What removes something is filled in `color.action.destructive.pressed` while pressed, an entry of a menu too, and always in its confirmation;
  - **an error** is a line, the sign and a sentence that says what to do, never the line alone;
  - **in forced colours** the first button stays filled, one that removes has a double line, an error 3 px, and the node the fill `Highlight`, or it looks as a choice that nobody made;
  - **order:** focus, error, chosen or read-only, pressed, pointer. A state that passes adds its line inside, and never takes the line of one that lasts;
  - **the ring of the focus** stands after a gap, outside a control, and inside a row, a tab, an entry or a control that fills the height of its row, at least 5 px from the word;
  - **the line of a round mark** is `edge.attention`, 2 px, since a thin curve is lost between the pixels, and the mark is 24 px wide;
  - **the node leaves the controls.** It closes a claim with its proof, once in a view, and says nothing else.
- Every corner is square, the inner ones too. Round are only the mark of a choice of one, a switch and the node, where the circle is the sign. A switch is not drawn yet: its form is left to its component. It is a taste: on 7.1 million people the difference on clicks is under 1%, and across 61 studies people like curves a little more (`.ai-docs/reports/research/2026-12-25-landscape-space-and-shape.md`).
- Why it wins: it alone meets the first driver, on 29 controls in six states at 100, 150 and 200%. It loses on being less our own than the bracket; accepted, since the scale of the thicknesses carries the character.
- Details: `.ai-docs/topics/design/space.md`, "One line of ink".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Two lines for pressed | driver 1 | finding 6 of the accessibility report | the focus had another form |
| The bracket | driver 1 | `choice-chosen-light.png` of the report, "Roman" and "Black" | the ring stood farther from the word, and the test with people found it first |
| The node for a choice | drivers 1 and 3 | the same sheet | the claims took another sign |
| The box | driver 1 | the same sheet | never |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| 3 and 4 px are not told apart at a glance | 3 goes all round and passes; 4 is on one side and stays | none with people: test 5 is ready |
| Two states are one drawing: a field has no form of its own when pressed | the focus comes at once in a field | the one allowance of `states.py`, named in the report |
| At rest almost nothing of the scale is seen | four things that show without touching anything: blue lines (ADR 0148), names on the line of their values, the large title, the node on a proof | the crit's finding 4; looked at in `files-after-light-1440.png` |
| A bar on one side is common: 11 systems of the 11 the manager session read mark the tab in use with a line | none needed: it is known | a convention, not a proof that it works better |

## Confirmation

- None in code: no component is built. `states.py` beside the report fails on a lost mark, on two states alike, on a state that passes and looks as one that lasts, on two kinds of button alike in forced colours, on a control that grows, on a ring near a word or outside its row, on the mark of what is disabled in full ink and on a neighbour that moves; `audit.mjs` on two filled buttons in one part; each was seen to fail on a planted fault.
- When a component is built, its reference images hold every state of the list.

## Critique

- `.ai-docs/reports/crits/2026-12-26-design-systems-space-and-shape-rules.md`, "revise". The strongest finding is 4: at rest almost nothing of the scale is seen, so without its name a tool could be anybody's.
- Corrected on 2026-12-26 by its findings 10, 12, 13, 15, 16 and 21, as the manager session decided there; 5 is ADR 0148.
- The corrected text was read again on 2026-12-26 by two critics, `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-2/critique.md`: nothing blocking. The strongest finding here is A2, important: a first button that opened a form did not say so. A1, A5, A6 and B9 corrected the node and the choices in forced colours, the two filled buttons and the entry that removes.
- `.ai-docs/reports/crits/2026-12-26-design-systems-space-and-shape-rules-2.md`, "ready with fixes", blind and whole. The strongest finding here is 3, important: the ring of a button in a row lies on the rows beside it. The manager session decided on 2026-12-26, on the user's explicit delegation, its findings 8 and 9: the name `edge.current`, and what a task is.
- The third design, `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3.md`, makes its fixes, 2026-12-26.

## Consequences

- New tokens: `edge.pressed`, `edge.current` and `mark.choice`. The design calls the second `edge.chosen`: a row that is ticked is chosen and has no bar, so the name now says who has it. `edge.active` becomes `edge.attention`: "active" is the word CSS gives to what is pressed. It and `edge.gap` lose their words on what is pressed.
- The words of `color.surface.raised` and `color.action.destructive.pressed` follow.
- A renamed token is free until 1.0.0 and a major version after (ADR 0011).

## Revisit when

- Test 5 with people: a sign is found first or right more often.
- A product for the general public asks for softer corners.
