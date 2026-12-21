<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Armorer overview

Armorer is the design system in the Monad monorepo (the user decided on
2026-12-19). Its scope and design characteristics live in `README.md`.

## Inputs and boundaries

| Input | Role today |
| --- | --- |
| Personal Brand → Main, in Figma | Defines the brand; read first through the Figma MCP, named without its link (ADR 0004). See `.ai-docs/topics/design.md` for the frame inventory and open points. |
| `../assets/` | Not read: its brand book and exports are old; the brand comes only from the Figma file (the user decided on 2026-12-19). |
| `.ai-docs/topics/design.md` | Scope of the shared system. Product applications come later. |
| `.ai-docs/topics/colour.md` | Checked transcription of the existing colour specification. |
| `.ai-docs/reports/studies/2026-12-19-design-system-references.md` | External precedents and questions to test. |

There is no import from Figma, dependency on monados, runtime, token generator,
deployment or release. No consumer has to change when these documents change.

## Checks

- The root `../.github/workflows/ci.yml` runs `task check` from `../Taskfile.yml`.
  It includes the repository licensing check and checks for other modules.
  There is no Armorer task in that file at commit `0571be449dd1`.
- For a documentation change, check relative links and every new file too.
  Git's ordinary diff omits untracked files. The licensing tool and its pin
  are in `.ai-docs/sources.md`.

## Open points

- In this checkout on 2026-12-19 the 23 directories in `.agents/skills/` were
  ordinary directories. A recursive diff matched `.claude/skills/`. The expected
  links in `.ai-docs/codex.md` need checking in the source checkout before editing
  skills. The local `.codex/config.toml` also configures the Figma MCP server.
- The initial harness has unfilled SPDX headers and MCP configuration files
  without licence metadata. Check them before delivery. No automated annotation
  was applied across the user's files.
