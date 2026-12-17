<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0028. systemd-networkd and iwd, with the VPN apart

- Status: Accepted
- Date: 2026-12-13
- Area: `modules/network`
- Decided by: Claude, approved by user

## Context

The network slice must give addresses to the cable and the Wi-Fi with one owner, and
stay small.

## Decision

- systemd-networkd for the addresses and the routes, iwd for the Wi-Fi, no
  NetworkManager.
- The VPN is a slice of its own, not started yet.
- Details: `claude_docs/code/modules/network.md`.

## Rejected

| Option | Why not |
| --- | --- |
| NetworkManager | about 80 MiB more, ModemManager included; networkd and iwd do what is needed |
| `EnableNetworkConfiguration` and `[Network]` of iwd | addresses and routes are of systemd-networkd, one owner for the cable and the Wi-Fi |
| `SystemdEncrypt` in iwd | its manual calls it highly experimental, with no way back; the disk is already encrypted |
| The VPN in the network slice | another capability, and an optional one; it needs a provider and a key |
