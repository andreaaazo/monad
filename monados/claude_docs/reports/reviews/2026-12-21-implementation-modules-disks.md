<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of modules-disks, 2026-12-21

- Skill: /implementa
- Commit read: `4c83db1`, in the worktree `server-disks-spec`, clean before this run.

## Agreed

- `claude_docs/reports/reviews/2026-12-20-modules-disks.md`, findings 1, 2, 3 and 4.
- Level: full: a run that fixes a review has its level, and `modules/disks/` is a
  critical part of `claude_docs/overview.md`.

## Points

| Point | Done | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| 1, the guards in A | yes | `claude_docs/code/modules/disks.md`, an open point | two-way | doc only |
| 2, `@swap` tested | yes | `tests.nix` | two-way | `testMountsTheSubvolumesOfTheSystemWithTheirOptions` reads hosts with and without hibernation; false with `@swap` on `btrfs main true` alone |
| 3, whole option lists | yes | `tests.nix` | two-way | the same test; false with `btrfs main false`, and with `btrfs main true` dropped, in the `mapAttrs` |
| 4, the doc | yes | `claude_docs/code/modules/disks.md` | two-way | the cell of `tests.nix` 23 words; `home.nix` and `@swap` in line; 2387 of 2400 words |

- The test keeps the btrfs mounts whole, the set included, and leaves out only
  `x-initrd.mount`: NixOS adds it from `neededForBoot` (`filesystems.nix:238`), which
  `testMountsTheHomeInTheInitrd` and the persistence slice hold.
- `testMountsTheDataSubvolumesWithTheirOptions` is new: it kills the two survivors of the
  mutation trial, as `claude_docs/critique.md` asks.

## Mutation trial

| # | Fault | Result |
| --- | --- | --- |
| 1 | `noatime` → `relatime` | killed by the system test |
| 2 | `autodefrag` on `ssd`, not `hdd` | survived; killed now by the data test |
| 3 | `hardened` dropped from `dataSubvolumes` | survived; killed now by the data test |
| 4 | `noexec` condition inverted | killed by the system test and `testLetsTheScriptsOfTheRepositoryRun` |
| 5 | `noexec` dropped from `@swap` | killed by the system test |
| 6 | `@cache` hardened | killed by the system test |

- Both survivors changed vader's `drvPath`, and no test or job saw them: the example host
  has no bulk disk and holds nothing.

## Surface

None: a test and a doc. vader's `drvPath` is `s4n2lq9k…`, as before.

## Rollout

Nothing reaches a machine. CI runs the unit tests on the pull request: a red one there is
the signal.

## Checks

- The fast checks: passed. The unit tests: 103 passed, 0 failed.
- Only CI: the long tests, which this change does not reach.

## Verified

- Each new assertion was false on its fault in a scratch copy, by `nix eval` of
  `expr == expected`, and true restored. The trial's own rerun used the pinned nix-unit
  2.35.1.
- Not verified: nothing.

## Way back

Revert the commit: only a test and the doc change.

## Independent critique

- Level: full. No critic ran here: this run fixes a review "ready with fixes".
- Mutation trial M: general-purpose, in its own scratch copy.
- Count M: 2 findings: 2 accepted, 0 rejected, 0 to decide; 0 withdrawn after the
  rebuttal. Cost: 53668 tokens, 5 minutes.

### Brief M

You run a mutation trial on a change to the monados project (a NixOS flake). Reply in at most 400 words.

#### Read first
- `/home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-spec/monados/CLAUDE.md`.
- The worktree of the work: `/home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-spec`, with what is not committed yet. Run `git -C <worktree> diff` to see the change: a unit test of `monados/modules/disks/tests.nix` (`testMountsTheSubvolumesOfTheSystemWithTheirOptions`, with the helper `mounts`) and the doc `monados/claude_docs/code/modules/disks.md`. The code it guards is `monados/modules/disks/layout.nix` and `monados/modules/disks/system.nix`.

#### The task
1. Copy the worktree, without `.git`, into a new folder of your own under `/home/andreaaazo/.claude/jobs/5bcfe155/tmp/` (for example with `rsync -a --exclude .git`). Never write in the worktree. Never `cd` into the copy: the shell's mise hook rejects it, so use absolute paths.
2. Make four to six small faults, one at a time, in the copy's `modules/disks/layout.nix` or `modules/disks/system.nix`: for example a value changed, a condition inverted, or an element left out. Choose them where the mount options of the btrfs subvolumes are built.
3. On each fault, run the whole unit-test suite of the copy with the pinned nix-unit:
   - `nix --extra-experimental-features 'nix-command flakes' build --no-link --print-out-paths --inputs-from path:<copy>/monados 'nixpkgs#nix-unit'`;
   - then `<path>/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake 'path:<copy>/monados#lib.tests'`.
   Then restore the file before the next fault.
4. Return a table: the fault (file, line, what changed), and the test that failed, or "survived". For each survivor, say whether it changes anything a machine gets (for example, compare `nixosConfigurations.vader.config.system.build.toplevel.drvPath` with and without it via `nix eval`), and which test, or which CI job, would see it.

Rules: no `WebFetch`; no long test, nothing that starts a virtual machine or a benchmark; nothing written in any working tree.

### Reply M

The new test caught four of the six faults. The other two survived, and both change what vader gets.

**Setup:** I copied the worktree without `.git` to `/home/andreaaazo/.claude/jobs/5bcfe155/tmp/mutation/`. The worktree is untouched: `git status` shows only your two modified files. The tests ran with the pinned nix-unit 2.35.1 (`/nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1`). Before any fault, the suite passed 102/102 and vader's drvPath was `s4n2lq9k…-nixos-system-vader`. I put back the original file after each fault.

| # | Fault | Failed test | vader drvPath |
|---|---|---|---|
| F1 | `layout.nix:50` `"noatime"` → `"relatime"` | `testMountsTheSubvolumesOfTheSystemWithTheirOptions` | changed |
| F2 | `layout.nix:52` autodefrag goes to `"ssd"` instead of `"hdd"` | **survived** (102/102) | changed (`7xlqyrdq…`) |
| F3 | `layout.nix:147` `++ hardened` removed from `dataSubvolumes` | **survived** (102/102) | changed (`a68y9l62…`) |
| F4 | `layout.nix:218` noexec condition inverted (`!subvolume.noexec`) | `testMountsTheSubvolumesOfTheSystemWithTheirOptions`, `testLetsTheScriptsOfTheRepositoryRun` | changed |
| F5 | `layout.nix:224` `"noexec"` removed from `@swap` | `testMountsTheSubvolumesOfTheSystemWithTheirOptions` | changed |
| F6 | `system.nix:33` `@cache` `hardened = false` → `true` | `testMountsTheSubvolumesOfTheSystemWithTheirOptions` | changed |

**The two survivors:**
- **F2:** vader's bulk HDD (`@data`, `@gaming`) loses `autodefrag`, and every subvolume on an SSD would gain it. The test only reads the example host, whose main disk is NVMe and which has no bulk disk, so no HDD and no SSD is ever mounted.
- **F3:** vader's `@models` and `@vms` on main, and `@data` and `@gaming` on bulk, lose `nosuid` and `nodev`. The example host holds nothing (`holds = [ ]`), so no data subvolume is in what the test sees. The only other check is `testNeverWaitsForTheBulkDisk`, which looks for `nofail` alone.

**Who would see them:** no test or CI job fails on either.
- The fast checks only evaluate the hosts.
- The disks VM test uses an SSD that holds nothing, with no bulk disk.
- The installer's VM test checks only the file system type of `/persist/bulk/data`.
- The disks benchmark (long tests, after a merge) formats with the layout and only records numbers. F2 might move its HDD figures, but nothing fails.

The old test had the same blind spots: it too read only the system subvolumes of the example host. Both gaps would close by adding to the test, or a sibling, a host with a bulk HDD and kinds on both disks, for example with the `bulk` already in `tests.nix` and `main.holds = [ "ai" ]`.

Logs are in `/home/andreaaazo/.claude/jobs/5bcfe155/tmp/logs/`, and the runner script is `/home/andreaaazo/.claude/jobs/5bcfe155/tmp/scripts/run.sh`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M2 | Accepted: `testMountsTheDataSubvolumesWithTheirOptions`, false with `autodefrag` on `ssd` | rerun in a scratch copy | `work:` the example host has no bulk disk, before this work |
| M3 | Accepted: the same test, false with `hardened` dropped from `dataSubvolumes` | rerun in a scratch copy | `work:` as M2 |

### Rebuttal

None: no finding was rejected.

## Sources

- The repo at `4c83db1` with this change, 2026-12-21: nix of the machine, the pinned
  nix-unit through `task --dir .. test:unit`.
- nixpkgs `23bf3288`, pinned: `nixos/modules/tasks/filesystems.nix:238`,
  `lib/lists.nix:476` (`remove`).
