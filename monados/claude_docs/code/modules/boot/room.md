<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The room of a start partition

4 GiB for `/boot` of a PC and for each `esp-<n>`, 1 GiB in the cloud (ADR 0254).

## What it holds at once

| Machine | Versions | When |
| --- | --- | --- |
| a PC | 7: three of the menu, the one that starts when it is older, the new one, two slots | an update after a rollback |
| a server, the cloud | 4: two slots, the one on trial, the copy that `--align` writes beside | a disk that comes back during a trial |

- Seven, by NixOS's own `install-grub.pl` and our seal: of versions of 4.3 MiB, 36 MiB hold them and 35 do not (trial).
- A version is the kernel, its initrd and, on a server, the guard.
- Beside them GRUB's files take 7 MiB. A PC and a server count 300, as Windows may put its own there: 300 MB is the least
  partition that Microsoft asks for, and what its files take was not measured.

## How large a version is

| Start, 2027-01-01 | MiB |
| --- | --- |
| `lando`, the cloud | 42.4 |
| a PC with an Intel processor | 58.9 |
| a server with an Intel processor | 69.6 |
| the largest PC: Intel, and the driver and firmware of every disk card | 69.1 |

- An NVIDIA card adds no module to the initrd (evaluated).

## How it grows

In MiB, from the cache of NixOS:

| NixOS | Kernel | Intel's microcode | A whole start |
| --- | --- | --- | --- |
| 22.11, Linux 5.15, 2023-06 | 7.7 | 6.9 | 41.2 |
| 23.11, Linux 6.1, 2024-07 | 8.6 | 7.7 | not built |
| the pinned one, Linux 6.18, 2026-12 | 13.3 | 16.0 | between 63.8 and 73.9 |

Two paces, a year:

- The whole start, between two dates: 13 to 18%. Today's end is a bracket, with the splash of
  NixOS, 5 MiB more than ours.
- Kernel and microcode alone, about half of a start, since July 2024: 27%.

| Years until full | At once, MiB | Of | At 13 to 18% | At 27% |
| --- | --- | --- | --- | --- |
| the largest PC | 783 | 4 GiB | 12 to 16 | 8 |
| a server with Intel | 578 | 4 GiB | 16 to 21 | 11 |
| the cloud | 176 | 1 GiB | 11 to 14 | 7 |
| a server with Intel | 578 | 2 GiB | 11 to 15 | 8 |

## The check

- `test:host` is red once what a start partition holds at once passes half of it: at the faster pace a PC then has three
  years left (`tests/sizes.{nix,py}`).
- It weighs the start that each host has, and adds Intel's microcode when it lacks it, but in the cloud. The drivers of the
  disk cards of another PC, 10 MiB at most, are not added.
- It adds 8 MiB to the evaluation of `vader`, 632 without (measured).

## When it is full

What starts today still starts (trials, in a small `/boot`):

| Where the room ends | What the switch says | What is left |
| --- | --- | --- |
| a PC, the new kernel or initrd | `cannot copy`, `No space left on device` | the signed menu and both slots. The next switch takes the half copy away, but a kernel whose initrd did not fit stays, one more each try: delete in `/boot/kernels` each file that `/boot/grub/grub.cfg` does not name. The two slots are in `/boot/monados`: leave it alone |
| a PC, the slot | 70, from the seal | the new version starts from the signed menu, and both slots stay |
| a server, on trial | 70 | both slots |
| a server, for good | 70, each disk `failed` | both slots, and the one on trial; `monad-boot-align` fails until the next switch |

- **The seal measures before it takes anything away** (`check_room`): the version and 1 MiB must fit in what is free and what
  leaves: its slot and, for good, the trial. `update-running` fills two.
- A write that fails for another reason still loses the older slot (`seal-test/cut-write.nix`).

## Open points

- On a PC `nh clean all --keep 2` makes no room when the third version shares its files.
- A larger partition on a formatted PC, from the end of partition 2: tried in a virtual machine, without a start from it.
