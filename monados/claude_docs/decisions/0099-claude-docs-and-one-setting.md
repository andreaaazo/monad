<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0099. What Claude knows of monados lives in `claude_docs/`, kept by Claude alone, read from wide to narrow, with one setting of Claude Code that opens the coordinator (supersedes 0086)

- Status: Superseded by 0103
- Supersedes: 0086
- Date: 2026-12-16
- Area: `claude_docs`
- Decided by: user

## Context

ADR 0086 kept every setting and hook of Claude Code out of monados (the user decided).
On 2026-12-16 the user asked that `claude`, opened in `monados/`, start the coordinator
of ADR 0100, so that the session the user talks to delegates to the skills and stays
free. Claude Code makes an agent the main session only through the `agent` setting or
the `--agent` flag ("Use an agent as the main session", `sub-agents.md`, read on
2026-12-16). The analysis: `claude_docs/reports/studies/2026-12-16-coordinator-and-lanes.md`.
This ADR restates what 0086 decided, its rejected options included, and changes only
the rule on settings.

## Drivers

1. `claude` opens the coordinator, with nothing for the user to remember, from the
   request of the user and principle 14: the habit of the user is the interface.
2. Essential only, from principle 10 and ADR 0086: no setting beyond what the
   coordinator needs, so the reasons that kept settings out still hold for every other.
3. Shared and reproducible, from "Reproducible" of `README.md` and principle 12: the
   same `claude` on every checkout and every clone, from the repo, not from the machine.

Constraint of the user: no hooks, and no check of `claude_docs/` in `task check` or CI
(ADR 0086).

## Options

| Option | `claude` opens the coordinator | Essential only | Shared and reproducible |
| --- | --- | --- | --- |
| Status quo, ADR 0086: no setting | no: `claude --agent lead` by hand each time (verified, `cli-reference.md`) | nothing added | the flag is in the head of the user |
| An alias of the shell, `claude` as `claude --agent lead` | yes, on the PC of the alias, and in every folder, monados or not (inferred) | nothing in the repo, a line in the profile of the user | no: outside the repo, and the zsh of the user is not in monados |
| `.claude/settings.local.json` with the key `agent` | yes, but read at the root of the repo, and in a worktree at the root of the main checkout (`settings.md`, "Where Claude Code keeps the local file in a git repository", read on 2026-12-16), so for every session of the repo, `tools/` included | one key | no: kept out of git, so absent from a new clone or another machine |
| `.claude/settings.json` of `monados/` with the one key `agent`, checked by `claude_docs/checks` | yes, in every session started in `monados/` (`settings.md`; reproduced on 2026-12-16: `claude --bg` there opened `@lead`) | one key, and a check that fails on any other | yes: in git, and a lane overrides it with `--agent lane` (`cli-reference.md`; reproduced the same day) |

## Decision

- Chosen: `.claude/settings.json` of `monados/` with the one key `agent`, checked by
  `claude_docs/checks`.
- Why it wins: it is the only option where `claude` opens the coordinator in every
  checkout and clone of monados, and only there, with nothing to remember; it adds one
  key, which `claude_docs/checks` keeps alone. It loses on the purity of 0086, a monados
  with no setting at all, which the user accepted for the coordinator.
- What ADR 0086 decided, and stays:
  - What Claude knows of monados is one `monados/CLAUDE.md`, with what every session
    needs, and `claude_docs/`, inside `monados/` (the user decided). No other
    `CLAUDE.md`, no hooks, no check of the folder in `task check` or CI (the user
    decided).
  - Claude writes, orders and checks `claude_docs/` alone, and the user does not edit it
    (the user decided). It splits, moves, merges and deletes docs as the folder grows.
  - `code/` holds each path as it is today, `topics/` what no path owns, `skills.md` the
    skills, `critique.md` the critic, `decisions/` the ADRs in one register that only
    grows, `reports/` the photos of the analyses, `evals/` the seeded faults,
    `templates/` the shape of a new doc, slice or ADR.
  - Claude reads from wide to narrow and stops when it knows enough: `CLAUDE.md`,
    `overview.md`, `principles.md`, the doc of the path, the ADRs in force of its area
    and of the areas above it, then the code. A doc in line with its code is trusted.
  - `claude_docs/checks` runs the checks; Claude runs it at the first task of a session
    and before it ends a turn that wrote here, and fixes what it prints. With
    `--decisions AREA` it lists the ADRs in force of an area, with `--open-points` the
    open points of every doc.
  - An ADR only for a decision with real alternatives that the user took, or that is
    costly to undo; any other choice goes into the doc of its path with its reason.
    When the ADRs in force of one subject grow, Claude merges them into one ADR that
    supersedes them.
  - An ADR on `main` never moves and is never renamed; only its status line and its
    `Details:` line change. The paths in its text are of its date, so the check of the
    paths named leaves out the ADRs, and checks the `Details:` line of each ADR in
    force. An ADR of a lane is a draft until it merges, as "The register" of
    `claude_docs/README.md` says.
- What changes:
  - One setting of Claude Code: `monados/.claude/settings.json` holds the key `agent`,
    set to `lead`, and nothing else (the user decided). `claude_docs/checks` fails on
    any other content, on a missing agent `lead` or `lane`, and on an `initialPrompt` of
    `lead` that names no skill. The file carries no SPDX header, since JSON has no
    comment: the root `REUSE.toml` annotates it.
- The skills, the coordinator and the lanes: ADR 0100.
- Details: `claude_docs/README.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | `claude` opens the coordinator | the user asked for it on 2026-12-16 | the user went back to starting each skill by hand |
| An alias of the shell | shared and reproducible | the profile of the user is outside the repo, and another machine would not have it | the coordinator were wanted on one PC only |
| `.claude/settings.local.json` | shared and reproducible, and scope | kept out of git; read at the root of the repo, so a session in `tools/` would open the coordinator too (`settings.md`) | the coordinator were wanted for the whole monorepo, on one machine |
| Permissions or hooks of Claude Code (ADR 0086) | essential only | not wanted by the user (ADR 0086); the coordinator needs neither | the user asked for one |
| A check of `claude_docs/` in `task check` or CI (ADR 0086) | a constraint of the user | not wanted by the user (ADR 0086) | the user asked for it |
| One `CLAUDE.md` with everything (ADR 0086) | context in every session | 3114 lines, more than 15 times the advised size, and less adherence (ADR 0086) | Claude Code read a long file as well as a short one |
| A diary of the work (ADR 0086) | single source of truth | it repeats `git log` and the ADRs (the user decided, ADR 0086) | the user asked for one |
| A `CLAUDE.md` in each slice, `.claude/rules/`, `@` imports, or docs outside `monados/` (ADR 0086) | one place | the user wants one place; an import loads whole and saves nothing (ADR 0086) | an import loaded only what a task reads |
| A folder per area with its own register (ADR 0086) | one register | 30 registers, most of one line, and the numbers ambiguous (ADR 0086) | the ADRs of one area grew past one register |
| The user reviews each change to the folder (ADR 0086) | a constraint of the user | not wanted by the user (ADR 0086) | the user asked for it |
| An ADR for every choice (ADR 0086) | essential only | 19 ADRs in one area in 7 days, most of them choices a doc holds as well (ADR 0086) | a doc could not hold the reason of a choice |
| Moving the superseded ADRs to an archive folder (ADR 0086) | stable links | an ADR never moves: its links and its register line would break (ADR 0086) | the register no longer linked the files |
| A backlog file of the open points (ADR 0086) | single source of truth | a second place for each one (principle 9); `--open-points` lists them (ADR 0086) | the open points needed an order the docs cannot give |
| The checks as Bash in the README (ADR 0086) | linted code | 44 lines to copy by hand, and no linter reads them (ADR 0086) | never: a script is linted, a copy is not |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The settings file grows, and the reasons of 0086 are lost one key at a time | one key, and a check | `claude_docs/checks` fails on a `.claude/settings.json` that holds anything but the key `agent` set to `lead`, or that is missing, proven on planted faults on 2026-12-16 |
| A lane reads the setting and starts a second coordinator | every lane is started with `--agent lane`, which overrides the setting | `cli-reference.md`, `--agent`; reproduced on 2026-12-16: the lane opened as `@lane` (the study, section 7) |
| The agent `lead` or `lane` is missing or renamed, or `lead` names a skill that no longer exists, and `claude` fails to open the coordinator | the setting and the agents change together | `claude_docs/checks` fails on a missing agent and on an `initialPrompt` that names no skill, proven on planted faults on 2026-12-16 |
| A second coordinator opens: `claude` in another terminal, `claude --bg`, or a prompt of agent view in `monados/` | the coordinator tells the user when it sees another session in `monados/` of the main checkout | `agent-view.md`, "Dispatch defaults", read on 2026-12-16; none by the checks: a hope, read on the board |

## Confirmation

- `claude_docs/checks`: the content of `.claude/settings.json`, the agents `lead` and
  `lane`, and the skill of the `initialPrompt` of `lead`.

## Critique

- `claude_docs/reports/studies/2026-12-16-coordinator-and-lanes.md`, "Independent
  critique": 19 findings. The strongest for this ADR: it restated the decisions of 0086
  but dropped its rejected options, user choices among them, so they were no longer in
  force; accepted, and carried above. It also judged `.claude/settings.local.json` on a
  wrong fact, absent from a lane, where Claude Code reads it at the root of the main
  checkout; accepted, and its cells rewritten.

## Consequences

- `claude` in `monados/` opens the coordinator; `claude --agent lane` opens a plain
  session, in a lane or anywhere in monados.
- A setting the user wants for one machine goes into the settings of the user, never
  into this file.

## Revisit when

- Claude Code offers a way to name the agent of a session outside the settings, such as
  a field of `CLAUDE.md`.
