<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of modules-disks, 2026-12-22

- Skill: /implementa
- Commit read: `6f584d7`, in the worktree `server-disks-a`.

## Agreed

- `claude_docs/reports/reviews/2026-12-21-modules-disks.md`, findings 1 to 10; and two
  defects found in this run, 13 and 14, asked of the user: "Li correggo in questo giro?"
  Answer: "Sì, entrambi ora (Recommended)".
- Level: full, the level of that review.

## Points

| # | Done | Files | Proof |
| --- | --- | --- | --- |
| 1, the recovery | yes | `server.nix` | the hook's commands run on two images with the pinned binaries: both open; the unit test is red with the whole stick |
| 2, the mismatches | yes | `server.py` | the kernel prints them first (`dm-integrity.c:4077-4079`); only CI |
| 3, one passphrase | yes | `server.nix` | red without the shared enrollment, and without `password-cache` on `md` |
| 4, R4 on the real enrollment | yes | `server-nodes.nix`, `server.py` | only CI: the printed passphrase is typed |
| 5, members by path | yes | `server.nix`, the node `renewed`; ADR 0049 | red with labels, and without `priority` |
| 6, the timer | yes | `server.py` | only CI: 45 seconds |
| 7, `single` chunks | yes | `server.py` | only CI: 640 MiB, past the 10% of a chunk (`volumes.c:5488`) |
| 8, six survivors | yes | `tests.nix`, `server.nix` | red for four; the LVM rules and `dm_mod` left the code: `luksroot.nix:344,373` sets both |
| 9, the discards | yes | `disks.md` | field 4 was the cause; dm-integrity does skip discarded blocks (`dm-integrity.c:1424-1476`) |
| 10, the fast data read | yes | `server.py` | only CI |
| 13, a dead disk unmounts the fast data | yes | `server.nix` | red with `bindsTo`, with a restart, or before `cryptsetup.target` |
| 14, a second format wipes | yes | `server.nix` | red without the guard |

- Every door is two-way: no server exists (ADR 0039).
- 13: crypttab's unit has `BindsTo` on its partition. When the disk dies, systemd stops
  it, the mapped device, its aliases and the mount (`transaction.c:1135-1222`): against
  R2. The fix asked, a mount by label, fails, since the aliases stop too:
  `unlock-fast-<n>` is the same unit with `Requires`. Reproduced with stand-in units:
  bound, all stop; required, all stay.
- 14: disko's `format` promises to make only what is missing. `integritysetup dump` now
  guards the format; `destroy` erases that superblock through `wipefs`, tried on an image.
- What the VM tests replace: the stick is a virtio disk; `IN_DISKO_TEST` skips the
  install's prompt; the node gives the mounts; the replace and the join are by hand.

## Mutation trial

| # | Fault | Result |
| --- | --- | --- |
| 1 | a passphrase per LUKS | survived; killed now by `testFormatsWhatAServerNeeds`, and in the VM by the data LUKS opened with the printed one |
| 2 | the wrong unlock key | killed by the same test |
| 3 | `data = 4` | killed by it and `testMountsTheDataOfAServerWithoutWaiting` |
| 4 | no `priority` | killed by the same test |
| 5 | no `password-cache` | killed by `testMountsTheDataOfAServerWithoutWaiting` |
| 6 | `md`'s integritytab on the system's partition | survived; killed now by `testOpensEveryIntegrityInTheInitrd` |

## Surface

| Entry | Need | Threat | Test |
| --- | --- | --- | --- |
| `unlock-fast-<n>`, root, for crypttab's unit | 13 | none new: the same program and options | `testKeepsTheDataMountedWhenADiskDies` |
| `/tmp/recovery`, 0600, on the installer | 3 | gone with the ISO's memory | formats test |

## Rollout

No host has the server layout. After the merge, `VM (slices)` runs both tests first; a red
names its test: fix forward.

## Checks

- The fast checks: passed. The unit tests: 138 passed, 0 failed. vader's toplevel is
  unchanged, `5zn0684w…`.
- Only CI: `disks-server` and `disks-joined`.

## Verified

- Not verified: both VM tests, never run whole; `unlock-fast-<n>` on a machine, whose text
  `systemd-analyze verify` 262.2 accepts.
- Found, not fixed: a `format` run again stops at the enrollment with a new
  `/tmp/fast.key`, which a later `--mode mount` would put over the right one; the recovery
  passphrase still opens the data. The workstation's bulk disk does the same.

## Way back

Revert the commit: no server is formatted.

## Independent critique

- Level: full. No critic ran here: the two critics of `/revisiona` read this change.
- Proposals: two lines of `.claude/skills/revisiona/checklist.md`, what stops a service
  and a destructive step run twice, for 13 and 14. Answer: "Sì, entrambe (Recommended)".
  No case in `claude_docs/evals/`: the server is not on the default branch yet.
- Mutation trial M: general-purpose, in its own scratch copy, before 13 and 14.
- Count M: 2 findings: 2 accepted, 0 rejected, 0 to decide; 0 withdrawn after the
  rebuttal. Cost: 86112 tokens, 8 minutes.

### Brief M

You run a mutation trial on a change to the monados project (a NixOS flake). Reply in at most 400 words.

#### Read first
- `/home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-a/monados/CLAUDE.md`.
- The worktree of the work: `/home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-a`, with what is not committed yet (`git -C <worktree> diff HEAD`). The change fixes the server's disk layout in `monados/modules/disks/server.nix`: the recovery passphrase made once and enrolled on every LUKS by `systemd-cryptenroll --password` from a copy of the stick's first 4096 bytes, the members found by `<device>-part<k>` with the partition order pinned by `priority`, `password-cache=yes` in crypttab, and the unit tests at the end of `monados/modules/disks/tests.nix`.

#### The task
1. Copy the worktree, without `.git`, into a new folder of your own under `/home/andreaaazo/.claude/jobs/5bcfe155/tmp/` (for example `rsync -a --exclude .git`). Never write in the worktree. Never `cd` into the copy: the shell's mise hook rejects it, so use absolute paths.
2. Make four to six small faults, one at a time, in the copy's `monados/modules/disks/server.nix`, where this change acts: the recovery and its enrollment, the partition numbers and paths, crypttab, integritytab. A value changed, a condition inverted, an element left out.
3. On each fault, run the whole unit-test suite of the copy with the pinned nix-unit:
   - `nix --extra-experimental-features 'nix-command flakes' build --no-link --print-out-paths --inputs-from path:<copy>/monados 'nixpkgs#nix-unit'`;
   - then `<path>/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake 'path:<copy>/monados#lib.tests'`.
   Restore the file before the next fault.
4. Return a table: the fault (file, line, what changed) and the test that failed, or "survived". For each survivor, say what it changes for a server, and which test, or which test in a virtual machine of `monados/modules/disks/vm-test/` (`server.nix`, `joined.nix`, `server.py`), would see it.

Rules: no `WebFetch`; no long test: nothing that starts a virtual machine or a benchmark (never run a `nixos-test-driver`); nothing written in any working tree.

### Reply M

#### Mutation trial on `monados/modules/disks/server.nix`: 4 of 6 faults caught, 2 survived

The baseline passed (137/137). I put each fault into a copy of the worktree, ran the whole suite with the pinned nix-unit 2.35.1 (`/nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1`), then restored the file. The copy and the trial script are in `/home/andreaaazo/.claude/jobs/5bcfe155/tmp/trial.woe2Q1/`. The worktree is unchanged (checked with `cmp`).

| # | Line: fault | Result |
|---|---|---|
| F1 | 103: removed the guard `[ -e ${recovery} ] \|\|` | **survived** |
| F2 | 126: `enroll device installKey` → `stickKey` | testFormatsWhatAServerNeeds |
| F3 | 47: `data = 3` → `4` | testFormatsWhatAServerNeeds, testMountsTheDataOfAServerWithoutWaiting |
| F4 | 265: removed `priority = numbers.system` | testFormatsWhatAServerNeeds (`numbers`) |
| F5 | 339: removed `,password-cache=yes` (btrfs crypttab) | testMountsTheDataOfAServerWithoutWaiting |
| F6 | 316: integritytab `partition parts.${set}` → `partition "system"` | **survived** |

#### Survivors

**F1: every LUKS gets its own passphrase.**
- **What changes for a server:** each enrollment writes a new `/tmp/recovery`. Only the passphrase of `/dev/md/system` is printed, because its hook prints right after enrolling. The fast-data LUKS (`fast-0`/`fast-1`, or md `fast`) end up with passphrases nobody kept. If `/persist/keys/fast.key` is lost, the fast data cannot be recovered, and nothing reports it.
- **Why the tests miss it:** the unit test only checks that each hook contains "/tmp/recovery". The VM test misses it too: `server.py` types the recovery only at the system prompt (`boot(renewed, typed=recovery)`), and the fast LUKS open with the key file.
- **What would see it:**
  - In `server.py`, after `install`: `cryptsetup open --test-passphrase` on `virtio-a-part3` and `virtio-b-part3` with the printed passphrase.
  - Or a unit test that requires `[ -e /tmp/recovery ] ||` before the generation in every hook.

**F6: md fast integritytab points at the system partition (`-part2`).**
- **What changes for a server:** install still works, because `open` still uses `parts.fast`. At boot the initrd maps `integrity-fast-N` onto the partition `integrity-system-N` already holds. So `md_fast` most likely never assembles and `/persist/fast` (nofail) stays unmounted, or the two arrays get mixed up.
- **Why the tests miss it:** the md unit test compares only the first column of the integritytab, and the full-text test covers the btrfs stack only.
- **What would see it:**
  - `joined.nix` (md stack): its first `boot(machine)` waits for `persist-fast.mount` and should fail there. Not run here, per the rules.
  - In unit tests: an expected full integritytab text for the md stack (`integrity-fast-0 …-part3`).

#### Something I overwrote outside my folder

My first script ran in the shared folder `/home/andreaaazo/.claude/jobs/5bcfe155/tmp/` and picked up a stale `server.nix.orig` that another session had left there. I discarded that run and redid everything in my own folder. In the process I overwrote two files that were already there:
- `tmp/scripts/run.sh`: the earlier contents cannot be recovered.
- `tmp/nu.path`: it now holds the nix-unit path above.

I also deleted my discarded copy, `tmp/mut.hHZ0`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 | Accepted: the guard asserted, and the data LUKS opened in the VM test | the mutant rerun: red | `held:` `claude_docs/principles.md`, principle 4 |
| M6 | Accepted: `md`'s integritytab as a literal | the mutant rerun: red | `held:` principle 4 |

### Rebuttal

None: no finding was rejected.

## Sources

- systemd `v262.2`: `src/cryptsetup/cryptsetup-generator.c:503-564`,
  `src/shared/generator.c:910-989`, `src/core/transaction.c:1135-1222`,
  `src/core/device.c:990-1020`, `src/core/mount.c:137-180,355-385`,
  `src/cryptenroll/cryptenroll-password.c:207`, `rules.d/64-btrfs.rules.in`.
- Linux `6.18.68`: `drivers/md/dm-integrity.c:1424-1476,4076-4084`,
  `fs/btrfs/volumes.c:5472-5491,6138-6159`, `fs/btrfs/extent-tree.c:4494-4506`.
- disko `a4a30114`: `lib/types/gpt.nix:11,244-247`, `docs/reference.md:26`,
  `disk-deactivate/disk-deactivate.jq`. nixpkgs `23bf3288`: `luksroot.nix:342-373`,
  `tasks/lvm.nix:45-47`. btrfs-progs `v7.3`: `cmds/filesystem.c:399-402`.
- Binaries run: cryptsetup `2.8.8`, systemd `262.2`, util-linux `2.42.4`; the user manager
  of the machine, systemd `259`; nix-unit through `task --dir .. test:unit`; 2026-12-21
  and 2026-12-22.
