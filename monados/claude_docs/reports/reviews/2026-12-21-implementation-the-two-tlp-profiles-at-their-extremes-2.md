<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the two TLP profiles at their extremes 2, 2026-12-21

- Skill: /implementa
- Commit read: `42faae0`, `main`, in the worktree `tlp-pcie-links`.

## Agreed

- `claude_docs/reports/designs/2026-12-19-the-two-tlp-profiles-at-their-extremes-2.md`,
  increment 4, "PCIe links", its choice 2 (ADR 0014); its third review says "ready".
- Level: full, the level of the design; `/revisiona` next.

## Points

Two-way doors: two keys of TLP, written at its next start, gone with a revert.

| Point | Files | Proof |
| --- | --- | --- |
| `PCIE_ASPM_ON_AC = "performance"`, `_ON_SAV = "default"`, a group after the cards | `modules/power/profiles.nix` | each machine red, 115/123, with the keys removed, `_ON_AC` dropped, `powersave` for `default`, `_ON_BAT` for `_ON_SAV` |
| The two rows in `everywhere`; from the trial, the old laptop on an HDD, with a Pascal card and a Realtek controller | `modules/power/tests.nix` | the lookup finds both in TLP's source: 123/123 |
| The policy after each profile: `[performance]`, `[default]`, `[performance]` | `modules/power/vm-test/steps.py` | CI only, `test:slice`; red: `links` times out on its `grep` |
| The links, the firmware that keeps ASPM, `balanced`, the suspension, not measured, the revert | `power.md`, `modules.md` | 1245 of 1250, 926 of 1000 |

- Verified again: TLP 1.10.2 writes `_ON_AC`, `_ON_SAV`, nothing for `balanced`, and
  `default` before a suspension (`05-tlp-func-pm:127-160`); `tlp-stat -e` marks the firmware
  that keeps ASPM (`tlp-stat.in:899-912`).
- Linux 6.18.68: the firmware's refusal (`pci_root.c:601-618`); a wake from L1 up to 64 µs
  (`aspm.c:494-503`).
- ADR 0014 keeps "once implemented": the devices, increment 6, are its other half.

## Mutation trial

| # | Fault | Result |
| --- | --- | --- |
| F1 | `powersave` for `default` | killed, 115/123 |
| F2 | `_ON_AC` renamed `_ON_PRF` | killed, 114/123 |
| F3 | the keys off on a Hyper-V guest | survived; rejected: a guest has no physical links |
| F4 | the keys only on an NVMe or SSD system disk | survived; accepted: the old laptop on an HDD, red |
| F5 | `performance` on battery with a pre-Turing NVIDIA card | survived; accepted: a Pascal card in the old laptop, red |
| F6 | `performance` on battery with a Realtek network controller | survived; accepted: an RTL8111 in the old laptop, red |

- Rerun on the final tests: F1, F2 red; F4, its guarded form, F5 and F6 red, 122/123.

## Surface

None: TLP, already root, writes one more file of `sysfs`.

## Rollout

- With the next move of `stable` and `nh os switch`: TLP restarts when its file changes
  (`restartTriggers`, `tlp.nix`), so the policy applies at once.
- `sudo tlp-stat -e`, its first lines: `[performance]` on mains, `[default]` on battery;
  "(using BIOS preferences)" means the firmware keeps ASPM, and the links stay as it left them.
- Back if on mains the policy is `[default]` with no such note.

## Checks

- In the worktree, on `42faae0` with the work: the fast checks exit 0; the unit tests exit
  0, nix-unit 123/123.
- Only CI runs `test:slice` on `q35`, after the merge: the job `VM (slices)`.

## Verified

- Each proof above, but the VM step. Not verified: the write on a real machine (ADR 0008).

## Way back

Revert the commit; TLP restarts and writes nothing, so the policy stays until the next start.

## Independent critique

- Level: full. The critics of `/revisiona` read it next.
- Count M: 6 mutants: 3 accepted, 1 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 110233 tokens, 9 minutes.

### Brief

```text
You run a mutation trial on a change not yet committed in a NixOS flake. You change nothing in the worktree at `/home/andreaaazo/Dev/monad/.claude/worktrees/tlp-pcie-links` or anywhere under `/home/andreaaazo/Dev/monad`; you work only in your own scratch copies under `/home/andreaaazo/.claude/jobs/856d26e7/tmp/mut-inc4/`.

Read first: `/home/andreaaazo/Dev/monad/.claude/worktrees/tlp-pcie-links/monados/CLAUDE.md` and "Subagents" of `monados/claude_docs/critique.md` there.

## The change

`modules/power/profiles.nix` gains `PCIE_ASPM_ON_AC = "performance"` and `PCIE_ASPM_ON_SAV = "default"` on every machine: the policy of PCIe Active State Power Management, written by TLP into `/sys/module/pcie_aspm/parameters/policy`.

`modules/power/tests.nix` holds them in the literal `everywhere`. It holds what the power slice writes, word for word, on eight machines (ADR 0032, `monados/claude_docs/decisions/0032-*.md`), and looks each key up in TLP's pinned source. `modules/power/vm-test/steps.py` reads the policy after each profile, in a virtual machine that only CI runs.

The work is staged in the worktree. Read it with `git -C /home/andreaaazo/Dev/monad/.claude/worktrees/tlp-pcie-links diff --cached`.

## The task

1. A committed scratch copy, since the flake reads `git+file:`:
   - `git clone --quiet /home/andreaaazo/Dev/monad/.claude/worktrees/tlp-pcie-links <copy>`;
   - copy in `monados/modules/power/profiles.nix` and `monados/modules/power/tests.nix` from the worktree;
   - `git -C <copy> add -A`.
2. Four to six small faults on the two new keys, each in its own copy. Each should be a plausible later edit that changes what a machine a deployment can have gets, while looking harmless. Favour:
   - a condition on a fact of the machine (battery, virtual or not, maker, the disks, the role's settings);
   - a value or a suffix moved;
   - the keys moved where TLP does not read them, or under a lower priority.
3. Run each with `cd <copy>; export MISE_TRUSTED_CONFIG_PATHS="$PWD"; /nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake "git+file://$PWD?dir=monados#lib.tests"`. It takes about 40 s; run `git add -A` after each edit. Run the unchanged copy first: it must say 123/123.
4. Return a table: each fault (the exact edit, why it is plausible) and its result (the tests that failed and the count, or "survived"). For each survivor, say:
   - which machines lose the setting;
   - whether such a machine is one a deployment can have;
   - whether any job of CI would show it, the VM step of `steps.py` included, which runs on a virtual machine with a battery and no hardware report.

By words: no `WebFetch`, no long test, no build of a system, nothing written under `/home/andreaaazo/Dev/monad`. At most 400 words in your reply.
```

### Reply

````text
Two of the six faults failed the unit tests and four survived them. Three of the survivors pass every CI job, the VM step included. The unchanged copy gave 123/123. I used nix-unit 2.35.1 in copies under `/home/andreaaazo/.claude/jobs/856d26e7/tmp/mut-inc4/` and wrote nothing under `/home/andreaaazo/Dev/monad`. Every fault is an edit to `profiles.nix`.

| # | Fault | Why plausible | Result |
|---|---|---|---|
| 1 | `PCIE_ASPM_ON_SAV = "powersave"` | `default` leaves the firmware's policy | 8 failed, all `testHolds*` (115/123) |
| 2 | `PCIE_ASPM_ON_AC` renamed `PCIE_ASPM_ON_PRF` | TLP 1.11's name, which the doc mentions | 9 failed: the 8 `testHolds*` and `testWritesOnlyTheKeysThatTlpReads` (114/123) |
| 3 | both keys under `lib.optionalAttrs (!config.hardware.facter.detected.virtualisation.hyperv.enable)` | a Hyper-V guest has no PCIe links | survived |
| 4 | both keys under `lib.optionalAttrs (lib.elem config.monad.disks.main.type [ "nvme" "ssd" ])` | the firmware of an old HDD machine keeps ASPM | survived the unit tests |
| 5 | `PCIE_ASPM_ON_SAV = if oldNvidia then "performance" else "default"`; `oldNvidia` = a report card `10de` below `1e02` | nouveau drops the link of a pre-Turing card | survived |
| 6 | as 5, with `realtek` = a report `network_controller` of vendor `10ec` | rtw88 Wi-Fi drops off the bus with ASPM | survived |

**Survivors**
- **3:** Hyper-V guests lose both keys. Such a guest is deployable, since any report passes the schema, but the loss changes little: a guest has no physical links. No CI job sees it, because the VM step runs on QEMU.
- **4:** A workstation whose system disk is `hdd` loses both keys, and the schema's enum allows `hdd`. No unit-test machine has one.
  - CI does catch this version, as an evaluation error. The VM node enables no disks, so evaluating `packages.x86_64-linux.test-slice.drvPath` fails with "`nodes.monados.monad.disks.main` was accessed but has no value defined".
  - I expect the fast checks' `nix flake check --no-build` to hit the same error, but I did not run it.
  - Guarded with `config.monad.disks.enable ->`, the VM node gets both keys (evaluated) and no job sees the fault.
- **5:** Machines with a pre-Turing NVIDIA card (GTX 10xx and older) get `performance` on battery. They are deployable. No job sees it: aLaptop's NVIDIA card is exactly `1e02`, so `<=` would fail a test but `<` does not, and the VM has no report.
- **6:** Every machine with a Realtek network controller, Ethernet RTL8111/8125 included, gets `performance` on battery. Such machines are common. No job sees it: the test reports hold only the CPU, cards, memory, form factor and virtualisation, and the VM has no report. I evaluated the VM machine under 3, guarded 4, 5 and 6: it gets `performance`/`default` every time.

**The pattern:** `everywhere` is the same on all eight machines, so a condition on any single fact they vary fails a test. A condition on a report section they do not carry, or on a role value none of them has, passes every job. That covers network controllers, other hypervisors, older NVIDIA cards and an `hdd` system disk.

**Tests that would kill these:** a laptop whose report holds a pre-Turing NVIDIA card and a Realtek controller (kills 5 and 6), and a machine with `main.type = "hdd"` (kills 4).
````

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| F4, F5, F6 | Accepted, killed by the old laptop's hardware | rerun: 122/123 | a section of the report no machine carried, the network |
| F3 | Rejected | ADR 0032: KVM and VirtualBox; a guest's links are virtual | |
| F1, F2 | Killed | the reply | |

### Rebuttal

None.

## Sources

All read on 2026-12-21: the design; ADR 0014; `42faae0`; TLP 1.10.2; Linux v6.18.68 by
`gh api` on `gregkh/linux`; `task`, nix-unit 2.35.1.
