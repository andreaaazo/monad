<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0100. A server answers only who is on its cables

- Status: Accepted
- Date: 2026-12-25
- Area: `modules/network`, `roles`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- H12 of `claude_docs/reports/specs/2026-12-24-the-server-role.md`: a client off the networks the
  server is wired to gets no answer, whatever the router lets through.
- `claude_docs/reports/designs/2026-12-25-the-base-of-both-roles.md` asked for a route "by the
  wired card it came from". Two cables in one network break it: Linux looks at one route alone
  (`nft_fib_ipv4.c`, 6.18), and the owner on the other cable gets no answer.

## Drivers

1. Closed, from principle 16: nobody beyond the router gets an answer.
2. Resilient: the owner near the machine is never locked out.
3. Native and least, from principles 8 and 10.

## Options

Each "no", and both "yes" of the chosen one, were reproduced in virtual machines.

| Option | Closed | Owner never out | Least |
| --- | --- | --- | --- |
| Status quo: answers all | no | yes | nothing |
| A route by the card it came from | yes | no: two cables in one network | 1 rule |
| **By a wired card, with a route by any; the default route in a table the question skips** | yes | yes | 1 rule |
| The same, the default route ignored by its length | no: "Packet Too Big" opens IPv6 | yes | 2 rules |
| `NFTSet=prefix` of networkd | yes | no: a switch of the firewall empties the set | a set |

## Decision

- Chosen: nftables drops a new packet that came by no wired card, or whose source has only the
  default route. The console and the loopback never meet it. The Wi-Fi is off.
- It alone keeps drivers 1 and 2.
- What it gives up: with two wired networks, who sits on one may feign an address of the other.
  The answers go to the true owner, so no connection opens; a service that acts on one UDP
  packet cannot count on this rule. None does today: off the loopback only DHCPv6 listens, for
  the answer to its own request (`sd-dhcp6-client.c`).

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| By the card it came from | 2 | Linux looked at each route of a network |
| By the length | 1 | Linux kept no copy of a route for one address |
| `NFTSet=prefix` | 2 | networkd filled the set after a reload |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| No router, no address | the IPv6 link-local address; the console | VM test `ssh` |
| A forged "Packet Too Big", or a redirect, moves a route | the default route in its own table; redirects refused | VM test `ssh` |
| A router shows outsiders under its own address | it forwards no port | none |

## Confirmation

- The VM test `ssh`, and `testAnswersOnlyTheWire`.

## Critique

- Two critics: the default route of a Wi-Fi let the Internet in by the cable. Accepted: no Wi-Fi
  with `wired`.

## Consequences

- A PC on another network of the house stays out; a server on the internet says `anywhere`.

## Revisit when

- A server gets a VPN, a bridge, a bond, or a service that acts on one UDP packet.
