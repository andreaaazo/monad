<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0065. Every skill reads its sources at their origin, as `claude_docs/sources.md` says (supersedes 0063)

- Status: Superseded by 0089
- Supersedes: 0063
- Date: 2026-12-16
- Area: `claude_docs`
- Decided by: user

## Context

ADR 0063 bound the two DevOps skills to `gh`, and its method lived in
`/devops-analizza` only. The user then asked every skill to follow the structure and
the principles of the DevOps skills (ADR 0067). The other skills read the pinned
nixpkgs, and the sources of the programs it packages, and many of those are not on
GitHub: PipeWire 1.6.11, in the pinned nixpkgs, comes from `gitlab.freedesktop.org`.

## Decision

- One method, in `claude_docs/sources.md`, for every skill (the user decided): at the
  origin and at the version the repo pins, only the lines needed, read only, and every
  claim with its source.
- The pinned nixpkgs is read on the PC with `nix eval` and `grep`, GitHub through `gh`,
  and another forge through `curl` on the raw file of the tag. Each command was tried
  on 2026-12-16.
- Every skill removes `Agent` and `WebFetch` while it runs (`disallowed-tools`).
  `WebSearch` only finds where a source lives, and reaches the few sources a skill
  names as only on the web: for `/devops-analizza`, the GitHub changelog and
  NIST SP 800-218.
- Details: `claude_docs/sources.md`.

## Rejected

| Option | Why not |
| --- | --- |
| The method written again in each skill | the copies would drift apart (principle 9) |
| `WebFetch` for the forges that are not GitHub | it returns the summary of a model, while `curl` on the raw file returns the lines themselves |
| The GitHub MCP server, and subagents that read the web | as in ADR 0063: a token and a `.mcp.json` for the same API, a whole file in the context, and tens of thousands of tokens for each read |

## Consequences

- Each skill reads `claude_docs/sources.md` before its first source.
- A source no forge serves raw stays "not verified", with the page `WebSearch` found.
