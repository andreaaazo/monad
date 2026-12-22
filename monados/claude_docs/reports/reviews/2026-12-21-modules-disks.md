<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of modules-disks, 2026-12-21

- Skill: /revisiona
- Commit read: `81773f6`, increment A of
  `claude_docs/reports/designs/2026-12-20-the-disks-of-the-server-4.md`, in the worktree
  `server-disks-a`, on `be2d3da`.

## Verdict

Not ready: findings 1 and 2 are blocking: a real server's install stops at the recovery
key, and `disks-server` fails in CI. Level: full; the first review of this work.

## Findings

"Critic" read the first half of the checklist, "critic A" the second.

1. Blocking, reproduced; critic and critic A. `shared.nix:60` enrolls the system's
   recovery key through disko, which unlocks with the whole stick partition
   (`luks.nix:276-283`), while LUKS took its first 4096 bytes: `systemd-cryptenroll`
   refuses, and the install stops with the stick as the only key. Fix: the system LUKS
   without `enrollRecovery`; its `postCreateHook` enrolls from a 0600 copy of those
   bytes, removed after.
2. Blocking, verified; critic A. `vm-test/server.py`, `mismatches`: `dmsetup status
   <name>` prints no `name:` prefix, so field 4 is the provided sectors, a constant, and
   `md_leg` always fails, as the first local run did. Fix: read the field after
   `integrity`.
3. Important, verified; critic and critic A. Design choice 5 asks one recovery passphrase
   and `password-cache=yes`; each LUKS enrolls its own recovery key, and the data LUKS ask
   a passphrase at install. Fix: data LUKS keyed by their file, plus the system's
   recovery passphrase; `password-cache=yes` on their crypttab lines.
4. Important, verified; critic. `vm-test/server-nodes.nix` turns `enrollRecovery` off for
   a test keyslot, so the boot without the stick proves nothing of the recovery and hid
   finding 1. Fix: the layout's own enrollment, `IN_DISKO_TEST` skipping its prompt; the
   test reads the key from the installer's output and types it.
5. Important, inferred; critic. integritytab and crypttab find members by `system-<n>`
   and `data-<n>`, which an old disk put back repeats, so a set may open the wrong one.
   - To decide: "Come li identifico?" Answer: "Per by-id (Recommended)".
   - Fix: `<device>-part<k>`, partition order pinned by `priority`; after the replace, the
     test boots a node that declares the new disk.
6. Important, inferred; critic A. `joined` checks `md_fast` at multi-user, before stage
   2's last-resort timer fires (`OnActiveSec=30`): without its stage-2 mask it passes.
   Fix: check 45 seconds later.
7. Important, inferred; critic A. Nothing mounts the btrfs set degraded, so no `single`
   chunk exists: "none left" after `replace` proves nothing. Fix: after the pull, mount it
   degraded and write, then replace.
8. Important, reproduced; critic A. Six faults pass the unit tests: no `--assume-clean`
   or `--bitmap`, `--sector-size 512`, `@fast` without `nosuid nodev`, the key at the bulk
   path, no LVM udev rules, no `dm_mod`. Fix: each asserted as a literal.
9. Minor, inferred; critic A. `disks.md` and the implementation report blame discarded
   blocks for the first run's empty read; finding 2 is its cause. Fix: drop that reason.
10. Minor, verified; critic A. `joined` writes `/persist/fast/joined` and never reads it.
    Fix: read it after the join.
11. Minor, verified; critic. LUKS `fast-<n>` is not among the design's names; the doc and
    the implementation report record it. No fix.
12. User's decision; me. The VM tests run first in CI ("niente test in locale lunghi"):
    after the fixes of 2, 4, 6 and 7 they still never ran whole.

## Doors

The layout and names of a formatted server are one-way; none is formatted (ADR 0039), so
finding 5 changes them first. The yes comes with the installer.

## Since the last review

`2026-12-20-modules-disks.md`, on increment 0: ready with fixes, fixed by
`2026-12-21-implementation-modules-disks.md`, merged.

## Checks

- `task --dir .. check`: passed. `task --dir .. test:unit`: 137 passed, 0 failed.
- Only CI: `disks-server` and `disks-joined`, in `VM (slices)`.

## Independent critique

- Level: full, as `modules/disks/` is critical and a formatted layout one-way.
- Critic: `.claude/agents/critic.md`, twice, one half of the checklist each; my finding,
  12, was written before either returned.
- Count: 5 findings: 5 accepted, 0 rejected, 1 to decide, answered; 0 withdrawn after the
  rebuttal. Cost: 73788 tokens, 3 minutes.
- Count A: 7 findings: 7 accepted, 0 rejected, 0 to decide; 0 withdrawn after the
  rebuttal. Cost: 116645 tokens, 10 minutes.

### Brief

You are an independent critic of a code change of the monados project (a NixOS flake). Find what is wrong. Each finding with evidence anyone can rerun.

#### The work

- The diff, whole: `/home/andreaaazo/.claude/jobs/5bcfe155/tmp/increment-a.diff` (commit `81773f6` on `be2d3da`). The git worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-a` holds the files in their new state: read the changed and new files whole there, above all `monados/modules/disks/server.nix`, `shared.nix`, `options.nix`, `layout.nix`, `crypttab.nix`, the tests at the end of `tests.nix`, and `monados/modules/disks/vm-test/server.nix`, `joined.nix`, `server-nodes.nix`, `server.py`.
- What was agreed: increment A of `monados/claude_docs/reports/designs/2026-12-20-the-disks-of-the-server-4.md` (read its choices 1 to 5, "Tests", "Plan", "Rollout"), and the spec `monados/claude_docs/reports/specs/2026-12-19-the-disks-of-the-server-2.md` (its requirements). The author's report: `monados/claude_docs/reports/reviews/2026-12-21-implementation-the-disks-of-the-server.md`.
- The doc of the path: `monados/claude_docs/code/modules/disks.md`, read before the code: write what it says the change does, then find where the code does otherwise.
- The ADRs in force of the area: `monados/claude_docs/decisions/0035-*`, `0036-*`, `0037-*`, `0039-*`, `0041-*`, `0042-*`, `0044-*`.

#### The bar

- `monados/CLAUDE.md` first, then `monados/claude_docs/principles.md`, whole.
- From `monados/.claude/skills/revisiona/checklist.md`: the "Scale of gravity", and your sections only: "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update".
- Sources at the versions the project pins, as `monados/claude_docs/sources.md` says: nixpkgs `23bf3288`, disko `a4a30114`, systemd `v262.2`, mdadm `4.6`, cryptsetup `2.8.8` (read them in the nix store or with `nix build --inputs-from path:<copy>/monados 'nixpkgs#<pkg>.src'`).
- You may run, in a copy outside the worktree (under `/home/andreaaazo/.claude/jobs/5bcfe155/tmp/`, never `cd` into it: use absolute paths), `nix --extra-experimental-features 'nix-command flakes' eval` and the unit tests with the pinned nix-unit.

#### The question

Find what is wrong. Each finding with evidence anyone can rerun. For this diff, also the fidelity of its docs: does the doc say what the code does? Does the change do what was agreed for increment A, no less and no more? Above all: what would stop a server from booting, lose its data, or leave a formatted server with a layout that cannot be fixed?

By words: no `WebFetch`, no long test (nothing that starts a virtual machine or a benchmark: never run a `nixos-test-driver`), nothing written in any working tree. Reply in at most 400 words.

### Reply

- I was given the diff `81773f6` on `be2d3da`, its worktree, the design, the spec, the author's report, the doc and ADRs 0035 to 0044. I did not get the author's verdict. I ran no VM test, so the steps of `server.py` that never ran are unchecked.
- Tools: Read, Bash, WebSearch, SubagentHandback.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | A real server's install fails at recovery enrollment, so ADR 0037's passphrase never exists. | blocking | disko `luks.nix:256,276-283` enrolls with `--unlock-key-file`, which has no size limit; systemd 262.2 `cryptenroll-password.c:53-61` uses the whole file as the key; the repro is below | reproduced | a stick partition of exactly 4096 bytes |
| 2 | The VM test proves R4 "without the stick" with a test keyslot, so it hides finding 1, and the doc says the recovery passphrase is there. | important | `server-nodes.nix:73,86-91` (`enrollRecovery = mkForce false`, `additionalKeyFiles = [ passphrase ]`); `disks.md`, "The server" | verified | a test that boots with disko's own enrolled key |
| 3 | Design choice 5 asked for one recovery passphrase with `password-cache=yes`; the code makes a random recovery key per LUKS and prompts for a password on each data LUKS. | important | `shared.nix:60`; disko `luks.nix:124-131` (`askPassword` defaults to true); `grep password-cache modules/` finds nothing | verified | an increment that moves choice 5 out of A |
| 4 | integritytab and crypttab find members by partition label (`system-1`, `data-1`), which is not unique: an old disk put back can be opened in place of the right one. | important | `server.nix:50,282,305`; `server.py:183-185` reuses the same labels on the new disk | inferred | udev or the generator refusing a duplicate label |
| 5 | In btrfs mode the data LUKS are named `fast-<n>`, but the names design choice 2 pins are only `system`, `fast`, `large`. | minor | `server.nix:152`, design line 104 | verified | a design amendment |

Repro for finding 1, run in a scratch copy with the pinned binaries:
- `cryptsetup luksFormat img --key-file stick --keyfile-size 4096` works, with `stick` a 1 MiB file.
- `systemd-cryptenroll --recovery-key --unlock-key-file=stick img` fails with "Unlocking via keyfile failed: Operation not permitted".
- disko scripts run with `set -e`, so the install stops after `luksFormat`, and the system LUKS is left with only the stick's key.
- Fix: enroll from a copy of the stick's first 4096 bytes, or give `--unlock-key-file` a file of that size.

- Runner-up: find each member by `${device}-part<k>` instead of its label.
  - The design already asks that every disk be declared in `host.nix` first, so the path is tied to one physical disk.
  - Two disks can never collide, and it costs nothing more.

- Right as it is:
  - Every md array is RAID1, and a unit test pins the level.
  - The btrfs carrier is the disk disko formats last, since both sort the names as strings.
  - The `md_fast` last-resort timer is masked in the initrd and in stage 2; `md_system` keeps its timer.
  - integritytab marks every member `nofail`, and `allow-discards` follows the disk's kind.
  - The workstation's crypttab and `hibernation` checks are guarded, and `apply` refuses each bad server layout.
  - The fast key is enrolled and copied into `/persist/keys`.
  - `usb_storage` and `uas` are in the initrd.
  - The md arrays are created with `--assume-clean` after a wiping integrity format.

Paths:
- /home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-a/monados/modules/disks/server.nix
- /home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-a/monados/modules/disks/shared.nix
- /home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-a/monados/modules/disks/vm-test/server-nodes.nix
- Scratch: /home/andreaaazo/.claude/jobs/5bcfe155/tmp/critic

### Brief A

The same as "Brief", with these differences: the docs add `monados/claude_docs/code/tests.md`; the sections are "Services", "Security", "Dependencies and cost", "Tests"; the copy may run the unit tests with the pinned nix-unit and faults of its own, and read the Python of the VM tests but never run it; the question adds "and of its tests: which test fails when each part of the change is reverted? Will the two VM tests, which never ran whole, pass in CI as written, and does each assert what its requirement says?".

### Reply A

- What I was given: the diff `81773f6`, its worktree, design 4 (increment A), spec 2, the author's report, and the bar. I was not given a verdict from the author. This reply runs past 400 words so that no important finding is dropped.
- Tools: Read, Bash, WebSearch, SubagentHandback. Auto mode denied two reads (`curl` and `gh api` of the v6.18 kernel source), so I read the pinned `dm-integrity.ko` instead.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | `mismatches()` reads field 4 of `dmsetup status`, which is provided_data_sectors, a constant. So `md_leg` always raises and `disks-server` fails in CI. Fix: `split()[3]` | blocking | `server.py:112`; pinned module: the INFO `scnprintf` prints `0x418` then `0x178`, and `lock incq 0x418` (the mismatch counter) | verified | `dmsetup status` with the mismatch count in field 4 |
| 2 | `joined` checks right after multi-user, but the last-resort timer fires after 30 s. Without the stage-2 mask the test still passes, so it never shows R8 for `md_fast` | important | `server.py:302-308`; `mdadm-last-resort@.timer` `OnActiveSec=30`, mdadm 4.6 | inferred | the test going red with the stage-2 mask removed |
| 3 | The system's `enrollRecovery` unlocks with the stick partition without `--keyfile-size`, so a real install likely fails. Both VM tests force it off. Each fast LUKS also gets its own recovery key, against "one recovery passphrase" | important | disko `luks.nix:38-50,276-281`; `shared.nix:60`; `server-nodes.nix:86`; ADR 0037 | inferred | systemd-cryptenroll v262.2 reading only 4096 bytes |
| 4 | "No `single` left" is vacuous: nothing mounts degraded, so no `single` chunk is ever made. Removing the balance still passes | important | `server.py:204-211` | inferred | a `single` directory present before the balance |
| 5 | Six faults survive the unit tests. The VM tests do not see sector size or `nosuid`/`nodev` either, since `member()` repeats the flags by hand | important | `server.nix` mutations, 137/137 each: no `--assume-clean`/`--bitmap`; `--sector-size 512`; `@fast` without `hardened`; key installed at the bulk path; no `services.lvm`; no `dm_mod` | reproduced | — |
| 6 | The doc gives discarded blocks as the reason for the first run's empty read. Finding 1 is the likelier cause | minor | `disks.md` "The server"; report "Verified" | inferred | — |
| 7 | `joined` writes `/persist/fast/joined` and never reads it, so R5 "no loss" is shown for the system only | minor | `server.py:295` | verified | — |

- Runner-up: LVM raid1 with `--raidintegrity`. It is native to lvm2 and reachable through disko's `lvm_vg`, so it needs none of the integrity hooks (principle 8). It also scrubs and reports mismatches through LVM.
- Right as it is:
  - nix-unit passes 137/137.
  - The refusals, names, masks and `CREATE` go red on their faults (initrd mask renamed: red).
  - `device_del` works: the machine type is `pc`, and q35 is used only with SMM.
  - Removed images are recreated blank (`run_qemu/__init__.py:20-24,201`).
  - The timer instance `md_<name>` matches `MD_DEVICE` with `names=yes` (`64-md-raid-assembly.rules:42`).
  - The workstation guards are right.
  - The scope matches increment A: the extras (`usb_storage`, `uas`, LVM udev) are what the stick and integrity need.

Files: `/home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-a/monados/modules/disks/vm-test/server.py`, `.../modules/disks/server.nix`, `.../modules/disks/shared.nix`, `.../modules/disks/vm-test/server-nodes.nix`. Scratch copy: `/home/andreaaazo/.claude/jobs/5bcfe155/tmp/critic-copy`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: finding 1 | reproduced with the pinned `cryptsetup` and `systemd-cryptenroll` | `held:` `.claude/skills/progetta/SKILL.md`, a command run once in a scratch copy |
| 2 | Accepted: finding 4 | `server-nodes.nix` | `bar:` a test that replaces a step; proposed, the user said yes |
| 3 | Accepted: finding 3 | the design's choice 5 | `held:` `.claude/skills/implementa/SKILL.md`, "what was agreed" |
| 4 | Accepted: finding 5, to decide, answered | the labels in `server.nix` | `work:` the identity of a member |
| 5 | Accepted: finding 11 | the design's line 104 | — |
| A1 | Accepted: finding 2 | the first local run failed so whatever it corrupted | `work:` a parse of an output never run |
| A2 | Accepted: finding 6 | `OnActiveSec=30`, mdadm 4.6 | `work:` the timing of two stages |
| A3 | Accepted: findings 1 and 3, with the critic | as rows 1 and 3 | as rows 1 and 3 |
| A4 | Accepted: finding 7 | `server.py`, no degraded mount | `held:` `.claude/skills/revisiona/checklist.md`, "Which test fails when the change is reverted?" |
| A5 | Accepted: finding 8 | reproduced by the critic | `held:` the same line |
| A6 | Accepted: finding 9 | as A1 | — |
| A7 | Accepted: finding 10 | `server.py` | — |

- The runner-up of critic A, LVM raid1 with integrity, is rejected by ADR 0041: LVM turns
  integrity off to repair a leg; its context did not change.

### Rebuttal

None: no finding was rejected.

## Sources

- The repo at `81773f6`; nix of the machine, the pinned nix-unit through
  `task --dir .. test:unit`, `task --dir .. check`; 2026-12-21.
- disko `a4a30114`: `lib/types/luks.nix:250-284`. cryptsetup `2.8.8` and systemd `v262.2`:
  their binaries, the repro of finding 1. lvm2 `2.03.41`: `dmsetup.8`, which does not
  state the prefix of `status` with a name; finding 2 rests on the critic's read of the
  pinned module and on the first local run.
- Not verified: every step of the VM tests past a boot with the stick.
