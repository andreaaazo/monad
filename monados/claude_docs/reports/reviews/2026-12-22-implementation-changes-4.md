<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of changes 4, 2026-12-22

- Skill: /implementa
- Commit read: `56c310b`, the worktree `tlp-pci-devices`.

## Agreed

- `claude_docs/reports/reviews/2026-12-22-changes-4.md`, `-3` in the brief, findings 1
  to 7, "ready with fixes". Level: full, as that review.

## Points

Two-way doors, all: three names in a list, a description, tests and docs.

| # | Done | Files | Proof |
| --- | --- | --- | --- |
| 1 | yes: `ehci-pci`, `ohci-pci` and `uhci_hcd` in the list | `modules/power/pci.nix`, `tests.nix` | each one taken out: red, 140/150; with them 150/150 |
| 2 | yes: every name of the list but `nvidia` is a driver of the kernel | `vm-test/steps.py`, `power.md` | on a fake machine: green; red with six faults, below |
| 3 | yes: one argument `devices`, the new cards after `amd` | `tests.nix` | the revert of 4: 150/150; of 5: 149/149 |
| 4 | yes: "on mains, `monad.power` keeps that of many recent laptops awake" | `modules/audio/options.nix`, `docs/options.md` | the page written by the docs task; the fast checks compare it |
| 5 | yes: `auto` on the functions beside the card, the card as before the switch | `power.md` | `quirks.c:5750`; `sound/hda/controllers/intel.c:2381-2383` |
| 6 | yes: `tlp start` tried again for 30 seconds | `vm-test/steps.py` | `tlp-func-base.in:47`, only read |
| 7 | yes: a device with no driver; the port by inference | `power.md` | `pci-driver.c:1319-1327` |

- Point 2, the faults, all red: `nvidia-gpu` or `i915` renamed by the kernel; a name
  misspelled; the list empty, missing, or without `nvidia`.
- Point 2 sits beside the step of the sound card, far from the lines of increments 4 and 5,
  so their reverts hold.
- ADR 0014 does not name the limit of point 2: on the default branch only its status and its
  `Details:` change. `power.md` does.
- Each earlier increment was reverted alone, as `/implementa` asks. Two are red,
  since increments 2 and 4, in the tests alone:
  - 1, the colours, 136/147: the tests of increment 2 use the argument `virtualisation` of
    `machine`, which came with it;
  - 3: a conflict on the test machines that increment 4 extended.
- `power.md`: 1589 of 1600 words.

## Mutation trial

| # | Fault | Result |
| --- | --- | --- |
| M1 | the drivers of the report's network cards added to the list | survived; accepted: the MT7922 has its driver, red, 149/150 |
| M2 | `mei_me` only with an Intel CPU | killed, 146/150 |
| M3 | `snd_pci_ps` in the list with `saving` | killed, 144/150 |
| M4 | `denylist` passes when `nvidia` is out of the list | killed by the fake machine |
| M5 | `denylist` takes `-` and `_` as the same | killed by the fake machine |
| M6 | `nvidia-gpu` counted as out of the tree | killed by the fake machine |

- M1 would leave the Wi-Fi alone in both profiles, unseen.
- M4 to M6 are faults of the test itself: CI runs only the healthy case and would not see
  them. The fake machine is not kept.

## Surface

None: no listener, privilege, key or kept data.

## Rollout

- With the next move of `stable` and `nh os switch`: TLP restarts when its file changes
  (`restartTriggers`, `tlp.nix`).
- After it, in both profiles, `sudo tlp-stat -e`: `on` on mains and `auto` on battery, but for
  the drivers of the list.
- With a discrete card, on mains, before and after the switch; the functions beside the card
  read `auto`, the card reads the same twice:

```sh
for f in $(grep --files-with-matches '^0x03' /sys/bus/pci/devices/*/class); do
  d=${f%/class}
  grep . "${d%.*}".*/power/{control,runtime_status}
done
```

- Back if a device is lost on battery, or a card `suspended` before the switch is `active`
  after it.

## Checks

- In the worktree: the fast checks exit 0; the unit tests exit 0, nix-unit 150/150.
- Only CI runs the steps in a virtual machine, `test:slice`, after the merge: the job
  `VM (slices)`. Red of point 2: "the kernel lacks [...]"; of point 6: `tlp start` with no
  "using profile" for 30 seconds.
- The step of increment 5 passed there, on `bafc847`: "power: passed in 20 s".

## Verified

- Each proof above. Not verified: point 2 on the real kernel, whose modules were only read; a
  real card or an old laptop (ADR 0008).

## Way back

Revert the commit; the devices keep their state until a restart.

## Independent critique

- Level: full. No new review: the fixes of a review "ready with fixes".
- Critic: none; the mutation trial alone, a general-purpose agent.
- Trials: 6 faults: 5 killed, 1 survived; the survivor rerun, red on the final tests.
- Count M: 1 finding: 1 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 86284 tokens, 6 minutes.

### Brief

```text
You run a mutation trial: you make small faults in a change, and say which test sees each one. You work only in a scratch folder, `/home/andreaaazo/.claude/jobs/856d26e7/tmp/mut-inc6b/`. Write nothing anywhere under `/home/andreaaazo/Dev/monad`, use no `WebFetch`, run no virtual machine and no long test, start no subagent.

## The work

`mut-inc6b/base` is a clone of the work, committed; the project is its folder `monados/`. Its last commit, `git -C base show HEAD`, holds the fixes of a review of increment 6, "PCI devices", of the TLP profiles; the commit `dc900e4` below it holds the increment. Wait until `base` exists and has a clean `git status` before you copy it.

Read first, from `base/monados/`: `CLAUDE.md`, `claude_docs/reports/reviews/2026-12-22-changes-3.md` up to its "Independent critique", `modules/power/pci.nix`, `modules/power/tests.nix`, `modules/power/vm-test/steps.py`, `modules/audio/options.nix`, `claude_docs/code/modules/power.md`.

What the fixes changed in code:
- `modules/power/pci.nix`: `ehci-pci`, `ohci-pci` and `uhci_hcd` joined `RUNTIME_PM_DRIVER_DENYLIST`, the drivers TLP leaves alone;
- `modules/power/tests.nix`: the literal of that list, and a machine takes its Wi-Fi and its sound through one argument, `devices`;
- `modules/power/vm-test/steps.py`: `denylist`, which loads the modules and asks that every name of the list but `nvidia` is a PCI driver of the kernel; `tlp start` is tried again until TLP is not locked.

## The trial

Four to six small faults, one at a time, each in its own copy of `base`, of the kinds: a value changed, a condition inverted, an element left out, a value put under a condition on what the hardware report or `host.nix` says. Choose those a person could make at the next change of these files and that would reach a machine unseen. Two rules:
- not these, already tried and red: one of the three new drivers taken out; `pci.nix` not imported; its keys only with a battery; `on` for `auto`; `_ON_SAV` for `_ON_BAT`; the list as one string; the drivers read from the report's cards or sound; `powertop` on; the list under `mkDefault` with another module that sets it; the card functions out where every card is NVIDIA;
- at least one fault in `denylist` of `steps.py`, and at least one in `pci.nix`.

For a fault in Nix, run the unit tests on the copy, about 40 s, at most three copies at once:

    git -C <copy> add -A
    MISE_TRUSTED_CONFIG_PATHS=<copy> /nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake "git+file://<copy>?dir=monados#lib.tests"

The unchanged copy gives 150/150: check it once. For a fault in `steps.py`, only CI runs the virtual machine; `try.py` runs `denylist` against a fake machine: `/usr/bin/python3 -I try.py <copy>/monados/modules/power/vm-test/steps.py tlp.conf <an empty folder of yours>`. On the unchanged file its first line is green and the six others are red. A fault that changes none of those colours survives.

## Return

At most 300 words. For each fault: its number, the file and the exact change, the count of the tests or the lines of `try.py` that changed colour, and "killed by <test>" or "survived". For each survivor: what a machine would get, and the smallest test that would kill it, tried on your copy. Say what you could not run. Do not judge the work.
```

### Reply

Unchanged copy: 150/150; `try.py` 1 green, 6 red. Six faults: 5 killed, 1 survived.

**`pci.nix`**
1. List `++ lib.catAttrs "driver" (report.hardware.network_controller or [ ])`: 150/150, **survived**.
2. `mei_me` only if a CPU's `vendor_name` is `GenuineIntel`: 146/150, killed by `testHoldsADesktop`, `…ADesktopWithNvidiaAlone`, `…ALaptopWithAmd`, `…AVirtualDesktopLikeVader`.
3. `snd_pci_ps` added if `monad.audio.mode == "saving"`: 144/150, killed by `testHoldsALaptop` and five other `testHolds…`.

**`steps.py`, `denylist`**

4. `if unknown != OUT_OF_TREE` → `if unknown - OUT_OF_TREE`: "the list empty" and "nvidia out of the list" turn green. Killed by `try.py`.
5. `-` replaced by `_` in both names and drivers: "a name misspelled" turns green. Killed by `try.py`.
6. `nvidia-gpu` added to `OUT_OF_TREE`, `i2c-nvidia-gpu` out of `MODULES`: "the kernel renames nvidia-gpu" turns green. Killed by `try.py`.

In 4 to 6 "as it is" stays green. The virtual machine runs only that case, so CI would pass (inferred): only `try.py` sees them.

**Survivor 1**
- A machine gets its network driver in the list: `vader` evaluates with `virtio_net` added. With an `iwlwifi` card, TLP would leave the Wi-Fi alone on mains and on battery (inferred).
- Unseen because no network card in the tests has a `driver`.
- Smallest test, in `tests.nix`: `ax210 = card "8086" "2725" // { driver = "iwlwifi"; };`. With the fault 149/150, `testHoldsALaptop` red; without it 150/150.

**Not run**
- The virtual machine, the fast checks, and the unit tests on 4 to 6.

**Scratch folder**
- `try.py` writes `tlp.conf` in the parent of the folder it is given: my first run overwrote yours. I restored it (751 bytes, as before) and reran everything that had used the bad file.
- I removed the `__pycache__` that run left in `base`, which is clean again.
- `empty-base/` remains: its removal was denied.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 | Accepted, killed: `driver = "mt7921e"` on the MT7922, not on `ax210` as proposed, a line of increment 4 that its revert touches | `mt7921/pci.c:667`; rerun: 149/150 | work: a card of the tests names its driver |
| M2 to M6 | Killed | the reply | |

### Rebuttal

None: no finding was rejected.

## Sources

All read on 2026-12-22: the review; the design; ADR 0014; TLP 1.10.2; Linux v6.18.68 by
`gh api`; the log of `VM (slices)`, run 50929463946; `task`, nix-unit 2.35.1.
