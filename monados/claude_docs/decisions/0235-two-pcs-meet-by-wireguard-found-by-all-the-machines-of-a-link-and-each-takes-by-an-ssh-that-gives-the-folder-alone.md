<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0235. Two PCs meet by WireGuard, found by all the machines of a link, and each takes by an SSH that gives the folder alone

- Status: Accepted
- Date: 2026-12-31
- Area: `modules/folder`
- Decided by: the session `manager-monados`, by delegation of the user

## Context

- A workstation may listen only with another device in the folder, on the link alone, with no answer to a stranger, for one command. mDNS is
  refused (the user decided).
- The design: `claude_docs/reports/designs/2026-12-31-the-folder-kept-alike.md`, choice 4.

## Drivers

1. Private: among strangers a laptop is nobody.
2. Secure (principle 16).
3. Resilient: alike by themselves.
4. Essential (principle 10).

## Options

| Option | Private | Secure | Resilient | Essential |
| --- | --- | --- | --- | --- |
| No port | yes | yes | two PCs drift apart | nothing |
| SSH alone | its host key shows | one key | yes | no tunnel |
| **WireGuard, then SSH** | silence (trial) | two keys, quantum-safe | alike in 0.3 s (trial) | one package |
| WireGuard, then `git daemon` | the same | not quantum-safe | yes | no sshd |
| The same, closed where none was met | no answer there | the same | who comes later is not heard | the same |

## Decision

- Chosen: WireGuard on UDP 51820, for `fe80::/10`, then an sshd for each visit, as the person.
- A device is looked for at `ff02::1`, five times when a card finds a network; then twice where it was last heard.
- Why it wins: driver 1 over SSH alone, 2 over `git daemon`, 3 over no port; it loses on 4.
- Details: `claude_docs/code/modules/folder/meet.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| SSH alone | driver 1 | the host key is sent before any login | multicast failed on Wi-Fi |
| `git daemon` | driver 2 | no post-quantum exchange (`noise.c`) | WireGuard had one |
| Closed where none was met | driver 3 | who is there must hear; who recorded at home copies its network too | a link proved itself |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A stranger gets an answer | WireGuard; no peer added anew | `folder-meet` |
| A device asks for more, or was put out | one command; the keys are written at each visit | Go tests |
| A program of the person uses the part with rights | it takes keys alone, and follows no link | Go test |
| Two PCs never hear each other | the first visit says it | `folder-meet` |

Not held: who records at home a packet by which a PC looks for the absent laptop sends it again near it elsewhere, and gets one answer: it is
the same laptop, and nothing more (`noise.c`). A PC looks twice for one that left, then only when its own network comes up.

## Confirmation

- `test-monad-folder` and the slice's tests, in `test:unit`; `folder-meet`, in `test:slice`.

## Critique

- A peer added anew at each look answered a recorded packet; root wrote where the person could put a link. Accepted, both cured.

## Consequences

- A workstation with another device listens.

## Revisit when

- Two PCs on one Wi-Fi do not hear each other.
