<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The mounts of a start

- systemd reads the list of mounts at most five times in a second. Past that it starts no mount until the second ends, with no
  word in the journal (`mount.c`, `unit.c` of 262.2). The initrd makes more at once, and stood still two or three times in each
  start: 1.3 to 2.4 s of 13 to 19 on a server at home (24 starts), 1.9 to 3.0 of 14.6 in the cloud (45), where a NixOS with the same
  encryption waits for nothing (CI, by the journals). On a PC twice,
  1.9 s (trial, two starts).
- Without the wait, from the first mount to the last: 0.6 s, not 2.9, and the first command after a restart at home comes 1.8 to 2.2 s
  sooner; in the cloud 0.4 s, not 2.1, and a command 1.4 s sooner from the power on (CI); a PC 0.2 s, not 2.0 (trial). Processor and memory at rest: the same.
- `etc.nix` turns the limit off in the initrd: zero is off (`ratelimit.h`), so there is no number to keep above our mounts.
- It says 1, systemd's own value, for the running system, which would else have the zero: systemd goes on after the initrd with the
  environment that it has, since NixOS names no init (`execv` in `main.c`). There the limit spares the processor in a storm of mounts.
- The test of the slice sees both: in the initrd, `/sysroot/run` to `/sysroot/etc` takes less than the second of the limit, 0.3 s in
  place of 1.1 to 2.0 (trial), by the best of three starts; in the running system a mount waits after eight in a row, by the median
  of five tries, 0.8 s and not 0.02 (trial). A name that systemd no longer reads, ignored in silence, is red there.
- The seconds: `bench:server`, its first command after a restart.
- Rejected: fewer mounts. What the initrd needs, `/sysroot`, `nix`, `persist`, `run`, the image of `/etc`, `/var/lib/nixos`,
  `/var/log`, `/etc`, `machine-id`, is past five by itself.
- Rejected: in the running system five readings for each tenth of a second. The wait after the initrd goes, 0.01 s and not 0.7 to 0.9, but
  it holds `/etc/subgid` and `/etc/subuid` alone, for which nobody waits: the first command after a restart does not move, +0.3 and
  -0.2 s (CI, two pairs).
