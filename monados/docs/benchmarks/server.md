# Server at rest benchmark

Written by `task bench:server`. A server of eight disks, installed and started
as the first one will be, with no service, beside a NixOS of the same version
with SSH alone, on one disk with no encryption and no copy. Both are virtual
machines of 4 processors and 2 GiB; the server alone starts by UEFI, which
keeps some of them, and has the cards of a real one. They rest for 180
seconds after the server has started whole, then for 4 windows of
30 seconds, one sample each. The memory in use is what a program could
not have. Both read the time from the processor, as a real machine does: the
clock of the other tests is slow to read, and counts as work.

## At rest

| Measure | Plain NixOS | monados |
| --- | --- | --- |
| Processor, of one core | 0.17 % | 0.26 % |
| Memory in use | 257 MiB | 389 MiB |

Versions: Linux 6.18.71, NixOS 27.05.20261228.c4761e9.

## History

An entry is added when a setting or the list of the measures changes, or when a
result that does not depend on the speed of the machine moves by at least 10%.
The other results are compared only with those of the same processor, through
their difference from the default of the same run, shown in brackets.

### 2026-12-30, `7a33665615d3`

The first result kept.
