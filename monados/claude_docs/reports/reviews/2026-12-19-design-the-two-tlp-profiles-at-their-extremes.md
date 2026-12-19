<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of design-the-two-tlp-profiles-at-their-extremes, 2026-12-19

- Skill: /revisiona
- Commit: `e0fc8a1`, with the changes not yet committed. The work is
  `claude_docs/reports/designs/2026-12-18-the-two-tlp-profiles-at-their-extremes.md`, ADRs
  0013, 0014 and 0015, and their lines in `claude_docs/code/modules/power.md`. The other
  changes in the tree belong to other sessions. The run started on 2026-12-18.
- The reviewer wrote the design, in the same session: the two critics are its only
  independent readers.

## Verdict

Not ready. No finding is blocking, but ten are important, and a design is never rewritten:
most values have no test, the owner has now changed three choices, and four arguments are
missing or wrong. A new design answers them.
Level: full, because the change reaches the bus of the disk and of the network, which can
stop a deployment.

## Findings

Each fix is for the new design, unless it says "done". Paths start from `monados/`; the
sources are Linux 6.18.68 and TLP 1.10.2.

1. **Most values can be deleted or inverted with every test green.** Design, G1 and
   "Tests"; ADR 0013, "Confirmation". No test reads the two `CPU_MIN_PERF` or the two
   `PCIE_ASPM` values, so increment 4 ships with none, though G1 says "Met: the unit
   tests". A notebook could stay at full speed on battery, unseen. Important; reproduced:
   Intel at 5 on mains and 100 on battery gives 9/9, and so do the four keys deleted.
   Found by A1 and B1.
   - Fix: a unit test that holds each value of both profiles word for word, seen to fail
     on each. The owner allowed it, with a criterion: finding 16.
2. **The test of the partners passes on a key that TLP never reads.** Design, "Tests",
   first row. It accepts `_ON_SAV` or `_ON_BAT` for every key. With `CPU_MIN_PERF_ON_BAT`
   an Intel notebook stays at 100% on battery; with `RUNTIME_PM_ON_SAV` no device sleeps.
   Both give 9/9. Important; reproduced. Found by B2.
   - Fix: the test states the one partner of each key at 1.10.2: `_ON_BAT` for
     `RUNTIME_PM` and `SATA_LINKPWR`, `_ON_SAV` for the others. It runs on a processor
     with `cppc` too, so it sees the governor.
3. **The colours are not guarded between two runs of TLP.** Design, G4; ADR 0015. G4 says
   "even after another program turns ABM on", but TLP writes only at the boot, at a move
   of the charger and after a suspension. Important; verified (`tlp.in`;
   `amdgpu_dm.c:7589-7593`). Found by B3.
   - To decide, asked: TLP, or the parameter `amdgpu.abmlevel=0`, which leaves no file to
     turn ABM on with? Answer: "Parametro del driver (Consigliata)".
   - Done: ADR 0016 supersedes 0015. Fix: the parameter in the graphics slice, with the
     place it is written verified on its source, and no ABM key of TLP.
4. **Three non-goals gave less than "al massimo su tutto", and were not asked.** Design,
   "Non-goals": the SATA links, USB and the NMI watchdog are "what other slices own" or
   "the kernel", but no slice sets any of them. Important; verified (no match in
   `modules/`, `core/` and `roles/`; `defaults.conf:22-57`). Found by A4 and B7, and by the
   author for SATA.
   - To decide, asked, with none as an option. Answer: "Dischi SATA al massimo
     (Consigliata)" alone, so USB and the watchdog stay out (the user decided).
   - Done: ADR 0014 and the "Rejected" of `power.md`.
   - Fix: `SATA_LINKPWR_ON_AC = "max_performance"`, and a value for the battery. The
     question named `med_power_with_dipm`, but a fact found afterwards goes against it:
     where the machine suspends to idle, the kernel already picks the deeper
     `min_power_with_partial` (`ahci.c:1881-1886`), so TLP would save less than today. The
     design weighs both, with the risk for the data.
5. **The gate on `cppc` leaves out AMD desktops whose driver is active.** Design, choices
   1 and 5; ADR 0013. The flag marks only the processors that use a register; the others go
   through shared memory, in the same default mode. Important; verified
   (`amd-pstate.c:2160-2170`); which processors is inferred. Found by A2.
   - To decide, asked. Answer: "Sì, anche senza cppc (Consigliata)" on a machine with no
     battery. Done: ADR 0013.
   - Fix: the governor with no battery, or with `cppc`; a test for each side.
6. **The risk of an AMD notebook held at its lowest frequency names one cause of three.**
   Design, "Pre-mortem"; ADR 0013. `amd-pstate` also stays out when the preferred power
   profile of the firmware is unspecified, out of range, or that of a server before family
   0x1A, and an `amd_pstate=` parameter can make it passive. Important; verified
   (`amd-pstate.c:1765-1783,2120-2156`). Found by A3.
   - Done: ADR 0013, "Risks" and "Revisit when", which now names the plan of the kernel.
     Fix: the same in the design, with `scaling_driver` still the first check.
7. **The processor held up is never weighed against Dynamic Boost.** Design, choice 1. On
   a notebook with a battery and a recent NVIDIA card, processor and card share one power
   limit (ADR 0006), so a game may lose speed. Choice 4 uses that very argument for AMD
   cards. Important; the omission is verified, the loss inferred. Found by A6 and B6.
   - Done: a risk of ADR 0013. The cap of `nvidia-powerd` wins over the floor
     (`intel_pstate.c:2880-2909`), so nothing breaks.
   - Fix: the design weighs it, and "Rollout" gets its measure: one game on that machine,
     with 100 and with 0. It stays an open point, since no real hardware is in the plan
     (ADR 0008).
8. **ASPM off on mains has no source for its gain, and the owner was not told that TLP
   advises against it.** ADR 0014. TLP marks `default` "recommended" and uses it on mains
   too (`tlp.conf.in:447`, `defaults.conf:33`); principle 18 asks a measure or a source.
   Important; verified. Found by B5.
   - To decide, asked with both facts. Answer: "Spento col caricatore (Consigliata)".
   - Done: ADR 0014 gives the source of the effect, the time a link takes to wake
     (`aspm.c:496-504`), and says it is not measured. Fix: the same in the design.
9. **Plain `powersave` for the links on battery is argued one way only, and ADR 0014 does
   not have it.** The design says it "can save less". Where the firmware left ASPM off,
   `default` saves nothing and `powersave` does. Important; verified (`aspm.c:291-322`).
   Found by A5.
   - Done: a row in "Options" and one in "Rejected" of ADR 0014. `default` still wins: TLP
     recommends it, and it turns on no link the firmware had left awake.
   - Fix: both sides in the design, and in "Rollout" the check that shows which case a
     notebook is.
10. **"The sound controller keeps the default of its driver" is false on many recent
    notebooks.** ADR 0014, "Consequences". Their sound runs on the SOF drivers of Intel or
    on `pci-ps` of AMD, which are not in the list, so TLP keeps them awake on mains also
    where the host chose `saving`. Important; verified for the drivers
    (`sof-pci-dev.c:181`, `pci-ps.c:671`), inferred for which notebooks. Found by the
    author and by B4.
    - Done: ADR 0014 says so. They are not listed: the list exists for the functions of a
      card (ADR 0004), and one name for each platform would go stale. `saving` still
      holds on battery.
    - Fix: the design and the doc of the sound say it.
11. **Increment 2 holds two steps that can ship apart**: the percentage of Intel, with no
    gate, and the governor, with `report.nix`. Their risks and their signals to roll back
    differ. Minor; verified. Found by A7. Fix: two increments, and the tests of finding 2
    in the first one that writes a key.
12. **After `sudo tlp balanced` by hand the profiles are mixed**: the floor, the governor
    and ASPM stay as on mains, while the PCI devices may sleep. Minor; verified. Found by
    the author and by A8. Fix: `power.md` says so, beside the line on the cards.
13. **The floor of AMD is the nominal frequency only where the firmware sets no minimum of
    its own** (`amd-pstate.c:633`). Minor; verified. Found by B8. Done: ADR 0013. Fix: the
    same in the design.
14. **The design does not say why `auto` is safe for a SATA disk.** Each port forbids the
    sleep, and so holds its controller awake (`libata-transport.c:305`). Minor; verified
    for the port, inferred for the controller. Found by A (no number) and B9. Done: ADR
    0014.
15. **"Every processor lists `cppc`" is not tested as "every"**: `lib.any` in place of
    `lib.all` passes. Minor; reproduced. Found by B10. Fix: a report with two processors,
    one without the flag.
16. **The design changes a rule of `tests.md` without asking.** Minor; verified. Found by
    B12.
    - To decide, asked with a criterion. Answer: "Sì, con questo criterio (Consigliata)".
      Done: `claude_docs/code/tests.md`. It covers the values of the graphics cards too,
      which no test holds today: the new design takes them in.
17. **With two built-in AMD panels TLP stops at the first one already at 0**
    (`set_abm_level`). Minor; verified. Found by the author and by B11. Done: it goes with
    finding 3.
18. **The later step to TLP 1.11 misses two names**: `RUNTIME_PM_ON_SAV`, which is new, and
    `_ON_BAT`, which becomes `_ON_BAL`. Minor; verified (`05-tlp-func-pm` and
    `rename.conf:46-71` at 1.11.0). Found by A10. Done: `power.md`. Fix: the test of
    finding 2 fails when the names change, so it names them.
19. **The list reaches PCI domain `0000` only** (`05-tlp-func-pm:73`), so a device behind
    Intel VMD follows the profile whatever its driver. Minor; verified for TLP, inferred
    for the machines. Found by the author. Done: a risk of ADR 0014.
20. **Two line references are wrong.** `intel_pstate.c:1760-1786` in ADR 0013 is
    `1736-1764`; `1777-1778,3546` in the design is `1753-1754,3507`. The `echo` of zsh
    turned each `\n` of the source into a new line. The other references were read again on
    files saved from the source, and hold. Minor; verified. Found by the author. Done: ADR
    0013.

Rejected: A9, the NVIDIA card left at `on`. Its driver lets the card sleep by itself
(`dynamic-power.c:953-975` calls `nv_allow_runtime_suspend`, `nv.c:6336-6355`, at
620.85.02), and that flag is what `power/control` shows. Its advice is kept: "Rollout"
reads `power/control` beside `runtime_status`.

Right as it is: the order of TLP's writes, 0 as the way back of the Intel floor, `default`
written for ASPM, the NVMe disk left awake, the drivers of the cards in the list, the key
`_ON_BAT` for the PCI devices, and the logic of the test in the virtual machine, read and
not run.

## Doors

None is one-way. `abmlevel=0` applies from the next boot, and so does its removal; the
values of TLP stay until a reboot once their keys are gone, as the design says.

## Since the last review

No earlier review of this design. The last ones of the path,
`2026-12-18-implementation-graphics-cards-in-the-power-profiles.md` and its `-2`, left
three minor findings, all fixed in `claude_docs/code/modules/power.md`.

## Checks

Not applicable: no code changed. In the scratch clone of the design the 9 unit tests of the
slice pass, and they still pass on each of the five faults of findings 1, 2 and 15. The
fast checks, `task --dir .. check`, on the docs and the lines this review changed: exit 0,
"all checks passed!".

## Independent critique

- Level: full, because the change reaches the bus of the disk and of the network, which can
  stop a deployment.
- Critic: `.claude/agents/critic.md`, two, at medium effort as the user decided.
- Count A: 10 findings: 7 accepted, 1 rejected, 2 to decide; 0 withdrawn after the rebuttal. Cost: 177314 tokens, 7 minutes.
- Count B: 12 findings: 8 accepted, 0 rejected, 4 to decide; 0 withdrawn after the rebuttal. Cost: 177385 tokens, 7 minutes.
- The author's own findings, noted before any reply: 4 for the SATA links, 10, 12, 17, 19
  and 20. Reply A arrived before they were written into a draft.

### Brief

Brief A:

```text
Work in `/home/andreaaazo/Dev/monad/monados`; paths below start from there.

## The work

A design, not code yet: `claude_docs/reports/designs/2026-12-18-the-two-tlp-profiles-at-their-extremes.md`, read whole, with the three ADRs it adds, `claude_docs/decisions/0013-the-processor-is-held-at-its-maximum-on-mains.md`, `claude_docs/decisions/0014-pci-devices-stay-awake-on-mains-and-sleep-on-battery.md` and `claude_docs/decisions/0015-tlp-writes-abm-off-in-both-profiles.md`, and its uncommitted lines in `claude_docs/code/modules/power.md`. The code it would change: `modules/power/`, with `tests/` and `modules/disks/report.nix`. The code its author tried, not part of the repo: `/home/andreaaazo/.claude/jobs/856d26e7/tmp/tlp-extremes/monados/modules/power/`, a scratch clone; read it, and copy the clone to a folder of your own under `/home/andreaaazo/.claude/jobs/856d26e7/tmp/critic-a/` before you run or change anything.

The working tree holds changes of other sessions (the installer, the home, the skills, ADRs 0003, 0009, 0011, 0012): they are not the work.

## The request, as the owner gave it

"i due profili di TLP agli estremi: performance al massimo su tutto, power-saver al massimo risparmio, riaprendo le scelte che li limitano" Pero sempre massima affidabilita ai colori fedeli.

## The bar, read each whole before you judge

`CLAUDE.md`; `claude_docs/principles.md`; `claude_docs/sources.md`; `claude_docs/overview.md`; of `.claude/skills/revisiona/checklist.md` the first half, as its table "The two halves" gives it: Reversibility and blast radius, Configuration and composition, State and data, Start and storage, Deployment and update; and its "Scale of gravity"; the docs `claude_docs/code/modules/power.md`, `claude_docs/code/modules/graphics.md`, `claude_docs/code/modules/disks.md` and `claude_docs/code/modules/network.md`; the ADRs in force of the area, 0004 to 0008.

Pinned sources: nixpkgs at `/nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source`; TLP 1.10.2 (`linrunner/TLP`, tag `1.10.2`) and Linux 6.18.68 (`gregkh/linux`, tag `v6.18.68`) with `gh api`; the configuration of the pinned kernel at `/nix/store/8dlbbl4mr8zfcwnshkq44zcq6jj2g8fz-linux-config-6.18.68`.

## The question

Find what is wrong. Each finding with evidence anyone can rerun. Does the design do what was asked, no less and no more? Is every option verified on its source, each runner-up argued, each door named right, each non-goal sound, and the plan complete, cut into increments that ship apart, each green and reverted alone, in order? Then walk each section of your half of the checklist over what the design will write.

## Rules

No `WebFetch`. No long test: no `task test`, no `task bench`, no virtual machine, no build of a system. Nothing written in the working tree. Never raise your privileges.
```

Brief B:

```text
Work in `/home/andreaaazo/Dev/monad/monados`; paths below start from there.

## The work

A design, not code yet: `claude_docs/reports/designs/2026-12-18-the-two-tlp-profiles-at-their-extremes.md`, read whole, with the three ADRs it adds, `claude_docs/decisions/0013-the-processor-is-held-at-its-maximum-on-mains.md`, `claude_docs/decisions/0014-pci-devices-stay-awake-on-mains-and-sleep-on-battery.md` and `claude_docs/decisions/0015-tlp-writes-abm-off-in-both-profiles.md`, and its uncommitted lines in `claude_docs/code/modules/power.md`. The code it would change: `modules/power/`, with `tests/` and `modules/disks/report.nix`. The code its author tried, not part of the repo: `/home/andreaaazo/.claude/jobs/856d26e7/tmp/tlp-extremes/monados/modules/power/`, a scratch clone; read it, and copy the clone to a folder of your own under `/home/andreaaazo/.claude/jobs/856d26e7/tmp/critic-b/` before you run or change anything.

The working tree holds changes of other sessions (the installer, the home, the skills, ADRs 0003, 0009, 0011, 0012): they are not the work.

## The request, as the owner gave it

"i due profili di TLP agli estremi: performance al massimo su tutto, power-saver al massimo risparmio, riaprendo le scelte che li limitano" Pero sempre massima affidabilita ai colori fedeli.

## The bar, read each whole before you judge

`CLAUDE.md`; `claude_docs/principles.md`; `claude_docs/sources.md`; of `.claude/skills/revisiona/checklist.md` the second half, as its table "The two halves" gives it: Services, Security, Dependencies and cost, Tests; and its "Scale of gravity"; the docs `claude_docs/code/modules/power.md`, `claude_docs/code/tests.md`, `claude_docs/code/modules/audio.md`, `claude_docs/code/modules/bluetooth.md` and `claude_docs/code/roles.md`; the ADRs in force of the area, 0004 to 0008.

Pinned sources: nixpkgs at `/nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source`; TLP 1.10.2 (`linrunner/TLP`, tag `1.10.2`) and Linux 6.18.68 (`gregkh/linux`, tag `v6.18.68`) with `gh api`; the configuration of the pinned kernel at `/nix/store/8dlbbl4mr8zfcwnshkq44zcq6jj2g8fz-linux-config-6.18.68`.

## The question

Find what is wrong. Each finding with evidence anyone can rerun. Does the design do what was asked, no less and no more? Does each goal have its measure, each choice its source, each test the lowest level that catches its failure, and would each test fail for the reason it names? Would the test in the virtual machine pass when the design is right, and fail when it is wrong? Does anything the design writes change what the screen shows? Then walk each section of your half of the checklist over what the design will write.

## Rules

No `WebFetch`. No long test: no `task test`, no `task bench`, no virtual machine, no build of a system. Nothing written in the working tree. Never raise your privileges.
```

### Reply A

```text
- Given: the design, ADRs 0013, 0014 and 0015, the uncommitted lines of `power.md`, the code of `modules/power/`, the author's scratch clone (copied to `/home/andreaaazo/.claude/jobs/856d26e7/tmp/critic-a/tlp-extremes`), and the bar. Not given: the wording of the questions put to the owner, a VM run, real hardware. The brief carried no verdict. I read the first 24 kB of `network.md` and `disks.md` together, so the end of `disks.md` was not read.
- Tools: Read, Bash, WebSearch, SubagentHandback.

No blocking finding. Six important, four minor.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **No test holds the values for Intel or the PCIe links.** G1 says "Met: the unit tests of the gate and of the partners", and ADR 0013 names the same tests as its confirmation. They check only that a partner key exists. With the Intel values set to 5 on mains and 100 on battery, the opposite of the decision, every test passes. They also pass with both `CPU_MIN_PERF` keys and both `PCIE_ASPM` keys deleted. So increment 4 ships with no test of its own, and the Intel half of increment 2 can be reverted with CI green. ADR 0014 admits this for ASPM; the design's Plan and ADR 0013 do not. The list test also omits `mei_me`: removing it passed. The design already makes an exception to `tests.md` for ABM and the driver list, "a decision of the owner that breaks in silence". That reason fits these keys equally. | important (principle 4; checklist "Which test fails when the change is reverted?") | In my copy, edit `modules/power/profiles.nix`, then run `nix-unit --flake "git+file://<copy>?dir=monados&shallow=1#lib.tests"`. Baseline: `101/101 successful`. Values inverted: `101/101 successful`. Four keys deleted: `101/101 successful`. | reproduced | a test that fails on either edit |
| 2 | **The `cppc` gate leaves out AMD processors that run the active driver, and the owner was not told.** `cppc` marks only the variant that uses registers. Without the flag, `amd-pstate` switches to shared memory and still registers in the default mode, 3 (active), where `powersave` follows the load. On those processors G1 is not met. ADR 0013 says only that they "keep the preference alone". Choice 5 rejects the vendor gate because "it would reach processors with a passive driver", without saying that the chosen gate also drops active ones. One option is missing from the comparison: a machine with no battery never leaves `performance` by itself, so the danger of `powersave` does not arise there. Gating on "no battery, or `cppc`" would hold every AMD desktop. Its cost is the way back after a manual `tlp power-saver`. | important | `drivers/cpufreq/amd-pstate.c:2152,2161-2170` at v6.18.68; `CONFIG_X86_AMD_PSTATE_DEFAULT_MODE=3` in the pinned kernel configuration; `TLP_AUTO_SWITCH = 0` without a battery. | verified for the driver; that Zen 2 and desktop Zen 3 are the affected chips is inferred from the model list at lines 2081-2099 | a source showing that every processor without the flag gets a passive driver |
| 3 | **The risk of an AMD notebook stuck at its lowest frequency is described too narrowly.** The design and ADR 0013 name one cause, a firmware with no `_CPC` table. The kernel has more: `amd-pstate` also refuses to load when the firmware's preferred power profile is unspecified or out of range, or is a server one before family 0x1A. A kernel booted with `amd_pstate=passive` or `disable` gives the same result. The owner plans a kernel per profile (ADR 0005), yet "Revisit when" of ADR 0013 does not name that plan. This is the silent failure for which the ADR rejected the governor everywhere. | important | `amd-pstate.c:1765-1783,2145-2157`; README "Profiles" (CachyOS kernels); ADR 0013, "Risks" and "Revisit when". | verified for the causes; how many notebooks have them is not known | ADR text that names these causes and the kernel plan |
| 4 | **"What other slices own" is untrue for USB, and `power-saver` stops short without the owner being asked.** The request was maximum saving, "riaprendo le scelte che li limitano". The design drops `USB_AUTOSUSPEND` as belonging to another slice, but no slice covers USB and nothing in `modules/`, `core/` or `roles/` sets autosuspend. `NMI_WATCHDOG` is dropped as "the kernel", though it is a TLP key whose stock value is 0, "saves power", and the pinned kernel builds the detector. `TLP_DISABLE_DEFAULTS` removes both, so on these two `power-saver` saves less than TLP as shipped. The recorded answers cover PCI, `powersupersave` and the Wi-Fi only, and the "Independent design" table says SATA was not asked either. The reason given for USB (one key for both profiles) is real, but it is a trade-off for the owner. | important (no less than asked) | `ls modules`: audio, bluetooth, boot, desktop, disks, firmware, graphics, home, keyboard, memory, network, nix, persistence, power, users. `defaults.conf` of TLP 1.10.2: `NMI_WATCHDOG=0`, `USB_AUTOSUSPEND=1`. `tlp.conf.in:239-243`. `CONFIG_HARDLOCKUP_DETECTOR_PERF=y`. Design, "Non-goals" and "Asked". | verified | the question to the owner, showing USB and the watchdog were offered and declined |
| 5 | **Plain `powersave` for the links is argued one way only, and is missing from ADR 0014.** The design says it "can save less" than `default`, because it leaves out the L1 substates. The opposite case is not stated: `default` returns whatever the firmware enabled, so where the firmware left ASPM off, `default` saves nothing while `powersave` asks for L0s, L1 and clock power management. ADR 0014 has no row for it in "Options" or "Rejected", and the owner's recorded answer excludes `powersupersave` only. For a request of maximum saving this is the real runner-up. | important (option missing) | `drivers/pci/pcie/aspm.c:291-322` at v6.18.68; ADR 0014, "Options" and "Rejected". | verified | an ADR row, or the owner's answer, on `powersave` |
| 6 | **Holding the processor at its maximum is not weighed against Dynamic Boost.** On a notebook with a recent NVIDIA card, `nvidia-powerd` shares one power limit between processor and card, and writes `scaling_max_freq`. The design rejects `high` for an AMD card because card and processor "share one power budget", but never applies that argument to its own choice 1 on these notebooks, where a raised floor may take power from the card in a game. It cites ADR 0006 only for the registers. The cap itself still wins over the floor, so nothing breaks; the cost is a possible loss on "performance al massimo su tutto". | important (a risk not named) | `grep -i "dynamic boost\|nvidia-powerd"` on the design and the three ADRs finds only Intel's dynamic boost. Chapter 22 of the 620.85.02 README: "shifting power between the GPU and the CPU", `scaling_max_freq`. `intel_pstate.c:2893-2900`, `amd-pstate.c:654`. | verified that it is missing and that the cap wins; the loss is inferred | a line in ADR 0013 weighing it, or a measure showing no loss |
| 7 | Increment 2 holds two steps that could ship apart: the Intel percentage, with no gate, and the AMD governor, with `report.nix`, its refusal and the VM report. They have different mechanisms, risks and rollback triggers. Choice 1 itself foresees removing one and keeping the other: "Then the Intel key goes, and the AMD one ... stays". The test of the partners also lives here, though it guards increments 3 and 4: reverting 2 removes their guard. It would fit in increment 1. | minor | Design, "Plan" and choice 1; checklist, "One change, one increment". | verified | a reason the two cannot ship apart |
| 8 | `sudo tlp balanced` by hand now leaves a mix. `CPU_MIN_PERF` has no `_ON_BAT` key and no fallback, so an Intel processor stays at 100% while PCI devices go to `auto`; the AMD governor stays `performance` too. `power.md` documents that `balanced` leaves the cards alone, and should say this as well. | minor | `func.d/10-tlp-func-cpu`, `set_intel_cpu_perf_pct` and `set_cpu_scaling_governor`; `func.d/05-tlp-func-pm`, `set_runtime_pm` (`PP_BAL` reads `_ON_BAT`). | verified | the line in the plan for `power.md` |
| 9 | Leaving `nvidia` alone on battery relies on something else setting `power/control` to `auto`. The PCI core starts every device at `on`. The only `pm_runtime_allow` I found in the two kernel files of the driver I searched is for Tegra, and nixpkgs writes `auto` only with `finegrained`. Chapter 21 says it is "enabled by default" for function 0 from Ampere on, so the sources do not agree. If the README is wrong, G3 fails on those notebooks and the list stops TLP from fixing it. The rollout should read `power/control` beside `runtime_status`, to tell this cause from an awake function. | minor | `drivers/pci/pci.c:3254`; `kernel-open/nvidia/nv.c:4947` and `nv-pci.c` at 620.85.02; `nvidia.nix:926-931`; chapter 21, "System Settings". | inferred | `power/control` reading `auto` on such a notebook, or the call in the driver |
| 10 | The later step to TLP 1.11 leaves out that `RUNTIME_PM_ON_SAV` now exists and `RUNTIME_PM_ON_BAT` becomes `_ON_BAL`. It keeps working, because `_SAV` falls back to `_BAL`, but the right key changes and the `_BAT` branch of the partner test loses its purpose. | minor | TLP 1.11.0: `func.d/05-tlp-func-pm`, `set_runtime_pm`; `rename.conf:70-71`; changelog, "RUNTIME_PM_ON_SAV added". | verified | the line added to the open points |

- Runner-up, processor: the governor on every processor with no battery, and with `cppc` on notebooks. It reaches the AMD desktops the chosen gate skips and uses a fact the slice already has. The danger that rejected "the governor everywhere" exists only where the profile changes by itself.
- Runner-up, links: `powersave` on battery. It is the only one of the two that saves where the firmware left ASPM off, without the substates `powersupersave` adds. It loses where the firmware already enabled those substates; nothing in the design says which case is more common.
- Runner-up, AMD card: `high` on mains. It is the literal reading of "performance al massimo su tutto", but the owner was asked and chose `auto`, so it stands.

The half of the checklist, section by section:

- Reversibility and blast radius: every door is two-way, as named. The leftover value until a reboot is stated and true (the `not_configured` branches). Finding 7 is on the cut.
- Configuration and composition: one writer of TLP. The NixOS module also defines the governor keys, but only with `mkDefault` and only when `cpuFreqGovernor` is set. No deprecated key at 1.10.2. Finding 2 is about a fact derived too narrowly.
- State and data: nothing kept, no identifier, no format. No finding.
- Start and storage: TLP starts with `multi-user.target`, and the root disk is not put to sleep. Findings 2 and 3 are on "must hold everywhere it may run".
- Deployment and update: `restartTriggers` on `tlp.conf` applies the change at the switch, and the previous version in GRUB is the way back. Finding 10 is on the next update.

Right as it is, each point tried and not broken:

- NVMe: its driver makes no runtime PM call, so `auto` does not put the disk to sleep.
- SATA, which the design does not discuss: `ahci` supports runtime PM, but libata forbids it on each port (`libata-transport.c:305`), so the controller should stay awake (inferred). One line in the doc would help.
- The links between the functions of a card, and the need for its sound, USB and USB-C drivers in the list, hold in `quirks.c`. `I2C_NVIDIA_GPU`, `I2C_DESIGNWARE_PCI` and `SND_HDA_INTEL` are all modules of the pinned kernel.
- `pcieport` left alone is right: the port driver allows sleep by itself where the bridge supports it (`portdrv.c:708-720`).
- The order of writes: governor, percentage, turbo, then EPP (`tlp.in:25-30`). The kernel refuses only an EPP above 0 under `performance`.
- 100 on Intel is a share of the highest turbo, and 0 is the clean way back.
- AMD stops at nominal: the source says so, and so does the design.
- `RUNTIME_PM_ON_BAT` is the right key at 1.10.2, and the Nix list reaches `tlp.conf` in quotes (evaluated for `vader`).
- `PCIE_ASPM_ON_SAV = "default"` must be written; without it nothing undoes `performance`.
- ABM: 0 means off, an unchanged value is not rewritten, and `amdgpu.abmlevel=0` would remove the file. The case for superseding ADR 0010 is sound.
- The sound card in the VM test does tell the list apart: the ICH6 entry has no runtime PM capability, so only TLP could write `auto`. The test was not run, as the design says.
- `origin/main` still pins nixpkgs `23bf3288`.
- The author's 101 unit tests pass in my copy.
```

### Reply B

```text
- Given: the design, ADRs 0013, 0014 and 0015, the uncommitted lines of `power.md`, the author's scratch clone, and the bar (all read whole, with ADRs 0004 to 0008 and 0010). Not given: the owner's answers in their own words, only the author's tables of them. The design states results of its own ("9 passed, six faults each failed"); I ignored them and ran my own.
- Tools: Read, Bash, WebSearch, SubagentHandback. WebSearch was not used. Pinned sources were read with `gh api` at their tags. No virtual machine, build of a system or long test was run. Everything I wrote is under `/home/andreaaazo/.claude/jobs/856d26e7/tmp/critic-b/`: sources, mutated copies `m-*`, logs `*.log`.

To rerun the mutations: `bash /home/andreaaazo/.claude/jobs/856d26e7/tmp/critic-b/bin/run.sh <critic-b> <nix-unit store path> <name>`. It runs `nix-unit` 2.35.1 on `lib.tests.power` of copy `m-<name>`. The unmutated copy (`base`) passes 9/9.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The Intel half of choice 1 and the whole of increment 4 have no test.** Delete both `CPU_MIN_PERF` keys, set the mains value to 0, delete both `PCIE_ASPM` keys, or write `powersave` on mains: all unit tests still pass. The VM test reads neither. The design says G1 is "Met: the unit tests of the gate and of the partners", which is false for Intel. G2 covers links that "save no power", but its measure only looks at devices. ADR 0014 admits "Nothing for ASPM"; G2 and the "Tests" table do not. The design already makes an exception to "no value word for word" for ABM and the driver list, so the same exception is available here. Principle 4; checklist "Tests", line 1. | important | Mutations `nointel`, `acmin0`, `noaspm`, `aspmswap`: each `9/9 successful`, exit 0. `vm-test/steps.py` of the clone reads only `power/control` and the profile | reproduced | A test that fails on any of the four mutations |
| 2 | **The partner test accepts a partner TLP never reads, which is the failure it exists to catch.** It passes when a key has `_ON_SAV` or `_ON_BAT`. For `CPU_MIN_PERF`, TLP reads `_ON_SAV` only, as the design itself says ("falls back to no other key"). With `CPU_MIN_PERF_ON_BAT` the test is green and an Intel notebook stays at 100% on battery. In reverse, `RUNTIME_PM_ON_SAV` passes, and TLP 1.10.2 has no such key. ADR 0013 gives this test as the proof for the risk "a value of the mains is left without its way back". The test also uses the default processor (`aes` only), so it never sees the governor keys. Fix: state the exact partner of each key, `_ON_SAV` for all but `RUNTIME_PM`. | important | Mutations `minbat` and `rpmsav`: `9/9 successful`. `set_intel_cpu_perf_pct` in `10-tlp-func-cpu` (`PP_SAV` has no fallback); `set_runtime_pm` in `05-tlp-func-pm` (only `_ON_AC` and `_ON_BAT`). The VM test would catch `rpmsav`, after the merge; nothing catches `minbat` | reproduced | The test failing on `minbat` |
| 3 | **G4 promises more than the chosen option gives.** G4 says the colours are the same "even after another program turns ABM on". TLP writes 0 only when it runs: boot, a profile change, resume. On a notebook left on one power source, wrong colours last until then. ADR 0015 admits it ("none until the next run ... a hope"); the goal and its measure do not, and the unit test only checks that two keys exist. The owner asked for "sempre massima affidabilita". The option with no window, `amdgpu.abmlevel=0`, was set aside for scope ("the kernel is planned later"), not on a driver, and the "To decide" row offers only TLP's 0 in place of ADR 0010. | important | `tlp.in`, `auto` applies only if `has_power_profile_changed`; `amdgpu_dm.c:7592-7593`: with the parameter at 0 or more the sysfs file is not created; `:7687-7688`: 0 gives `ABM_LEVEL_IMMEDIATE_DISABLE` | verified | A record that the owner was shown the window and the kernel parameter and chose TLP, plus G4 reworded |
| 4 | **The list leaves out the sound controllers of many recent notebooks, so the profile overrides the audio slice there.** ADR 0014 says "The sound controller ... keep[s] the default of [its] driver in both profiles". That holds only for `snd_hda_intel`. Intel machines with a sound DSP and digital microphones or SoundWire bind `sof-audio-pci-intel-*`, and recent AMD ones can bind the `pci-ps` driver. Both allow runtime sleep themselves. TLP would write `on` to them on mains, so `audio = "saving"`, the person's choice, no longer lets that controller sleep. The design calls sound a non-goal owned by another slice. Either list these drivers, or correct the ADR and tell the owner. | important | `sound/soc/sof/intel/pci-tgl.c:308`, `pci-mtl.c:132` (names); `sof-pci-dev.c:174-187` and `sound/soc/amd/ps/pci-ps.c:668-671` (`pm_runtime_allow`); `snd_intel_dsp_driver_probe` in `intel-dsp-config.c` (selects SOF); pinned kernel configuration lines 8336, 8601, 8605 (`=m`). `grep "sof-"` in the design and ADRs: no match | verified for the drivers and the write; inferred for which notebooks | These devices reading their driver default under `performance` |
| 5 | **ASPM off and devices awake on mains have no source for any gain, and TLP's contrary advice is not reported for mains.** Principle 18: a setting with neither a measure nor a source "is not added". ADR 0007 dropped two README settings for that reason. ADR 0014 cites none for speed. TLP 1.10.2 marks `default` "recommended" and uses it on mains too; the ADR quotes that advice only to reject `powersupersave` on battery. Yet the design uses "TLP recommends it" as a reason for `auto` on the AMD card. `RUNTIME_PM_ON_AC=on` at least matches TLP's default. The owner's choice stands (principle 14), but the departure must be named to the owner, and the expected effect sourced or marked as having no source. | important | `tlp.conf.in`, "PCIe Active State Power Management": `(*) keeps BIOS ASPM defaults (recommended)`; `defaults.conf`: `PCIE_ASPM_ON_AC=default`, `RUNTIME_PM_ON_AC=on`; ADR 0007, "Why it wins" | verified | A source for the latency or speed gained, or a record that the owner saw TLP's advice for mains |
| 6 | **The design never weighs the held processor against NVIDIA Dynamic Boost.** On a notebook with a battery and a recent NVIDIA card, `nvidia-powerd` moves one shared power limit between processor and card, and writes `scaling_max_freq` on mains too (ADR 0006). Holding the processor at 100% may take power from the card in games, the opposite of "performance al massimo su tutto". The design uses this very argument for an AMD APU in choice 4, and cites ADR 0006 only for the registers. ADR 0013 should carry the risk, and "Rollout" a check. | important | `modules/graphics/nvidia.nix:14`; `claude_docs/code/modules/graphics.md`, "How it works" and "Open points". `grep -iE "powerd\|dynamic boost"` in the design and the three ADRs finds only Intel's dynamic boost. `intel_pstate_update_perf_limits`: the policy maximum still caps the floor, so the two do interact | omission verified; loss of speed inferred | A measure on such a notebook, or a source showing the floor leaves the card's share intact |
| 7 | **"Performance al massimo su tutto" is narrowed beyond the three exclusions the owner is recorded as answering.** SATA links, USB autosuspend and sound are cut as "what other slices own", but no slice sets SATA links or USB, and only the power slice writes TLP. The kernel default keeps SATA links saving power on mains. The "Independent design" table admits the SATA links "are not asked". `xhci_hcd` in the list also leaves the machine's own USB controllers able to sleep on mains, which G2's "PCI devices stay awake" does not say. Put these in "To decide". | important | Design, "Non-goals", the table of questions, and the last row of "Independent design"; pinned kernel configuration line 3139, `CONFIG_SATA_MOBILE_LPM_POLICY=3`; `xhci-pci.c:955` | verified for the text and defaults; inferred that the owner was not told | The owner's answer covering them |
| 8 | **"From nominal up (verified)" for AMD is incomplete.** The floor is `bios_min_perf ?: nominal_perf`: a value set in the BIOS replaces nominal and may be lower. The design and ADR 0013 cite these very lines and drop the condition. | minor | `amd-pstate.c`, `amd_pstate_update_min_max_limit`, 6.18.68 | verified | None: the line is explicit |
| 9 | **SATA controllers are not discussed, though runtime PM reaches them.** The design argues the disk is safe for NVMe only and lists `AHCI_RUNTIME_PM` as untouched. TLP says SATA controllers are handled by `RUNTIME_PM`, and `ahci` does support sleep. I think it is safe, since each port is kept awake by default and holds its controller, but the design should say so for a part that carries data. | minor | `tlp.conf.in:345-346`; `ahci.c:2206`; `libata-transport.c:303-305` | omission verified; safety inferred | An idle AHCI controller with a disk seen `suspended` |
| 10 | **"Every processor lists `cppc`" is not tested as "every".** Changing `lib.all` to `lib.any` passes. One mixed report would hold it. | minor | Mutation `anycpu`: `9/9 successful` | reproduced | A test that fails on it |
| 11 | **With two built-in AMD panels, ABM is corrected only up to the first one already at 0.** `set_abm_level` returns at the first panel whose level does not change, so a second one keeps its level. Rare, but it limits "the colours come back". | minor | `45-tlp-func-gpu`, `set_abm_level`, `return 0` under "level does not change" | verified | None for 1.10.2 |
| 12 | **The design changes a rule of `tests.md` without asking.** Increment 1 writes an exception to "never a setting repeated word for word". It is sensible, and finding 1 needs it too, but it belongs in "To decide" with a criterion, or each later change will claim it. | minor | Design, "Tests"; `claude_docs/code/tests.md`, "Unit tests" | verified | The owner's yes |

- Runner-up, colours: `amdgpu.abmlevel=0` as a kernel parameter. It is one line, leaves no window, removes the control file so no program can turn ABM on, and a unit test on the kernel parameters can hold it. It serves "sempre massima affidabilita" better than the chosen option and loses only because the kernel is planned for later. Both could ship.
- Runner-up, PCI: runtime PM as designed, but ASPM left at `default` in both profiles. It is what TLP recommends, needs no untested increment, and gives up only a gain nobody has sourced. It loses on the owner's answer "ASPM off".
- Runner-up, processor: Intel by percentage alone. No report to read and no risk of an AMD notebook stuck at its lowest frequency. It loses on the owner's answer for AMD.

Right as it is:
- The order of TLP's writes: governor, then percentage, then turbo, then EPP (`apply_common_settings` in `tlp.in`). The kernel refuses a non-zero EPP under `performance`, and TLP sets the governor first in both directions.
- `CPU_MIN_PERF_ON_SAV = 0` is a real way back, and turning the turbo off also lowers the floor (`intel_pstate.c`, `store_no_turbo`).
- ASPM off does not last into suspension: TLP writes `default` before sleep once any ASPM key is set (`set_pcie_aspm`, `PP_SUS`).
- `PCIE_ASPM_ON_SAV = "default"` must be written, and restores the firmware state (`aspm.c`, `policy_to_aspm_state`).
- NVMe does not sleep under `auto`: `nvme/host/pci.c` has no `pm_runtime` call. For the Wi-Fi I checked only `iwlwifi/pcie/drv.c` and `mt7921/pci.c`, with the same result.
- The card, sound, USB and USB-C links are real (`quirks.c`, `pci_create_device_link`), and TLP's own list lacks `snd_hda_intel`.
- The VM test's logic holds on reading. The emulated ICH6 sound card lacks the runtime PM flag, so it stays `on` unless TLP writes it. `tlp start` waits for the lock and applies before returning, so the negative check is not early. QEMU 11.1.2 ends its default audio list with `none`, and `core/vm.nix` already uses the same two devices. It should pass when right, and fail without the list or with `_ON_SAV` for runtime PM. Not run.
- Nothing else the design writes was found to change the picture. ABM 0 is skipped when already 0, so it causes no flicker. I did not read the Intel display driver, so that side stays partial, as the design says.
- `cppc` is the flag's name in the pinned kernel (`cpufeatures.h:345`), and the active mode is the pinned default (`CONFIG_X86_AMD_PSTATE_DEFAULT_MODE=3`).
- TLP 1.11: the renames and the loop with no `break` are as the design describes.
- Services, security, dependencies: no new service, port, privilege, secret, source of code or package. `tlp.service` is unchanged.
```

### Verdicts

Each "To decide" was answered by the owner on 2026-12-19, beside its finding.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1, B1 | Accepted, finding 1 | rerun in the scratch clone: values inverted, 9/9; four keys deleted, 9/9 | bar: the line of `/progetta` on the test of each value, written on the yes of the user |
| A2 | To decide, finding 5: answered | `amd-pstate.c:2160-2170`; `CONFIG_X86_AMD_PSTATE_DEFAULT_MODE=3` | work: `cppc` was read as the mark of the active mode, and marks only the use of a register |
| A3 | Accepted, finding 6 | `amd-pstate.c:1765-1783,2120-2156` | work: the ways `amd-pstate` stays out were read for `_CPC` alone |
| A4 | To decide, finding 4: answered | no match for USB autosuspend or the watchdog in `modules/`, `core/` and `roles/`; `defaults.conf:22,57` | bar: the line of `/progetta` on non-goals, written on the yes of the user |
| A5 | Accepted, finding 9 | `aspm.c:291-322` | held: `.claude/skills/progetta/SKILL.md`, "write the strongest case for the runner-up" |
| A6, B6 | Accepted, finding 7; kept as a risk, which a game with 100 and with 0 settles | ADR 0006; `graphics.md`, "Open points"; `intel_pstate.c:2880-2909` | bar: the line of `/progetta` on Risks, written on the yes of the user; the same class as A5 of `claude_docs/reports/plans/2026-12-18-power-management.md`, held there by `claude_docs/README.md` |
| A7 | Accepted, finding 11 | design, "Plan" and choice 1 | none: minor |
| A8 | Accepted, finding 12 | `05-tlp-func-pm:33`; `set_intel_cpu_perf_pct` | none: minor |
| A9 | Rejected | `dynamic-power.c:953-975`; `nv.c:6336-6355`; `control_show` in `drivers/base/power/sysfs.c` | none: minor |
| A10 | Accepted, finding 18 | `set_runtime_pm` and `rename.conf:46-71` at 1.11.0 | none: minor |
| B2 | Accepted, finding 2 | rerun in the scratch clone: `CPU_MIN_PERF_ON_BAT`, 9/9; `RUNTIME_PM_ON_SAV`, 9/9 | bar: the same line as A1 |
| B3 | To decide, finding 3: answered | `amdgpu_dm.c:7589-7593,7686-7691` | bar: the same line as A4: the parameter was a non-goal that gave less than asked |
| B4 | Accepted, finding 10 | `sof-pci-dev.c:181`; `pci-ps.c:671`; `pci-tgl.c:308` | work: the sound controller was read as `snd_hda_intel` alone |
| B5 | To decide, finding 8: answered | `tlp.conf.in:447`; `defaults.conf:33` | held: `claude_docs/principles.md`, principle 18; its earlier `held:` in the same plan, row 5, is another class, a value valid only in the range of each card |
| B7 | To decide, finding 4: answered | `CONFIG_SATA_MOBILE_LPM_POLICY=3`; `set_sata_link_power` | bar: the same line as A4 |
| B8 | Accepted, finding 13 | `amd-pstate.c:633` | none: minor |
| B9 | Accepted, finding 14 | `libata-transport.c:303-305` | none: minor |
| B10 | Accepted, finding 15 | rerun in the scratch clone: `lib.any`, 9/9 | none: minor |
| B11 | Accepted, finding 17 | `set_abm_level`, `45-tlp-func-gpu` | none: minor |
| B12 | To decide, finding 16: answered | `claude_docs/code/tests.md`, "Unit tests" | none: minor |

The runners-up of the critics: the governor on every machine with no battery (A) and
`amdgpu.abmlevel=0` (B) were chosen by the owner. `powersave` for the links (A) and ASPM
left alone (B) are in "Rejected" of ADR 0014. `high` for the AMD card (A) was already
declined, and Intel by percentage alone (B) is in "Rejected" of ADR 0013.

### Rebuttal

None: the only finding rejected is minor.

### To decide

The questions on the work are beside their findings. The proposals, each for
`.claude/skills/progetta/SKILL.md`, "Phase 4: decide"; no case of `claude_docs/evals/` goes
with them, since it measures `/revisiona` only:

- "A non-goal that gives less than the request asked is a question to the user, never only
  a line of the report." (findings 3 and 4). Answer: "Esclusioni da chiedere
  (Consigliata)". Written.
- "For each value the design writes, name the test that fails when it is changed or
  deleted, and try it in a scratch copy; a value that no test holds is said in the Goals."
  (findings 1 and 2). Answer: "Un test per ogni valore (Consigliata)". Written.
- "Before the Risks of a choice, search the docs and the ADRs of the area for each file and
  each limit it writes: each other writer, and each part that shares that limit, is a row
  of its Risks." (finding 7, the second of its class). Answer: "Aggiungila (Consigliata)".
  Written.

## Sources

Read on 2026-12-18 and 2026-12-19.

- Linux 6.18.68 (`gregkh/linux`, tag `v6.18.68`, by `gh api`, saved to files):
  `intel_pstate.c` and `.rst`, `amd-pstate.c`, `cpufreq_powersave.c`, `cpufeatures.h`,
  `quirks.c`, `pci-driver.c`, `aspm.c`, `pci_root.c`, `ahci.c`, `libata-transport.c`,
  `libata-sata.c`, `amdgpu_drv.c`, `amdgpu_dm.c`, `amdgpu_pm.c`,
  `drivers/base/power/sysfs.c`, `sof-pci-dev.c`, `pci-tgl.c`, `sound/soc/amd/ps/pci-ps.c`,
  `sound/hda/controllers/intel.c`, `nvme/host/pci.c`; the configuration of the pinned
  kernel.
- TLP 1.10.2 (`linrunner/TLP`, tag `1.10.2`): `tlp.in`, `tlp.conf.in`, `defaults.conf`,
  `05-tlp-func-pm`, `10-tlp-func-cpu`, `15-tlp-func-disk`, `20-tlp-func-usb`,
  `45-tlp-func-gpu`; at `1.11.0`: `05-tlp-func-pm`, `rename.conf`.
- The open modules of NVIDIA 620.85.02: `nv.c`, `nv-pci.c`, `dynamic-power.c`.
- nixpkgs `23bf3288`: `tlp.nix`, `boot/systemd/initrd.nix`, `boot/modprobe.nix`.
- Tools: `gh`, `nix-unit` 2.35.1, Task.

Not verified:

- Any effect on speed, heat or battery, and any value on real hardware (ADR 0008).
- The test in the virtual machine: read, never run.
- Which AMD processors lack `cppc`, and which notebooks use the SOF or `pci-ps` drivers.
- What `min_power_with_partial` costs or risks on a real SATA disk.
- That `abmlevel=0` reaches `amdgpu` when it loads in the initrd: left to the design.
