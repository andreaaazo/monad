<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The time

`modules/network/time.nix`, for every role; its servers and their addresses are data, `clocks.json` (ADR 0207).

## How it works

- chrony with NTS, always. With plain NTP who controls the network moves the clock, and so which certificates expired.
- Four operators: TimeNL, Netnod, PTB (never through QEMU), Cloudflare. Two must agree, `minsources 2`: one alone moves nothing,
  and the clock is not followed.
- `maxntsretry 10`: a server that was silent is asked again within 17 minutes, not 6 days (`nts_ntp_client.c`). NixOS has no option
  for it, so the `server` lines are in `extraConfig`.
- `enableMemoryLocking = false`: chronyd holds 13 MiB, not 49 (measured). With memory short its pages go to the swap, zram or disk,
  and it wakes late: a correction overshoots, by 83 ms a second at most, until the next (`sys_generic.c`). What it measures stays
  right: the kernel stamps the packets (`ntp_io_linux.c`).
- The clock of the board stays in UTC, set by the kernel every 11 minutes (`rtcsync`, which refuses NixOS's `enableRTCTrimming`).
- `/var/lib/chrony` (`roles/tests.nix`) keeps the drift of the clock and the NTS cookies: the next boot skips the key exchange.
- With no way to a server chrony tries again after 28 seconds, then doubling, to an hour (`ntp_sources.c`).

## A board that lost the time

- It starts at its own date, as 2001: systemd moves the clock to its release date, then `rtc_cmos`, a module, puts the board's back
  (`rtc_hctosys`; trial). No certificate is valid there, that of Quad9 included, so no name resolves.
- **It mends by itself**, in seconds when chronyd starts with two servers in reach, else at its next try (`clock`), by two
  settings:
  - `nocerttimecheck 1`: chronyd ignores the dates of the certificates until a correction that falls during a key exchange, so
    maybe as long as it runs (`nts_ke_session.c`, `deinit_tls`); its manual says until the first one;
  - `networking.hosts`, the addresses of three servers: resolved reads them with no network, and asks no DNS for the rest of a
    name it finds there. Netnod changes its ten, so it is found by name.
- **TimeNL and PTB by IPv4 alone.** chrony takes an address that has a route, IPv6 first, and leaves a dead one, of all its servers,
  once in up to an hour (`ntp_sources.c`, `next_replacement`): where IPv6 has a route and no answer, two servers took about
  40 minutes, and now seconds (trial). With IPv6 alone, Netnod and Cloudflare are the two, but a lost clock does not mend.
- An address that moved holds chrony as long: the owner of a server waits an hour before the time by hand.
- It mends from no date past 2112, where chrony 4.9 believes no time (`NTP_ERA_SPLIT`, 50 years before its release).

## Tests

- `clock`, against the false Internet, whose IPv6 has a route and no answer: one server alone, heard for a minute, moves nothing,
  is not called a right time, and no name resolves; with all four the clock and the names are back; then again from 2105, with no cookies.
- Not tried: two servers that disagree, since one chronyd answers for all four. What only the real ones show: `clocks.json` in line with their DNS.

## Rejected

| Option | Why not |
| --- | --- |
| ntpd-rs | memory-safe, but 117 seconds to the right time against 5, and 18 MiB against less than one; look again when it is faster |
| The NTP pool of NixOS | volunteers, without NTS |
| networkd-dispatcher, to wake chrony when the network comes up | one more daemon, in Python, to shorten a wait |
| The clock of the board in local time, for Windows | it breaks with daylight saving time; Windows can be told to use UTC |

## Open points

- A network that blocks port 4460 or UDP gives no time: the clock of the board holds, with no fallback to plain NTP (trial). Nor is
  a lost one mended. Only a server says it (`health.md`).
- Nothing compares `clocks.json` with the DNS yet: an address that moved shows only in `chronyc -N sources`.
