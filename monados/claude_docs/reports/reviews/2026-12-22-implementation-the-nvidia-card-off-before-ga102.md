<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the NVIDIA card off before GA102, 2026-12-22

- Skill: /implementa
- Commit read: `9ab0e8b`, the worktree `nvidia-card-off`.

## Agreed

- `claude_docs/reports/designs/2026-12-22-the-nvidia-card-off-before-ga102.md`, its one
  increment, and the note the user asked for in `../README.md`.
- Level: normal, because the change is a two-way door that reaches a deployment, and touches
  no critical part of `claude_docs/overview.md`.

## Points

Every point is a two-way door.

| Point | Done | Files, in `modules/graphics/` when no path is given |
| --- | --- | --- |
| The gate and the addresses | yes | `report.nix` |
| `finegrained`, offload with no command, under `lib.mkIf` | yes | `nvidia.nix` |
| The effect in the description of `battery` | yes | `options.nix`, `docs/options.md` |
| The doc, and its open point | yes | `claude_docs/code/modules/graphics.md` |
| The note on what replaces the narrower range | yes | `../README.md` |
| The line "Power Management", by the user's yes | yes | `README.md` |

The proof of each test, in scratch copies:

- With no code, `testTurnsTheNvidiaCardOffBesideAnIntelOne` and `...AnAmdOne` fail with
  `finegrained` and offload off, and `testNeedsTheAddressOfACardItTurnsOff` with "no error was
  caught".
- `testLeavesTheNvidiaCardToItsDriver` passes with no code, as it should: it fails on 9 wrong
  versions, a range too wide at each end among them.
- In all, 23 wrong versions of the gate, the addresses and the settings: each fails one test.
- `prime` written with `// lib.optionalAttrs` in place of `lib.mkIf`: 11 tests of the disks of
  a server fail, "`monad.graphics.battery' was accessed but has no value defined".
- The steps of the note applied to the final code: 16 of 16.

One departure from the trial of the design: the tests build a real machine
(`virtualisation = "none"`), as the checklist asks for what real hardware gets; the trial
built one neither real nor virtual.

## Surface

Compared on a notebook with an Intel card and a GTX 16, before and after: its packages, units,
files of `/etc`, ports, blacklist, kernel parameters and modules, and its initrd are the
same. What changes, for the need of G1 of the design:

| Entry | Threat | Test |
| --- | --- | --- |
| `options nvidia NVreg_DynamicPowerManagement=0x02` | a wake that fails | the bounds of the range |
| four udev rules of nixpkgs, on `power/control` of NVIDIA cards | none new: `root` writes it already | the same |

## Rollout

- With `stable`, from the next start, when the module loads. No host has such a card: vader's
  system is identical with and without the change (its derivation compared).
- On the first such notebook, read only, each command run on the owner's laptop for the design:
  - `cat /sys/bus/pci/devices/<address>/power/runtime_status`: `suspended` when idle;
  - `cat /proc/driver/nvidia/gpus/<address>/power`: "Enabled (fine-grained)";
  - `journalctl --dmesg --boot --grep=NVRM`, also after an undock and a suspend: no
    `gpu_suspend.c`, `Xid` or `status=0x11`.
- `runtime_status` at `error`, or one of the three: the previous generation.

## Checks

- The fast checks: green. The unit tests: 199 of 199, and the Python ones.
- With `origin/main` at `5c1c208` merged in a scratch copy: 217 of 217. `337790b`, merged
  since, changes only `CLAUDE.md`, `.claude/` and `claude_docs/`.
- Only CI: that the machines of the long tests still start (the jobs of the slices and of the
  host). None has an NVIDIA card, so none shows the effect.

## Verified, and not

- Verified: the options at the pinned nixpkgs; what the option writes, in the evaluated
  system; the lock fault in 620.85.02.
- Not verified: that a TU117 or TU116 turns off, and wakes (ADR 0008); whether RTD3 changes how
  often issue 1372 shows.
- The ADR of this work is 0055 since the merge with `main`, which holds another 0051; the
  briefs and the replies of the critics, word for word, call it 0051.

## Way back

- Revert the commit, or start the previous generation: nothing is kept on disk.

## Independent critique

- Level: normal, because the change is a two-way door that reaches a deployment.
- Critic: `.claude/agents/critic.md`.
- Count: 6 findings: 6 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 172468 tokens, 7 minutes.

### Brief

You are given a change of the project monadOS, not yet handed over: the code of one increment
of a design, with its tests, docs, decision record (ADR) and a note in the README of the
root.

The repo: `/home/andreaaazo/Dev/monad/.claude/worktrees/nvidia-card-off`, the project in its
folder `monados`. Read first, in `monados`: `CLAUDE.md`, `claude_docs/sources.md`,
`claude_docs/critique.md`, and the doc of the path as it was, with
`git show 06ddb70:monados/claude_docs/code/modules/graphics.md`.

The work, whole, committed and not: `git diff 06ddb70` run in the repo. It touches
`README.md`, and in `monados`: `modules/graphics/` (`nvidia.nix`, `options.nix`,
`report.nix`, `tests.nix`), `docs/options.md`, `claude_docs/code/modules/graphics.md`,
`claude_docs/decisions/` (ADR 0051 and its line of the register),
`.claude/skills/progetta/SKILL.md` (one line, on the user's yes) and the design,
`claude_docs/reports/designs/2026-12-22-the-nvidia-card-off-before-ga102.md`. The design is
what was agreed, and is not rewritten: judge whether the change does it, no less and no more.
The user also asked, by words, for a note in the README of the root, in the form of the
notes there, that says what is done now and what replaces it once the driver is fixed.

The bar: `claude_docs/principles.md`, `.claude/skills/revisiona/checklist.md` with its
"Scale of gravity", the "Design characteristics" of `README.md`, and the ADRs in force of the
area (0004, 0005, 0006, 0007, 0008, 0014, 0016, 0051 in `claude_docs/decisions/`).

Sources: nixpkgs, pinned, at `/nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source`; the driver
at `NVIDIA/open-gpu-kernel-modules`, tag 620.85.02, with `gh api`; its README at
`https://download.nvidia.com/XFree86/Linux-x86_64/620.85.02/README/` with `curl`. Copies
already fetched are in `/home/andreaaazo/.claude/jobs/f2b4ee94/tmp/nv/` (`v/` holds the driver
by version); verify at the origin any claim you rest on.

To try something: `/home/andreaaazo/.claude/jobs/f2b4ee94/tmp/bin/copy
/home/andreaaazo/Dev/monad/.claude/worktrees/nvidia-card-off <new folder>` makes a scratch copy
with what is not committed; make it under `/home/andreaaazo/.claude/jobs/f2b4ee94/tmp/`, change
it, `git -C <copy> add -A`, then
`/home/andreaaazo/.claude/jobs/f2b4ee94/tmp/bin/unit <copy> graphics` runs the unit tests of
the slice in about 15 seconds. An empty last argument runs all of them, in under two minutes.

By words: no `WebFetch`, no long test (no VM, no benchmark, nothing past two minutes), nothing
written in the working tree of the repo, no message to anyone outside.

The question: Find what is wrong. Each finding with evidence anyone can rerun. For the docs:
read the doc of the path first, write what it says the change does, then find where the code
does otherwise.

### Reply

- Given: the whole diff against `06ddb70`, the design, the bar, the pinned sources. Not given: the verdict of the author, any run of the fast checks. I ran the unit tests only, not the linters, the `docs/options.md` check or the long tests.
- Tools: Read, Bash, WebSearch (unused), SubagentHandback.

No finding is blocking. This reply runs past 400 words.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | The specs in `monados/README.md` still order the opposite of what this change ships: "Power Management Disabled: Set `enable` and `finegrained` to false to prevent GPU wake-up latency". Until now both were false; this diff turns `finegrained` on and leaves the line. ADR 0004 leaves its correction to the owner, but neither the design's Plan nor the change raises it, so later work judged against the README would revert this. | important | `monados/README.md:73-74`; `modules/graphics/nvidia.nix:19`; ADR 0004, "Consequences"; `git diff 06ddb70 -- monados/README.md` is empty | verified | The owner choosing to keep that line, or correcting it in the same pull request |
| 2 | Step 3 of the root README note leaves a red test. Removing the `0x1F7F` case leaves nine cases, but `expected` stays `lib.replicate 10`, and the note does not say to lower it. | minor | Applied step 3 literally in a scratch copy: 15/16, `testLeavesTheNvidiaCardToItsDriver` fails; `tests.nix`, `lib.replicate 10 leftToItsDriver` | reproduced | Step 3 giving 16/16 as written |
| 3 | Step 2 of the note checks for a text the proposed fix removes. With pull request 1501 whole, the function no longer names `RMAPI_API_LOCK_INTERNAL`; it calls `rmapiGetApiOrRtd3InternalInterface`. A reader of the fixed file cannot confirm the step as worded. | minor | `gh pr diff 1501 -R NVIDIA/open-gpu-kernel-modules`, hunk `@@ -383,9 +382,13 @@` of `kgraphics_tu102.c` | verified | NVIDIA shipping only the first commit of 1501 |
| 4 | The doc now says `tests.nix` holds "each rule below, on made-up reports", which is false. For example, no test holds "`acpid` ... is off". The old row listed what was really tested. | minor | Deleted `acpid.enable = false` in a scratch copy: 16/16 still pass; `grep acpid tests.nix` finds nothing | reproduced | A test that fails without that line |
| 5 | ADR 0051 omits an open fault on a chip in its range, while this same diff adds the rule that such a fault is a Risks row. Issue 1329: on a T1200 (TU117), Linux 6.18, a suspend deadlocks until a hard power cycle. That machine had no integrated card active, so the gate would not match it, but the ADR should say so. | minor | `gh api repos/NVIDIA/open-gpu-kernel-modules/issues/1329`; ADR 0051, "Risks", names 1372 and 640 only | verified (issue, omission); inferred (relevance to hybrid notebooks) | The issue being fixed in 620.85.02, or a trigger that needs the NVIDIA card to drive the panel |
| 6 | "RTX 20" is too narrow a name for what stays on. The Quadro RTX 3000, 4000 and 5000 notebooks are the same chips, and the card of issue 1677 is itself a Quadro RTX 3000. The note's steps 4 and 5 and the doc would miss them. | minor | `pci.ids` 0.413: `1f36`, `1eb5`, `1eb6`, `1f76`; issue 1677, "Hardware: GPU" | verified | None |

One more minor finding is left out.

- Runner-up: waiting for a fixed driver. No host has such a card, no test can show that one sleeps, and two open T1200 suspend faults sit in the range. Waiting would need one bound instead of two and no README note. It loses only on Optimized and on the user's explicit choice, which stands.

Right as it is:
- Scope: the code does what the design says: two cards, one Intel or AMD, `0x1F80` to below `0x2200`, a battery, no offload command.
- Tests: all 199 pass. Four wrong versions (three cards allowed, `>` for `>=`, no battery condition, no PCI domain) each fail at least one.
- Range: in `pci.ids`, TU106 ends at `1f76`, TU117 starts at `1f81`, and TU116 ends at `21d1`.
- The fault: only TU102, TU104 and TU106 get `kgraphicsCreateBug4208224Channel_TU102` (`g_kernel_graphics_nvoc.c`); 621.73.07 still selects that interface.
- `finegrained` writes one module parameter and four udev rules on Linux 6.18, and asserts offload and the addresses (`nvidia.nix` of nixpkgs).
- The card's sound, USB and USB-C functions do not hold it awake by default: `pci_create_device_link` calls `pm_runtime_allow` (`quirks.c`, v6.18.68), and TLP leaves them alone.
- The address format, hexadecimal to decimal with the domain, fits `busIDType`.
- The 200 MB threshold matches `dynamic-power.c` and chapter 21.
- Budgets hold: doc 795 words, ADR 590, design 1198 without its critique.
- The root README note does not point to `claude_docs/`, and follows the form of its neighbours.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted. Asked, since ADR 0004 leaves the line to the owner: "Sì, correggila (Recommended)". `README.md` now says when `finegrained` is on | `README.md:73-74` at `06ddb70`, against `nvidia.nix` | `held:` `.claude/skills/revisiona/checklist.md`, "a doc outside `claude_docs/` … out of line"; held twice before (`2026-12-19-design-secrets-with-sops-nix.md`, A3; `...-nix-3.md`, A5), so the next rung was proposed: a case that seeds "a line of a README that the change makes false, left as it is". Answer: "Sì, aggiungilo (Recommended)"; written in `claude_docs/skills.md` |
| 2 | Accepted: step 3 says that the count drops by one | the steps applied with that count: 16 of 16 | – |
| 3 | Accepted: step 2 asks whether the function checks who holds the API lock | `rmapiLockIsOwner` is nowhere in the file at 620.85.02; pull request 1501 adds it to that function | – |
| 4 | Accepted: the row lists again what the tests hold. No test of `acpid` is added: this change does not touch it | without its line, 16 of 16 still pass | – |
| 5 | Accepted: a risk of ADR 0055 and an open point of the doc. It moves no bound: others report it on GA102 and Blackwell | issue 1329 and its comments of 2026-09-04 and 2026-10-28 | – |
| 6 | Accepted: "RTX 20 and Quadro RTX" in the note, the doc and ADR 0055 | `pci.ids`: `1eb5`, `1eb6`, `1ef5`, `1f36`, `1f76` | – |

The minor finding left out was not asked for. The code did not change after the critique.

### Rebuttal

None: no finding was rejected.

## Sources

Read on 2026-12-22, with `gh` for the forge:

- nixpkgs `23bf328`, `nixos/modules/hardware/video/nvidia.nix`; hwdata 0.413, `pci.ids`.
- `NVIDIA/open-gpu-kernel-modules` at 620.85.02, `kgraphics_tu102.c`; issues 1329, 1372, 1677;
  pull request 1501.
- Tools: "the fast checks", "the unit tests" and "the docs" of `CLAUDE.md`; nix-unit 2.35.1.
