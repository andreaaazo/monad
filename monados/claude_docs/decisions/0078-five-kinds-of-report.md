<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0078. Every analysis keeps its report in `claude_docs/reports/`, of five kinds (supersedes 0066)

- Status: Superseded by 0087
- Supersedes: 0066
- Date: 2026-12-16
- Area: `claude_docs`
- Decided by: Claude, approved by user

## Context

ADR 0066 kept the reports of three analyses. ADR 0077 adds two, and `/revisiona` now
reviews a pull request or a branch too, which have no path to name a report after.

## Decision

- Each analysis writes its whole report in
  `claude_docs/reports/<kind>/YYYY-MM-DD-<subject>.md`, of the kind `devops`
  (`/devops-analizza`), `designs` (`/progetta`), `reviews` (`/revisiona`), `security`
  (`/security-analizza`) or `incidents` (`/sre-indaga`).
- The subject of a review is the path or slice, `pr-<number>`, the branch, or `changes`
  for the uncommitted ones.
- The rest stays as ADR 0066 decided (the user decided): a report is a photo of its
  date, never rewritten, moved or renamed; it is in English, and its skill answers in
  Italian; the latest of a subject is the baseline of the next analysis and what the
  implementing skills read; the "Checks" leave reports out of the limit of lines and of
  the paths named, and still ask for the SPDX header.
- Details: `claude_docs/README.md`.

## Rejected

| Option | Why not |
| --- | --- |
| An incident only in the docs of its paths | a postmortem keeps the timeline and every hypothesis tested, which a doc of today does not; what it teaches still goes into the doc |
| One kind for every analysis | the baseline of an analysis is the latest report of its own kind |

## Consequences

- `claude_docs/reports/` has five folders, each created by the first analysis of its
  kind.
