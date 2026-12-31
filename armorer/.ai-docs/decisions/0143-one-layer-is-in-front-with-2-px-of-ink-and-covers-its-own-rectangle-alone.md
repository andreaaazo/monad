<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0143. One layer is in front, with 2 px of ink, and it covers its own rectangle alone

- Status: Accepted
- Supersedes: 0084, 0089, 0091
- Date: 2026-12-26
- Area: `design`
- Decided by: the manager session, on the user's explicit delegation of 2026-12-26

## Context

- ADRs 0084 and 0091 drew what covers with a grey edge of 2 px and blanked the rows it touched. ADR 0089 put a dialog over the group it was about.
- `.ai-docs/reports/crits/2026-12-25-design-systems-space-and-shape-alternatives.md`, finding 1, blocking: a menu erases words it does not cover. In the report of today, 27 words at a menu of five entries, and 47 at a long one.
- Two signed drawings of a dialog did not agree: the edge of 2 px of ADR 0084, and the three thin outlines of ADR 0058. **This ADR wins on the inner one of the three**; the other two, at 4 and 10 px, stand.
- No shadow (ADR 0080) was weighed again: it adds 8 to 26 Lc in light, 0 in dark, and goes away in forced colours, so another sign is needed in any case.
- The design and its renders: `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3.md`, which makes the fixes of the two crits below.

## Drivers

1. The reader knows which layer answers now, in every theme and in forced colours, from principle 21.
2. No word is lost, from principle 11.
3. One rule for a menu, a window and a dialog, from principle 9.

## Options

| Option | Which one answers | No word lost | One rule |
| --- | --- | --- | --- |
| Status quo: 2 px of grey, rows blanked | no: a menu and its window are the same | no: 7 to 47 words | no: two dialogs |
| 2 px of ink on the one in front, 1 px of ink under it (chosen) | yes | yes, some cut at the edge | yes |
| Two lines of ink | yes, but it is the ring of the focus | yes | yes |
| 2 px of ink and the raised ground | in part: the ground also means "chosen" | yes | yes |
| 1 px and a shadow | in light alone | yes | yes |

## Decision

- Chosen:
  - **the one layer that answers has 2 px of ink.** With a menu open, its window or its dialog keeps the ink and goes down to 1 px, and a menu opened from a dialog stands over it: the colour says which chain is active, the thickness who answers. That ink is a role of its own, `color.border.layer.front`, of the layer that answers and of the one it was opened from, and draws the line under its title too. What is behind keeps the grey of what can be pressed: pressing it brings it in front;
  - **in forced colours** the window under its menu also keeps 2 px under its title, or it is the same as the window behind it;
  - **a dialog** has that line as the inner one of its three outlines. The two outer ones stay thin, in the colour of structure, and between the three is the ground of the page, not the veil;
  - **a layer covers its own rectangle**, and nothing else moves or goes blank. A menu grows a little, up to 112 px, when that saves a word from being cut;
  - **a menu** hangs from the whole row it is about, `space.within-small` away, on the side with more room, its edge on the edge of the row. Its head says whose it is. What removes stands last, under a line. It is never wider than its window: when neither side has room for the head and two entries and a half, it takes the window. A long one is cut through the letters of a line, so that it does not look whole, and never so low that the entry in focus is not seen whole. While the arrows scroll it, it stops only where its edge cuts a name, or at an end. In the lowest window with large text its entries close up, and stay 44 px high at least; where one entry alone fits even so, its head says how many there are;
  - **the page behind a dialog** recedes under one veil of its own colour. The target is Lc 30 at the most for its strongest word;
  - **a dialog** is for a question that stops the work, near the top of the window, 36 rem wide at the most, and never nearer to the side of the window than `page.margin`. It is never taller than the window: its text scrolls, cut through the letters of a line, and **its answers stay in sight**. Text that is cut is the first stop of Tab, with its ring, so that the arrows scroll it. A question may hold one choice that it needs, as which face takes the place of the one that goes. It has no "Close": the answer that keeps things as they are does that. A task that needs its list stands in a pane, with no veil (ADR 0145);
  - **the keyboard**, at every width: Enter goes in, Escape comes back to what opened the layer, and to the same place of the page. A menu takes the focus on its first entry, a dialog and a pane on their title, with no ring, since nothing there can be pressed. A dialog keeps the focus inside, and Tab leaves a menu, closed, for what follows its button. Once a removal is confirmed the focus goes to the row after, or to the one before when it was the last, or to the title of the page when none is left. Escape never throws away what was typed: it stays in the form, until "Cancel".
- Why it wins: it alone meets the three drivers. It loses some words at the edge of a layer, cut in half; accepted, since they come back when it closes.
- Details: `.ai-docs/topics/design/space.md`, "What covers". The line on the page behind a dialog asks less of its words than ADR 0006, decided by the user, asks of every text, and this ADR did not say so: ADR 0158 makes the exception. Built on 2026-12-30 with a stronger veil, 0.79 in light and 0.6 in dark, since the numbers under "Risks" were of the words on the ground of the page: the strongest word, in the page or in a section of it, now has Lc 29.6 at the most, and a test holds the 30. In forced colours the colours are the reader's, and the limit is not ours: the words have 29.0 in light and 23.0 in dark, and had 34.5 and 28.7 with the first veil.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Two lines of ink | driver 1 | `choice-layers-light.png` of the report | the focus had another form |
| The raised ground | driver 1 | the same sheet, dark | what is chosen lost its ground |
| A shadow | driver 1 | `choice-layers-dark.png` | in test 1 with people only the form with a shadow passed: then it comes back as a second sign, never alone |
| Three thin outlines on a dialog, with no ink | driver 3 | `choice-dialog-light.png` | the inner line of ink were read as a ring of focus |
| A black veil | the dialog loses its line in light, Lc 42.1 | `choice-behind-light.png` | never |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| 14 menus of 15 have a shadow in other systems (`.ai-docs/reports/research/2026-12-25-landscape-space-and-shape.md`), and people may expect one | test 1 shows the three forms for one second each | none until the test |
| The veil is too strong, or too weak | its strength is a token | measured: Lc 29.5 in light, 29.3 in dark, 28.7 in forced colours. That it is right for people is not known |
| In 320 by 256 px with text at 200% the answers and one line of the text do not fit | there the whole dialog scrolls | the one allowance of `reach.mjs`, for a dialog and for one with a choice, named in its output |
| The edge cuts words in half | the menu grows to a gap | in no view of `audit.mjs` with a menu does it cut a word, the feet of its letters included; a dialog cuts some, under the veil, and another content may cut more |

## Confirmation

- None in code: no component is built. Beside the report, `layers.py` fails when two layers have 2 px or none has, when two layers have the same drawing, when an edge is under Lc 45 or the page behind is over 30; `audit.mjs` when a word goes blank or a menu leans on a line; `reach.mjs` opens each layer by the keyboard at two sizes of text in six windows, 320 × 256 the smallest, and fails when a command is not reached, an answer is out of sight or a layer leaves the window. `layers-whole.mjs` fails when what is cut looks whole, at rest or after an arrow, or when a text cannot be read to its end by the keyboard. Each was seen to fail on a planted fault, and on the design before the one that mended it: `reach.mjs` in all its 72 views, `layers-whole.mjs` 276 times in 48 views, most of them after an arrow.

## Critique

- `.ai-docs/reports/crits/2026-12-26-design-systems-space-and-shape-rules.md`, "revise". The strongest finding is 1, blocking: with large text or in a low window the answers of a dialog leave the window, and nothing scrolls to them. Finding 2, blocking too: a menu at 200% is wider than a phone.
- Corrected on 2026-12-26 by its findings 1, 2, 14, 17, 20 and 27.
- The corrected text was read again on 2026-12-26 by two critics, `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-2/critique.md`: nothing blocking. The strongest finding here is B4, important: Escape did throw away what was typed. A3, A4, A8 and B8 corrected "Open", the letters a menu cut, its edge and the words on Tab.
- `.ai-docs/reports/crits/2026-12-26-design-systems-space-and-shape-rules-2.md`, "ready with fixes", blind and whole. The two strongest findings are here, both blocking: 1, the text of a dialog that is cut cannot be read by the keyboard after the first Tab; 2, a long menu, and a dialog with large text, end on a clean edge and look whole. The manager session decided on 2026-12-26, on the user's explicit delegation, the fix of both, for every layer that can be cut, and the name `color.border.layer.front` (7): by ADR 0013 a role that exists in one state is written with that state. The third design draws them, and the focus after a removal and a menu over a dialog (15).
- The third design, `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3.md`, makes its fixes, 2026-12-26.

## Consequences

- `front` joins the states of the grammar of names, as `disabled` does.
- A new role, `color.surface.veil`, with an alpha that the reader of the tokens refuses today.
- `color.text.disabled` and `edge.disabled`, which was `edge.off`, no longer speak of the page behind a dialog.

## Revisit when

- Test 1 with people.
- A product opens two layers that both answer, as two windows side by side with one keyboard each.
