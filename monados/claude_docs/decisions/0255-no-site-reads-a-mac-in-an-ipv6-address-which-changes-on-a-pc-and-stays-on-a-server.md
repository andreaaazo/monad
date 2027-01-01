<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0255. No site reads a MAC in an IPv6 address, which changes on a PC and stays on a server

- Status: Accepted
- Date: 2027-01-01
- Area: `modules/network`
- Decided by: the manager session, on the user's delegation

## Context

- nixpkgs leaves temporary IPv6 addresses to the kernel (`IPv6PrivacyExtensions=kernel`) and turns them on by
  `net.ipv6.conf.default.use_tempaddr`, which a card copies once, when it is created.
- Nothing orders the two: a card of the initrd holds 0, one created later 2 (trial). The choice must hold for both, and for
  each role.
- networkd makes the address that stays from the MAC (EUI-64), unless it is told another way.

## Drivers

1. Private by default (principle 16): no site reads a MAC, whatever comes first.
2. A server is found again by the address that a router or `devices/` holds.
3. Native and least (principles 8 and 10).

## Options

| Option | No MAC told | A server found again | Least |
| --- | --- | --- | --- |
| Status quo | by chance (trial) | by chance | nothing |
| `networking.tempAddresses` | by chance: the same sysctl (read) | yes, `disabled` | 1 line |
| The sysctl of each card, by systemd's rule of udev | on a PC (trial) | yes | 1 line |
| networkd: `yes` on every machine | yes | some die | 2 lines |
| networkd: `yes` on a PC, `no` on a server | on a PC | yes | 2 lines |
| **The same, and `Token=prefixstable` by cable** | yes | yes | 3 lines |

## Decision

- Chosen: the last, which alone keeps 1 and 2; `yes` and `no` are forced over the `kernel` of nixpkgs.
- A PC is where iwd is on: its role says it, with no new option.
- Not for the Wi-Fi, whose MAC iwd invents, nor for the file of a provider, whose page names the EUI-64 address.
- By Wi-Fi the link-local address is `random`, so it holds no MAC.
- Details: `claude_docs/code/modules/network.md`.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| `networking.tempAddresses` | 1 | nixpkgs gave it to networkd |
| The sysctl of each card | 3: two owners of a card | forcing `kernel` broke |
| `yes` everywhere | 2 | none entered a server by IPv6 |
| `no` alone | 1 | networkd made it with no MAC by default |
| `stable-privacy` by Wi-Fi | 1: one for ever, on every network (trial) | it read the SSID |
| A rule of udev for `random` | 3: networkd is in time (trial) | iwd connected first |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The address of a server moves at a restart | its `machine-id` is kept | VM test `ssh` |
| A card before or after the sysctl | networkd writes it on each | VM test `network`, one of each |

## Confirmation

- `testShowsSitesAnAddressThatDiesOnAWorkstationAlone`, and those two VM tests.

## Critique

- PENDING: the manager session launches the critics.

## Consequences

- The first update changes the IPv6 address by cable at once, and cuts what is open on it (trial): who enters a server at
  home by it reads the new one on its screen, and runs `monad-files` again. So does a new installation or card.
