<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The steps of a server

Two sections of `installer/README.md`: "Install a Server", which the owner follows once, in front of the
machine, and "Update a Server without Your PC". The update from a PC: `claude_docs/code/modules/boot/remote.md`.

## What each step says

- What to do, what is seen when it went well, and, after **No way back**, what nobody can undo.
- The words of a screen are those of the program that prints them: a unit test holds each to its source and to its
  sentence in the page.
- The role is still in `notYet`: step 6 of "Before the Day" waits for the first lines of the page to stop
  saying that a server is refused.

- By BIOS the page says only what the screens say too late: the disks to choose, no step for Secure Boot, the start
  order, a new disk put in while the server runs
  (`claude_docs/code/installer/program/internal/installation/bios.md`).

## Why in this order

- The keys before the ISO: one without them stops at who enters (`errNobody`).
- The second key leaves the PC only once it entered. On a stick without permissions every user reads it, and
  `ssh` ignores such a key (trial): the steps without the PC copy it by `install -m 600`.
- `-F none -o IdentitiesOnly=yes`: otherwise `ssh` may enter with the first key, and prove nothing of the
  second. The first is in `Host <address>`: an `IdentityFile` for every host drops the default keys of the
  others, as GitHub's (trial).
- The two readings come before the disk is pulled, and all before any file: they may ask to install again, and
  a disk comes back alone once (ADR 0132).

## The readings

- Disks: the command of ADR 0113, word for word. `system-0` is the first disk of the host, maybe a hard disk:
  `ROTA` says it.
- Processor: what the kernel counts in 20 seconds, at rest, then with one `sha256sum` a thread.
  - A state counts its time when the thread leaves it (`cpuidle.c`, Linux 6.18.71): what one still asleep misses at the
    end, it gains at the start.
  - `cpu MHz` of a thread at rest is the last speed set, or the nominal one (`aperfmperf.c`): only the one under
    load is judged.
  - The speed is one mean: two kinds of core hide each other.
  - Watts: the domains `package-*`, on AMD too (`intel_rapl_msr.c`); `psys` holds them again. The counter starts again
    from zero at its end, 65 kJ on an AMD, 8 minutes at 130 W: a number below zero.
  - The 90% wants a state past C1 and C1E: with the deep ones off in the firmware, C1 alone reads 100%.
  - One command in brackets, with no `!` and no here-document: it is pasted with its indentation.
  - Rejected: `turbostat`, a download that wants the registers of the processor.

## The server alone

The reserve of ADR 0087, typed on the server, from a computer the owner trusts: it sees the password of `sudo`.

- `nh` takes the host from the name of the machine (`get_hostname`, nh 4.5.2). No `--hostname`: a wrong one would
  put another machine there.
- The owner enters again between the test and the yes: `monad-boot confirm` takes only a connection opened after
  the version ran (`claude_docs/code/modules/boot/confirm.md`).
- The version before still lets the lost key in, and comes back by itself: `monad-boot retire`, then the generations,
  as `installer repair` does (`claude_docs/code/modules/boot/retire.md`). Only when someone may have the PC: it leaves
  nothing to go back to.
- It fetches the repository, and the inputs by the hash of `flake.lock` from the binary cache (`fetchers.cc`, Nix
  2.35.6). `~/.cache/nix` goes with the restart, the rest with `nix-collect-garbage`, whose roots are the versions that
  can start.

## Tests

- `test-installer-steps`, in `test:unit`: the block of the processor as it is in the page, on an invented `/sys`: two
  threads, two packages, `psys`, the load only in the second half; then with no counter of watts.
- `iso` of nix-unit: the words of the screens, the names and the command of the disks, and the commands of the server
  alone, word for word and in order.

## Open points

- The steps without the PC were never followed, and the page says so. Seen only: evaluated from a copy of the
  repository, the system is the same (trial). Missing: a machine that types them, with no source of nixpkgs before, and
  neither repository nor sources after.
- Nothing here ran on a real machine: the two readings, whose watts want `root`, and the pull of a disk. The 90% is
  proposed.
- No test runs `nix run nixpkgs#fio`: it downloads.
- No test follows "Install a Server" whole: `installer-server` answers the same screens.
