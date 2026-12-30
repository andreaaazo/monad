<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0178. An option is born only from a fact the PC cannot read, that makes it measurably better

- Status: Accepted
- Date: 2026-12-30
- Area: `claude_docs`
- Decided by: user, as the session `manager-sessioni-claude` reports it

## Context

- Principle 10 refuses an option with no present use, and nothing said when one is due.
- The user dictated the rule on 2026-12-30, as below, translated, and asked to give it its weight:
  it is what makes monadOS strong. Having read it, they set the purpose of the measure: "the
  important thing is that no option comes in and then proves useless".

## Decision

An option is born when monadOS lacks a piece of information that it cannot find out by itself and
that, once known, lets it configure the PC better: faster, more precise, lighter, by the design
characteristics and the principles. It enters only when all four hold:

1. Missing: the PC cannot read that information by itself; if it can, it is done automatically,
   with no option.
2. Useful: the answer really changes the configuration.
3. Measured: a trial shows the improvement, real and effective, with a number before and after;
   otherwise it is dropped. It tries the most common cases, not every possible answer.
4. Nothing more: no new program and no new feature.

- The model is `monad.disks.*.holds`. So are `bluetooth.mode` and `network.wifi`, which say a
  preference that the PC cannot know.
- It holds for what is new and for what exists already.
- It is written in three places: principle 19 of `claude_docs/principles.md`, whole, for every skill
  and critic; "It Asks Only What It Cannot Know" of `README.md`, for who reads the project; one line
  of "Configuration and composition" of `.claude/skills/revisiona/checklist.md`, which stops an
  option with no search or no number.

## Rejected

| Option | Loses on |
| --- | --- |
| A point of principle 10 | the user wants a principle of its own |
| This ADR alone | a skill reads the ADRs of its area only, so nothing would apply it |
| The principle with no line of the checklist | a review could take the author's word for the search and the number |
| A line in `/pm-definisci` and `/progetta` too | both judge by the principles already |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Principle 18 lets in a setting not measured, with its source | principle 19 says that on an option it wins | the text |
| The line stops an option with nothing to compare, as the switch of a slice or the disk to erase | it names only an option that tunes the machine by a person's answer | the text |

## Confirmation

- None that a machine runs: whether the PC can read a fact is a judgment. A critic holds it, where
  its skill reads the checklist.

## Critique

- "The README promises more than is done: only a workstation asks, and the benchmark compares whole
  layouts" (`modules/disks/benchmark/machines.nix`): accepted, it now says less. The two risks above
  are its findings too.

## Consequences

- `holds` stands as it is: "it cannot be measured whole, and that is fine: I measured only the most
  popular and common ones" (the user). Its number is that of `vms`; the other answers owe none.
- `bluetooth.mode` has no number (`claude_docs/code/benchmarks.md`). A spec judges the options of
  today, and the user chooses: this ADR removes none.
