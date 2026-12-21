<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of changes 3, 2026-12-20

- Skill: /implementa
- Commit read: `4885269`, `main`, with increment 2, "The tests of today". Not part of it:
  `hosts/vader/host.nix`, `claude_docs/topics/ci/renovate.md`, the deleted `.gitkeep` of
  `claude_docs/reports/`, `../armorer/`, and what other sessions write on secure boot and
  secrets: `README.md`, `.claude/`, `boot.md`, `keyboard.md`, `skills.md`, the register,
  ADRs 0024 to 0029, their designs, specs and reviews.

## Agreed

- `claude_docs/reports/reviews/2026-12-20-changes-3.md`, findings 1 to 7; 8 is for
  `/consegna`. Level: full, as the review; `/revisiona` next.

## Points

Two-way doors: tests and docs; no machine changes.

| # | Done | Files | Proof |
| --- | --- | --- | --- |
| 1 | yes: the laptop Intel with `hwp`, cards Intel and AMD; the desktop AMD with `cppc` | `modules/power/tests.nix` | the boost off with `cppc`: desktop red; Intel's keys only with one card: laptop red |
| 2 | yes: "findings 1, 5 to 9 and 11" | `power.md` | the review |
| 3 | yes: two real machines that differ in each fact a condition could read | `power.md` | the review |
| 4 | yes: `aVirtualDesktop`, with no arguments | `modules/power/tests.nix` | 104/104 |
| 5 | yes: `card` in the arguments | `tests/default.nix`, `modules/graphics/tests.nix`, `tests.md` | a broken `card`: two graphics tests red |
| 6 | yes: `power.md`, the limit in `tests.md` | ADR 0017 | the review |
| 7 | yes: "on `q35` as `task run`" | `power.md` | the review |
| trial | yes: a laptop with AMD; TLP on and the registers closed held on each machine, their own test folded in | `modules/power/tests.nix`, `power.md` | N1, N2, N3, N5 red |

- Budgets, counted whole: `power.md` 1125 of 1150, `tests.md` 800 of 800, ADR 0017 499.

## Mutation trial

| # | Fault in `profiles.nix` | Result |
| --- | --- | --- |
| N1 | TLP only with a battery | survived; accepted: each machine holds TLP on; the desktops red |
| N2 | the boost on battery with AMD | survived; accepted: a laptop with AMD, red |
| N3 | the registers closed only without a battery | survived; accepted: each machine holds them; the laptops red |
| N4 | the switch only with the form `laptop` | survived; rejected: `test:slice`, whose machine has a battery and no report, never reaches `power-saver/SAV` |
| N5 | `balance_power` on battery with the audio `fast` | survived; accepted: the desktop and the laptop with AMD, red |
| N6 | the settings under `mkDefault` | killed, 100/104 |

- N4 is inferred from `vm-test/machines.nix:15-17` and `steps.py:13`, not run.
- Rerun on the final tests: m1, m2 of the review, M1, M3, M4 of the first trial: red.

## Surface

None.

## Rollout

Nothing reaches a machine: the system of each host is the same.

## Checks

- On a committed copy of `4885269` with the change: the fast checks exit 0; the unit tests
  exit 0, nix-unit 104/104.
- Only CI runs `test:slice` on `q35`, after the merge.

## Verified

- Each proof above, on the final copy. Not verified: `test:slice` on `q35`, and N4 in it,
  left to CI.

## Way back

Revert the commit; no machine changes.

## Independent critique

- Level: full. The critics of `/revisiona` read it next.
- Count M: 6 mutants: 4 accepted, 1 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 106214 tokens, 15 minutes.

### Brief

```text
You run a mutation trial on a change not yet committed in a NixOS flake. You change nothing in the working tree at `/home/andreaaazo/Dev/monad`; you work only in your own scratch copies under `/home/andreaaazo/.claude/jobs/856d26e7/tmp/mut-inc2b/`.

Read first: `/home/andreaaazo/Dev/monad/monados/CLAUDE.md` and "Subagents" of `/home/andreaaazo/Dev/monad/monados/claude_docs/critique.md`.

## The change

In `monados/`, commit `4885269` plus changes not committed, `modules/power/tests.nix` holds the whole of `services.tlp.settings` word for word, as the literals `everywhere`, `laptop` and `desktop`. It checks them on three machines:
- `aLaptop`: real, with a battery, an Intel processor with `hwp`, an Intel and an AMD card, form `laptop`, no hibernation;
- `aDesktop`: real, no battery, an AMD processor with `cppc`, an AMD card, form `desktop`, hibernation;
- `aVirtualDesktop`: `kvm`, an Intel processor and card.

It also looks each key of the desktop up, as a whole name, in the pinned source of TLP. The shared helper `card` moved from `modules/graphics/tests.nix` into the arguments of `tests/default.nix`. The code under test is `modules/power/profiles.nix`, unchanged.

A committed copy of the whole change is at `/home/andreaaazo/.claude/jobs/856d26e7/tmp/inc2/final2`. Clone it for each fault: `git clone --quiet /home/andreaaazo/.claude/jobs/856d26e7/tmp/inc2/final2 <copy>`. Read `monados/modules/power/tests.nix`, `monados/modules/power/profiles.nix` and `monados/tests/default.nix` there.

## Already tried; do not repeat

These faults are already tried, and the change kills each one:
- boost only without an AMD processor, or without `cppc`;
- `TLP_PROFILE_DEFAULT` `SAV` with hibernation;
- `balanced` on mains by the form `laptop`;
- the keys of `radeon` only with an AMD card;
- the keys of Intel cards only with one card;
- a key renamed to one TLP does not know;
- a value moved to `_ON_BAL`;
- a value changed or deleted, or `_ON_SAV` moved to `_ON_BAT`;
- `profiles.nix` not imported.

## The task

1. Four to six new small faults in `modules/power/profiles.nix`, or in what it reads, each in its own copy. Each should be a plausible later edit that changes what a real machine gets from TLP while looking harmless. Favour:
   - conditions on facts the three machines may still not vary, or vary together (for example the role, the number of processors, the memory, a crossed pair of facts);
   - an order of merges that lets one value hide another.
2. Run each with `cd <copy>; export MISE_TRUSTED_CONFIG_PATHS="$PWD"; /nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake "git+file://$PWD?dir=monados#lib.tests"`. It takes about 40 s; run `git add -A` after each edit. Run the unchanged copy first: it must say 104/104.
3. Return a table: each fault (the exact edit, why it is plausible) and its result (the tests that failed and the count, or "survived"). For each survivor, say which real machines lose the setting, and whether any job of CI would show it.

By words: no `WebFetch`, no long test, no build of a system, nothing written in `/home/andreaaazo/Dev/monad`. At most 400 words in your reply.
```

### Reply

````text
Five of the six faults survived the change's tests (104/104). The sixth was killed. Each fault is one edit to `modules/power/profiles.nix`, in its own clone under `/home/andreaaazo/.claude/jobs/856d26e7/tmp/mut-inc2b/` (`f1`…`f6`). The unchanged copy gave 104/104. Nothing in `/home/andreaaazo/Dev/monad` was touched.

| # | Edit | Why it looks harmless | Result |
|---|---|---|---|
| 1 | `enable = true;` → `enable = cfg.battery;` | "TLP only matters with a battery" | survived |
| 2 | `CPU_BOOST_ON_SAV = if cfg.battery && amdCpu then 1 else 0;` (`amdCpu` = any facter CPU is `AuthenticAMD`) | "amd-pstate EPP already holds SAV back" | survived |
| 3 | msr: `lib.mkIf (!cfg.battery) (lib.mkForce false)` | "on laptops TLP sets EPB through the MSRs" | survived |
| 4 | `TLP_AUTO_SWITCH = if cfg.battery && (…system.form_factor or null) == "laptop" then 1 else 0;` | "only real laptops switch" | survived |
| 5 | `CPU_ENERGY_PERF_POLICY_ON_SAV = if audio.enable && audio.mode == "fast" then "balance_power" else "power";` | "low-latency audio crackles at EPP power" | survived |
| 6 | `settings = lib.mkDefault { … }` | "lets a host override it" | killed, 101/104: the three `testHolds*` fail. nixpkgs' `tlp.nix` defines `settings` at normal priority, so the whole set drops to `{}` |

**Who loses what in each survivor, and whether CI sees it:**
1. Every machine without a battery loses TLP entirely, `vader` included. The settings still evaluate, so the tests comparing them pass. CI: nothing catches it. The power slice VM has `battery = true`, and the host test never looks at TLP.
2. AMD laptops keep boost on battery. `vader` is not affected. CI: nothing.
3. Every laptop gets `msr` back, because TLP's own `true` now wins. CI: nothing.
4. A machine with a battery whose report has no `laptop` form never switches to SAV. libhd 26.0 holds only the strings `laptop` and `desktop`. CI: the power slice test should catch it. Its machine has a battery and no report, so it should time out waiting for `power-saver/SAV`. I worked that out from the code; I did not run the test.
5. Laptops with audio `fast` lose EPP `power` on battery. `vader` gets the changed key but never uses SAV. CI: nothing.

**Tests that kill the survivors.** I added three tests to a clean copy, where they pass (107/107), and to each survivor's copy, where each survivor fails one (106/107):
- `testRunsTlpWithoutABattery`: `(machine { host = workstation { battery = false; }; }).config.services.tlp.enable` is `true`. It kills 1.
- `testHoldsAnAmdLaptopThatHibernates`: AMD CPU with `cppc`, the `amd` card, `workstation { battery = true; hibernation = true; audio = "fast"; }`, `virtualisation = "none"` and no form factor; its settings must equal `laptop`. It kills 2, 4 and 5.
- `testKeepsTheRegistersOfTheProcessorClosedWithABattery`: `msr.enable` with `battery = true` is `false`. It kills 3.

**The common gap:** the three machines change the battery, the form factor, the CPU vendor and hibernation together, and always keep the role settings of the example host. The tests also read `settings` but never `services.tlp.enable`. I found no plausible fault on the memory or the number of processors, because no TLP key here depends on them.

Logs are in the same folder: `f*.log` for the faults, `k-*.log` for the runs with the new tests.
````

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| N1, N3 | Accepted, killed: each machine holds TLP on and the registers closed | rerun: red | the tests read `settings` and missed what sits beside it |
| N2, N5 | Accepted, killed by the laptop with AMD | rerun: red | |
| N4 | Rejected: `test:slice` sees it | `vm-test/machines.nix:15-17`, `steps.py:13` | |
| N6 | Killed | the reply | |

### Rebuttal

None.

## Sources

All read on 2026-12-20: the review; `HEAD` at `4885269`; `task`, nix-unit 2.35.1.
