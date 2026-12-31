<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0158. The words of the page recede behind a dialog that stops the work, under what every other text keeps

- Status: Accepted
- Date: 2026-12-31
- Area: `design`
- Decided by: user

## Context

- ADR 0006, decided by the user, asks of every text what the level Gold of ARC asks, disabled and placeholder text included, and never under Lc 30, with no exception. **This ADR wins on that line, for one thing alone: what is behind a dialog that stops the work, while it is open.** The rest of ADR 0006 stands.
- ADR 0143, decided on the user's delegation, says that the page behind a dialog recedes under one veil of its own colour, "Lc 30 at the most for its strongest word", and does not say that it leaves ADR 0006. A critic of the veil found it.
- ADR 0168, decided by the user on the same day, says "No word ever fades", and of these words that it says nothing: "dimmed and still", they are "a question of contrast", left open. **This ADR is the answer, and the two hold together.** A word fades when its own strength changes as one looks. Here the words keep their ink and do not move: a veil stands over them, it holds no words, and `docs/web.md` draws it at once. That a veil may come by `motion.fade` stays as ADR 0168 says.
- The draft that ADR 0006 pins takes those words out of the view. WCAG 3, Editor's Draft of 9 December 2026, "view": "Content that constitutes a new view includes modal dialogs, because the other content in the viewport is no longer actively available". WCAG 2.2, 1.4.3, asks nothing of text that is "part of an inactive user interface component". ARC names no such case.
- The analysis: `.ai-docs/reports/reviews/2026-12-30-implementation-veil-behind-a-dialog.md`.

## Drivers

1. The reader knows which layer answers now, from ADR 0143 and principle 21.
2. A text that can be used is read, from ADR 0006.
3. One still sees which page the question is about, from ADR 0143.

## Options

| Option | Which one answers | A text that can be used is read | Which page it is |
| --- | --- | --- | --- |
| No veil, the edge of 2 px of ink alone | by the edge alone | yes | yes, whole |
| The veil of the browser, black at 0.1 | hardly: the words of the page have 82.7 in light | no pair behind it counts, and 7 of the 42 of a text miss Gold in light, 16 in dark | yes |
| A veil of the colour of the page, Lc 30 at the most (chosen) | yes, the question stands out alone | yes: only what cannot be used recedes | yes, pale: 24.6 in light, 24.4 in dark, 26.3 in Brand |

## Decision

- Chosen: `color.surface.veil`, the colour of the page at 0.79 in light, 0.6 in dark and 0.55 in Brand, over the page behind a dialog that `showModal()` opens, and nowhere else: not under a menu, a pane or a popover, behind which the page still answers, and not on paper.
- Why it wins: on driver 1. It loses nothing on 2, since nothing behind it can be used, and a little on 3.
- Details: `.ai-docs/topics/design/space.md`, "What covers".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| No veil | driver 1 | the popover of `over-a-section-in-forced-colours-and-a-popover.png` of the report, beside the veils of `in-light-and-in-dark.png`: the same question on a page of full strength | the user refuses the exception: ADR 0143 loses its line on the veil, and `docs/web.md` takes away the one of the browser, as it did until now |
| The veil of the browser | driver 1, and Gold too | `in-light-and-in-dark.png` of the report | never |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Somebody veils a page that still answers | the rule of `docs/web.md` takes `:modal` | the browser test reads a dialog that stops nothing, which has no veil |
| The page is too pale to know it again | the strength is a token | none: nobody has asked people, and no least is held. The weakest word, a disabled one, has 13.2 in light |

## Confirmation

- `TestEveryWordBehindADialogRecedes` fails over Lc 30, in the page and in each section it may hold; `TestAWeakerVeilIsRefused`, when that measure stops seeing; the browser tests, when the veil leaves a modal dialog, reaches another or prints.

## Critique

- `.ai-docs/reports/reviews/2026-12-30-implementation-veil-behind-a-dialog.md`: a critic found that ADR 0143 contradicts ADR 0006 and that nobody said so. Accepted: the question went to the user, who said yes on 2026-12-31.
- `.ai-docs/reports/crits/2026-12-31-dim-disabled-edge-and-veil.md`, finding 1, its strongest: in light the page is paler to the eye than in dark. Accepted, and an open point of `.ai-docs/topics/design/space.md`: the values stay, since the fix leaves the 30.
- `.ai-docs/reports/reviews/2026-12-31-dim-disabled-edge-and-veil.md`, finding 1: `docs/space.md` did not say that the page recedes. Accepted, mended.

## Consequences

- "Accessibility target" of `.ai-docs/topics/design.md` names the exception, and so does `docs/colour.md`, for who uses Armorer.

## Revisit when

- Test 1 with people, on the layers: they do not know the page again, or do not see which layer answers.
- ARC says what it asks of a text that cannot be used while a dialog is open.
