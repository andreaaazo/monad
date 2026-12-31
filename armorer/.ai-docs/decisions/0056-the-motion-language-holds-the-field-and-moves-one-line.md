<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0056. The motion language holds the field and moves one line

- Status: Accepted
- Date: 2026-12-23
- Area: `design`
- Decided by: user

## Context

- Its number was 0037, then 0042, until 2026-12-24, when it met the default branch: the design and the review of the change mark role call it 0042, and the other reports of the motion 0037.
- ADR 0055 chose one set of durations and curves, dosed by context, and left to the brief the purposes and what the dose changes. Nothing said what may move, and why. The brief of the motion language, `.ai-docs/reports/briefs/2026-12-23-motion-language.md`, was signed by the user on 2026-12-23. This ADR records its choices among real alternatives: the idea, the purposes, what fades, the wait and the dose. The values of the accessibility target are in ADR 0057.
- To *move* is any change spread over more than one frame: of place, size, shape, colour or opacity. A *cut* is made in one frame, and is no motion.

## Drivers

1. It says whether a thing may move, the question the brief opens with.
2. The meaning is clear when motion stops, from Main, "Motion With Meaning" (`596:861`), and principle 21.
3. Specific, never default (principle 20): the swap test.
4. One idea with the colour and the type (`.ai-docs/crit.md`, "Coherence").
5. It serves what stays still: covers, slides and A4 (the user decided on the media).

Constraints of the user: a signature in Brand and motion that goes unnoticed elsewhere; the artwork moves once, within 5 s, then rests; motion told in a still picture by its intervals.

## Options

| Option | Says what may move | Clear when stopped | Specific | One idea with colour and type | Serves still media |
| --- | --- | --- | --- | --- | --- |
| Status quo: no rule | no | by chance | no | no | no |
| The field holds, one line moves (chosen) | yes | with its test: stop it anywhere, it still reads | its chain, from the artwork; the line alone would suit a careful brand | yes: hold the field, light the crest; one thing rises | yes: one line out of its place |
| Stop it anywhere, it still reads | no | yes | no | no | yes, best of all |
| Everything is drawn by a line | no | in part | yes | in part | yes |
| Things have weight | no | no | no | no | no |
| Nothing moves | yes | yes | no | no | yes |

| Question | Chosen by the user | The other option | Why it lost |
| --- | --- | --- | --- |
| Main's other two purposes, to guide attention and to explain a connection | served only through a change | also with nothing changed, when the reader starts it | a reader could no longer tell that what moved had changed |
| A panel with words over a page | whole and opaque from its first frame; only what holds no words and covers none fades | the panel fades | at half its time its words and those of the page are mixed: `2026-12-23-motion-language/panel.png`, beside the brief |
| A wait | words, with a measure or the time passed | a spinner after some seconds | it moves with nothing changed, and may pass 5 s |
| Brand's dose | that of Product, and the signature | its menus and panels longer and further | the signature would stand out less |

## Decision

- Chosen: **The field holds, one line moves.** Proposition: in Monad's work, what moves is what changed. Principles:
  - one change moves over the whole view moves;
  - in place over from afar;
  - nothing moves while nothing changes over a sign of life;
  - every frame reads over a soft entrance;
  - the reader's hand over the animation.
- The dose: Evidence only answers the reader, in the shortest step, with no travel; Product also shows what the system changed, up to 300 ms and one line of the text, 28 px; Brand is Product and the signature. The curve never changes.
- The signature is the one exception to the proposition: on the opening page, once in a visit, the lines gather into the monogram within 5 s, then rest. Its moving artwork stays outside the repository, as the rest of the artwork (ADR 0004); the repository holds its duration, its curve and its rule.
- This says what the short fade of ADR 0055 is for: a veil, a border, a mark, a fill, or words over empty ground.
- Why it wins: it alone answers driver 1 and driver 4 together. It loses to "Stop it anywhere" on driver 5, which is why that line is kept as its test.
- Details: `.ai-docs/topics/design/motion.md`; that no word fades, over empty ground too, which wins on that line of this ADR: ADR 0168.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | each component would choose for itself | never |
| Stop it anywhere, it still reads | drivers 1, 3 and 4 | it is a demand on each frame, that any careful animator makes | what may move were settled elsewhere |
| Everything is drawn by a line | driver 1 | it would draw a menu fifty times a day | the brief were of the artwork alone |
| Things have weight | drivers 1 and 3 | any system with springs says it, and ADR 0055 took curves | springs were adopted |
| Nothing moves | drivers 3 and 4 | none against it: a change that is alone is seen as a cut. It loses to ADR 0055 and to the signature of the user | a test showed that motion does not help to tell where a thing came from |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The insight is partly assumed: no reader of Monad was asked | marked so in the brief; the user deferred the study | the task test of the brief, when the user allows it |
| With no spinner, a long wait looks broken | the time passed is counted in words | criterion 6 of the brief |
| Three languages say almost one sentence, and the routes look alike | each route starts from its own lever | the crit of the routes |

## Confirmation

- The success criteria of the brief, at each `/direzione-critica` of motion work. Two run today: `source/rest.mjs` with `source/rest.py`, beside the brief, on what still moves in a page at rest, and `source/panel.mjs`, on a panel stopped at named times.

## Critique

- `.ai-docs/reports/briefs/2026-12-23-motion-language.md`, "Independent critique". The strongest objection, finding 5, accepted: the draft had chosen "Stop it anywhere, it still reads" without scoring it beside the others; scored, it lost to this one.

## Consequences

- Most libraries of components fade a panel in, or spin on a wait: each one adopted has to be changed there.
- A moving form of the artwork has to be made for the web: in Main it is a picture.

## Revisit when

- A study with people shows that readers miss changes shown this way, or take a wait for a fault.
- A Brand page where the signature and the still pictures do not carry the dial of 5.
