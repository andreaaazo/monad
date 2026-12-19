<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the-two-tlp-profiles-at-their-extremes, 2026-12-19

- Skill: /implementa
- Commit read: `0732893`, with the changes not yet committed of the runs of this design
  (ADRs 0013 to 0017, the status of 0010, the register, `claude_docs/code/modules/power.md`,
  `graphics.md` and `tests.md`, the designs and reviews of the subject, the line of
  `/progetta`). Not part of this change, from other sessions: `hosts/vader/host.nix` (the
  layout of the keyboard), `claude_docs/topics/ci/renovate.md`, and the worktree
  `../.claude/worktrees/incident-release-app-permission`.

## Agreed

- `claude_docs/reports/designs/2026-12-19-the-two-tlp-profiles-at-their-extremes-2.md`,
  increment 1, "Colours": `amdgpu.abmlevel=0` on every machine with the graphics slice, its
  unit test, and a step of `test:host` that loads `amdgpu` and reads the value back. With the
  fix of finding 2 of
  `claude_docs/reports/reviews/2026-12-19-design-the-two-tlp-profiles-at-their-extremes-3.md`:
  the test runs with a battery and without, on processors of both makers.
- Level: full. The run fixes a finding of a review at the full level, so it has at least that
  level ("The level of a run", `claude_docs/critique.md`). Alone, the increment would be
  normal: a two-way door that reaches every machine and no critical part. `/revisiona`
  attacks the diff next.
- Verified again at the pinned sources before the code: `abmlevel` of `amdgpu`, 0 off and -1
  the default, read-only after the load (`amdgpu_drv.c:900-914`, Linux v6.18.68, the kernel
  of `vader`); at 0 or more no `panel_power_savings` (`amdgpu_dm.c:7590-7593`, created at
  `:7729-7730` in the group `amdgpu` of the connector, `:7585`); `boot.kernelParams`, a list
  of strings with no space (`nixos/modules/system/boot/kernel.nix:172-182`, nixpkgs
  `23bf3288`), where nixpkgs writes its own `amdgpu` options
  (`services/hardware/amdgpu.nix:49`). Each holds.

## Points

| Point | Done | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| The parameter, whenever the slice is on, with no condition on the card | yes | `modules/graphics/amd.nix`, new; its import in `modules/graphics/default.nix` | two-way, from the next start | the unit test below |
| Its unit test, `testKeepsTheColoursOfTheAmdPanelOnEveryMachine`: twelve machines, with a battery and without; an AMD card, an Intel card alone, or an AMD card beside a recent NVIDIA one; an AMD or an Intel processor. On each the parameter once, at 0, as a literal | yes | `modules/graphics/tests.nix` | two-way | seen to fail without the import of `amd.nix`: twelve empty lists where twelve `[ "amdgpu.abmlevel=0" ]` were expected; then 100/100 with it. The third list of cards comes from the mutation trial (f4). The mutants below |
| `test:host` loads `amdgpu` after the desktop and reads `abmlevel`, which must be 0 | yes | `core/vm-test/steps.py` | two-way | runs only in CI: the job `VM (hosts)` of monadOS, after the merge. Its red: `AssertionError` with `colours-of-the-amd-panel is -1, not 0` among the faults it names. The behaviour it reads, reproduced: the kernel and the modules of `vader` in QEMU, `modprobe` exit 0 in each case, `abmlevel` 0 with the parameter, -1 without it, -1 with a wrong name (`abm_level`), whose only trace is "amdgpu: unknown parameter 'abm_level' ignored" in the log |
| The docs of the paths | yes | `claude_docs/code/modules/graphics.md` (how the parameter works, its test, the check on the first AMD notebook; the open point removed), `claude_docs/code/modules/power.md` (ABM is ADR 0016, kept off by the graphics slice), `claude_docs/code/tests.md` (what `test:host` checks; 100 tests), ADR 0016 (`Details:`) | two-way | read against the code |

- No new ADR: the decision is ADR 0016. No generated page changes: the schema is the same,
  and the docs check of the fast checks is green.
- `vader` has no AMD card: there the driver never loads, and the parameter stays on the
  command line, unread.
- The doc of the slice and ADR 0016 name the third list of cards.
- To ship with this pull request, by finding 11 of the review: what the runs of this design
  wrote in `claude_docs/` (ADRs 0013 to 0017, the status of 0010, the register, the docs, the
  designs, the reviews and this report) and the line of `.claude/skills/progetta/SKILL.md`.

## Mutation trial

Two sets, each fault one change to `modules/graphics/amd.nix`, run with nix-unit 2.35.1 on a
committed clone of the tree.

By the author, eleven mutants, on the group `graphics` and then on all of `lib.tests`; rerun
on the test as it ships:

| Mutant | Result |
| --- | --- |
| `amd.nix` not imported | killed: `testKeepsTheColoursOfTheAmdPanelOnEveryMachine`, twelve empty lists (its `expr`, evaluated) |
| the value 1; the value -1 | killed: the same |
| the name `amdgpu.abm_level` | killed: the same |
| only with a battery; only without one | killed: the same |
| only with an AMD card; only without one | killed: the same |
| only with an AMD processor; only with an Intel one | killed: the same |
| no condition on `enable` | killed: `slices.testSetNothingWhenOff` |

By a general-purpose subagent, six mutants of its own choice, aimed at the facts the test does
not vary ("Reply" below): three killed, three survived. Each survivor rerun by the author, as
the agent made it, against the test as it was and against two stronger ones:

| Survivor | Machine it breaks | As it was, 8 machines | Card lists, 12 | Every fact, 48 | Verdict |
| --- | --- | --- | --- | --- | --- |
| f4, not with only recent NVIDIA cards | a notebook with an AMD panel and a recent NVIDIA card: the machine the parameter is for | survived | killed | killed | accepted: the test gets the card list `[ amd recentNvidia ]`, and the slice reads that fact (`report.nix`); `vader` keeps the parameter under it, so no job would see it |
| f5, not with hibernation | every workstation with `hibernation = true`, `vader` among them | survived | survived | killed | rejected, with the job that sees it: `VM (hosts)` of monadOS. `vader` loses the parameter under it (evaluated: `[]`), so the step of `test:host` reads -1 (reproduced in QEMU), and `stable` moves only to a commit green there (`claude_docs/topics/release.md`). The opposite condition the unit test kills, since its host has no hibernation |
| f6, only with `cppc` | every machine with no `cppc`, `vader` among them | survived | survived | killed | rejected, with `VM (hosts)`, as f5: `vader` has no `cppc` and loses the parameter (evaluated: `[]`). The opposite condition the unit test kills, since its processors have `cppc` |

- The test with every fact costs about 6 s more at each run of the unit tests (31 s against
  25 s, the whole of `lib.tests`, measured on the machine of the user), for two facts that
  the graphics slice does not read; the card lists cost nothing measurable. The colours of a
  machine are not lost either way: f5 and f6 stop the release.

## Surface

- One entry: `amdgpu.abmlevel=0` on the command line of the kernel of every machine with the
  graphics slice. `vader` evaluated before (`0732893` with the docs of this run) and after,
  with `system.configurationRevision` held at `null` so that the commit does not change the
  paths: the files of `/etc`, the systemd units, the udev packages, the open ports, the
  wrappers, the system packages, the options of `modprobe`, the sysctls and the modules of
  the kernel and of the initrd are the same; `boot.kernelParams` gains the one line.
- Need: the colours of an AMD panel stay faithful (ADR 0016). Threat: a program of `root`
  that turns ABM on. The surface shrinks: at 0 the driver creates no `panel_power_savings`.
  Test: the unit test, and `test:host` for the name of the parameter.
- The step of `test:host` runs `modprobe amdgpu` as `root` in its virtual machine only.

## Rollout

- It reaches a machine with the next move of `stable` and `nh os switch`
  (`claude_docs/topics/release.md`). The parameter is in the new entry of the boot menu, and
  applies at the next start; until then a loaded `amdgpu` keeps -1, as today. Nothing else
  restarts.
- Checks after the next start, read-only:
  - every machine: `grep --only-matching --fixed-strings amdgpu.abmlevel=0 /proc/cmdline` prints the
    parameter; on `vader`, the only check, since its card is `bochs`;
  - an AMD card: `cat /sys/module/amdgpu/parameters/abmlevel` reads 0 (`amdgpu_drv.c:914`,
    mode 0444);
  - an AMD panel: `find /sys/class/drm/card*-eDP-*/ -maxdepth 2 -name panel_power_savings`
    prints nothing (`amdgpu_dm.c:7585`, `:7729-7730`).
- The signal to go back: the screen of an AMD machine stays black at the start, or
  `abmlevel` does not read 0.

## Checks

- The fast checks, `task --dir .. check`: exit 0, "all checks passed!". The unit tests,
  `task --dir .. test:unit`: exit 0; nix-unit 100/100, the 20 tests of Python, the Go tests
  "ok". Both in a clone with every uncommitted file of the tree, this report among them. In
  the tree itself the fast checks stop at the licenses, on a program that another session
  built in its worktree,
  `../.claude/worktrees/incident-release-app-permission/tools/monad-yamlfmt/bin/monad-yamlfmt`:
  no file of this change.
- Only CI shows the step of `test:host` on the whole of `vader`, in the job `VM (hosts)` of
  monadOS after the merge: that the driver loads there with no failed unit, and the value
  it holds.

## Verified

- Verified: the parameter and its effect at the pinned kernel; the type of
  `boot.kernelParams` at the pinned nixpkgs; the value the driver holds with the kernel and
  the modules of `vader` (`/nix/store/wanrl1dlldmmz8g0r02a90rlpmqyfs1d-linux-6.18.68-modules`,
  the path of its `kernel.modules`), with `kmod` 31, in QEMU 11.1.2; the surface of `vader`;
  the test seen red without the change.
- Not verified: a real AMD panel, by the owner's choice (ADR 0008): whether its driver shows
  no `panel_power_savings`, and its colours; the new step on the whole host, left to CI;
  inferred: loading `amdgpu` in that machine binds no device, since its card is `bochs`, and
  starts no unit.

## Way back

- Revert the commit: the next release drops the parameter, from the start after it. Or the
  previous entry of the boot menu, at once. Nothing is kept on disk.

## Independent critique

- Level: full, because the run fixes a finding of a review at the full level. At the full
  level the critics of `/revisiona` attack the diff: no critic ran here.
- Critic: none in this run. The mutation trial: one general-purpose subagent, at its usual
  effort, since it is no critic. Its first run stopped at the weekly limit of the API; on the
  word of the owner ("fallo ripartire continua") it was resumed from where it stopped.
- Count M: 6 mutants: 1 accepted, 2 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 72728 tokens, 3 minutes, of the resumed run; the first run, stopped by the limit, reported none.

### Brief

````text
You run a mutation trial: you make small faults in a scratch copy of a Nix project, one at a time, and say which unit test fails on each, or "survived". You change nothing outside your scratch copy.

Read first: `/home/andreaaazo/Dev/monad/monados/CLAUDE.md`, then `/home/andreaaazo/Dev/monad/monados/claude_docs/code/tests.md`.

## The change under trial

In `/home/andreaaazo/.claude/jobs/856d26e7/tmp/i1/tree` (a committed clone of the monorepo; never write there) the files below, under `monados/`:
- `modules/graphics/amd.nix` (new): the kernel parameter `amdgpu.abmlevel=0`, whenever the graphics slice is on;
- `modules/graphics/default.nix`: its import;
- `modules/graphics/tests.nix`: the test `testKeepsTheColoursOfTheAmdPanelOnEveryMachine`;
- `core/vm-test/steps.py`: a step that runs only in CI, in a virtual machine. Leave it out of the faults.

What the project claims: the parameter reaches every machine with the slice on, with or without a battery, whatever its graphics card and the maker of its processor, and no machine with the slice off.

## What to do

1. `git clone /home/andreaaazo/.claude/jobs/856d26e7/tmp/i1/tree /home/andreaaazo/.claude/jobs/856d26e7/tmp/i1/agent/<fault>` for each fault, so that they run side by side (at most three at once).
2. Make four to six small faults of your own choice in the code (never in the tests): a value changed, a condition inverted or added, an element left out. Look above all for a fault that breaks the claim on some real machine while every test stays green: read what a host and its hardware report may hold (`contracts/host/`, `tests/default.nix`, `tests/host.nix`, `roles/`, the other files of `modules/graphics/`), and choose conditions on facts the test does not vary.
3. On each, run the unit tests of Nix:
   `cd <clone>; export MISE_TRUSTED_CONFIG_PATHS="$PWD"; /nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake "git+file://$PWD?dir=monados#lib.tests"`
   It takes about half a minute. Run it first once on an untouched clone: it must say 100/100. A fault that does not evaluate at all is not a fault: choose another.

## Limits

No `WebFetch`, no web, no virtual machine, no `task test`, no `task bench`, no build of a system; nothing written outside `/home/andreaaazo/.claude/jobs/856d26e7/tmp/i1/agent/`; no commit, push or pull request; no `sudo`.

## Return

A table: for each fault its exact diff line, the machine it would break, and the test that failed (its name) or "survived". For a survivor, say whether the fault is equivalent (no real machine changes) or real, with your evidence, and the smallest change to a test that would kill it. Nothing else.

----- sent when it was resumed, after the limit of the API -----

Resume the mutation trial where you stopped: the API limit cut you off. Your clones under /home/andreaaazo/.claude/jobs/856d26e7/tmp/i1/agent/ (untouched, f1-auto, f2-battery, f3-slice-off, f4-nvidia, f5-hibernation, f6-cppc) are still there: reuse them, finish running the unit tests on each fault, and return the table your brief asks for. Same limits as before.
````

### Reply

````text
Baseline: the untouched clone passes nix-unit 100/100. Every fault and every probe lives only under `/home/andreaaazo/.claude/jobs/856d26e7/tmp/i1/agent/`. Each fault is a single change to `monados/modules/graphics/amd.nix`, and every one of them evaluates.

| # | Clone | Exact diff line | Machine it would break | Result |
|---|---|---|---|---|
| 1 | f1-auto | `+  config = lib.mkIf cfg.enable { boot.kernelParams = [ "amdgpu.abmlevel=-1" ]; };` | every machine with the slice on: the driver picks ABM itself again | ❌ `graphics.testKeepsTheColoursOfTheAmdPanelOnEveryMachine` |
| 2 | f2-battery | `+  config = lib.mkIf (cfg.enable && cfg.battery) { boot.kernelParams = [ "amdgpu.abmlevel=0" ]; };` | every workstation without a battery (vader) | ❌ `graphics.testKeepsTheColoursOfTheAmdPanelOnEveryMachine` |
| 3 | f3-slice-off | `+  config = { boot.kernelParams = [ "amdgpu.abmlevel=0" ]; };` (with `_:` as the module header) | every machine with the slice off, such as a `server` role, which never turns graphics on | ❌ `slices.testSetNothingWhenOff` |
| 4 | f4-nvidia | `+  config = lib.mkIf (cfg.enable && !report.hasOnlyRecentNvidia) { boot.kernelParams = [ "amdgpu.abmlevel=0" ]; };` (plus `report = import ./report.nix { inherit config lib; };`) | a laptop with a Radeon iGPU driving the panel and an RTX 20+ / GTX 16 dGPU. `hasOnlyRecentNvidia` checks only the NVIDIA cards, so it is true there. | **survived** (100/100) |
| 5 | f5-hibernation | `+  config = lib.mkIf (cfg.enable && !config.monad.disks.hibernation) { boot.kernelParams = [ "amdgpu.abmlevel=0" ]; };` | every workstation with `hibernation = true`, vader among them | **survived** (100/100) |
| 6 | f6-cppc | `+  config = lib.mkIf (cfg.enable && lib.any (cpu: lib.elem "cppc" cpu.features) config.hardware.facter.report.hardware.cpu) { boot.kernelParams = [ "amdgpu.abmlevel=0" ]; };` | every machine whose facter report has no `cppc` flag: vader (`QEMU Virtual CPU`, AuthenticAMD, no `cppc`), and CPUs from before AMD Zen 2 or without CPPC | **survived** (100/100) |

## The three survivors

All three are real faults, not equivalent ones. Each changes what a machine gets.

- **f5 and f6**: I ran `nix eval` on `nixosConfigurations.vader.config.boot.kernelParams` (with `/usr/bin/nix` 2.34.3), filtered to `amdgpu.abmlevel*`:
  - untouched: `["amdgpu.abmlevel=0"]`
  - f5-hibernation: `[]`
  - f6-cppc: `[]`

  So vader, a real host in `hosts/`, loses the parameter under both faults.
- **Why the test misses them**: it never varies these facts.
  - It always passes `features = [ "aes" "cppc" ]`.
  - Its host comes from `tests/host.nix`, which has `hibernation = false`.
  - Its card list is only `[ amd ]` or `[ intel ]`, never NVIDIA.

## The smallest test change that kills each

Each change touches only `testKeepsTheColoursOfTheAmdPanelOnEveryMachine` in `modules/graphics/tests.nix`. I ran each one against an untouched clone (100/100, so it is green on the correct code) and against its fault (99/100, with the test above failing).

- **Kills f4** (probe clones kA-untouched and kA-f4): add `recentNvidia` to the `card` list and change `lib.replicate 8` to `lib.replicate 12`. The machine closest to the real hybrid laptop would be the list `[ amd recentNvidia ]`, but that needs the axis to hold card lists instead of single cards.
- **Kills f5** (kB-untouched, kB-f5):
  - add `hibernation` to the lambda's arguments;
  - change `host = workstation { inherit battery; };` to `host = workstation { inherit battery hibernation; };` (only the one inside this test);
  - add the axis `hibernation = [ true false ];`;
  - change `lib.replicate 8` to `lib.replicate 16`.
- **Kills f6** (kC-untouched, kC-f6):
  - add `features` to the lambda's arguments;
  - replace `inherit vendor_name; features = [ "aes" "cppc" ];` with `inherit features vendor_name;`;
  - add the axis `features = [ [ "aes" "cppc" ] [ "aes" ] ];`;
  - change `lib.replicate 8` to `lib.replicate 16`.

If all three changes go in together, the test runs 2×3×2×2×2 = 48 machines, and `expected` becomes `lib.replicate 48 [ "amdgpu.abmlevel=0" ]`. I did not run that combined version; each change was tested on its own.
````

### Verdicts

| Finding | Verdict | Evidence |
| --- | --- | --- |
| f1, f2, f3: killed | nothing to do | the tests named in "Reply" |
| f4 survived: a notebook with an AMD panel and a recent NVIDIA card | accepted, fixed | rerun: killed by the test with the card list `[ amd recentNvidia ]`, 99/100; 100/100 without the fault |
| f5 survived: not with hibernation | rejected, seen by `VM (hosts)` | `vader` evaluated under it: `[]`; the step of `test:host` reads -1 without the parameter (QEMU); `stable` waits for that job |
| f6 survived: only with `cppc` | rejected, seen by `VM (hosts)` | `vader` evaluated under it: `[]`, its report has no `cppc`; the rest as f5 |

- f4 passed the design and its review. The line that the owner added to `/progetta` in that
  review covers it ("each fact of the host and of the report that a slice reads, and its
  opposite"), and came after the design: no new line is proposed, and nothing is to decide.

## Sources

- Linux v6.18.68 (`gregkh/linux`, tag `v6.18.68`), read on 2026-12-19 with `gh api`:
  `drivers/gpu/drm/amd/amdgpu/amdgpu_drv.c` (blob `ac27698`),
  `drivers/gpu/drm/amd/display/amdgpu_dm/amdgpu_dm.c` (blob `cd149be`), each the same as the
  copy read.
- nixpkgs `23bf3288d87fd6d46b0f2ef6e7050b770839f5d6`, the lock of monados:
  `nixos/modules/system/boot/kernel.nix`, `nixos/modules/services/hardware/amdgpu.nix`.
- The kernel of `vader`, `/nix/store/pvzr7xk0s20jv6cn124lijs9zj1xz90a-linux-6.18.68`, and its
  modules; `kmod` 31; QEMU 11.1.2 of the store; nix-unit 2.35.1 of the pinned nixpkgs; run
  on 2026-12-19.
- Not verified: a real AMD panel (ADR 0008).
