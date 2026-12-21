<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the two TLP profiles at their extremes, 2026-12-21

- Skill: /implementa
- Commit read: `8d6a0c9`, `main`, in the worktree `tlp-intel-min-perf`.

## Agreed

- `claude_docs/reports/designs/2026-12-19-the-two-tlp-profiles-at-their-extremes-2.md`,
  increment 3, "Intel", its choice 1 (ADR 0013); its third review says "ready".
- Level: full, the level of the design; `/revisiona` next.

## Points

Two-way doors: two keys of TLP, written at the next start of TLP, gone with a revert.

| Point | Files | Proof |
| --- | --- | --- |
| `CPU_MIN_PERF_ON_AC = 100`, `_ON_SAV = 0`, every machine, above `CPU_BOOST` | `modules/power/profiles.nix` | each machine red with the keys removed, `_ON_SAV` dropped, 20 for 0, `_ON_BAT` for `_ON_SAV` |
| The two rows in `everywhere`, in order; an old Intel laptop, from the trial | `modules/power/tests.nix` | the lookup finds both in TLP's source: 115/115 |
| The floor, its source, `tlp balanced`; eight machines; the open point of the governor alone | `power.md` | 1150 of 1150 words |

- Verified again: TLP 1.10.2 writes `_ON_AC` in `performance` and `_ON_SAV` in
  `power-saver`, and nothing for `balanced` (`10-tlp-func-cpu:358-372`); Linux 6.18.68
  raises 0 to the processor's lowest (`intel_pstate.c:1753-1754,3507`), and 100 is its top
  turbo (`intel_pstate.rst:455-458`).
- ADR 0013 keeps "once implemented": the governor, increment 7, is its other half.

## Mutation trial

| # | Fault | Result |
| --- | --- | --- |
| M1 | `_ON_SAV` moved to `_ON_BAT` | killed, 107/115 |
| M2 | the keys only on a physical Intel | killed, 110/115 |
| M3 | the keys only with `hwp`, or not on a physical Intel | survived; accepted: an old Intel laptop without `hwp`, red, 114/115 |
| M4 | the keys under `mkDefault` | survived; rejected: no machine gets another value |
| M5 | `_ON_SAV` only with a battery | killed, 111/115 |
| M6 | the keys in a drop-in TLP does not read | killed, 107/115 |

- Rerun on the final tests, each with the counts above.
- M3: `intel_pstate` runs on a Haswell without HWP (`intel_pstate.c:2716`).
- M4: a priority changes no machine's value; a second writer of the key would be the change
  to test, and its conflict is NixOS's, which a test of ours does not cover (`tests.md`).

## Surface

None: TLP, already root, writes one more file of `sysfs`.

## Rollout

- With the next move of `stable` and `nh os switch`: TLP restarts when its file changes
  (`restartTriggers`, `tlp.nix`), so the floor applies at once.
- On an Intel machine, `cat /sys/devices/system/cpu/intel_pstate/min_perf_pct`: 100 in
  `performance`, the processor's lowest in `power-saver`; no file elsewhere, `vader` too.
- Back if on battery it still reads 100.

## Checks

- In the worktree, on `8d6a0c9` with the work: the fast checks exit 0; the unit tests exit
  0, nix-unit 115/115.
- Nothing more for CI to show: no VM runs `intel_pstate`.

## Verified

- Each proof above. Not verified: the floor on a real Intel processor (ADR 0008), and its
  heat and power on a laptop with Dynamic Boost, open in the design.

## Way back

Revert the commit; TLP restarts and writes nothing, so the floor stays until the next start.

## Independent critique

- Level: full. The critics of `/revisiona` read it next.
- Count M: 6 mutants: 1 accepted, 1 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 104248 tokens, 9 minutes.

### Brief

```text
You run a mutation trial on a change not yet committed in a NixOS flake. You change nothing in the worktree at `/home/andreaaazo/Dev/monad/.claude/worktrees/tlp-intel-min-perf` or anywhere under `/home/andreaaazo/Dev/monad`; you work only in your own scratch copies under `/home/andreaaazo/.claude/jobs/856d26e7/tmp/mut-inc3/`.

Read first: `/home/andreaaazo/Dev/monad/.claude/worktrees/tlp-intel-min-perf/monados/CLAUDE.md` and "Subagents" of `monados/claude_docs/critique.md` there.

## The change

`modules/power/profiles.nix` gains `CPU_MIN_PERF_ON_AC = 100` and `CPU_MIN_PERF_ON_SAV = 0` on every machine. These are the floor of an Intel processor on `intel_pstate`, in percent: TLP writes it only where `intel_pstate` runs.

`modules/power/tests.nix` holds them in the literal `everywhere`. That file holds what the power slice writes, word for word, on seven machines (ADR 0032, `monados/claude_docs/decisions/0032-*.md`), and looks each key up in TLP's pinned source.

The work is staged in the worktree. Read it with `git -C /home/andreaaazo/Dev/monad/.claude/worktrees/tlp-intel-min-perf diff --cached`.

## The task

1. A committed scratch copy, since the flake reads `git+file:`:
   - `git clone --quiet /home/andreaaazo/Dev/monad/.claude/worktrees/tlp-intel-min-perf <copy>`;
   - copy in `monados/modules/power/profiles.nix` and `monados/modules/power/tests.nix` from the worktree;
   - `git -C <copy> add -A`.
2. Four to six small faults on the two new keys, each in its own copy. Each should be a plausible later edit that changes what a machine a deployment can have gets, while looking harmless. Favour:
   - a condition on a fact of the machine (maker, battery, `hwp`, virtual or not, the role's settings);
   - a value or a suffix moved;
   - the keys moved out of the settings TLP reads;
   - a merge that lets another module override them.
3. Run each with `cd <copy>; export MISE_TRUSTED_CONFIG_PATHS="$PWD"; /nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake "git+file://$PWD?dir=monados#lib.tests"`. It takes about 40 s; run `git add -A` after each edit. Run the unchanged copy first: it must say 114/114.
4. Return a table: each fault (the exact edit, why it is plausible) and its result (the tests that failed and the count, or "survived"). For each survivor, say which machines lose the setting, whether such a machine is one a deployment can have, and whether any job of CI would show it.

By words: no `WebFetch`, no long test, no build of a system, nothing written under `/home/andreaaazo/Dev/monad`. At most 400 words in your reply.
```

### Reply

````text
## Mutation trial: the Intel floor keys

Two of six faults survived. The unchanged copy passed 114/114, and the worktree was not touched. All edits are to `profiles.nix`, each in its own copy under `/home/andreaaazo/.claude/jobs/856d26e7/tmp/mut-inc3/`: `base`, `m1` to `m6`, plus `basek` and `m3k` for the killing test. Each run's log is `mN.log`.

| # | Edit | Why plausible | Result |
| --- | --- | --- | --- |
| M1 | `CPU_MIN_PERF_ON_SAV = 0` → `CPU_MIN_PERF_ON_BAT = 0` | `_BAT` is TLP's usual battery suffix. In 1.10.2 it feeds `balanced` (`10-tlp-func-cpu`:365), so `power-saver` would keep the floor at 100 | killed, 7: every `testHolds*` |
| M2 | both keys under `// lib.optionalAttrs (isBaremetal && hasIntelCpu)`, using facter's `virtualisation.none` and `vendor_name` | repeats the doc ("only where `intel_pstate` runs"), in the style of facter's `amd-cpu.nix` | killed, 5: 3 AMD, 2 virtual Intel. It changes nothing on a real machine, since TLP skips the key without `intel_pstate` |
| M3 | both keys under `// lib.optionalAttrs (!(isBaremetal && hasIntelCpu) \|\| hasHwp)` | "without HWP, leave the floor to the governor" | **survived**, 114/114 |
| M4 | `lib.mkDefault 100` / `lib.mkDefault 0` | "let a host tune its floor"; nixpkgs' `tlp.nix` gives its own keys `mkDefault` | **survived**, 114/114 |
| M5 | `CPU_MIN_PERF_ON_SAV` moved into `// lib.optionalAttrs cfg.battery { … }` | "no battery means never `power-saver`", yet `sudo tlp power-saver` by hand would keep the floor at 100 | killed, 4: the desktops |
| M6 | keys moved to `environment.etc."tlp.d/50-intel-floor".text` | "the Intel floor in its own drop-in", but TLP reads only `*.conf` (`tlp-readconfs.in`:308) | killed, 7 |

**M3**
- **Who loses it:** a bare-metal Intel without `hwp`, such as pre-Skylake or HWP off in firmware. The seven machines never have one: their bare-metal Intels all have `hwp`, and the Intel ones without `hwp` are virtual.
- **Can a deployment have one:** yes. The README limits neither the maker nor the generation. That `intel_pstate` runs on such a CPU comes from memory; I did not check it, because no kernel source is in the store.
- **Would CI show it:** no.
  - `task check` evaluates only `vader`, an AMD machine under KVM.
  - `test:slice`, `test:host` and the benchmarks run in virtual machines.
  - The power VM test checks only `tlp-stat --mode`.
- **Killing test (verified):** a fixture `anOldIntelLaptop = real { host = workstation { battery = true; }; cpu = { features = [ "aes" ]; vendor_name = "GenuineIntel"; }; cards = [ intel ]; form_factor = "laptop"; }` with `expected = holds laptop`. The base passes 115/115; M3 fails exactly that test, 114/115.

**M4**
- **Who loses it:** no machine today. Nothing in the tree writes these keys, and nixpkgs' `tlp.nix` writes only the governor and frequency keys.
- **Latent risk:** a later module or host that writes them would override them in silence, where the base fails evaluation with a conflict that `task check` would show.
- **Would CI show it:** no.
- **Why the tests miss it:** they compare values, not priorities, so every key of the slice shares this gap. A killing test would define the key in a second module and expect the conflict error (`expectedError`); I did not run it.
````

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M3 | Accepted, killed: `anOldIntelLaptop` | rerun: 114/115 | an Intel without HWP is a machine `intel_pstate` serves |
| M4 | Rejected | `tests.md`, "never what NixOS does" | |
| M1, M2, M5, M6 | Killed | rerun | |

### Rebuttal

None.

## Sources

All read on 2026-12-21: the design; ADR 0013; `HEAD` at `8d6a0c9`; TLP 1.10.2; Linux
v6.18.68 by `gh api` on `gregkh/linux`; `task`, nix-unit 2.35.1.
