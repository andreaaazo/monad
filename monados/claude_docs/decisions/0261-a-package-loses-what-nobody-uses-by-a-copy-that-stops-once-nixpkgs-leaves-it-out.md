<!--
SPDX-FileCopyrightText: 2027 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0261. A package loses what nobody uses by a copy, which stops once nixpkgs leaves it out

- Status: Accepted
- Date: 2027-01-01
- Area: `modules`, `flake-modules`
- Decided by: the session `manager-monados`, by delegation of the user

## Context

- Of the 3381 MiB of a workstation, 685 serve nobody, and no option leaves them out: LLVM's static archives, 393,
  Mesa's Vulkan drivers for boards, Macs and WSL, 99, kitty's compiler of shaders, 74, what only a variable of the
  portal's wrapper names, 118.
- The measures: `claude_docs/reports/performance/2027-01-01-what-the-workstation-ships.md`.

## Drivers

1. Lightweight, Bloat-free (principle 10): nothing stays unused.
2. Best practice first (principle 8): a workaround last.
3. Up-to-date: an update does not compile for minutes.
4. Fail loud (principle 11): a cut that no longer fits is seen.

## Options

| Option | 1, MiB at rest | 2 | 3, at each update | 4 |
| --- | --- | --- | --- | --- |
| Status quo | 0 | the best | nothing | – |
| `override`, compiled here | 685 | supported | compiles: 5 minutes for kitty alone (Hydra) | at the build |
| `system.replaceDependencies` of NixOS | 685 (inferred) | supported | builds the whole system to evaluate it | a warning |
| `replaceDirectDependencies` of nixpkgs | 685 | supported | seconds, and again whenever Nix alone changes | none |
| **A copy of ours, `lighter`** | 685 | a workaround | seconds, only when the package changes | the build stops |

## Decision

- Chosen: `modules/lighter.nix` copies a package, puts an empty folder or a smaller one in place of what it names, and removes files.
  The composition root gives it to the slices.
- Why it wins: on 1 over waiting, on 3 over the others. Between the nixpkgs of 2026-12-28 and 29 only Nix changed: nixpkgs' function,
  which takes Nix, would copy all again under new names, one for each version kept. On kitty both write the same bytes (trial).
- It loses on 2.
- Nothing else is copied for less: uwsm and the headers of hyprtoolkit, 35, need a copy of Hyprland, 67.
- Details: `claude_docs/code/modules.md`, then the docs of `graphics`, `home` and `desktop`.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| Status quo | 1 | nixpkgs took them out |
| `override` | 3 | a cache built it |
| The two of nixpkgs | 3 | they built nothing, or took no Nix |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A package needs what we cut | each cut has who could use it | the slice test `desktop`: LLVM draws, a file is chosen, the screen shared; `terminal` of `test:host` |
| A real card needs more of Mesa | its drivers stay whole | a hope |
| nixpkgs drops what we cut | the build stops, and names it | trial |
| Mesa brings a new driver | a unit test holds the list | `testLeavesOutOfMesaTheVulkanDriversOfNoPc` |

## Confirmation

- `desktop-left-out` of `test:host`, the unit tests of the three slices, `tests/sizes.json`.

## Critique

- "Leave kitty whole: one workaround less, for 74 of 685". Rejected: more for a week, less as long as a version stays.

## Consequences

- An update holds 455 MiB more until the weekly cleanup, and downloads as much as before; kitty alone holds 9 more than it saves.
