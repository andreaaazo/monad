<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0060. Less motion is a choice of the tokens, beside theme and context

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- Its number was 0041, then 0046, until 2026-12-24, when it met the default branch: the design and the review of the change mark role call it 0046, and the other reports of the motion 0041.
- ADR 0055 asks that with less motion the movement goes and a short fade stays. Its values had no place: `.ai-docs/reports/systems/2026-12-24-motion-foundations.md`, corrected after its crit by `.ai-docs/reports/systems/2026-12-24-motion-foundations-2.md`.
- The tokens have two choices, `theme` and `context` (ADR 0025), as modifiers of the DTCG Resolver.

## Drivers

1. Accessible by default, from principle 21: no platform may forget it.
2. One source, from principles 9 and 12.
3. Few names to publish, from principle 10.

## Options

| Option | No platform forgets it | One source | Names published |
| --- | --- | --- | --- |
| Status quo: nothing set | no | no | none |
| A third choice, `motion`: `full` or `reduced` (chosen) | in part: the values are in the data each one reads, and each writes one rule, below | yes | one choice, two values |
| A rule in the CSS alone | no: each other platform writes it again | no | none |

## Decision

- Chosen: the third choice, `full` by default, last in the order, so it wins over the context (the user decided on 2026-12-24).
- `reduced` takes the values of Evidence, *still*: lines start where they rest, a line that stays fades in 100 ms by `motion.fade`, what arrives and what leaves are a cut of 0 ms and the words say where (the user decided on the crit), the signature lasts 0 ms, which means its last frame. So there is one still dose, for two reasons.
- The default is only of the data: a page always follows the setting of the system, with no switch of our own (ADR 0055).
- Why it wins: drivers 1 and 2. It loses on driver 3 by one choice: accepted.
- Details: `.ai-docs/topics/design/motion.md`, "The tokens".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | a page would move for who asked it not to | never |
| A rule in the CSS alone | drivers 1 and 2 | no test of the tokens would see it | the web were the only platform for good |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A section of Brand inside a page keeps its motion | less motion is the last layer of the CSS, on every context | 20,646 values of the trial in 666 cases of pages and sections, against a table written by hand, 0 faults |
| `still` and Evidence have to differ one day | a file of its own for one of the two | the test that holds them equal would fail, and say so |

## Confirmation

- The signed table of `tokens/`, in the 12 combinations of context, theme and motion, from the increment that brings the motion tokens. Until then only the trial.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-motion-foundations.md`: ready with fixes. The strongest: "the data alone carries the dose" was false (finding 7). With the rule of "Consequences" taken out, the lines travel with less motion, and the check of the trial did not see it. Accepted: this ADR now claims the data and one rule, and each platform owes a test of the rule. Since `arrive` lasts 0 ms in *still*, the data stop the movement alone; what the rule still gives is the fade of the lines that stay, and its check fails without it.

## Consequences

- One-way door: the name of the choice, its values and its default.
- The code asks neither the context nor the setting: where the start is the rest, a line that stays fades in and a line that passes is not drawn; anywhere else both travel. Each platform tests that rule.
- When the setting changes, what runs goes to its last frame: the one time the code listens to the setting.

## Revisit when

- WCAG 3 asks for a step between full and reduced.
