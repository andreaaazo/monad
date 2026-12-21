<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0002. Nothing outside `CLAUDE.md`, `AGENTS.md`, `.claude/` and `.ai-docs/` names or points to `.ai-docs/`

- Status: Accepted
- Date: <YYYY-MM-DD>
- Area: `.ai-docs`
- Decided by: user

## Context

- The project adopts the harness with a rule of its owner: nothing refers to the docs of
  `.ai-docs/`, directly or indirectly, not the code, a commit message or a pull
  request. This ADR records it, so that it has its reason in the register from the first
  day.

## Drivers

1. Single source of truth (principle 9): a pointer from outside is a second record of
   where a fact lives, and goes stale with no check.
2. Fail loud (principle 11): a rule that no check holds fails in silence.

Constraints of the user: the rule itself, for the code, the commits and the pull requests;
a rule without a check for it.

## Options

| Option | One source | Fail loud |
| --- | --- | --- |
| Status quo: pointers allowed | each pointer is a second record of a path, stale once its doc moves or goes (inferred) | nothing to fail |
| The rule, words only | no new pointer, if each session keeps it (a hope) | none: a miss is silent (sure) |
| The rule and a check, in CI, of the commit headers and the title of a pull request | held for every author in those two places (sure) | loud for those two; the body of a pull request unchecked (sure) |

## Decision

- Chosen: the rule, words only (the user decided).
  - Nothing outside `CLAUDE.md`, `AGENTS.md`, `.claude/` and `.ai-docs/` names or points
    to `.ai-docs/` or what it holds, directly or not: no path, ADR, report, name of a doc,
    or sentence that sends the reader there. That covers the code, its comments,
    directives, usage texts, messages and descriptions, the commit messages, the branches,
    the tags, the titles, bodies and comments of a pull request, the issues, the release
    notes and the READMEs.
  - `CLAUDE.md`, `AGENTS.md` and `.claude/` are exempt: they read `.ai-docs/` by design
    (ADR 0001).
  - A change inside `.ai-docs/` is described by what changes, never by the folder, the
    number of an ADR or the name of a doc; the paths show in its diff.
- Why it wins: it alone keeps the single source with nothing to keep in line. It loses on
  fail loud to the check, in two of the places a pointer can sit (the commit headers and
  the title); accepted by the user, since that check would have to name `.ai-docs` in
  its own pattern.
- Details: `CLAUDE.md` and `AGENTS.md`, "How to work here".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | one source | a path named outside goes stale when its doc moves, and nothing says so | the docs were a published interface |
| The check | the constraint of the user | its own pattern names `.ai-docs` | the user granted that one exception |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A session copies a path from a report into the body of a pull request | the rule in `CLAUDE.md` and `AGENTS.md`, one of which every session started at the root of the project loads | a hope, accepted by the user |

## Confirmation

- None: any check would itself name `.ai-docs`, and the user chose words only.

## Critique

- `PENDING`: no critic read this ADR in the project yet.

## Consequences

- A commit, a pull request or a README explains a change by what it does, never by the
  doc that records it.

## Revisit when

- The user changes it.
