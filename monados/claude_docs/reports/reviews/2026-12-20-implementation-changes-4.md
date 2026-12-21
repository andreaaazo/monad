<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of changes 4, 2026-12-20

- Skill: /implementa
- Commit read: `4885269`, `main`, with increment 2 and its fixes. Not part of it: what
  `2026-12-20-implementation-changes-3.md` lists.

## Agreed

- `claude_docs/reports/reviews/2026-12-20-changes-4.md`, finding 1, by ADR 0032; 2 is for
  `/consegna`. Level: full, as the review; `/revisiona` next.

## Points

Two-way doors: tests and docs; no machine changes.

| Machine | Settings of the role | Kills |
| --- | --- | --- |
| `aLaptop`, physical, Intel | `saving` | the faults of the card count |
| `aLaptopWithAmd`, physical, AMD and NVIDIA cards | `fast`, hibernation | a value by Wi-Fi, audio, AMD on battery, Dynamic Boost |
| `aDesktop`, physical, AMD | `fast`, hibernation | a value by Wi-Fi, by `cppc` |
| `aVirtualLaptop`, `kvm`, no form | `saving` | the switch by the form; TLP off on `kvm` with a battery |
| `aVirtualDesktop`, `kvm`, Intel | `saving` | TLP only with a battery |
| `aVirtualDesktopLikeVader`, `kvm`, AMD, `1234:1111` | `vader`'s whole host, at `HEAD` | a value by Wi-Fi, an HDD, `stateVersion` |

- Done, `modules/power/tests.nix`: the two virtual machines, `fast` on the physical AMD
  machines, and `tlp-pd` held off on each. `power.md` names them, by ADR 0032.
- Proof: each fault above, rerun on the final tests, red, 99 to 105 of 106. They come from
  the critics of `changes-4`, this trial and the earlier ones; N4, rejected before, is red.
- Budgets: `power.md` 1122 of 1150; ADR 0032 501 of 600.
- `vader`'s host is copied at `HEAD`; its keyboard `us` in the tree is another session's.

## Mutation trial

| # | Fault in `profiles.nix` | Result |
| --- | --- | --- |
| F1 | TLP's defaults back with an HDD | killed by the fast checks: the slice's VM test has no disks |
| F1b | the same, with the disks on | survived; accepted: the machine like `vader` has its disks, red |
| F2 | `CPU_BOOST_ON_PRF` from `stateVersion` 27.05 | survived; accepted: `vader`'s `stateVersion`, red |
| F3 | the boost on battery with Dynamic Boost | survived; accepted: an NVIDIA card on the AMD laptop, red |
| F4 | `tlp-pd` on | survived; accepted: held off on each machine, 100/106 |
| F5 | the governor `performance` without a battery | killed, 103/106 |
| F6 | `scsiLinkPolicy` without a battery | killed by TLP's assertion |

## Surface

None.

## Rollout

Nothing reaches a machine: the system of each host is the same.

## Checks

- On a committed copy of `4885269` with the change: the fast checks exit 0; the unit tests
  exit 0, nix-unit 106/106.
- Only CI runs `test:slice` on `q35`, after the merge.

## Verified

- Each proof above, on the final copy. Not verified: `test:slice` on `q35`, left to CI.

## Way back

Revert the commit; no machine changes.

## Independent critique

- Level: full. The critics of `/revisiona` read it next, ADR 0032 with it.
- Count M: 7 mutants: 4 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 123782 tokens, 14 minutes.

### Brief

```text
You run a mutation trial on a change not yet committed in a NixOS flake. You change nothing in the working tree at `/home/andreaaazo/Dev/monad`; you work only in your own scratch copies under `/home/andreaaazo/.claude/jobs/856d26e7/tmp/mut-inc2c/`.

Read first: `/home/andreaaazo/Dev/monad/monados/CLAUDE.md` and "Subagents" of `/home/andreaaazo/Dev/monad/monados/claude_docs/critique.md`.

## The change

In `monados/`, commit `4885269` plus changes not committed, `modules/power/tests.nix` holds what the power slice writes, word for word: `services.tlp.enable`, `services.tlp.settings` and `hardware.cpu.x86.msr.enable`. It checks them on six machines:
- `aLaptop`: physical, Intel with `hwp`, Intel and AMD cards, the role's settings `saving`;
- `aLaptopWithAmd`: physical, AMD with `cppc`, the settings `fast` and hibernation;
- `aDesktop`: physical, AMD;
- `aVirtualLaptop`: `kvm`, with a battery and no form in its report;
- `aVirtualDesktop`: `kvm`, with Intel;
- `aVirtualDesktopLikeVader`: `kvm`, with `vader`'s values.

It also looks each key of the desktop up in the pinned source of TLP. The code under test is `modules/power/profiles.nix`, unchanged. The owner's rule for these machines is ADR 0032 (`claude_docs/decisions/0032-the-power-tests-run-on-representative-machines-not-on-the-hosts.md`): representative machines, never the full product.

A committed copy of the whole change is the path written in `/home/andreaaazo/.claude/jobs/856d26e7/tmp/inc2/final4.path`. Clone it for each fault. Read `monados/modules/power/tests.nix`, `monados/modules/power/profiles.nix`, `monados/tests/default.nix` and `monados/tests/host.nix` there.

## Already tried; do not repeat

The change kills each of these faults:
- the boost by the processor's maker, by `cppc`, or on battery with AMD;
- `TLP_PROFILE_DEFAULT` by hibernation;
- `balanced` by the form;
- the switch by the form;
- the keys of a card by its maker or by the number of cards;
- a key renamed, a suffix moved, a value changed or deleted;
- TLP only with a battery, or off on `kvm` with a battery;
- the registers by the battery;
- a value by the audio, or by Wi-Fi;
- `mkDefault` on the settings;
- `profiles.nix` not imported.

## The task

1. Four to six new small faults in `modules/power/profiles.nix`, or in what it reads, each in its own copy. Each should be a plausible later edit that changes what a machine a deployment can have gets from TLP, while looking harmless. Favour facts the six machines still share or move together, and conditions a real edit could bring.
2. Run each with `cd <copy>; export MISE_TRUSTED_CONFIG_PATHS="$PWD"; /nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake "git+file://$PWD?dir=monados#lib.tests"`. It takes about 40 s; run `git add -A` after each edit. Run the unchanged copy first: it must say 106/106.
3. Return a table: each fault (the exact edit, why it is plausible) and its result (the tests that failed and the count, or "survived"). For each survivor, say which machines lose the setting, whether such a machine is one a deployment can have, and whether any job of CI would show it.

By words: no `WebFetch`, no long test, no build of a system, nothing written in `/home/andreaaazo/Dev/monad`. At most 400 words in your reply.
```

### Reply

````text
Four of the seven faults survive every job of CI. Two of them change `vader` itself, because the six machines all share `stateVersion = "26.11"`, `bulk = null`, an nvme main disk and no NVIDIA card. The unchanged copy gave 106/106.

Scratch copies are in `/home/andreaaazo/.claude/jobs/856d26e7/tmp/mut-inc2c/`, one folder per fault. Each fault's unit log is `<fault>.log` and its flake-check log is `<fault>.check.log`. All edits are in `modules/power/profiles.nix`.

| # | Edit | Why plausible | Unit tests |
| --- | --- | --- | --- |
| F1 | `TLP_DISABLE_DEFAULTS = if lib.any (d: d != null && d.type == "hdd") [ main bulk ] then 0 else 1` | let TLP spin down an HDD | 106/106 pass; the fast checks fail (below) |
| F1b | F1 guarded by `config.monad.disks.enable &&` | the obvious fix to F1's error | survived |
| F2 | `${if lib.versionAtLeast config.system.stateVersion "27.05" then "CPU_BOOST_ON_PRF" else "CPU_BOOST_ON_AC"} = 1` | prepares the TLP 1.11 rename for new installs | survived |
| F3 | `CPU_BOOST_ON_SAV = if config.hardware.nvidia.dynamicBoost.enable then 1 else 0` | "Dynamic Boost needs turbo" | survived |
| F4 | `pd.enable = true;` | shows the profile in the bar | survived |
| F5 | `powerManagement.cpuFreqGovernor = lib.mkIf (!cfg.battery) "performance"` | a desktop at full speed | killed, 103/106: `testHoldsADesktop`, `…VirtualDesktopLikeVader`, `…VirtualDesktopWithIntel` |
| F6 | `powerManagement.scsiLinkPolicy = lib.mkIf (!cfg.battery) "max_performance"` | increment 5, the SATA links | killed, 100/106 by TLP's assertion, all outside power: `contract.testExampleEvaluates`, two `core`, one each in `graphics`, `persistence`, `users`; the power tests pass |

How F1 dies: the flake check of the fast checks instantiates the power slice VM test, where `monad.disks.main` has no value, so evaluation fails. I ran it on the copy with `scripts/flake/check`.

**Survivors** (each checked by evaluation; the fast checks' flake check passes on all four):
- **F1b**: any machine with an HDD gets all of TLP's defaults, ABM in `power-saver` among them.
  - Deployable: yes, `vader`, through its bulk HDD (`TLP_DISABLE_DEFAULTS` evaluates to 0).
  - CI: no job sees it. The slice VM test has the disks off, and the host VM test checks no TLP.
- **F2**: a machine with `stateVersion` 27.05 or later gets a key TLP 1.10.2 does not know (it is not in its source), so it has no boost setting on mains.
  - Deployable: yes, `vader` (27.05).
  - The known-keys test reads only `aDesktop`, at 26.11. No CI job sees it.
- **F3**: an NVIDIA laptop from Turing on keeps turbo on in `power-saver`.
  - Deployable: yes, the graphics slice supports it; I evaluated a `vader` variant with an RTX card and a battery.
  - No host has one today. No CI job sees it.
- **F4**: every machine gets the D-Bus interface of `tlp-pd`, so a desktop program can pick `balanced` or hold a profile.
  - No test holds `services.tlp.pd`. I did not run the slice VM test (a long test); it checks only the mode and failed units, so it likely passes.

**Tests that would kill them:**
- Give `aVirtualDesktopLikeVader` the `disks` and `stateVersion` of `vader`. Today it copies only the role fields, against ADR 0032's "`vader`'s values among them". This kills F1b and F2.
- Add an NVIDIA laptop with a battery. This kills F3.
- Hold `services.tlp.pd.enable = false`. This kills F4.
````

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| F1b, F2 | Accepted, killed: `vader`'s whole host | rerun: red | the role alone left out what the owner called `vader`'s values |
| F3 | Accepted, killed: an NVIDIA card | rerun: red | |
| F4 | Accepted, killed: `tlp-pd` held off | rerun: 100/106 | the tests held TLP, not what sits beside it |
| F1, F5, F6 | Killed | the reply | |

### Rebuttal

None.

## Sources

All read on 2026-12-20: the review; ADR 0032; `HEAD` at `4885269`; `task`, nix-unit 2.35.1.
