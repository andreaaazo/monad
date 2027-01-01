<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The check of the drivers

`modules/firmware/drivers-test.nix`, `test-firmware-drivers` of `test:unit`.

- `test-firmware-drivers`, in `test:unit`, reads every driver of the kernel, for each folder,
  file or link that goes, of a PC and of a server apart: the names a driver declares and those in its code, each a string up to its
  NUL, whose start may be stuck to bytes of the section before (`forcedeth`, `mana`). Red
  when one outside its list of folders has it, and when a folder of the list
  has none. Six fake drivers in it, one for each way to ask, must be found, or the search is broken.
  A name changes with the kernel or with `linux-firmware`: each update runs it.
- Its list for a PC, by what each asks for: AI cards (`qaic`), 5G cards (`mhi`: a card for operators, and the program that writes a modem
  anew, `edl_image` of `mhi/host/boot.c`), switches. nouveau may miss a 535.113.01 only while it asks for the same of 570.144, and all
  of 570.144 that it asks for is there.
- It costs the job of the programs in CI the download of the whole `linux-firmware`, 640 MB, in a time
  not measured; on a PC that has it, 11 s.
- On Linux 6.18.71, of the drivers that declare a firmware: Wi-Fi and Bluetooth, 61 of 93 lose all of it
  and 7 a part; TV, 19 and 7 of 38; sound, 24 and 2 of 31; the 93 others, nothing (trial).

## Open points

- The check does not see a name that a driver completes at run time in a folder that stays, or with
  none. Today two could fit a file that goes, and neither asks for one: `intel/%s`, the sensors of a
  laptop, and `%s.bin`, a small screen (trial). Nor does it see what a driver built into the kernel
  asks for and does not declare; none declares a firmware today.
