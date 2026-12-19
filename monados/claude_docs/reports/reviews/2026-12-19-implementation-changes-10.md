<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of changes-10, 2026-12-19

- Skill: /implementa
- Commit read: `a2a46b1`, `main`, with the change of increment 1, "Colours". Not part of it:
  `hosts/vader/host.nix`, `claude_docs/topics/ci/renovate.md`, `../armorer/`.

## Agreed

- `claude_docs/reports/reviews/2026-12-19-changes-10.md`, findings 1 to 5, with the user's
  answers on 1 and 2. Level: full, as the review; `/revisiona` next. The run stopped once at
  the usage limit and went on.

## Points

Two-way doors: a test and docs.

| # | Done | Files | Proof |
| --- | --- | --- | --- |
| 1 | yes: the step of `amdgpu` is in `test:host`, "the test of each host as built, with no new job of CI (the user decided)" | `tests.md` | `vader` boots the default kernel |
| 2 | yes: `testStartsTheDriverOfAmdCardsWithAbmOffOnAMachineLikeVader`, an AMD processor with `hypervisor` and no `cppc`, hibernation, a virtual card, a wide monitor, a desktop, `kvm` | `modules/graphics/tests.nix`, `graphics.md` | red under a condition on hibernation, on `cppc`, and M1, M2, M6 below; green without them, 102/102 |
| 3 | yes: ADR 0015 left the parameter to the plan of the kernel; it belongs to the driver, and chooses no kernel | ADR 0016 | ADR 0015, "Rejected" |
| 4 | yes: the cards' values on mains are the kernel's; the first step of the VM test shows only that TLP started; `nvidia-powerd` stops in a VM with no failed unit | `power.md`, `graphics.md` | the text of `HEAD` |
| 5 | yes: "four mixes of cards" | `graphics.md` | `tests.nix` |

- Budgets, counted whole: `power.md` 1081 of 1100, `graphics.md` 786, `tests.md` 790, ADR
  0016 592; every bullet at 40 words or less.

### The pull request against `main`

As `2026-12-19-implementation-changes-5.md`, with `-6` to `-9`, the cut of
`2026-12-19-implementation-budgets-of-the-docs.md`, and the points above; names and
descriptions as the code has them.

## Mutation trial

| # | Fault | Result |
| --- | --- | --- |
| M1 | the parameter only where every monitor is under 400 mm | survived; accepted, killed by the case of point 2 with a wide monitor |
| M2 | not where `form_factor` is `desktop` | survived; accepted, killed by the same case, a desktop |
| M3 | only with `cppc` | killed by the case of point 2 |
| M4 | only when the report lists an AMD card | killed by both tests |
| M5 | under `lib.mkDefault` | killed by both tests |
| M6 | not where a processor has `hypervisor` | survived; accepted, killed by the same case |

## Surface

None.

## Rollout

As `2026-12-19-implementation-changes-5.md`.

## Checks

- On a copy of `a2a46b1` with the change: the unit tests exit 0, nix-unit 102/102; the fast
  checks exit 0 with the lint of YAML left out, which stops for want of the `uv` that `main`
  pins, on `main` alone too. The formatter of Nix wrote the new test once.

## Verified

- Each fault above, rerun; the counts. Not verified: the lint of YAML here.

## Way back

As `2026-12-19-implementation-changes-5.md`.

## Independent critique

- Level: full, because the change is at the full level. The critics of `/revisiona` read it
  next.
- Count M: 6 mutants: 3 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 69786 tokens, 5 minutes.

### Brief

```text
You run a mutation trial on a change not yet committed in a NixOS flake. You change nothing in the working tree at `/home/andreaaazo/Dev/monad`; you work only in your own scratch copies under `/home/andreaaazo/.claude/jobs/856d26e7/tmp/mut11/`.

Read first: `/home/andreaaazo/Dev/monad/monados/CLAUDE.md` and "Subagents" of `/home/andreaaazo/Dev/monad/monados/claude_docs/critique.md`.

## The change

In `monados/` of the repository (commit `a2a46b1`, plus changes not committed): `modules/graphics/amd.nix` puts `amdgpu.abmlevel=0` on the kernel command line of every machine with `monad.graphics.enable`, with no other condition. Two unit tests in `modules/graphics/tests.nix` hold it: `testStartsTheDriverOfAmdCardsWithAbmOffOnEveryMachine` (32 machines: battery, four card lists, two processor makers, `virtualisation` none or kvm) and the new `testStartsTheDriverOfAmdCardsWithAbmOffOnAMachineLikeVader` (an AMD processor without `cppc`, hibernation on, a virtual card, `kvm`). The test machine is built by `machine` in `tests/default.nix`; `tests/machine.nix` checks where `virtualisation` lands. Read them with `git -C /home/andreaaazo/Dev/monad diff -- monados/modules monados/tests` and `cat` of `monados/modules/graphics/amd.nix` and `monados/tests/machine.nix`.

## The task

1. A committed scratch copy, since the flake reads `git+file:`: `git clone --quiet /home/andreaaazo/Dev/monad <copy>`; copy in every file of `git -C /home/andreaaazo/Dev/monad status --short` under `monados/` except `monados/hosts/vader/host.nix` and `monados/claude_docs/topics/ci/renovate.md`; `git -C <copy> add -A`.
2. Four to six small faults in `amd.nix`, `modules/graphics/report.nix` or `tests/default.nix`, each in its own copy: plausible later edits that would take the parameter from some real machine, or change its value, while looking harmless. Favour conditions on facts the two tests may not vary (for example a monitor, the memory, the kernel, a role setting), and one on the facts the new test is for.
3. For each, run `cd <copy>; export MISE_TRUSTED_CONFIG_PATHS="$PWD"; /nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake "git+file://$PWD?dir=monados#lib.tests"` (about 40 s; `git add -A` after each edit). First on the unchanged copy: it must say 102/102.
4. Return a table: each fault (file, the exact edit, why plausible), the result (the test that failed and the count, or "survived"), and for each survivor which machines lose the parameter and whether `vader` (its `hosts/vader/facter.json` and `host.nix`) would show it in a VM.

By words: no `WebFetch`, no long test, no build of a system, nothing written in `/home/andreaaazo/Dev/monad`. At most 400 words in your reply.
```

### Reply

````text
Mutation trial for `amdgpu.abmlevel=0`. The scratch copies are in `/home/andreaaazo/.claude/jobs/856d26e7/tmp/mut11/` (`base`, `m1` to `m6`, and logs `m*.log`). The copy got 43 files: every file in `status` under `monados/` except vader's `host.nix` and `renovate.md`. On the unchanged copy nix-unit says **102/102**. Nothing was written in `/home/andreaaazo/Dev/monad`.

| # | File and edit | Why it looks plausible | Result |
|---|---|---|---|
| F1 | `amd.nix`: `mkIf (cfg.enable && lib.all (monitor: monitor.detail.width_millimetres or 0 < 400) monitors)`, where `monitors` is the report's `hardware.monitor or [ ]` | "ABM is only for built-in panels; leave large external monitors alone" | **survived**, 102/102 |
| F2 | `amd.nix`: `mkIf (cfg.enable && (report.hardware.system.form_factor or null) != "desktop")` | "Desktops have no panel" | **survived**, 102/102 |
| F3 | `amd.nix`: `mkIf (cfg.enable && lib.any (cpu: lib.elem "cppc" (cpu.features or [ ])) cpus)` (the new test's fact) | "Group it with the amd-pstate machines" | killed, 101/102, by `…OnAMachineLikeVader` only |
| F4 | `report.nix` gains `hasAmd = madeBy "1002" != [ ]`; `amd.nix` uses `mkIf (cfg.enable && report.hasAmd)` | "amdgpu only matters with an AMD card" | killed, 100/102, by both tests |
| F5 | `amd.nix`: `boot.kernelParams = lib.mkDefault [ … ]` | "Let a host override it". It is dropped because memory, boot and core set kernelParams at normal priority | killed, 100/102, by both tests |
| F6 | `amd.nix`: `mkIf (cfg.enable && !virtual)`, where `virtual` means a processor has the `hypervisor` flag | "No panel in a VM" (the `kvm` condition written another way) | **survived**, 102/102 |

**Survivors:**
- **F1:** any machine whose report was taken with a monitor 400 mm or wider loses the parameter. That includes a laptop docked to an external screen during install, which is a real built-in panel losing it. vader keeps it: its QEMU monitor is 325 mm, and `nix eval` of vader's `boot.kernelParams` still gives `["amdgpu.abmlevel=0"]`. The VM test would **not** show it.
- **F2:** every machine whose report says `form_factor = "desktop"` loses it, including APU desktops, and vader too (its `facter.json` says `desktop`; eval gives `[]`). The VM **would** show it: the new `abm-level-of-amdgpu` step expects `0`. Without the parameter the driver keeps its default of -1 ("-1 auto (default)", from `modinfo -p` of `amdgpu.ko.xz` for the 6.18.68 kernel in the store).
- **F6:** every VM loses it. Bare metal is not affected. vader's processor has `hypervisor`, so eval gives `[]`, and the VM **would** show it (it reads -1, not 0).

**Tests that would kill them:** none of the three is checked by a unit test today. The vader-like test uses only `features = [ "aes" ]` and leaves out vader's `hypervisor` flag, its `form_factor` and its monitor. If it took those facts from `hosts/vader/facter.json`, it would kill F2 and F6. A row with a wide monitor would kill F1.

**Tools used:** nix-unit 2.35.1 from the store path given, `nix eval` for vader's `boot.kernelParams` (evaluation only, no build), and `modinfo`.
````

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1, M2, M6 | Accepted, killed by the case of point 2 | rerun: 101/102 each, that test red | |
| M3 to M5 | Killed | the tests named in the table | |

### Rebuttal

None.

## Sources

All read on 2026-12-19: the review; `HEAD` at `a2a46b1`; `hosts/vader/facter.json`; `task`,
nix-unit 2.35.1.
