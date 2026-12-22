<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of modules-disks, 2026-12-22

- Skill: /implementa
- Commit read: `5d70c7a`, in the worktree `server-disks-a`.

## Agreed

- `claude_docs/reports/reviews/2026-12-22-modules-disks.md`, findings 1, 2, 3, 4, 5, 7, 8
  and 9. 6 was fixed in that review, and 10 is the user's decision.
- Level: full, the level of that review.

## Points

| # | Done | Files | Proof |
| --- | --- | --- | --- |
| 1, disko by path | yes | `server.nix` | `testFormatsWhatAServerNeeds`, red with each of the three partitions left to its label |
| 2, the format guard | yes, changed | `server.nix` | `testFormatsNothingTwiceOnAServer`; each branch run; red without the assembly |
| 3, the passphrase | yes, changed | `server.nix` | run twice on images: one keyslot added, then none; an empty or cut file stops |
| 4, hooks and unit whole | yes | `tests.nix` | 14 faults of secrets, prompt and unit rerun: all red |
| 5, the race | yes | `server.py` | only CI |
| 7, the link of the device | yes | `server.nix`, `disks.md` | red without it |
| 8, `layout.json` | yes | `server.nix` | `testWritesTheLayoutForItsProgram`, red with labels |
| 9, `duration=` | yes | `server.py` | the drivers build; only CI runs it |

- Every door is two-way: no server exists (ADR 0039).
- 2 differs from the review in three points:
  - A format cut halfway stops, not formatted again: a whole member with a bad block
    reads the same.
  - `head` reads integrity's signature, not `blkid -p`, whose exit 2 also means a device
    that does not open (`blkid.c:531-534`).
  - Added, not in the review: an array whose members hold an md superblock is assembled.
    disko would run `mdadm --create --assume-clean` over them (`mdadm.nix:64-73`), and
    could trust a stale disk.
- 3 uses disko's `additionalKeyFiles`, which tries the passphrase before it adds it, not
  `systemd-cryptenroll`: the copy of the stick is gone.
- Added to the VM tests: each install runs `format` twice, and must keep its
  files and its passphrase.
- What the VM tests replace: the stick is a virtio disk; `IN_DISKO_TEST` skips the
  install's prompt; the node gives the mounts; the replace and the join are by hand.

## Mutation trial

| # | Fault | Result |
| --- | --- | --- |
| 1 | an md member on the raw partition | survived; killed now by `testFormatsWhatAServerNeeds` |
| 2 | the fast LUKS without discards | survived, unseen in CI too; killed now by the same test |
| 3 | the fast member on the system's partition | survived; killed now by the same test |
| 4 | the fast data `single` | survived; killed now by the same test |
| 5 | the array's guard inverted | killed by `testFormatsNothingTwiceOnAServer` |
| 6 | no recovery passphrase on the system | killed by `testFormatsWhatAServerNeeds` |

## Surface

| Entry | Need | Threat | Test |
| --- | --- | --- | --- |
| `unlock-fast-<n>`, wanted by its mapped device | 7 | none new: the same unit and key | `testKeepsTheDataMountedWhenADiskDies` |
| `/tmp/stick.key`, on the installer | gone | a copy of the key | `testFormatsNothingTwiceOnAServer` |

## Rollout

No host has the server layout. After the merge, `VM (slices)` runs both tests first; a red
names its test: fix forward.

## Checks

- The fast checks: passed. The unit tests: 139 passed, 0 failed. The test drivers build.
  vader's toplevel and disko script are unchanged, `5zn0684w…` and `ig8w5a4g…`.
- Only CI: both VM tests. A red of 5 is the degraded mount stopped; of 2 and 3, "a second
  format made another recovery passphrase", or a missing `formatted` file.

## Verified

- On images, with the pinned `cryptsetup`: the passphrase, as typed, opens both LUKS.
- The branches of 2 ran with stand-ins for `integritysetup` and `mdadm`, on a crafted
  superblock; the real `mdadm --examine` exits 1 with no md superblock.
- Not verified:
  - both VM tests, never run whole;
  - a second `format` over mounted disks: disko's source skips what exists;
  - the array assembled after a restart of the ISO: should udev do it at the same moment,
    the hook may stop, and a new run goes on.
- Found, not fixed: the wrong key after a restarted ISO, in the open points of `disks.md`.

## Way back

Revert the commit: no server is formatted.

## Independent critique

- Level: full. No critic ran here: this run makes the fixes of a second review, which no
  third one follows.
- Mutation trial M: general-purpose, in its own scratch copy, before the tests that kill
  its survivors.
- Count M: 4 findings: 4 accepted, 0 rejected, 0 to decide; 0 withdrawn after the
  rebuttal. Cost: 96876 tokens, 4 minutes.
- Proposal: a line of "Tests" in `.claude/skills/revisiona/checklist.md`, for M1 to M4 and
  finding 4: "A test of what the code writes (a setting, a hook, a unit) compares it
  whole, as a literal: a filter or one picked field lets the rest change unseen." Answer:
  "Sì, aggiungila (Recommended)". No case in `claude_docs/evals/`: the server is not on the
  default branch yet.

### Brief M

You run a mutation trial on a change to the monados project (a NixOS flake). Reply in at most 400 words.

#### Read first
- `/home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-a/monados/CLAUDE.md`.
- The worktree of the work: `/home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-a`, with what is not committed yet (`git -C <worktree> diff HEAD`). The change acts on the server's disk layout, `monados/modules/disks/server.nix`: each partition addressed by `<device>-part<k>` for disko too, the hook that formats a dm-integrity member only when nothing is there, the hook that assembles an existing md array before disko would create it, the recovery passphrase enrolled by disko's `additionalKeyFiles`, and the unit `unlock-fast-<n>`. Its unit tests are the server's, in `monados/modules/disks/tests.nix`.

#### The task
1. Copy the worktree, without `.git`, into a new folder of your own made with `mktemp -d` under `/home/andreaaazo/.claude/jobs/5bcfe155/tmp/` (for example `rsync -a --exclude .git`), and keep every file you write inside it. Never write in the worktree. Never `cd` into the copy: the shell's mise hook rejects it, so use absolute paths.
2. Make six small faults, one at a time, in the copy's `monados/modules/disks/server.nix`, where this change acts: a value changed, a condition inverted, an element left out. Prefer what changes a formatted server, its data or its secrets.
3. On each fault, run the whole unit-test suite of the copy with the pinned nix-unit:
   - `nix --extra-experimental-features 'nix-command flakes' build --no-link --print-out-paths --inputs-from path:<copy>/monados 'nixpkgs#nix-unit'`;
   - then `<path>/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake 'path:<copy>/monados#lib.tests'`.
   Use one copy per fault and run up to three at the same time.
4. Return a table: the fault (file, line, what changed) and the test that failed, or "survived". For each survivor, say what it changes for a server, and which test, or which test in a virtual machine of `monados/modules/disks/vm-test/` (`server.nix`, `joined.nix`, `server.py`), would see it.

Rules: no `WebFetch`; no long test: nothing that starts a virtual machine or a benchmark (never run a `nixos-test-driver`); nothing written in any working tree.

### Reply M

Two of the six faults were caught and four survived. The unchanged copy passes 139/139, and every survivor also passed 139/139. No virtual machine was started: what one would see is read from its script and disko's source.

All faults are in `monados/modules/disks/server.nix`.

| # | Line | Change | Result |
| --- | --- | --- | --- |
| F1 | 92 | `member`: `device = opened set disk` → `held` | **survived** |
| F2 | 146 | `keyed`: `base.settings //` left out | **survived** |
| F3 | 263 | `dataContent` on md: `member "fast"` → `member "system"` | **survived** |
| F4 | 270 | fast btrfs: `-d raid1` → `-d single` | **survived** |
| F5 | 116 | `array` hook: `[ ! -e /dev/md/… ]` → `[ -e … ]` | `disks.testFormatsNothingTwiceOnAServer` |
| F6 | 204 | `systemLuks`: `additionalKeyFiles = [ ]` | `disks.testFormatsWhatAServerNeeds` |

**Survivors**
- **F1**: disko passes the raw partitions to `mdadm --create`, not the dm-integrity devices. dm-integrity already holds them, so the install should fail as busy. `install()` in `server.py` would see it, in both `server.nix` and `joined.nix`.
- **F2**: the fast LUKS loses `allowDiscards`, so disko's `--persistent` open stores no discard flag. Neither `unlock-fast-<n>` nor the md crypttab line asks for discards, so the fast data never gets TRIM. A SATA SSD also loses `bypassWorkqueues` while disko has it open. **No unit or VM test sees this**: `replace()` passes its own `--allow-discards --persistent`.
- **F3**: on an md server, the data partition runs the hook of `part2`. On a server alone, whichever member runs second finds `integrt` without an md superblock and exits 1, so the install aborts. Only `joined.nix` would see it, in `install()`.
- **F4**: file data has one copy while metadata has two, so a dead disk loses files. `server.nix` would see it: `btrfs_leg()` needs a scrub with corrected errors and none uncorrectable.

**To close them**, all in `testFormatsWhatAServerNeeds` (`tests.nix:940`):
- F1, F3: compare `name` and `device` of the `system` and `data` members, on `alone` too.
- F2: add `settings.allowDiscards` to `keys` (line 971).
- F4: compare the carrier's whole `extraArgs`; line 966 keeps only the `/dev/mapper/` entries, so it drops the profiles.

F2 matters most, because CI's long tests would miss it too.

I wrote nothing in the worktree. During the run, `claude_docs/code/modules/disks.md` and ADR 0045 changed there, not by me; the code I tested still matches it. I deleted the copies; the logs are in `/home/andreaaazo/.claude/jobs/5bcfe155/tmp/mutation.OBUe1I/`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 | Accepted: the name and the device of each member as literals | the mutant rerun: red | `bar:` "compares it whole" |
| M2 | Accepted: the whole `settings` of each LUKS | the mutant rerun: red | `bar:` the same line |
| M3 | Accepted: the members of a server alone too | the mutant rerun: red | `bar:` the same line |
| M4 | Accepted: the whole `extraArgs` of the fast btrfs | the mutant rerun: red | `bar:` the same line |

### Rebuttal

None: no finding was rejected.

## Sources

- disko `a4a30114`: `lib/types/gpt.nix:80-93,282-323`, `lib/types/luks.nix:256-280`,
  `lib/types/mdadm.nix:63-80`, `lib/types/btrfs.nix:152-180`.
- util-linux `2.42.4`: `misc-utils/blkid.c:528-594`. mdadm `4.6`: `Assemble.c:337`,
  `Examine.c:55-76`. cryptsetup `2.8.8`: `src/integritysetup.c:209-223`.
- systemd `v262.2`: `src/core/unit-dependency-atom.c:54-75`, `src/core/unit.c:2809-2814`.
- Binaries run: cryptsetup `2.8.8`, mdadm `4.6`; nix-unit through `task --dir .. test:unit`;
  2026-12-22.
