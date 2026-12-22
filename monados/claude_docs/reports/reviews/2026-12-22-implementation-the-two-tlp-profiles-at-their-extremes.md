<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the two TLP profiles at their extremes, 2026-12-22

- Skill: /implementa
- Commit read: `83a50f1`, `main`, in the worktree `tlp-pci-devices`.

## Agreed

- `claude_docs/reports/designs/2026-12-19-the-two-tlp-profiles-at-their-extremes-2.md`,
  increment 6, "PCI devices", its choice 2 (ADR 0014), with findings 6, 8, 9 and 11 of its
  third review, which says "ready". Level: full, the level of the design; `/revisiona` next.

## Points

Two-way doors: three keys of TLP, written at its next start, gone with a revert.

| Point | Files | Proof |
| --- | --- | --- |
| `RUNTIME_PM_ON_AC = "on"`, `_ON_BAT = "auto"`, and thirteen drivers left alone, `xhci-pci-renesas` among them (finding 6) | `modules/power/pci.nix`, `default.nix` | the faults below |
| The three rows in `everywhere`; from the trial, a tenth machine, a Wi-Fi, a sound, `powertop` off | `modules/power/tests.nix` | 150/150; red, not imported 140, only with a battery 144, a driver out 140, `on` for `auto` 140, `_ON_SAV` 139 |
| The `virtio-pci` devices go `auto`, then `on`; a sound card of the list stays `on` | `modules/power/vm-test/` | CI only; its command tried on made-up devices: red with one wrong and with none |
| The list and its reasons, `balanced`, not measured, the first card, the revert | `power.md` | 1556 of 1600 words |
| The sound that follows the profile; what follows the charger (finding 11); the slice's row; ADR 0014, now whole | `audio.md`, `roles.md`, `modules.md`, ADR 0014 | the counts |

- Beyond the design: the step fails when `tlp start` finds TLP locked, which exits 0
  (`echo_tlp_locked`), or the sound card could be read before TLP wrote.
- The name of each driver, verified on Linux 6.18.68; `nvidia` on its open modules,
  620.85.02 (`nv-pci.c`).
- Found, no fault: TLP reads the list in PCI domain `0000` alone, so a port behind Intel's
  VMD follows the profile; no card sits there (inferred).

## Mutation trial

| # | Fault | Result |
| --- | --- | --- |
| M1 | a card's functions out of the list where every card is NVIDIA | survived; accepted: a desktop with an NVIDIA card alone, red, 149/150 |
| M2 | the list under `mkDefault`, and the Wi-Fi slice that sets its own | survived; accepted: a MediaTek Wi-Fi in the laptop with AMD, red, 149/150 |
| M3 | the drivers of the report's sound added to the list | survived; accepted: AMD's sound in that laptop, red, 149/150 |
| M4 | the list as one string | killed, 140/150 |
| M5 | the card drivers read from the report | killed, 140/150 |
| M6 | `powertop` on with a battery | survived; accepted: each machine holds it off, red, 146/150 |

- M2 is the worst: the cards held awake on mains, against ADR 0004, with no job of CI red.
- The counts are of the final tests.

## Surface

None: TLP, already root, writes one more file of `sysfs` for each device.

## Rollout

- With the next move of `stable` and `nh os switch`: TLP restarts when its file changes
  (`restartTriggers`, `tlp.nix`), so the devices follow at once.
- Before the switch, with a card: read it as below.
- After, in both profiles, `sudo tlp-stat -e`: `on` on mains and `auto` on battery, but for
  the drivers of the list.
- Of a discrete card, on mains, every function must read `auto` (finding 8):

```sh
for f in $(grep --files-with-matches '^0x03' /sys/bus/pci/devices/*/class); do
  d=${f%/class}
  grep . "${d%.*}".*/power/{control,runtime_status}
done
```

- Back if a device is lost on battery, or a card `suspended` before the switch is `active`
  after it (finding 9); `active` alone is no fault, as NVIDIA on a desktop.
- No machine gets this until monadOS is green on `main`, issue #157.

## Checks

- In the worktree, on `83a50f1` with the work: the fast checks exit 0; the unit tests exit
  0, nix-unit 150/150.
- `vader`'s `tlp.conf` gains the three lines, the list as one quoted string, and nothing
  else.
- Only CI runs the steps of the devices, `test:slice`, after the merge: the job `VM
  (slices)`; their red is a `test` that times out after 30 seconds.

## Verified

- Each proof above, but the VM step. Not verified: a real card, or a device that sleeps
  badly (ADR 0008); what the sleep saves, marked not measured.

## Way back

Revert the commit; TLP restarts and writes nothing, so each device stays as it was until the
next start.

## Independent critique

- Level: full. The critics of `/revisiona` read it next.
- Count M: 6 mutants: 4 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 150738 tokens, 11 minutes.

### Brief

```text
You run a mutation trial on a change not yet committed in a NixOS flake. You change nothing in the worktree at `/home/andreaaazo/Dev/monad/.claude/worktrees/tlp-pci-devices` or anywhere under `/home/andreaaazo/Dev/monad`; you work only in your own scratch copies under `/home/andreaaazo/.claude/jobs/856d26e7/tmp/mut-inc6/`.

Read first: `/home/andreaaazo/Dev/monad/.claude/worktrees/tlp-pci-devices/monados/CLAUDE.md` and "Subagents" of `monados/claude_docs/critique.md` there.

## The change

`modules/power/pci.nix`, new, gives TLP three keys on every machine: `RUNTIME_PM_ON_AC = "on"`, `RUNTIME_PM_ON_BAT = "auto"`, and `RUNTIME_PM_DRIVER_DENYLIST`, the thirteen drivers TLP leaves alone. On mains every PCI device stays awake; on battery an idle one may sleep; the graphics cards, their functions and the PCIe ports are left to their drivers. `modules/power/default.nix` imports it.

`modules/power/tests.nix` holds, on nine machines, what the power slice writes, word for word, these keys included, and looks each key up in TLP's pinned source. The machines follow the owner's ADR 0032 (`monados/claude_docs/decisions/0032-*.md`): representative machines, realistic hardware, never the full product.

`modules/power/vm-test/` reads the devices of a virtual machine after each move of a test charger, in a test only CI runs.

## Already tried; do not repeat

Each of these turns the tests red: `pci.nix` not imported; its keys only with a battery; `snd_hda_intel` or `pcieport` taken out of the list; `_ON_BAT` renamed `_ON_SAV`; `on` for `auto`; a second module that adds a driver to the list.

## The task

1. A scratch copy, since the flake reads `git+file:`. The worktree's work is staged, not committed, so a clone alone does not hold it:
   - `git clone --quiet /home/andreaaazo/Dev/monad/.claude/worktrees/tlp-pci-devices <copy>`;
   - `git -C <copy> apply /home/andreaaazo/.claude/jobs/856d26e7/tmp/inc6/work.patch`;
   - `git -C <copy> add -A`.
2. Four to six small faults in `modules/power/pci.nix` or in what it reads, each in its own copy. Each should be a plausible later edit that changes what a machine a deployment can have gets, while looking harmless. Favour:
   - a condition on a fact of the machine (its cards, disks, form, virtual or not, maker, the role's settings);
   - the list built from the cards of the report;
   - a list that changes order, or is written as one string;
   - a definition another module can drop.
3. Run each with `cd <copy>; export MISE_TRUSTED_CONFIG_PATHS="$PWD"; /nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake "git+file://$PWD?dir=monados#lib.tests"`. It takes about 40 s; run up to four at once, and `git add -A` after each edit. Run the unchanged copy first: it must say 149/149.
4. Return a table: each fault (the exact edit, why it is plausible) and its result (the tests that failed and the count, or "survived"). For each survivor, say:
   - which machines get something else, and whether what TLP does there really changes;
   - whether such a machine is one a deployment can have;
   - whether any job of CI would show it, the VM test included.

By words: no `WebFetch`, no long test, no build of a system, nothing written under `/home/andreaaazo/Dev/monad`. At most 400 words in your reply.
```

### Reply

````text
Four of six faults survive. The unchanged copy gave 149/149, and the worktree is untouched. Copies, logs: `/home/andreaaazo/.claude/jobs/856d26e7/tmp/mut-inc6/m1`-`m6`.

| # | Edit | Why plausible | Result |
| --- | --- | --- | --- |
| M1 | `subtractLists` drops `i2c-designware-pci`, `nvidia-gpu`, `snd_hda_intel` and both `xhci*` when every card is `10de` | "a lone card draws the screen, never sleeps" | **survived** |
| M2 | list under `mkDefault`; `network/wifi.nix` sets `[ "mt7921e" ]` with a `14c3` controller | Wi-Fi slice adds its driver | **survived** |
| M3 | `++` the drivers of `report.hardware.sound`, except `snd_hda_intel` | "all sound to its driver" | **survived** |
| M4 | list as one string | tidier | killed, 140/149: nine `testHolds*`. By its parser, TLP reads the same list |
| M5 | card drivers taken from the report's `driver_modules` | "only this machine's cards" | killed, 140/149: same nine; the test cards have no `driver_modules` |
| M6 | `powerManagement.powertop.enable = cfg.battery` in `pci.nix` | common laptop tip | **survived** |

**Survivors** (TLP and kernel effects are read from source, not run)

- **M1:** a machine with only NVIDIA cards, such as a desktop whose processor has no graphics.
  - On mains TLP writes `on` to its sound and USB controllers. `snd_hda_intel` defaults to `auto` (`intel.c:2383`), so it stops sleeping.
  - The effect is small.
- **M2:** any machine with MediaTek Wi-Fi, common on AMD laptops. This is the worst one.
  - The whole list becomes `[ "mt7921e" ]` (evaluated).
  - On mains TLP then holds the graphics cards, their functions and the PCIe ports `on`, against ADR 0004.
  - `mkDefault` alone changes nothing; you rejected that before.
- **M3:** laptops with SOF or `snd_pci_ps` sound.
  - Both drivers allow sleep themselves (`sof-pci-dev.c:181`, `pci-ps.c:671`), so sound sleeps on mains, against `audio.md:43`.
  - No test machine's report has a `sound` section, though nixos-facter writes one.
- **M6:** every laptop.
  - powertop can write `auto` to PCI devices at boot, with no order against `tlp.service`.
  - TLP never corrects the drivers on its list.

**CI**

- **M1-M3:** no job shows them. `vader` and `test-slice` evaluate to the same derivations as the base, and no other VM test or benchmark reads TLP.
- **M6:** only `VM (slices)` could. Its derivation changes, and `devices("snd_hda_intel", "on")` would probably fail. That is inferred, and it depends on powertop finishing before the check.

**Tests that kill them**

I added four tests to copies (`k-*`): the base gives 153/153, and each fault fails only its own, 152/153.

- **M1:** a desktop with `cards = [ nvidia ]`.
- **M2:** `network = [ (card "14c3" "0616") ]` on an AMD and NVIDIA laptop. `aLaptopWithAmd` has no network card, so it could take this one.
- **M3:** a laptop with `hardware.sound = [ { drivers = [ "snd_pci_ps" ]; } ]`. `real` needs a `sound` argument.
- **M6:** `powerManagement.powertop.enable` is `false`; it could join `slice`.

I would accept M2 and M3, which contradict written decisions. M1 is cheap to add. M6 can be left to the VM test only if you accept that its red is unproven.
````

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 | Accepted, killed: `aDesktopWithNvidiaAlone` | rerun: 149/150 | work: the commonest desktop for games was missing |
| M2, M3 | Accepted, killed: the laptop with AMD has its MT7922 and its `snd_pci_ps` | rerun: 149/150 each | work: a laptop's report lists its Wi-Fi and its sound |
| M6 | Accepted, killed: `powertop` held off | rerun: 146/150 | work: a second writer of `power/control` |
| M4, M5 | Killed | rerun | |

### Rebuttal

None.

## Sources

All read on 2026-12-22: the design and its third review; ADRs 0004, 0014, 0032; TLP 1.10.2;
Linux v6.18.68 by `gh api`, the drivers of the list and `drivers/pci/`; nixpkgs `23bf3288`,
`tlp.nix`; `task`, nix-unit 2.35.1.
