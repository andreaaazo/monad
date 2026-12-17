<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0068. An ADR names the paths of its date: only its `Details:` line follows its doc

- Status: Superseded by 0086
- Date: 2026-12-16
- Area: `claude_docs`
- Decided by: Claude

## Context

The "Checks" printed every path of monados that a doc of `claude_docs/` names and that
is not there, ADRs included. An ADR never changes but for its status, so a path it
names that later moves would stay a fault for ever. On 2026-12-16 ADR 0064, superseded
by 0066, and its line in the register named `claude_docs/audits/`, which never came to
exist. The same holds for every path an old ADR names.

## Decision

- The check of the paths named leaves out `claude_docs/decisions/`, as it leaves out
  `claude_docs/reports/`: both are photos of their date.
- The `Details:` line of each accepted ADR is checked on its own: it points to a doc of
  today, and it follows its doc when the doc moves, as the status line changes.
- Details: `claude_docs/README.md`.

## Rejected

| Option | Why not |
| --- | --- |
| Rewrite the paths of an old ADR when they move | an ADR records what was decided at its date, and the register lines never change |
| Leave out only the paths that are known to be gone | a list kept by hand, that grows with every move |
| Check no path of an ADR at all | an accepted ADR would point its reader to a doc that is gone |

## Consequences

- A path in the text of an ADR may name what no longer exists: the doc of its area says
  what is there today.
