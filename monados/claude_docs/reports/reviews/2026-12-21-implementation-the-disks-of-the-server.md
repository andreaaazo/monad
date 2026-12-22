<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the disks of the server, 2026-12-21

- Skill: /implementa
- Commit read: `be2d3da`, in the worktree `server-disks-a`.

## Agreed

- `claude_docs/reports/designs/2026-12-20-the-disks-of-the-server-4.md`, increment A, with
  the guards of `crypttab.nix` and `layout.nix` it took from 0; ADR 0044 gave the slices
  job its time.
- Level: full: `modules/disks/` is a critical part, and a formatted layout is one-way.

## Points

| Point | Done | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| `monad.disks.server`, its refusals | yes | `options.nix` | two-way: no server exists (ADR 0039) | six refusal tests, red with the `apply` emptied (nix-unit) |
| Guards, `shared.nix` | yes | `layout.nix`, `crypttab.nix`, `shared.nix` | two-way | vader's toplevel `5zn0684w…` and disko script `ig8w5a4g…` equal |
| Layout: integrity, md, LUKS, stick, fast set, ESPs, names, mounts, JSON | yes | `server.nix`, `keys.nix` | one-way once a server is formatted | names, stick, `nofail`, NOCOW, JSON, formats: each red on its fault |
| `mdadm.conf`, integrity in the initrd, masks | yes | `server.nix` | two-way | red without `CREATE`, without `nofail`, without the initrd mask |
| VM tests | written | `vm-test/server.nix`, `joined.nix`, `server-nodes.nix`, `server.py`, `flake-modules/vm-tests.nix` | two-way | only CI: `VM (slices)`; its red names `disks-server` or `disks-joined` |
| ESP mount points as an option | no | — | — | no reader before the boot slice (principle 10) |

- Fixed here, as the design left them open: LUKS `fast-<n>`, `/persist/fast`,
  `/boot/esp-<n>`, `--bitmap=internal` (disko answered mdadm's prompt "y"), 4096 bytes
  and 10 s for the stick, `usb_storage` and `uas` in the initrd.
- Docs: `claude_docs/code/modules/disks.md` (budget 2900, the user decided); ADRs 0037 and
  0041, `Details:`; `docs/options.md` regenerated.

## Mutation trial

| # | Fault | Result |
| --- | --- | --- |
| 1 | `level = 0` | survived; killed now by `testFormatsWhatAServerNeeds` |
| 2 | discards on `nvme` only | survived; killed now by `testOpensEveryIntegrityInTheInitrd`, its `ssd` case |
| 3 | the btrfs RAID1 on the wrong disk | survived; killed now by `testFormatsWhatAServerNeeds` |
| 4 | `usb_storage` left out | survived; killed now by `testFormatsWhatAServerNeeds` |
| 5 | the fast key not enrolled | survived; killed now by `testFormatsWhatAServerNeeds` |
| 6 | alone without `md` allowed | killed by `testKeepsTheDataOfAServerAloneOnMd` |

## Surface

| Entry | Need | Threat | Test |
| --- | --- | --- | --- |
| initrd: `systemd-integritysetup`, its generator, `dm_integrity`, LVM's udev rules | integrity under md (ADR 0041) | none new: systemd's code | integrity test |
| initrd: `usb_storage`, `uas` | the stick (ADR 0037) | a USB device read at boot | formats test; `/security-analizza` before a real server |
| mdmonitor runs `logger` as root | NixOS's warning, events in the journal | an absolute store path | logger test |
| `/etc/monad-disks/layout.json`, a link to the store | the program of C | devices and the stick's PARTUUID, already in the store | JSON test |

## Rollout

- No host has the server layout (ADR 0039): the release reaches no machine; vader is
  unchanged.
- After the merge, `VM (slices)` runs both tests first: their timeouts, 15 and 10 minutes,
  with today's 15, keep within 55 (ADR 0044). A red names its test: a fix forward.

## Checks

- The fast checks: passed. The unit tests: 137 passed, 0 failed.
- Only CI: `disks-server` and `disks-joined`.

## Verified

- On the PC, with the user's yes, then withdrawn ("niente test in locale lunghi"): the
  install with integrity, md, LUKS by the stick and btrfs RAID1, and a boot with the stick:
  `md_system` named, the integrity units, `logger` on `NewArray`.
- Not verified: every other step of both tests. Its first run read no mismatch on a
  corrupted leg, since dm-integrity skips discarded blocks; the test now corrupts a block
  the file wrote, never run.
- `nofail` in `integritytab` is read by the generator only (`integritysetup-generator.c`,
  systemd 262.2), read in its source.

## Way back

Revert the commit: no server is formatted.

## Independent critique

- Level: full. No critic ran here: the two critics of `/revisiona` read this change.
- Mutation trial M: general-purpose, in its own scratch copy.
- Count M: 5 findings: 5 accepted, 0 rejected, 0 to decide; 0 withdrawn after the
  rebuttal. Cost: 74302 tokens, 6 minutes.

### Brief M

You run a mutation trial on a change to the monados project (a NixOS flake). Reply in at most 400 words.

#### Read first
- `/home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-a/monados/CLAUDE.md`.
- The worktree of the work: `/home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-a`, with what is not committed yet (`git -C <worktree> diff`, and the new files `git -C <worktree> status --short` lists as `A`). The change adds the server's disk layout: `monados/modules/disks/server.nix`, `shared.nix`, the option `monad.disks.server` in `options.nix`, and its unit tests at the end of `monados/modules/disks/tests.nix`.

#### The task
1. Copy the worktree, without `.git`, into a new folder of your own under `/home/andreaaazo/.claude/jobs/5bcfe155/tmp/` (for example `rsync -a --exclude .git`). Never write in the worktree. Never `cd` into the copy: the shell's mise hook rejects it, so use absolute paths.
2. Make four to six small faults, one at a time, in the copy's `monados/modules/disks/server.nix` or `options.nix` (the server's part): a value changed, a condition inverted, an element left out. Prefer places that change what a formatted server or its boot gets.
3. On each fault, run the whole unit-test suite of the copy with the pinned nix-unit:
   - `nix --extra-experimental-features 'nix-command flakes' build --no-link --print-out-paths --inputs-from path:<copy>/monados 'nixpkgs#nix-unit'`;
   - then `<path>/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake 'path:<copy>/monados#lib.tests'`.
   Restore the file before the next fault.
4. Return a table: the fault (file, line, what changed) and the test that failed, or "survived". For each survivor, say what it changes for a server, and which test, or which test in a virtual machine of `monados/modules/disks/vm-test/` (`server.nix`, `joined.nix`, `server.py`), would see it.

Rules: no `WebFetch`; no long test: nothing that starts a virtual machine or a benchmark (never run a `nixos-test-driver`); nothing written in any working tree.

### Reply M

## Mutation trial: unit tests caught 1 of 6 faults

Baseline: 136/136 passed. I used nix-unit 2.35.1 (`/nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1`), built from the copy's pinned nixpkgs. The copy is at `/home/andreaaazo/.claude/jobs/5bcfe155/tmp/mut`. Each fault was applied alone, the whole suite was run, and the file was restored and checked with `cmp`. Nothing was written in the worktree and no virtual machine was started.

| # | Fault | Result |
|---|---|---|
| F1 | server.nix:79 `level = 1` → `0` | survived |
| F2 | server.nix:61 `kind.type != "hdd"` → `== "nvme"` | survived |
| F3 | server.nix:160 `disk == carrier` → `!=` | survived |
| F4 | server.nix:262 `"usb_storage"` removed | survived |
| F5 | server.nix:102 `additionalKeyFiles = [ installKey ]` → `[ ]` | survived |
| F6 | options.nix:114 alone-without-md check → `false` | failed: `testKeepsTheDataOfAServerAloneOnMd` |

## What each survivor does to a server, and what would see it

- **F1:** the system array, and `md_fast` on md, become RAID0, so one dead disk loses everything.
  - VM: `disks-server` catches it through `grep '^md_system : active raid1'` in `server.py`.
  - Unit test to add: assert `devices.mdadm.*.level == 1`.
- **F2:** an `ssd` server opens dm-integrity without `--allow-discards`, both at format and through the initrd's integritytab, so TRIM never reaches the SSD.
  - VM: none sees it, because every VM disk is typed `nvme`.
  - Unit test to add: an `ssd` case in `testOpensEveryIntegrityInTheInitrd`.
- **F3:** on the btrfs stack, the RAID1 filesystem moves to disk-0, and its device list repeats `fast-0` instead of naming `fast-1`. Formatting fails, or leaves a filesystem without RAID1. disk-1 gets no filesystem.
  - VM: `disks-server` breaks already when evaluating `server-nodes.nix` (the carrier's `content` is null), and the install would fail too.
  - Unit test to add: assert that only the last disk's data LUKS holds the `@fast` btrfs, with the other members in its `extraArgs`.
- **F4:** a real server's initrd cannot see the USB stick. nixpkgs' default initrd modules leave out `usb_storage` (`nixos/modules/system/boot/kernel.nix`). After the 10 s `keyFileTimeout`, every boot asks for the passphrase, so an unattended reboot blocks.
  - VM: none sees it, because the stick is a virtio disk (`emptyDiskImages` in `server-nodes.nix`) and not USB.
  - Unit test to add: assert `usb_storage` and `uas` in `availableKernelModules`, next to the `dm_integrity` check.
  - VM fix: attach the stick as QEMU `usb-storage` on an xhci controller.
- **F5:** the fast LUKS never enrolls `/tmp/fast.key`, yet the key is still installed at `/persist/keys/fast.key` and named in crypttab. Opening the fast data fails, and `nofail` hides it: `/persist/fast` never mounts.
  - VM: `boot()` in `server.py` waits for `persist-fast.mount` and times out, in both `disks-server` and `disks-joined`.
  - Unit test to add: assert that the fast LUKS' `additionalKeyFiles` holds the install key.

The unit tests cover names, the refusals, `nofail` and the stick settings well. They miss what gets formatted (RAID level, which disk carries the btrfs, enrolled keys) and the hardware an initrd needs. F1, F3 and F5 are left to the virtual-machine tests in CI. Nothing catches F2 and F4 today.

The `tmp/` folder is shared with other sessions: another trial's `server.orig`, `options.orig` and `mut1.log` are there. My files (`mut/`, `run.sh`, `*.nix.orig`, `base.log`, `F1.log`–`F6.log`) were all created in this run and clash with nothing.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 | Accepted: `testFormatsWhatAServerNeeds`, false with `level = 0` | rerun in a scratch copy | `held:` `claude_docs/principles.md`, principle 4 |
| M2 | Accepted: the `ssd` case, false with discards on `nvme` only | rerun | `held:` principle 4 |
| M3 | Accepted: `testFormatsWhatAServerNeeds`, false with the carrier inverted | rerun | `held:` principle 4 |
| M4 | Accepted: the same test, false without `usb_storage`; the VM's stick stays virtio, an open point | rerun | `held:` principle 4 |
| M5 | Accepted: the same test, false with no key enrolled | rerun | `held:` principle 4 |

### Rebuttal

None: no finding was rejected.

## Sources

- nixpkgs `23bf3288`: `nixos/modules/system/boot/luksroot.nix:25-53,168-196`,
  `tasks/swraid.nix:10-100`, `system/boot/systemd/dm-verity.nix:15-45`,
  `system/boot/systemd/initrd.nix:313-319`, `lib/systemd-unit-options.nix:60-72`,
  `virtualisation/qemu-vm.nix:80-112,310-325,1378-1392`,
  `lib/test-driver/src/test_driver/driver.py:199-201,314,465`.
- disko `a4a30114`: `lib/types/mdraid.nix`, `mdadm.nix`, `luks.nix:20-48,195-290`,
  `lib/default.nix:460-560`.
- systemd `v262.2`: `src/integritysetup/integritysetup-generator.c:31-124`,
  `integrity-util.c:92`; the man page `integritytab.5`. mdadm `4.6`:
  `udev-md-raid-assembly.rules:42`. cryptsetup `2.8.8`: `integritysetup --help`,
  `integritysetup.8:53`.
- The tools: nix of the machine, the pinned nix-unit through `task --dir .. test:unit`,
  `task --dir .. check`, the test drivers of `#test-slice` run on the PC; 2026-12-21.
