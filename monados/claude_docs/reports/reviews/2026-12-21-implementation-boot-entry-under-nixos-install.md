<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the boot entry under nixos-install, 2026-12-21

- Skill: /implementa
- Commit: `cc4f508b`, on `cdefc54e`.

## Agreed

- `claude_docs/reports/incidents/2026-12-21-monados-red-on-main-host-install.md`, action 1.
  Action 2, the installer's `writeKey`, is another work: until then the job ISO stays red.
- Level: full. `modules/boot/` is a critical part of `claude_docs/overview.md`.

## Points

1. Done. `modules/boot/seal.sh`, `step_entry`: `lsblk --properties-by blkid` for PARTN and
   PARTUUID; an empty PARTUUID, disk or PARTN stops the step.
   - Door: two-way. The entry holds the same values; a revert loses nothing.
   - The PARTUUID is checked first, unlike the text tried for the postmortem: an ESP
     outside a partition keeps its refusal, "the ESP needs GPT", exit 1.
   - Test: `test:host`, in the job VM (hosts). Its red: `monad-boot-seal: error: /dev/vdb1
     has no PARTUUID`, then `vader: failed`. No unit test runs `entry`.
   - Proof before the merge, in a scratch VM (nixpkgs' `vmTools`, OVMF, a GPT disk, udevd),
     the seal in a chroot with an empty `/run`, as `nixos-enter` leaves it:

     | Case | Before | After |
     | --- | --- | --- |
     | chroot, empty `/run` | the error of CI, exit 1 | the entry, on the ESP's PARTUUID |
     | the same, again | the same error | one entry, unchanged |
     | a stale entry on another partition | the same error, the stale entry kept | the stale entry deleted |
     | booted, udev's database there | the entry | the same entry |
     | a file system on no partition | refused, exit 1 | refused, exit 1 |
2. Done. `claude_docs/code/modules/boot.md`: `entry` runs under `nixos-install` too, and
   which tests run it there.

## Mutation trial

By a general-purpose subagent, in scratch copies. The unit tests saw none: `seal-test.nix`
leaves `entry` out. So each also ran in the scratch VM:

| # | Mutant, in `step_entry` | Scratch VM | Seen in CI by |
| --- | --- | --- | --- |
| M1 | PARTN without `--properties-by blkid` | killed: "finds no partition number", exit 70 | `test:host` (inferred) |
| M2 | PARTUUID without it | killed: the error of CI | `test:host`, run 50817688370 |
| M3 | no check of PARTUUID | killed: exit 70 instead of the refusal | nothing |
| M4 | no check of the disk | survived | nothing |
| M5 | no trim of PARTN | survived | nothing |
| M6 | the check of PARTN inverted | killed: exit 70 on a good ESP | `test:host`, `test:slice` (inferred) |

The author ran the survivors again:

- M4, accepted: killed by one more case, a partition through device-mapper, which has a
  PARTUUID and no parent disk. With the check, "lsblk finds no disk"; without it, the step
  deletes the stale entries, then fails on `/dev/`.
- M5, accepted: `lsblk` pads nothing. The two trims this change had moved went back where
  they were; the final code passed the scratch VM again.
- M3 and M4 have no test in the repo: an open point of `boot.md`.

## Surface

None: no port, unit, privilege, file or key changes. `entry` already ran as root, which
blkid needs to read the disk.

## Rollout

- A new machine takes it from the next ISO; an installed one at `nh os switch`, from
  `stable`. `stable` moves only to a commit green in monadOS, so not before action 2.
- The first rebuild signs GRUB's image again, as after any change to the seal (`seal.sh`,
  `inputs`).
- After the merge the owner reads the run of monadOS: VM (hosts) green; ISO still red, with
  `mkdir /mnt/persist/keys: file exists` alone.
- The signal to roll back: `monad-boot-seal: error` in VM (hosts) or VM (slices).

## Checks

- The fast checks: exit 0, 38 s, the postmortem's commit included.
- The unit tests: exit 0, 57 s; 148 of 148 in nix-unit, `test-seal` built.
- Only CI shows: `test:host` with the real `nixos-install`; `test:slice`, a rebuild on a
  booted machine with Secure Boot on and off.

## Verified

- On util-linux 2.42.4's source: PKNAME comes from sysfs (`lsblk.c`,
  `__process_one_device`); PARTN and PARTUUID from the partition table of the whole disk
  (`partitions.c`, `blkid_partitions_probe_partition`).
- udev and blkid give the same values on a GPT disk (scratch VM).
- `test:host` sees that `entry` passes, not where the entry points: the scratch VM did, as
  `test:slice` does once booted.
- Not verified: the real `nixos-install`; an NVMe disk; real firmware.

## Way back

Revert the commit; `nixos-install` fails again.

## Independent critique

- Level: full, because `modules/boot/` is a critical part of `claude_docs/overview.md`.

The mutation trial above is the only subagent of this run: 73441 tokens, 7 minutes. The
critics of `/revisiona` attack the code next.

## Sources

- util-linux v2.42.4: `misc-utils/lsblk.c`, `libblkid/src/partitions/partitions.c`; read on
  2026-12-21.
- nixpkgs of `flake.lock`: `pkgs/build-support/vm/default.nix`, the scratch VM.
- The logs of runs 50817688370, 50820649589 and 50842879079 of monadOS; read on 2026-12-21.
- `claude_docs/topics/release.md`, `claude_docs/code/tests.md`, at the commit above.
