<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The texts by hand that end in a title: a trial of the table, 2026-12-29

Made from `results/monados.json`: 23 phrases, 24 conditions in short, 7 names.

| Of | Text | As it is printed |
| --- | --- | --- |
| 4 KiB random reads | `{word} random reads of 4 KiB per second` | fewer random reads of 4 KiB per second; more random reads of 4 KiB per second; not clear if there are fewer random reads of 4 KiB per second |
| 4 KiB random writes | `{word} random writes of 4 KiB per second` | fewer random writes of 4 KiB per second; more random writes of 4 KiB per second; not clear if there are fewer random writes of 4 KiB per second |
| 4 KiB read, median wait | `{word} wait for a read of 4 KiB` | less wait for a read of 4 KiB; more wait for a read of 4 KiB; not clear if there is less wait for a read of 4 KiB |
| 4 KiB writes, each synced | `{word} synced writes of 4 KiB per second` | fewer synced writes of 4 KiB per second; more synced writes of 4 KiB per second; not clear if there are fewer synced writes of 4 KiB per second |
| Clock one hour ahead, right after, median | `{word} time to set the clock right` | less time to set the clock right; more time to set the clock right; not clear if there is less time to set the clock right |
| CPU to read 1 GiB | `{word} processor time to read 1 GiB` | less processor time to read 1 GiB; more processor time to read 1 GiB; not clear if there is less processor time to read 1 GiB |
| CPU to write 1 GiB | `{word} processor time to write 1 GiB` | less processor time to write 1 GiB; more processor time to write 1 GiB; not clear if there is less processor time to write 1 GiB |
| Game save after random writes | `{word} fragments in the save of a game` | fewer fragments in the save of a game; more fragments in the save of a game; not clear if there are fewer fragments in the save of a game |
| Game save, read after that | `{word} to read the save of a game` | slower to read the save of a game; faster to read the save of a game; not clear if it is slower to read the save of a game |
| Game, first read | `{word} to read a game` | slower to read a game; faster to read a game; not clear if it is slower to read a game |
| Game, written | `{word} to write a game` | slower to write a game; faster to write a game; not clear if it is slower to write a game |
| Large file, read | `{word} to read a large file` | slower to read a large file; faster to read a large file; not clear if it is slower to read a large file |
| Large file, written | `{word} to write a large file` | slower to write a large file; faster to write a large file; not clear if it is slower to write a large file |
| Name looked up after 20 s of silence, median | `{word} time to find a name` | less time to find a name; more time to find a name; not clear if there is less time to find a name |
| Name looked up right after another, median | `{word} time to find a name` | less time to find a name; more time to find a name; not clear if there is less time to find a name |
| Passphrase asked after, median | `{word} wait for the passphrase at boot` | less wait for the passphrase at boot; more wait for the passphrase at boot; not clear if there is less wait for the passphrase at boot |
| Programs, first read | `{word} to read the programs` | slower to read the programs; faster to read the programs; not clear if it is slower to read the programs |
| Programs, written | `{word} to write the programs` | slower to write the programs; faster to write the programs; not clear if it is slower to write the programs |
| Space of the programs | `{word} space for the programs` | less space for the programs; more space for the programs; not clear if there is less space for the programs |
| Upload to a far server, median | `{word} to upload a file` | slower to upload a file; faster to upload a file; not clear if it is slower to upload a file |
| VM image after random writes | `{word} fragments in the image of a virtual machine` | fewer fragments in the image of a virtual machine; more fragments in the image of a virtual machine; not clear if there are fewer fragments in the image of a virtual machine |
| VM image, read after that | `{word} to read the image of a virtual machine` | slower to read the image of a virtual machine; faster to read the image of a virtual machine; not clear if it is slower to read the image of a virtual machine |
| Written by reading the game again | `{word} written to the disk by reading a game` | less written to the disk by reading a game; more written to the disk by reading a game; not clear if there is less written to the disk by reading a game |
| Sound | `simulated card` | with a simulated sound card |
| Sound; Boot; CPU without AES, NVMe; Desktop, NVMe; HDD as the second disk; Laptop, NVMe; SATA SSD; One NVMe; One NVMe and its partner, an HDD; Three HDDs, the large data; Two NVMe, the fast data; Two NVMe, the system; With a swap disk, as with hibernation; Without a swap disk; Cable; Losing the network; Privacy; Speed | `VM` | in a virtual machine |
| CPU without AES, NVMe | `no AES` | with a simulated NVMe and no AES |
| Desktop, NVMe | `desktop` | on the simulated NVMe of a desktop |
| HDD as the second disk | `hard disk` | on a simulated hard disk |
| Laptop, NVMe | `laptop` | on the simulated NVMe of a laptop |
| SATA SSD | `SATA` | on a simulated SATA SSD |
| One NVMe | `NVMe server` | on a server with one simulated NVMe |
| One NVMe and its partner, an HDD | `NVMe and HDD` | on a server with a simulated NVMe and a hard disk |
| Three HDDs, the large data | `large data` | for the large data of a server with three simulated hard disks |
| Two NVMe, the fast data | `fast data` | for the fast data of a server with two simulated NVMe |
| Two NVMe, the system | `two NVMe` | for the system of a server with two simulated NVMe |
| With a swap disk, as with hibernation | `swap` | with a swap disk |
| Without a swap disk | `no swap` | without a swap disk |
| Losing the network; Privacy; Speed | `simulated radio` | with simulated radios |
| 4 KiB writes, each synced | `flush at no cost` | where emptying the cache of a disk takes no time |
| RAM of the kernel tables | `memory free` | with the memory still free |
| Clock one hour ahead, right after, median | `1 hour ahead` | with a clock one hour ahead |
| Game save after random writes; Game save, read after that; VM image after random writes; VM image, read after that | `random writes` | after random writes |
| Game, first read; Programs, first read | `first read` | on a first read |
| Name looked up after 20 s of silence, median | `after 20 s idle` | after 20 s idle |
| Name looked up right after another, median | `after another name` | right after another name |
| Upload to a far server, median | `far server` | to a far server |
| Written by reading the game again | `game read again` | on a second read |
| the systems | `plain NixOS` | plain NixOS |
| the systems | `one NVMe` | one NVMe |
| the systems | `NixOS` | the NixOS default |
| the systems | `disko` | the disko default |
| the systems | `saving` | saving |
| the systems | `fast` | fast |
| the systems | `monados` | monados |
