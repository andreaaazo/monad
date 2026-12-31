<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0233. Each day CI asks the DNS for the time servers, and no merge waits for it

- Status: Accepted
- Date: 2026-12-31
- Area: `ci`, `modules/network`
- Decided by: Claude, approved by the manager session, delegated by the user

## Context

A machine that lost its clock finds three time servers by the addresses of `modules/network/clocks.json`. One that moved shows
nowhere, and two leave it with no time: a risk of ADR 0207 with no proof, on which this wins. Design:
`claude_docs/reports/designs/2026-12-31-the-clock-of-a-machine-that-lost-it.md`.

Constraints of the manager session, for the user: in CI and on no machine; no new channel, secret or permission; only a person
writes the file.

## Drivers

1. Loud (principle 11): an address that moved reaches the author.
2. What is outside the repository stops no merge and no release (principle 14).
3. Essential (principle 10).

## Options

| Option | Loud | Stops nothing | Essential |
| --- | --- | --- | --- |
| Status quo | no: only `chronyc`, on each machine | yes | nothing |
| A. A job of Settings | within a day | yes | a script and a job |
| B. A job of monadOS Release, by the design | within a week | asked again by hand, it can publish | the same |
| C. A check of each pull request | when somebody works | no: the network stops a merge | a script |
| D. A workflow of its own | as A | yes | one more workflow |

## Decision

- Chosen: A. It wins on 1 and 2 over B, on 3 over D.
- Each address of the file must be in the answer; the lists are never compared: Cloudflare gives two.
- Two resolvers must say that it is gone. A silence is asked again, then red by its own words.
- Details: `claude_docs/topics/ci.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1 | PTB once moved its IPv6 | a machine told its owner |
| B | 1, 2 | `workflow_dispatch` of `monados-release.yml` starts Publish | releases were made by hand alone |
| C | 2 | the DNS is outside | a merge could wait for it |
| D | 3 | Settings has the schedule and the alert | its red hid that of Compare |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A silence, or a filter, taken for an address that moved | both must say it | `scripts/clocks/test_check.py` |
| The runner reaches no resolver, each morning | HTTPS, the port of the checkout | the first run on GitHub |
| The check passes on its own file | it asks resolvers by address | the same test |
| The job, its schedule or its task goes, or a pull request waits for it | `tools/maps` compares them | `test_docs.py` |
| A red that lasts hides one of Compare | each red names its jobs | `test_alert.py`; its reader is a hope |

## Confirmation

- The tests above.

## Critique

- Quad9 filters names, and it alone was believed (important). Accepted: both must say it.
- Port 853 closed, red each day (important). Accepted: HTTPS.

## Consequences

- An address that moves keeps `Settings is red on main` open until the file changes.
