# Audio benchmark

Written by `task bench:audio`. A simulated sound card (`intel-hda` of QEMU) in a
virtual machine with two processors: the waits are those of PipeWire and of the
kernel. The pop of a real card that wakes up, and its battery, are not measured.
A card that never sleeps makes the next sound wait 0 ms.

| Measure | NixOS default | `saving` | `fast` |
| --- | --- | --- | --- |
| Sound server ready at the login | no | yes | yes |
| Wait for the card after a silence, median | 60 ms | 62 ms | 0.00 ms |
| Wakeups of the processor in silence | 0.00 per second | 0.00 per second | 23 per second |
| Wait for a busy processor, mean | 51 µs | 0.66 µs | 0.12 µs |

Samples: 1 login, 10 sounds, 30 s of silence, 30 s with 16 busy programs.
Versions: Linux 6.18.68, NixOS 27.05.20261215.0e38b80, PipeWire 1.6.12, WirePlumber 0.5.21.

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

### 2026-12-14, `c1e4c3883542`

Measured on `AMD EPYC 9V74 80-Core Processor` and not on `AMD EPYC 7763 64-Core Processor`: the speeds are not compared.

No result moved clearly.

### 2026-12-14, `dca72a4411ff`

The first result kept.
