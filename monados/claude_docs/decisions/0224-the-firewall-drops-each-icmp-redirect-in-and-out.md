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

- A redirect lets a neighbour on the network move the route of a machine through itself. No module
  turned them off: `accept_redirects` and `send_redirects` were 1 on every card, and a forged one
  moved the route of a server at home and of one in the cloud, IPv4 and IPv6 (trial).
- ADR 0100 says "redirects refused" of the server at home. That held for networkd alone
  (`UseRedirect`); the kernel took them (trial). This one wins on that line.
- The firewall of NixOS lets in a redirect that quotes an open connection: conntrack calls it
  related, in IPv6 too (`nf_conntrack_proto_icmpv6.c`, 6.18.71).
- IPv6 has two readers: the kernel (`net/ipv6/route.c`), and networkd, which reads them from a
  socket of its own and by default writes the route itself (`networkd-ndisc.c`, 262.2).

## Drivers

1. Whole (principle 16): received and sent, IPv4 and IPv6, on each card there is and will be.
2. One place (principle 9).
3. Least and native (principles 8 and 10).

## Options

| Option | Whole | One place | Least |
| --- | --- | --- | --- |
| Status quo | no: a redirect moves the route (trial) | no control | nothing |
| The sysctls alone | no: networkd still takes those of IPv6 (`networkd-ndisc.c`, read); Linux has none for sending in IPv6 | yes | 3 lines |
| The sysctls, and `UseRedirect` off | received, yes; sent, not in IPv6 | no: each network of networkd, also the file the installer writes, says it | 3 lines, and one per network |
| **A table of nftables, in and out** | yes: a dropped packet reaches neither reader | yes | one table |

## Decision

- Chosen: the table `redirects`, on every machine with `monad.network`. `UseRedirect` goes from the
  server at home, since the table covers it.
- It alone keeps driver 1. It gives up a second line of defence: with nftables down a redirect
  passes, but so does everything else the firewall stops.
- Details: `claude_docs/code/modules/network.md`.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| The sysctls alone | 1 | networkd left redirects to the kernel |
| The sysctls, and `UseRedirect` off | 1 and 2 | networkd had one setting for every network, and Linux one for sending in IPv6 |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A network that needs redirects to reach a second router | the first router forwards the packets itself | none |
| The table is missing on a role | it is of the slice, on for every role | `testLetsNoRedirectInOrOutOnAnyRole` |

## Confirmation

- `testLetsNoRedirectInOrOutOnAnyRole`, and the VM test `ssh`: with the table no route moves and
  none is sent; with the table deleted, both happen.

## Critique

- PENDING: no critic has run yet.

## Consequences

- `/proc/sys` still shows `accept_redirects` at 1: the packet is dropped before Linux reads it.
- The ISO and the system in memory have no `monad.network`, and still take redirects while they
  install.
