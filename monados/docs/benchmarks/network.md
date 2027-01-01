# Network benchmark

Measured on 2027-01-01, at `9343766f1606`, on `Intel(R) Xeon(R) Platinum 8370C CPU @ 2.80GHz`.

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
| Name looked up after 20 s of silence, median | 28 ms | 85 ms |
| Name looked up right after another, median | 27 ms | 30 ms |
| Clock one hour ahead, right after, median | 0.36 s | 5.17 s |
| False clock on the network refused | no | yes |
| Upload to a far server, median | 66 Mbit/s | 254 Mbit/s |

## Wi-Fi

### Speed

| Measure | NixOS default | `saving` | `fast` |
| --- | --- | --- | --- |
| Wait of a packet, median | 53 ms | 52 ms | 0.26 ms |
| Wait of a packet, 95 of 100 under | 98 ms | 98 ms | 0.72 ms |
| Wait of a packet during an upload on the slow line, median | 408 ms | 44 ms | 40 ms |
| Upload on the lossy line | 7.32 Mbit/s | 90 Mbit/s | 88 Mbit/s |
| From connecting to an address, median | 144 ms | 145 ms | 156 ms |

### Losing the network

| Measure | NixOS default | `saving` | `fast` |
| --- | --- | --- | --- |
| Network away for a minute, found again after | 28 s | 29 s | 27 s |
| Lost network found again, worst case | 307 s | 307 s | 67 s |
| Silence while moving to another access point, median | 263 ms | 260 ms | 144 ms |

### Privacy

| Measure | NixOS default | `saving` | `fast` |
| --- | --- | --- | --- |
| Host name hidden from the network | no | yes | yes |
| Real MAC hidden from the network | no | yes | yes |
| Names looked up hidden from the network | no | yes | yes |
| Another MAC on another network | no | yes | yes |
| Another DHCPv6 identifier on another network | no | yes | yes |
| MAC of the last network hidden in the IPv6 link-local address | no | yes | yes |
| Another IPv6 link-local address on another network | no | no | no |

Samples by cable: 5 silences, 10 names in a row, 3 clocks, 3 uploads, 1 false clock.
Samples by Wi-Fi: 100 packets, 40 during an upload, 20 connections, 3 moves, 1 of everything else.
Versions: Linux 6.18.71, NixOS 27.05.20261229.0a961f2, iwd 3.12, machines 6bcfa7360d1a, measures fcc634f9a711, chrony 4.9.

## History

An entry is added when a setting, the list of the measures or the ruler changes,
or when a result that does not depend on the speed of the machine moves by at
least 10%. The ruler is the code that measures, the machines it runs on with the
NixOS beside monados, and the programs it writes: when it changes, no result is
called better or worse.
The other results are compared only with those of the same processor, through
their difference from the default of the same run, shown in brackets.

A run out of a limit gets an entry too, when the one before is within them or
when it differs, and no run is ever compared with it: each stands against the
last one within the limits. A loss of speed within them is told to nobody:
monadOS Compare measures one that is suspected.

### 2027-01-01, `9343766f1606`

Measured on `Intel(R) Xeon(R) Platinum 8370C CPU @ 2.80GHz` and not on `AMD EPYC 7763 64-Core Processor`: the speeds are not compared.

Ruler:

- measures from `045cf6990d82` to `fcc634f9a711`
- machines set to `6bcfa7360d1a`

Settings:

- `chrony.extraConfig` from `rtcsync` to `pool any.time.nl iburst maxdelay 1 maxntsretry 10 maxsources 1 maxunreach 1 nts
pool nts.netnod.se iburst maxdelay 1 maxntsretry 10 maxsources 1 maxunreach 1 nts
pool ptbtime1.ptb.de iburst maxdelay 1 maxntsretry 10 maxsources 1 maxunreach 1 nts
pool time.cloudflare.com iburst maxdelay 1 maxntsretry 10 maxsources 1 maxunreach 1 nts
maxdrift 500
minsources 2
nocerttimecheck 1
nosystemcert
ntstrustedcerts /etc/ssl/certs/ca-certificates.crt
rtcsync
` (cable)
- `chrony.servers` without `any.time.nl`, without `nts.netnod.se`, without `ptbtime1.ptb.de`, without `time.cloudflare.com` (cable)
- `ipv6.ipv6AcceptRAConfig.RouteMetric` set to `1025` (saving, fast)
- `ipv6.ipv6AcceptRAConfig.Token` set to `prefixstable` (saving, fast)
- `ipv6.networkConfig.DHCP` set to `yes` (saving, fast)
- `ipv6.networkConfig.IPv6LinkLocalAddressGenerationMode` set to `random` (saving, fast)
- `ipv6.networkConfig.IPv6PrivacyExtensions` set to `true` (saving, fast)

Versions:

- Linux from `6.18.68` to `6.18.71`
- NixOS from `27.05.20261216.23bf328` to `27.05.20261229.0a961f2`

New measures:

- Privacy: MAC of the last network hidden in the IPv6 link-local address

The ruler changed: nothing here is called better or worse.

### 2026-12-25, `d797dcb1d459`

Measured on `AMD EPYC 7763 64-Core Processor` and not on `INTEL(R) XEON(R) PLATINUM 8573C`: the speeds are not compared.

No result moved clearly.

### 2026-12-25, `045cf6990d82`

Measured on `INTEL(R) XEON(R) PLATINUM 8573C` and not on `Intel(R) Xeon(R) 6975P-C`: the speeds are not compared.

Ruler:

- measures from `dca72a4411ff` to `045cf6990d82`

The ruler changed: nothing here is called better or worse.

### 2026-12-25, `b723b4b91d50`

Measured on `Intel(R) Xeon(R) 6975P-C` and not on `INTEL(R) XEON(R) PLATINUM 8573C`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Speed: Upload on the lossy line | `saving` | 90 Mbit/s | 61 Mbit/s | worse |
| Losing the network: Silence while moving to another access point, median | `fast` | 142 ms | 255 ms | worse |

### 2026-12-25, `aee5b8d4da27`

Measured on `INTEL(R) XEON(R) PLATINUM 8573C` and not on `AMD EPYC 9V74 80-Core Processor`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Losing the network: Silence while moving to another access point, median | `fast` | 242 ms | 142 ms | better |

### 2026-12-25, `964dca4540a2`

Measured on `AMD EPYC 9V74 80-Core Processor` and not on `AMD EPYC 9V45 96-Core Processor`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Speed: Wait of a packet during an upload on the slow line, median | NixOS default | 10 ms | 405 ms | worse |

### 2026-12-25, `933f2e1ed7b0`

Measured on `AMD EPYC 9V45 96-Core Processor` and not on `INTEL(R) XEON(R) PLATINUM 8573C`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Speed: Wait of a packet during an upload on the slow line, median | NixOS default | 406 ms | 10 ms | better |

### 2026-12-24, `e673e84edd6c`

Measured on `INTEL(R) XEON(R) PLATINUM 8573C` and not on `Intel(R) Xeon(R) 6975P-C`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Speed: Upload on the lossy line | `fast` | 58 Mbit/s | 88 Mbit/s | better |
| Losing the network: Silence while moving to another access point, median | `fast` | 256 ms | 143 ms | better |

### 2026-12-24, `241ad194160e`

Measured on `Intel(R) Xeon(R) 6975P-C` and not on `AMD EPYC 9V74 80-Core Processor`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Speed: Upload on the lossy line | `saving` | 92 Mbit/s | 64 Mbit/s | worse |
| Speed: Upload on the lossy line | `fast` | 94 Mbit/s | 58 Mbit/s | worse |
| Losing the network: Silence while moving to another access point, median | `fast` | 140 ms | 256 ms | worse |

### 2026-12-24, `760cdc5ac249`

Measured on `AMD EPYC 9V74 80-Core Processor` and not on `Intel(R) Xeon(R) 6973P-C`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Speed: Upload on the lossy line | `fast` | 72 Mbit/s | 94 Mbit/s | better |
| Losing the network: Silence while moving to another access point, median | `fast` | 255 ms | 140 ms | better |

### 2026-12-24, `123ed705bd33`

Measured on `Intel(R) Xeon(R) 6973P-C` and not on `AMD EPYC 7763 64-Core Processor`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Losing the network: Silence while moving to another access point, median | `fast` | 139 ms | 255 ms | worse |

### 2026-12-24, `cbfe15042d31`

Measured on `AMD EPYC 7763 64-Core Processor` and not on `AMD EPYC 9V74 80-Core Processor`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Speed: Upload on the lossy line | `saving` | 92 Mbit/s | 71 Mbit/s | worse |

### 2026-12-24, `acc0f577e531`

Measured on `AMD EPYC 9V74 80-Core Processor` and not on `AMD EPYC 7763 64-Core Processor`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Speed: Upload on the lossy line | `saving` | 67 Mbit/s | 92 Mbit/s | better |

### 2026-12-24, `7c5d8276f7b2`

Measured on `AMD EPYC 7763 64-Core Processor` and not on `AMD EPYC 9V74 80-Core Processor`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Speed: Upload on the lossy line | `saving` | 92 Mbit/s | 67 Mbit/s | worse |

### 2026-12-24, `d2426cb33b0c`

Measured on `AMD EPYC 9V74 80-Core Processor` and not on `Intel(R) Xeon(R) 6975P-C`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Speed: Upload on the lossy line | `saving` | 61 Mbit/s | 92 Mbit/s | better |
| Speed: Upload on the lossy line | `fast` | 62 Mbit/s | 93 Mbit/s | better |

### 2026-12-24, `4c57408eebd8`

Measured on `Intel(R) Xeon(R) 6975P-C` and not on `AMD EPYC 9V45 96-Core Processor`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Speed: Upload on the lossy line | `saving` | 97 Mbit/s | 61 Mbit/s | worse |
| Speed: Upload on the lossy line | `fast` | 94 Mbit/s | 62 Mbit/s | worse |

### 2026-12-23, `b6a0c2b51966`

Measured on `AMD EPYC 9V45 96-Core Processor` and not on `INTEL(R) XEON(R) PLATINUM 8573C`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Speed: Upload on the lossy line | `saving` | 75 Mbit/s | 97 Mbit/s | better |

### 2026-12-23, `e4bcc9b8e7d1`

Measured on `INTEL(R) XEON(R) PLATINUM 8573C` and not on `AMD EPYC 9V45 96-Core Processor`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Cable: Upload to a far server, median | monados | 388 Mbit/s | 280 Mbit/s | worse |

### 2026-12-23, `d7e41ac4ac2f`

Measured on `AMD EPYC 9V45 96-Core Processor` and not on `Intel(R) Xeon(R) 6973P-C`: the speeds are not compared.

No result moved clearly.

### 2026-12-23, `ef248d1768d9`

Measured on `Intel(R) Xeon(R) 6973P-C` and not on `AMD EPYC 7763 64-Core Processor`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Losing the network: Silence while moving to another access point, median | `fast` | 142 ms | 248 ms | worse |

### 2026-12-23, `6a841d768a4b`

Measured on `AMD EPYC 7763 64-Core Processor` and not on `Intel(R) Xeon(R) 6975P-C`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Losing the network: Silence while moving to another access point, median | `fast` | 256 ms | 142 ms | better |

### 2026-12-23, `449e86fc545a`

Measured on `Intel(R) Xeon(R) 6975P-C` and not on `AMD EPYC 9V74 80-Core Processor`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Speed: Upload on the lossy line | `saving` | 94 Mbit/s | 60 Mbit/s | worse |
| Speed: Upload on the lossy line | `fast` | 91 Mbit/s | 61 Mbit/s | worse |

### 2026-12-23, `127a2a5da568`

Measured on `AMD EPYC 9V74 80-Core Processor` and not on `AMD EPYC 7763 64-Core Processor`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Speed: Upload on the lossy line | `saving` | 72 Mbit/s | 94 Mbit/s | better |

### 2026-12-23, `9ed757370ff2`

Measured on `AMD EPYC 7763 64-Core Processor` and not on `INTEL(R) XEON(R) PLATINUM 8573C`: the speeds are not compared.

No result moved clearly.

### 2026-12-23, `c306a345b8cc`

Measured on `INTEL(R) XEON(R) PLATINUM 8573C` and not on `Intel(R) Xeon(R) 6975P-C`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Losing the network: Silence while moving to another access point, median | `fast` | 260 ms | 146 ms | better |

### 2026-12-23, `10edb6528a28`

Measured on `Intel(R) Xeon(R) 6975P-C` and not on `AMD EPYC 7763 64-Core Processor`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Losing the network: Silence while moving to another access point, median | `fast` | 143 ms | 260 ms | worse |

### 2026-12-22, `3fc2de23bb46`

Measured on `AMD EPYC 7763 64-Core Processor` and not on `INTEL(R) XEON(R) PLATINUM 8573C`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Losing the network: Silence while moving to another access point, median | `fast` | 263 ms | 143 ms | better |

### 2026-12-22, `76efbf521754`

Measured on `INTEL(R) XEON(R) PLATINUM 8573C` and not on `AMD EPYC 9V45 96-Core Processor`: the speeds are not compared.

No result moved clearly.

### 2026-12-22, `661aba4e417d`

Measured on `AMD EPYC 9V45 96-Core Processor` and not on `Intel(R) Xeon(R) 6975P-C`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Speed: Upload on the lossy line | `saving` | 58 Mbit/s | 86 Mbit/s | better |
| Speed: Upload on the lossy line | `fast` | 62 Mbit/s | 94 Mbit/s | better |

### 2026-12-22, `33bae0dc3887`

Measured on `Intel(R) Xeon(R) 6975P-C` and not on `AMD EPYC 7763 64-Core Processor`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Losing the network: Silence while moving to another access point, median | `fast` | 255 ms | 145 ms | better |

### 2026-12-22, `bafc847c6586`

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Speed: Wait of a packet during an upload on the slow line, median | NixOS default | 10 ms | 411 ms | worse |
| Losing the network: Silence while moving to another access point, median | `fast` | 141 ms | 255 ms | worse |

### 2026-12-21, `049947d3d9c8`

Measured on `AMD EPYC 7763 64-Core Processor` and not on `Intel(R) Xeon(R) Platinum 8370C CPU @ 2.80GHz`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Speed: Wait of a packet during an upload on the slow line, median | NixOS default | 406 ms | 10 ms | better |
| Speed: Upload on the lossy line | `saving` | 96 Mbit/s | 72 Mbit/s | worse |
| Speed: Upload on the lossy line | `fast` | 94 Mbit/s | 73 Mbit/s | worse |
| Losing the network: Silence while moving to another access point, median | `fast` | 261 ms | 141 ms | better |

### 2026-12-21, `7b7a16708b91`

Measured on `Intel(R) Xeon(R) Platinum 8370C CPU @ 2.80GHz` and not on `Intel(R) Xeon(R) 6975P-C`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Cable: Upload to a far server, median | NixOS default | 178 Mbit/s | 76 Mbit/s | worse |
| Speed: Upload on the lossy line | `saving` | 62 Mbit/s | 96 Mbit/s | better |
| Speed: Upload on the lossy line | `fast` | 60 Mbit/s | 94 Mbit/s | better |

### 2026-12-21, `cdefc54e598b`

Measured on `Intel(R) Xeon(R) 6975P-C` and not on `AMD EPYC 9V45 96-Core Processor`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Speed: Upload on the lossy line | `saving` | 91 Mbit/s | 62 Mbit/s | worse |
| Speed: Upload on the lossy line | `fast` | 96 Mbit/s | 60 Mbit/s | worse |

### 2026-12-21, `8290765fd79a`

Measured on `AMD EPYC 9V45 96-Core Processor` and not on `AMD EPYC 7763 64-Core Processor`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Cable: Upload to a far server, median | monados | 273 Mbit/s | 383 Mbit/s | better |
| Speed: Upload on the lossy line | `fast` | 73 Mbit/s | 96 Mbit/s | better |

### 2026-12-21, `39156dbaf3ab`

Measured on `AMD EPYC 7763 64-Core Processor` and not on `INTEL(R) XEON(R) PLATINUM 8573C`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Losing the network: Silence while moving to another access point, median | `fast` | 248 ms | 141 ms | better |

### 2026-12-19, `488526915a16`

Measured on `INTEL(R) XEON(R) PLATINUM 8573C` and not on `AMD EPYC 7763 64-Core Processor`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Losing the network: Silence while moving to another access point, median | `fast` | 146 ms | 248 ms | worse |

### 2026-12-19, `fdd264ddfa1d`

Measured on `AMD EPYC 7763 64-Core Processor` and not on `Intel(R) Xeon(R) 6975P-C`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Losing the network: Silence while moving to another access point, median | `fast` | 260 ms | 146 ms | better |

### 2026-12-19, `0db1925212bf`

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Losing the network: Silence while moving to another access point, median | `fast` | 143 ms | 260 ms | worse |

### 2026-12-19, `a2a46b1ffd4a`

Measured on `Intel(R) Xeon(R) 6975P-C` and not on `INTEL(R) XEON(R) PLATINUM 8573C`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Losing the network: Silence while moving to another access point, median | `fast` | 271 ms | 143 ms | better |

### 2026-12-19, `74344eda6e8a`

Measured on `INTEL(R) XEON(R) PLATINUM 8573C` and not on `AMD EPYC 9V45 96-Core Processor`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Speed: Upload on the lossy line | `saving` | 93 Mbit/s | 69 Mbit/s | worse |

### 2026-12-19, `6d21e184574d`

Measured on `AMD EPYC 9V45 96-Core Processor` and not on `AMD EPYC 7763 64-Core Processor`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Speed: Upload on the lossy line | `saving` | 73 Mbit/s | 93 Mbit/s | better |

### 2026-12-19, `0571be449dd1`

Measured on `AMD EPYC 7763 64-Core Processor` and not on `AMD EPYC 9V74 80-Core Processor`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Speed: Upload on the lossy line | `fast` | 96 Mbit/s | 73 Mbit/s | worse |

### 2026-12-19, `073289320c64`

Measured on `AMD EPYC 9V74 80-Core Processor` and not on `Intel(R) Xeon(R) 6975P-C`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Speed: Upload on the lossy line | `saving` | 61 Mbit/s | 90 Mbit/s | better |
| Speed: Upload on the lossy line | `fast` | 59 Mbit/s | 96 Mbit/s | better |

### 2026-12-18, `81c328f072ae`

Measured on `Intel(R) Xeon(R) 6975P-C` and not on `AMD EPYC 9V45 96-Core Processor`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Speed: Upload on the lossy line | `saving` | 91 Mbit/s | 61 Mbit/s | worse |
| Speed: Upload on the lossy line | `fast` | 85 Mbit/s | 59 Mbit/s | worse |

### 2026-12-18, `e0fc8a1c2fe2`

Measured on `AMD EPYC 9V45 96-Core Processor` and not on `AMD EPYC 9V74 80-Core Processor`: the speeds are not compared.

No result moved clearly.

### 2026-12-18, `40dda02e0303`

Measured on `AMD EPYC 9V74 80-Core Processor` and not on `Intel(R) Xeon(R) 6975P-C`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Speed: Upload on the lossy line | `saving` | 64 Mbit/s | 91 Mbit/s | better |
| Speed: Upload on the lossy line | `fast` | 63 Mbit/s | 91 Mbit/s | better |

### 2026-12-18, `5f34b26d6937`

Measured on `Intel(R) Xeon(R) 6975P-C` and not on `AMD EPYC 9V45 96-Core Processor`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Speed: Upload on the lossy line | `saving` | 95 Mbit/s | 64 Mbit/s | worse |
| Speed: Upload on the lossy line | `fast` | 95 Mbit/s | 63 Mbit/s | worse |

### 2026-12-18, `cc6573acfd47`

Measured on `AMD EPYC 9V45 96-Core Processor` and not on `Intel(R) Xeon(R) Platinum 8370C CPU @ 2.80GHz`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Cable: Name looked up after 20 s of silence, median | monados | 95 ms | 72 ms | better |
| Cable: Upload to a far server, median | monados | 285 Mbit/s | 390 Mbit/s | better |

### 2026-12-17, `9bd173202ea6`

Measured on `Intel(R) Xeon(R) Platinum 8370C CPU @ 2.80GHz` and not on `Intel(R) Xeon(R) 6975P-C`: the speeds are not compared.

Versions:

- NixOS from `27.05.20261215.0e38b80` to `27.05.20261216.23bf328`

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Speed: Upload on the lossy line | `saving` | 63 Mbit/s | 85 Mbit/s | better |
| Speed: Upload on the lossy line | `fast` | 60 Mbit/s | 88 Mbit/s | better |
| Losing the network: Silence while moving to another access point, median | `fast` | 264 ms | 144 ms | better |

### 2026-12-17, `e61f6c6536dd`

Measured on `Intel(R) Xeon(R) 6975P-C` and not on `AMD EPYC 7763 64-Core Processor`: the speeds are not compared.

Versions:

- Linux from `6.18.67` to `6.18.68`
- NixOS from `27.05.20261213.39b5f66` to `27.05.20261215.0e38b80`

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Losing the network: Silence while moving to another access point, median | `fast` | 146 ms | 264 ms | worse |

### 2026-12-16, `e3b73c9a6520`

Measured on `AMD EPYC 7763 64-Core Processor` and not on `AMD EPYC 9V74 80-Core Processor`: the speeds are not compared.

Versions:

- NixOS from `27.05.20261209.a349d4b` to `27.05.20261213.39b5f66`

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Speed: Upload on the lossy line | `fast` | 92 Mbit/s | 71 Mbit/s | worse |
| Losing the network: Silence while moving to another access point, median | `fast` | 255 ms | 146 ms | better |

### 2026-12-14, `7e15659d58b2`

Measured on `AMD EPYC 9V74 80-Core Processor` and not on `AMD EPYC 7763 64-Core Processor`: the speeds are not compared.

| Measure | Where | Before | After | |
| --- | --- | --- | --- | --- |
| Speed: Upload on the lossy line | `fast` | 71 Mbit/s | 92 Mbit/s | better |
| Losing the network: Silence while moving to another access point, median | `fast` | 143 ms | 255 ms | worse |

### 2026-12-14, `dca72a4411ff`

Measured on `AMD EPYC 7763 64-Core Processor` and not on `not recorded`: the speeds are not compared.

Ruler:

- measures from `383c6d5039c2` to `dca72a4411ff`

Versions:

- chrony set to `4.9`

New measures:

- Cable: Name looked up after 20 s of silence, median
- Cable: Name looked up right after another, median
- Cable: Clock one hour ahead, right after, median
- Cable: False clock on the network refused
- Cable: Upload to a far server, median
- Speed: Wait of a packet during an upload on the slow line, median
- Speed: Upload on the lossy line
- Losing the network: Network away for a minute, found again after
- Losing the network: Silence while moving to another access point, median
- Privacy: Names looked up hidden from the network
- Privacy: Another MAC on another network
- Privacy: Another DHCPv6 identifier on another network
- Privacy: Another IPv6 link-local address on another network

The ruler changed: nothing here is called better or worse.

### 2026-12-13, `383c6d5039c2`

The first result kept.
