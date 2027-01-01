<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The mounts of a start

- systemd reads the list of mounts at most five times in a second. Past that it starts no mount until the second ends, with no
  word in the journal (`mount.c`, `unit.c` of 262.2). The initrd of a server mounts nine within 0.3 s: `/sysroot`, `nix`, `persist`,
  `run`, the image of `/etc`, `/var/lib/nixos`, `/var/log`, `/etc`, `machine-id`. So each start stood still two or three times,
  2.2 s of 18 (CI, by its journal).
- `etc.nix` turns the limit off in the initrd: zero is off (`ratelimit.h`), so there is no number to keep above our mounts.
- The running system keeps it: systemd starts again after the initrd with the environment of before its settings (`saved_env`
  in `main.c`). There it spares the processor in a storm of mounts.
- A name that systemd no longer reads is ignored in silence: `test-persistence-mounts` looks for it in the library of the initrd.
  The time itself: `bench:server`, its first command after a restart.
- Rejected: fewer mounts. The empty root mounts and unmounts a place of its own, two events of eleven; without them one
  wait goes and the others stay.
