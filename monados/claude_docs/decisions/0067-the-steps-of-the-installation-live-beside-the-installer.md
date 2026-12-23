<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0067. The steps of the installation live beside the installer, in `installer/README.md`

- Status: Accepted
- Date: 2026-12-23
- Area: `installer`
- Decided by: user

## Context

- The steps to install a machine, to turn Secure Boot on, to repair a start and to take the
  keys out were text inside `scripts/release/publish`, seen only in the notes of a release
  that will hold no ISO (ADR 0066).
- Asked where they go, the user chose "installer/README.md (Recommended)". The design:
  `claude_docs/reports/designs/2026-12-23-the-release-without-the-iso.md`.

## Drivers

1. Transparent, a design characteristic: a person finds the steps of their version.
2. Modular, principle 1: they change with the part they describe.
3. One source, principle 9: said once, and checked when they drift (principle 14).

## Options

| Option | 1. Transparent | 2. Modular | 3. One source |
| --- | --- | --- | --- |
| Status quo: the notes, in Bash | only from a release | in the script of the release | no test |
| `installer/README.md` | GitHub shows it in its folder; the notes link it at their tag | beside the program and its test | a unit test reads it |
| `README.md` | the first page | among the specs, which every skill reads | a unit test could |
| `docs/installation.md` | where a person reads | the one page by hand in a generated folder | a unit test could |
| On the screen of the stick | not before the stick exists | in the program | the program |

## Decision

- Chosen: `installer/README.md`. The notes of a release link it at their tag, and `README.md`
  names it.
- Why it wins: driver 2; on driver 1 it is one folder deeper than `README.md`, which links it.
- The first README inside a folder of monados: a folder gets one only for steps by hand.
- Details: `claude_docs/code/installer.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 2 and 3 | `scripts/release/publish`, `notes()` | the release still held the ISO |
| `README.md` | driver 2 | 500 words beside the design characteristics | monados had no other text there |
| `docs/installation.md` | driver 2 | `claude_docs/code/docs.md`: nothing there is by hand | other guides came |
| On the screen | driver 1 | the first two steps come before the stick | the steps were only repairs |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The steps name a path the machine no longer has | a unit test compares the four commands with the evaluated machine | `testTheStepsNameWhatAnInstalledMachineHas`, seen red on two changed paths |
| The steps of `main` are read for the ISO of `stable` | the first lines link `stable` and the tags | a hope |
| A step of the firmware is wrong | `test:iso` types the same commands, by its own copy | the job ISO, for the commands only |

## Confirmation

- That test and `testTheStepsBuildTheIsoAndEraseADiskOnlyToInstall`, in the job Test of CI.

## Critique

- Two critics of the change: the steps of `main` ask for what the ISO of `stable` lacks;
  accepted, a release goes first.

## Consequences

- The steps travel with the repo, into the ISO and onto each machine.

## Revisit when

- The private server gives the ISO: its first step changes.
