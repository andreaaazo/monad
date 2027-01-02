# Boot benchmark

Measured on 2027-01-02, at `1edff82c552a`, on `AMD EPYC 9V74 80-Core Processor`.

Written by `task bench:boot`. A virtual machine with UEFI, whose graphics card
has its driver outside the initrd, as on a real machine. The time goes from the
power on to the question for a passphrase on the screen. No disk is opened: a
real one is asked for once it is found. GRUB is not started: its menu waits for
the 2 seconds set in `modules/boot/loader.nix`.

NixOS leaves Plymouth off. Without it the passphrase is asked in text, with no
wait for a screen: that is not measured here. A server, at home or in the cloud,
has no splash, and its start is not measured either.

| Measure | Plymouth as NixOS turns it on | monados, a workstation |
| --- | --- | --- |
| Passphrase asked after, median | 14 s | 6.03 s |

Samples: 3 boots.
Versions: Linux 6.18.71, NixOS 27.05.20261231.11059ad, Plymouth 26.134.222, machines 52955465a6e5, measures 68d8c1d4e5d6.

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

### 2027-01-02, `1edff82c552a`

Measured on `AMD EPYC 9V74 80-Core Processor` and not on `AMD EPYC 7763 64-Core Processor`: the speeds are not compared.

Ruler:

- machines set to `52955465a6e5`
- measures set to `68d8c1d4e5d6`

Versions:

- Linux from `6.18.67` to `6.18.71`
- NixOS from `27.05.20261209.a349d4b` to `27.05.20261231.11059ad`

New measures:

- Boot: Passphrase asked after, median

Measures removed:

- Boot: Passphrase asked after, median

The ruler changed: nothing here is called better or worse.

### 2026-12-14, `dca72a4411ff`

The first result kept.
