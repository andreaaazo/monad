<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0019. Every name goes to Quad9 over TLS

- Status: Accepted
- Date: 2026-12-12
- Area: `modules/network`
- Decided by: user

## Context

Who runs a network sees every name sent to its DNS server.

## Decision

- systemd-resolved sends every name to Quad9 over TLS, always (the user decided). Quad9
  validates DNSSEC.
- LLMNR and mDNS are off.
- Details: `claude_docs/code/modules/network.md`.

## Rejected

| Option | Why not |
| --- | --- |
| `DNSOverTLS = "opportunistic"` | whoever blocks the encryption gets the names in clear, with no warning |
| The DNS server of each network | who runs the network sees every name (the user decided for Quad9) |
| DNSSEC in resolved | Quad9 already validates, and the connection to it is authenticated |

## Consequences

- A network that blocks port 853 resolves no name; the way out is in
  `claude_docs/code/modules/network.md`.
