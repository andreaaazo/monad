<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of modules-disks, 2026-12-22

- Skill: /implementa
- Commit read: `f5dd9e6`, in the worktree `server-disks-b`.

## Agreed

- `claude_docs/reports/reviews/2026-12-22-modules-disks-2.md`, findings 1 to 6 and 8 to
  11. The user answered 7: the job is split after this delivery.
- Level: full, the level of that review.

## Points

Files: `modules/disks/`. "Red" is the fault put back alone in a scratch copy.

| # | Done | Files | Proof |
| --- | --- | --- | --- |
| 1, a set mounted by its first disk | yes | `server.nix`, `vm-test/server-nodes.nix` | `testMakesTheLargeDataOnTheSlowerDisks`, a disk added: red; in a VM, mounted after a boot |
| 2, no `-f` | yes | `server.nix` | three tests of `extraArgs`: red; in a VM, a format and a second one on both shapes |
| 3, late members | open point for C | `disks.md` | — |
| 4, replace, then declare | open point for C | `disks.md` | — |
| 5, the passphrase on `large` | yes | `tests.nix`, `vm-test/server.py` | its keys as literals: red; in a VM it opens both, a wrong one is refused |
| 6, the guard opens again | yes | `vm-test/server.py` | in a VM; red with a guard that counts no rebuilding disk |
| 8, a faster partner is read | yes | `server.nix`, `options.nix` | `testAvoidsTheReadsOfSlowerDisksOnly`: red on two faults |
| 9, the message | yes | `server.nix` | its literal: red; in a VM `--re-add` opens the data again |
| 10, the refusal, the redundancy | yes | `options.nix`, `tests.nix` | `testRefusesTheSizeOfNoPartner`: red |
| 11, `mount` with a disk dead | open point | `disks.md` | — |

- Every door is two-way: no server exists (ADR 0039).
- 8 holds for spares too: the kinds go `hdd`, `ssd`, `nvme`.
- 6 waits for the slot before it opens the data: md gives it after `--add` returns.
- `disks-server` now boots without its new disk, not its first: with the mount on the
  first, its absence alone would keep the data closed, and prove nothing of btrfs.
- What the VM tests replace: as in `2026-12-22-implementation-the-disks-of-the-server.md`.

## Mutation trial

| # | Fault | Result |
| --- | --- | --- |
| A | a disk as fast as the fast ones is avoided too | killed by `testAvoidsTheReadsOfSlowerDisksOnly` |
| B | the legs of a set, its last left out | killed by `testFormatsWhatAServerNeeds` and another |
| C | `-f` again on the fast data over md | survived; killed now by `testFormatsWhatAServerNeeds` |
| D | `raid1c3` on exactly three disks | survived; killed now by `testMakesASetOnTheLastDiskThatDiskoOpens` |
| E | the LUKS of each disk with the flags of the first | survived; killed now by `testTakesTheKindOfASetFromItsOwnDisks` |
| F | the kind of the partner not compared | killed by `testKeepsThePartnerAmongTheOtherDisks` |

## Surface

None: no port, unit, privilege or key changes. The guard's message names one more step.

## Rollout

No host has the server layout. After the merge, `VM (slices)` runs the three tests whole; a
red names its step: fix forward.

## Checks

- The fast checks: passed. The unit tests: 186 passed, 0 failed.
- vader's toplevel and disko script are unchanged, `fidsblyi…` and `ig8w5a4g…`.
- Only CI: `disks-partner`, `disks-server`, `disks-joined`, whole.

## Verified

- In VMs on this machine, in pieces from saved images, with a cheap key derivation: eight
  runs of 48 to 107 seconds. Two more hung for 170 seconds: they shared one state folder.
- Not verified:
  - `disks-joined`, and the steps of the other two that this change leaves alone, not run
    again;
  - the wait for `/dev/mapper/fast-0` in `disks-server`, written after its run, which
    found the device there;
  - a third `large` disk declared on a running server: its mount is compared, not switched;
  - real disks.

## Way back

Revert this commit, or all of B. A cannot be reverted under B, which extends its
`server.nix`: B goes first. No server is formatted.

## Independent critique

- Level: full. No critic ran here: this run makes the fixes of a review "ready with
  fixes", which asks no new one.
- Mutation trial M: general-purpose, in its own scratch copy, before the tests that kill
  its survivors.
- Count M: 3 findings: 3 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 125259 tokens, 8 minutes.

### Brief M

You run a mutation trial on a change to the monados project (a NixOS flake). Reply in at most 400 words.

#### Read first
- `/home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-b/monados/CLAUDE.md`.
- The worktree of the work: `/home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-b`, branch `worktree-server-disks-b`, with what is not committed yet: `git -C /home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-b diff`. The change fixes the findings of a review on the disk layout of a server: the mount of a btrfs set by its first disk, `mkfs.btrfs` without `-f`, reads that avoid slower disks only, the message of a guard, two refusals. Its code: `monados/modules/disks/server.nix` and `options.nix`; its unit tests: `monados/modules/disks/tests.nix`.

#### The task
1. Copy the worktree, without `.git`, into a new folder of your own: `/home/andreaaazo/.claude/jobs/e59ad9c5/tmp/mutants-2/` (`rsync -a --exclude .git --exclude node_modules`). Never write in the worktree. Never `cd` into the copy: the shell's mise hook rejects it, so use absolute paths.
2. Make four to six small faults, one at a time, in the copy's `monados/modules/disks/server.nix` or `options.nix`, on or right beside the lines this uncommitted diff wrote: a value changed, a condition inverted, an element left out. Prefer places that change what a formatted server or its boot gets.
3. On each fault, run the unit tests of the copy with the pinned nix-unit, already built: `/nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake 'path:<copy>/monados#lib.tests.disks'` (a few seconds). For a fault that survives it, run the whole suite too, `#lib.tests`. Restore the file before the next fault.
4. Return a table: the fault (file, line, what changed) and the test that failed, or "survived". For each survivor, say what it changes for a server, whether the generated configuration differs at all, and which unit test, or which step of the virtual machine tests in `monados/modules/disks/vm-test/` (`server.nix`, `joined.nix`, `partner.nix`, `server.py`), would see it.

Rules: no web access; no long test: nothing that starts a virtual machine or a benchmark (never run a `nixos-test-driver`); nothing written in any working tree; no commit; stop only processes you started.

### Reply M

Six faults: three caught, three survived `lib.tests.disks` (62 tests) and `lib.tests` (186). No survivor changes the booted system (same `toplevel`), only the format script.

| # | Fault | Result |
| --- | --- | --- |
| A | `server.nix:76`, `slower`: `<` → `<=` | `testAvoidsTheReadsOfSlowerDisksOnly` |
| B | `server.nix:340`: `lib.tail legs` → `lib.init legs` | `testFormatsWhatAServerNeeds`, `testMakesTheLargeDataOnTheSlowerDisks` |
| C | `server.nix:461`, fast data on md: `filesystem "fast" [ ]` → `[ "-f" ]` | **survived** |
| D | `server.nix:338`: `length legs > 2` → `== 3` | **survived** |
| E | `server.nix:330`: `inherit disk;` → `disk = lib.head legs;` | **survived** |
| F | `options.nix:118`: `!lib.elem disk.type kinds` → `disk.set != "fast"` | `testKeepsThePartnerAmongTheOtherDisks` |

I compared each survivor with the original on seven server shapes.

**C: `-f` returns on md**
- Differs: servers alone or with a partner.
- Effect: a repeated format can overwrite data that `blkid` cannot name. On an image file holding btrfs plus a stale ext4 magic, `blkid` printed no TYPE, `mkfs.btrfs` refused, and `-f` replaced the filesystem.
- Virtual machines: `joined.nix` and `partner.nix` get the changed script, but no step would fail. `install()` formats twice, and `blkid` finds btrfs the second time.
- Test to add: in `testFormatsWhatAServerNeeds`, assert `aloneDevices.mdadm.fast.content.content.extraArgs`. No unit test reads the btrfs arguments of either md array, so losing `--csum xxhash` there should pass too (read, not run).

**D: metadata copies**
- Differs: only sets of four disks or more, whose metadata drops from `raid1c3` to `raid1`.
- Effect: losing two disks can lose the metadata, and with it the whole filesystem.
- Virtual machines: none sees it; no btrfs set there has over two disks.
- Test to add: `testMakesASetOnTheLastDiskThatDiskoOpens` already builds nine large disks. Assert the `extraArgs` of `disk-9`, which also pins the order of the legs past `disk-10`.

**E: LUKS flags from the wrong disk**
- Differs: only a `large` set mixing `ssd` and `hdd`.
- Effect: the second disk takes the first one's flags. HDD first: the SSD loses `allowDiscards` and `bypassWorkqueues`, so no TRIM. SSD first: the HDD gains both. disko formats with `--persistent`, and the unlock service passes no discard option, so the fault outlives the format.
- Virtual machines: none sees it; every set there is of one kind.
- Test to add: in `testTakesTheKindOfASetFromItsOwnDisks`, `mixed` has this shape but checks only `autodefrag`. Assert `settings` of `disk-2` and `disk-3`.

D and E sit on context lines that predate this diff; C is the caller of the `filesystem` it changed.

The copy is restored: its `server.nix` and `options.nix` equal the worktree's. The worktree's `tests.nix` was reformatted during my run, layout only. I wrote nothing there and started no virtual machine. My scripts are in `/home/andreaaazo/.claude/jobs/e59ad9c5/tmp/mutants-2-scripts/`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| C | Accepted: the `extraArgs` of both arrays, whole | the mutant rerun: red; without `--csum xxhash` too | `held:` `.claude/skills/revisiona/checklist.md`, "compares it whole, as a literal" |
| D | Accepted: the `extraArgs` of a set of nine | the mutant rerun: red | `held:` `.claude/skills/revisiona/checklist.md`, "the conditions its fixture meets", a second time after M1 to M4 of `2026-12-22-implementation-the-disks-of-the-server.md`: the next rung, below |
| E | Accepted: the `settings` of a mixed set | the mutant rerun: red | `held:` the same line, the same rung |

### To decide

| # | Question | Recommended | Answer of the user |
| --- | --- | --- | --- |
| 1 | The first case of `/revisiona eval`, for the class of D and E, with findings 1, 5 and 6 of the review | yes, in a work of its own on B's commit in `main`: the delivery squashes this branch | yes, after the delivery of B |

### Rebuttal

None: no finding was rejected.

## Sources

- disko `a4a30114`: `lib/types/btrfs.nix`, `_create` and `_config`; `lib/types/luks.nix`.
- nixpkgs `23bf3288`: `nixos/lib/test-driver/src/test_driver/driver.py:72-84`.
- btrfs-progs `7.3`: `mkfs.btrfs` run on image files, with and without `-f`. mdadm `4.6`:
  `mdadm.8.in:1323`, and `--re-add` run in a VM.
- Tools: nix, nix-unit `2.35.1`, `task --dir .. check`, `test:unit`, `docs`, `fmt`;
  2026-12-22.
