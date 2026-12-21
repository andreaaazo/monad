<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the two TLP profiles at their extremes 3, 2026-12-21

- Skill: /implementa
- Commit read: `461fb5f`, `main`, in the worktree `tlp-sata-links`.

## Agreed

- `claude_docs/reports/designs/2026-12-19-the-two-tlp-profiles-at-their-extremes-2.md`,
  increment 5, "SATA links", its choice 3 (ADR 0014), with finding 7 of its third review;
  its third review says "ready". Level: full, the level of the design; `/revisiona` next.

## Points

Two-way doors: a parameter of the kernel, read at the next start, gone with a revert.

| Point | Files | Proof |
| --- | --- | --- |
| `ahci.mobile_lpm_policy=1` with no battery | `modules/power/sata.nix`, `default.nix` | red: not imported, 130/135; on laptops too, 131/135; only on laptops, 126/135; 3 for 1, 130/135 |
| Each machine holds its parameters of `ahci`; from the trial, a laptop declared with no battery | `modules/power/tests.nix` | the same faults |
| The parameter given to the VM, read back as 1 once `ahci` loads | `modules/power/vm-test/` | CI only, `test:slice`; red: the `grep` of the step fails |
| The links, their source, `power-saver` by hand, not measured, the edge cases; the budget 1600 | `power.md`, `modules.md` | 1341 of 1600, 929 of 1000 |

- The design's separate test of the parameter is folded into the machines of ADR 0032,
  which already cover both makers.
- Verified again on Linux 6.18.68: 1 is "no power savings" (`libata.h:516-528`); the
  parameter "applies to all chipsets" (`ahci.c:689-693`); a wake from slumber is 10 ms at
  most (`Kconfig:129-133`).
- ADR 0014 keeps "once implemented": the devices, increment 6, are its last part.

## Mutation trial

| # | Fault in `sata.nix` | Result |
| --- | --- | --- |
| M1 | only on bare metal | killed, 133/135 |
| M2 | not where the report says `laptop` | survived; accepted: a laptop declared with no battery, red, 134/135 |
| M3 | only with a disk that is not NVMe | killed, 132/135 |
| M4 | only on Intel | killed, 133/135 |
| M5 | the option of `modprobe` for the parameter | killed, 130/135 |
| M6 | under `mkDefault` | killed, 130/135 |

- Rerun on the final tests, with the whole slice copied in: the counts above.

## Surface

None: a parameter of a driver already loaded.

## Rollout

- With the next move of `stable` and `nh os switch`, then a start: the parameter reaches
  the kernel only at the boot.
- On a desktop, `grep . /sys/class/scsi_host/host*/link_power_management_policy`:
  `max_performance` in both profiles; `keep_firmware_settings` is a port the board lacks.
- Back if the log of the kernel shows errors of `ata`.

## Checks

- In the worktree, on `461fb5f` with the work: the fast checks exit 0; the unit tests exit
  0, nix-unit 135/135.
- Only CI runs the step of `ahci` in `test:slice`, after the merge: the job `VM (slices)`.

## Verified

- Each proof above, but the VM step. Not verified: the links of a real desktop (ADR 0008).

## Way back

Revert the commit; the parameter leaves at the next start.

## Independent critique

- Level: full. The critics of `/revisiona` read it next.
- Count M: 6 mutants: 1 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 76476 tokens, 7 minutes.

### Brief

```text
You run a mutation trial on a change not yet committed in a NixOS flake. You change nothing in the worktree at `/home/andreaaazo/Dev/monad/.claude/worktrees/tlp-sata-links` or anywhere under `/home/andreaaazo/Dev/monad`; you work only in your own scratch copies under `/home/andreaaazo/.claude/jobs/856d26e7/tmp/mut-inc5/`.

Read first: `/home/andreaaazo/Dev/monad/.claude/worktrees/tlp-sata-links/monados/CLAUDE.md` and "Subagents" of `monados/claude_docs/critique.md` there.

## The change

`modules/power/sata.nix`, new, gives `boot.kernelParams = [ "ahci.mobile_lpm_policy=1" ]` to a machine with no battery: every SATA link at full power from the start. `modules/power/default.nix` imports it.

`modules/power/tests.nix` holds, on eight machines, what the power slice writes, word for word: TLP, its settings, the registers and now the parameters of `ahci`. The machines follow the owner's ADR 0032 (`monados/claude_docs/decisions/0032-*.md`): representative machines, realistic hardware, never the full product.

`modules/power/vm-test/` gives the parameter to a virtual machine and reads it back from `ahci`, in a test only CI runs.

The work is staged in the worktree. Read it with `git -C /home/andreaaazo/Dev/monad/.claude/worktrees/tlp-sata-links diff --cached`.

## The task

1. A committed scratch copy, since the flake reads `git+file:`:
   - `git clone --quiet /home/andreaaazo/Dev/monad/.claude/worktrees/tlp-sata-links <copy>`;
   - copy in `monados/modules/power/` whole from the worktree;
   - `git -C <copy> add -A`.
2. Four to six small faults in `modules/power/sata.nix` or in what it reads, each in its own copy. Each should be a plausible later edit that changes what a machine a deployment can have gets, while looking harmless. Favour:
   - a condition on a fact of the machine (its disks, virtual or not, maker, form, the role's settings);
   - a value or a name moved;
   - the parameter moved where the kernel or the driver does not read it, or merged so another module can drop it.
3. Run each with `cd <copy>; export MISE_TRUSTED_CONFIG_PATHS="$PWD"; /nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake "git+file://$PWD?dir=monados#lib.tests"`. It takes about 40 s; run `git add -A` after each edit. Run the unchanged copy first: it must say 134/134.
4. Return a table: each fault (the exact edit, why it is plausible) and its result (the tests that failed and the count, or "survived"). For each survivor, say:
   - which machines lose the setting;
   - whether such a machine is one a deployment can have;
   - whether any job of CI would show it, the VM test included, which gives the parameter by hand and has a battery.

By words: no `WebFetch`, no long test, no build of a system, nothing written under `/home/andreaaazo/Dev/monad`. At most 400 words in your reply.
```

### Reply

````text
Five of the six faults were caught. The one that survived drops the parameter on a laptop declared with no battery, and no CI job would catch it.

I made every fault in `modules/power/sata.nix`, each in its own copy under `/home/andreaaazo/.claude/jobs/856d26e7/tmp/mut-inc5/m1..m6`. The unchanged copy (`base`) gave 134/134. Nothing under `/home/andreaaazo/Dev/monad` was touched.

| # | Edit | Why it looks harmless | Result |
| --- | --- | --- | --- |
| 1 | condition gains `&& config.hardware.facter.detected.virtualisation.none.enable` | "a VM has no real SATA link" | killed, 132/134: `testHoldsAVirtualDesktopWithIntel`, `testHoldsAVirtualDesktopLikeVader` |
| 2 | condition gains `&& (config.hardware.facter.report.hardware.system.form_factor or null) != "laptop"` | the doc says "laptops keep the kernel's" | **survived**, 134/134 |
| 3 | condition gains `&& lib.any (disk: disk != null && disk.type != "nvme") [ config.monad.disks.main config.monad.disks.bulk ]` | "only where a SATA disk is declared" | killed, 132/134: `testHoldsADesktop`, `testHoldsAVirtualDesktopWithIntel` |
| 4 | condition gains `&& lib.any (cpu: (cpu.vendor_name or null) == "GenuineIntel") …report.hardware.cpu` | the policy once applied only to Intel mobile chipsets | killed, 132/134: `testHoldsADesktop`, `testHoldsAVirtualDesktopLikeVader` |
| 5 | `boot.kernelParams` becomes `boot.extraModprobeConfig = "options ahci mobile_lpm_policy=1"` | "the driver's own option" | killed, 130/134: the four desktop tests |
| 6 | `boot.kernelParams = lib.mkDefault [ … ]` | "let a host override it" | killed, 130/134: the four desktop tests (other modules' normal-priority `kernelParams` drop it) |

On fault 4: my first version used plain `cpu.vendor_name`. That crashed 32 tests (102/134) because the default test CPU has no `vendor_name`. The table shows the rerun with `or null`.

**The survivor (2):**
- **Which machines lose the setting:** a workstation with `battery = false` whose facter report says `form_factor = "laptop"`, for example a laptop with its battery removed or kept docked. It falls back to the kernel's default policy.
- **Can a deployment have one:** yes. `battery` is a free setting of the role, the form comes from the report, and nothing in the contract ties the two. vader (a `desktop` form, `kvm`) is not affected.
- **Would CI show it:** no job would.
  - `test:unit`: none of the eight machines is a laptop with no battery.
  - `test:slice`: the VM has `battery = true` and gives the parameter by hand, so it tests `ahci`, not `sata.nix`.
  - `test:host`: the steps in `installer/vm-test/steps.py` check nothing of `ahci` or the command line.
  - `task check`: only evaluates vader.
- **The test that kills it:** a ninth machine in `tests.nix`, `real { host = workstation { battery = false; }; form_factor = "laptop"; … }`, expecting `forADesktop`. A laptop form with no battery is realistic hardware, so it fits ADR 0032.

Every value or name change is killed by construction, because `tests.nix` compares the `ahci.` parameters word for word. That is why I didn't spend a fault on one.
````

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M2 | Accepted, killed: `aLaptopWithoutItsBattery` | rerun: 134/135 | the code reads the battery, so a machine must split it from the form |
| M1, M3 to M6 | Killed | rerun | |

### Rebuttal

None.

## Sources

All read on 2026-12-21: the design and its third review; ADR 0014; `461fb5f`; Linux
v6.18.68 `libata.h`, `ahci.c`, `Kconfig`, by `gh api`; `task`, nix-unit 2.35.1.
