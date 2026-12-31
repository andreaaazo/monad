<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0187. Renovate alone says what has a newer release

- Status: Accepted
- Date: 2026-12-31
- Area: `scripts`, `ci`
- Decided by: user

## Context

- `task outdated` listed the pinned tools and the inputs of each `flake.lock` with a newer release: seven scripts, 1,010 lines, six
  of them copies that ADR 0111 holds equal, and no CI job ran it.
- Renovate reads the same `mise.toml` and `flake.nix`, at each of its hourly runs, and proposes each update by itself.
- The user decided, 2026-12-31: the command goes. This wins on `outdated` in ADRs 0111 and 0174. Two-way door.

## Drivers

1. One source for a fact, from principle 9.
2. Nothing without a present use, from principle 10.
3. What is late is seen, from principle 14.

## Options

| Option | Driver 1 | Driver 2 | Driver 3 |
| --- | --- | --- | --- |
| Status quo | two, and the command shows a release that Renovate still holds for 7 days | 1,010 lines that no other task and no job calls | yes, when somebody runs it |
| A. Renovate alone | one | nothing to keep | yes: the Dependency Dashboard, issue #5, lists what waits and why |
| B. One script for every module | two | about 150 lines | as the status quo |

## Decision

- Chosen: A, on 1 and 2.
- By hand, for the tools alone: `mise -C <module> outdated --bump`. For the inputs of a `flake.lock` no command is left.
- Details: `claude_docs/topics/ci/renovate.md`, `claude_docs/code/scripts.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1, 2 | `wc -l`; no workflow names it | Renovate were gone |
| B | 1 | the same list | the same |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Renovate stops, and nobody sees it | its red opens an issue; a run that never starts is not red | `claude_docs/topics/ci/alerts.md`; a hope for the second |
| A pin that no manager of Renovate reads | none new: the command read the same files | the "Detected Dependencies" of issue #5 name each of them |

## Confirmation

- `../tools/maps` holds the two copies left; nothing stops a new `outdated`, which only this ADR refuses.

## Critique

- Strongest objection: "by hand it stays one command" was true of the tools of mise alone, not of the inputs of a flake (minor).
  Fixed above.
