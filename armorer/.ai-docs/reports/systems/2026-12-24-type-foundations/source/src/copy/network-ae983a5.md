# Network benchmark

Written by `task bench:network`, in virtual machines without the Internet.

By cable, a machine of the same test answers as the Internet: the resolver, the
clocks and a server. The names cross a line with 20 ms of delay, and the far
server is behind one with 500 Mbit/s and 100 ms.

By Wi-Fi the radios are simulated (`mac80211_hwsim`): the waits are those of the
kernel and of iwd, the speed and the range of a real card are not measured. The
power saving is on from the start, as the kernel asks of a real card; whether
that card then sleeps is up to its driver. The uploads cross the radio and then
a simulated line. The lossy one has 100 Mbit/s, 20 ms of delay and loses 5
packets of 1000; the slow one has 20 Mbit/s, 10 ms of delay and a router that
queues 1000 packets.

## Cable

| Measure | NixOS default | monados |
| --- | --- | --- |
| Name looked up after 20 s of silence, median | 35 ms | 83 ms |
| Name looked up right after another, median | 22 ms | 23 ms |
| Clock one hour ahead, right after, median | 0.34 s | 5.26 s |
| False clock on the network refused | no | yes |
| Upload to a far server, median | 119 Mbit/s | 273 Mbit/s |

## Wi-Fi

### Speed

| Measure | NixOS default | `saving` | `fast` |
| --- | --- | --- | --- |
| Wait of a packet, median | 51 ms | 48 ms | 0.20 ms |
| Wait of a packet, 95 of 100 under | 98 ms | 97 ms | 0.24 ms |
| Wait of a packet during an upload on the slow line, median | 412 ms | 41 ms | 41 ms |
| Upload on the lossy line | 9.28 Mbit/s | 72 Mbit/s | 79 Mbit/s |
| From connecting to an address, median | 148 ms | 159 ms | 150 ms |

### Losing the network

| Measure | NixOS default | `saving` | `fast` |
| --- | --- | --- | --- |
| Network away for a minute, found again after | 29 s | 28 s | 28 s |
| Lost network found again, worst case | 307 s | 307 s | 67 s |
| Silence while moving to another access point, median | 242 ms | 259 ms | 141 ms |

### Privacy

| Measure | NixOS default | `saving` | `fast` |
| --- | --- | --- | --- |
| Host name hidden from the network | no | yes | yes |
| Real MAC hidden from the network | no | yes | yes |
| Names looked up hidden from the network | no | yes | yes |
| Another MAC on another network | no | yes | yes |
| Another DHCPv6 identifier on another network | no | yes | yes |
| Another IPv6 link-local address on another network | no | no | no |

Samples by cable: 5 silences, 10 names in a row, 3 clocks, 3 uploads, 1 false clock.
Samples by Wi-Fi: 100 packets, 40 during an upload, 20 connections, 3 moves, 1 of everything else.
Versions: Linux 6.18.68, NixOS 27.05.20261216.23bf328, iwd 3.12, chrony 4.9.
