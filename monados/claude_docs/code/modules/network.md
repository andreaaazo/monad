<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Network

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema |
| `addresses.nix` | systemd-networkd and DHCP |
| `dns.nix` | systemd-resolved and Quad9 |
| `firewall.nix` | nftables |
| `tcp.nix` | `bbr` and the send buffer |
| `time.nix` | chrony, its state, and the servers it takes the time from |
| `wifi.nix` | iwd, its state, the privacy and the speed of the Wi-Fi |
| `tests.nix` | the unit tests of both modes of the Wi-Fi |

## How it works

- `modules/network/`: `monad.network.enable`, turned on by the workstation, which passes
  its setting `wifi`. A slice and not part of `core/`, because a server may want another
  network. The VPN will be a slice of its own: another capability, and an optional one.
- Addresses: systemd-networkd, already part of systemd, for the addresses and the routes
  of the cable and the Wi-Fi, one owner for both; no NetworkManager, about 80 MiB more
  with ModemManager. Its state is in `/var/lib/systemd`, which the persistence slice
  keeps. `networking.useDHCP` stays on, the default of NixOS.
- `hardware.facter.detected.dhcp.enable = false`: facter writes one network per card of
  the report (`40-<name>`), which wins over the general rules of NixOS
  (`99-ethernet-default-dhcp`, `99-wireless-client-dhcp`). A report that lists the Wi-Fi
  card under the name it has with iwd (`wlan0`) would skip `Anonymize` and the metric
  that puts the cable first.
- Wi-Fi: iwd. `wheel` controls it through D-Bus (`iwctl`), without `sudo` and without
  polkit (the `wheel` policy of `iwd-dbus.conf` of iwd 3.12). The passwords of the
  networks are in `/var/lib/iwd`, kept through `monad.persistence.directories`. Without a
  Wi-Fi card the service stays idle and does not fail, so there is no option for it.
- `AddressRandomization = "network"`: the MAC is derived from the name of the network and
  the real address (`iwd.config(5)`), so it is hidden, and the same at every connection to
  one network. `Anonymize` (RFC 7844) keeps the host name out of the DHCP requests;
  `systemd.network(5)` wants it only with a random MAC, so it is set for Wi-Fi and not for
  the cable.
- `Anonymize` acts on DHCPv4 only. Over DHCPv6 the network still got the host name and the
  same DUID on two networks, which links them whatever the MAC. `SendHostname = false`
  and `DUIDType = "link-layer"` fix both: the DUID then comes from the MAC of that network.
- The cable does not send the host name either, over DHCPv4 and DHCPv6. In a VM the name
  was in the packets without it, and in none with it: the router of a home no longer
  lists the machine by name.
- `wifi = "fast"` sets two things; `saving` leaves both to their default:
  - `PowerSaveDisable = "*"`: the card never sleeps, for a lower latency. The kernel turns
    the power saving on by default (`CFG80211_DEFAULT_PS=y`);
  - `MaximumPeriodicScanInterval = 60`: after a lost network iwd looks for it at 10, 20,
    40… seconds, up to 300. Measured in a VM with the network back right after a scan,
    350 seconds later: 290 seconds to reconnect with the default, 59 with 60. No gain was
    measured after a short absence. Less than 60 gains little: after a failed connection
    iwd ignores that access point for 60 seconds (`InitialTimeout`), and each scan takes
    about 4 seconds of a radio often shared with Bluetooth.
- The width of the channel and the standard (up to Wi-Fi 7 and 320 MHz) are negotiated by
  the card, the kernel and the access point: no setting raises them. iwd 3.12, the pinned
  one, has no MLO, the use of more bands at once (no trace of it in its sources). Every
  setting of its `iwd.config(5)` was read; the others keep their default.
- DNS: systemd-resolved sends every name to Quad9 over TLS, always (the user decided).
  `Domains = [ "~." ]` sends none to the DNS server of the network. Quad9 validates DNSSEC
  (it refused `dnssec-failed.org`), so resolved does not do it again.
- A network that blocks port 853 resolves no name. The way out, as root, until
  `resolvectl revert <interface>`: `resolvectl domain <interface> '~.'` and `resolvectl
  dnsovertls <interface> no`.
- LLMNR and mDNS are off (the user decided): with them resolved listens on ports 5353 and
  5355 of every interface. Names in `.local`, such as printers, do not resolve.
- Time: chrony with NTS, always. Plain NTP, which systemd-timesyncd speaks, is not
  authenticated: whoever controls the network can move the clock, and with it what counts
  as an expired certificate.
  - Four operators, one server each, so none of them decides alone: TimeNL (the Dutch
    registry), Netnod (Sweden), PTB (the metrology institute of Germany) and Cloudflare.
    Each one documents its NTS, and all four answered from a PC. In a VM PTB never did,
    through the network of QEMU.
  - The NixOS module writes `pool` instead of `server` for a name that holds "pool"
    (`chrony.nix`), so TimeNL is `any.time.nl` and not `ntppool1.time.nl`.
  - The clock of the board stays in UTC, and `rtcsync` replaces `enableRTCTrimming`, the
    default of NixOS, which the module refuses together with it: the kernel copies the
    time to that clock every 11 minutes, as in the example for a client in
    `chrony.conf(5)`. The default corrects it only past 30 seconds of error.
  - `/var/lib/chrony` is kept: it holds the drift of the clock and the NTS cookies, so the
    next boot skips the key exchange.
  - Measured in a VM, one run each, from the start of the service: 5 seconds with chrony,
    33 with timesyncd, 117 with ntpd-rs. With the clock one hour ahead, as Windows can
    leave it, 8 seconds, the clock of the board included.
  - Started without a network, chrony looks for the servers again after 28 seconds, then
    after twice as long each time, up to an hour (`ntp_sources.c`). With the network back
    after about 90 seconds the time was right 105 seconds later. Until then the clock of
    the board holds.
- Firewall: nftables instead of iptables, with no open port. `ping` gets an answer and the
  reverse path check keeps its default, both the defaults of NixOS.
- TCP: `bbr`, and 16 MiB as the maximum of `tcp_wmem` (4 MiB by default); the rest keeps
  its default. Both act only on what the machine sends. Measured on kernel 6.18.67 in a
  VM, through network namespaces with netem at 1 Gbit/s: with 0.5% of loss and a round
  trip of 20 ms, 840–923 Mbit/s with `bbr` and 11–145 without; with a round trip of 100
  ms, about 700 Mbit/s with the larger buffer and about 200 without.
- Verified by booting a VM, with two simulated cards (`mac80211_hwsim`) and a WPA3 access
  point: the connection as the person without `sudo`, no host name in the DHCP requests,
  the cable preferred, iwd back on the network by itself after a restart with the same
  MAC, no packet to the DNS server of the network, no port open outside loopback, no
  failed unit. With IPv6 too: no host name over DHCPv6, and another DUID on another
  network.

## Benchmark

- `task bench:network`, about 25 minutes: more than 10 are the default of iwd, which
  looks for a lost network every 5 minutes.
- By cable, two machines, the default of NixOS and the slice, and a third one that
  answers as the Internet: the resolver, the clocks and a far server, behind netem. Its
  names and addresses are read from the other two. Its certificates are made for the test
  and valid from 2020: NTS refuses one that is not valid yet for the clock of the machine.

  | Measure by cable | Setting |
  | --- | --- |
  | names | the cost of `DNSOverTLS`: after a silence the connection is opened again |
  | clock one hour ahead | the cost of chrony: without NTS it took the same 5 seconds |
  | false clock | NTS: the clocks of the network start to answer one day ahead |
  | upload to a far server | the maximum of `tcp_wmem` |

- By Wi-Fi, three machines: NixOS with iwd and networkd, `saving` and `fast`. `saving`
  against NixOS is the cost of the privacy, `fast` against `saving` the gain of the speed.
- Each has three simulated radios (`mac80211_hwsim`). Two are in a network namespace with
  their access points, the DHCP server and the DNS server, so the packets cross the radio
  and not the loopback. A cable leads from there to a server in another namespace,
  through netem, which gives it the delay, the losses and the queue of a real line. The
  network card of QEMU is off: with it the uploads left the radio aside.

  | Measure by Wi-Fi | Setting |
  | --- | --- |
  | wait of a packet | `PowerSaveDisable` |
  | wait during an upload, upload on a lossy line | `bbr` |
  | lost network, worst case | `MaximumPeriodicScanInterval` |
  | host name, MAC, DHCPv6 identifier | `Anonymize`, `SendHostname`, `AddressRandomization`, `DUIDType` |
  | names looked up | Quad9 over TLS |
  | IPv6 link-local address | none yet: an open point below |
  | time to get an address, network away for a minute, moving to another access point | the basic measures of a Wi-Fi |

- The signal of an access point is `rx_rssi` in the debugfs of its radio. The machine moves
  when the signal of the first drops; after each move the first access point is restarted
  and the second stopped: one that still believes the machine connected refuses it for a
  second (status 30 of hostapd, seen in a trial).
- Not measured: the highest speed, which is the one of the simulator (about 250 Mbit/s),
  and the larger send buffer, which gave no difference at that speed with a round trip of
  100 ms: it is measured by cable.
- `DefaultInterface = "mac80211_hwsim"` is only in the benchmark: that driver turns the
  power saving off, unlike the kernel for a real card, and iwd would create the interface
  again and lose the value set by the benchmark.
- The limits, each seen to fail when its rule is removed: the power saving is on for
  NixOS and `saving` and off for `fast`; `fast` has 95 packets of 100 under 10 ms, and
  finds a lost network within 90 seconds (the default took 307); `saving` and `fast`
  upload at 50 Mbit/s or more on the lossy line, and during an upload the median wait of
  a packet is 150 ms or less; the network sees neither the host name, nor the real MAC,
  nor the names looked up, and another network sees another MAC and another DHCPv6
  identifier. By cable the slice refuses the false clock, and uploads at 250 Mbit/s or
  more to the far server. A lost ping (10 of 40 may be lost during an upload), or a
  machine that does not come back within 10 minutes, fails the run.

## When another setting is worth it

| Setting | When |
| --- | --- |
| `General.Country` | a card that does not manage the country by itself (the recent Intel ones and `ath12k` do) and a 6 GHz network: in a VM there was no 6 GHz channel before the first connection, and 24 with `CH` |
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
| `SystemdEncrypt` of iwd | its manual calls it highly experimental, with no way back; the disk is already encrypted |
| ntpd-rs | memory-safe, but 117 seconds to the right time against 5, and 18 MiB against less than one; to look at again when it is faster |
| The NTP pool of NixOS | volunteers, without NTS |
| networkd-dispatcher, to wake chrony when the network comes up | one more daemon, in Python, to shorten a wait during which the clock of the board is right |
| The clock of the board in local time, for Windows | it breaks with daylight saving time; Windows can be told to use UTC |
| `fq` as the default qdisc | with `bbr`, the same speed as the default `fq_codel` in three runs each |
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
  with the card on, and the kernel does not compute the address again.
  `IPv6LinkLocalAddressGenerationMode = "random"` adds one and keeps the old. Seen in a
  VM, to check on a real card. The benchmark measures it without a limit: when it is
  fixed, the history says so.
- A network that blocks port 4460 or UDP gives no time: the clock of the board holds, and
  nothing falls back to a time without authentication.
- The VPN slice is not started: the provider is not chosen, and its key needs a place
  outside the repo.
