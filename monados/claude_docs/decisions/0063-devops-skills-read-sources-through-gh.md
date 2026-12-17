<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0063. The DevOps skills read their sources through `gh`, never through subagents

- Status: Superseded by 0065
- Date: 2026-12-16
- Area: `claude_docs`
- Decided by: user

## Context

`/devops-analizza` read the current best practice on the web, and could hand it to
subagents. Two web reads through subagents cost 60,082 and 96,252 tokens on 2026-12-16.
The sources it needs are on GitHub, at their origin: the docs of GitHub (`github/docs`,
the source of docs.github.com), the runner images and their announcements, each action
and tool the repo uses, SLSA, OpenSSF Scorecard, Renovate, mise, Task, and DORA
(`dora-team/dora.dev`). `gh` is installed and logged in on the PC of the user. Read with
`gh` and filtered, the rule on pinning actions entered the context as 233 bytes, out of
the 37,280 of its page. The user wants the skills bound to one documented source of the
docs, with no tokens spent on subagents.

## Decision

- `/devops-analizza` and `/devops-implementa` read every source on GitHub through `gh`,
  read only, and print only the lines they need. What the repo pins is read at its
  pinned commit, and at its latest release (the user decided).
- Their frontmatter removes `Agent` and `WebFetch` while they run (`disallowed-tools`).
- `WebSearch` stays for the only two sources not on GitHub: the GitHub changelog and
  NIST SP 800-218 (SSDF).
- The commands and the place of each source are in the "Sources" of
  `/devops-analizza`, which `/devops-implementa` follows.
- Details: `claude_docs/topics/ci.md`.

## Rejected

| Option | Why not |
| --- | --- |
| The GitHub MCP server | the same API as `gh`, but it needs a token to create and a `.mcp.json` the repo does not keep (ADR 0061), and it puts a whole file in the context; its read-only mode and its search of the docs of GitHub do not outweigh that |
| Reading the web through subagents | each read costs tens of thousands of tokens, and returns a summary instead of the source |
| Removing `WebSearch` too | the GitHub changelog, whose feed holds only its last 10 entries, and the SSDF are not on GitHub, and would go unread |
| An index of documentation kept by a third party | a copy, not the source, and one more service |

## Consequences

- An audit needs `gh` logged in: without it, `/devops-analizza` stops and says so.
- `gh` is logged in with the scope `repo`, so it could write: the skills keep it read
  only, and the permissions of Claude Code stay the guard.
- A source that moves on GitHub is found again with its tree; the table of the skill is
  updated when it does.
