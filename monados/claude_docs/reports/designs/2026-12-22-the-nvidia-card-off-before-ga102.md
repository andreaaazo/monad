<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the NVIDIA card off before GA102, 2026-12-22

- Skill: /progetta
- Commit read: `06ddb70`; increment 2 of
  `claude_docs/reports/plans/2026-12-18-power-management.md`.

## Summary

On a notebook with an Intel or AMD card beside a TU117 or TU116 NVIDIA one (GTX 16, MX450,
MX550, T series), `modules/graphics/` turns on `finegrained` of nixpkgs: the driver cuts
the power of the idle card (RTD3, PCI-Express Runtime D3). RTX 20 chips wait for a fix of
the driver. Level: normal, a two-way door that reaches a deployment, no critical part.

## Goals

Before GA102 the driver leaves the idle card on (`dynamic-power.c:780-796`). The request:

- `finegrained`, offload, no command: holds; offload alone changes nothing (reproduced).
- From `0x1E02`: does not hold, choice 1.
- Bus IDs from the report: holds, `redact.nix` keeps `sysfs_bus_id`.

Met when:

- G1, the card may turn off on these machines:
  `testTurnsTheNvidiaCardOffBesideAnIntelOne`, `...AnAmdOne`.
- G2, every other machine stays as it is: `testLeavesTheNvidiaCardToItsDriver`.
- G3, a machine with no `battery` still evaluates: the server tests of the disks slice.

No test holds that the card sleeps (ADR 0008). Asked where to turn it on now, told that
later wakes worked for one owner: "Solo GTX 16, MX e T (Recommended)" (ADR 0055).
Weights: Resilient, Optimized, Minimal; principles 8 and 9 break ties.

## Non-goals

- RTX 20 notebooks, until the driver is fixed (the user's answer).
- S0ix (increment 3), a measure (ADR 0008).

## Choices

### 1. Which chips

After each wake TU102, TU104 and TU106 allocate a channel for "Bug 4208224"
(`g_kernel_graphics_nvoc.c:415`) as if the API lock were held (`kgraphics_tu102.c:467`).
The RTD3 path takes only the GPU lock (`dynamic-power.c:2840`), so the allocation is refused
(`alloc_free.c:260-264`) and the wake may fail. 621.73.07, the newest, is the same. Two
owners report it (issue 1677; pull request 1501, open). TU106 ends at `0x1F76`, TU117 starts
at `0x1F81`.

| Option | Resilient | Optimized | Minimal |
| --- | --- | --- | --- |
| Status quo, or waiting | yes | none off | yes |
| **`0x1F80` to below `0x2200`** | fault not reached (verified) | GTX 16, MX, T | one bound |
| From `0x1E02` (ADR 0004) | a wake may fail | all | yes |
| All, 1501 in `patchesOpen` | an unmerged patch (principle 8) | all | a patch |
| All, `RmForceGrScrubberChannel=0` | drops the cure of a chip fault | all | a parameter |
| All, another driver | fault from 615 | none on 580, 595 | a second driver |

- Why it wins: the most cards whose wake has no known fault; it loses to ADR 0004 on
  Optimized. Runner-up, waiting: no host has such a card; the user wants these covered.
- Risk, "Not supported", read by two owners of Turing notebooks on 620.70 and 620.73 (issue
  640): the card stays on, as today. One cause, Linux 7.3, is fixed in 620.85.02 (issue
  1507); that it was theirs is inferred.
- Risk, issue 1372, open: on a T1200 (`0x1FBC`) with RTD3 off, after an undock every suspend
  fails until a restart; the same calls are in 620.85.02 (`osapi.c:1331-1435`). RTD3 may
  change how often: "Rollout".
- Risk, a GTX 16 fails to wake: a hope.
- Confirmation: `testLeavesTheNvidiaCardToItsDriver`, `0x1F7F` and `0x2200`.

### 2. The gate and the addresses

`report.nix` gives `leavesTheNvidiaOnBesideAnother` (two cards, one Intel or AMD, the
NVIDIA one in the range) and `addresses` (`0000:c1:1f.7` is `PCI:193@0:31:7`).

| Option (status quo: none) | One source (principle 9) | Fails loud |
| --- | --- | --- |
| **From the report** | derived | no address, no evaluation: the error names it |
| Asked of the host | a second copy | silent |
| A constant | a false address | silent |

- `prime` goes under `lib.mkIf`. Rejected: `// lib.optionalAttrs`, whose condition Nix reads
  even with the slice off: 11 server tests fail (reproduced).
- Risk, other writers of `power/control`: TLP leaves `nvidia` alone
  (`modules/power/pci.nix`), so the card sleeps on mains too (ADR 0014).
- Risk, the udev rule waits for `bind`, missed when the initrd loads the driver (nixpkgs
  issue 518773): `testKeepsTheDriverOutOfTheInitrd`.
- Confirmation: the tests of G1 and G2, `testNeedsTheAddressOfACardItTurnsOff`.

### 3. The threshold of video memory

- The default, 200 MB. Turing has only "Video Memory Off" with the open modules (README,
  chapter 44): above it the card stays fully on (`dynamic-power.c:303-319`), even for an
  idle program. Up to 1024 would let it sleep, more slowly (chapter 21).
- Rejected: a number of ours, unmeasured (principle 18). No test: nothing is written.

### 4. `AQ_DRM_DEVICES` of Hyprland

- Not set: naming only the other card cuts the outputs wired to the NVIDIA one.
- Aquamarine frees its renderer on a second card with no output on (`DRM.cpp:905-945`). The
  owner's laptop sleeps its card under GNOME, but that one is newer (`0x2C19`), with
  self-refresh: for Turing and Hyprland it is inferred. No test; "Rollout".

## Conflicts

Resilient wins over Optimized: RTX 20 cards stay on.

## Pre-mortem

1. A GTX 16 fails to wake: the panel is on the other card; "Rollout".
2. "Not supported", nothing turns off: "Rollout".
3. Another machine stops evaluating, as in the trial: `lib.mkIf`, G3.

## Doors and blast radius

Every choice is two-way. Reached: the notebooks of the gate, none among the hosts; vader's
system is identical (reproduced). If wrong, the NVIDIA card and its outputs may be lost
until a restart (inferred).

## Surface

None.

## Data and code

No new data; the range and the shape are code.

## Tests

Unit tests, here and in CI. In a scratch copy all 199 pass, and each of 23 wrong versions
fails one.

- `testTurnsTheNvidiaCardOffBesideAnIntelOne`: `0x1F80`, `0x21FF`, hexadecimal addresses.
- `testTurnsTheNvidiaCardOffBesideAnAmdOne`: the NVIDIA card first.
- `testLeavesTheNvidiaCardToItsDriver`: `0x1F7F`, `0x2200`, alone, two NVIDIA, three cards, a
  virtual card, no battery.
- `testNeedsTheAddressOfACardItTurnsOff`.

## Plan

One increment, `feat(monados): turn the idle NVIDIA card of a notebook off`:

- `modules/graphics/`: `report.nix`, with `firstTu117`; `nvidia.nix`, `tests.nix`;
  `options.nix`, where `battery` names MX450 and MX550, not every MX; `docs/options.md`.
- `claude_docs/code/modules/graphics.md`: "How it works" and its open point (at its budget).
- The note of `../README.md`, written now, ships with it: check its names.

## Rollout

- With `stable`, from the next start.
- On the first such notebook, read only (each run on the owner's laptop):
  - `cat /sys/bus/pci/devices/<address>/power/runtime_status`: `suspended` when idle;
  - `cat /proc/driver/nvidia/gpus/<address>/power`: "Enabled (fine-grained)";
  - `journalctl --dmesg --boot --grep=NVRM`, also after an undock and a suspend: no
    `gpu_suspend.c`, `Xid` or `status=0x11`.
- `runtime_status` at `error`, or one of the three: the previous generation.

## To decide

1. Issue 1372, unknown when the range was chosen: keep it? Recommended: yes, it is there
   anyway. Answer: "Sì, tienilo (Recommended)".
2. The line on open faults (critique, row 2)? Recommended: yes. Answer: "Sì, aggiungila
   (Recommended)"; written.

## Independent critique

- Level: normal, because the change reaches a deployment, is a two-way door, and touches no
  critical part.
- Critic: `.claude/agents/critic.md`.
- Count: 6 findings: 6 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 165802 tokens, 5 minutes.

### Brief

You are given a design of the project monadOS, written before any code of it exists in the
repo, with the decision record (ADR) it proposes and the trial code it was tried with.

The repo: `/home/andreaaazo/Dev/monad/.claude/worktrees/nvidia-card-off/monados`, commit
`06ddb70`. Read first, in it: `CLAUDE.md`, `claude_docs/sources.md`, `claude_docs/critique.md`.

The work:
- the design: `/home/andreaaazo/.claude/jobs/f2b4ee94/tmp/draft/work.md`
- the ADR: `/home/andreaaazo/.claude/jobs/f2b4ee94/tmp/draft/adr.md`
- the trial code, as a diff from the root of the repo, one folder above `monados`:
  `/home/andreaaazo/.claude/jobs/f2b4ee94/tmp/draft/trial.diff`; a scratch copy with it
  applied: `/home/andreaaazo/.claude/jobs/f2b4ee94/tmp/crit`.

The request, as the user gave it: `/progetta
claude_docs/reports/plans/2026-12-18-power-management.md 2`, that is increment 2 of that
plan: "The NVIDIA card off on notebooks before GA102 (ADR 0004): `finegrained` with
`prime.offload.enable` and no `enableOffloadCmd`, on a battery with exactly two cards, one
Intel or AMD and one NVIDIA from `0x1E02` to below `0x2200`; the bus IDs from
`sysfs_bus_id` of the report; unit tests on the reports of the slice, the cases left out
included." During the run the user was told of a fault of the driver on the chips TU102,
TU104 and TU106 and asked on which notebooks to turn it on now, among: only GTX 16, MX and T
series (`0x1F80` to below `0x2200`); all, as ADR 0004; wait for a fixed driver. The user
answered: only GTX 16, MX and T series.

The bar: `claude_docs/principles.md`, `.claude/skills/revisiona/checklist.md` with its
"Scale of gravity", the "Design characteristics" of `README.md`, the ADRs in force of the
area (0004, 0005, 0006, 0007, 0008, 0014, 0016 in `claude_docs/decisions/`), and the doc of
the path, `claude_docs/code/modules/graphics.md`.

Sources: nixpkgs, pinned, at `/nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source`; TLP at
`/nix/store/wr6k69qwblrk1d6a215sl2jxn5q3i3nc-source`; the driver at
`NVIDIA/open-gpu-kernel-modules`, tag 620.85.02, with `gh api`; its README at
`https://download.nvidia.com/XFree86/Linux-x86_64/620.85.02/README/` with `curl`; Aquamarine at
`hyprwm/aquamarine`, tag v0.16.0; Linux at `gregkh/linux`, tag v6.18.68. Copies already fetched
are in `/home/andreaaazo/.claude/jobs/f2b4ee94/tmp/nv/` (`v/` holds the driver by version);
verify at the origin any claim you rest on.

The unit tests of the slice on a scratch copy take about 20 seconds:
`/home/andreaaazo/.claude/jobs/f2b4ee94/tmp/bin/unit <copy> graphics` (an empty last argument
runs all of them, about a minute). Copy the scratch copy before you change it.

By words: no `WebFetch`, no long test (no VM, no benchmark, nothing past two minutes), nothing
written in the working tree of the repo, no message to anyone outside.

The question: Find what is wrong. Each finding with evidence anyone can rerun. Does the design
do what was asked, no less and no more?

### Reply

- Given: the design, the ADR, the trial diff with its scratch copy, the request and the bar. Not given: the exact words the user read when choosing the range, or the evidence behind "25 wrong versions".
- Tools: Read, Bash, WebSearch (unused), SubagentHandback.

This reply runs past 400 words. No finding is blocking.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | Choice 3 never says that a Turing card stays fully on whenever more than 200 MB of its memory is in use. It has no self-refresh fallback, so an idle program holding memory cancels the saving. The proof offered, the owner's laptop, does have that fallback, so it does not carry over to TU116 or TU117. | important | `dynamic-power.c:303-319` at 620.85.02: without GC6, `usedFbSize` above `gcoff_max_fb_size` returns false. README `kernel_open.html`: Turing supports "only" Video Memory Off. `/proc/driver/nvidia/gpus/*/power` on this laptop: "Video Memory Self Refresh: Supported". | verified (code, laptop); inferred (how often programs exceed 200 MB) | A TU117 reaching `suspended` with more than 200 MB in use |
| 2 | Choice 1 wins as "the most cards with no known fault", but an open issue in the design's own Sources is about a chip in the range. On a T1200 (`0x1fbc`), `NV_ERR_GPU_NOT_FULL_POWER` makes every later suspend fail until a reboot. RTD3 was off there, so this change does not cause it, but its effect with RTD3 on is unknown. Neither text mentions it, and the Rollout check (`gpu_suspend.c`, `Xid`) would pass over its `status=0x11` lines. | important | Issue 1372, body: `10de:1fbc`, "Runtime D3 status: Disabled by default", "PM suspend notifier failed: 0x11" | verified (the issue, the omission); inferred (any interaction with RTD3) | A fix for 1372 in 620.85.02, or a T1200 suspending cleanly with RTD3 on |
| 3 | The harm that excludes RTX 20 is overstated. ADR driver 1 says a card that does not wake "may be lost until a restart", with no source. In issue 1677 one wake failed, the next three were clean, and offloaded programs "worked smoothly". PR 1501 reports the failure, not a lost card. The user overruled ADR 0004 on this risk, so the observed impact belongs in the ADR. | important | Issue 1677, "Subsequent wakes" and "Functional impact"; PR 1501 body; `adr.md:28` | verified (reports); inferred (what the user was told) | A report of a TU102, TU104 or TU106 lost until restart by this fault, or proof the user was told of the recovery |
| 4 | The "Not supported" risk is left as "a hope", though a likely cause is documented. From Linux 7.3 the driver's probe thread cannot open the card's sysfs `config`, and RTD3 is silently disabled. The design uses Linux 6.18, and the failing call is gone from 620.85.02. Issue 1507 is not cited. | minor | Issue 1507: same driver works on 6.18. `filp_open` is in `kernel-open/nvidia/nv-pci.c` at 615.78.08, 620.70.06 and 620.73.04, absent at 620.85.02. | verified (cause, code); inferred (that it explains the two owners in issue 640) | Either owner running a kernel before 7.3 |
| 5 | A report without `sysfs_bus_id` stops the whole evaluation with a raw Nix error, not the nixpkgs assertion ADR 0004 names, and no test holds this. | minor | Scratch copy with the address removed from `gtx16`: "attribute 'sysfs_bus_id' missing", `report.nix:21`, 14/15 pass | reproduced | A test of that case |
| 6 | The new text of `battery`, which generates `docs/options.md`, promises the effect for any "MX" card. MX150 to MX350 are Pascal, below `0x1E02`, and never reach this code. | minor | `pci.ids` 0.413: `1c90`-`1d56`; `report.nix`, `hasOnlyRecentNvidia` | verified | Text naming MX450 and MX550 |

Two more minor findings are left out.

- Runner-up: waiting. No host has such a card, no test can show that one sleeps, and ADR 0008 plans no real machine. The code therefore ships with its benefit unseen, on an option nixpkgs calls "experimental". Waiting costs nothing today, and one later change could cover all of Turing with one bound. It loses only on the user's explicit choice, which stands.

Right as it is:
- Scope: it does what was asked, with the lower bound moved by the user's answer. I found nothing extra but formatting: `report.nix` and `tests.nix` already fail nixfmt 1.5.0 at `06ddb70`, and the trial fixes them.
- The fault is real, and only TU102, TU104 and TU106 run that code (`g_kernel_graphics_nvoc.c`, `kgraphics_tu102.c`, `alloc_free.c:260-264`).
- The range: in `pci.ids`, TU106 ends at `1f76`, TU117 starts at `1f81`, TU116 ends at `21d1`, GA102 starts at `2200`.
- `finegrained` needs offload, offload needs the bus IDs, and no offload command is added (`nvidia.nix`).
- The addresses: hexadecimal to decimal, with the domain, fits `busIDType`.
- TLP leaves the `nvidia` driver and the card's sound and USB functions alone (`pci.nix`).
- The graphics tests of the scratch copy pass, 15 of 15.
- ADR 0051 winning on one line of 0004 follows `claude_docs/README.md:88`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: choice 3 says when a Turing card stays on, and choice 4 what the laptop cannot prove | `dynamic-power.c:303-319`, reread | `held:` `.claude/skills/progetta/SKILL.md`, "Each claim says how sure it is"; held before, but the next rung, a case, cannot be seeded: `claude_docs/evals/` holds only `/revisiona` |
| 2 | Accepted: a risk of choice 1 and of ADR 0055, a check of "Rollout", and "To decide" 1 | issue 1372; `osapi.c:1331-1435`: the calls that fail there are in 620.85.02 | bar: `.claude/skills/progetta/SKILL.md`, "An open fault that a source reports on hardware or a version in scope…", added on the user's yes; no case, as row 1 |
| 3 | Accepted: ADR 0055, driver 1, says what the two reports show. The user had read it: "in un caso i risvegli successivi hanno funzionato, nell'altro l'effetto non è descritto" | issue 1677, pull request 1501, and the question asked in this run | `held:` `.claude/skills/progetta/SKILL.md`, "Evidence before opinion" |
| 4 | Accepted: the cause and its fix are in the risk of choice 1 | `filp_open` in `nv-pci.c`: once at 615.78.08, 620.70.06 and 620.73.04, none at 620.85.02; NVIDIA closed issue 1507 with that release | – |
| 5 | Accepted: `testNeedsTheAddressOfACardItTurnsOff`; the stop stays, and names the attribute | in a scratch copy, a silent default fails that test alone | – |
| 6 | Accepted: "Plan" names MX450 and MX550 | `pci.ids`: MX110 to MX350 are below `0x1E02`, MX570 is a GA107 | – |

The two minor findings left out were not asked for. After the critique, the 23 wrong versions
were run again on the final trial code, the new test included.

### Rebuttal

None: no finding was rejected.

## Sources

Read on 2026-12-22 with `gh` and `curl`:

- `NVIDIA/open-gpu-kernel-modules` at 580.196.07, 595.45.04, 615.78.08, 620.73.04, 620.85.02,
  621.73.07; issues 640, 1372, 1501, 1507, 1677; the README of 620.85.02.
- nixpkgs `23bf328`, issue 518773; Aquamarine 0.16.0, TLP 1.10.2, hwdata 0.413.

Not verified: any effect on a TU116 or TU117 card; the chip behind "Not supported".
