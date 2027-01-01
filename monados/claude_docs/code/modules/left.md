<!--
SPDX-FileCopyrightText: 2027 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What is left across the slices

What the review of 2027-01-01 found in more than one slice (`claude_docs/reports/studies/2027-01-01-modules.md`) and that still holds at
`246894af3`. What one slice leaves is in its doc.

| Finding | Today | What it takes |
| --- | --- | --- |
| S4, one more word | `monad-disks` judges an open update by the roots that `boot` writes, typed again (`disks/names.md`) | `monad-boot left-to-type`, increment 1 of `claude_docs/reports/designs/2027-01-01-what-disks-and-boot-offer.md`: written and read by two critics, its machines not run; after the release |
| S12, the rest | `systemd-oomd` watches nothing, and the weekly `fstrim` trims nothing in the cloud (`memory.md`, `roles/cloud.md`) | a measure first, then a line and its test on each role |
| S15 | disko's `checkScripts` is off, so no ShellCheck reads the Bash that formats; `modules/disks/script.nix` passes it on already | turn it on, read what it says |
| E5 | which layout a machine has is guessed by `isDefined`, in 29 places, tests aside | one tagged union in `disks`; first count what it takes away |
| E8 | `boot.server.minutes` is set by tests alone | a constant, and the tests' own way to shorten it |
| E9 | four descriptions of `boot`, `disks` and `folder` hold 339 to 568 words, and say `--help` again | what the reader of an option acts on |
| E10 | `maintidx` is silenced in 350 of 351 Go files | the linter off, in one place |

A full start partition loses the older version: `boot/room.md`.
