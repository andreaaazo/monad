<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0074. GitHub requires actions pinned by commit, and vulnerabilities are reported privately on GitHub

- Status: Superseded by 0093
- Date: 2026-12-16
- Area: `ci`
- Decided by: Claude, approved by user

## Context

On 2026-12-16, read with `gh api`: `sha_pinning_required` was `false`, while every `uses:`
was pinned by commit, checked only by zizmor; private vulnerability reporting was on,
while `SECURITY.md` asked for reports by email; the ruleset `main-branch` had a rule
`code_quality`, and GitHub Code Quality is "Available on GitHub Enterprise Cloud and
GitHub Team", not on a personal account.

## Decision

- The user turns on "Require actions to be pinned to a full-length commit SHA", so GitHub
  itself refuses an action that is not pinned.
- `SECURITY.md` sends reports to "Report a vulnerability" in the Security tab: native,
  tracked, and with no address in the repository.
- The user checks Code quality in the settings; a rule that checks nothing is removed
  from `main-branch`.
- Details: `claude_docs/topics/ci.md`.

## Rejected

| Option | Why not |
| --- | --- |
| Keep them as they are | the pinning rests on one linter, and the policy points to email |

## Consequences

- These settings are in no file of the repository yet, as ADR 0062 wants.
- Not verified: that the pinning holds inside composite actions too, and whether
  Renovate and the security updates of Dependabot open pull requests for the same alert.
