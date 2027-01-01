<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0111. The scripts that the modules copy are held equal by a rule

- Status: Superseded by 0273
- Date: 2026-12-25
- Area: `scripts`, `ci`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- Each of the six modules with a `mise.toml` keeps its own `bootstrap`, `lock` and
  `outdated`, "so that it can be read and moved alone"
  (`../armorer/.ai-docs/code/scripts.md`): 1837 lines are pure copies.
- No check compared them, and `lock` of monados had 12 other lines, none needed.
- Analysis: `claude_docs/reports/devops/2026-12-25-schemas-copies-untested-scripts-and-the-long-run.md`, proposal 3.

## Drivers

1. One source of truth (principle 9): a fix in one copy reaches the others.
2. Essential (principle 10).
3. A module read and moved alone.

## Options

| Option | One source | Essential | Alone |
| --- | --- | --- | --- |
| Status quo | no check | nothing | yes |
| A. A rule that they are equal | a different line is red (run) | 40 lines | yes |
| B. One script that takes the folder | by construction | 2900 lines fewer, 4000 changed | no |

## Decision

- Chosen: A, in `../tools/maps/templates/modules.tmpl`. Each is, byte for byte, that of
  `../tools/checks/` when the module has a `flake.nix`, or else of `../tools/maps/`. No
  exception; `scripts/lock` of monados took that text.
- The three of the root differ, and stay out: they work on the root.
- Why it wins: a drift is red now, for 40 lines. It loses to B on 1 and 2: four pull requests
  past the limit of 1000 lines, for a drift that never hurt.
- Details: `claude_docs/topics/ci/checks.md`, "The maps".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | `lock` of monados | nobody changed them |
| B | driver 3, and its size | `wc -l` of the 21 files | all the copies had to change again |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A module needs a line of its own | the rule names it, with its reason | none yet |
| A new module copies an old text, or none | the rule reads each `mise.toml` git tracks | `test_docs.py` |
| A copy loses its mode, or is a link | none: only the bytes are compared | a hope |

## Confirmation

- `docs:check` of `../tools/maps/`, in `task check`; `test_docs.py` changes a line of each of
  the three, or takes it away, once in each module that copies.

## Critique

- Strongest objection: with one module exempted every test stayed green (minor). Accepted: a
  fault in each module that copies. The doc of Armorer still said that no check compares
  them (important): fixed.

## Consequences

- A change to one is made in all, in the same pull request.

## Revisit when

- The same change is made in every copy for the third time.
