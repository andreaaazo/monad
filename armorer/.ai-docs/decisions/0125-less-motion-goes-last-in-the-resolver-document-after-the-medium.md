<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0125. Less motion goes last in the resolver document, after the medium

- Status: Accepted
- Date: 2026-12-24
- Area: `tokens`
- Decided by: Claude, approved by the manager session on the user's delegation

## Context

- In a resolver document the last choice that gives a token a value wins. Two decisions of the user each ask for the last place. ADR 0053: "`medium` is the last modifier of the document". ADR 0060: `motion` is "last in the order, so it wins over the context".
- `medium` is built, and stands last. `motion` comes with the tokens of the motion, and `.ai-docs/topics/design/motion.md`, "Open points", leaves the order to that increment.
- This ADR follows 0060, and wins on that one line of 0053. The names of `medium`, its files, its default and its door stay as 0053 has them.
- The analysis: `.ai-docs/reports/designs/2026-12-24-motion-tokens.md`, Choice 1.

## Drivers

1. Who asks for less motion gets it in every view, from principle 21.
2. A mistake is seen, from principle 11.
3. Little to build, from principle 10.

## Options

| Option | Less motion in every view | A mistake is seen | Little to build |
| --- | --- | --- | --- |
| Status quo: `medium` last, `motion` before it | yes today; no once a medium gives a time or a distance of its own | no: the lines move for who asked them not to, with no error | nothing |
| `motion` last (chosen) | yes, whatever a medium gives | yes: two tests | one line of the document, one test |
| `medium` last, and no medium may hold a motion | yes | yes, until the day a medium needs one and the rule is lifted | the rule is there: `TestEachFileHoldsItsOwnKind` |

## Decision

- Chosen: the order is the sets, then `theme`, `context`, `medium`, `motion`.
- Why it wins: on driver 1, the only one where the options differ for the reader. `full` names no file, so it never undoes a medium; `reduced` only stops.
- Today no value depends on it: the 48 views are the same in both orders (tried).
- Details: `.ai-docs/code/tokens.md`, "The motion".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| `medium` last | driver 1 | with a slide that gives the values that move, `reduced` moves: `TestLessMotionHoldsOnAMediumThatMoves` fails (tried) | a medium had to move for who asks for less motion |
| `medium` last, with the rule | driver 1, later | the rule stands until the first medium with a motion of its own, and is lifted by the very change that makes the order matter | no medium could ever have a motion |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A medium needs a value of the motion that less motion must not touch, as a width | that value is not in `still`, so it passes through | `motion/still.tokens.json` holds the times and the starts alone: `TestEachMotionStandsInItsOwnFile` |
| A later choice is added after `motion` | the signed list of the modifiers asks for its place | `TestModifiersAreTheSignedOnes` |

## Confirmation

- `TestModifiersAreTheSignedOnes`, the order; `TestLessMotionHoldsOnAMediumThatMoves`, its reason, on a trial slide that moves.

## Critique

- `.ai-docs/reports/reviews/2026-12-24-design-motion-tokens.md`: ready with fixes. The strongest: the words that tell a reader what `motion` does could be turned round with every test green. No critic brought evidence against the order.
- `.ai-docs/reports/reviews/2026-12-25-implementation-motion-tokens.md`. The strongest: nothing kept a value of `constant` out of `still`, where it would take back what a medium gives; `TestEachMotionStandsInItsOwnFile` does now. No critic brought evidence against the order.

## Consequences

- Two-way until 1.0.0: a revert gives the old order back. The user has yet to confirm it before 1.0.0.
- The day a medium moves, the tests that hold today's media still stop it (tried on a slide): `TestEachFileHoldsItsOwnKind`, `TestTokensAreTheSignedOnes`, and those that read Evidence as still on each medium. That work changes them; `TestLessMotionHoldsOnAMediumThatMoves` stays.

## Revisit when

- A medium moves by itself, as a video.
