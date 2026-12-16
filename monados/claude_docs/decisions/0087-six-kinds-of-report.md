<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0087. Every analysis keeps its report in `claude_docs/reports/`, of six kinds, studies included (supersedes 0078)

- Status: Superseded by 0098
- Supersedes: 0078
- Date: 2026-12-16
- Area: `claude_docs`
- Decided by: Claude, approved by user

## Context

The five kinds of ADR 0078 kept the analyses of the skills. An analysis asked in a
conversation, outside any skill, was lost at the end of the session, or copied into the
Context of an ADR, which grew long. The analysis:
`claude_docs/reports/studies/2026-12-16-skills-and-claude-docs.md`.

## Decision

- Each analysis writes its whole report in
  `claude_docs/reports/<kind>/YYYY-MM-DD-<subject>.md`, of the kind `devops`
  (`/devops-analizza`), `designs` (`/progetta`), `reviews` (`/revisiona`), `security`
  (`/security-analizza`), `incidents` (`/sre-indaga`) or `studies`.
- A study is an analysis outside the skills, kept when the user asks for it, or when it
  leads to an ADR, whose Context then links it in one line.
- The subject of a review is the path or slice, `pr-<number>`, the branch,
  `design-<subject>` for a design, or `changes` for the uncommitted ones.
- A report is a photo of its date (the user decided): it names the commit of `HEAD` it
  read, and is never rewritten, moved or renamed. It is in English, and its skill
  answers in Italian. The latest of a subject is the baseline of the next analysis and
  what the implementing skills read. The checks leave reports out of the limits and of
  the paths named, and still ask for the SPDX header.
- Details: `claude_docs/README.md`.

## Rejected

| Option | Why not |
| --- | --- |
| An analysis only in the Context of its ADR | the ADR grows long, and an analysis with no ADR is lost |
| Every analysis of a conversation kept | most answer one question, and the folder would fill with what nobody reads again |
| One kind for every analysis | the baseline of an analysis is the latest report of its own kind |
| An incident only in the docs of its paths | a postmortem keeps the timeline and the hypotheses tested |

## Consequences

- `claude_docs/reports/` has up to six folders, each made by its first report.
