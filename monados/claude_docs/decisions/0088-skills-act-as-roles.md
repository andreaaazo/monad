<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0088. Every skill acts as a role of a large engineering company, holds its bar, and learns what it missed (supersedes 0067, 0077, 0079, 0080, 0081, 0082, 0083)

- Status: Superseded by 0089
- Supersedes: 0067, 0077, 0079, 0080, 0081, 0082, 0083
- Date: 2026-12-16
- Area: `claude_docs`
- Decided by: Claude, approved by user

## Context

The user asked for skills that act as the best engineers of a large company and apply
the code as their own. Seven ADRs of one day held their structure, roles, bar, names and
flow, and the skills had no doc. The analysis:
`claude_docs/reports/studies/2026-12-16-skills-and-claude-docs.md`. This ADR merges them;
each choice of the user keeps its mark.

## Decision

- Every skill follows one structure (the user decided): `disable-model-invocation:
  true`, `disallowed-tools: Agent WebFetch` (ADR 0065), a role and its bar, the same
  precedence (a choice of the user, the principles, the best practice), and no option an
  ADR rejected unless its context changed.
- The roles: `/progetta` architect, `/revisiona` reviewer, also of a design before it is
  written, `/implementa` the owner of the code for every report of monados, `/consegna`
  release engineer, `/spiega`, `/devops-analizza` and `/devops-implementa` for the
  CI/CD, `/security-analizza` for the machines, `/sre-indaga` for one failure. Each names
  the other where a finding belongs.
- The bar is a file of the role that owns it: the checklist of `/revisiona`, read by
  the others; the metrics of `/devops-analizza`; the surface of `/security-analizza`. A
  skill that writes proves each new test by seeing it fail, and reviews its own diff.
  An analysis models the threats before the controls, weighs five proposals in full,
  sets `effort: xhigh`, and reads the date and `HEAD` from the shell.
- A new skill is named `<job>-<verb>`, the English title of its job and the Italian
  verb; the skills of before keep their names (the user decided).
- A skill is added, or its structure changed, only when the user asks for it (the user
  decided). A skill learns what it missed (the user decided): a fault it should have
  found, and the user found, goes into its bar in the same turn.
- Details: `claude_docs/skills.md`.

## Rejected

| Option | Why not |
| --- | --- |
| A stronger persona in words | words do not change what a skill checks; a bar, a proof and a review do |
| One skill with modes | the user starts each step by name |
| A copy of the checklist or of the method of the sources in each skill | the copies would drift (principle 9) |
| An implementing skill for each role | the rules of the repo in several copies; only the CI/CD has rules of its own |
| A product manager, a separate QA, a release manager, a technical writer, FinOps | the one maintainer, `/revisiona`, `/consegna`, `claude_docs/` and free runners already hold them |
| A performance engineer now | no present use before "Tailored Build" (principle 10) |
| Subagents for the dimensions of an audit | ADR 0065: tens of thousands of tokens for each |
| `effort: max` | kept for when the user asks for it |
| Every skill renamed after its job, Italian titles, or acronyms | the user chose otherwise |
| A design review enforced on every design | the user starts each skill, and a small design does not need one |
| A miss kept out of the skill until the user asks | the next run would miss it again |

## Consequences

- An analysis costs more time and tokens per run.
- The skills are tested only by running them: none had run on 2026-12-16.
- A change that keeps the structure of a skill goes into `claude_docs/skills.md` and the
  skill, with no ADR.
