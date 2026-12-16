<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0093. GitHub requires pinned actions, approves every outside contributor, runs only four events, and reports vulnerabilities privately

- Status: Superseded by 0097
- Supersedes: 0074
- Date: 2026-12-16
- Area: `ci`
- Decided by: Claude, approved by user

## Context

ADR 0074 asked for pinned actions enforced by GitHub, private reports, and no rule
`code_quality`. Read with `gh api` on 2026-12-16: `sha_pinning_required` still `false`,
`code_quality` still in `main-branch`, the label `red` missing (ADR 0070 needs it);
`monad-release` let admins bypass its rules while the other environments did not; forks
needed approval only from first-time contributors; Dependabot security updates were on
beside Renovate; no Actions policy. The analysis:
`claude_docs/reports/devops/2026-12-16-all.md`, proposal 2.

## Drivers

1. Security, from principle 16: GitHub, not only a linter, refuses what the repo forbids.
2. Essential only, from principle 10: one bot for one job.
3. Effort and reversibility, from principle 17: each change is one toggle.

## Options

| Option | Security | Essential | Effort |
| --- | --- | --- | --- |
| Status quo | the pinning rests on zizmor; the first `alert` fails without its label, sure | two bots on gomod, sure | none |
| Only the four of ADRs 0070 and 0074, and the admin bypass | GitHub enforces the pinning, sure | two bots stay | four toggles |
| Those, plus approval of every outside contributor, Dependabot security updates off with alerts on, and an Actions policy of four events | GitHub also refuses a first-time typo fix and any trigger beyond four (`control-workflow-execution.md`, read on 2026-12-16) | one bot, sure | seven toggles and a policy |
| Wait for the file of ADR 0095 to apply them | as the status quo until then | | no code writes the settings (ADR 0095) |

## Decision

- Chosen, applied by the user on GitHub:
  - "Require actions to be pinned to a full-length commit SHA";
  - "Report a vulnerability" in the Security tab, where `SECURITY.md` sends reports;
  - the label `red`;
  - no rule `code_quality` in `main-branch`: Code Quality is for Team or Enterprise Cloud
    only (`github/docs`, `data/reusables/gated-features/code-quality-availability.md`);
  - `can_admins_bypass: false` on `monad-release`;
  - approval of the workflows of every outside contributor;
  - Dependabot security updates off, its alerts on;
  - an Actions policy that allows only `push`, `pull_request`, `schedule` and
    `workflow_dispatch`: "Evaluate" until a week passes with nothing blocked, then
    "Active".
- Why it wins: it is the strictest on security at the cost of three toggles more than
  the second option. No outside contributor has opened a pull request, Dependabot has no
  alert, and every run starts on one of those four events: the benchmarks run inside
  the run of monadOS, started by a push. Whether a policy counts `workflow_call` apart is
  not verified; "Evaluate" shows it.
- Details: `claude_docs/topics/ci.md`, "Settings of GitHub".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | security | the label `red` is missing, so `scripts/ci/alert` stops at the first red | never |
| Only the four of the ADRs | security, essential | GitHub warns that a typo fix meets the first-time rule (`data/reusables/actions/workflows-from-public-fork-setting.md`); Dependabot never alerts on an action pinned by SHA (`secure-use.md`) | outside contributors came often |
| Wait for the file | security | the label and the pinning are needed before ADR 0070 reaches `main` | code applied the settings |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The policy blocks a feature of GitHub | "Evaluate" first, then its insights | the policy insights page, before "Active" |
| An outside contributor waits for approval | the owner approves from the pull request | a hope: none has come yet |
| A setting drifts back | Settings compares them every day (ADR 0095) | `task settings:check`, seen to fail on a changed value on 2026-12-16 |

## Confirmation

- `.github/settings.json`, rewritten by `task settings` after the user applies them, and
  Settings every day. Until then, one `gh api` GET for each, listed in the report of the
  implementation to the user.

## Critique

- PENDING: no critic ran on this change. The session that made it did not launch one,
  and the user chose on 2026-12-16 to leave it for later.

## Consequences

- A pull request from a fork waits until the owner approves its workflows.
- A new trigger, such as `workflow_run`, needs the policy changed first.

## Revisit when

- An outside contributor comes often: then a list of trusted actors in the policy.
