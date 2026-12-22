<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the disks of the server, 2026-12-22

- Skill: /implementa
- Commit read: `5a6da69`, in the worktree `server-disks-b`.

## Agreed

- `claude_docs/reports/designs/2026-12-20-the-disks-of-the-server-4.md`, increment B: the
  partner shape, `large`, `none`, the hook's members, its VM test.
- Level: full: `modules/disks/` is a critical part, and a formatted layout is one-way.

## Points

| Point | Done | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| `set`, `partner`, `partnerSize`, eight refusals | yes | `options.nix` | two-way: no server exists (ADR 0039) | a test each, red with its refusal off |
| The partner, the spares, the join at format | yes, not with the design's flag | `server.nix` | one-way once a server is formatted | four tests, red on five faults; in a VM, a format and a second one |
| `large`, `none` | yes | `server.nix`, `keys.nix` | the same | red on two faults; in a VM |
| A guard on opening `md_fast` | yes, beyond the design (question 1) | `server.nix` | two-way | red without it, in unit and in a VM: `/persist/fast` mounted with one disk of two |
| VM test `disks-partner` | yes | `vm-test/partner.nix`, `server-nodes.nix`, `server.py`, `flake-modules/vm-tests.nix` | two-way | each step in a VM, in pieces; whole only in CI, `VM (slices)`, whose red names `disks-partner` |
| Three faults of A's `disks-server` | yes (question 2) | `vm-test/server.py` | two-way | red in CI and here, then green in pieces |

What the design says and the pinned sources do not:

- `--add --write-mostly` writes the member as faulty (mdadm 4.3 to 4.6, `Manage.c:1004`),
  and `--grow` refuses: the hook sets `writemostly` in sysfs. A bug for mdadm.
- With a spare in the array, `--grow` gives it the slot: the partner goes first, and the
  hook waits for it.
- Masking the last-resort timer holds only for a disk gone while off.

Fixed here, left open by the design: `partner-<n>` is partition 4; a set of three has its
metadata in `raid1c3` at format, as its balance leaves it; a partner may be faster than
the lone disk (R5).

Docs: `disks.md`, `release.md`, ADR 0035's `Details:`, `docs/options.md`. No new ADR.

## Mutation trial

| # | Fault | Result |
| --- | --- | --- |
| 1 | the kind of the first disk listed, not of the fast one | survived; now killed by `testTakesTheKindOfASetFromItsOwnDisks` |
| 2 | `slowest` inverted | survived; now killed by the same |
| 3 | the carrier not sorted by name | survived; now killed by `testMakesASetOnTheLastDiskThatDiskoOpens` |
| 4 | no unlock of `large` beside btrfs fast data | survived; now killed by `testUnlocksEveryDiskOfABtrfsSet` |
| 5 | the partner's `data` ends at `systemSize` | killed by `testLeavesThePartnerItsPartition` |
| 6 | a partner of the fast disk's kind | killed by `testKeepsThePartnerAmongTheOtherDisks` |

## Surface

| Entry | Need | Threat | Test |
| --- | --- | --- | --- |
| `systemd-cryptsetup@fast`: a root script before it | ADR 0035 | none new: it reads sysfs | `testKeepsAnArrayClosedWithADiskMissing` |
| `/persist/keys/large.key`, 0400 | `large` opens alone | in the encrypted system, as `fast.key` | `testMakesTheLargeDataOnTheSlowerDisks` |

## Rollout

- No host has the server layout: the release reaches no machine. vader's toplevel
  `fidsblyi…` and disko script `ig8w5a4g…` are unchanged; A's three shapes generate the
  same scripts, tables and units.
- The timeouts of `test:slice` sum to 105 minutes against ADR 0044's 55:
  `/devops-analizza`.

## Checks

- The fast checks: passed. The unit tests: 184 passed, 0 failed.
- Only CI: the three server tests whole, with LUKS's real key derivation. On `main` with
  A alone (run `50937163004`), `disks-joined` passed in 298 s and `disks-server` failed at
  the unplug this change corrects: `VM (slices)` is red there (`/sre-indaga`).

## Verified

- On the PC, about 30 runs of under two minutes, some 40 minutes in all, from saved
  images, with a cheap key derivation: every step of `disks-partner` and `disks-server`,
  and `disks-joined` up to its last boot.
- Not verified: the last boot of `disks-joined` after this change; real disks and a USB
  stick; a `partnerSize` too small (read in mdadm's source); a mixed `large` set in a VM.

## Way back

Revert the commit: no server is formatted.

## Independent critique

- Level: full. No critic ran here: the two critics of `/revisiona` read this change.
- Mutation trial M: general-purpose, in its own scratch copy.
- Count M: 4 findings: 4 accepted, 0 rejected, 0 to decide; 0 withdrawn after the
  rebuttal. Cost: 105414 tokens, 10 minutes.

### Brief M

You run a mutation trial on a change to the monados project (a NixOS flake). Reply in at most 400 words.

#### Read first
- `/home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-b/monados/CLAUDE.md`.
- The worktree of the work: `/home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-b`, with what is not committed yet (`git -C <worktree> diff`, and the new files `git -C <worktree> status --short` lists as `??`). The change adds the partner shape, the `large` and `none` sets and a guard on opening an array with a disk missing to the server's disk layout: `monados/modules/disks/server.nix`, `keys.nix`, the options `set`, `partner` and `partnerSize` of `monad.disks.server` in `options.nix`, and its unit tests in `monados/modules/disks/tests.nix`.

#### The task
1. Copy the worktree, without `.git`, into a new folder of your own under `/home/andreaaazo/.claude/jobs/e59ad9c5/tmp/` (for example `rsync -a --exclude .git`, folder name `mutants`). Never write in the worktree. Never `cd` into the copy: the shell's mise hook rejects it, so use absolute paths.
2. Make four to six small faults, one at a time, in the copy's `monados/modules/disks/server.nix` or `options.nix` (the server's part, on lines this change wrote): a value changed, a condition inverted, an element left out. Prefer places that change what a formatted server or its boot gets.
3. On each fault, run the unit tests of the copy with the pinned nix-unit, already built:
   `/nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake 'path:<copy>/monados#lib.tests.disks'` (a few seconds). For a fault that survives it, run the whole suite too, `#lib.tests`. Restore the file before the next fault.
4. Return a table: the fault (file, line, what changed) and the test that failed, or "survived". For each survivor, say what it changes for a server, and which test, or which test in a virtual machine of `monados/modules/disks/vm-test/` (`server.nix`, `joined.nix`, `partner.nix`, `server.py`), would see it.

Rules: no `WebFetch`; no long test: nothing that starts a virtual machine or a benchmark (never run a `nixos-test-driver`); nothing written in any working tree.

### Reply M

**Six faults: two killed, four survived.** The survivors passed `lib.tests.disks` (57/57) and `lib.tests` (181/181). I aimed at spots that looked weakly tested, so this is not a kill rate for the whole change.

| # | Fault (`monados/modules/disks/`) | Result |
| --- | --- | --- |
| 1 | `server.nix:68`, `kind = lib.head fast` → `lib.head disks` | **survived** |
| 2 | `server.nix:70`, `slowest`: `== "hdd"` → `!= "hdd"` | **survived** |
| 3 | `server.nix:74`, `carrier`: sort by name removed | **survived** |
| 4 | `server.nix:500`, units to unlock: `optionals (!md) fast ++ large` → `if md then large else fast` | **survived** |
| 5 | `server.nix:427`, partner's `data` ends at `systemSize`, not `partnerSize` | `testLeavesThePartnerItsPartition` |
| 6 | `options.nix:119`, partner may be of the same kind as the fast disk | `testKeepsThePartnerAmongTheOtherDisks` |

**What each survivor changes**

No test in a virtual machine would see any of the four: their shapes never build the case.

- **4, the most serious:** with btrfs fast data and a large set, no `unlock-large-*` unit exists, so `/persist/large` never mounts at boot. `tiered` has this shape, but no test reads its units. `partner.nix` has large data only with md; `server.nix` has no large set.
- **1:** when the first disk listed is an HDD partner, the system and the fast data on NVMe lose `allowDiscards`, and the system mounts with `autodefrag`. Every fixture lists a fast disk first.
- **2:** a large set of SSD and HDD, which the options allow, mounts without `autodefrag`. Every large set tested is all HDD.
- **3:** from 11 disks, `disk-10` sorts before `disk-2`. `mkfs.btrfs` would then run before the other large disks are open, and the format would fail. I read this from disko's order and did not run it. The sort is older than this change, which only made it per set.

**Tests that would catch them**

I added one probe test per survivor to the copy. All four pass on the original code, and each fails on its own fault:

- **4:** the `unlock-*` names of `tiered` are `fast-0`, `fast-1`, `large-2`, `large-3`, `large-4`. This fits in `testMakesTheLargeDataOnTheSlowerDisks`.
- **1:** with `[ (hdd "none" "b") (nvme "a") ]`, partner `b`, on md: `allowDiscards` is true on both arrays, and `@root` has no `autodefrag`.
- **2:** with a large set of an SSD then an HDD, `/persist/large` has `autodefrag`.
- **3:** with two fast and nine large disks, the filesystem is made on `disk-9`.

**State**

- `vm-test/server.py` changed in the worktree during the trial, not by me. The rest of `monados/modules` still matched my copy at the last check.
- I wrote nothing in any working tree and started no virtual machine.
- The copy is restored, at `/home/andreaaazo/.claude/jobs/e59ad9c5/tmp/mutants`. The probes are in `kill.sh` beside it.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 | Accepted: `testTakesTheKindOfASetFromItsOwnDisks` | rerun in a scratch copy: red | `held:` `.claude/skills/revisiona/checklist.md`, "Tests", the conditions a fixture meets |
| M2 | Accepted: the same test, its mixed set | rerun: red | `held:` the same line |
| M3 | Accepted: `testMakesASetOnTheLastDiskThatDiskoOpens` | rerun: red | `held:` the same line |
| M4 | Accepted: `testUnlocksEveryDiskOfABtrfsSet` | rerun: red | `held:` the same line |

### To decide

| # | Question | Recommended | Answer of the user |
| --- | --- | --- | --- |
| 1 | Keep the guard in this increment? | yes | yes |
| 2 | Keep the three corrections to A's VM test here? | yes: one job runs both | yes, all three |
| 3 | Add to "Start and storage" of the checklist: a guard for a missing device is tried with the device dead while the system ran | yes; no case of `claude_docs/evals/`, whose first is not written | yes, added |
| 4 | Add to "Write and prove" of `/implementa`: a new test in a virtual machine is tried here once, in pieces of under two minutes | yes | yes, added |

### Rebuttal

None: no finding was rejected.

## Sources

- mdadm `4.6`: `Manage.c:1004`, `super1.c:1033-1040`, `Incremental.c:537`,
  `mdopen.c:270-271`, `mdadm.8.in:756-760,1365-1371,1425-1431,1444-1447`.
- Linux `6.18.68`: `drivers/md/raid1-10.c:125`; `v6.18`: `drivers/md/raid1.c`, `md.c`.
- disko `3e14a268`: `lib/types/gpt.nix:192-194`, `lib/types/mdadm.nix`, `lib/default.nix`.
- nixpkgs `23bf3288`; systemd `262.2`; btrfs-progs `7.3` and cryptsetup `2.8.8`, run in the
  virtual machines.
- The tools: nix of the machine, the pinned nix-unit, `task --dir .. check`,
  `task --dir .. test:unit`, `task --dir .. docs`, the test drivers of `#test-slice`, `gh`;
  2026-12-22.
