<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0090. Every decision argues why it is the best choice, in one shape, and passes five gates

- Status: Accepted
- Date: 2026-12-16
- Area: `claude_docs`
- Decided by: Claude, approved by user

## Context

The user found that the decisions of the ADRs and of the reports did not say why the
choice was the best, why the others lost, or how its risks were mitigated, and asked for
gates that prove the choice right. The analysis:
`claude_docs/reports/studies/2026-12-16-critic-and-subagents.md`.

## Drivers

1. The reason visible and attackable, from "Verifiable" and "Rigorous" of `README.md`:
   a reader sees the criteria, the comparison and the evidence.
2. Checked by a machine where it can be, from principle 11: a missing part fails a
   check, not a reading.
3. The cost of writing, from principle 10: no section that says nothing.

## Options

| Option | Reason visible | Checked | Cost |
| --- | --- | --- | --- |
| Status quo: Context, Decision, Rejected in one line, Consequences | the choice, not why it wins; a rejection without evidence | the status and `Details:` only | low |
| MADR 4.0.0 in full, with a section of pros and cons for each option | complete (`adr/madr`, `template/adr-template.md`, verified) | its sections, by a check | high: a section for each option repeats the matrix |
| A compact shape after MADR: drivers, a matrix of options, why it wins, rejected with the driver it loses on, risks with proof, confirmation, critique | complete | its sections and the size of its tables, by a check; the substance, by the critic | medium |
| No shape: the critic alone judges each decision | depends on the critic | nothing by a machine | low |

## Decision

- Chosen: the compact shape, "An argued choice" of `claude_docs/README.md`, for every
  ADR from 0089 on and for every choice in a report; the template
  `claude_docs/templates/adr.md`.
- Why it wins: it shows what MADR shows, with one matrix in place of a section for each
  option, and a check reads its shape where the status quo and "no shape" give the
  check nothing. It costs more to write than the status quo, which is accepted because
  the reason is what the user asked for.
- The five gates: evidence and alternatives, held by the critic; the shape of the
  alternatives, the presence of a critique, the verdicts and evidence of each finding,
  the proof of each risk and the confirmation, held by `claude_docs/checks`; the
  one-way door, by principle 17.
- A critique not yet run is said, never hidden: the Critique of the ADR says `PENDING`
  and why, and `claude_docs/checks --open-points` lists it until a critic runs.
- An ADR before 0089 stays as it was written: it is a photo of its date.
- Details: `claude_docs/README.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | reason visible | the ADRs of 2026-12-16: a rejection in one line, no criterion, no evidence (study, part 3) | never, for a decision with real alternatives |
| MADR in full | cost | its section per option repeats each row of the matrix | a decision had options too different to compare in one matrix |
| No shape | checked | a script can read sections, not judgment | the critic were proven enough by the counts of its runs |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A section filled for the form, with nothing in it | the critic attacks the substance; an empty section, or one with "TBD", "TODO" or "FIXME", fails the check | `claude_docs/checks` on a planted ADR on 2026-12-16 |
| Too few options, to pass quickly | at least the status quo and two real ones, by a check that skips every separator row, `:-` included | the same check, on a planted table of fewer rows with `:-` separators |
| A risk kept with no proof, or a critique skipped | a check on the Proof cell of each risk, and on the Critique, which names its report or says `PENDING` | the same check, on a planted empty Proof and a Critique with neither |
| Decisions slow down | a choice without real alternatives goes into its doc, with no ADR (ADR 0086) | the rule of "When to write what" |

## Confirmation

- `claude_docs/checks` fails on an ADR from 0089 on that lacks a section of the shape,
  holds a placeholder, has fewer than three options or two rejected ones, a risk with
  no proof, or, once accepted, a Critique that neither names a report holding the
  critique nor says `PENDING`; proven on planted ADRs on 2026-12-16.

## Critique

- The critic ran on the change that made this ADR, as
  `claude_docs/reports/studies/2026-12-16-critic-and-subagents.md` keeps it. Its
  strongest objection here: the gates were shallower than this ADR said. `PENDING`
  passed, `:-` separators counted as options, "TBD" and an empty proof passed, and an
  escaped pipe broke the reading of a verdict. All fixed and proven on planted faults.
  It also asked for a "Proposed" status; it withdrew that after the rebuttal, since
  `PENDING` says it without a fourth status.

## Consequences

- An ADR is longer to write; it is read once by the critic before it is kept.
- The reports of `/progetta`, `/devops-analizza`, `/security-analizza` and `/sre-indaga`
  argue each choice in the same shape.
