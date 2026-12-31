<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# ISO least

The entry `least` of `task test:iso`: a server installed from the real ISO on the least machine that a server takes,
which then starts without its graphics card. `least.nix` holds the machine, `least.py` its steps, with
those of `installer-server` that it takes from `server.py`.

- The machine: 2 threads with no AES, 4 GiB, one SATA SSD of 40 GB, a wired card with nothing behind it, a graphics card,
  the stick of the ISO and the one of the key, both on USB.
- The ISO is the one of the entry `workstation`, with nobody real in it: one image, built once. So the first run must stop
  and say that nobody has an SSH key; the test then writes `people/alice/person.nix` in `/root/monad`, as an owner does in
  their folder, and the second run installs. A person that the ISO carries: `installer-server`.
- The installed machine is the same without the ISO and with `-vga none`; its firmware keeps what the installation wrote.
  Nobody touches it: the owner enters by SSH, no unit failed, `monad-disks status` says that all is whole, and its report
  names a graphics card that the machine lacks.
- It alone sees what the image adds to `installer-server`: the store read from the squashfs beside 4 GiB, the two sticks
  told apart, and a start that waits for a card of the report.
- Not here, since `installer-cut-start` has them: a program that cannot stay in memory, the cuts, a disk or a stick that dies.

## Open points

- Memory that runs out, the other fault of H19, is seen by the Go tests alone (`order_test.go`, `starts_test.go`).
