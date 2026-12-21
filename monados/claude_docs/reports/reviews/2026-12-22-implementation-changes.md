<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of changes, 2026-12-22

- Skill: /implementa
- Commit: `cb78952`, the branch `worktree-incident-host-install`.

## Agreed

- `claude_docs/reports/reviews/2026-12-22-changes.md`, "ready with fixes", findings 1, 2
  and 3, the ones it left open.
- Level: full, the level of that review (`claude_docs/critique.md`).

## Points

1. Done. `modules/boot/seal-test.nix`: `test-seal` runs `entry` with stand-ins of `findmnt`,
   `lsblk` and `efibootmgr`, handed to `seal.nix` through its `pkgs`.
   - `lsblk` gives PARTN and PARTUUID only when asked `--properties-by blkid`, as with no
     udev database. Each case checks the exit code, the message and the calls that change
     the firmware.
   - Cases: no `monadOS` entry, the first install; a stale entry; the ESP's own entry before
     a stale one; no PARTUUID, no disk, no PARTN, where nothing is deleted or made.
   - Proof: green on this code; red on the `seal.sh` of `cdefc54`, with CI's error.
   - `claude_docs/code/modules/boot.md` names the test, and drops the open point on the
     refusals.
   - Door: two-way, a test.
2. Done. `boot.md`, "Benchmark": "a key typed before is lost" is back. Door: two-way.
3. Done. `modules/boot/seal.sh`, `--help`: exit 1 for an ESP with no PARTUUID, 70 for no disk
   or no partition number. Door: two-way, text. No test: a word-for-word one is what
   `claude_docs/code/tests.md` refuses; point 1 holds the codes.

## Mutation trial

M1 to M4 and M6 are those of `2026-12-21-implementation-boot-entry-under-nixos-install.md`.
N1 to N6 come from a general-purpose subagent, in scratch copies, on the first version of the
test. The author ran each again on the final one:

| # | Mutant, in `step_entry` | First version | Final version |
| --- | --- | --- | --- |
| M1, M2 | PARTN, PARTUUID without `--properties-by blkid` | killed | killed |
| M3, M4 | no check of PARTUUID, of the disk | killed | killed |
| M6 | the check of PARTN inverted | killed | killed |
| N1 | entries matched by `[0-9]`, not `[0-9A-F]` | survived | killed: the stale entry is `Boot000A` |
| N2 | no `monadOS` entry taken for a failed `grep` | survived | killed: the case of a first install |
| N3 | the loop ends at the ESP's own entry | survived | killed: the stale entry comes after it |
| N4 | no trim of PARTN | survived | survived |
| N5 | the return before the loop | killed | killed |
| N6 | `findmnt` without `--target` | survived | killed: the stand-in answers `/boot` only |

- N1, N2, N3 and N6: accepted, each with the case that kills it.
- N4: rejected. The trim is older than this work, `lsblk` 2.42.4 pads nothing, and
  efibootmgr 18 reads a padded number (the subagent's trial): the fault changes nothing.

## Surface

None. Only the seal's `--help` changes on a machine.

## Rollout

- With the fix, as `2026-12-21-implementation-boot-entry-under-nixos-install.md` says: the
  next ISO, or `nh os switch` once `stable` moves, after action 2 of the postmortem. The
  first rebuild signs GRUB's image again.
- The owner reads VM (hosts) of the merge commit: green. ISO stays red until action 2.
- The signal to roll back: `monad-boot-seal: error` in VM (hosts) or VM (slices).

## Checks

- The fast checks, `task --dir .. check`: exit 0, 46 s.
- The unit tests, `task --dir .. test:unit`: exit 0, 59 s; `test-seal` built, 148 of 148 in
  nix-unit. In CI they run on each pull request, so the new cases do too.
- Only CI shows: `test:host`, the real `nixos-install`.

## Verified

- The stand-in of `efibootmgr` prints entries in the form the real one gave in the scratch
  VM of the first implementation.
- The stand-ins show that the flag is passed, not that blkid answers: that VM did, and
  `test:host` will.
- Not verified: the real `nixos-install`; an NVMe disk; real firmware.

## Way back

Revert the commit: the fix stays, its test goes.

## Independent critique

- Level: full, the level of the review this run answers.

No critic ran: the run makes the fixes of a review "ready with fixes", which need no new
review. The mutation trial was its only subagent: 71066 tokens, 2 minutes.

## Sources

- `modules/boot/seal.nix`, `writeShellApplication` with `inheritPath = false`: the stand-ins
  are the only `lsblk`, `findmnt` and `efibootmgr` the seal finds.
- nixpkgs `23bf328`, util-linux 2.42.4, efibootmgr 18, the pins of `flake.lock`; read on
  2026-12-22.
