<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of design-the-two-tlp-profiles-at-their-extremes, 2026-12-19

- Skill: /revisiona
- Commit: `d3c1e81`, with the changes not yet committed; `672ad23` by the end, whose two
  commits touch neither slice nor their tests. The work is
  `claude_docs/reports/designs/2026-12-19-the-two-tlp-profiles-at-their-extremes.md`, ADRs
  0013, 0014 and 0016, and their lines in `claude_docs/code/modules/power.md`. The other
  changes in the tree belong to other sessions. It is the second review of the subject today.
- The reviewer wrote the design, in the same session: the two critics are its only
  independent readers.

## Verdict

Not ready. Nothing is blocking and the colours hold, but six findings are important, and
they change two choices, the tests and the plan. A new design answers them.
Level: full, because the change reaches the bus of the disk and of the network, which can
stop a deployment, and because the design it reviews ran at that level.

## Findings

Each fix is for the new design, unless it says "done". Paths start from `monados/`; the
sources are Linux 6.18.68 and TLP 1.10.2. "Tried" means in a scratch clone.

1. **A value can vanish from every desktop with every test green.** Design, G5 and "Tests".
   The table of values, the `TLP_*` keys and the list of drivers are read only on a laptop.
   The gate of the governor sits in the same set of keys, so a key under the wrong condition
   is a likely mistake, and `vader`, the only host, is a desktop. Important; reproduced: six
   keys moved under `cfg.battery` leave 104 tests of 104 green, and `vader` without them.
   Found by A1 and B2.
   - Fix, tried: one literal with the whole of the settings, compared on a desktop and on
     each kind of laptop. It is shorter, 8 tests in place of 11, and it also sees a key that
     is added: `USB_AUTOSUSPEND` or `NMI_WATCHDOG`, which the owner refused, pass today
     (found by the author, A5 and B4). Each of those faults then turns a test red.
   - Done: the line of `/progetta` on the test of each value names this fault (the user
     decided).
2. **On an AMD laptop the gate reads a stand-in, while the fact is in the configuration.**
   Design, choice 1; ADR 0013. `powersave` is safe only when the driver is active, and
   `cppc` does not say so: the mode is in `amd_pstate=` of `boot.kernelParams`, which the
   design itself found. If the plan of the kernel chooses `passive`, a laptop with `cppc`
   stays at its lowest frequency on battery. Important; reproduced for the settings, the
   slow laptop inferred. Found by B1.
   - To decide, asked: `cppc` and the active mode, the mode alone, or `cppc` alone? Answer:
     "Flag e modalità (Consigliata)". Done: ADR 0013.
   - B1 proposed the mode alone, to reach laptops without `cppc`. It loses: nixpkgs gives
     the parameter to every AMD processor, and the driver refuses Zen and Zen+
     (`amd-pstate.c:2063-2066`), which `powersave` would then pin. Verified.
   - Fix, tried: both facts in `report.nix`, with a test of a laptop started `passive`.
3. **On a laptop, SATA links at full power on the charger can spoil its sleep.** Design,
   choice 4; ADR 0014. `max_performance` turns DevSleep off (`libahci.c:873-882`), and some
   recent machines suspended to idle reach their lowest power only with the disk in DevSleep
   (commit `b1a9585cc396`). TLP gives ASPM back to the firmware before a suspension, not the
   SATA links (`tlp.in:52-57`). A laptop suspended on the charger, then unplugged, may drain
   its battery; today the kernel avoids it by itself. Important; the mechanism is verified,
   the machine inferred. Found by the author.
   - To decide, asked, since the owner had chosen without this fact. Answer: "Massimo solo
     senza batteria (Consigliata)". Done: ADR 0014.
   - Fix: the two keys only on a machine with no battery, with a test on each side. A hook
     at the suspension loses: it would be a second writer of the same file (principle 8).
4. **A missing SATA port keeps TLP from every disk after it.** Design, choice 4; ADR 0014
   named only an external port. Linux lists also the ports a board does not have
   (`ahci.c:2174-2175`), and they refuse every value; TLP 1.10.2 then drops the value for
   the ports after them (`15-tlp-func-disk:479-491`). The links are not at full power, and
   nothing says so. Important; reproduced with TLP's own function on two made-up ports,
   inferred for how many boards. Found by the author; B1's "right as it is" and A's see only
   that no port stays at full power on battery.
   - Fix: keep the keys, say it in choice 4, and read each port after the release. TLP
     1.11.0 skips the missing ports (`15-tlp-func-disk:490`). Not the value written twice,
     a workaround, nor a list of ports in `host.nix`, data for a machine that does not exist
     yet (principle 10). Done: the risk in ADR 0014.
5. **Four increments of seven do not go back alone, and a risk counts on it.** Design,
   "Plan"; ADR 0014, first risk. `git revert` of 2, 4, 5 and 6 stops on a conflict. The
   design says so, but the mitigation of a device that sleeps badly was "the increment is
   reverted alone", and the previous version of the system is a way back only until the next
   update. Important; reproduced. Found by A2.
   - Fix: lay out the keys, the literal and the steps so that two increments never touch
     neighbouring lines, try every revert again, and give "Rollout" the order for what still
     conflicts. Done: the risk of ADR 0014 says what is true.
6. **Savings left out without a question.** Design, "Non-goals", whose first line says they
   were asked. `MAX_LOST_WORK_SECS` and `AHCI_RUNTIME_PM` were not, `DISK_IDLE_SECS` is not
   even named, and `min_power`, the deepest SATA state, was left out of the question on it.
   Important; verified (`defaults.conf:12-15,30-32`). Found by A3, and by the author for
   `min_power`.
   - To decide, asked, all four. Answer: "Nessuno (Consigliata)". Done: `power.md`,
     "Rejected", and ADR 0014. The sound that always stays awake on mains was not asked
     again: the sound is a choice of each host (the user decided).
   - Fix: the new non-goals say it.
7. **The comparison of the SATA states is wrong in two places.** Design, choice 4. It gives
   DevSleep to `min_power` alone, but `min_power_with_partial` has it too (`ata-Kconfig`,
   values 4 and 5). It does not say that neither TLP nor nixpkgs lists
   `min_power_with_partial` (`tlp.conf.in:326`): it works because TLP writes the text as it
   is. Minor; verified. Found by the author and by A7. Done in ADR 0014 for the first.
8. **No test holds "with no condition on the card" for the colours.** Design, choice 3. The
   fixture has an AMD card, so the rejected option passes too: 104 of 104. Minor;
   reproduced. Found by the author and by B3.
   - Fix, tried: the same test on a report with an Intel card alone.
9. **The lookup of TLP's keys builds during the evaluation, and the design does not say
   it.** Design, choice 5. It is the first test that does, and `claude_docs/code/core.md`
   avoids it for `tzdata`. Without the source and without a network the test stops with an
   error. Minor; reproduced (`allow-import-from-derivation = false`: 103 of 104). Found by
   A4.
   - Fix: keep it and argue it, as a new pattern asks (principle 13). The other way, a step
     of the script of the unit tests, would leave the slice and the report of `nix-unit`;
     the rule of `core.md` is about a check that builds nothing, and the unit tests already
     build the installer.
10. **"One cause is left" is too strong.** Design, choice 1. The AMD driver also gives up
    when another one is registered first, or when it fails to register
    (`amd-pstate.c:2127,2173-2182`). Minor; verified. Found by A6. Done: ADR 0013.
11. **The PCIe links follow nobody where the firmware keeps ASPM.** Design, choice 2 and
    "Rollout". The kernel then refuses the write (`pci_root.c:601-618`), and the check shows
    `[default]` on mains, which reads as a fault. Minor; verified. Found by B5. Done: a risk
    of ADR 0014. Fix: a line under the table of "Rollout".
12. **The check of the AMD panel cannot tell success from a wrong path.** Design, "Rollout".
    At 0 the whole folder is missing, so `ls` fails in both cases (`amdgpu_dm.c:7579-7616`).
    Minor; verified. Found by B6. Fix: show the connector first, `ls -d
    /sys/class/drm/card*-eDP-*`, then `find` on it for `panel_power_savings`, which must
    print nothing; the first check is still the parameter, which must read 0.
13. **Increment 3 documents what 4 to 7 bring.** Design, "Plan": its line on `sudo tlp
    balanced` names the links, the devices and the governor, not yet there. Minor; verified.
    Found by the author. Fix: each increment adds its own part of that line.
14. **Increments 1 and 3 have no signal to roll back.** Design, "Rollout". Minor; verified.
    Found by the author. Fix: for 1, a screen that stays black at the start, or `abmlevel`
    not at 0; for 3, `min_perf_pct` still at 100 on battery.
15. **ADR 0013 described the test that the design rejects**, "every `_ON_AC` key must have
    its partner". Minor; verified. Found by A8 and B7. Done.
16. **A step of the virtual machine passes when one device of several matches.** `grep
    --quiet` on every `virtio-pci` device says yes at the first. Minor; verified. Found by
    the author. Fix: list the files that do not match, and ask for none.

Right as it is: the colours, where neither critic found another way in (the parameter is
read-only, and the state starts off); the order in which TLP writes; `_ON_BAT` and `_ON_SAV`
for each key; the drivers in the list; the NVMe disk left awake; the steps of both virtual
machines, read by B and not run; the exact options of the test machine, `q35` beside those
of nixpkgs, tried in QEMU in a few seconds; `l1_aspm` and the other commands of "Rollout".

## Doors

None is one-way. `abmlevel=0` applies from the next start, and so does its removal; the
values of TLP stay until a restart once their keys are gone, as the design says.

## Since the last review

`claude_docs/reports/reviews/2026-12-19-design-the-two-tlp-profiles-at-their-extremes.md`,
20 findings. Answered by what the design would write: 2, 3, 5 and 7 to 20. Answered in part:
1, with every value held on one kind of machine only (finding 1 here); 4, with the SATA links
but not every saving asked (finding 6 here); 6, with one cause too few (findings 2 and 10
here).

## Checks

Not applicable: no code changed. In the clone of the design 104 unit tests of 104 pass, and
they still pass on the faults of findings 1 and 8. The fast checks, `task --dir .. check`, on
the docs and the lines this review changed: exit 0,
"all checks passed!".

## Independent critique

- Level: full, because the change reaches the bus of the disk and of the network, which can
  stop a deployment.
- Critic: `.claude/agents/critic.md`, two, at medium effort as the user decided.
- Count A: 8 findings: 7 accepted, 0 rejected, 1 to decide; 0 withdrawn after the rebuttal. Cost: 190845 tokens, 6 minutes.
- Count B: 7 findings: 6 accepted, 0 rejected, 1 to decide; 0 withdrawn after the rebuttal. Cost: 205217 tokens, 6 minutes.
- The author's own findings were written down before any reply: 3, 4, 8, 13, 14, 16, the
  added keys of 1, `min_power` in 6 and 7.

### Brief

Brief A:

```text
Work in `/home/andreaaazo/Dev/monad/monados`; paths below start from there.

## The work

A design, not code yet: `claude_docs/reports/designs/2026-12-19-the-two-tlp-profiles-at-their-extremes.md`, read whole, with the three ADRs it rests on, `claude_docs/decisions/0013-the-processor-is-held-at-its-maximum-on-mains.md`, `claude_docs/decisions/0014-pci-devices-stay-awake-on-mains-and-sleep-on-battery.md` and `claude_docs/decisions/0016-the-driver-of-amd-cards-keeps-abm-off.md`, and its uncommitted lines in `claude_docs/code/modules/power.md`. It replaces a design found not ready by `claude_docs/reports/reviews/2026-12-19-design-the-two-tlp-profiles-at-their-extremes.md`, sections "Verdict" and "Findings": the new design must answer each of those findings. The code it would change: `modules/power/`, `modules/graphics/`, `core/vm-test/steps.py`, with `tests/`. The code its author tried, not part of the repo: the clone `/home/andreaaazo/.claude/jobs/856d26e7/tmp/steps`, branch `steps`, one commit for each of the seven increments on top of `e0fc8a1` (`git -C <clone> log --oneline e0fc8a1..steps`); read it, and copy the clone to a folder of your own under `/home/andreaaazo/.claude/jobs/856d26e7/tmp/critic2-a/` before you run or change anything.

The working tree holds changes of other sessions (the home, the host `vader`, the skills, the docs of CI, ADR 0012): they are not the work.

## The request, as the owner gave it

"i due profili di TLP agli estremi: performance al massimo su tutto, power-saver al massimo risparmio, riaprendo le scelte che li limitano" Pero sempre massima affidabilita ai colori fedeli.

## The bar, read each whole before you judge

`CLAUDE.md`; `claude_docs/principles.md`; `claude_docs/sources.md`; `claude_docs/overview.md`; of `.claude/skills/revisiona/checklist.md` the first half, as its table "The two halves" gives it: Reversibility and blast radius, Configuration and composition, State and data, Start and storage, Deployment and update; and its "Scale of gravity"; the docs `claude_docs/code/modules/power.md`, `claude_docs/code/modules/graphics.md`, `claude_docs/code/core.md` and `claude_docs/code/modules/disks.md`; the ADRs in force of the area, 0004 to 0008.

Pinned sources: nixpkgs at `/nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source`; the source of TLP 1.10.2 at `/nix/store/wr6k69qwblrk1d6a215sl2jxn5q3i3nc-source`; Linux 6.18.68 (`gregkh/linux`, tag `v6.18.68`) with `gh api`, saved to a file before you take a line number; the configuration of the pinned kernel at `/nix/store/8dlbbl4mr8zfcwnshkq44zcq6jj2g8fz-linux-config-6.18.68`.

## The question

Find what is wrong. Each finding with evidence anyone can rerun. Does the design do what was asked, no less and no more? Is every option verified on its source, each runner-up argued, each door named right, each non-goal sound, and the plan complete, cut into increments that ship apart, each green and reverted alone, in order for who implements it? Is each finding of the last review answered by what the design will write, not only named? Then walk each section of your half of the checklist over what the design will write.

## Rules

No `WebFetch`. No long test: no `task test`, no `task bench`, no virtual machine, no build of a system. Nothing written in the working tree. Never raise your privileges.
```

Brief B:

```text
Work in `/home/andreaaazo/Dev/monad/monados`; paths below start from there.

## The work

A design, not code yet: `claude_docs/reports/designs/2026-12-19-the-two-tlp-profiles-at-their-extremes.md`, read whole, with the three ADRs it rests on, `claude_docs/decisions/0013-the-processor-is-held-at-its-maximum-on-mains.md`, `claude_docs/decisions/0014-pci-devices-stay-awake-on-mains-and-sleep-on-battery.md` and `claude_docs/decisions/0016-the-driver-of-amd-cards-keeps-abm-off.md`, and its uncommitted lines in `claude_docs/code/modules/power.md`. It replaces a design found not ready by `claude_docs/reports/reviews/2026-12-19-design-the-two-tlp-profiles-at-their-extremes.md`, sections "Verdict" and "Findings": the new design must answer each of those findings. The code it would change: `modules/power/`, `modules/graphics/`, `core/vm-test/steps.py`, with `tests/`. The code its author tried, not part of the repo: the clone `/home/andreaaazo/.claude/jobs/856d26e7/tmp/steps`, branch `steps`, one commit for each of the seven increments on top of `e0fc8a1` (`git -C <clone> log --oneline e0fc8a1..steps`); read it, and copy the clone to a folder of your own under `/home/andreaaazo/.claude/jobs/856d26e7/tmp/critic2-b/` before you run or change anything.

The working tree holds changes of other sessions (the home, the host `vader`, the skills, the docs of CI, ADR 0012): they are not the work.

## The request, as the owner gave it

"i due profili di TLP agli estremi: performance al massimo su tutto, power-saver al massimo risparmio, riaprendo le scelte che li limitano" Pero sempre massima affidabilita ai colori fedeli.

## The bar, read each whole before you judge

`CLAUDE.md`; `claude_docs/principles.md`; `claude_docs/sources.md`; of `.claude/skills/revisiona/checklist.md` the second half, as its table "The two halves" gives it: Services, Security, Dependencies and cost, Tests; and its "Scale of gravity"; the docs `claude_docs/code/modules/power.md`, `claude_docs/code/modules/graphics.md`, `claude_docs/code/tests.md` and `claude_docs/code/modules/audio.md`; the ADRs in force of the area, 0004 to 0008.

Pinned sources: nixpkgs at `/nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source`; the source of TLP 1.10.2 at `/nix/store/wr6k69qwblrk1d6a215sl2jxn5q3i3nc-source`; Linux 6.18.68 (`gregkh/linux`, tag `v6.18.68`) with `gh api`, saved to a file before you take a line number; the configuration of the pinned kernel at `/nix/store/8dlbbl4mr8zfcwnshkq44zcq6jj2g8fz-linux-config-6.18.68`.

## The question

Find what is wrong. Each finding with evidence anyone can rerun. Does the design do what was asked, no less and no more? Does each goal have its measure, each choice its source, each test the lowest level that catches its failure, and would each test fail for the reason it names? Would the steps in the virtual machines, of `test:slice` and of `test:host`, pass when the design is right, and fail when it is wrong? Does anything the design writes change what the screen shows? Are the commands of "Rollout" right, and do they show what the table says? Is each finding of the last review answered by what the design will write, not only named? Then walk each section of your half of the checklist over what the design will write.

## Rules

No `WebFetch`. No long test: no `task test`, no `task bench`, no virtual machine, no build of a system. Nothing written in the working tree. Never raise your privileges.
```

### Reply A

```text
- Given: the design of 2026-12-19, ADRs 0013, 0014 and 0016 (0015 for its status only), the uncommitted lines of the docs, the last review, the author's clone (copied to `/home/andreaaazo/.claude/jobs/856d26e7/tmp/critic2-a/steps`), and the bar. Not given: the words of the questions put to the owner, any run of the virtual machines, real hardware. The brief carried no verdict. Not read whole: of ADRs 0004 to 0008 I read only "Decision", "Rejected" and the status; of the last review I read the verdict, findings 1 to 20 and the start of reply A. I ran no virtual machine and built no system. `git status` of the working tree shows the same 18 entries as before.
- Tools: Read, Bash, WebSearch, SubagentHandback. I used Bash only.

No blocking finding. Three important, five minor.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The table of values sees one machine only, a laptop without `cppc`, so a desktop can lose the maximum with every test green.** `testHoldsEachValueOfBothProfiles` evaluates `laptop [ withoutCppc ]` and nothing else. On a desktop the tests read only `TLP_AUTO_SWITCH` and the governor. On a laptop with `cppc` they read only the governor and whether TLP knows the key names. Increment 7 adds a gate in the same attribute set, so a key that lands inside the wrong `optionalAttrs` is a likely mistake. `vader`, the only host, is a desktop: in my trial it lost its Intel floor, ASPM off and PCI devices awake, and nothing failed. This contradicts G5 ("No value leaves its profile unseen", "81 such faults tried, none survived"). It leaves finding 1 of the last review answered for one fixture only. The checklist asks a test to run "on each value of the settings that gate what it checks". Fix: hold the same table on a desktop and on a laptop with `cppc`, plus the governor where it applies. | important | In a copy of branch `steps` I moved `CPU_MIN_PERF_*`, `PCIE_ASPM_*` and `RUNTIME_PM_ON_*` under `// lib.optionalAttrs cfg.battery { ... }` in `modules/power/profiles.nix`. `nix-unit --flake "git+file://<copy>?dir=monados&shallow=1#lib.tests"` gives `104/104 successful`. `nix eval` of `nixosConfigurations.vader.config.services.tlp.settings` shows the six keys gone. The same keys under `!cfg.battery \|\| !report.cppc`, so a `cppc` laptop loses them: `lib.tests.power` gives 11/11. The copies are `critic2-a/m-desktop-loses` and `critic2-a/m-cppc-loses`. | reproduced | a test of the branch that turns red on either edit |
| 2 | **Four of the seven increments cannot be reverted alone, and they include the two riskiest for devices.** The bar is one step per pull request, "each green and reverted alone". With all seven in place, `git revert` of 2, 4, 5 and 6 stops on conflicts. The design says so, but treats it as "a matter of text". Yet ADR 0014 gives "the increment is reverted alone" as the only mitigation for a device that sleeps badly on battery, which is increment 6, and that is not true as cut. The other way back, "the previous version in the boot menu, which needs no revert", is temporary: the menu keeps three versions (`claude_docs/overview.md`), it takes back everything else shipped with them, and the next update brings the fault back. Faults such as a card that never turns off are noticed late. The conflicts come from adjacent lines in one attribute set, one table and one step list. Fix: lay the lines out so that they do not touch (for example the buses in their own file, since `services.tlp.settings` merges across modules, and one table or test per topic), or correct ADR 0014 and write the order of reverts in "Rollout". | important | One fresh clone of the branch per commit, `git revert --no-edit <commit>`. 1, 3 and 7 are clean, and the tests of their slice then pass (10/10, 11/11, 6/6). 2 conflicts in `tests.nix`; 4 in `profiles.nix`, `vm-test/machines.nix` and `vm-test/steps.py`; 5 in `profiles.nix` and `tests.nix`; 6 in `tests.nix`. ADR 0014, "Risks", first row. | reproduced | a layout where each of the seven reverts without a conflict |
| 3 | **The non-goals say that what gives less than the request was asked, and that is not so for three savings TLP ships on battery by default.** "Non-goals" opens with "Those that give less than the request were asked". `MAX_LOST_WORK_SECS_ON_BAT` (60) and `AHCI_RUNTIME_PM_ON_BAT` (`auto`) are left out by the author's own reasoning and are not in the "asked" list. `DISK_IDLE_SECS_ON_BAT` (2) is not named in this design or in the ADRs at all, though the pinned kernel 6.18 still honours it: TLP ignores it only from 7.0. `TLP_DISABLE_DEFAULTS` drops all three, so on these keys `power-saver` saves less than stock TLP, without a word to the owner, who asked for "massimo risparmio". This is the class of finding 4 of the last review. The reasons may be good (unsaved work, hard disks), but the choice is the owner's. `SOUND_POWER_SAVE_ON_AC = 0` is the mirror case: the question covered only sound that sleeps on battery, while a host on `saving` still lets `snd_hda_intel` sleep on mains under "performance al massimo su tutto". Fix: one question with these keys, or correct the opening line, and name `DISK_IDLE_SECS`. | important | `defaults.conf` of TLP 1.10.2; `tlp.conf.in:125-137`; `set_laptopmode` and `set_dirty_parms` in `func.d/15-tlp-func-disk`. `grep -rn DISK_IDLE_SECS claude_docs`, leaving out the reviews, finds nothing. Design, "Non-goals" and "Asked in this run". | verified for the keys and the text; how much they save is not known | the question to the owner that names them |
| 4 | **The lookup of the keys builds during the evaluation, and the design does not weigh it.** `builtins.readFile "${package.src}/..."` is an import from derivation, the first in the unit tests. The design says "nix-unit fetches TLP's source, 1.6 MiB", but not that the evaluation now waits on a build. `claude_docs/code/core.md` avoids exactly this for `tzdata` ("reading them at evaluation would build during the evaluation"), and principle 13 makes a new pattern a decision with an ADR. In practice, on a store without that source and with no network, the unit test errors instead of judging. Fix: name it in choice 5 with the alternative (a check run by `scripts/test/unit`, as it already builds the installer), and put it in `tests.md`. | minor | `nix-unit --option allow-import-from-derivation false` on the branch: 103/104, and `power.testWritesOnlyTheKeysThatTlpReads` fails with "cannot build ... during evaluation because the option 'allow-import-from-derivation' is disabled". The other 103 pass, so no other test needs it. | reproduced | a line of the design or of `tests.md` that accepts it by name |
| 5 | **"Every key" in G5 and choice 5 leaves out a key that is added.** The table keeps only names with `_ON_`, so a key that serves both profiles is invisible. `USB_AUTOSUSPEND = 1` and `NMI_WATCHDOG = 0`, both refused by the owner, can be added with every test green. Comparing the whole attribute set would close this and finding 1 together. | minor | Both keys added to `profiles.nix`: `lib.tests.power` gives 11/11 (`critic2-a/m-extra-key`). | reproduced | a test that turns red |
| 6 | **"One cause is left" for an AMD notebook held at its lowest frequency is too strong.** Choice 1 says that with `amd_pstate=active` only a firmware with no `_CPC` table is left. `amd_pstate_init` also gives up when another driver is already registered, when `amd_detect_prefcore` fails, and when the registration fails. The gate and the check of `scaling_driver` still hold; only the sentence is wrong, and it is the argument that "narrows finding 6". | minor | `drivers/cpufreq/amd-pstate.c` at v6.18.68, `amd_pstate_init`: `return -EEXIST`, and the two `return ret` after `amd_detect_prefcore` and `amd_pstate_register_driver`. | verified for the paths; whether a real notebook takes one is not known | a source showing that those paths cannot be reached on such a machine |
| 7 | **The design does not say that `min_power_with_partial` is a value TLP does not document.** `tlp.conf.in` lists `min_power, med_power_with_dipm(*), medium_power, max_performance`, and the enum of nixpkgs lacks it too. It works, since TLP writes the text as it is and the kernel knows the name, but the owner should know the value rests on the kernel alone. Also, `med_power_with_dipm` is rejected as "less than the kernel by itself" on machines that suspend to idle. By that same measure the chosen value is less than the kernel where the controller has no partial state, since the kernel picks `min_power` there. The table states that fact without drawing the consequence. | minor | `tlp.conf.in:326`; `nixos/modules/tasks/scsi-link-power-management.nix`, `allowedValues`; `ahci.c`, `ahci_update_initial_lpm_policy`. | verified; that such controllers exist in the machines is inferred | a line in choice 4 or ADR 0014 |
| 8 | **ADR 0013 still describes the old design.** Its "Risks" answer a value without its way back with "every `_ON_AC` key must have its partner", and "Confirmation" repeats "the exact partner of each `_ON_AC` key". Choice 5 of the design rejects that test. Its "Rejected" also says `CPU_SCALING_MIN_FREQ` would win "never: a value for each processor", while the design admits the form with one value above any real frequency and rejects it for other reasons. | minor | ADR 0013, "Risks" last row, "Confirmation", and the `CPU_SCALING_MIN_FREQ` row of "Rejected"; design, choices 1 and 5. | verified | - |

The findings of the last review: 1 is answered only in part (finding 1 above), and so is 4 (finding 3 above). 6 is answered with an overclaim (finding 6 above). Of the others, 2, 3, 5, 7 to 12, 14 to 16, 18 and 19 are answered by what the design or its code writes; 13, 17 and 20 by the text or by dropping the ABM keys. I did not read every line reference again for 20.

- Runner-up, the processor: `CPU_SCALING_MIN_FREQ` with one value above any real frequency. It needs no gate, no `report.nix` and no flag of the report. It would also hold a notebook with a passive driver or an AMD processor without `cppc`, which the chosen design leaves on a preference, and its way back never pins the lowest frequency. It loses fairly: the kernel asks for a minimum not above the maximum, TLP advises against it with `intel_pstate`, and on AMD it asks for the floor the kernel avoids. ADR 0013 should argue that form, not only the one with a value per processor.
- Runner-up, the links on battery: ASPM `powersave`. It is the only choice that saves anything where the firmware left ASPM off, and the request was the maximum saving. `default` wins on Resilient, and "Rollout" shows which case a notebook is. The argument is sound.

Right as it is:

- The colours: at `abmlevel` 0 or more `amdgpu_dm_should_create_sysfs` returns false and the state starts at `ABM_LEVEL_IMMEDIATE_DISABLE`. In the two `amdgpu` files I read, `panel_power_savings` is the only way a program can set the level, and the parameter is read-only (0444).
- `boot.kernelParams` is where nixpkgs writes its own `amdgpu` options.
- The order of TLP's writes: floor before turbo, and governor before EPP, which the kernel refuses under `performance` unless it is 0. Turning the turbo off squashes the floor only after `power-saver` has lowered it, and the way back to mains sets 100 again.
- The kernel has a `dynamic_epp` switch that would refuse TLP's EPP; it is off in the pinned configuration.
- `_ON_BAT` is the right key for `RUNTIME_PM` and `SATA_LINKPWR` at 1.10.2, and `_ON_SAV` for the others.
- The names in the list that I checked are real names of PCI drivers at v6.18.68: `i2c-designware-pci`, `nvidia-gpu`, `pcieport`, `xhci_hcd`. The functions the kernel links to a card are its sound, USB and USB-C ones, as the design says.
- NVMe under `auto`: the PCI core holds a usage count unless the driver drops it. Each SATA port forbids its own sleep.
- A SATA port that refuses a value refuses every value alike, so none stays at full power on battery for that reason.
- The steps in the virtual machine, read and not run: PCI devices start at `on`, so `auto` and then `on` prove both writes. The sound card is checked after a synchronous `tlp start`, which avoids the race with the name of the profile.
- The check in `test:host`: `modprobe` writes to the console before the answer is printed, so it does not disturb what `read` matches.
- The whole branch: 104/104. The reverts of 1, 3 and 7 are clean, and the tests of their slice stay green.
- Doors: nothing is kept on disk and no door is one-way. That the last values stay until a restart once their keys are gone is right, and stated.
- State and data, start and storage: no kept data, identifier, format or initrd is touched. The disk changes only the power state of its link, with the pause of the error handler named and marked not measured.
- Deployment: TLP restarts when its file changes (`restartTriggers` in `tlp.nix`), and the parameter waits for the next start, as "Rollout" says.
```

### Reply B

```text
- Given: the design of 2026-12-19, ADRs 0013, 0014 and 0016, the uncommitted lines of `power.md`, the last review, the clone `steps`, and the pinned sources. Not given: any run of the virtual-machine steps, and any real hardware. The brief stated no verdict. I read the author's `mutate.py` and the end of its log to see what the "81 faults" cover. I did not open the author's notes or the other critics' folders.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.

My trials are in `/home/andreaaazo/.claude/jobs/856d26e7/tmp/critic2-b/` (`repo` is the clean clone at `cce354d`, `mut/<name>` holds the mutants). The clean clone passes 104/104. To rerun one: `$(cat critic2-b/nu)/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake "git+file://<folder>?dir=monados#lib.tests"`.

No finding is blocking. Findings 1 and 2 are important.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The battery gate reads a proxy (`cppc`), while the fact it needs is already in the configuration. That option is missing from the design and from ADR 0013.** The gate must keep `powersave` away from a passive driver. `cppc` only says whether the processor uses a register or shared memory. The mode comes from `amd_pstate=` in `boot.kernelParams`, which this design itself discovered. Two failures follow. (a) When the kernel plan sets `amd_pstate=passive`, an AMD notebook with `cppc` still gets `powersave` and sits at its lowest frequency on battery, with every test green. ADR 0013 lists this only as "a hope" and under "Revisit when". (b) An AMD notebook without `cppc` gets no governor, though nixpkgs starts it active too, so mains stays below the maximum asked for. The owner's answer on notebooks without `cppc` came before `amd_pstate=active` was found, so the owner never saw this option. Fix: weigh a gate on the effective (last) `amd_pstate=` value, with a test for `passive`, and put it to the owner. At the least, add a test that fails when `cppc` and a non-active mode meet. | important | `amd-pstate.c:2023-2037`: the passive driver has `.target`, so `cpufreq_powersave.c:17` pins it to `policy->min`. `2039-2051`: only the EPP driver has `.setpolicy`. `2160-2170`: `cppc` selects register or shared memory, not the mode. `mut/passive`, bare-metal AMD notebook: with `cppc` and `amd_pstate=passive` added last, the governor is still `performance`/`powersave`; without `cppc`, the parameters hold `amd_pstate=active` and the governor is `null`. `mut/gate`, the gate on the last `amd_pstate=` value: `null` for passive, `performance`/`powersave` for both active cases. | evaluations reproduced; kernel behaviour verified on source; the slow notebook inferred | a source showing `cppc` implies the active mode, or that `powersave` on `amd_pstate_driver` follows the load. Limit: neither gate sees a firmware with no `_CPC` table, so `scaling_driver` stays the first check |
| 2 | **Every new value except the governor can vanish from every desktop with all tests green, so G5 and "81 faults, none survived" are too strong.** The table of values, the `TLP_*` test and the list of drivers are evaluated only with `battery = true`. `profiles.nix` already has a `battery` condition beside these keys, so widening it by mistake is a likely edit. A desktop would lose the Intel floor, ASPM off, devices awake and SATA at full power. The one real host, `vader`, has `battery = false`. The VM test has a battery, and `test:host` reads no TLP value. It also breaks the bar: a test "runs on each value of the settings that gate what it checks, or names the ones it does not see". Fix: evaluate the same table for `desktop` too, with the governor added. | important | `mut/desk`: `CPU_MIN_PERF`, `PCIE_ASPM`, `RUNTIME_PM`, the driver list and `SATA_LINKPWR` moved under `lib.optionalAttrs cfg.battery`: **104/104 successful**. `modules/power/tests.nix` of the clone: `testHoldsEachValueOfBothProfiles` and `testLetsEveryGraphicsCardTurnOff` use `laptop` only. The author's `mutate.py` deletes, changes or renames keys and alters the gate, but never moves a key under a condition. | reproduced | a test in the clone that fails on `mut/desk` |
| 3 | **The unit test of the colours does not hold the decision "with no condition on the card".** Choice 3 and ADR 0016 reject "only when the report lists an AMD card", because an outdated report would lose the colours silently. The test's fixture has an AMD card, so the rejected version passes. `test:host` would catch it on `vader`, which has no AMD card, but only after the merge and only while such a host exists. Fix: the same assertion on a report with an Intel card alone. | minor | `mut/amdonly`: the parameter made conditional on vendor `1002`: **104/104 successful**. `modules/graphics/tests.nix` of the clone calls `system [ amd ]`. `hosts/vader/facter.json` lists only card `1234:1111`. | reproduced; the catch by `test:host` inferred | a unit test that fails on `mut/amdonly` |
| 4 | **A key without `_ON_` enters both profiles unseen.** The table keeps only names that split on `_ON_`, and the other test keeps only `TLP_*`. `USB_AUTOSUSPEND` and `NMI_WATCHDOG` are two refusals of the owner with exactly that shape. Adding a key is not the fault G5 lists, so this is a gap in scope. Fix: compare the whole set of settings, or state the limit next to the one on comments. | minor | `mut/nokey`: `USB_AUTOSUSPEND = 1` and `NMI_WATCHDOG = 0` added: **104/104 successful**. | reproduced | a test that fails on `mut/nokey` |
| 5 | **"The links save no power on mains" does not hold where the firmware keeps control of ASPM, and neither the design nor ADR 0014 says so.** When the firmware denies control, or its FADT table says ASPM is unsupported, Linux leaves the firmware's state in place and refuses the write. TLP notes it only in its debug log. "Rollout" would show `[default]` on mains, with no line saying what that means, so the owner may read it as a fault of increment 4. The design knows the refusal only as a trait of the QEMU machine `pc`. Fix: one line in choice 2, and one under the "Rollout" table. | minor | `pci_root.c:601-618,737-738`; `aspm.c`, `pcie_no_aspm` (comment: "prevent the kernel from modifying existing hardware state, not to clear existing state") and `1562-1563` (`-EPERM`); `05-tlp-func-pm`, `disabled_by_kernel`. `grep -n ASPM` on the design finds no such limit. | verified; how many machines is unknown | a line in the design or the ADR that says it |
| 6 | **The "AMD panel" check of "Rollout" cannot tell success from a check that never applied.** `panel_power_savings` is the only attribute of the group `amdgpu`, so on success the whole folder is missing and `ls /sys/class/drm/card*-eDP-*/amdgpu/` ends in an error ("no matches found" in zsh), not in an empty list. An OLED panel, a machine with no AMD panel and a mistyped path give the same error. Fix: first show that the connector exists and that `amdgpu` drives it, then `find /sys/class/drm/card*-eDP-*/ -maxdepth 2 -name panel_power_savings`, expected empty. | minor | `amdgpu_dm.c:7579-7616`: one entry in `amdgpu_attrs`, and the group is created only when `amdgpu_dm_should_create_sysfs` is true, which is false at `abmlevel >= 0` and for OLED panels. | verified on source; shell output inferred | another attribute in that group at 6.18.68 |
| 7 | **ADR 0013 describes a test that the design rejected.** Its "Risks" say "every `_ON_AC` key must have its partner", proved by a unit test, and its "Confirmation" names "the exact partner of each `_ON_AC` key". Choice 5 discards that test because it misses findings 1 and 2 of the last review, and the clone has none. The table does the job for the keys it lists. Fix: the ADR names the table and the lookup. | minor | ADR 0013, last row of "Risks" and "Confirmation"; design, choice 5, first row; `modules/power/tests.nix` of the clone. | verified | a partner test in the clone |

- Runner-up: for the gate, the mode of the driver (finding 1). It reads the cause instead of a proxy, covers shared-memory notebooks that nixpkgs starts active, turns itself off if the kernel plan picks another mode, and needs neither `report.nix` nor a refusal for a missing processor. Against it: it leans on a parameter that nixpkgs writes, so if nixpkgs dropped it the governor would disappear on battery machines. That failure is safe, and a unit test on a bare-metal AMD report would show it. For the links on battery, `powersave` has the better case only where the firmware left ASPM off; the design says so and checks it.

**Findings of the last review**
- Answered by what will be written: 1, 2 (for a machine with a battery; finding 2 above is what is left), 3, 4, 5, 7 to 12, and 14 to 20.
- 6 and 13: named correctly, but the passive-driver cause of 6 still has no test (finding 1 above).

**Right as it is**
- Screen: at `abmlevel=0` the driver starts at `ABM_LEVEL_IMMEDIATE_DISABLE` and creates no file (`amdgpu_dm.c:7589-7593,7687-7688`). In that file the sysfs attribute is the only way for a program to set the level, and the parameter is read-only (`0444`). I found no other key of the design that touches the picture.
- Colours in `test:host`: `modprobe`, then `cat`, gives nothing if the parameter is renamed and -1 if it is missing, so the step fails for the reason it names. No blacklist or module lock in the repo stops the load.
- Sound card in the VM: for a chip without runtime PM the driver never calls `pm_runtime_allow` (`intel.c:2381-2385`), so it stays `on` with the list, and TLP would write `auto` without it. `tlp start` waits for the lock and applies before it returns, so the check does not race.
- `virtio-pci` and the PCIe policy: the kernel forbids sleep by default (`pci.c:3254`) and the default policy is `default`, so both values must really be written to be seen. Read, not run.
- QEMU without `-audiodev` falls back to the `none` backend (`audio.c`, `audio_prio_list`, 11.1.2), and `core/vm.nix` already uses q35 with the same card. The audio benchmark names `-audiodev none` explicitly, which would be the more consistent form.
- Names in the list: `nvidia-gpu`, `i2c-designware-pci` and `xhci_hcd` are the real PCI driver names. Integrated `i915` and `xe` allow their own sleep (`intel_runtime_pm.c:412-413`, `xe_pm.c:278`), so leaving them alone costs no saving on battery.
- Order of TLP's writes: governor, floor, turbo, then EPP (`tlp.in:18-30`), so the kernel's refusal of an EPP under `performance` is not hit on the way to battery.
- `_ON_BAT` for `RUNTIME_PM` and `SATA_LINKPWR`, and `_ON_SAV` for the others: right at 1.10.2. The two nixpkgs patches (Makefile paths, sleep service) do not touch the files the lookup reads.
- SATA: a port refuses both values alike (`ata_scsi_lpm_supported`), so no link stays at full power on battery through TLP's `shift`.
- Other "Rollout" commands: `tlp-stat -m`, `sudo tlp-stat -e`, `min_perf_pct`, the SATA policy and `scaling_{driver,governor}` exist and show what the table says.
- Services: no new unit, privilege or port. TLP's unit, order and hardening are unchanged.
- Security: no secret, no outside input, no new trusted key. The registers of the processor stay closed. The lookup reads TLP's source at the hash nixpkgs pins.
- Dependencies and cost: nothing added to the system. Each effect is marked not measured, with its source. The unit tests took 33 s here, with sources already in the store.
- The tree the author mutated (`tlp-2`) has the same `modules/` and `steps.py` as the clone under review, and its log says 81 mutants, 0 survived. I did not rerun the 81, nor check each increment or revert on its own.

Not run, by the rules: `test:slice`, `test:host` and any virtual machine. My verdict on those steps comes from reading the sources.
```

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1, B2 | Accepted, finding 1 | rerun: six keys under `cfg.battery`, 104/104, and none of them left on `vader`; with the fix, 7/8 | bar: the line of `/progetta` on the test of each value, which now names a value put under a condition, written on the yes of the user; that trial is its case |
| A2 | Accepted, finding 5 | the reverts were tried by the design itself; ADR 0014, first risk | held: `.claude/skills/progetta/SKILL.md`, "each one a pull request that is green and reverted alone" |
| A3 | To decide, finding 6: answered | `defaults.conf:12-15,30-32`; no match for `DISK_IDLE_SECS` in the design; `laptop_mode` is still in `mm/page-writeback.c:1857` | held: `.claude/skills/progetta/SKILL.md`, "A non-goal that gives less than the request asked is a question to the user", written the same day |
| A4 | Accepted, finding 9 | rerun with `allow-import-from-derivation false`: 103/104 | |
| A5 | Accepted, finding 1 | rerun: two keys added, 104/104 | |
| A6 | Accepted, finding 10 | `amd-pstate.c:2127,2173-2182` | |
| A7 | Accepted, finding 7 | `tlp.conf.in:326`; `scsi-link-power-management.nix:11-16` | |
| A8, B7 | Accepted, finding 15 | ADR 0013, "Risks" and "Confirmation", as they were | |
| B1 | To decide, finding 2: answered, with another fix than the one proposed | the passive case rerun with both facts: the governor is gone; `amd-pstate.c:2063-2066` against the mode alone | held: `.claude/skills/revisiona/checklist.md`, "Code that re-derives what a dependency computes ... reads every input that dependency reads" |
| B3 | Accepted, finding 8 | rerun: 104/104; with the fix, 10/11 | |
| B4 | Accepted, finding 1 | the same as A5 | |
| B5 | Accepted, finding 11 | `pci_root.c:601-618`; `05-tlp-func-pm:154` | |
| B6 | Accepted, finding 12 | `amdgpu_dm.c:7584-7593` | |

### Rebuttal

None: no finding was rejected.

## Sources

All read on 2026-12-19.

- The work and the bar: the design, ADRs 0004 to 0008, 0013, 0014 and 0016,
  `claude_docs/principles.md`, the checklist, the docs of the slices `power`, `graphics` and
  `audio`, of the tests and of the core; the scratch clone of the design.
- TLP 1.10.2, the source nixpkgs pins: `tlp.in`, `tlp.conf.in`, `defaults.conf`,
  `tlp-func-base.in`, `tlp-stat.in`, `func.d/05-tlp-func-pm`, `func.d/15-tlp-func-disk`. TLP
  1.11.0: `changelog`, `func.d/15-tlp-func-disk`.
- Linux 6.18.68, the pinned kernel, with `gh api` at its tag: `libahci.c`, `ahci.c`,
  `libata-sata.c`, `libata-scsi.c`, `libata-core.c`, `drivers/ata/Kconfig`, `amd-pstate.c`,
  `amdgpu_dm.c`, `aspm.c`, `pci_root.c`, `page-writeback.c`, `nvme/host/pci.c`; the commits
  `b1a9585cc396` and `7627a0edef54`.
- nixpkgs `23bf3288`: `facter/amd-cpu.nix`, `qemu-vm.nix`, `qemu-common.nix`,
  `scsi-link-power-management.nix`.
- Tools: `gh`, `nix eval`, `nix-unit` 2.35.1 of the pinned nixpkgs, `task`, and the QEMU
  10.2.1 of the machine with the pinned kernel, for some seconds.

Not verified:

- Any value on real hardware, and the steps of the two virtual machines, read and not run.
- That a given laptop fails to reach its deepest sleep with its SATA link at full power.
- How many boards list a missing SATA port before the one of a disk.
- The reverts with another layout of the lines: the fix of finding 5 was not tried.
