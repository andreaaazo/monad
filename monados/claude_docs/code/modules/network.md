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
| `tests.nix` | the unit tests |

## How it works

- `monad.network.enable`, turned on by both roles. A slice and not part of `core/`; the VPN
  will be a slice of its own.
- Addresses: systemd-networkd owns the addresses and the routes of the cable and the
  Wi-Fi; NetworkManager is about 80 MiB more. Its state is in `/var/lib/systemd`, which
  the persistence slice keeps; `networking.useDHCP` stays on.
- `hardware.facter.detected.dhcp.enable = false`: facter writes one network per card of
  the report (`40-<name>`), which wins over the general rules of NixOS, so a card listed
  as `wlan0` would skip `Anonymize` and the metric that puts the cable first.
- Wi-Fi: iwd. `wheel` controls it through D-Bus (`iwctl`), without `sudo` or polkit
  (pinned source, `iwd-dbus.conf`); without a Wi-Fi card the service stays idle, so there
  is no option for it. It is off where only the wire answers, as on a server (`clients.md`).
- The passwords of the networks are in `/var/lib/iwd`, kept through
  `monad.persistence.directories`.
- `AddressRandomization = "network"`: the MAC is derived from the name of the network
  and the real address (`iwd.config(5)`), so it is hidden, and the same at every
  connection to one network.
- `Anonymize` (RFC 7844) keeps the host name out of the DHCP requests;
  `systemd.network(5)` wants it only with a random MAC, so it is set for the Wi-Fi and
  not for the cable.
- `Anonymize` acts on DHCPv4 only: `SendHostname = false` and `DUIDType = "link-layer"`
  keep the host name out of DHCPv6, and give each network another DUID.
- The cable does not send the host name either, over DHCPv4 and DHCPv6 (trial).
- `wifi = "fast"` sets two things, which `saving` leaves to their default:
  `PowerSaveDisable = "*"`, so the card never sleeps, and
  `MaximumPeriodicScanInterval = 60`, against 300.
- With 60, iwd finds a lost network in 59 seconds, not 290 (trial). Less gains
  little: iwd ignores an access point for 60 seconds after a failed connection, and each
  scan takes 4 seconds of a radio shared with Bluetooth.
- The width of the channel and the standard are negotiated by the card, the kernel and
  the access point: no setting raises them. The pinned iwd has no MLO; every other
  setting of `iwd.config(5)` keeps its default.
- DNS: systemd-resolved sends every name to Quad9 over TLS, always (the user decided).
  `Domains = [ "~." ]` sends none to the DNS server of the network; Quad9 validates
  DNSSEC, so resolved does not do it again.
- A network that blocks port 853 resolves no name. The way out, as root, until
  `resolvectl revert <interface>`: `resolvectl domain <interface> '~.'` and `resolvectl
  dnsovertls <interface> no`.
- LLMNR and mDNS are off (the user decided): with them resolved listens on ports 5353 and
  5355 of every interface. Names in `.local`, such as printers, do not resolve.
- Time: chrony with NTS, always. Plain NTP is not authenticated: whoever controls the
  network can move the clock, and with it what counts as an expired certificate.
- Four operators, one server each, so none of them decides alone: TimeNL, Netnod, PTB and
  Cloudflare. PTB never answers through the network of QEMU.
- The NixOS module writes `pool` instead of `server` for a name that holds "pool"
  (`chrony.nix`), so TimeNL is `any.time.nl` and not `ntppool1.time.nl`.
- The clock of the board stays in UTC, and `rtcsync` replaces `enableRTCTrimming`, the
  default of NixOS, which the module refuses together with it: the kernel copies the time
  to that clock every 11 minutes.
- `/var/lib/chrony` is kept: it holds the drift of the clock and the NTS cookies, so the
  next boot skips the key exchange.
- Started without a network, chrony retries after 28 seconds, then twice as long each
  time, up to an hour (pinned source, `ntp_sources.c`); the clock of the board holds
  meanwhile.
- Firewall: nftables instead of iptables, with no open port. `ping` gets an answer and
  the reverse path check keeps its default.
- TCP: `bbr`, and 16 MiB as the maximum of `tcp_wmem`, 4 by default; both act only on
  what the machine sends, and the benchmark holds their gain on a lossy line and to a far
  server.

## Benchmark

- `task bench:network`, about 25 minutes: more than 10 are the default of iwd, which
  looks for a lost network every 5 minutes.
- By cable: the default of NixOS, the slice, and a third machine that answers as the
  Internet, behind netem.
- The certificates of the third are made for the test and valid from 2020: NTS refuses
  one that is not valid yet for the clock of the machine.

  | Measure by cable | Setting |
  | --- | --- |
  | names | the cost of `DNSOverTLS`: after a silence the connection is opened again |
  | clock one hour ahead | the cost of chrony: without NTS it took the same 5 seconds |
  | false clock | NTS: the clocks of the network start to answer one day ahead |
  | upload to a far server | the maximum of `tcp_wmem` |

- By Wi-Fi, three machines: NixOS with iwd and networkd, `saving` and `fast`. `saving`
  against NixOS is the cost of the privacy, `fast` against `saving` the gain of the
  speed.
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
  move the first access point is restarted and the second stopped: one that still
  believes the machine connected refuses it for a second.
- Not measured: the highest speed, which is the one of the simulator (about 250 Mbit/s),
  and the larger send buffer over Wi-Fi, which is measured by cable.
- `DefaultInterface = "mac80211_hwsim"` is only in the benchmark: that driver turns the
  power saving off, and iwd would create the interface again and lose the value the
  benchmark sets.
- The limits, each seen to fail without its rule: the power saving is on for NixOS and
  `saving` and off for `fast`; `fast` has 95 packets of 100 under 10 ms, and finds a
  lost network within 90 seconds.
- `saving` and `fast` upload at 50 Mbit/s or more on the lossy line, with a median wait
  of a packet of 150 ms or less; by cable the slice refuses the false clock and uploads
  at 250 Mbit/s or more.
- The network sees neither the host name, nor the real MAC, nor the names looked up, and
  another network sees another MAC and another DHCPv6 identifier.
- A lost ping, where 10 of 40 may be lost during an upload, a machine that does not
  come back within 10 minutes, or a refused upload fails the run; on the slow line, the
  third refusal: the server of iperf3 is closed between two tests.
- A silence counts to the end of the ping; its errors carry a time too, and are no reply
  (`ping.c`, `print_timestamp`).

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
| ntpd-rs | memory-safe, but 117 seconds to the right time against 5, and 18 MiB against less than one; to look at again when it is faster |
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
- How much battery `saving` gains needs a real card, and so does the latency of `fast`:
  the benchmark measures it with the card asleep between packets, which a real driver may
  not do.
- The IPv6 link-local address keeps the MAC of the network before: iwd changes the MAC
  with the card on, and the kernel does not compute the address again (trial);
  `IPv6LinkLocalAddressGenerationMode = "random"` only adds one.
- The benchmark measures that address without a limit: when it is fixed, the history
  says so.
- A network that blocks port 4460 or UDP gives no time: the clock of the board holds, and
  nothing falls back to a time without authentication.
- The VPN slice is not started: the provider is not chosen, and its key needs a place
  outside the repo.
