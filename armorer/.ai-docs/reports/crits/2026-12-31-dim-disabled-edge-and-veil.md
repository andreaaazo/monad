<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Crit of the dim edge and of the veil, 2026-12-31

- Skill: `/direzione-critica`
- Commits: the dim edge of what does not answer and the veil behind a dialog, two commits over `aeaff519`, seen as they stood at `140b9e9a`. No fix of the review changed what is drawn.
- Renders: 38, in the pinned browser with the rules of `docs/web.md`, by `edge.mjs` of the report of the edge and `dialog.mjs` of the first report of the veil. Three ship: `disabled-edge-before-and-after.png` and the same at scale 2, in `.ai-docs/reports/reviews/2026-12-31-implementation-dim-disabled-edge/`, and `in-light-and-in-dark.png`, in `.ai-docs/reports/reviews/2026-12-31-implementation-veil-behind-a-dialog/`. The other cases of the dialog are, but for the dim edge, those that ship with the first report.

Words used here. The *veil*: the translucent colour over the page behind a dialog. *Lc*: the contrast of a colour on its ground, by APCA; 0 is none.

## Verdict

- **Ready.** Nothing blocks. One finding was important, that in light the page fades more to the eye than in dark; it is an open point of `.ai-docs/topics/design/space.md` with its reason, since its fix leaves a limit that the user has just accepted.
- Four findings are minor. None is left to decide.
- Level: full, because two published tokens are added. First crit of this work.

## First look

By the author of the work, who knew the rationale, so not a blind one:

1. The edge: at a glance the control with dashes and no ground is out. It speaks to who fills a form. The edge went back a step, and the words stay as they were.
2. The veil: one question, and the page gone pale behind it. It speaks to who is about to remove something. No dark curtain falls: the page keeps its own colour.

By the visual critic, before any rationale:

1. The edge: "This is here, but not now". The dash and the missing ground make it different; the dimmer grey is plain in light, and in dark it had to put before and after together to see it.
2. The veil: "answer this first". Nothing darkens and there is no shadow. Which page is behind is clear in dark and Brand; in light it is known by its title and its table, "but its controls and its error have almost gone".

## Against the references

- **What covers:** above `form-live-radix-playground`, which needs a soft shadow over a page at full strength. At least level with `form-home-linear`, whose panel is told from its ground by a hairline: here the edge has Lc 96 to 97. `form-cover-things` keeps a step of tone between the card and what is round it; here all rests on 2 px.
- **A control:** clearer than `form-home-github` and `type-linear-app` on what can be pressed. `form-interface-things` quiets by tone alone; the dash says more, and is louder. Good, not excellent: a row of many controls that do not answer was not drawn.

## Creative rubric

| Criterion | Judgment, at a place |
| --- | --- |
| Idea | Holds: the page goes back into its own colour, and one line stays in front. `in-light-and-in-dark.png`, right column |
| Distinctiveness | Holds for the veil: the middle column is the grey of every browser, the right one is not. The dash is less so: many know it as a place to drop a file |
| Specificity | Good. With the 2 px of ink and no shadow the veil is of this system; alone, it could serve another flat one |
| Fit | Holds: sober, and the question is the only thing at full strength |
| Simplicity | Holds: two means, the veil and the edge |
| Coherence | Weaker between the themes: one rule, a readable page in dark and a pale one in light (1) |
| Craft | Holds at scale 1 and 2, the dashes of the mark of 24 px too. On paper the dialog cuts a figure (2) |

## System rubric

By critic A of the review, on the same renders; the two rows that failed were judged again after the fixes.

| Criterion | Result | Proof |
| --- | --- | --- |
| Fidelity | PASS | each value is a token; the signed tables; the Lc read from the pixels are those of the docs |
| Completeness | PASS for the two pieces | the edge in three themes, forced colours, paper and two scales; the dialog at scale 1. NOT SEEN: the dialog at scale 2, and one dialog over another |
| Generativity | FAIL, then PASS | a dialog made from `docs/space.md` had no veil: finding 1 of the review, mended |
| Accessibility | PASS | `TestPairsHold`, `TestEveryWordBehindADialogRecedes`, `TestAWeakerVeilIsRefused`; the two exceptions, ADRs 0154 and 0158, are of the user. The lines that miss Lc 45 on one side wait for them: ADR 0164 |
| Behaviour | NOT APPLICABLE | no component is built; that a dialog which stops nothing has no veil, the browser test reads |
| Words | FAIL, then PASS | a number of a public page was of another case: finding 2 of the review, mended |

## Findings

1. **In light the page behind a dialog fades more than in dark, and nothing holds a least.** Important, composition. `in-light-and-in-dark.png`, the button "Remove", the hint "Any weight" and the error.
   - By Lc the two themes match: 24.6 and 24.4 for the words, 14.5 and 14.9 for a disabled one. By eye they do not: the edge of what does not answer has 0 there and 7.3 in dark. That the loss harms a reader is inferred.
   - The fix the critic offers, 0.75 in light, gives the label of a filled button 34.5. It leaves the 30 of ADR 0143, which the user accepted today with the numbers of 0.79 before them. So the values stay, and the open point gives the way: a limit of 35 on a fill, if people do not know the page again.
   - Cost to the character of that fix: the button behind gets louder, and pulls the eye from the question.
2. **On paper the dialog cuts a figure of the page.** Minor, composition. Kept: `docs/web.md` says to close it before a print, and to hide it by a rule would lose the sheet of who prints the question itself.
3. **In dark and Brand the new grey does little of the work.** Minor, execution: 15 Lc from a live edge, for 26 in light. The dashes and the missing ground tell the state there, and `docs/space.md` says so first. Nothing changes: a darker grey would near its least.
4. **A value and a hint have one ink in a field that does not answer.** Minor, execution, and older than this work. It is in the open points for the components.
5. **The sample prints highlighted words with no ground.** Minor: a fault of the page that draws the case, and not of the system, which gives the rule.

Findings 1, 2, 4 and 5 are of the visual critic; 3 too, and the author had seen it.

## Character

What must survive: the veil in the colour of the page, never black, with no blur and no shadow; the edge of 2 px of ink, whole on its four sides; the dash that says "does not answer" and nothing else, with no ground; no veil under a layer that does not stop the work.

## Before and after

- **The edge.** Better: in light, dark and Brand what is off no longer has the edge of what is on. Nothing changed in forced colours. Worse: nothing seen; on paper it has 40.6, over its most by 0.6, as `docs/web.md` says.
- **The veil.** Better than the black of the browser, under which the words keep Lc 82.7 and compete with the question, and than no veil, where the page seems to answer still. Worse: the state of the page is harder to read again while one answers (1).
- The character held in both.

## Independent critique

- Level: full, because two published tokens are added.
- Critic: `.claude/agents/critic-visivo.md`, with an empty context, for the renders. The system rubric is of critic A of the review, `.claude/agents/critic.md`: `.ai-docs/reports/reviews/2026-12-31-dim-disabled-edge-and-veil.md`.
- Count: 5 findings: 4 accepted, 1 rejected, 0 to decide; 0 withdrawn. Cost: 133,007 tokens, 3.2 minutes.
- The brief and the reply, word for word: `.ai-docs/reports/crits/2026-12-31-dim-disabled-edge-and-veil/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| V1 | Accepted, important, and kept as an open point of `space.md` with its reason and the values that would answer it | the pixels read again: the edge is `230 228 231` on `244 241 244` in light, `62 62 69` on `18 18 25` in dark | `work:` what is too pale, only people can say; the test with them is not made |
| V2 | Rejected, minor: the page tells it already | `docs/web.md`: "The dialog still covers the words behind it: close it before you print" | |
| V3 | Accepted, minor, with no change: the page makes no other claim | `docs/space.md`: "What does not answer is dashed, `edge.disabled`, with no ground" comes first | |
| V4 | Accepted, minor: an open point for the components | `color.text.disabled` and `color.text.placeholder` are both `neutral.52` in light and `neutral.77` in dark | |
| V5 | Accepted, minor: the sample lacks `print-color-adjust: exact` | `docs/web.md`, "On paper"; the script ships with a finished report, and stays as it is | |

### Rebuttal

None: the one finding rejected is minor.

## Sources

Seen or read on 2026-12-31:

- The 38 renders; the six level references named above, of 2026-12-23; the brief `.ai-docs/reports/briefs/2026-12-23-space-and-shape.md`; ADRs 0143, 0146, 0154, 0158 and 0164.
- Tools, as pinned: Chrome Headless Shell 159.0.8154.112. Node, Python 3 with Pillow and `pdftoppm`, from the machine.

Not verified: people; a poor screen in daylight, where finding 1 would be worst; the outer lines of a dialog, which no picture draws; a dialog on a phone, over a dense page or over a chart; the veil as it comes and goes.
