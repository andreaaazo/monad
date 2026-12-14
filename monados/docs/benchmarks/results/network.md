# Network benchmark

Written by `task bench:network`. Two simulated radios (`mac80211_hwsim`)
in a virtual machine: the waits are those of the kernel and of iwd, the
speed and the range of a real card are not measured. The power saving is on
from the start, as the kernel asks of a real card; whether that card then
sleeps is up to its driver.

| Measure | NixOS default | `saving` | `fast` |
| --- | --- | --- | --- |
| Wait of a packet, median | 51.6 ms | 48.7 ms | 0.2 ms |
| Wait of a packet, 95 of 100 under | 96.1 ms | 96.2 ms | 0.2 ms |
| Lost network found again, worst case | 307 s | 307 s | 67 s |
| From connecting to an address, median | 119 ms | 136 ms | 137 ms |
| Host name hidden from the network | no | yes | yes |
| Real MAC hidden from the network | no | yes | yes |

Samples: 100 packets, 20 connections, 1 lost network.
Versions: Linux 6.18.67, NixOS 27.05.20261209.a349d4b, iwd 3.12.

## History

An entry is added when a setting or the list of the measures changes, or when a
result that does not depend on the speed of the machine moves by at least 10%.
The other results are compared only with those of the same processor, through
their difference from the default of the same run, shown in brackets.

### 2026-12-13, `383c6d5039c2`

The first result kept.
