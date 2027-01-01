# Boot benchmark

Written by `task bench:boot`. A virtual machine with UEFI, whose graphics card
has its driver outside the initrd, as on a real machine. The time goes from the
power on to the passphrase of the disk on the screen. GRUB is not started: its
menu waits for the 2 seconds set in `modules/boot/loader.nix`.

| Measure | NixOS default | monados |
| --- | --- | --- |
| Passphrase asked after, median | 15 s | 7.34 s |

Samples: 3 boots.
Versions: Linux 6.18.68, NixOS 27.05.20261215.0e38b80, Plymouth 26.134.222.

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

### 2026-12-14, `dca72a4411ff`

The first result kept.
