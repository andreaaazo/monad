<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of changes-7, 2026-12-19

- Skill: /implementa
- Commit read: `a721a69`, on the branch `docs/cut-contributing`, with the change of increment
  1, "Colours". Not part of it, from other sessions: `hosts/vader/host.nix`,
  `.claude/skills/consegna/SKILL.md`, `claude_docs/skills.md`, `claude_docs/topics/ci/checks.md`,
  `claude_docs/topics/ci/renovate.md`, `../armorer/`, and the commit `a721a69` itself.

## Agreed

- `claude_docs/reports/reviews/2026-12-19-changes-7.md`, findings 1 to 6, with the user's
  answer on finding 2. Level: full, as the review; `/revisiona` next.

## Points

All two-way doors: docs, a description and its page.

| # | Done | Files | Proof |
| --- | --- | --- | --- |
| 1 | yes: every bullet at 40 words or less, every file within its budget, counted whole | the three docs, ADRs 0014 and 0016 | `power.md` 1063 of 1100, `graphics.md` 758, `tests.md` 782, ADRs 574, 599, 549, 574, 498 |
| 2 | yes: short "Rejected" tables in `power.md` and `graphics.md`, and the rejected tools in `tests.md`; `power.md` under `- Budget: 1100 words (the user decided, 2026-12-19)` | the three docs | each row of the user's decisions back, each cell at 25 words or less |
| 3 | yes: "what one slice shows alone stays in `test:slice`", and the step of `amdgpu` in `test:host` since only it boots each host's own kernel | `tests.md` | the text of `HEAD` |
| 4 | yes: "The driver of AMD cards keeps ABM, which dims the backlight of a built-in panel at the cost of its colours, off" | `options.nix`, `docs/options.md` | docs check red on the old page (201), green after the docs task |
| 5 | yes: "drops it where hibernation is on or `cppc` is missing, while `vader` has hibernation and no `cppc`" | `graphics.md` | `hosts/vader/facter.json` |
| 6 | nothing to write: `../CONTRIBUTING.md` is committed in `a721a69`, not part of this change; `/consegna` leaves it out | none | `git show --stat a721a69` |

### The pull request against `main`

As `2026-12-19-implementation-changes-5.md`, with `-6`, the cut of
`2026-12-19-implementation-budgets-of-the-docs.md`, and the points above; the options of that
report's table are back in the docs.

## Mutation trial

None: no code changed.

## Surface

None.

## Rollout

As `2026-12-19-implementation-changes-5.md`.

## Checks

- On a copy of `a721a69` with the change: the unit tests exit 0, nix-unit 101/101; the fast
  checks exit 0 with the lint of YAML left out, which stops for want of the `uv` that `main`
  pins, on `main` alone too.

## Verified

- The counts of each file, each bullet and each cell; the docs check.
- Not verified: the lint of YAML on this machine.

## Way back

Revert the commit.

## Independent critique

- Level: full, because the change is at the full level. The critics of `/revisiona` read it
  next.

No subagent ran: no critic at the full level, and no mutation trial, since no code changed.

## Sources

All read on 2026-12-19: the review; `HEAD` at `a721a69`; `hosts/vader/facter.json`; `task`,
nix-unit 2.35.1.
