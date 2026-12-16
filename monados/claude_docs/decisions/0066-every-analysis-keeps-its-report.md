<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0066. Every analysis keeps its report in `claude_docs/reports/`, as a photo of its date (supersedes 0064)

- Status: Superseded by 0078
- Supersedes: 0064
- Date: 2026-12-16
- Area: `claude_docs`
- Decided by: user

## Context

ADR 0064 kept the reports of `/devops-analizza` in `claude_docs/audits/`. The user holds
that `/progetta` and `/revisiona` are analyses too, and wants their reports kept in the
same way. Claude had proposed to keep a design only until it was implemented, since its
ADR and the doc of its path then keep what it decided. The user chose to keep each one:
a report holds every option weighed, with its sources and its date, which an ADR only
sums up.

## Decision

- Each analysis writes its whole report in
  `claude_docs/reports/<kind>/YYYY-MM-DD-<subject>.md`, of the kind `devops`
  (`/devops-analizza`), `designs` (`/progetta`) or `reviews` (`/revisiona`) (the user
  decided).
- A report is a photo of its date: never rewritten, moved or renamed. It is in English,
  as the rest of the repo, and its skill answers the user in Italian. A design the user
  changes in the conversation gets a new report.
- A report is not a source of the facts of today. The latest of a subject is the
  baseline of the next analysis, and what `/implementa` and `/devops-implementa` read
  in a new session.
- The "Checks" leave reports out of the limit of lines and of the paths named, and
  still ask for the SPDX header.
- Details: `claude_docs/README.md`.

## Rejected

| Option | Why not |
| --- | --- |
| `claude_docs/audits/`, as in ADR 0064 | an audit is one kind of analysis, and a design is not an audit |
| A design kept only until it is implemented | Claude proposed it; the user keeps every analysis, with all it weighed |
| A report of `/implementa`, `/consegna` or `/spiega` | they change the repo or explain it: what they leave is code, docs, ADRs or a pull request, and what they learn goes into the docs |
| `docs/` of monados, or a file outside the repo | as in ADR 0064: generated pages only, or lost with the session |

## Consequences

- `claude_docs/reports/` grows by one file each analysis, and is never pruned.
- An old report names paths and facts that may have moved: each is verified again
  before use, and the "Checks" do not read reports.
