<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The room a server takes over time

MiB of files, on the systems after all five proposals. Measured: the store, by real Nix in a store apart, which downloads and builds each
update; the rest, in a virtual machine of the cloud that lives through it (`update-cloud`, with a look after each stage).

## The store

| After | Cloud | Home | Of it, to go back | What goes by itself |
| --- | --- | --- | --- | --- |
| the installation | 684 | 858 | 0 | |
| an update of our programs | 1162 | 1396 | 6, 51 | 455 and 470 of tools, at the weekly cleanup |
| its cleanup | 709 | 929 | 6, 51 | |
| a day of nixpkgs | 951 | 1173 | 29, 74 | 222, 224 |
| an update with a new kernel, killed midway | 986 | 1192 | 28, 74 | 243, 229, at the next start (`nix-leftovers`) |
| that start | 713 | 932 | 28, 74 | |
| a new kernel and firmware | 2113 | 6091 | 713, 932 | 685, 4263 |
| the way back to the version before | the same | the same | 729, 955 | nothing goes: both stay |
| its cleanup | 1402 | 1758 | 684, 858 | |

- So an update needs its peak free: 1.4 GiB in the cloud, 5.0 at home. There 3.5 are the firmware whole and our two cuts of it, 1964, 1117 and
  487; on btrfs the cuts share their blocks with it, so the disk gives some 1.6 less (by the sharing measured before, not by this trial).
- Recipes are 16 for each version.

## The rest

| Where | Installed | At the most | Its end |
| --- | --- | --- | --- |
| the start partition, 1 GiB | 45 | 130: this version, the other, the one on trial; at home some 165 (computed) | always these three |
| the journal | 8 | 1024 | 1 GiB or 90 days |
| logs of the builds | 0 | 0.1 | 14 days |
| the database of Nix | 8 | 17 | follows the store; it does not shrink |
| crashes of programs | 0 | 0 | none is kept |
| `wtmp` | 0 | 384 bytes a line, 14 KiB after this trial | **none**: ten logins a day are some 3 MiB a year |
| `btmp` | 0 | 0 here: a login by key writes nothing there | **none**: a wrong password at the console writes a line |

`/` is emptied at each start, so the homes and the caches of who enters go with it.

## The worst weeks on a disk of 40 GB

The store keeps two versions and each of the last 14 days, and the cleanup is weekly: a version may stay 21 days, the tools 7. Left for the
store, with a full journal: 35 GiB.

| Three weeks of | Cloud | Home |
| --- | --- | --- |
| a change of our programs each day | 1.6 GiB | 2.7 |
| two new kernels and firmwares a week | 6.3 | 14.7 |
| one each day | 20.3 | 49.4, **full** |

- It fills at 37 such updates in three weeks in the cloud, and at 15 at home. nixpkgs moved 7 times in the last three weeks (`flake.lock`).
  If each had brought a new kernel and firmware, home would take 17 GiB. So it does not fill at the pace of today; no rule of ours
  stops who goes faster. The first lines at a login say when less than a tenth is left.
- What would lower it most is the firmware at home, kept three times until the cleanup.

## Not seen

- The cleanup in the machine ended in an error of the trial: the store there is that of the PC, seen through a share that ran out of open files.
  On a server of its own it is proven by `test:host`.
- Blocks on a real disk, and compression: these are bytes of files.
