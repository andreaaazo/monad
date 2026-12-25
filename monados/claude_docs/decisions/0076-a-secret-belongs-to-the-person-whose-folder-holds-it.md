<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0076. A secret belongs to the person whose folder holds it

- Status: Accepted
- Supersedes: 0071
- Date: 2026-12-24
- Area: `modules/secrets`, `people`, `scripts/secrets`
- Decided by: user, for the person apart from the host; the place of the files by the session
  `manager-sessioni-claude`, which the user delegated

## Context

- ADR 0071 put each `*.sops.json` in the folder of a host, beside a copy of the `owner.pub`
  of its person, and accepted a copy for each machine.
- ADR 0075 gives each person a folder. No `owner.pub` and no real secret exist yet.
- Condition of the delegated choice: no new host reads a secret.

## Drivers

1. Secure (principle 16): one owner for each file, and only the readers it is given.
2. Strict (principle 11): a file with no owner, or with a reader nobody declares, fails.
3. One source (principle 9): one copy of a key.

## Options

| Option | Secure | Strict | One source |
| --- | --- | --- | --- |
| Status quo: in the host, with a copy of the key | a lost key stays in the copy of another machine | yes | a copy for each machine |
| Key and files in `people/<name>/` | one owner, by the folder | yes (reproduced) | yes |
| The key in the person, the files in the host | the owner follows `user` of the host | a host of two people has no owner | yes |

## Decision

- Chosen: `people/<name>/` holds `owner.pub` and each `*.sops.json` of that person. The
  readers of a file stay the hosts with a value that names it, by their own `key.pub`.
- A new host of the same person reads nothing until a value of it names the file and the
  owner runs `secrets:sync`; `secrets:check` is red on a reader no host declares.
- Two people never share one key: the plan refuses it.
- Why it wins: drivers 1 and 3.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 3 | the risk 0071 accepted | a person had one machine |
| The files in the host | drivers 1 and 2 | the owner would come from a setting of a role | a file had to follow its machine |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A host reads a file of its person that is not for it | the readers come from the values of each host, never from its person | unit test: two hosts of one person, a file read by one |
| A slice names a file for every host of a person | the host chooses the secret, its person only says where it lies | unit test, with the first consumer |
| A pull request swaps an `owner.pub` and the readers of its files | read each `owner.pub` that changes | none: a hope |

## Confirmation

- The unit tests of `modules/secrets/`, the Python test of `scripts/secrets/`, and
  `secrets:check`.

## Critique

- Strongest objection: the first draft took the file from the person of the host, so each new
  host was a reader. Accepted: the host chooses.

## Consequences

- A secret of one machine lies with the person who owns it.
- Removing a host loses no file.
