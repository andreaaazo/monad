<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0029. chrony with NTS, from four operators

- Status: Accepted
- Date: 2026-12-13
- Area: `modules/network`
- Decided by: Claude, approved by user

## Context

Plain NTP is not authenticated: whoever controls the network can move the clock, and
with it what counts as an expired certificate.

## Decision

- chrony with NTS, always, from TimeNL, Netnod, PTB and Cloudflare, one server each.
- The clock of the board stays in UTC, and the kernel copies the time to it (`rtcsync`).
- Details: `claude_docs/code/modules/network.md`.

## Rejected

| Option | Why not |
| --- | --- |
| ntpd-rs for the time | memory-safe, but 117 seconds to the right time against 5 of chrony, and 18 MiB against less than one; to look at again when it is faster |
| The NTP pool of NixOS | volunteers, without NTS |
| networkd-dispatcher, to wake chrony when the network comes up | one more daemon, in Python, to shorten a wait during which the clock of the board is right |
| The clock of the board in local time, for Windows | it breaks with daylight saving time; Windows can be told to use UTC |

## Revisit when

- ntpd-rs reaches the right time about as fast as chrony.
