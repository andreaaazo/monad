<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The slice `cloud-mended`

A server with no menu, brought back by `cloud mend` cut twice. A piece of `cloud-bios`: `mended_by_bios` in `cloud.py`, on
the machines of `claude_docs/code/installer/vm-test/cloud-bios.md`. Under test: "A Server in the Cloud Shows Not Even a
Menu" of `installer/README.md`, and the table of `claude_docs/code/installer/program/internal/installation/mend.md`.

## The GRUB that does not start

- `hanging` of `cloud.nix` is the code with one line changed: the first instruction of what unpacks the core of GRUB jumps
  to itself. So the core has another content, and the BIOS loads one that stands still, as a GRUB that a
  provider's machine cannot run.
- The server is installed with it, in place of an update, which costs 4 minutes more: by BIOS its console says
  "GRUB loading", then nothing for 45 seconds.

## The way out

- A second folder takes the other code by the commands of the README, a path in place of GitHub and its tag, and opens
  `cloud` from there. The command that names the GRUB of the first folder gives a version.
- The provider's Linux starts again as its rescue system, the server's disk beside its own, and `cloud reach` enters.
- `cloud mend`, cut in the copy: the cable of the PC goes out once the modules of the other GRUB are copied, at 320
  kbit/s: what follows them is 161 KiB compressed, so the cut falls within it, and the new system is not there. The
  command says that the repair may have begun; typed again, it closes the disk that the first left open.
- Cut in its last step: the power goes with the core of GRUB written and the version half in its slot, not signed yet. The
  command says to start the rescue system, to reach it, then to mend again. A cable that goes out there is left to the Go
  tests: the disk is closed.
- Whole, it ends. The menu comes, the same passphrase opens the disk, `ssh` shows the identity that the PC had said, and
  every service runs.
- The folder has a device (`device.nix`). Each of the three screens says that it enters and that no key leaves, and the
  version from before is still there at the end, signed in its slot and in the profile.

## Its red

- "never said GNU GRUB": the mend left the core that hangs in use.
- "never said SHA256:", the key of the device: the screen says that it enters no more, or does not name it.
- "found", with `system-2-link` or the slot `b` alone: the mend took the version from before away.
- "a GRUB that hangs shows its menu": `hanging` no longer changes what starts.

## Open points

- Not tried: a provider's machine whose BIOS refuses a GRUB that SeaBIOS runs, two true versions of GRUB, and steps 4 and
  5 of that section.
