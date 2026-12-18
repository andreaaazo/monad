<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Decisions

The register of the ADRs of the project: one line for each, in the order they were
written. A line is only ever added, never changed: the status of an ADR is in its file,
and a new decision that replaces an old one says so in its own line. Read from the top,
this is the history of the project.

| ADR | Date | Area | Decision |
| --- | --- | --- | --- |
| [0001](0001-adopt-the-harness.md) | 2026-12-18 | `claude_docs` | What Claude knows of the project lives in `CLAUDE.md` and `claude_docs/`, kept by Claude alone, and the skills act as the roles of an engineering company, hold their bar, and get the critique their risk asks for |
| [0002](0002-nothing-outside-the-harness-points-to-claude-docs.md) | 2026-12-18 | `claude_docs` | Nothing outside `CLAUDE.md`, `.claude/` and `claude_docs/` names or points to `claude_docs/` or what it holds, and a change inside it is described by what changes; words only, from today |
