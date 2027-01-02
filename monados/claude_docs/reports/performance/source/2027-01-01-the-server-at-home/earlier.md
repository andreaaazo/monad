<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The earlier proposals for the server at home, on 2027-01-01

Read at `427d62cd` by a reader of its own; sizes by `tests/sizes.json` and the runs of CI.

| Proposal | Approved by | In the code | Promised | Measured after |
| --- | --- | --- | --- | --- |
| No sources of nixpkgs (what ships, 1) | ADR 0171 | `roles/base.nix` | r2d2 from 1489 to 1279 MiB | 1279 at that commit |
| Firmware without Wi-Fi, sound and TV (2) | ADR 0172, the user | `roles/server.nix` | to 1019 MiB | 981, 983 today |
| The ISO in zstd (3) | its report | `installer/iso/image.nix` | the image from 15:50 to 2:00 | not looked up alone; the whole job 17:48 |
| chronyd not locked in RAM (4) | its report | `modules/network/time.nix` | from 49 to 13 MiB | 31 more since #538, a cure on its way in another work |
| Limits that see a loss (5) | its report, 5% by the manager | `tests/sizes.py`, `core/vm-test/machines.nix` | red at 10% more | red at 5% |
| The rest of the role, measured | spec S18 | `roles/benchmark/` | 1% of a core, 256 MiB | 0.30%; memory true for partitions of 512 MiB alone: this report, 1 and 3 |
| Network, 1 to 4 | its report | `modules/network/benchmark/` | no false entry | a name after a silence 82 ms, limit 200 |
| A lighter role (study of the roles) | its report | `roles/base.nix` | from 2111 to 1749 MiB, then 380 less | 1489, then 983 |
| No processor held at its maximum | spec S17 | `modules/power/server.nix` | rests when idle | never: needs a real server |
| Compressed memory up to 32 GiB | spec S18 | `roles/base.nix` | a table of 128 MiB | 145 with the tables of the swap, by the source |
| Format of the disks and its losses | ADRs 0113, 0119, 0231 | `modules/disks/` | accepted losses | by a slow clock: this report, 4 |
| The data disk put to sleep | open | none | 5 W to 0.8, by its maker | needs a real disk |
| A folder for databases written in place | not approved | none | three times faster | a spoiled block came back in 12 of 24 reads |
