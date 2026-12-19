<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of changes-3, 2026-12-19

- Skill: /implementa
- Commit read: `0571be4`, with the changes not yet committed: increment 1, "Colours", of
  `claude_docs/reports/designs/2026-12-19-the-two-tlp-profiles-at-their-extremes-2.md`, and the
  fixes of `claude_docs/reports/reviews/2026-12-19-changes-2.md`, written by
  `claude_docs/reports/reviews/2026-12-19-implementation-the-two-tlp-profiles-at-their-extremes.md`
  and `claude_docs/reports/reviews/2026-12-19-implementation-changes-2.md`; what the runs of that
  design wrote in `claude_docs/`, and the lines of `/progetta` and of the checklist. Not part of
  this change, from other sessions: `hosts/vader/host.nix`, `claude_docs/topics/ci/renovate.md`
  and the worktree `../.claude/worktrees/sre-indaga-memory-benchmark`.

## Agreed

- `claude_docs/reports/reviews/2026-12-19-changes-3.md`, findings 1 to 5, with the fixes it
  chose, except one, below. One review, so one run.
- Finding 2 changed in this run, by the user. The fix it chose set only the option nixpkgs
  derives from the report, `hardware.facter.detected.virtualisation.none.enable`. Tried in a
  scratch copy: a condition that reads the report itself, as `modules/graphics/report.nix`
  already does for the cards, `(config.hardware.facter.report.virtualisation or null) !=
  "none"`, kept every test green, 100/100, and would take the parameter from every real
  machine. So the report says it: `machine` of `tests/default.nix` takes `virtualisation`.
- Level: full. The run fixes the findings of a review at the full level, so it has that level
  ("The level of a run", `claude_docs/critique.md`). `/revisiona` attacks the diff next.
- Finding 5 is about sentences of the earlier reports, which the body of the pull request
  would repeat. A report is never rewritten: "The pull request against `main`" below describes
  the whole of it, and says which sentences it replaces; `/consegna` reads it.

## Points

Every point is a two-way door: tests, the name of a step and docs, read by no module of a
host. A revert gives back what was there before.

| # | Done | Files | Proof |
| --- | --- | --- | --- |
| 1 | yes: a fourth card list, `[ amd oldNvidia ]` | `modules/graphics/tests.nix` | `amd.nix` under "only recent NVIDIA cards, or none": 100/100 with the test as it was, 99/100 with the list, `❌ graphics.testKeepsTheColoursOfTheAmdPanelOnEveryMachine` |
| 2 | yes, as the user chose: `machine` writes `virtualisation` into the report when a test gives it; the test runs on `none` and `kvm`, 32 machines; `testRunsOnARealMachineAndAVirtualOne` shows that nixpkgs reads the two apart, by M6 below | `tests/default.nix`, `modules/graphics/tests.nix` | `amd.nix` under "virtual only", read on the option and on the report: 100/100 each with the test as it was, 99/100 each with the axis, the same test red. The other tests keep their report: `lib.optionalAttrs false` is `{ }` (`lib/attrsets.nix:1479` of nixpkgs), and they stay green. The new test: red under M6, green without it |
| 3 | yes: `graphics.md` says which conditions on hibernation and `cppc` only `test:host` sees, while `vader` has both, and that the unit test sees the opposite ones | `claude_docs/code/modules/graphics.md` | critic A's trial in `2026-12-19-changes-3.md`: "only with hibernation" turns the unit test red |
| 4 | yes: the step is `abm-level-of-amdgpu`, in the group `DRIVER` | `core/vm-test/steps.py` | `compare()` prints the name; its red now reads `abm-level-of-amdgpu is -1, not 0` |
| 5 | yes: "The pull request against `main`" below | this report | `git diff 0571be4` of each path, and each new file read |

- Without `amd.nix` imported the test is red with 32 machines too (99/100, before the test of
  the report).
- Docs of this run: `graphics.md`, the unit test with the old NVIDIA card and the two kinds of
  machine, the report and not the option (the user decided); `tests.md`, how a test gives
  `virtualisation` to `machine`, and what nixpkgs takes a report without it for
  (`facter/virtualisation.nix`: `none` is `report.virtualisation or null == "none"`, and `kvm`
  is in the list of `qemu`); ADR 0016, its Confirmation.

### The question asked

| Question | Answer, 2026-12-19 |
| --- | --- |
| How the fake report of the unit test says that the machine is real: in the report, through an argument of `machine` absent by default, or only in the option nixpkgs derives, as the review chose | in the report, as recommended. The first answer read the question as a test on real hardware; asked again, with "nothing runs on real hardware nor in a VM: it is a unit test of Nix" |

### The pull request against `main`

- Code:
  - `modules/graphics/amd.nix`, new: `amdgpu.abmlevel=0` whenever the slice is on; its import
    in `modules/graphics/default.nix`.
  - `modules/graphics/options.nix`: the description of `enable` ends with "The built-in panel of
    an AMD card keeps its colours faithful: ABM, which dims its backlight at their cost, stays
    off"; `docs/options.md` changes that one line, written by `task --dir .. docs`.
  - `modules/graphics/tests.nix`: `testKeepsTheColoursOfTheAmdPanelOnEveryMachine`, on 32
    machines: with and without a battery; an AMD card, an Intel card alone, an AMD card beside
    a recent NVIDIA card and beside an old one; processors of both makers; a report that says
    `none` and one that says `kvm`. `testRunsOnARealMachineAndAVirtualOne`: nixpkgs reads
    `none` as a real machine and `kvm` as a virtual one.
  - `tests/default.nix`: `machine` takes `virtualisation`, put into the report only when given.
  - `core/vm-test/steps.py`: the group `DRIVER`, with the step `abm-level-of-amdgpu`, after the
    desktop.
- Docs of the code:
  - `graphics.md`: in "Files" the row of `amd.nix`, and the row of `tests.nix` rewritten with
    "the colours of an AMD panel", the one line of `main` it changes; the parameter and why it
    has no condition; its tests and the facts they do not vary; in "Open points", the check of
    the first AMD notebook.
  - `tests.md`: the count of 101 tests; the rule "A setting is held word for word only when it
    is a decision of the owner that breaks in silence" (the user decided); how a test gives
    `virtualisation`; the step of `test:host` on the driver of AMD cards; in "Open points", the
    unit test that will read the source of TLP (ADR 0017), not yet in the code.
  - `power.md`: ABM now by ADR 0016, kept off by the graphics slice; the line on
    `TLP_DISABLE_DEFAULTS`, which now names the SATA links, USB and the NMI watchdog; the line on
    `amd_pstate=active`, set by nixpkgs on a machine that is not virtual; nine rows of
    "Rejected": `high` for an AMD card, `CPU_MAX_PERF_ON_SAV`, `SOUND_POWER_SAVE_ON_BAT`, the
    hard disks that stop, `MAX_LOST_WORK_SECS_ON_BAT` with `DISK_IDLE_SECS_ON_BAT`,
    `AHCI_RUNTIME_PM_ON_BAT`, `DEVICES_TO_DISABLE_ON_BAT*`, `USB_AUTOSUSPEND`, `NMI_WATCHDOG`;
    in "Open points", the increments 3 to 7 decided and not yet in the code, the corrections of
    the design they take, auto-cpufreq, system76-power and `powertop --auto-tune` never
    weighed, and what TLP 1.11 brings.
- Decisions: ADRs 0013 to 0017, new; 0010 "Superseded by 0015" and 0015 "Superseded by 0016";
  their rows in the register.
- Bars: in `.claude/skills/progetta/SKILL.md`, the lines on a non-goal that gives less than
  the request, on the other writers of a file in the Risks of a choice, and on the test of
  each value and each fact a slice reads; in `.claude/skills/revisiona/checklist.md`, the line
  on the description of a setting and the line on the kind of machine a test runs on (the user
  said yes to each).
- Reports: the designs `2026-12-18-the-two-tlp-profiles-at-their-extremes.md`,
  `2026-12-19-the-two-tlp-profiles-at-their-extremes.md` and `-2`; the reviews
  `2026-12-19-design-the-two-tlp-profiles-at-their-extremes.md`, `-2` and `-3`,
  `2026-12-19-changes-2.md` and `-3`; the implementations
  `2026-12-19-implementation-the-two-tlp-profiles-at-their-extremes.md`,
  `2026-12-19-implementation-changes-2.md` and this one.

This replaces, of the earlier reports:

- of `2026-12-19-implementation-the-two-tlp-profiles-at-their-extremes.md`, "Points": "No
  generated page changes", since one line of `docs/options.md` changes; and "twelve machines",
  now 32;
- of `2026-12-19-implementation-changes-2.md`: the whole of "The pull request against
  `main`"; in "Points", row 3, the sentence on hibernation and `cppc`, as finding 3 says; in
  "Checks", the name of the step, now `abm-level-of-amdgpu`.

## Mutation trial

| # | Fault | Result |
| --- | --- | --- |
| M1 | `amd.nix` only with `cfg.battery` | killed: `graphics.testKeepsTheColoursOfTheAmdPanelOnEveryMachine`, 99/100 |
| M2 | `amd.nix` only when `report.nix` lists an AMD card, the option ADR 0016 rejected | killed: the same test, 99/100 |
| M3 | `amd.nix` not on a machine that nixpkgs takes for QEMU | killed: the same test, 99/100 |
| M4 | `amd.nix` only on an AMD processor | killed: the same test, 99/100 |
| M5 | the parameter under `lib.mkDefault` | killed: the same test, 99/100; nixpkgs defines `boot.kernelParams` at normal priority, so the value is dropped |
| M6 | `tests/default.nix`: `virtualisation` merged into `hardware`, not at the top of the report | survived, 100/100, alone and with M3: the two kinds become one machine. Accepted, with `testRunsOnARealMachineAndAVirtualOne` |

- M6, rerun: 100/100 with the test as it was, and 100/100 with a condition that drops the
  parameter on a real machine, which then takes it from every notebook; `VM (hosts)` does not
  see that, since `vader` says `kvm`. With the new test: 100/101 each,
  `❌ graphics.testRunsOnARealMachineAndAVirtualOne`; 101/101 without a fault.
- The note of the reply on `monitor`: a condition "only with a monitor" is killed, since no
  report of the unit tests lists one; its opposite is seen by `VM (hosts)`, since the report
  of `vader` lists a monitor (`hosts/vader/facter.json`), as long as it does. The slice reads
  no monitor.

## Surface

- This run: none. It changes only files that no module of a host reads: `tests/default.nix`
  and `modules/graphics/tests.nix`, read by `lib.tests`, and `core/vm-test/steps.py`, read by
  `test:host`.
- The pull request: one entry, `amdgpu.abmlevel=0` on the command line of the kernel of every
  machine with the graphics slice. Need: the colours of an AMD panel (ADR 0016). Threat: a
  program of `root` that turns ABM on; at 0 the driver creates no `panel_power_savings` to do
  it. Test: the unit test, and the step of `test:host`.

## Rollout

- It reaches a machine with the next move of `stable` and `nh os switch`
  (`claude_docs/topics/release.md`). The parameter is in the new entry of the boot menu and
  applies at the next start; until then a loaded `amdgpu` keeps -1. Nothing restarts.
- Checks after the next start, read-only, as the first report gives them:
  - every machine: `grep --only-matching --fixed-strings amdgpu.abmlevel=0 /proc/cmdline`;
  - an AMD card: `cat /sys/module/amdgpu/parameters/abmlevel` reads 0;
  - an AMD panel: `find /sys/class/drm/card*-eDP-*/ -maxdepth 2 -name panel_power_savings`
    prints nothing.
- The signal to go back: the screen of an AMD machine stays black at the start, or
  `abmlevel` does not read 0.

## Checks

- The fast checks, `task --dir .. check`: exit 0, "all checks passed!". The unit tests,
  `task --dir .. test:unit`: exit 0; nix-unit 100/100, the 20 tests of Python "OK", the Go
  tests "ok". Both in a clone at `0571be4` with every uncommitted file. Again after the test of M6, and with this report: 101/101, and the fast checks exit 0; the
  formatter of Nix (`task --dir .. fmt`) broke one line of the new test first.
- nix-unit alone took 35 s with the test on 32 machines, against 26 to 28 s with 12 (one run
  each).
- In the tree itself the evaluation stops while `modules/graphics/amd.nix` is not tracked by
  Git, since the flake reads `git+file:`; the commands of `/consegna` add it.
- Only CI shows the step of `test:host` on the whole of `vader`, in the job `VM (hosts)` of
  `.github/workflows/monados.yml`, after the merge: `amdgpu` loaded by `modprobe`, and
  `abmlevel` at 0. Its red reads `abm-level-of-amdgpu is -1, not 0` when the parameter is
  missing, and an empty value when the driver does not load.

## Verified

- Verified: each new row of the test, red under the fault it is for and green without it; the
  test of the report, red under M6; the other tests on an unchanged report; the fast checks
  and the unit tests.
- Not verified: a real AMD panel (ADR 0008); the step on the whole host, left to CI.

## Way back

- Revert the commit: the release after it drops the parameter, from the start that follows.
  Or the previous entry of the boot menu, at the next start, while it is among the last three
  (`modules/boot/loader.nix`, `configurationLimit = 3`). Nothing is kept on disk.

## Independent critique

- Level: full, because the run fixes the findings of a review at the full level. The critics
  of `/revisiona` attack the diff next: no critic ran here.
- Mutation trial M: 6 faults: 5 killed, 1 survived and accepted with the test that kills it. Cost: 102012 tokens, 9 minutes.

### Brief

```text
You run a mutation trial on a change not yet committed in a NixOS flake. You change nothing in the working tree at `/home/andreaaazo/Dev/monad`; you work only in your own scratch copy under `/home/andreaaazo/.claude/jobs/856d26e7/tmp/mut3/`.

Read first: `/home/andreaaazo/Dev/monad/monados/CLAUDE.md`, `/home/andreaaazo/Dev/monad/monados/claude_docs/principles.md` (principle 4), and "Subagents" of `/home/andreaaazo/Dev/monad/monados/claude_docs/critique.md`.

## The change

In the project folder `monados/` of the repository (current commit `0571be4`, plus changes not committed):
- `modules/graphics/amd.nix` (new): puts `amdgpu.abmlevel=0` on the kernel command line of every machine with `monad.graphics.enable`, with no other condition. Imported by `modules/graphics/default.nix`.
- `modules/graphics/tests.nix`: the test `testKeepsTheColoursOfTheAmdPanelOnEveryMachine`, over battery, four card lists, two processor makers and two values of the facter report's `virtualisation`.
- `tests/default.nix`: the function `machine` that builds a test machine from a fake facter report; it takes an optional `virtualisation`, written into the report when given.
- `core/vm-test/steps.py`: a step of the virtual-machine test of a host (CI only; do not run it).
Read them with `git -C /home/andreaaazo/Dev/monad diff -- monados/modules monados/tests monados/core` and `cat /home/andreaaazo/Dev/monad/monados/modules/graphics/amd.nix`. The slice reads the facter report through `modules/graphics/report.nix`; the facter modules of nixpkgs are at `/nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source/nixos/modules/hardware/facter/`.

## The task

1. Make the scratch copy, committed, since the flake reads `git+file:` and new files must be tracked: `git clone --quiet /home/andreaaazo/Dev/monad <copy>`; copy in every file of `git -C /home/andreaaazo/Dev/monad status --short` except `.claude/` at the root of the monorepo (paths relative to the repo root); `git -C <copy> add -A`.
2. Make four to six small faults in what the change protects, each in its own copy: the kind of condition or value a later edit of `amd.nix`, `report.nix` or `tests/default.nix` could plausibly introduce and that would take the parameter away from some real machine, or change its value, while looking harmless. Choose them yourself from reading the code: a value changed, a condition added or inverted on a fact the slice or nixpkgs reads, an element left out.
3. For each, run the unit tests of Nix: `cd <copy>; export MISE_TRUSTED_CONFIG_PATHS="$PWD"; /nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake "git+file://$PWD?dir=monados#lib.tests"` (about 35 s; `git add -A` in the copy after each edit). First run it once on the unchanged copy: it must say 100/100.
4. Return a table: each fault (file, the exact edit, why it is plausible), the result (the test that failed, by name, and the count, or "survived"), and for each survivor which machines lose the parameter.

By words: no `WebFetch`, no long test (no `task test`, no `task bench`, no build of a system, no virtual machine), nothing written in `/home/andreaaazo/Dev/monad`.
```

### Reply

````text
## Mutation trial: `amdgpu.abmlevel=0` (graphics slice)

**Result: 5 of 6 faults killed. The one survivor is in the test harness (`tests/default.nix`), not in `amd.nix`. I checked a test that kills it.**

**Scratch copy.** I made `/home/andreaaazo/.claude/jobs/856d26e7/tmp/mut3/base`: a clone of the repo at HEAD `0571be4` plus every file in `git status`, except the root `.claude/`, all staged with `git add -A`. Each fault has its own copy beside it (`m1` … `m6`, `m63`, `k0`, `k6`, `k63`), with a `.log` next to each.

**Baseline.** The unit tests on the unchanged copy: **100/100**. I ran them with the nix-unit command from the brief (store path `hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1`). Nothing was written in `/home/andreaaazo/Dev/monad`.

**Working tree changed during the run.** Since I copied it, three doc files changed in the working tree: `claude_docs/code/modules/graphics.md`, `claude_docs/code/tests.md` and ADR 0016. I did not make those changes. Every code file is still byte-identical to the scratch copy.

| # | File | Exact edit | Why plausible | Result |
|---|---|---|---|---|
| F1 | `modules/graphics/amd.nix` | `lib.mkIf cfg.enable` → `lib.mkIf (cfg.enable && cfg.battery)` | "ABM dims a notebook's backlight; a desktop has none" | **Killed**: `graphics.testKeepsTheColoursOfTheAmdPanelOnEveryMachine`, 99/100. 16 of the 32 cases lost it, all with battery=false. On a real machine: an AMD all-in-one or any eDP panel declared `battery = false`. |
| F2 | `report.nix` + `amd.nix` | Added `hasAmd = madeBy "1002" != [ ];` to report.nix; amd.nix imports report and uses `lib.mkIf (cfg.enable && report.hasAmd)` | Same pattern as `nvidia.nix`; it is the option ADR 0016 rejected | **Killed**: same test, 99/100. 8 cases lost it, the `[ intel ]` list. |
| F3 | `amd.nix` | `lib.mkIf (cfg.enable && !config.hardware.facter.detected.virtualisation.qemu.enable)` | "vader is a KVM guest; a QEMU guest has no panel" | **Killed**: same test, 99/100. 16 cases lost it, all with virtualisation `kvm`. |
| F4 | `amd.nix` | Added `hasAmdProcessor = lib.any (cpu: cpu.vendor_name or null == "AuthenticAMD") (config.hardware.facter.report.hardware.cpu or [ ]);` and `lib.mkIf (cfg.enable && hasAmdProcessor)` | "An AMD panel belongs to an APU"; it is the fact nixpkgs's `hasAmdCpu` reads | **Killed**: same test, 99/100. 16 cases lost it, all `GenuineIntel`. |
| F5 | `amd.nix` | `boot.kernelParams = lib.mkDefault [ "amdgpu.abmlevel=0" ];` | "Let a host override it" | **Killed**: same test, 99/100. All 32 cases lost it, because nixpkgs always defines `boot.kernelParams = [ "loglevel=..." ]` at normal priority (`nixos/modules/system/boot/kernel.nix:427-429`), which discards the mkDefault value. |
| F6 | `tests/default.nix` | In HEAD's layout, `// hardware;` → `// hardware // lib.optionalAttrs (virtualisation != null) { inherit virtualisation; };`, so the value ends up in `hardware.virtualisation` instead of the top of the report | A one-line edit instead of re-indenting the 25 lines the change actually re-indents | **Survived**, 100/100 |
| F6+F3 | both | F6 together with F3 | Shows what F6 hides | **Survived**, 100/100 |

**Survivors and which machines lose the parameter**

- **F6 alone:** no machine loses it, because the harness only builds test machines. But it switches off the test's virtualisation dimension. nixpkgs reads `report.virtualisation or null` at the top of the report (`facter/virtualisation.nix:28-50`), so with F6 `none.enable` and `qemu.enable` are both false in all 32 cases. The "none" and "kvm" runs become the same machine.
- **F6+F3:** every machine whose report says `qemu`, `kvm` or `bochs` loses the parameter:
  - vader (its `facter.json` has `"virtualisation":"kvm"`);
  - any QEMU/KVM guest with an AMD card passed through.
  
  The CI-only VM test of the host would probably catch it: the `abm-level-of-amdgpu` step in `core/vm-test/steps.py` would read -1 instead of 0 on vader. That is from reading the code; I did not run it.

**A test that kills F6, checked in scratch.** I added this to `modules/graphics/tests.nix`. I did not run the project's formatter on it.

```nix
  testWritesTheVirtualisationAtTheTopOfTheReport = {
    expr =
      map
        (
          virtualisation:
          let
            detected = (machine { inherit virtualisation; }).config.hardware.facter.detected.virtualisation;
          in
          [
            detected.none.enable
            detected.qemu.enable
          ]
        )
        [
          "none"
          "kvm"
        ];
    expected = [ [ true false ] [ false true ] ];
  };
```

- Unchanged copy (`k0`): 101/101.
- F6 (`k6`): 100/101; only the new test fails, returning `[ [ false false ] [ false false ] ]`.
- F6+F3 (`k63`): 100/101; also only the new test fails.

**What I could see but did not test.** The fake reports never vary a few facts: `monitor`, the kernel version, and the other slices. That is harmless today. The only role that turns graphics on is `workstation`, and it turns on every slice, so a condition on `monad.power` or `monad.desktop` would change nothing on any real host yet. A condition on `monitor` would be killed, since every fake report leaves it out. Left to CI: the VM test of the host.
````

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 to M5 | Killed | the test named in each row | |
| M6 | Accepted, with `testRunsOnARealMachineAndAVirtualOne` | rerun above: 100/100 without the test, 100/101 with it | work: an argument added to the harness gets a test that nixpkgs reads it where the code under test does |

### Rebuttal

None: no finding was rejected.

## Sources

All read on 2026-12-19.

- The review `claude_docs/reports/reviews/2026-12-19-changes-3.md`; the code of each path, and
  `git diff 0571be4` of the pull request.
- nixpkgs `23bf3288`: `nixos/modules/hardware/facter/virtualisation.nix`, `lib/attrsets.nix`.
- Tools: `task` of the root, nix-unit 2.35.1 of the pinned nixpkgs, Nix of the machine.
