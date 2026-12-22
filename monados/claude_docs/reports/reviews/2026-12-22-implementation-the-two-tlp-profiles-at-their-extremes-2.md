<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the two TLP profiles at their extremes 2, 2026-12-22

- Skill: /implementa
- Commit read: `661aba4`, `main`, in the worktree `tlp-governor`.

## Agreed

- `claude_docs/reports/designs/2026-12-19-the-two-tlp-profiles-at-their-extremes-2.md`,
  increment 7, "Governor", the last, its choice 1 (ADR 0013), with findings 1 and 5 of its
  third review, which says "ready". Level: full, the level of the design; `/revisiona` next.

## Points

Two-way doors: two keys of TLP, written at its next start, gone with a revert.

| Point | Files | Proof |
| --- | --- | --- |
| The governor `performance` and `powersave`, with no battery, or when every processor lists `cppc` and the last `amd_pstate=` is `active` | `modules/power/governor.nix`, `report.nix`, `default.nix` | the faults below |
| A laptop whose report lists no processor is refused | `report.nix` | red without the assertion |
| The two keys on every desktop and on the recent laptop with AMD; a Zen+ laptop and five gate tests | `modules/power/tests.nix` | 17/17; red not imported, 8/17 |
| A processor in the report of the VM, which a battery now needs | `modules/power/vm-test/machines.nix` | the fast checks evaluate it |
| The description of `enable` says what `performance` holds | `modules/power/options.nix`, `docs/options.md` | `docs:check` |
| The gate, what it misses, the first AMD laptop, the revert | `power.md`, `modules.md`, ADR 0013's `Details:` | 1597 of 1600 words |

- Wrong gates, green of 17: `cppc` alone 15; the mode alone 14; the first mode 16; `any`
  processor 16; no mode taken as active 16; the mode asked of a desktop 13; desktops only
  14; every machine 9; `_ON_BAT` for `_ON_SAV` 9; `schedutil` 9.
- The description is on `enable`: on the line of `battery` it would stop the revert of
  increment 5.
- Reverted alone with this one in place, 4, 5 and 6 have no conflict in the code, and the
  tests of `power` and `graphics` are green.
- Found, the same on `main`: 1 and 3 do not, by the tests only. #145 brought the argument
  `virtualisation` of `tests/default.nix`, and #162 changed a test machine of #160. Settled
  by hand, both are green.

## Mutation trial

| # | Fault | Result |
| --- | --- | --- |
| F1 | a laptop only with two cards | survived; accepted: a laptop with one card, red, 16/17 |
| F2 | a laptop only with the sound on `fast` | survived; accepted: the same laptop, on `saving`, red, 16/17 |
| F3 | `hw_pstate` taken for `cppc` | survived; accepted: the Zen+ processor lists it, red, 15/17 |
| F4 | both keys under `mkDefault` | survived; rejected: no machine changes, and a second writer stops the evaluation |
| F5 | any mode but `passive` | survived; accepted: `disable` and `guided` tried too, red, 16/17 |
| F6 | an AMD desktop only through the gate of a laptop | survived; accepted: the desktop is a Zen+, red, 16/17 |

F3 is the worst: a Zen+ laptop at its lowest frequency on battery.

## Surface

None: TLP, already root, writes one more file of `sysfs` for each processor. `vader`'s
`tlp.conf` gains the two lines and nothing else.

## Rollout

- With the next move of `stable` and `nh os switch`: TLP restarts when its file changes
  (`restartTriggers`, `tlp.nix`), so the governor follows at once.
- After, in both profiles, the driver first:

```sh
cat /sys/devices/system/cpu/cpu0/cpufreq/scaling_{driver,governor}
```

- A desktop reads `performance`; a laptop with AMD `amd-pstate-epp`, then `performance` on
  mains and `powersave` on battery.
- Back if, on battery, the governor is `powersave` and the driver is not `amd-pstate-epp`.

## Checks

- In the worktree, on `661aba4` with the work: the fast checks exit 0; the unit tests exit
  0, nix-unit 175/175.
- Only CI runs the slice, `VM (slices)`, and `vader` with the two keys, `VM (hosts)`: red as
  a failed unit. Neither reads a governor: QEMU gives none (inferred).

## Verified

- Linux: `powersave` is the lowest frequency (`cpufreq_powersave.c:17`); the floor under
  `performance`, where `power` is refused (`amd-pstate.c:633,1370`); the last mode wins, and
  with none the driver may stay out (`amd-pstate.c:1498-1515,2139-2150`).
- TLP writes the governor before the preference (`tlp.in:25,30`), and none for `balanced`
  (`10-tlp-func-cpu:110-144`).
- Not verified: any real processor (ADR 0008); that a Zen+ lists `hw_pstate`, from memory;
  the speed kept, marked not measured.

## Way back

Revert the commit, then restart: until then the governor stays. An AMD laptop left on
`performance` refuses `power`, so it stays fast on battery.

## Independent critique

- Level: full. The critics of `/revisiona` read it next.
- Count M: 6 mutants: 5 accepted, 1 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 97459 tokens, 9 minutes.

### Brief

```text
You run a mutation trial on a change not yet committed in a NixOS flake. You change nothing in the worktree at `/home/andreaaazo/Dev/monad/.claude/worktrees/tlp-governor` or anywhere under `/home/andreaaazo/Dev/monad`; you work only in your own scratch copies under `/home/andreaaazo/.claude/jobs/f2b4ee94/tmp/mut/`.

Read first: `/home/andreaaazo/Dev/monad/.claude/worktrees/tlp-governor/monados/CLAUDE.md` and "Subagents" of `monados/claude_docs/critique.md` there; then `monados/claude_docs/decisions/0013-*.md` and `0032-*.md`.

## The change

`modules/power/governor.nix`, new, gives TLP `CPU_SCALING_GOVERNOR_ON_AC = "performance"` and `CPU_SCALING_GOVERNOR_ON_SAV = "powersave"` behind a gate: on a machine with no battery, always; with a battery, only when every processor of the hardware report lists `cppc` and the last `amd_pstate=` of `boot.kernelParams` is `active`. `modules/power/report.nix`, new, reads `cppc` from the report and refuses one that lists no processor. `modules/power/default.nix` imports the first.

`modules/power/tests.nix` holds, on eleven machines, what the power slice writes, word for word, and the gate on four more laptops. The machines follow the owner's ADR 0032: representative machines, realistic hardware, edge cases that matter, never the full product.

`modules/power/vm-test/` runs in CI only.

## Already tried; do not repeat

Each of these turns the tests red: `governor.nix` not imported; `cppc` alone; the mode alone; the first mode in place of the last; `any` for `all`; the fallback `null` made active; the active mode asked of a desktop too; desktops only; every machine; `_ON_BAT` for `_ON_SAV`; `schedutil` for `powersave`; the assertion removed; "not passive" for "active".

## The task

1. A scratch copy, since the flake reads `git+file:`. The work is staged, not committed, so a clone alone does not hold it. `/home/andreaaazo/.claude/jobs/f2b4ee94/tmp/bin/copy <worktree> <copy>` makes one from the files Git tracks and stages it; read that short script first. Then `cp -r` that copy once for each fault.
2. Four to six small faults in `modules/power/governor.nix`, `modules/power/report.nix` or in what they read, each in its own copy. Each should be a plausible later edit that changes what a machine a deployment can have gets, while looking harmless. Favour:
   - a condition on a fact of the machine (its cards, form, virtual or not, maker, the role's settings, `boot.kernelParams`);
   - a definition another module can drop or override (`mkDefault`, `powerManagement.cpuFreqGovernor`);
   - the gate or the reader rewritten another way that differs at an edge.
3. Run each with `/home/andreaaazo/.claude/jobs/f2b4ee94/tmp/bin/unit <copy>` after `git -C <copy> add -A`: it runs only the unit tests of the power slice, about 5 to 10 seconds. Run up to four at once. Run the unchanged copy first: it must say 16/16. For a survivor, run all the unit tests too: `/home/andreaaazo/.claude/jobs/f2b4ee94/tmp/bin/unit <copy> ''`, about a minute; the unchanged tree gives 174/174.
4. Return a table: each fault (the exact edit, why it is plausible) and its result (the tests that failed and the count, or "survived"). For each survivor, say:
   - which machines get something else, and whether what TLP or the kernel does there really changes;
   - whether such a machine is one a deployment can have;
   - whether any job of CI would show it, the VM tests included;
   - the smallest test that would turn it red.

By words: no `WebFetch`, no long test, no virtual machine, no build of a system, nothing written under `/home/andreaaazo/Dev/monad`. Stop only the programs you started. At most 400 words in your reply.
```

### Reply

````text
**All six faults survived: 16/16 power tests and 174/174 overall.** Four change a machine a deployment can have. No CI job would show any: `vader` is unchanged, and the VM node has no `cppc` and checks no governor.

- **Your `unit <copy> ''` runs only power**: `${2:-power}` treats an empty argument as unset, so I called nix-unit on `lib.tests` directly.
- `tests.nix` changed during my run. On a fresh copy, power is 16/16 for all six again; the 174 runs used the earlier copy.

| # | Edit | Why plausible |
| --- | --- | --- |
| F1 | battery arm: `&& lib.length …graphics_card > 1` | an integrated card shares the processor's power budget |
| F2 | battery arm: `&& config.monad.audio.mode == "fast"` | hold the speed only for who chose `fast` |
| F3 | `report.nix`: `\|\| lib.elem "hw_pstate" cpu.features` | Zen 2 lacks the `cppc` flag, yet its driver can load |
| F4 | `lib.mkDefault` on both keys | lets a host override |
| F5 | `startsActive = !lib.elem (last mode) [ null "amd_pstate=passive" ]` | denylist in place of the allowlist |
| F6 | `(report.cppc && startsActive) \|\| (!cfg.battery && modes == [ ])` | "with an AMD mode, ask the driver" |

**Survivors**

- **F1, F2:** AMD laptops with one card, or on `saving`, lose the governor, so mains no longer holds the frequency. Both are common. The only laptop expected to get the governor has two cards and `fast`; the unmodified `laptopWith { }` is never tested.
  - Test: `(laptopWith { }).settings` equals `laptop // governor`. Kills both.
- **F3, the worst:** a Zen+ laptop gets `powersave`, but `amd-pstate` refuses that processor (`amd_cppc_supported`), so battery holds the lowest frequency. The stub `zenPlus` lists only `aes`; real ones also list `hw_pstate` (from memory, not checked on a Zen+ report).
  - Test: add `"hw_pstate"` to `zenPlus`. Two tests turn red.
- **F6:** physical AMD desktops without `cppc` (Zen to Zen 2) lose the governor and fall back to the kernel's default. Common; every physical AMD desktop tested is `zen`.
  - Test: `cpu = zenPlus` in `aDesktopWithNvidiaAlone`. No new machine.
- **F5:** only `guided` or `disable` differ; `disable` would pin the lowest frequency on battery. No slice or host setting writes either, so no deployment today.
  - Test: a laptop with `amd_pstate=disable` expects `laptop`.
- **F4:** same output today, since nothing sets `cpuFreqGovernor`. If something did, evaluation fails with a conflict. I would reject it.
  - Test: a desktop with `cpuFreqGovernor = "schedutil"` still gets `performance`.

I ran every proposed test: each passes on the real code and turns its fault red (F4's only on the earlier copy). I suggest accepting those for F1/F2, F3 and F6: one new test and two edits to test data.

I wrote nothing under `/home/andreaaazo/Dev/monad`. Copies are in `/home/andreaaazo/.claude/jobs/f2b4ee94/tmp/mut/`; `nowkill` holds the tests except F4's, which is in `kill`.
````

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| F1, F2 | Accepted, killed: `testHoldsTheGovernorOfASavingLaptopWithOneCard` | rerun: 16/17 each | work: the one laptop past the gate had two cards and `fast` |
| F3 | Accepted, killed: `zenPlus` lists `hw_pstate` | rerun: 15/17 | work: a processor of the tests listed only what the gate reads |
| F4 | Rejected | rerun: 17/17; with `cpuFreqGovernor = "schedutil"` the code as it is keeps `performance`, and F4 stops with "conflicting definition values", since the module of TLP writes at the same priority (`tlp.nix`) | |
| F5 | Accepted, killed: `testLeavesTheGovernorOfALaptopNotStartedActive`, on `disable`, `guided` and `passive` | rerun: 16/17 | work: the gate names the one mode it lets through |
| F6 | Accepted, killed: `aDesktop` is a Zen+, not `aDesktopWithNvidiaAlone`, which the revert of increment 6 removes | rerun: 16/17 | work: every real AMD desktop had `cppc` |

### Rebuttal

None: the subagent proposed to reject F4 too.

## Sources

All read on 2026-12-22: the design and its third review; ADRs 0007, 0013, 0017, 0032; TLP
1.10.2, `tlp.in` and `10-tlp-func-cpu`; Linux v6.18.68 by `gh api`, `amd-pstate.c`,
`intel_pstate.c`, `cpufreq_powersave.c`, `cpufeatures.h`; nixpkgs `23bf3288`, `tlp.nix` and
`facter/`; `task`, nix-unit 2.35.1.
