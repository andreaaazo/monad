<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0002. Nothing outside `CLAUDE.md`, `.claude/` and `claude_docs/` names or points to `claude_docs/`

- Status: Accepted
- Date: 2026-12-18
- Area: `claude_docs`
- Decided by: user

## Context

- On 2026-12-18 the user decided that nothing refers to the docs of `claude_docs/`,
  directly or indirectly: not the code, a commit message or a pull request.
- What pointed to them that day (`gh pr view`, `git log origin/main`, `git grep`):
  - the titles or bodies of the pull requests #98, #99, #100, #103, #108 and #109; 7 of
    the 12 docs that #98, #99, #100 and #103 named by path no longer exist;
  - the headers of two commits of `main`: `30b2e4b` (#98, "the claude docs") and `cc6573a`
    (#108, "the docs of each path");
  - `../README.md` (lines 63, 83, 90, 112) and `../CONTRIBUTING.md` (line 342), which send
    the reader to `CLAUDE.md` for the architecture, the decisions and three workarounds,
    all of which live in `claude_docs/` since #108.
  - No tracked file outside `CLAUDE.md`, `.claude/` and `claude_docs/` names the folder
    itself.

## Drivers

1. Single source of truth (principle 9): a pointer from outside is a second record of
   where a fact lives, and goes stale with no check, as 7 of 12 did.
2. An explanation lives where it is checked or read (principle 7): a pointer sends the
   reader elsewhere.
3. Fail loud (principle 11): a rule that no check holds fails in silence.

Constraints of the user, 2026-12-18: the rule itself, for the code, the commits and the
pull requests; a rule without a check for it; the past titles, bodies and commits left as
they are.

## Options

| Option | One source | Read where it is read | Fail loud |
| --- | --- | --- | --- |
| Status quo: pointers allowed | the 7 stale paths of #98 to #103 (sure) | the reader must open the docs (sure) | nothing to fail |
| The rule, words only, from today | no new pointer, if each session keeps it (a hope) | the reason stated in the place itself (sure) | none: a miss is silent (sure) |
| The rule and a check of the commit headers and the title of a pull request, which CI already reads (`../.github/workflows/ci.yml`, job Commits) | held for every author (sure for those two) | as the rule | loud for those two; the body of a pull request unchecked (sure) |
| The rule, and the past titles and bodies rewritten on GitHub | as the rule, and no old pointer left on GitHub | as the rule | as the rule |

## Decision

- Chosen: the rule, words only, from today (the user decided).
  - Nothing outside `CLAUDE.md`, `.claude/` and `claude_docs/` names or points to
    `claude_docs/` or what it holds, directly or not: no path, ADR, report, name of a doc,
    or sentence that sends the reader there. That covers the code, its comments,
    directives, usage texts, messages and descriptions, the commit messages, the branches,
    the tags, the titles, bodies and comments of a pull request, the issues, the release
    notes, `../README.md` and `../CONTRIBUTING.md`.
  - `CLAUDE.md` and `.claude/` are exempt: they read `claude_docs/` by design (ADR 0001);
    the user confirmed it.
  - A change inside `claude_docs/` is described by what changes, never by the folder, the
    number of an ADR or the name of a doc (the user decided); the paths show in its diff.
  - The pointers of `../README.md` and `../CONTRIBUTING.md` are removed (the user decided);
    the past titles, bodies and commits stay (the user decided).
- Why it wins: it alone keeps both the single source and the explanation in its place with
  nothing to keep in line. It loses on fail loud to the check, by two of the four places a
  pointer can sit (the commit headers and the title); accepted by the user, since that
  check would have to name `claude_docs` in its own pattern.
- Details: `CLAUDE.md`, "How to work here".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | one source | 7 of the 12 paths #98 to #103 named are gone | the docs were a published interface |
| The check | the constraint of the user | its pattern names `claude_docs`, and `30b2e4b` fails a lint of the whole history unless it starts after it | the user granted that one exception and a start after `30b2e4b` |
| The past rewritten | the constraint of the user | the headers of `main` cannot change, so the history keeps two pointers anyway | the user asked for it |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A session copies a path from a report into the body of a pull request | the rule in `CLAUDE.md`, loaded by every session started in `monados/` | a hope, accepted by the user |
| A session started at the root of the monorepo never loads `CLAUDE.md` before it writes a commit or a pull request; another `CLAUDE.md` is excluded by ADR 0001 | none | a hope; how Claude Code loads a `CLAUDE.md` of a subfolder was not read at its source |

## Confirmation

- None: any check would itself name `claude_docs`, and the user chose words only.

## Critique

- `claude_docs/reports/studies/2026-12-18-nothing-points-to-claude-docs.md`. The strongest
  objection: the first text said the commits of `main` named none of these docs, false for
  `30b2e4b` and `cc6573a`; accepted, and the Context rewritten.

## Consequences

- `../README.md` and `../CONTRIBUTING.md` lose their pointers, by a change of the user.
- Two headers of `main` and six past pull requests keep theirs.

## Revisit when

- The user changes it.
