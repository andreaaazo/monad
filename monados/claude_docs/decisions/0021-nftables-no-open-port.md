<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0021. nftables with no open port, and `ping` answered

- Status: Accepted
- Date: 2026-12-12
- Area: `modules/network`
- Decided by: Claude, approved by user

## Context

A workstation serves nothing to the network.

## Decision

- nftables instead of iptables, with no open port. `ping` gets an answer, the default of
  NixOS, and the reverse path check keeps its default.
- Details: `claude_docs/code/modules/network.md`.

## Rejected

| Option | Why not |
| --- | --- |
| `checkReversePath = "strict"` | it can drop valid traffic with the cable and the Wi-Fi both up |
| Refusing `ping` | it hides little and makes a fault harder to find |
