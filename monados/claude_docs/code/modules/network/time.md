<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The time

`modules/network/time.nix`, for every role; its servers are data, `clocks.json` (ADR 0207). Time lost while it runs, `maxdelay` and `maxdrift`:
`paused.md`.

## How it works

- chrony with NTS, always. With plain NTP who controls the network moves the clock, and so which certificates expired.
- Four operators: TimeNL, Netnod, PTB (never through QEMU), Cloudflare. Two must agree, `minsources 2`: one alone moves nothing,
  and the clock is not followed.
- `maxntsretry 10`: a server that was silent is asked again within 17 minutes, not 6 days (`nts_ntp_client.c`). NixOS has no option
  for it, nor for `maxsources`: the lines are in `extraConfig`.
- `enableMemoryLocking = false`: 13 MiB resident, not 49 (measured). Short of memory, chronyd swaps and a correction overshoots, by
  at most 83 ms a second (`sys_generic.c`).
- `nosystemcert` and `ntstrustedcerts` with NixOS's PEM file: else GnuTLS keeps p11-kit's copies too, 39 MiB and
  not 11 (trial); it asks them only for what the file lacks (`verify-high.c`).
- An operator whose authority the file lacks is lost; while two are left only the journal says it (trial). With fewer a server's
  greeting does, a workstation never. Netnod and PTB share Let's Encrypt.
- The board's clock stays in UTC, set by the kernel every 11 minutes (`rtcsync`, asserted by `health`, refuses NixOS's
  `enableRTCTrimming`).
- `/var/lib/chrony` (`roles/tests.nix`) keeps the drift and the NTS cookies: the next boot skips the key exchange.
- With no way to a server chrony tries again after 28 seconds, then doubling, to an hour.

## A board that lost the time

- It starts at its own date, as 2001: systemd moves the clock to its release date, then `rtc_cmos`, a module, puts the board's back
  (`rtc_hctosys`; trial). No certificate is valid there, that of Quad9 included, so no name resolves.
- **It mends by itself**, in seconds when chronyd starts with two servers in reach, else at its next try (`clock`), by two
  settings:
  - `nocerttimecheck 1`: chronyd ignores the dates of the certificates until a correction that falls during a key exchange, so
    maybe as long as it runs (`nts_ke_session.c`, `deinit_tls`);
  - `networking.hosts`, the addresses of three servers: resolved reads them with no network, and asks no DNS for the rest of a
    name it finds there. Netnod changes its ten, so it is found by name.
- **Each operator is a `pool` of one source** (`maxsources 1`), which asks two of its addresses at once and keeps the first that
  answers (`ntp_sources.c`, `NSR_ProcessRx`): hence one IPv4 and one IPv6 address each. So the clock mends in 9 seconds with
  one family alone, in 24 beside an IPv6 with a route and no answer, where Netnod's name holds the next ones (inferred); and one
  operator is never two (`clock`). A `server` starts on IPv6 and leaves a dead address, of all the servers, once in up to an hour
  (`next_replacement`): two took about 40 minutes.
- Both addresses of an operator moved: chrony may take that hour, so set the time by hand after it.
- It mends from no date past 2112, where chrony 4.9 believes no time (`NTP_ERA_SPLIT`, 50 years before its release).

## Tests

- `clock`, against the false Internet, whose IPv6 has a route and no answer at first: one operator alone, by IPv4 and then by IPv6
  too, moves nothing for a minute, is not called a right time, and no name resolves; with the others by IPv4 both are back.
- Then the time is lost twice more, with no cookies: at 2001 with that mute IPv6, at 2105 with IPv6 alone. The
  first starts chronyd with IPv6 up: before, a name may take its IPv4 address, and a `server` passes (trial).
- After the first mend chronyd holds at most 16 MiB of anonymous memory: 31 with p11-kit, 4 without.
- `clocks:check` asks the DNS each day for every address of `clocks.json` (`claude_docs/topics/ci.md`, ADR 0233).

## Rejected

| Option | Why not |
| --- | --- |
| ntpd-rs | 117 seconds to the right time against 5; look again once it is faster |
| NixOS's NTP pool | volunteers, no NTS |
| networkd-dispatcher, to wake chrony when the network comes up | one more daemon |
| Two operators by IPv4 alone | on a network with IPv6 alone a lost clock would have one operator |
| The clock of the board in local time, for Windows | it breaks with daylight saving time; Windows can use UTC |

## Open points

- A network that blocks port 4460 or UDP gives no time: the clock of the board holds, with no fallback to plain NTP (trial). Nor is
  a lost one mended. Only a server says it (`health.md`).
