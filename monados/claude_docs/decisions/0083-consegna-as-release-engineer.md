<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0083. `/consegna` ships as a release engineer: the pull request says how it was tested, what it risks and the way back

- Status: Superseded by 0088
- Date: 2026-12-16
- Area: `claude_docs`
- Decided by: Claude, approved by user

## Context

After ADR 0079, `/consegna` was the only skill that changes the repo without a role and
its bar. Its pull request filled the template with what changed and why, but not how it
was tested, what it risked, or how to go back.

## Decision

- `/consegna` acts as the release engineer who lets a change reach the machines: nothing
  ships unchecked, one logical change for each pull request, and the gaps written down.
- It classifies the change by the bar of `/revisiona`: its door and its blast radius.
- The body of the pull request keeps the sections of `.github/PULL_REQUEST_TEMPLATE.md`:
  Summary says a one-way door in its first line; Changes names the test of each change,
  its level and its proof; Reason adds what it risks, the way back, and what was not
  verified.
- Details: `claude_docs/README.md`.

## Rejected

| Option | Why not |
| --- | --- |
| New sections "Testing" and "Risk and rollback" in the template | the template is a file of the repo, a change of the CI/CD for `/devops-implementa`; inside the present sections the same facts fit |
| A pull request as before | a reviewer would have to ask how it was tested and how to go back |

## Consequences

- `/consegna` reads the report of the implementing skill, and needs the proofs it wrote.
