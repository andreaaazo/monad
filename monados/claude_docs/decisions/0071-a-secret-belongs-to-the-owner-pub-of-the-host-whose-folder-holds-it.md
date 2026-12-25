<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0071. A secret belongs to the owner.pub of the host whose folder holds it

- Status: Superseded by 0076
- Date: 2026-12-24
- Area: `modules/secrets`, `hosts`, `scripts/secrets`
- Decided by: user

## Context

- ADR 0069 has others fork the one repo, and says "The key of the owner of the secrets
  stays in `modules/secrets`". This ADR wins on that line.
- With that one key, a fork with its own is asked to take the first owner out of that
  owner's files, and `secrets:check` is red, in CI too.
- The design: `claude_docs/reports/designs/2026-12-24-the-key-of-the-owner-in-the-host.md`.

## Drivers

1. Secure (principle 16): each file has one owner, who says who reads it.
2. Strict (principle 11): a file with no owner fails.
3. One source (principle 9).

The key in `hosts/<name>/` is a constraint of the user.

## Options

| Option | Secure | Strict | One source |
| --- | --- | --- | --- |
| Status quo, one key for the repo | – | a fork is red (reproduced) | yes |
| The owner by the folder of the file, a copy of `owner.pub` in each host of a person | one owner | a file elsewhere is refused | a copy for each machine |
| The same, with a link to the first host | one owner | a removed target breaks every host (reproduced) | yes |
| The owner by the hosts that name the file | two, when two people read it | a file no host reads has none | derived |

## Decision

- Chosen: each `*.sops.json` lies in `hosts/<name>/`, and belongs to the `owner.pub` of
  that folder. A person with two machines copies `owner.pub` into both folders.
- Why it wins: a file keeps its owner when no host reads it, and each folder stands alone.
  It loses One source, as ADR 0069 accepts for the data of the person.
- Details: `claude_docs/code/modules/secrets.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | Strict | the scripts, run on two owners | one person only |
| A link | Strict | a broken link fails the plan of every host | owner keys changed often |
| By reader | Strict | a slice turned off leaves its file with no owner | a secret had no host |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A lost key stays in the copy of the other machine, and the check is green | `secrets:owner` names each other `owner.pub` | the Python test of the scripts |
| A slice names one file for every host, and each fork is red | the first consumer takes its file from its host | none: a hope |
| A pull request swaps an `owner.pub` and the readers of its files | read each `owner.pub` that changes | none: a hope |

## Confirmation

- The unit tests of `modules/secrets/`, the Python test of `scripts/secrets/`, and
  `secrets:check`.

## Critique

- Strongest objection: the link of the draft kept the silent fault it was chosen against,
  when the link is the one replaced (reproduced twice). Accepted: the copy, and the message.

## Consequences

- No secret lies beside a slice.
- Two people do not share a file in one repo without the owner of its folder.
