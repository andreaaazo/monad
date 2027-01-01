<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0255. Outside the cloud no site reads a MAC in an IPv6 address, which changes on a PC and stays on a server

- Status: Accepted
- Date: 2027-01-01
- Area: `modules/network`
- Decided by: the manager session, on the user's delegation

## Context

- nixpkgs leaves temporary IPv6 addresses to the kernel (`IPv6PrivacyExtensions=kernel`) and turns them on by
  `net.ipv6.conf.default.use_tempaddr`, which a card copies once, when it is created.
- Nothing orders the two: a card of the initrd holds 0, one created later 2 (trial).
- networkd makes the address that stays from the MAC (EUI-64), unless told.

## Drivers

1. Private by default (principle 16): no site reads a MAC, whatever comes first.
2. A server is found again by the address that a router or `devices/` holds.
3. Native and least (principles 8 and 10).

## Options

| Option | No MAC told | A server found again | Least |
| --- | --- | --- | --- |
| Status quo | by chance (trial) | by chance | nothing |
| `networking.tempAddresses` | by chance: the same sysctl | yes | 1 line |
| The sysctl of each card, by systemd's rule of udev | on a PC (trial) | yes | 1 line |
| networkd: `yes` on every machine | yes, but in the cloud | some die | 2 lines |
| networkd: `yes` on a PC, `no` on a server | on a PC | yes | 2 lines |
| **The same, and `Token=prefixstable`** | yes, but in the cloud | yes | 4 lines |

## Decision

- Chosen: the last, which alone keeps 1 and 2; it forces the `kernel` of nixpkgs.
- A PC is where iwd is on: no new option.
- Not in the file of a provider: its page names the EUI-64 address, of its own card.
- By Wi-Fi too, where iwd goes on with a MAC that it cannot change; there the link-local address is `random`.
- Details: `claude_docs/code/modules/network.md`.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| `networking.tempAddresses` | 1 | nixpkgs gave it to networkd |
| The sysctl of each card | 3: two owners of a card | forcing `kernel` broke |
| `no` alone | 1 | EUI-64 was no default |
| `stable-privacy` by Wi-Fi | 1: one for ever (trial) | it read the SSID |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The address of a server moves at a restart | its `machine-id` is kept | VM test `ssh` |
| A card before or after the sysctl | networkd writes on each | VM test `network` |

## Confirmation

- `testShowsSitesAnAddressThatDiesOnAWorkstationAlone`, and those two VM tests.

## Critique

- The update takes away the address by which a server is being updated. Accepted: no real server exists, and a new one is
  born with its address; the release notes say it.

## Consequences

- A server installed before this is updated once by its IPv4 address, then `monad-files` again: its IPv6 one changes at
  once (trial).
- The address moves with a new installation, card or name of it.
- A Wi-Fi card that goes down to change its MAC has one link-local address on every network, no longer one for each. It
  holds no MAC, and only who is on the link sees it.
