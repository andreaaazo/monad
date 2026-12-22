<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of modules-disks, 2026-12-22

- Skill: /revisiona
- Commit read: `dcc917c`, on `5a6da69`: increment B of
  `claude_docs/reports/designs/2026-12-20-the-disks-of-the-server-4.md`.

## Verdict

Ready with fixes: nothing blocking; six important findings stand, each with its fix and
check, made with no new review; a seventh is answered. Level: full; the first review.

## Findings

"Critic" read the first half of the checklist, "critic A" the second. Files: `modules/disks/`.

1. Important, reproduced, its outage inferred; critic. `server.nix:74,319-337`: a btrfs
   set is mounted by its last disk. A third `large` disk, declared before it joins as the
   design asks, moves `/persist/large` from `large-2` to `large-3`, not yet there: the
   switch, or a reboot, leaves healthy data unmounted. The btrfs `fast` set too.
   - Fix: the content's `device` is the first leg, still carried by the last disk; tried in
     a scratch copy. Not the label: ADR 0049.
   - Check: a unit test of the mount with a third `large` disk, as a literal;
     `vm-test/server-nodes.nix` mounts the content's `device`.
2. Important, reproduced on image files; critic. `server.nix:211`: `mkfs.btrfs -f`. disko
   probes one leg, so a second `format` in one session of the ISO, with a disk added or
   that leg changed, writes over the set. Not blocking: a restarted ISO stops at LUKS.
   - Fix: no `-f` on the data sets: `mkfs.btrfs` then refuses a leg in use, and formats a
     new LUKS. Finding 1's fix alone misses a changed first leg.
   - Check: the literal of `extraArgs`.
3. Important, verified, its frequency inferred; critic and me. `server.nix:481-486`: only
   the initrd opens integrity, and waits for no spare. An HDD spare slower than the NVMe
   disks stays out of `md_system`, and a later death starts no rebuild (ADR 0041).
   - Fix: the open point says so, of a late partner too; increment C opens late members, or
     its `status` names them.
   - Check: C's VM test delays a spare past the initrd.
4. Important, reproduced, its boot inferred; critic. `server.nix:90`: once a second fast
   disk is declared, the old partner leaves `integritytab`. A reboot before the replace
   ends leaves the fast data unmounted, both disks healthy. The VM test replaces, then
   deploys: the reverse of the design.
   - Fix: an open point for C: replace first, then deploy.
   - Check: C's VM test reboots halfway through a replace.
5. Important, reproduced; critic A. `server.nix:201`: without the recovery passphrase on
   the `large` disks, all 184 unit tests stay green, and no VM test tries it.
   - Fix: a unit test of the keys of each `large` disk, as literals; `disks-partner` tries
     the passphrase on one.
   - Check: that fault turns the unit test red.
6. Important, verified; critic A. `vm-test/server.py`, `lose_fast`: the guard is tested
   closing, never opening again on a new disk (R2).
   - Fix: after the closed boot, add `e` to `md_fast`, start `persist-fast.mount`, read the
     synced writes.
   - Check: a guard that always fails turns it red.
7. Important, verified; critic A and me. The timeouts of `test:slice` sum to 105 minutes,
   90 before, against the 55 of ADR 0044; a green run, about 50 (inferred).
   - To decide: deliver B, or split the job first? Answer: deliver B, then split it.
8. Minor, verified; me. `server.nix:140`: reads avoid a partner faster than the fast disk
   too (R6). Fix: write-mostly only on a slower one.
9. Minor, verified; me. The guard's message says "replaced"; a disk that comes back takes
   `--re-add` (`mdadm.8.in:1323`), the cheaper step. Fix: name both.
10. Minor, reproduced; critic A. `options.nix`: `partnerSize` alone is refused, untested;
    `disk.set != "fast"` in `mirrors` is redundant.
11. Minor, verified; critic. `server.nix:172`: with a system disk dead, a spare too, `mount`
    from an ISO stops. Fix: an open point.

Two lines proposed for the checklist, "An element added to a declared list" and "A guard
that keeps something closed": both answered yes, and added.

## Doors

The layout of a formatted server is one-way; none is formatted (ADR 0039).

## Since the last review

The fixes of `claude_docs/reports/reviews/2026-12-22-modules-disks.md` are in `5a6da69`.
`disks-server` then failed on `main`; this commit fixes that step.

## Checks

- `task --dir .. check`: passed. `task --dir .. test:unit`: 184 passed, 0 failed.
- Only CI: the three server tests, whole, in `VM (slices)`.
- `origin/main` conflicts in `.claude/skills/implementa/SKILL.md`: keep both sides.

## Independent critique

- Level: full, because the layout of a formatted server is a one-way door, on a critical
  part.
- Critic: `.claude/agents/critic.md`.
- Count: 4 findings: 4 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 182711 tokens, 5 minutes.
- Count A: 3 findings: 2 accepted, 0 rejected, 1 to decide; 0 withdrawn after the rebuttal. Cost: 198045 tokens, 9 minutes.
- The critic's reply came before my findings were in a file: I had noted 3, 7, 8 and 9 on my
  own, and none of the others.

### Brief

Reply in at most 400 words, dropping the minor findings first, never a blocking or important one. Number each finding, with its gravity and how sure it is (verified, reproduced, inferred).

#### The work

One commit, `dcc917c`, on `5a6da69`, in the worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-b` (branch `worktree-server-disks-b`). Read it whole: `git -C /home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-b show dcc917c`, and each new file whole. It is increment B of the design `monados/claude_docs/reports/designs/2026-12-20-the-disks-of-the-server-4.md`: the partner shape, the sets `large` and `none`, the join at format, and a guard before the fast data of an md set open. Its code: `monados/modules/disks/options.nix`, `server.nix`, `keys.nix`, `shared.nix`, `system.nix`; its tests: `tests.nix`, `vm-test/`; its docs: `monados/claude_docs/code/modules/disks.md`, the descriptions in `options.nix`, `monados/docs/options.md`, `monados/claude_docs/topics/release.md`. The report of its implementation is in the commit too: it is the author's word, never evidence.

Read the doc of each path first, write what it says the change does, then find where the code does otherwise.

#### The bar

- `monados/CLAUDE.md`, `monados/claude_docs/principles.md`, whole.
- `monados/.claude/skills/revisiona/checklist.md`: "The two halves", "Scale of gravity", and your sections: "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update".
- The ADRs in force: 0035, 0036, 0037, 0039, 0041, 0049 of `monados/claude_docs/decisions/`; the spec `monados/claude_docs/reports/specs/2026-12-19-the-disks-of-the-server-2.md` (R1 to R9, never lose data).
- `monados/claude_docs/sources.md`, before any source. Pinned sources on this machine: disko `/nix/store/0bfv8sgyf7mp1rfkhy5c9az0fk1892qz-source`; nixpkgs `/nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source`; mdadm 4.6 `/nix/store/xqms3g2v8vxakzw5w9i15l6y4kzkyci2-mdadm`; Linux 6.18.68 `/nix/store/aai5ja5fgz80lif5kb3j956zljniqjgd-linux-6.18.68.tar.xz` (extract single files with `tar -xOf`).

#### The question

Find what is wrong. Each finding with evidence anyone can rerun. Where can a format, run once, run again, cut at any step, or run on a machine restarted halfway, lose data, leave a server that does not start, or end with a layout that differs from the one declared? Where does a boot with a disk missing, dead while it ran, late, or rebuilding do otherwise than ADR 0035 asks, for the system, the fast and the large data? Which shapes that the options accept give a wrong or unusable layout, and which shapes of the design do they refuse? What does a later change of a declared field (`set`, `partner`, `partnerSize`, the order of `disks`) do to a server already formatted?

#### Rules

No `WebFetch`. No long test: nothing that starts a virtual machine or a benchmark, never a `nixos-test-driver`. Write nothing in any working tree. A trial runs in a copy of your own under `/home/andreaaazo/.claude/jobs/e59ad9c5/tmp/critic-first/`, made with `git archive` or `rsync --exclude .git`; never `cd` into the copy (the shell's mise hook rejects it): use absolute paths. The unit tests of the slice run in seconds with `/nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake 'path:<copy>/monados#lib.tests.disks'`; `nix eval` on a copy shows what a shape generates.

### Reply

- Given: `dcc917c` on `5a6da69`, the bar, the ADRs, the spec, the pinned sources. Not given: hardware, root, any VM run. I ignored the author's report as evidence.
- Tools: Read, Bash, WebSearch, SubagentHandback (only Bash used). The reply runs past 400 words, to keep every important finding.

`S` = `/home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-b/monados/modules/disks/server.nix`. My evaluation is `/home/andreaaazo/.claude/jobs/e59ad9c5/tmp/critic-first/ev.nix` (`nix eval --impure --json -f`).

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | Declaring a disk to add to `large` (or to btrfs `fast`) takes healthy data offline. The mount follows the last disk's mapper, which the new disk does not have until it joins. A switch restarts the mount on a missing device, and a reboot leaves it unmounted. `btrfs device add` then has no mount point to act on. This breaks R5. | important | `S:74,319-337`. Adding disk 3 to `large` moves `/persist/large` from `/dev/mapper/large-2` to `large-3`. nixpkgs `switch-to-configuration-ng/src/main.rs:1970-1987` restarts a mount whose device changed. The design (choice 6) says declare, deploy, then join. | device change reproduced; restart read in source; outage inferred | A VM that declares a third large disk, switches and reboots before the join, with the data still mounted |
| 2 | Replacing the partner with a second fast disk has no shape that opens both copies. Once declared, the old partner's fast member leaves `integritytab`. A reboot before or during the rebuild leaves the fast data unmounted with both original disks healthy. | important | `S:90,481-486`; `options.nix` refuses a partner beside two fast disks. The `promoted` shape has no `integrity-fast-1`. `vm-test/server.py:561-568` promotes on the old generation and deploys after, the reverse of the design's order, so it never meets this. | table reproduced; boot inferred | A VM that boots `renewed` before `promote` with the fast data mounted |
| 3 | A system spare slower than the active disks can be missing after an ordinary boot, so a later death starts no rebuild (ADR 0041, driver 1). `nofail` orders nothing after the spares, md starts once its active members arrive, and stage 2 has no `integritytab`. The doc leaves late spares to increment C, but not that two NVMe with HDD spares are the likely case. The VM's disks are all virtio, so it cannot show this. | important | `S:481-486`; systemd 262.2 `integritysetup-generator.c` (`if (!nofail) Before=`); mdadm `Incremental.c:697-825`. `environment.etc ? integritytab` is `false`. | mechanism verified; frequency inferred | A boot with the spare's disk delayed past the switch of root, the spare still in `md_system` |
| 4 | "A second `format` loses nothing" fails if a disk was added to a btrfs set, or its last disk swapped, in the same ISO session. disko probes only the last disk, finds it blank, and runs `mkfs.btrfs -f` over the old legs. Mounted legs are refused, and a restarted ISO stops earlier on its new key. | important | `S:208-217,326-335`; disko `btrfs.nix`, `_create`. On image files, `mkfs.btrfs -f … l3 l1 l2` over an existing `l1`+`l2` set returned 0. | overwrite reproduced on files; full path inferred | A `format` with a third disk declared that stops, or keeps a file |

One minor finding dropped: `mount` from an ISO stops when any system member is missing, a spare included (`S:172`).

- Fix for 1: mount by something that does not move when a disk is added, such as the set's first leg, and keep the last leg for `mkfs` only.
- Runner-up: `integritytab` in both stages, listing every member a disk may still hold. It would ease 2 and 3 at the cost of a few units.
- Right as it is:
  - All eight shapes I generated open every member before the arrays, with a partner listed first too.
  - A format cut before the md superblocks exist stops loudly.
  - A second format during a rebuild is not refused by `--grow` (`sysfs.c:1053`).
  - The guard's `rd*` count refuses an array whose dead disk is recorded as faulty.
  - The timer mask covers `md_fast` in both stages.
  - The unit tests of the slice pass, 60 of 60.

### Brief A

Reply in at most 400 words, dropping the minor findings first, never a blocking or important one. Number each finding A1, A2 and so on, with its gravity and how sure it is (verified, reproduced, inferred).

#### The work

One commit, `dcc917c`, on `5a6da69`, in the worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-b` (branch `worktree-server-disks-b`). Read it whole: `git -C /home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-b show dcc917c`, and each new file whole. It is increment B of the design `monados/claude_docs/reports/designs/2026-12-20-the-disks-of-the-server-4.md`: the partner shape, the sets `large` and `none`, the join at format, a guard before the fast data of an md set open, corrections to the VM tests of increment A, and one line each in `monados/.claude/skills/revisiona/checklist.md` and `monados/.claude/skills/implementa/SKILL.md`. Its code: `monados/modules/disks/options.nix`, `server.nix`, `keys.nix`; its tests: `tests.nix`, `vm-test/server.py`, `partner.nix`, `server.nix`, `joined.nix`, `server-nodes.nix`, `monados/flake-modules/vm-tests.nix`; its docs: `monados/claude_docs/code/modules/disks.md`, the descriptions in `options.nix`, `monados/docs/options.md`, `monados/claude_docs/topics/release.md`. The report of its implementation is in the commit too: it is the author's word, never evidence.

Read the doc of each path first, write what it says the change does, then find where the code does otherwise.

#### The bar

- `monados/CLAUDE.md`, `monados/claude_docs/principles.md`, whole.
- `monados/.claude/skills/revisiona/checklist.md`: "The two halves", "Scale of gravity", and your sections: "Services", "Security", "Dependencies and cost", "Tests".
- The ADRs in force: 0001, 0035, 0037, 0041, 0044 of `monados/claude_docs/decisions/`; the spec `monados/claude_docs/reports/specs/2026-12-19-the-disks-of-the-server-2.md` (R1 to R9).
- `monados/claude_docs/sources.md`, before any source. Pinned sources on this machine: disko `/nix/store/0bfv8sgyf7mp1rfkhy5c9az0fk1892qz-source`; nixpkgs `/nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source` (its test driver under `nixos/lib/test-driver/`); mdadm 4.6 `/nix/store/xqms3g2v8vxakzw5w9i15l6y4kzkyci2-mdadm`; Linux 6.18.68 `/nix/store/aai5ja5fgz80lif5kb3j956zljniqjgd-linux-6.18.68.tar.xz` (extract single files with `tar -xOf`).

#### The question

Find what is wrong. Each finding with evidence anyone can rerun. Which test fails when each part of the change is reverted, or a value of it is wrong: make small faults of your own in a copy and run the unit tests? Step by step, will `disks-partner`, `disks-server` and `disks-joined` pass in CI as written, within their timeouts, and does each step assert what its requirement says, or could it pass with the fault present? Is the drop-in on `systemd-cryptsetup@fast` right in its privileges, its order, what it reads, what stops with it, and on every state an array can be in? Does a key or the recovery passphrase leak anywhere, or stay behind after the install? Does the change keep within what was agreed?

#### Rules

No `WebFetch`. No long test: nothing that starts a virtual machine or a benchmark, never a `nixos-test-driver`. Write nothing in any working tree. A trial runs in a copy of your own under `/home/andreaaazo/.claude/jobs/e59ad9c5/tmp/critic-second/`, made with `git archive` or `rsync --exclude .git`; never `cd` into the copy (the shell's mise hook rejects it): use absolute paths. The unit tests of the slice run in seconds with `/nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake 'path:<copy>/monados#lib.tests.disks'`; `nix eval` on a copy shows what a shape generates.

### Reply A

- Given: commit `dcc917c`, the bar and the pinned sources. The author's report was read as claims, not evidence. No virtual machine was run, so "passes in CI" is inferred.
- Tools: Read, Bash, WebSearch, SubagentHandback; only Bash was used.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| A1 | No test holds the recovery passphrase on the `large` disks: if it were lost there, the archives would have no way in once `large.key` is gone. | important | `server.nix:201` changed to `lib.optional (set == "fast") recovery`: `lib.tests` stays 184/184. `server.py:349` tries the passphrase only in `disks-server`, which has no `large` | reproduced (unit); verified by reading (VM) | a test that turns red on this fault |
| A2 | The guard is tested closing, never reopening: no step replaces the dead fast disk and mounts `/persist/fast` again, though R2 and the guard's message promise it. | important | `lose_fast` ends in `shutdown`, then `partnered` restores the installer's images; `promote` replaces a live partner | verified | a step that adds a disk to the reduced `md_fast`, then opens it |
| A3 | The timeouts of `test:slice` sum to 105 minutes, against the 55 of ADR 0044, decided by the user; they were already 90. It is an open point, but missing from the report's "To decide". | important | `release.md`, "Open points"; the job stops at 60 (`monados.yml:141`) | verified | the user's yes, or a split job |

Four minor findings dropped: `partnerSize` without `partner` is refused but untested; `disk.set != "fast"` in `mirrors` is redundant; system hooks that omit the partner or spares survive the unit tests; the state of every VM test stays on the runner's disk until the job ends.

- Runner-up: a job per test, rejected by ADR 0044 until timeouts reach 55 or tests measure 20 minutes. The timeouts have; it would also isolate a hang.
- Right as it is:
  - Guard: it only reads sysfs, as root, before the unlock. Missing sysfs fails closed. Replacement legs get no `rd` link (`md.h:825`), so are not miscounted. A rebuilding member counts as present, as documented.
  - Guard's reach: a failure stops only the fast data; `nofail` keeps the boot going.
  - Secrets: key files are made under `umask 077`, the passphrase is hidden from the trace, and installed keys are 0400. `/tmp/large.key` stays in the installer's `/tmp`, as `fast.key` already did.
  - Mutations: of 25 faults, 16 turned the unit tests red; the nine survivors are A1, the first three minors, or faults I judged harmless or left to the VM test.
  - `disks-server`: on `main` it reached the unplug at 311 s of 900 and hung there; this commit replaces that step.
  - `disks-partner`: likely within 15 minutes; `disks-joined` took 298 s of 600 on `main`.
  - Partner, spare, mask and guard assertions would each fail with their fault present.
  - Scope: the guard, the VM test fixes and both skill lines go beyond the design; the report records the user's yes, which I cannot verify.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: finding 1 | the evaluation, rerun on eight shapes: `large-2`, then `large-3`; `main.rs:1970-1987` | `bar:` "An element added to a declared list", added; its case, `dcc917c` |
| 2 | Accepted: finding 4 | the evaluation: `integrity-fast-0`, `integrity-fast-4`; `partnered` in `server.py` | `held:` `.claude/skills/revisiona/checklist.md`, "what runs while the old and the new version coexist" |
| 3 | Accepted: finding 3 | `environment.etc ? integritytab` is false; `integritysetup-generator.c`, `if (!nofail)` | `held:` `.claude/skills/revisiona/checklist.md`, "on the kind of machine it is for, a real one" |
| 4 | Accepted: finding 2 | rerun on image files: exit 0, the UUID of the set replaced; without `-f`, exit 1 | `held:` `.claude/skills/revisiona/checklist.md`, "changes nothing or stops: name what guards it" |
| A1 | Accepted: finding 5 | the fault, rerun: 184 of 184 green | `held:` `claude_docs/principles.md`, principle 4; the user already said yes to a case for this class (`2026-12-22-changes.md`, row A2) |
| A2 | Accepted: finding 6 | `lose_fast` ends in `shutdown`, then `copy(installer, machine)` | `bar:` "A guard that keeps something closed", added; its case, `dcc917c` |
| A3 | To decide: finding 7, answered | the seven `globalTimeout`, summed; `monados.yml:141` | `held:` `claude_docs/decisions/0044-vm-slices-has-sixty-minutes-so-the-timeouts-of-its-tests-fit-it.md` |

- Critic's fix for 1, the first leg, is taken; its runner-up, `integritytab` in both stages,
  is left to C.
- Of A's minor ones, the system hooks without a partner or a `none` disk: that fault in
  `joins` fails `testJoinsTheSlowerDisksAtFormat`; the other hooks were not tried.
- The first evaluation case is not written: findings 1, 5 and 6 can be seeded on `dcc917c`.

### Rebuttal

None: no finding was rejected.

## Sources

- disko `a4a30114`: `lib/types/btrfs.nix`. nixpkgs `23bf3288`:
  `switch-to-configuration-ng/src/main.rs:1181-1304,1970-1987`.
- systemd `v262.2`, with `gh`: `integritysetup-generator.c`, `initrd-cleanup.service`.
- mdadm `4.6`: `Incremental.c:356-375`, `mdadm.8.in:1323`. Linux `6.18.68`:
  `block-group.c:85-132`, `md.c:3363,4412`.
- btrfs-progs `7.3`, on image files. CI: run `50937163004`, with `gh`.
- Tools: nix, nix-unit `2.35.1`, the two tasks above; 2026-12-22.
- Not verified: real disks; the three VM tests whole; how late a real HDD opens.
