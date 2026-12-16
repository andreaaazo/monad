<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0081. A new skill is named after the job it would hold in a company, and the skills of before keep their names

- Status: Superseded by 0088
- Date: 2026-12-16
- Area: `claude_docs`
- Decided by: user

## Context

With the two roles of ADR 0077, the user asked that a skill be named after the job it
would hold in a large company, as `devops-analizza` is, and then that the skills of
before keep their Italian names.

## Decision

- A new skill is named `<job>-<verb>`: the English title of the job, then the Italian
  verb of what it does, as `devops-analizza` (the user decided): `/security-analizza`
  for the security engineer, `/sre-indaga` for the site reliability engineer.
- The skills of before keep their names: `/progetta`, `/implementa`, `/revisiona`,
  `/consegna`, `/spiega`, `/devops-analizza`, `/devops-implementa` (the user decided).
- Details: `claude_docs/README.md`.

## Rejected

| Option | Why not |
| --- | --- |
| Every skill renamed after its job: `architect-progetta`, `engineer-implementa`, `reviewer-revisiona`, `release-consegna`, `mentor-spiega` | the user chose it first, then kept the names in use |
| Italian titles of the jobs, such as `sicurezza-analizza` | the user chose the English titles |
| The acronyms of a company, such as `swe` or `releng` | the user chose the plain titles |

## Consequences

- A later role follows the same rule: a performance engineer would be
  `/performance-analizza`.
