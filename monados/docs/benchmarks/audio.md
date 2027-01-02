# Audio benchmark

Measured on 2027-01-02, at `a707c8d40bc6`, on `AMD EPYC 7763 64-Core Processor`.

Written by `task bench:audio`. A simulated sound card (`intel-hda` of QEMU) in a
virtual machine with two processors: the waits are those of PipeWire and of the
kernel. The pop of a real card that wakes up, and its battery, are not measured.
The wait for the card holds the start of the program that plays too, which
`fast` pays as well: there the card is awake, and nothing is measured.

"PipeWire alone" is NixOS with PipeWire turned on and no desktop: with Hyprland,
GNOME or COSMIC it gives PipeWire the same priority as monados. For a busy
processor `saving` and `fast` have the same setting: a difference between the
two is chance.

| Measure | PipeWire alone | `saving` | `fast` |
| --- | --- | --- | --- |
| Sound server ready at the login | no | yes | yes |
| Wait for the card after a silence, median | 84 ms | 80 ms | awake |
| Wakeups of the sound programs in silence | 0.00 per second | 0.00 per second | 24 per second |
| Wait for a busy processor, mean | 57 µs | 1.81 µs | 0.40 µs |

Samples: 1 login, 10 sounds, 30 s of silence, 30 s with 16 busy programs.
Versions: Linux 6.18.71, NixOS 27.05.20261229.0a961f2, PipeWire 1.6.12, WirePlumber 0.5.21, machines 66b71eb3ac22, measures 0dea9be19669.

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

### 2027-01-02, `a707c8d40bc6`

Measured on `AMD EPYC 7763 64-Core Processor` and not on `AMD EPYC 9V74 80-Core Processor`: the speeds are not compared.

Ruler:

- machines set to `66b71eb3ac22`
- measures set to `0dea9be19669`

Versions:

- Linux from `6.18.67` to `6.18.71`
- NixOS from `27.05.20261209.a349d4b` to `27.05.20261229.0a961f2`
- PipeWire from `1.6.11` to `1.6.12`
- WirePlumber from `0.5.20` to `0.5.21`

New measures:

- Sound: Sound server ready at the login
- Sound: Wait for the card after a silence, median
- Sound: Wakeups of the sound programs in silence
- Sound: Wait for a busy processor, mean

Measures removed:

- Sound: Sound server ready at the login
- Sound: Wait for the card after a silence, median
- Sound: Wakeups of the processor in silence
- Sound: Wait for a busy processor, mean

The ruler changed: nothing here is called better or worse.

### 2026-12-14, `c1e4c3883542`

Measured on `AMD EPYC 9V74 80-Core Processor` and not on `AMD EPYC 7763 64-Core Processor`: the speeds are not compared.

No result moved clearly.

### 2026-12-14, `dca72a4411ff`

The first result kept.
