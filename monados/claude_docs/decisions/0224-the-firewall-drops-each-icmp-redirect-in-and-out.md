<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0224. The firewall drops each ICMP redirect, in and out

- Status: Accepted
- Date: 2026-12-31
- Area: `modules/network`
- Decided by: the session `manager-monados`, which the user delegated

## Context

- A redirect lets a neighbour on the network move the route of a machine through itself. A forged one
  did, at home and in the cloud, IPv4 and IPv6 (trial): `accept_redirects` was 1 on every card.
- ADR 0100 says "redirects refused" of the server at home. That held for networkd alone
  (`UseRedirect`), not for the kernel (trial). This one wins on that line.
- The firewall of NixOS lets in one that quotes an open connection (`ct state related`).
- IPv6 has two readers: the kernel (`net/ipv6/route.c`), and networkd, which by default writes the
  route itself (`networkd-ndisc.c`, 262.2; trial).
- No machine sends one today: Linux does only when it forwards, and none does.

## Drivers

1. Whole (principle 16): received and sent, IPv4 and IPv6, on each card there is and will be.
2. One place (principle 9).
3. Least and native (principles 8 and 10).

## Options

| Option | Whole | One place | Least |
| --- | --- | --- | --- |
| Status quo | no: the route moves (trial) | no control | nothing |
| The sysctls alone | no: networkd still takes those of IPv6 (read) | yes | 3 lines |
| The sysctls, and `UseRedirect` off | not those sent in IPv6: Linux has no setting | no: each network of networkd says it, also the file the installer writes | 3 lines, and one per network |
| **A table of nftables, in and out** | yes: a dropped packet reaches neither reader | yes | one table |

## Decision

- Chosen: the table `redirects`, on every machine with `monad.network`. It alone keeps driver 1.
- It gives up a guard for when nftables is down. The server at home keeps its `UseRedirect` off: a
  route networkd wrote would outlive that, and make a far client near.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| The sysctls alone | 1 | networkd left redirects to the kernel |
| The sysctls, and `UseRedirect` off | 1 and 2 | networkd had one setting for every network, and Linux one for sending in IPv6 |
| The sysctls beside the table | 3: two controls for one threat | a machine ran with nftables down |
| The table in the two installers too | 3: the rule written twice | an installer fetched something that nothing verifies |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A network with a second router | the first forwards the packets itself | none |
| The table is missing on a role | it is of the slice, on for every role | `testLetsNoRedirectInOrOutOnAnyRole` |

## Confirmation

- That test, and the VM test `ssh`: with the table no route moves and none is sent; with it deleted,
  both happen.

## Critique

- Two critics: without `UseRedirect` off, a redirect taken while nftables is down opens the server at
  home to a far client. Accepted: it stays.

## Consequences

- `/proc/sys` still shows `accept_redirects` at 1: the packet is dropped before Linux reads it.
- The installers take redirects: the ISO installs with no network, and the system in memory speaks
  for minutes by a pinned key; a moved route stops it, and it is run again.
