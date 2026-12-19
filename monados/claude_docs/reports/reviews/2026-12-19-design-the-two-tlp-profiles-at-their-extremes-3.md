<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of design-the-two-tlp-profiles-at-their-extremes, 2026-12-19

- Skill: /revisiona
- Commit: `0732893`, with the changes not yet committed. The work is
  `claude_docs/reports/designs/2026-12-19-the-two-tlp-profiles-at-their-extremes-2.md`, ADRs
  0013, 0014, 0016 and 0017, and their lines in the docs of the power and graphics slices and
  of the tests. The host `vader`, `claude_docs/topics/ci/renovate.md` and the worktree under
  `../.claude/` belong to other sessions. It is the third review of the subject today.
- The reviewer wrote the design, in the same session: the two critics are its only
  independent readers.

## Verdict

Ready. Nothing is blocking, no choice changes and the colours hold. Two findings on the tests
are important: the user chose to write them as open points of their docs, with the fix,
already tried, so `/implementa` takes it with each increment.
Level: full, because the change reaches the bus of the disk and of the network, which can
stop a deployment, and because the design it reviews ran at that level.

## Findings

Each fix goes with the increment it names, unless it says "done". Paths start from
`monados/`; the sources are Linux 6.18.68 and TLP 1.10.2. "Tried" means in a scratch clone.

1. **A whole profile can vanish from one kind of machine with every test green.** Design,
   G5, choice 6 and "Tests". Every machine of the power tests has an AMD processor on bare
   metal, whose kernel nixpkgs starts with `amd_pstate=active`, and an AMD card. So a gate
   that asks the active mode of a desktop too, a misplaced parenthesis, takes the governor
   from every other desktop, `vader` included (A1). A condition on the maker of the processor
   or of the card takes all of `profiles.nix` or of `pci.nix` from the Intel machines (the
   author, widening A1). The machines of the SATA test differ in the battery alone. Important;
   reproduced: 106 of 106 green, and `vader` without `CPU_SCALING_GOVERNOR_*`.
   - Fix, tried, increments 2, 5 and 7: one more desktop, virtual, with an Intel processor and
     card; the parameter of the SATA links on both makers.

```nix
  virtual =
    battery: cpus:
    (machine {
      inherit cpus;
      hardware.graphics_card = [
        {
          vendor.hex = "8086";
          device.value = 42912;
        }
      ];
      host = workstation { inherit battery; };
    }).config;

  intel = {
    features = [ "aes" ];
    vendor_name = "GenuineIntel";
  };

  testHoldsAVirtualDesktopWithIntel = {
    expr = (virtual false [ intel ]).services.tlp.settings;
    expected = desktop // governor;
  };

  testLeavesTheGovernorOfALaptopWhoseKernelGetsNoMode = {
    expr = (virtual true [ withCppc ]).services.tlp.settings;
    expected = laptop;
  };

  testHoldsTheSataLinksOfADesktopAtFullPower = {
    expr =
      map (config: lib.filter (lib.hasPrefix "ahci.") config.boot.kernelParams)
        [
          (virtual true [ intel ])
          (virtual false [ intel ])
          (machine {
            cpus = [
              {
                features = [ "cppc" ];
                vendor_name = "AuthenticAMD";
              }
            ];
            host = workstation { battery = false; };
          }).config
        ];
    expected = [
      [ ]
      [ "ahci.mobile_lpm_policy=1" ]
      [ "ahci.mobile_lpm_policy=1" ]
    ];
  };
```

   - In increment 2 the expected value of the new desktop is `desktop`; increment 7 adds
     `// governor`, as it does for the other one.
2. **The colours can vanish from every laptop with every test green.** Design, choice 4 and
   G4. The test of `amdgpu.abmlevel=0` changes the card and never the battery, while a laptop
   is the only machine with the panel it is for; `test:host` has `vader` alone, with no
   battery. Important; reproduced: with `!cfg.battery` in `amd.nix`, 106 of 106 green. A
   condition on a processor not of AMD passes too (the author). Found by B1.
   - Fix, tried, increment 1:

```nix
  testKeepsTheColoursOfTheAmdPanelOnEveryMachine = {
    expr =
      lib.mapCartesianProduct
        (
          {
            battery,
            card,
            vendor_name,
          }:
          lib.filter (lib.hasPrefix "amdgpu.abmlevel")
            (machine {
              cpus = [
                {
                  inherit vendor_name;
                  features = [
                    "aes"
                    "cppc"
                  ];
                }
              ];
              hardware.graphics_card = [ card ];
              host = workstation { inherit battery; };
            }).config.boot.kernelParams
        )
        {
          battery = [
            true
            false
          ];
          card = [
            amd
            intel
          ];
          vendor_name = [
            "AuthenticAMD"
            "GenuineIntel"
          ];
        };
    expected = lib.replicate 8 [ "amdgpu.abmlevel=0" ];
  };
```

3. **`power.md` still stated the SATA decision that the owner replaced.** Its first open point
   said the links are "awake on mains and asleep on battery", on every machine; ADR 0014
   writes them only with no battery. Important, a doc out of line; verified. Found by B2.
   Done: one point for each decision, with its increment.
4. **The lookup of TLP's keys finds a key inside a longer one.** Design, choice 7; ADR 0017.
   `RUNTIME_PM_ON_AC` and `RUNTIME_PM_ON_BAT` are also pieces of `AHCI_RUNTIME_PM_ON_*`, so an
   update that drops them passes (B4), and so does a name cut short, as `PCIE_ASPM_ON`.
   Minor; reproduced. Found by the author, A4 and B4.
   - Fix, tried, increment 2, on TLP 1.10.2 and on 1.11.0: compare whole names.

```nix
  known =
    let
      source = (machine { }).config.services.tlp.package.src;
    in
    lib.concatMap
      (
        file:
        lib.filter lib.isString (builtins.split "[^A-Z0-9_]+" (builtins.readFile file))
      )
      (
        [
          "${source}/rename.conf"
          "${source}/tlp-func-base.in"
          "${source}/tlp-readconfs.in"
        ]
        ++ lib.filesystem.listFilesRecursive "${source}/func.d"
      );

  testWritesOnlyTheKeysThatTlpReads = {
    expr = lib.subtractLists known (lib.attrNames (settings false));
    expected = [ ];
  };
```

5. **"No parameter means no governor" has no test.** Design, choice 1. With the fallback
   `null` changed to the active mode, 106 of 106 green. Minor; reproduced. Found by the author
   and B5. Fix, tried, increment 7: the test of a laptop with `cppc` whose kernel gets no
   mode, above.
6. **Two USB controllers escape the list of drivers.** Design, choice 2. Those of Renesas,
   `1912:0014` and `1912:0015`, have a driver of their own on the pinned kernel,
   `xhci-pci-renesas` (`xhci-pci-renesas.c:650`, `xhci-pci.c:694-704`,
   `CONFIG_USB_XHCI_PCI_RENESAS=m`), so TLP would put them to sleep on battery, while the
   design leaves every USB controller to the kernel. Minor; verified. Found by B6.
   - Fix, tried, increment 6: `xhci-pci-renesas` in the list and in its literal. Not the
     exception named in ADR 0014 alone: one line holds the rule for every controller.
7. **The test in a virtual machine shows that `ahci` knows the parameter, not that the value
   arrives.** Design, "Tests". Minor; verified. Found by B7.
   - Fix, increment 5, its driver side reproduced by the design in QEMU, the step not run:
     `boot.kernelParams = [ "ahci.mobile_lpm_policy=1" ]` in `vm-test/machines.nix`, and the
     step `modprobe ahci && grep --quiet --line-regexp 1` on the file of the parameter.
   - Not a step of `test:host`, as B7 proposed: it runs on every host, and the first laptop
     would read -1 and be right.
8. **No check after the release reads the other functions of a card.** Design, "Rollout",
   rows of increment 6; ADR 0014 counts on it. A function with no driver, held awake, keeps
   the card on, and `tlp-stat -e` shows it as any device. Minor; verified. Found by A3.
   - Fix, increment 6, run on the machine of the user, read only. Of a discrete card, on
     mains, every function must read `auto`:

```sh
for f in $(grep --files-with-matches '^0x03' /sys/bus/pci/devices/*/class); do
  d=${f%/class}
  grep . "${d%.*}".*/power/{control,runtime_status}
done
```

9. **The signal to go back for increment 6 is true on healthy machines.** Design, "Rollout".
   The driver of NVIDIA lets no card of a desktop sleep, nor one older than GA102
   (`dynamic-power.c:788-793`; ADR 0004), so "a card stays `active` at idle" is their normal
   state. Minor; verified. Found by B3.
   - Fix, increment 6: read the card before the switch too. The signal is a card `suspended`
     before it and `active` after it.
10. **"Goes back with no conflict" is true of the code, not of the docs.** Design, G6. The
    increments share lines of `power.md`, so a real revert may stop there. Minor; reproduced
    by A2 on docs it wrote itself; the design says in "Plan" that the docs were not tried.
    Found by A2. Done: ADR 0014 says it, and `power.md` has one point for each decision.
11. **The plan does not say where the shared docs ship, and leaves one out.** Design, "Plan".
    Each increment names its ADR, but the register, ADR 0015, the status of 0010 and the
    reports belong to all. And `claude_docs/code/roles.md` says that only the processor
    follows the charger, which 4 and 6 make false. Minor; verified. Found by the author.
    - Fix: the first pull request carries all that the runs wrote in `claude_docs/` and the
      lines of `/progetta`; increments 4 and 6 correct `roles.md`.
12. **Two lines of the design say too much.** Minor; verified. Found by the author.
    - "On mains the links save no power" (Summary, G2) is not true of the SATA links of a
      laptop, as the design says further on.
    - The non-goals do not name the radios that TLP can turn off on battery,
      `DEVICES_TO_DISABLE_ON_BAT*`. Not asked again: the Wi-Fi and the Bluetooth never follow
      the battery (the user decided, `claude_docs/code/roles.md`). Done: `power.md`,
      "Rejected".

To decide, asked in this run:

| Question | Recommended | Answer, 2026-12-19 |
| --- | --- | --- |
| Findings 1 and 2: open points that `/implementa` takes with each increment, or a new design | the open points: no choice changes, and the fix is tried | "Correggi in /implementa (Consigliata)" |
| The line of `/progetta` on the test of each value: "put under a condition its file already holds" becomes "put under one more condition: each fact of the host and of the report that a slice reads, and its opposite" | change it: it would have caught findings 1 and 2 | "Cambiala (Consigliata)". Done |

Right as it is, for both critics: the parameter of `ahci` on every port, the gate against the
parser of the kernel, the floor of Intel, the order in which TLP writes, ASPM given back
before a suspension, the colours with no other way in, and no new surface.

## Doors

None is one-way. The two parameters of the kernel apply at the next start, and so does their
removal.

## Since the last review

`claude_docs/reports/reviews/2026-12-19-design-the-two-tlp-profiles-at-their-extremes-2.md`,
16 findings. Answered by what the design would write: 2 to 16, 5 for the code only (finding 10
here). Answered in part: 1, for a value under a condition on the battery, not under one on the
processor or on the card (finding 1 here); 8, for the card, not for the battery (finding 2
here).

## Checks

Not applicable: no code changed. In scratch clones:

- The design as tried: 106 unit tests of 106. Each value put under one more condition, 52
  faults: 13 pass unseen, one of which changes nothing (the SATA links "only with no
  battery", which the file already says).
- The same with the fixes of 1, 2, 4, 5, 6 and 7 in their increments: 108 of 108. Of 50 such
  faults only that one passes.
- Each of the seven increments, and each of the six reverts, with the fixes: no conflict, the
  tests of both slices green, the fast checks exit 0.

The fast checks, `task --dir .. check`, on the docs and the line this review changed: exit 0,
"all checks passed!", in a clone with every uncommitted file of the tree. In the tree itself
they stop at the licenses, on a program that another session built in its worktree,
`../.claude/worktrees/incident-release-app-permission/tools/monad-yamlfmt/bin/monad-yamlfmt`:
no file of this work.

## Independent critique

- Level: full, because the change reaches the bus of the disk and of the network, which can
  stop a deployment.
- Critic: `.claude/agents/critic.md`, two, at medium effort as the user decided.
- Count A: 4 findings: 4 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 195954 tokens, 4 minutes.
- Count B: 7 findings: 7 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 190121 tokens, 5 minutes.
- Both replies came before the author's draft was written. By then the author had tried 4,
  with its fix, and 5, and had read what 11 and 12 say; what it adds to 1 and 2 came after.

### Brief

Brief A:

```text
Work in `/home/andreaaazo/Dev/monad/monados`; paths below start from there.

## The work

A design, not code yet: `claude_docs/reports/designs/2026-12-19-the-two-tlp-profiles-at-their-extremes-2.md`, read whole, with the four ADRs it rests on, `claude_docs/decisions/0013-the-processor-is-held-at-its-maximum-on-mains.md`, `claude_docs/decisions/0014-pci-devices-stay-awake-on-mains-and-sleep-on-battery.md`, `claude_docs/decisions/0016-the-driver-of-amd-cards-keeps-abm-off.md` and `claude_docs/decisions/0017-a-unit-test-reads-the-source-of-tlp-while-nix-evaluates.md`, and the uncommitted lines of `claude_docs/code/modules/power.md`, `claude_docs/code/modules/graphics.md` and `claude_docs/code/tests.md`. It replaces a design found not ready by `claude_docs/reports/reviews/2026-12-19-design-the-two-tlp-profiles-at-their-extremes-2.md`, sections "Verdict" and "Findings": the new design must answer each of those findings. The code it would change: `modules/power/`, `modules/graphics/`, `core/vm-test/steps.py`, with `tests/`. The code its author tried, not part of the repo: the clone `/home/andreaaazo/.claude/jobs/856d26e7/tmp/p3/steps`, branch `steps`, one commit for each of the seven increments on top of `0732893` (`git -C <clone> log --oneline 0732893..steps`); read it, and copy the clone to a folder of your own under `/home/andreaaazo/.claude/jobs/856d26e7/tmp/critic3-a/` before you run or change anything.

The working tree holds changes of other sessions (the host `vader`, the docs of CI, the worktree under `../.claude/`): they are not the work.

## The request, as the owner gave it

"i due profili di TLP agli estremi: performance al massimo su tutto, power-saver al massimo risparmio, riaprendo le scelte che li limitano" Pero sempre massima affidabilita ai colori fedeli.

## The bar, read each whole before you judge

`CLAUDE.md`; `claude_docs/principles.md`; `claude_docs/sources.md`; `claude_docs/overview.md`; of `.claude/skills/revisiona/checklist.md` the first half, as its table "The two halves" gives it: Reversibility and blast radius, Configuration and composition, State and data, Start and storage, Deployment and update; and its "Scale of gravity"; the docs `claude_docs/code/modules/power.md`, `claude_docs/code/modules/graphics.md`, `claude_docs/code/core.md` and `claude_docs/code/modules/disks.md`; the ADRs in force of the area, 0004 to 0008, and 0012 for the folders.

Pinned sources: nixpkgs at `/nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source`; the source of TLP 1.10.2 at `/nix/store/wr6k69qwblrk1d6a215sl2jxn5q3i3nc-source`; Linux 6.18.68 (`gregkh/linux`, tag `v6.18.68`) with `gh api`, saved to a file before you take a line number (several files are already saved under `/home/andreaaazo/.claude/jobs/856d26e7/tmp/src/`; compare one with the tag before you trust the folder); the configuration of the pinned kernel at `/nix/store/8dlbbl4mr8zfcwnshkq44zcq6jj2g8fz-linux-config-6.18.68`.

## The question

Find what is wrong. Each finding with evidence anyone can rerun. Does the design do what was asked, no less and no more? Is every option verified on its source, each runner-up argued, each door named right, each non-goal sound, and the plan complete, cut into increments that ship apart, each green and reverted alone, in order for who implements it? Is each finding of the last review answered by what the design will write, not only named? Then walk each section of your half of the checklist over what the design will write.

## Rules

No `WebFetch`. No long test: no `task test`, no `task bench`, no virtual machine, no build of a system. Nothing written in the working tree. Never raise your privileges. Write only under the folder of your own named above, and stop only what you started.
```

Brief B:

```text
Work in `/home/andreaaazo/Dev/monad/monados`; paths below start from there.

## The work

A design, not code yet: `claude_docs/reports/designs/2026-12-19-the-two-tlp-profiles-at-their-extremes-2.md`, read whole, with the four ADRs it rests on, `claude_docs/decisions/0013-the-processor-is-held-at-its-maximum-on-mains.md`, `claude_docs/decisions/0014-pci-devices-stay-awake-on-mains-and-sleep-on-battery.md`, `claude_docs/decisions/0016-the-driver-of-amd-cards-keeps-abm-off.md` and `claude_docs/decisions/0017-a-unit-test-reads-the-source-of-tlp-while-nix-evaluates.md`, and the uncommitted lines of `claude_docs/code/modules/power.md`, `claude_docs/code/modules/graphics.md` and `claude_docs/code/tests.md`. It replaces a design found not ready by `claude_docs/reports/reviews/2026-12-19-design-the-two-tlp-profiles-at-their-extremes-2.md`, sections "Verdict" and "Findings": the new design must answer each of those findings. The code it would change: `modules/power/`, `modules/graphics/`, `core/vm-test/steps.py`, with `tests/`. The code its author tried, not part of the repo: the clone `/home/andreaaazo/.claude/jobs/856d26e7/tmp/p3/steps`, branch `steps`, one commit for each of the seven increments on top of `0732893` (`git -C <clone> log --oneline 0732893..steps`); read it, and copy the clone to a folder of your own under `/home/andreaaazo/.claude/jobs/856d26e7/tmp/critic3-b/` before you run or change anything.

The working tree holds changes of other sessions (the host `vader`, the docs of CI, the worktree under `../.claude/`): they are not the work.

## The request, as the owner gave it

"i due profili di TLP agli estremi: performance al massimo su tutto, power-saver al massimo risparmio, riaprendo le scelte che li limitano" Pero sempre massima affidabilita ai colori fedeli.

## The bar, read each whole before you judge

`CLAUDE.md`; `claude_docs/principles.md`; `claude_docs/sources.md`; of `.claude/skills/revisiona/checklist.md` the second half, as its table "The two halves" gives it: Services, Security, Dependencies and cost, Tests; and its "Scale of gravity"; the docs `claude_docs/code/modules/power.md`, `claude_docs/code/modules/graphics.md`, `claude_docs/code/tests.md` and `claude_docs/code/modules/audio.md`; the ADRs in force of the area, 0004 to 0008, and 0012 for the folders.

Pinned sources: nixpkgs at `/nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source`; the source of TLP 1.10.2 at `/nix/store/wr6k69qwblrk1d6a215sl2jxn5q3i3nc-source`; Linux 6.18.68 (`gregkh/linux`, tag `v6.18.68`) with `gh api`, saved to a file before you take a line number (several files are already saved under `/home/andreaaazo/.claude/jobs/856d26e7/tmp/src/`; compare one with the tag before you trust the folder); the configuration of the pinned kernel at `/nix/store/8dlbbl4mr8zfcwnshkq44zcq6jj2g8fz-linux-config-6.18.68`.

## The question

Find what is wrong. Each finding with evidence anyone can rerun. Does the design do what was asked, no less and no more? Does each goal have its measure, each choice its source, each test the lowest level that catches its failure, and would each test fail for the reason it names? Would the steps in the virtual machines, of `test:slice` and of `test:host`, pass when the design is right, and fail when it is wrong? Does anything the design writes change what the screen shows? Are the commands of "Rollout" right, and do they show what the table says? Is each finding of the last review answered by what the design will write, not only named? Then walk each section of your half of the checklist over what the design will write.

## Rules

No `WebFetch`. No long test: no `task test`, no `task bench`, no virtual machine, no build of a system. Nothing written in the working tree. Never raise your privileges. Write only under the folder of your own named above, and stop only what you started.
```

### Reply A

- Given: the design "-2" of 2026-12-19, ADRs 0013, 0014, 0016 and 0017, the uncommitted lines of `power.md`, `graphics.md` and `tests.md`, the last review, the author's clone with its scripts and logs, the bar and the pinned sources. Not given: the questions as put to the owner, any run of the virtual machines, real hardware. The brief stated no verdict. My trials are in `/home/andreaaazo/.claude/jobs/856d26e7/tmp/critic3-a/` (`steps` is the clean copy, `t/<name>` the trials). I did not rerun the 147 faults nor the fast checks of each increment, and I ran no virtual machine. I wrote nothing in the working tree.
- Tools: Read, Bash, WebSearch, SubagentHandback. I used Bash and the hand-back only.

No blocking finding. One important, three minor.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The governor can vanish from every desktop that is not a bare-metal AMD one, `vader` included, with every test green.** It is the fault of finding 1 of the last review, still open for the governor. From increment 7 the only desktop fixture is `settings false` = `onBareMetal false [ withoutCppc ] [ ]`: an AMD processor on bare metal, to which nixpkgs gives `amd_pstate=active`. So a gate that wrongly asks the active mode of a desktop too still passes. A misplaced parenthesis is enough: `(!cfg.battery \|\| report.cppc) && startsActive`. In practice every Intel desktop and `vader`, the only host, lose `performance`. Intel keeps its 100% floor where `intel_pstate` runs; a desktop on another driver keeps only the preference and the turbo. G5 ("No value is lost ... each wrong gate") and choice 6 ("A value on the wrong machine: yes") are too strong: the eight wrong gates of `mutate.py` do not include this one. The bar says that a fixture never gives the value that the fault would give. Fix, tried: one more desktop, `machine { host = workstation { battery = false; }; }`, whose kernel gets no mode, compared with `desktop // governor`. The right code then gives 10/10, the faulty one 9/10. | important | `t/gate2`: that one-line edit of `modules/power/governor.nix`. `/nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake "git+file://<copy>?dir=monados#lib.tests"` gives **106/106 successful**. `nix eval --json` of `nixosConfigurations.vader.config.services.tlp.settings` then holds no `CPU_SCALING_GOVERNOR_*`; the clean copy holds `performance` and `powersave`. The fix: `t/fixed-right`, `t/fixed-mutant`. Cause: `facter/amd-cpu.nix` of nixpkgs; `hosts/vader/facter.json:4`, `"virtualisation": "kvm"`. | reproduced | a test of the branch that turns red on that edit |
| 2 | **"An increment goes back alone, with no conflict" was proved without a file that the real pull requests must change.** `CLAUDE.md` puts the doc of a path in the same change, so increments 1 and 3 to 7 all edit `power.md`. They share at least the first point of "Open points", one sentence that lists all the undone decisions, and the part on `tlp balanced` that 3, 4, 6 and 7 extend. The real reverts of most of them then stop on a conflict. "Plan" says the docs were not in the trial and how to resolve them, but G6 says "no conflict" and "answered: 5", and the first risk of ADR 0014 says "which no later one hinders (each revert tried in a scratch copy)". For the code it is true, and the conflict is only text, so nothing stops a machine. Fix: before increment 1, give that open point one bullet for each decision, and each increment its own bullet on `tlp balanced`, kept apart; or write in G6 and in ADR 0014 that the claim is for the code only. | minor | `t/docsrev`: today's `power.md` committed, then one commit for each of 1, 3, 4, 5 and 6 that only takes its own words out of that sentence. `git revert` of 1, 3, 4 and 5 conflicts in `power.md`; 6, the last of them, is clean. The edits are mine, since the author's docs do not exist yet. | reproduced on simulated docs | the real doc edits, with each revert tried |
| 3 | **No check finds a function of a card that keeps it awake, while ADR 0014 counts on one.** Its risk "A function of a card with no driver escapes the list" has as mitigation "the check after the release reads each function". "Rollout" has no such check. Its card command reads only `/sys/bus/pci/drivers/nvidia/`, so never the sound, USB or USB-C functions, nor a card without a driver. `sudo tlp-stat -e` prints every device, but the table expects "`on`, but for the list", so a function shown as `on` and "no driver" reads as right. For AMD and Intel cards, which G3 names, there is no row, although the signal of increment 6 is "a card stays `active` at idle". Fix: for each display device of the report, read `control` and `runtime_status` of every function at the same bus and slot; say that a function of a discrete card at `on` on mains is the fault. | minor | design, "Rollout", rows 6; ADR 0014, "Risks", fourth row; `tlp-pcilist:72` prints "no driver"; `05-tlp-func-pm:65-80` builds the list from bound drivers only, so a function without one gets `on`; `quirks.c`, `pci_create_device_link`: the link holds the card in D0 while the function is awake. | verified; that such a function exists on a real card is not known | a command of "Rollout" that reads the other functions of a card |
| 4 | **The lookup of the keys also passes a name cut short, a limit neither the design nor ADR 0017 names.** The test is `lib.hasInfix name known`, so any piece of a real key is "known". Both name only the comment case. The literal does not help when the same mistake is in both places, which is the one case this test exists for. Fix: match the name as a whole word (no `[A-Za-z0-9_]` on either side), or add the limit to both texts. | minor | `t/shortkey`: `PCIE_ASPM_ON_SAV` written `PCIE_ASPM_ON_S` in `profiles.nix` and `tests.nix`: `lib.tests.power` gives 9/9. TLP does not read that key, so after one move to mains the links would never go back to `default` on battery. | reproduced | the test red on that edit |

**The findings of the last review.** Answered by what will be written: 2, 3, 4 and 6 to 16. Number 1 is answered for every plain value, but not for the governor (finding 1 above). Number 5 is answered for the code, not for the docs (finding 2 above).

- Runner-up, the SATA links: the parameter with TLP's keys beside it is the only option at both ends on a desktop, and "gli estremi" was the request. Its cost is two lines and a second writer. It loses fairly: a desktop never reaches `power-saver` by itself, TLP stops in silence at the first port that refuses (`15-tlp-func-disk:475-493`), and the owner was asked.
- Runner-up, the lookup of the keys: `system.checks` reads the file that ships, on every host, with no new pattern, and the precedent of the time zone exists. It loses fairly on when it fails: no task builds a host before the merge.
- Runner-up, the gate: the active mode alone, since `cppc` reaches fewer laptops. It loses: `amd_cppc_supported` refuses family 17h below model 0x30, while nixpkgs gives those machines the parameter too.

Right as it is:

- The code reverts: 1, 3, 4, 5, 6 and 7 go back with no conflict, each with the tests of both slices green; 2 conflicts in `tests.nix` and `vm-test/machines.nix`, as the design says. The clean copy gives 9/9 and 11/11.
- The parameter of `ahci`: it wins over the configured policy for every port the board has, 1 is "No power savings", and it is not applied to the ports the board lacks, which then read `keep_firmware_settings` as "Rollout" says (`ahci.c:1844-1891,2174-2180`; `libata.h`; `libata-sata.c:894-901`). An external port is already at the maximum.
- DevSleep is on only under the two `min_power` states (`libahci.c:873-882`), so leaving a laptop to the kernel is sound.
- The colours: in `amdgpu_dm.c` at the tag, `panel_power_savings` is the only way a program sets the level, and `abmlevel >= 0` stops its creation; no DRM property for ABM exists in the files I searched; the parameter is read-only (0444).
- The gate against the parser of the kernel: the last valid `amd_pstate=` wins, and an invalid last one leaves the governor out, which is the safe side.
- The floor of Intel: 100 and 0 are clamped by the kernel, TLP writes them as they are and only where `intel_pstate` runs, before the turbo.
- ASPM: `default` must be written for battery, and TLP gives it back to the firmware before a suspension (`05-tlp-func-pm`, `PP_SUS`). `powersave` does leave out the L1 substates (`aspm.c`, `policy_to_aspm_state`).
- `_ON_BAT` is the key that `power-saver` reads for `RUNTIME_PM`, and the list is needed, since TLP's own lacks the sound function of a card.
- The drivers of the functions in the list exist as modules of the pinned kernel (`I2C_NVIDIA_GPU`, `I2C_DESIGNWARE_PCI`, `SND_HDA_INTEL`, `USB_XHCI_PCI`).
- `tlp-stat -e` tells the firmware that keeps ASPM by writing the policy already in use, so it changes nothing.
- Non-goals: each one that gives less than the request is named and, by the design and `power.md`, was asked. I could not read the questions.
- Reversibility: no door is one-way. Values that stay until a restart once their keys are gone are stated.
- Configuration: `boot.kernelParams` and `services.tlp.settings` merge across files, a clash of two values stops the evaluation, and nothing deprecated is used. `profiles.nix`, `pci.nix`, `governor.nix` and `sata.nix` share no key.
- State and data: nothing is kept, renumbered or reformatted.
- Start and storage: no change to the layout, the encryption or the list of modules of the initrd. The only effect on the disk is the state of its link, which is the one with no saving.
- Deployment: `restartTriggers` restarts TLP when its file changes; the two parameters wait for the next start, as "Rollout" says.

### Reply B

- Given: the second design of 2026-12-19, ADRs 0013, 0014, 0016 and 0017, the uncommitted lines of `power.md`, `graphics.md` and `tests.md`, the last review, and the clone `p3/steps`. Not given: any run of the steps in virtual machines (the design says so too). The design states its own confidence ("147 faults tried", "nothing is left open"); I did not rely on it. I read the second half of the checklist, not the first.
- Tools: Read, Bash, WebSearch, SubagentHandback. I used Bash and SubagentHandback only. My trials are in `/home/andreaaazo/.claude/jobs/856d26e7/tmp/critic3-b/`. The repo's `git status` still shows 19 entries, and HEAD is still `0732893`.

Nothing is blocking. Findings 1 and 2 are important, and both have small fixes.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The colours can vanish from every laptop with every test green.** The test of `amdgpu.abmlevel=0` varies the card but never the battery. Both cases use `tests/host.nix`, which has `battery = false`. ABM acts only on a built-in panel, so a laptop is the one machine where the parameter matters, and no test looks at one. This is finding 1 of the last review, mirrored, on the constraint the owner ranks above all. `test:host` does not see it either, because its only host, `vader`, has `battery = false`. G4 and "Every value this design writes has a test" (design, line 57) do not hold here. The 147 faults include only four on this parameter (1, deleted, not imported, only with an AMD card). None is on the battery, though G5 claims "only with or without a battery". Fix: evaluate the test with `battery` true and false as well, as the SATA test already does. | important | In `mG`, `amd.nix` is gated with `lib.mkIf (cfg.enable && !cfg.battery)`: **106/106 successful**. Evaluating `vader` with `monad.graphics.battery = true` gives `[]` in `mG` and `["amdgpu.abmlevel=0"]` in the untouched clone (`lap.sh`). The opposite gate, `cfg.battery`, turns the test red (`mW`, 10/11). Bar: checklist, "Tests", "it runs on each value of the settings that gate what it checks". | reproduced | a unit test, or a host of `test:host`, that reads the parameter with a battery |
| 2 | **`power.md` states a SATA decision the owner has replaced.** Its first open point says "PCI devices and the PCIe and SATA links awake on mains and asleep on battery (ADR 0014)". ADR 0014 now says SATA is written only on a machine with no battery, at full power always, and a laptop keeps the kernel's choice. `CLAUDE.md` says a doc in line is trusted, so whoever implements from it would write the TLP keys that the last review withdrew for DevSleep. Fix: "PCI devices and PCIe links awake on mains and asleep on battery, and the SATA links of a machine with no battery at full power". | important (the scale names "a doc out of line"; cheap to fix) | `claude_docs/code/modules/power.md:137-139` against ADR 0014, "Drivers" (constraints) and "Decision" | verified | an ADR in force that writes SATA on a laptop |
| 3 | **The signal to go back for increment 6 is true on healthy machines.** "Rollout" says to revert when "a card stays `active` at idle", and the NVIDIA row expects `auto`, `suspended` with no limit on the machine. By ADR 0004 the driver gives RTD3 to no desktop and to no notebook older than GA102, and the `finegrained` fix for those is "chosen, not built yet". A card driving the screen is active too (inferred). The reading notes explain `on` and `active` but do not limit the signal. The owner would revert a good increment, or learn to ignore the one check that guards ADR 0004. Fix: limit the row to a GA102+ notebook whose NVIDIA card does not drive the panel. Make the signal "`suspended` before the increment and `active` after it", so the value is also read before the switch. | minor | Design, lines 453 and 473; ADR 0004, "Context"; `dynamic-power.c:788-793` ("only if system is found to be Notebook"); no `finegrained` in any `.nix` of the clone (`grep`) | verified | the driver suspending an idle card on a desktop by default |
| 4 | **The key lookup cannot see TLP drop the two runtime power keys.** It uses `lib.hasInfix`, and `RUNTIME_PM_ON_AC` and `RUNTIME_PM_ON_BAT` are also inside `AHCI_RUNTIME_PM_ON_AC` and `AHCI_RUNTIME_PM_ON_BAT`, which TLP reads for something else. If an update drops or renames the short keys, the pull request stays green, which is the failure ADR 0017 exists to catch. The VM test would catch it, but after the merge, the moment ADR 0017 rejects. A shortened key passes too. The design and the ADR name only the comment as a limit. Fix: match whole words, for example split on `[^A-Z0-9_]` and use `lib.elem`. | minor | `sub.py`: these two are the only keys of the slice found inside longer ones. `mK`, where the source is read with every `{RUNTIME_PM_ON_AC` and `{RUNTIME_PM_ON_BAT` removed: 9/9 of the power group. `mD`, with `PCIE_ASPM_ON_S` in the code and the literal: 106/106. | reproduced | the lookup turning red in `mK` |
| 5 | **"No parameter means no governor" has no test.** Choice 1 makes it a rule of the gate, because the kernel may then keep its driver out and `powersave` would pin the processor. The fixtures cover `active` and a later `passive`, never a laptop with `cppc` and no `amd_pstate=`. Such a laptop is also what nixpkgs gives when the report says the machine is virtual. Fix: one more case, `withCppc` with a battery and without `virtualisation.none`, expecting `laptop`. G5's "each wrong gate" overstates until then. | minor | Design, lines 126-128. `mA`, with the fallback `null` changed to `"amd_pstate=active"`: **106/106 successful**. | reproduced | a test that evaluates `cppc` with no mode |
| 6 | **The USB exemption misses one driver.** The list has `xhci_hcd`. On the pinned kernel the Renesas controllers `1912:0014` and `1912:0015` bind to another PCI driver, `xhci-pci-renesas`, built as a module. TLP will write `on` and `auto` to them, while the design and ADR 0014 say USB controllers are left to their driver. On battery they would be forced to sleep without the kernel's list of good ones. Fix: add the driver, or name the exception in ADR 0014. | minor | Linux 6.18.68: `xhci-pci-renesas.c:641-650`, `xhci-pci.c:693-704`; `CONFIG_USB_XHCI_PCI_RENESAS=m` in the pinned configuration; `05-tlp-func-pm` matches by the folder of the driver. A misbehaving controller is inferred. | verified | these IDs binding to `xhci_hcd` in 6.18.68 |
| 7 | **No step in CI shows that the value of `ahci` reaches the driver.** For `amdgpu` the design argues that a loaded driver "shows that the value arrives, not only that the name exists". For `ahci` it settles for `test -e`, on a machine with a battery, which never gets the parameter. `vader` has no battery and its VM is `q35`, so one line in `test:host` could read `/sys/module/ahci/parameters/mobile_lpm_policy` and expect 1. That covers the value and a rename together. Today the arrival rests on one trial by hand. | minor | Design, line 497; clone, `modules/power/vm-test/steps.py` (`modprobe ahci && test -e`) and `machines.nix` (`battery = true`); `core/vm.nix:102`; the evaluation of `vader` lists `ahci.mobile_lpm_policy=1` | verified | a CI step that reads 1 |

- Runner-up: for the SATA links, the parameter together with TLP's keys. The request was both profiles at their ends, and this is the only option where `sudo tlp power-saver` on a desktop also lets the disks rest. The parameter would cover the ports TLP skips. It still loses fairly: a desktop reaches that profile only by hand, it makes two writers for one value, and the owner chose with those facts. For the lookup of keys, `system.checks` is the stronger pattern on consistency, and loses only on running after the merge. Finding 4 narrows that advantage until the match is by whole word.

- The last review: findings 2 to 7 and 9 to 16 are answered by what the design will write. Finding 1 is answered for TLP's settings but comes back for the colours (finding 1 here). Finding 8 is answered for the card only. Finding 14 is answered, but the signal of increment 6 is wrong (finding 3 here).

- Right as it is:
  - Unit tests: 106 of 106 pass in my copy.
  - Reverts: `git revert` of 1, 3, 4, 5, 6 and 7 alone, with all seven in place, has no conflict; 2 conflicts, as the design says. I did not rerun their fast checks; the author's log shows exit 0 for each.
  - Saved kernel sources: the eight files I compared have the blob hashes of tag `v6.18.68`.
  - What the screen shows: I found nothing else in the design that changes it. At 0 the driver does not create `panel_power_savings` (`amdgpu_dm.c:7592`), the state starts disabled (`7687-7688`), the parameter is read-only (`0444`), and `amdgpu_display.c` has no other power-saving property.
  - `ahci.mobile_lpm_policy=1`: it skips the suspend-to-idle choice, and the ports it does not reach are already held at the maximum (`ahci.c:1844-1891`).
  - The gate on `amd_pstate=`: the last valid value wins in the kernel, and an invalid last one makes the gate say no, the safe side.
  - The order of TLP's writes: `tlp start` takes a blocking lock and returns after writing, so the sound card step waits for a running `tlp auto`.
  - The step `devices`: it fails with one wrong device and with none, by reading it.
  - The steps of `test:slice` should pass when the design is right, by reading only. One small risk: if `snd_hda_intel` bound only after TLP had written `auto`, the card would stay `auto` and the step would fail (inferred, unlikely that late in the boot).
  - The step of `test:host`: `modprobe` failing leaves an empty answer, so it goes red; no slice locks kernel modules.
  - The "Rollout" commands for 1, 3, 4, 5 and 7, read on the sources. `tlp-stat -e` writes back the policy already active, so it changes nothing.
  - Services and Security: no new service, port, privilege or secret. The source read at evaluation is pinned by hash, read as text and never run.
  - Dependencies and cost: each speed or power value is marked not measured and has its source; the import from derivation is limited to unit tests and argued in ADR 0017.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted, finding 1 | rerun: 9/9 and 11/11 with the wrong gate, and `vader` with 22 keys in place of 24, no governor; with the fix, 10/11 | bar: the line of `/progetta` on the test of each value, which now names every fact of the host and of the report; that trial is its case |
| A2 | Accepted, finding 10 | the design, "Plan", says the docs were not in the trial; the open point of `power.md` was one sentence for all | |
| A3 | Accepted, finding 8 | `tlp-pcilist`, "no driver"; no row of "Rollout" reads another function | |
| A4 | Accepted, finding 4 | rerun with three names cut short: 9/9 each; with the fix, 8/9 each | |
| B1 | Accepted, finding 2 | rerun: 11/11 with `!cfg.battery`; with the fix, 10/11 | bar: the same line as A1 |
| B2 | Accepted, finding 3 | `power.md`, its first open point, against ADR 0014 | held: `CLAUDE.md`, "Claude keeps them in line by itself, in the turn of the decision or the change" |
| B3 | Accepted, finding 9 | `dynamic-power.c:788-793`; no `finegrained` in `modules/` | |
| B4 | Accepted, finding 4 | `AHCI_RUNTIME_PM_ON_AC` in `tlp.conf.in`; the fix compares whole names | |
| B5 | Accepted, finding 5 | rerun: 9/9; with the fix, 10/11 | |
| B6 | Accepted, finding 6 | `xhci-pci-renesas.c:650`; `xhci-pci.c:694-704` | |
| B7 | Accepted, finding 7, with another fix | `core/vm-test/steps.py` runs the same checks on every host | |

### Rebuttal

None: no finding was rejected.

## Sources

All read on 2026-12-19.

- The work and the bar: the design, ADRs 0004, 0013, 0014, 0016 and 0017,
  `claude_docs/principles.md`, the checklist, the docs of the slice `power`, of the roles and
  of the tests; the scratch clone of the design; `core/vm-test/steps.py`, `tests/default.nix`,
  `scripts/test/unit`.
- TLP 1.10.2, the source nixpkgs pins: `tlp.conf.in`, `defaults.conf`, `tlp.in`,
  `tlp-func-base.in`, `tlp-stat.in`, `tlp-pcilist`, `func.d/05-tlp-func-pm`,
  `func.d/15-tlp-func-disk`, `func.d/30-tlp-func-rf-sw`. TLP 1.11.0: `rename.conf`,
  `func.d/05-tlp-func-pm`.
- Linux 6.18.68, the pinned kernel, with `gh api` at its tag: `ahci.c`, `libata-core.c`,
  `xhci-pci.c`, `xhci-pci-renesas.c`; the configuration of the pinned kernel.
- The driver of NVIDIA, 620.85.02: `dynamic-power.c`.
- Tools: `gh`, `nix eval`, `nix-unit` 2.35.1 of the pinned nixpkgs, `task`.

Not verified:

- Any value on real hardware, and the steps of the two virtual machines, read and not run.
- That a function of a real card is ever without a driver, and that a Renesas controller
  misbehaves when it sleeps.
- The reverts with the docs of each increment, which do not exist yet.
