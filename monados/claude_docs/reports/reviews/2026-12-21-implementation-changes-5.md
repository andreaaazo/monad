<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of changes 5, 2026-12-21

- Skill: /implementa
- Commit read: `5889c7f`, `main`, in the worktree `tlp-tests-of-today`, with increment 2
  and its fixes.

## Agreed

- `claude_docs/reports/reviews/2026-12-20-changes-5.md`, findings 1 to 6, "ready with
  fixes", with the user's answers on 1 and 2. Level: full; `/consegna` next, no new review.

## Points

Two-way doors: tests and docs; no machine changes.

| # | Done | Files | Proof |
| --- | --- | --- | --- |
| 1 | yes: `anIntelDesktop` | `modules/power/tests.nix` | `hwp` without a battery: red, 106/107 |
| 2 | yes: the form `desktop` of `vader`'s report | `modules/power/tests.nix` | an HDD desktop: red, 106/107 |
| 3 | yes: three risks, the copy's drift, the trial, the time | ADR 0032 | the time, measured |
| 4 | yes: every pair of facts, rejected on driver 3; the sources | ADR 0032 | the review |
| 5 | yes: cut | ADR 0032, the register | 593 of 600; the cell 21 |
| 6 | yes: the virtual laptop with no form | `power.md` | 1134 of 1150 |
| trial | yes: `hwp_epp`, Intel with NVIDIA, a SATA SSD, VirtualBox, `hypervisor`, `vader`'s flags | `modules/power/tests.nix` | each survivor red |

## Mutation trial

| # | Fault in `profiles.nix` | Result |
| --- | --- | --- |
| F1 | TLP's defaults by the type of the main disk | killed by the fast checks: the slice's VM test has no disks |
| F1b | the same, with the disks on | survived; accepted: the Intel desktop on a SATA SSD, red |
| F2 | TLP only on bare metal or QEMU | survived; accepted: the Intel virtual desktop on VirtualBox, red |
| F3 | EPP's keys only without `hwp_epp` | survived; accepted: Intel processors with `hwp_epp`, red |
| F4 | TLP off with the flag `hypervisor` | survived; accepted: virtual processors with it, `vader`'s flags whole, red |
| F5 | `base` on battery with Intel and NVIDIA | survived; accepted: the Intel laptop with NVIDIA, red |

- Rerun on the final tests: the 28 faults of the trials and of the critics of `changes-3` to
  `-5`, red, 99 to 106 of 107; M3 with its option and its role.

## Surface

None.

## Rollout

Nothing reaches a machine: the system of each host is the same.

## Checks

- In the worktree `tlp-tests-of-today`, on `5889c7f` with the work: the fast checks exit 0;
  the unit tests exit 0, nix-unit 107/107; nix-unit 34 s on `main`, 30 s here.
- Only CI runs `test:slice` on `q35`, after the merge.

## Verified

- Each proof above, on the final copy. Not verified: `test:slice` on `q35`, left to CI.

## Way back

Revert the commit; no machine changes.

## Independent critique

- Level: full. No new review: the fixes of a review "ready with fixes".
- Count M: 6 mutants: 5 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 131484 tokens, 13 minutes.

### Brief

```text
You run a mutation trial on a change not yet committed in a NixOS flake. You change nothing in the working tree at `/home/andreaaazo/Dev/monad`; you work only in your own scratch copies under `/home/andreaaazo/.claude/jobs/856d26e7/tmp/mut-inc2d/`.

Read first: `/home/andreaaazo/Dev/monad/monados/CLAUDE.md` and "Subagents" of `/home/andreaaazo/Dev/monad/monados/claude_docs/critique.md`.

## The change

In `monados/`, commit `4885269` plus changes not committed, `modules/power/tests.nix` holds what the power slice writes, word for word. That is TLP on, `tlp-pd` off, TLP's settings, and the registers closed, on seven machines chosen by the owner's ADR 0032 (`claude_docs/decisions/0032-the-power-tests-run-on-representative-machines-not-on-the-hosts.md`).

ADR 0032 asks for representative machines: laptops and desktops, physical and virtual, both makers, both settings, `vader`'s values among them, and edge cases that matter. Its limit is no full product and no pairs that no deployment has.

The code under test, `modules/power/profiles.nix`, is unchanged.

A committed copy of the whole change is at the path written in `/home/andreaaazo/.claude/jobs/856d26e7/tmp/inc2/final5.path`. Clone it for each fault, and read `monados/modules/power/tests.nix` there.

## Already tried; do not repeat

Every fault in these folders is already tried and red:
- `/home/andreaaazo/.claude/jobs/856d26e7/tmp/mut-inc2*/`;
- `/home/andreaaazo/.claude/jobs/856d26e7/tmp/critic1[5-7]-*/`.

That covers:
- a value by maker, `cppc`, `hwp` without a battery, cards, the number of cards, NVIDIA's Dynamic Boost;
- a value by form, hibernation, audio, Wi-Fi, an HDD, `stateVersion`, an HDD desktop;
- TLP only with a battery, or off on `kvm` with a battery;
- `tlp-pd` on, the registers by battery, `mkDefault`;
- a renamed key, a moved suffix, a changed or deleted value.

## The task

1. Four to six new small faults in `modules/power/profiles.nix`, or in what it reads, each in its own copy. Each should be a plausible later edit that changes what a machine a deployment can have gets, while looking harmless.
2. Run each with `cd <copy>; export MISE_TRUSTED_CONFIG_PATHS="$PWD"; /nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake "git+file://$PWD?dir=monados#lib.tests"`. It takes about 40 s; run `git add -A` after each edit. Run the unchanged copy first: it must say 107/107.
3. Return a table: each fault (the exact edit, why it is plausible) and its result (the tests that failed and the count, or "survived"). For each survivor, say:
   - which machines lose the setting;
   - whether such a machine is one a deployment can have, or only a pair ADR 0032 leaves out;
   - whether any job of CI would show it.

By words: no `WebFetch`, no long test, no build of a system, nothing written in `/home/andreaaazo/Dev/monad`. At most 400 words in your reply.
```

### Reply

````text
The base copy gives 107/107. All six faults also give 107/107, so every one survived the unit tests. For each, a probe in scratch evaluated a deployment-like machine to show the fault really changes what it gets (`probe.nix`, `*.probe.json`).

Scratch: `/home/andreaaazo/.claude/jobs/856d26e7/tmp/mut-inc2d/` (copies `f1`, `f1b`, `f2` to `f5`, logs `*.log`).

| # | Edit in `profiles.nix` | Why plausible | Unit tests |
| --- | --- | --- | --- |
| F1 | `TLP_DISABLE_DEFAULTS = if config.monad.disks.main.type == "nvme" then 1 else 0` | SATA disks keep TLP's link defaults (increment 5 plans SATA work) | survived; red at `task check`: the power VM-test node has no `monad.disks.main` |
| F1b | the same, guarded by `config.monad.disks.enable &&` | written defensively | survived; `test-slice.drv` same as base |
| F2 | `enable = detected.virtualisation.none.enable \|\| …qemu.enable` | TLP only where it is tested | survived |
| F3 | `CPU_ENERGY_PERF_POLICY_*` only if no CPU has `hwp_epp` | don't fight the firmware's EPP | survived |
| F4 | `enable = !` (some CPU has `hypervisor`) | TLP has nothing to drive in a guest | survived |
| F5 | Intel plus NVIDIA cards: `INTEL_GPU_POWER_PROFILE_ON_SAV = "base"` | on Optimus the Intel card drives the panel | survived |

**The survivors**

- **F1b:** every workstation whose main disk is `ssd` or `hdd` gets `TLP_DISABLE_DEFAULTS = 0`.
  - Deployable: both kinds are in the schema (`modules/disks/options.nix`), but all seven fixtures use `nvme`. It is one fact, not a pair.
  - No CI job shows it: `task check` passes, the VM-test drv is unchanged, and `vader` is `nvme`.
- **F2:** TLP is off on VirtualBox, Hyper-V, Parallels and VMware guests.
  - Deployable: nothing in the schema excludes them, but the fixtures only use `none` and `kvm`.
  - Only the long tests after a merge show it, by accident: the power VM-test node has no report, so TLP goes off there too (`powerVmTest` true→false).
- **F3:** every real Intel CPU with HWP EPP loses the EPP keys.
  - Deployable, most Intel laptops: the fixture Intel CPUs list only `hwp`.
  - No CI job shows it.
- **F4:** TLP is off on every real guest, `vader` among them: `hosts/vader/facter.json` lists `hypervisor`, and its `enable` went true→false.
  - Deployable, the only host today: the fixture virtual CPUs list only `aes`.
  - No CI job shows it: the host VM test never looks at TLP, and the power VM-test node has no report.
- **F5:** Intel-plus-NVIDIA laptops get `base` on battery.
  - This is a pair: in the fixtures NVIDIA only sits beside AMD. But it is a common machine that a deployment can have, not one ADR 0032 excludes.
  - No CI job shows it.

**What would kill them:** the fixture CPUs are made-up one-flag lists, and some facts never vary (the main disk, the hypervisor). F1b, F3, F4 and F5 each give a probe machine different values (`*.probe.json`), so a test holding `laptop` or `desktop` on those machines would fail. Those machines are: an `ssd` main disk, an Intel CPU with `hwp_epp`, `vader`'s real CPU flags for the `vader`-like machine, and an Intel-plus-NVIDIA laptop. A guest on another hypervisor would do the same for F2.
````

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| F1b, F3, F5 | Accepted, killed: hardware as reports have it | rerun: red | the processors had one flag each, and no disk was SATA |
| F2, F4 | Accepted, killed: VirtualBox, the flag `hypervisor`, `vader`'s flags | rerun: red | |
| F1 | Killed | the fast checks | |

### Rebuttal

None.

## Sources

All read on 2026-12-20 and 2026-12-21: the review; ADR 0032; `hosts/vader/facter.json` at `HEAD`; nixpkgs
`23bf3288`, `facter/virtualisation.nix`; `task`, nix-unit 2.35.1.
