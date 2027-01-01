<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Network

- Budget: 2000 words (the user decided, 2026-12-19)

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema |
| `addresses.nix` | systemd-networkd and DHCP |
| `dns.nix` | systemd-resolved and Quad9 |
| `firewall.nix` | nftables |
| `clients.nix` | who gets an answer: `claude_docs/code/modules/network/clients.md` |
| `tcp.nix` | `bbr` and the send buffer |
| `time.nix` | chrony, its state, and the servers it takes the time from |
| `wifi.nix` | iwd, its state, the privacy and the speed of the Wi-Fi |
| `tests.nix` | unit tests: every opening of the firewall, the DNS, the time |
| `vm-test/` | `test:slice`, a server whose one cable moves between its cards |

## How it works

- `monad.network.enable`, turned on for every role.
- Addresses: systemd-networkd owns the addresses and the routes of the cable and the
  Wi-Fi; NetworkManager is about 80 MiB more. Its state is in `/var/lib/systemd`, which
  persistence keeps; `networking.useDHCP` stays on.
- `hardware.facter.detected.dhcp.enable = false`: facter writes one network per card of
  the report (`40-<name>`), which wins over the general, so `wlan0` would skip
  `Anonymize` and the metric that puts the cable first.
- In the cloud alone, `clients = "anywhere"` with no `wifi`, the provider's network:
  `/persist/etc/systemd/network/50-provider.network`, which wins over DHCP's `99-`.
- Wi-Fi: iwd. `wheel` controls it through D-Bus (`iwctl`), without `sudo` or polkit
  (pinned source, `iwd-dbus.conf`); without a Wi-Fi card the service stays idle. It is off
  where only the wire answers, or `wifi` is unset (`clients.md`).
- The passwords of the networks are in `/var/lib/iwd`, kept through
  `monad.persistence.directories`.
- `AddressRandomization = "network"`: the MAC is derived from the name of the network
  and the real address (`iwd.config(5)`), so it is hidden, and the same at each
  connection to it.
- `Anonymize` (RFC 7844) keeps the host name out of the DHCP requests;
  `systemd.network(5)` wants it only with a random MAC, so it is set for the Wi-Fi and
  not for the cable.
- `Anonymize` acts on DHCPv4 only: `SendHostname = false` and `DUIDType = "link-layer"`
  keep the host name out of DHCPv6, and give each network another DUID.
- Nor does the cable send the host name (trial).
- `wifi = "fast"` sets two things, which `saving` leaves to their default:
  `PowerSaveDisable = "*"`, so the card never sleeps, and
  `MaximumPeriodicScanInterval = 60`, against 300.
- With 60, iwd finds a lost network in 59 seconds, not 290 (trial). Less gains little: it ignores an access point for 60 seconds after a failed connection, and each
  scan takes 4 seconds of a radio shared with Bluetooth.
- No setting raises the width of the channel or the standard: the card, the kernel and
  the access point negotiate them. The pinned iwd has no MLO; every other setting of
  `iwd.config(5)` keeps its default.
- DNS: systemd-resolved sends every name to Quad9 over TLS, always (the user decided).
  `Domains = [ "~." ]` sends none to the DNS server of the network.
- A network that blocks port 853 resolves no name. The way out, as root, until
  `resolvectl revert <interface>`: `resolvectl domain <interface> '~.'` and `resolvectl
  dnsovertls <interface> no`.
- LLMNR and mDNS are off (the user decided): with them resolved listens on every interface.
  Names in `.local`, such as printers, do not resolve.
- Time: chrony with NTS, always. Plain NTP is not authenticated: whoever controls the
  network moves the clock, and so which certificates have expired.
- Four operators, none decides alone: TimeNL, Netnod, PTB (never through QEMU), Cloudflare.
- NixOS writes `pool`, not `server`, for a name that holds "pool" (`chrony.nix`), so TimeNL
  is `any.time.nl`.
- `enableMemoryLocking = false`: chronyd holds 13 MiB, not 49 (measured). With memory short its
  pages go to the swap, zram or disk, and it wakes late: a correction overshoots, by 83 ms a
  second at most, until the next (`sys_generic.c`). What it measures stays right: the kernel
  stamps the packets (`ntp_io_linux.c`).
- The clock of the board stays in UTC, set by the kernel every 11 minutes (`rtcsync`,
  which refuses NixOS's `enableRTCTrimming`).
- `/var/lib/chrony` (`roles/tests.nix`) keeps the drift of the clock and the NTS cookies: the
  next boot skips the key exchange.
- With no network chrony retries after 28 seconds, then twice as long, up to an hour
  (`ntp_sources.c`).
- Firewall: nftables, no open port; `ping` gets an answer.
- TCP: `bbr`, and 16 MiB as the maximum of `tcp_wmem`, 4 by default; both act only on
  what the machine sends.

## Benchmark

- `task bench:network`, about 25 minutes: more than 10 are the default of iwd, which
  looks for a lost network every 5.
- By cable: the default of NixOS, the slice, and a third machine that answers as the
  Internet, behind netem.
- The certificates of the third are valid from 2020: NTS refuses one not yet valid.

  | Measure by cable | Setting |
  | --- | --- |
  | names | the cost of `DNSOverTLS`: after a silence the connection is opened again |
  | clock one hour ahead | the cost of chrony: without NTS it took the same 5 seconds |
  | false clock | NTS: the clocks of the network start to answer one day ahead |
  | upload to a far server | the maximum of `tcp_wmem` |

- By Wi-Fi: NixOS with iwd and networkd, `saving`, which shows the cost of the privacy, and
  `fast`, the gain of the speed.
- Each has three simulated radios (`mac80211_hwsim`), two in a network namespace with
  their access points, so the packets cross the radio; the network card of QEMU is off,
  or the uploads leave the radio aside.

  | Measure by Wi-Fi | Setting |
  | --- | --- |
  | wait of a packet | `PowerSaveDisable` |
  | wait during an upload, upload on a lossy line | `bbr` |
  | lost network, worst case | `MaximumPeriodicScanInterval` |
  | host name, MAC, DHCPv6 identifier | `Anonymize`, `SendHostname`, `AddressRandomization`, `DUIDType` |
  | names looked up | Quad9 over TLS |
  | IPv6 link-local address | none yet: an open point below |
  | time to get an address, network away for a minute, moving to another access point | the basic measures of a Wi-Fi |

- The signal of an access point is `rx_rssi` in the debugfs of its radio. After each
  move the first is restarted and the second stopped: one that still believes the machine
  connected refuses it for a second.
- Not measured: the highest speed, that of the simulator (about 250 Mbit/s), and the send
  buffer over Wi-Fi.
- `DefaultInterface = "mac80211_hwsim"` is only in the benchmark: that driver turns the
  power saving off, and iwd would create the interface again and lose the value the
  benchmark sets.
- The limits: `LIMITS` of `measures.py`, the power saving, off for `fast` alone, the false
  clock refused, and the privacy of the table; each seen to fail without its rule, but
  three.
- Those guard no setting: an address, a silence and a name, at twice the worst of 95 runs.
  Read them again when a green run passes 262, 450 or 150 ms.
- An upload opens no entry: a slower one within its limit shows only if the next has the
  same processor, one in eight.
- A silence opens one from 150 ms: `fast` alternates 143 and 250, by whether the restarted
  access point refuses it.
- A lost ping, where 10 of 40 may be lost during an upload, a machine that does not
  come back within 10 minutes, or a refused upload fails the run; on the slow line, the
  third refusal: the server of iperf3 is closed between two tests.
- A silence counts to the end of the ping, whose errors are no reply.

## When another setting is worth it

| Setting | When |
| --- | --- |
| `General.Country` | a 6 GHz network on a card that does not manage the country itself (recent Intel and `ath12k` do): no 6 GHz channel otherwise |
| `General.RoamThreshold`, `RoamThreshold5G` | several access points, and the machine stays on a far one |
| `Rank.BandModifier5GHz`, `BandModifier6GHz` | iwd picks the slower band; it already ranks by the estimated speed |
| `General.ManagementFrameProtection = 2` | every network used has WPA3 or protected frames; the others no longer connect |
| `General.DisableANQP = false` | Hotspot 2.0 networks; off by default because some drivers crash |
| `DriverQuirks.*` | a driver with that very problem, never `"*"` besides `PowerSaveDisable` |

## Rejected

| Option | Why not |
| --- | --- |
| `DNSOverTLS = "opportunistic"` | whoever blocks the encryption gets the names in clear, with no warning |
| The DNS server of each network | who runs the network sees every name (the user decided for Quad9) |
| DNSSEC in resolved | Quad9 already validates, and the connection to it is authenticated |
| `EnableNetworkConfiguration` of iwd | addresses and routes are of systemd-networkd, one owner for the cable and the Wi-Fi |
| `IgnoreCarrierLoss` on the Wi-Fi | 90 ms less at each move, but on a repeater with its own DHCP the old address stays and nothing answers (trial) |
| `SystemdEncrypt` of iwd | its manual calls it highly experimental, with no way back; the disk is already encrypted |
| ntpd-rs | memory-safe, but 117 seconds to the right time against 5, and 18 MiB against less than one; look again when it is faster |
| The NTP pool of NixOS | volunteers, without NTS |
| networkd-dispatcher, to wake chrony when the network comes up | one more daemon, in Python, to shorten a wait during which the clock of the board is right |
| The clock of the board in local time, for Windows | it breaks with daylight saving time; Windows can be told to use UTC |
| `fq` as the default qdisc | with `bbr`, the same speed as the default `fq_codel` (trial) |
| `tcp_rmem` at 16 MiB | it lowers the maximum: the kernel already set about 30 MiB in a VM |
| `rmem_max` and `wmem_max` at 16 MiB | they bound only the programs that set their own buffer, and none here does |
| `checkReversePath = "strict"` | it can drop valid traffic with the cable and the Wi-Fi both up |
| Refusing `ping` | it hides little and makes a fault harder to find |

## Open points

- A real Wi-Fi card, IPv6 and the login page of a public network are not tested.
- The battery `saving` gains and the latency of `fast` need a real card: the simulated one
  sleeps between packets, which a real driver may not do.
- The IPv6 link-local address keeps the MAC of the network before: iwd changes the MAC
  with the card on, and the kernel does not compute the address again (trial);
  `IPv6LinkLocalAddressGenerationMode = "random"` only adds one.
- A network that blocks port 4460 or UDP gives no time: the clock of the board holds, with
  no fallback to plain NTP (trial), and nothing tells.
- The VPN slice is not started: the provider is not chosen, and its key needs a place
  outside the repo.
- From 150 ms, a silence 100 ms longer opens an entry in 15 runs of 100 (simulated). After
  20 green runs, count from `monados/` the pairs that open one: when 100 opens no more
  than 150, it comes back.

  ```bash
  gh run list --workflow monados.yml --branch main --status success --limit 20 \
    --json databaseId --jq '.[].databaseId' | xargs -I{} gh run view {} --log |
    grep -oE '(nixos|saving|fast): silences: .*' | PYTHONPATH=benchmarks python3 -Bc '
  import history, json, sys
  runs = [line.split(": ") for line in sys.stdin]
  for least in 100, 150:
    print(least, sum(n == m and history.clear(json.loads(a), json.loads(b), least)
                     for n, _, a in runs for m, _, b in runs) // 2)'
  ```
