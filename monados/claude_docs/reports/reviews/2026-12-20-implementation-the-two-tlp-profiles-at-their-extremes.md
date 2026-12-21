<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the two TLP profiles at their extremes, 2026-12-20

- Skill: /implementa
- Commit read: `4885269`, `main`, with increment 1 merged. Not part of this change:
  `hosts/vader/host.nix`, `claude_docs/topics/ci/renovate.md`, the deleted `.gitkeep` of
  `claude_docs/reports/`, `../armorer/`.

## Agreed

- `claude_docs/reports/designs/2026-12-19-the-two-tlp-profiles-at-their-extremes-2.md`,
  increment 2, "The tests of today", with the corrections of its third review, findings 1
  and 4, and the rule of `claude_docs/code/tests.md` on the kind of machine. Its last review
  says "ready".
- Level: full, the level of the design; `/revisiona` next.

## Points

No behaviour changes; every point is a two-way door.

| Point | Files | Proof |
| --- | --- | --- |
| The whole of TLP's settings, as the literals `everywhere`, `laptop`, `desktop`, on a real Intel laptop, a real AMD desktop with hibernation, and a virtual desktop with Intel | `modules/power/tests.nix` | red under a value changed, deleted or moved to another suffix, the keys of the cards only with a battery, the profile off a virtual machine, `profiles.nix` not imported, and M1, M3, M4 below |
| Each key of the desktop looked up, as a whole name, in TLP's pinned source, `rename.conf` included (ADR 0017) | `modules/power/tests.nix` | red under a key TLP does not know, written in the code and in the literal, which the literals miss |
| The description of `enable`: "the two power profiles of the machine" | `modules/power/options.nix`, `docs/options.md` | the docs task wrote the page |
| The machine `q35` of the VM test, for increment 4 | `modules/power/vm-test/machines.nix` | the fast checks evaluate it |
| Docs | `power.md`, `tests.md`, ADR 0017's `Details:` | budgets kept: `power.md` 1121 of 1150, `tests.md` 785 |

## Mutation trial

| # | Fault in `profiles.nix` | Result |
| --- | --- | --- |
| M1 | the boost only without an AMD processor | survived; accepted: the desktop now has one, red |
| M2 | the keys of `radeon` only with an AMD card | killed |
| M3 | `TLP_PROFILE_DEFAULT` `SAV` with hibernation | survived; accepted: the desktop hibernates, red |
| M4 | `balanced` on mains on a laptop by its form | survived; accepted: both machines give their form, red |
| M5 | a key renamed to one TLP does not know | killed, the lookup among them |
| M6 | a value moved to `_ON_BAL` | killed |

## Surface

None: tests and docs.

## Rollout

Nothing reaches a machine: the system of each host is the same.

## Checks

- On a copy of `4885269` with the change: the fast checks exit 0; the unit tests exit 0,
  nix-unit 104/104.
- Only CI runs `test:slice` on the machine `q35`, after the merge.

## Verified

- Each fault above, rerun on the final tests. Not verified: `test:slice` on `q35`, left to
  CI.

## Way back

Revert the commit; no machine changes.

## Independent critique

- Level: full. The critics of `/revisiona` read it next.
- Count M: 6 mutants: 3 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 84483 tokens, 7 minutes.

### Brief

```text
You run a mutation trial on a change not yet committed in a NixOS flake. You change nothing in the working tree at `/home/andreaaazo/Dev/monad`; you work only in your own scratch copies under `/home/andreaaazo/.claude/jobs/856d26e7/tmp/mut-inc2/`.

Read first: `/home/andreaaazo/Dev/monad/monados/CLAUDE.md` and "Subagents" of `/home/andreaaazo/Dev/monad/monados/claude_docs/critique.md`.

## The change

In `monados/` (commit `4885269` plus changes not committed): `modules/power/tests.nix` now holds the whole of `services.tlp.settings` word for word, as literals `everywhere`, `laptop` and `desktop`, on a real laptop, a real desktop and a virtual desktop with an Intel processor and card (`testHoldsALaptop`, `testHoldsADesktop`, `testHoldsAVirtualDesktopWithIntel`), and looks each key of a desktop up, as a whole name, in the pinned source of TLP (`testWritesOnlyTheKeysThatTlpReads`). The code under test is `modules/power/profiles.nix`, unchanged. Read with `git -C /home/andreaaazo/Dev/monad diff -- monados/modules/power` and `cat` of `monados/modules/power/profiles.nix` and `monados/tests/default.nix`.

## The task

1. A committed scratch copy, since the flake reads `git+file:`: `git clone --quiet /home/andreaaazo/Dev/monad <copy>`; copy in `monados/modules/power/tests.nix`, `monados/modules/power/options.nix`, `monados/modules/power/vm-test/machines.nix` and `monados/docs/options.md` from the working tree; `git -C <copy> add -A`.
2. Four to six small faults in `modules/power/profiles.nix` (or in what it reads), each in its own copy: plausible later edits that change what a real machine gets from TLP, or write a key TLP does not read, while looking harmless. Favour conditions on facts the three machines of the tests may not vary (a processor maker, an AMD card, a role setting, hibernation, the kind of machine read on the report), a key renamed to one TLP does not know, and a value moved from `_ON_SAV` to another suffix.
3. For each, run `cd <copy>; export MISE_TRUSTED_CONFIG_PATHS="$PWD"; /nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake "git+file://$PWD?dir=monados#lib.tests"` (about 40 s; `git add -A` after each edit). First on the unchanged copy: it must say 104/104.
4. Return a table: each fault (the exact edit, why plausible), the result (the tests that failed and the count, or "survived"), and for each survivor which machines lose the setting and whether the host `vader` (`hosts/vader/facter.json`, `host.nix`) would show it in a VM test.

By words: no `WebFetch`, no long test, no build of a system, nothing written in `/home/andreaaazo/Dev/monad`. At most 400 words in your reply.
```

### Reply

````text
The unit tests catch the 3 faults that rename or move a key, but miss the 3 that hinge on a fact the test machines never vary. The unchanged copy passed 104/104 with nix-unit. I ran each fault in its own copy under `/home/andreaaazo/.claude/jobs/856d26e7/tmp/mut-inc2/f1..f6`, and nothing was written in `/home/andreaaazo/Dev/monad`.

| # | Edit in `profiles.nix` | Why it looks plausible | Result |
|---|---|---|---|
| F1 | `CPU_BOOST_ON_AC/SAV` moved into `// lib.optionalAttrs (!amdProcessor)`, true when any report CPU has `vendor_name or "" == "AuthenticAMD"` | "amd-pstate handles boost itself" | **survived** (104/104) |
| F2 | `RADEON_DPM_PERF_LEVEL_*` only when the report lists a `1002` card | "radeon keys only with a radeon card" | killed by `testHoldsAVirtualDesktopWithIntel` (1) |
| F3 | `TLP_PROFILE_DEFAULT = if cfg.hibernation then "SAV" else "PRF"`, with a new `monad.power.hibernation` that the role passes | "if TLP finds no power source after a resume, start saving" | **survived** (104/104) |
| F4 | `PLATFORM_PROFILE_ON_AC = if laptop then "balanced" else "performance"`, `laptop` read from the report's `form_factor == "laptop"` | "quieter fans on a laptop on mains" | **survived** (104/104) |
| F5 | `RADEON_DPM_PERF_LEVEL_ON_*` renamed `AMDGPU_DPM_PERF_LEVEL_ON_*` | named after the driver | killed: Laptop, Desktop, VirtualDesktop, WritesOnlyTheKeys (4) |
| F6 | `CPU_ENERGY_PERF_POLICY_ON_SAV` moved to `_ON_BAL` | "the balanced suffix" | killed: same 4 |

I checked each survivor by evaluation, not just by reasoning:

- **F1:** every machine with an AMD processor loses both boost keys. Since `TLP_DISABLE_DEFAULTS = 1`, nothing sets boost, so laptops keep it on battery. `vader`'s report says `AuthenticAMD` (a QEMU CPU), and evaluating it shows no `CPU_BOOST_*`.
- **F3:** every machine with `hibernation = true` gets `SAV` as its default profile. On a desktop that is power-saver for good, because `TLP_AUTO_SWITCH = 0` means "never switch, use TLP_PROFILE_DEFAULT" (`tlp.conf.in` line 89). `vader` evaluates to `TLP_PROFILE_DEFAULT = "SAV"`.
- **F4:** every real laptop gets `balanced` on mains. With `vader`'s report set to `"laptop"` in a scratch copy it evaluates to `"balanced"`. `vader` itself says `desktop`, so it is unaffected.

**Would a VM test show them?** No for all three.
- The host VM test (`core/vm-test/steps.py`) reads no TLP setting or profile. It only checks that the system runs with no failed units, and these values still let `tlp.service` start. Under QEMU there is also no boost to change.
- The power slice VM test has no facter report and sets `hibernation = false` (in F3). It only checks the AC/SAV switch.

**Tests that would kill them:**
- F1: give the real desktop of `tests.nix` `vendor_name = "AuthenticAMD"`. Its card is already AMD.
- F3: a desktop with `hibernation = true`, as `vader` has, expecting `desktop`.
- F4: give the real laptop's report `hardware.system.form_factor = "laptop"` and the desktop's `"desktop"`, as `nixos-facter` writes them.

All three test machines lack `form_factor`, an AMD `vendor_name` and hibernation, so the whole-settings literals pin only what those three reports hold.
````

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1, M3, M4 | Accepted, killed by the new fixtures | rerun: 103/104 each | |
| M2, M5, M6 | Killed | the tests named in the reply | |

### Rebuttal

None.

## Sources

All read on 2026-12-20: the design and its third review; `HEAD` at `4885269`; the trial of the
design; `task`, nix-unit 2.35.1.
