<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Network

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the options |
| `addresses.nix` | systemd-networkd and DHCP |
| `dns.nix` | systemd-resolved and Quad9 |
| `firewall.nix` | nftables |
| `tcp.nix` | `bbr` and the send buffer |
| `time.nix` | chrony, its state, and the servers it takes the time from |
| `wifi.nix` | iwd, its state, the privacy and the speed of the Wi-Fi |

## How it works

- `modules/network/`: `monad.network.enable`, turned on by the workstation, and
  `monad.network.wifi`, from its setting `wifi`. It is a slice and not part of
  `core/`, because a server may want another network.
- Addresses: systemd-networkd, already part of systemd, instead of dhcpcd.
  Its state is in `/var/lib/systemd`, which the persistence slice keeps.
- `hardware.facter.detected.dhcp.enable = false`: facter writes one network
  per card of the report (`40-<name>`), which wins over the general rules
  of NixOS (`99-ethernet-default-dhcp`, `99-wireless-client-dhcp`). A
  report that lists the Wi-Fi card under the name it has with iwd
  (`wlan0`) would skip `Anonymize` and the metric that puts the cable
  first. `networking.useDHCP` stays on, the default of NixOS.
- Wi-Fi: iwd. `wheel` controls it through D-Bus (`iwctl`), without `sudo`
  and without polkit. The passwords of the networks are in `/var/lib/iwd`,
  persisted through `monad.persistence.directories`. Without a Wi-Fi card
  the service stays idle and does not fail, so there is no option for it.
- `AddressRandomization = "network"`: the MAC is derived from the name of
  the network and the real address (`iwd.config(5)`), so it is hidden, and
  the same at every connection to one network. `Anonymize` (RFC 7844) keeps
  the host name out of the DHCP requests; `systemd.network(5)` wants it
  only with a random MAC, so it is set for Wi-Fi and not for the cable.
- `Anonymize` acts on DHCPv4 only. Over DHCPv6 the network still got the host
  name and the same DUID on two networks, which links them whatever the MAC.
  `SendHostname = false` and `DUIDType = "link-layer"` fix both: the DUID then
  comes from the MAC of that network.
- The cable does not send the host name either, over DHCPv4 and DHCPv6
  (`SendHostname = false` in `addresses.nix`). In a VM the name was in the
  packets without it, and in none with it. The router of a home no longer
  lists the machine by name.
- `wifi = "fast"` sets two things, `saving` leaves both to their default:
  - `PowerSaveDisable = "*"`: the card never sleeps, for a lower latency. The
    kernel turns the power saving on by default (`CFG80211_DEFAULT_PS=y`);
  - `MaximumPeriodicScanInterval = 60`: after a lost network iwd looks for it
    at 10, 20, 40… seconds, up to 300. Measured in the VM with the network back
    right after a scan, 350 seconds later: 290 seconds to reconnect with the
    default, 59 with 60. `docs/benchmarks/network.md` has the last measure. No
    gain was measured after a short absence. Less than 60 gains little: after
    a failed connection iwd ignores that access point for 60 seconds
    (`InitialTimeout`), and each scan takes about 4 seconds of a radio often
    shared with Bluetooth.
- The width of the channel and the standard (up to Wi-Fi 7 and 320 MHz) are
  negotiated by the card, the kernel and the access point: no setting raises
  them. iwd 3.12 has no MLO, the use of more bands at once (no trace of it in
  its sources).
- Every setting of `iwd.config(5)` 3.12 was read; the others keep their default.
- DNS: systemd-resolved, with Quad9 over TLS, always (the user decided).
  `Domains = [ "~." ]` sends every name to Quad9 and none to the DNS
  server of the network. Quad9 validates DNSSEC (it refused
  `dnssec-failed.org`), so resolved does not do it again.
- A network that blocks port 853 resolves no name. The way out, as root,
  until `resolvectl revert <interface>`:
  `resolvectl domain <interface> '~.'` and
  `resolvectl dnsovertls <interface> no`.
- LLMNR and mDNS are off: with them resolved listens on ports 5353 and
  5355 of every interface. Names in `.local`, such as printers, do not
  resolve.
- Time: chrony with NTS, always. Plain NTP, which systemd-timesyncd speaks, is
  not authenticated: whoever controls the network can move the clock, and with
  it what counts as an expired certificate.
  - Four operators, one server each, so none of them decides alone: TimeNL
    (the Dutch registry), Netnod (Sweden), PTB (the metrology institute of
    Germany) and Cloudflare. Each one documents its NTS, and all four answered
    from a PC. In the VM PTB never did, through the network of QEMU.
  - The NixOS module writes `pool` instead of `server` for a name that holds
    "pool", so TimeNL is `any.time.nl` and not `ntppool1.time.nl`.
  - `rtcsync` instead of `enableRTCTrimming`, the default of NixOS: the kernel
    copies the time to the clock of the board every 11 minutes, as in the
    example for a client in `chrony.conf(5)`. The default corrects that clock
    only past 30 seconds of error.
  - `/var/lib/chrony` is persisted: it holds the drift of the clock and the NTS
    cookies, so the next boot skips the key exchange.
  - Measured in a VM, one run each, from the start of the service: 5 seconds
    with chrony, 33 with timesyncd, 117 with ntpd-rs. With the clock one hour
    ahead, as Windows can leave it, 8 seconds, the clock of the board included.
  - Started without a network, chrony looks for the servers again after 28
    seconds, then after twice as long each time, up to an hour (`ntp_sources.c`).
    With the network back after about 90 seconds the time was right 105 seconds
    later. Until then the clock of the board holds.
- Firewall: nftables instead of iptables, with no open port. `ping` gets an
  answer, the default of NixOS.
- TCP: `bbr`, and 16 MiB as the maximum of `tcp_wmem` (4 MiB by default).
  Both act only on what the machine sends. Measured on kernel 6.18.67 in a
  VM, through network namespaces with netem at 1 Gbit/s: with 0.5% of loss
  and a round trip of 20 ms, 840–923 Mbit/s with `bbr` and 11–145 without;
  with a round trip of 100 ms, about 700 Mbit/s with the larger buffer and
  about 200 without.
- Verified by booting the VM, with two simulated cards (`mac80211_hwsim`)
  and a WPA3 access point: the connection as `vader` without `sudo`, no
  host name in the DHCP requests, the cable preferred, iwd back on the
  network by itself after a restart with the same MAC, no packet to the
  DNS server of the network, no port open outside loopback, no failed
  unit. With IPv6 too: no host name over DHCPv6, and another DUID on another
  network.

## Benchmark

- `task bench:network` takes about 25 minutes: more than 10 are the default of
  iwd, which looks for a lost network every 5 minutes.
- By cable there are two machines, the default of NixOS and the slice, and a third
  one that answers as the Internet: the resolver, the clocks and a far server. Its
  names and addresses are read from the other two. Its certificates are made for
  the test and valid from 2020: NTS refuses one that is not valid yet for the
  clock of the machine.
- What each measure by cable is there for:

  | Measure | Setting |
  | --- | --- |
  | names | the cost of `DNSOverTLS`: after a silence the connection is opened again |
  | clock one hour ahead | the cost of chrony: without NTS it takes the same 5 seconds |
  | false clock | NTS: the clocks of the network start to answer one day ahead |
  | upload to a far server | the maximum of `tcp_wmem` |

- By Wi-Fi there are three machines: NixOS with iwd and networkd, `saving` and
  `fast`. `saving` against NixOS is the cost of the privacy, `fast` against
  `saving` is the gain of the speed.
- Each of the three has three simulated radios (`mac80211_hwsim`). Two are in a
  network namespace with their access points, the DHCP server and the DNS
  server, so the packets cross the radio and not the loopback. A cable leads
  from there to a server in another namespace, through `netem`, which gives it
  the delay, the losses and the queue of a real line. The network card of QEMU
  is off: with it the uploads left the radio aside.
- What each measure by Wi-Fi is there for:

  | Measure | Setting |
  | --- | --- |
  | wait of a packet | `PowerSaveDisable` |
  | wait during an upload, upload on a lossy line | `bbr` |
  | lost network, worst case | `MaximumPeriodicScanInterval` |
  | host name, MAC, DHCPv6 identifier | `Anonymize`, `SendHostname`, `AddressRandomization`, `DUIDType` |
  | names looked up | Quad9 over TLS |
  | IPv6 link-local address | none yet: it is an open point of the network |
  | time to get an address, network away for a minute, moving to another access point | the basic measures of a Wi-Fi |

- The signal of an access point is `rx_rssi` in the debugfs of its radio. Both
  are on at the first connection, and the machine then moves about 5 seconds
  after the signal drops. In a trial with the second one turned on later it did
  not move within 32 seconds; the reason was not looked for. After each move
  the first access point is restarted: one that still believes the machine
  connected refuses it for a second (status 30 of hostapd).
- Not measured: the highest speed, which is the one of the simulator (about 250
  Mbit/s), and the larger send buffer, which gave no difference at that speed
  with a round trip of 100 ms: it is measured by cable.
- `DefaultInterface = "mac80211_hwsim"` is only in the benchmark: that driver
  turns the power saving off, unlike the kernel for a real card, and iwd would
  create the interface again and lose the value set by the benchmark.
- The limits, each seen to fail when its rule is removed: `fast` keeps the card
  awake, with 95 packets of 100 under 10 ms, and finds a lost network within 90
  seconds; `saving` and `fast` upload at 50 Mbit/s or more on the lossy line,
  and during an upload a packet waits 150 ms or less; the network sees neither
  the host name, nor the real MAC, nor the names looked up, and another network
  sees another MAC and another DHCPv6 identifier. The limit of 90 seconds was
  checked against the default, which takes 307. By cable the slice refuses the
  false clock, and uploads at 250 Mbit/s or more to the far server.

## When another setting is worth it

| Setting | When |
| --- | --- |
| `General.Country` | a card that does not manage the country by itself (the recent Intel ones and `ath12k` do) and a 6 GHz network: in the VM there is no 6 GHz channel before the first connection, and 24 with `CH` |
| `General.RoamThreshold`, `RoamThreshold5G` | several access points, and the machine stays on a far one |
| `Rank.BandModifier5GHz`, `BandModifier6GHz` | iwd picks the slower band; it already ranks by the estimated speed |
| `General.ManagementFrameProtection = 2` | every network used has WPA3 or protected frames; the others no longer connect |
| `General.DisableANQP = false` | Hotspot 2.0 networks; off by default because some drivers crash |
| `DriverQuirks.*` | a driver with that very problem, never `"*"` besides `PowerSaveDisable` |

## Open points

- A real Wi-Fi card, IPv6 and the login page of a public network are not
  tested.
- How much battery `saving` gains needs a real card, and so does the latency of
  `fast`: the benchmark measures it with the card asleep between packets, which
  a real driver may not do.
- The IPv6 link-local address keeps the MAC of the network before: iwd changes
  the MAC with the card on, and the kernel does not compute the address again.
  `IPv6LinkLocalAddressGenerationMode = "random"` adds one and keeps the old.
  Seen in the VM, to check on a real card. The network benchmark measures it
  without a limit: when it is fixed, the history says so.
- A network that blocks port 4460 or UDP gives no time: the clock of the board
  holds, and nothing falls back to a time without authentication.
- The VPN is a slice of its own, not started: the provider is not chosen,
  and its key needs a place outside the repo.
