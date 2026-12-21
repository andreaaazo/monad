<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of design-the-disks-of-the-server, 2026-12-20

- Skill: /revisiona
- Commit read: `a2a46b1`, with the design
  `claude_docs/reports/designs/2026-12-20-the-disks-of-the-server-2.md` and ADRs 0035 to
  0041, not yet committed, in the worktree `server-disks-spec`.

## Verdict

Not ready: findings 1 and 2 are blocking. The masked timer names an array that mdadm
never creates, so the partner set mounts with a disk gone; increment A edits `roles/` and
`installer/`, against ADR 0039. The stacks of ADR 0041 hold. Level: full.

## Findings

"Critic" is the one of the first half of the checklist, "critic A" of the second.

1. Blocking, verified; critic and critic A. Choice 3: mdadm numbers its arrays by default
   (`config.c:372`, `names = 0`, mdadm 4.6); `md_<name>` exists only with `CREATE
   names=yes` (`mdopen.c:270-271`), so the masked timer matches nothing, and the partner
   and parity sets start after 30 s, against ADR 0035.
   - Fix: `CREATE names=yes` in `boot.swraid.mdadmConf`; C's VM test boots with the
     partner gone and finds the data unmounted.
2. Blocking, verified; critic A. Increment A edits `roles/workstation.nix`, the installer
   and `modules/persistence/tests.nix`; ADR 0039, the user's, keeps the disks' increments
   in `modules/disks/`.
   - Fix: leave the workstation's options where they are and add `monad.disks.server`,
     refusing both through an `apply`, as `bulk` does (`modules/disks/options.nix:81-86`);
     no reader moves.
3. Important, verified; critic A. Write-behind is rejected on a wrong fact: md
   acknowledges a write once it is on every member not write-mostly
   (`drivers/md/raid1.c:526-533,1454-1467`, v6.18); losing one needs the NVMe dead and a
   power cut together, two faults.
   - Fix: weigh write-behind again for the partner shape, and X with one rule.
4. Important, verified; critic and critic A. Integrity opens only in the initrd: stage 2
   has no `integritysetup.target`, the initrd's own last-resort timer is not masked, and
   `dm_integrity` is not in its modules (`dm-verity.nix:21-25`).
   - Fix: every integrity device in the initrd, with its module and its masked timer there.
5. Important, verified; critic. `root.nix:12-13` and `home.nix:7-8` read
   `disko.devices.disk.main`, which a server lacks: B drops the empty `/`, and names no
   subvolumes.
   - Fix: B lists them, and `reset-root` over the system md.
6. Important, verified; me, critic and critic A. A1 and the shapes: `alone` has no stack,
   no join rule per shape, a partner replaced by an NVMe leaves an md set; the spec's A1
   test is absent; B and C join disks before E builds `join`; B's spare needs C's roles.
   - Fix: a rule per shape; B on NVMe only; the program before the tests that use it.
7. Important, verified; critic and critic A. No source of disk sizes at evaluation:
   `report.nix` reads CPU and RAM, and `facter.json` has no disk key.
   - Fix: the installer checks the sizes, as it checks `reservedSize`.
8. Important, verified and inferred; critic and critic A. `monad-disks`: no module path,
   tasks, unit-test build or Renovate scope (`Taskfile.yml:44-86,147`); it cannot read Nix,
   so it needs a JSON of the layout; after `join` or `replace`, `integritytab` and crypttab
   lag until `host.nix` is deployed; `--replace` without `--with` takes any spare.
   - Fix: a generated JSON, `--with`, a reboot before the deploy in E's test, the wiring.
9. Important, verified; critic A. The state service needs no `CAP_SYS_ADMIN` to read
   (`md.c:7939-7945`; `fs/btrfs/ioctl.c:3229`); R9 needs the users and shell slices that
   ADR 0039 defers.
   - Fix: no capability; R9 with the users slice's spec.
10. Important, verified; critic and critic A. Out of the plan: `tests.md`,
    `benchmarks.md`, `persistence.md`; a reader missed, `roles/workstation.nix:68-72`.
11. Minor, verified; critic and critic A. `integritysetup format`'s options are not chosen;
    the security threshold has no number, and `systemd-analyze security --offline` needs
    no VM.
12. Minor, inferred; me. Formatting the integrity of every system member costs install
    time on the HDDs, unpriced.

## Doors

- The layout of a formatted server, one-way: none exists; the yes comes with the
  installer. The stacks of ADR 0041 stand; findings 1, 2 and 4 change how they are built.

## Since the last review

`claude_docs/reports/reviews/2026-12-20-design-the-disks-of-the-server-2.md`: findings 1,
2, 3, 9, 10, 11 and 12 fixed; 4 fixed; 5, 6 and 8 in part (findings 6 and 8 here); 7
answered by a mask that finding 1 here shows matches nothing.

## Checks

Not applicable: a design, no code changed.

## Independent critique

- Level: full, because the design is a one-way door of `modules/disks/`.
- Critic: `.claude/agents/critic.md`, twice, one half of the checklist each; my findings
  were written before either returned.
- Count: 8 findings: 8 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal.
  Cost: 124796 tokens, 7 minutes.
- Count A: 12 findings: 12 accepted, 0 rejected, 0 to decide; 0 withdrawn after the
  rebuttal. Cost: 120866 tokens, 7 minutes.

### Brief

You are an independent critic of a design of the monados project (a NixOS flake), in a design review before any code exists. Find what is wrong. Each finding with evidence anyone can rerun.

#### The work

Everything is in the git worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-spec/monados` (uncommitted work; read it there, not in `/home/andreaaazo/Dev/monad/monados`):
- The design, read whole: `claude_docs/reports/designs/2026-12-20-the-disks-of-the-server-2.md`.
- The review of the design before it, whose twelve findings this design must each answer: `claude_docs/reports/reviews/2026-12-20-design-the-disks-of-the-server-2.md`.
- The spec it serves, whose requirements and non-goals join the bar: `claude_docs/reports/specs/2026-12-19-the-disks-of-the-server-2.md`.
- Its ADRs: `claude_docs/decisions/0035-*.md` to `0041-*.md` (0038 and 0040 are superseded).
- The code and docs of every path its plan touches: `modules/disks/` with `claude_docs/code/modules/disks.md`; `roles/` with `claude_docs/code/roles.md`; `installer/` with `claude_docs/code/installer.md`; `claude_docs/code/modules/persistence.md`, `claude_docs/code/tests.md`, `claude_docs/code/benchmarks.md`.

#### The bar

- `CLAUDE.md` of the worktree first, then `claude_docs/principles.md`, whole, and the "Design characteristics" of `README.md`.
- From `.claude/skills/revisiona/checklist.md`: the "Scale of gravity", and your sections only: "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update".
- Sources at the versions the project pins, as `claude_docs/sources.md` says (store paths from `nix --extra-experimental-features 'nix-command flakes' flake archive --json --dry-run path:.` run in `monados/`; GitHub with `gh api 'repos/<o>/<r>/contents/<path>?ref=<tag>' -H 'Accept: application/vnd.github.raw'`: systemd v262.2, btrfs-progs v7.3, mdadm-4.6, linux v6.18, lvm2 v2_03_41 on `lvmteam/lvm2`; cryptsetup v2.8.8 is on GitLab, raw files through `curl`).

#### The question

Find what is wrong. Each finding with evidence anyone can rerun. For this design: does it do what was asked, no less and no more, and does it answer each finding of the earlier review? Is every option verified on its source, the runner-up argued, each one-way door given its plan, each non-goal sound, each goal with its measure, each test at the lowest level, and the plan complete, cut into increments that ship apart, in order for `/implementa`? Walk each of your sections over what the design will write.

By words: no `WebFetch`, no long test (nothing that starts a virtual machine or a benchmark), nothing written in any working tree.

### Reply

- I was given the design `claude_docs/reports/designs/2026-12-20-the-disks-of-the-server-2.md`, the review it answers, its spec, ADRs 0035 to 0041, the code and docs of the paths it touches, and the bar, which is my half of the checklist. I was not given the author's verdict. I wrote nothing in any working tree, though some upstream files went to `/tmp/critic-*`. This reply runs past 400 words, because none of its important findings can be dropped.
- Tools: Read, Bash, WebSearch, SubagentHandback. WebSearch was not used.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | The design masks `mdadm-last-resort@md_<name>.timer`, but mdadm names arrays by number by default (`md127`). The mask then matches nothing, so the partner and parity sets start degraded after 30 s and mount with a disk missing, against ADR 0035. No VM test boots the partner set with a member gone. | blocking | mdadm-4.6: `config.c:372` (`names = 0`), `mdopen.c:270-271`, `Incremental.c:457` (`fd2devnm`) | verified | `CREATE names=yes` in `mdadm.conf`, plus an R8 row in test C |
| 2 | The design sets up integrity only in the initrd. Stage 2 of NixOS has no `integritysetup.target`, so the generated units of the partner set never start. If those members open in the initrd instead, the initrd's own last-resort timer is not masked. | important | nixpkgs `systemd.nix` lists only cryptsetup targets; systemd v262.2 `integritysetup-generator.c:100-124`; `swraid.nix:85` | verified | the stage and the mask named for each integrity device |
| 3 | Plan B drops the empty `/` on the server: `root.nix:12-13` and `home.nix:7-8` read `disko.devices.disk.main`, which a server does not have. The design names no subvolumes and no `reset-root` over md. Choice 1 also misses `roles/workstation.nix:68-72`. | important | those lines; spec "Constraints" | verified | B listing `root.nix`, `home.nix` and the server's subvolumes |
| 4 | A1 is the spec's riskiest assumption, and how a set moves from one shape to another is never defined. Nothing gives the stack of `alone`, or what `alone` becomes when an HDD or an NVMe joins. A partner replaced by an NVMe leaves an md fast set, not btrfs RAID1. The spec's A1 test, "a third of another kind added", is not in the plan. | important | design:81-84, 211-212; spec:113-114 | verified | a join rule per shape, and that test |
| 5 | The design refuses "a size past a disk", but nothing at evaluation knows the size of a disk. | important | design:86, 199-200; `hosts/vader/facter.json` has no `disk` key | verified | a size source named in the schema |
| 6 | A second Go module gets no wiring: no go tasks, no unit-test build, no CI. The plan also leaves `tests.md`, `benchmarks.md` and `persistence.md` out of line. | important | `Taskfile.yml:147` (`INSTALLER` only); `scripts/test/unit:150` builds only `#installer`; plan D | verified | those files in the plan |
| 7 | `join` only prints the line for `host.nix`, so the new disk is already in its set before `host.nix` is deployed. A reboot in between leaves its set degraded or unmounted. `--replace` without `--with` takes any spare: in shape C another HDD may be taken, and after a spare has rebuilt, the HDD stays active for good. | important | `mdadm.8.in:1425-1431` ("As soon as a spare is available") | inferred | a VM test of a reboot before the deploy, and `--with` in the design |
| 8 | The options `integritysetup format` fixes (sector size, algorithm, journal size, discards) are neither chosen nor measured. | minor | design:110-116; `disks.md` gives the LUKS sector size and discards a benchmark | verified | a choice for each, measured in F |

Two minor findings were dropped: "Fast: the fast disks" is false for the partner shape, and the shape of 1 NVMe with 1 HDD has no VM test.

- Runner-up: the system on the fast disks only, with no spares. It writes at NVMe speed even after a failure; with spares, a dead NVMe leaves the system on an HDD with the integrity journal until the owner acts. It also saves `systemSize` on every other disk. And since the owner swaps a dead disk on site anyway (spec, "Problem"), a rebuild with nobody there is worth less than the design claims.
- Right as it is:
  - `repair` never runs, and a scrub rewrites a block that failed its read (`md.4`, mdadm-4.6).
  - disko has `preCreateHook` and an `mdraid` `device` option, and creates every member active (`mdadm.nix:64-73`).
  - `nofail` exists in `integritytab` (v262.2).
  - `systemd-integritysetup` and its generator are in the pinned systemd-262.2.
  - btrfs's choice of read device is behind its experimental build (`sysfs.c:1320-1324`, v6.18), and NOCOW turns off checksums.
  - `--write-mostly` is valid with `--add`.
  - Each of the twelve findings of the earlier review is given an answer.

### Brief A

The same as "Brief", with these differences: the docs listed add `claude_docs/code/modules/users.md`; the sections are "Services", "Security", "Dependencies and cost", "Tests"; the pinned sources omit lvm2.

### Reply A

- I was given the design `claude_docs/reports/designs/2026-12-20-the-disks-of-the-server-2.md`, the earlier review, the spec, ADRs 0035 to 0041, the code and docs its plan touches, and the bar. I was not given the author's verdict. I read only within my sections (Services, Security, Dependencies and cost, Tests), plus the general questions of the brief. This reply runs past 400 words because blocking and important findings cannot be dropped. Two minor findings were dropped.
- Tools: Read, Bash, WebSearch, SubagentHandback. I used Read and Bash only: `gh api` at the pinned tags, nix flake archive for the store paths, and grep/sed. Nothing was written to any working tree.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | The masked `mdadm-last-resort@md_<name>.timer` names a unit that never exists. By default mdadm numbers its arrays (`md127`), so the partner set, and later parity, still start degraded after 30 s and mount the data, against ADR 0035. The unit test checks the name the code writes, and C's VM test never boots with a member gone. | blocking | mdadm-4.6 `config.c:372` (`names = 0`), `mdopen.c:270-279`, `Incremental.c:457`, `udev-md-raid-assembly.rules:42` | verified | `CREATE names=yes` in the design, plus a C test that boots with the partner gone and finds the data unmounted |
| 2 | Increment A edits `roles/`, `installer/` and `modules/persistence/tests.nix`. ADR 0039 (decided by the user) says the disk increments touch only `modules/disks/`, and the design does not say it breaks this. | blocking | ADR 0039, "Decision"; design:66-70 | verified | the owner's yes recorded for A |
| 3 | Write-behind is rejected on a wrong fact. md acknowledges a write once it is on every disk that is not write-mostly, so it is not "in RAM only". Without write-behind, in the partner shape the system and the fast data write at HDD speed, and X then exempts exactly that case. | important | linux v6.18 `raid1.c:526-533,1454-1467`; mdadm `md.4:937-944`; design:45,90-93 | verified | a source showing an acknowledged write held only in RAM |
| 4 | R9 ("the login prints it") is in no increment, and it needs the users and shell slices that ADR 0039 and the non-goals put off. | important | design:146, 53, 222-231 | verified | an increment that names the file the login reads |
| 5 | The state service runs as root with `CAP_SYS_ADMIN`. Reading md and btrfs state needs no capability, so the privilege is wider than the need (principle 16). | important | v6.18 `md.c:7939-7945`; `fs/btrfs/ioctl.c:3229`; `fs/btrfs/sysfs.c:2115-2152` | verified | a read the state service makes that needs `CAP_SYS_ADMIN` |
| 6 | The A1 tests of B and C join and replace disks before E builds `join` and `replace`. The VM test must then script its own copy of the sequence, or A1 is not tested. | important | design:211-212, 224-229 | verified | B and C reordered after E |
| 7 | The second Go module has no path and no task wiring. `go:check`, `go:fmt`, `go:lint` and the unit tests cover `INSTALLER` only (principle 14). | important | `Taskfile.yml:44-86,147` | verified | a plan step naming its tasks and its Renovate scope |
| 8 | `join` and `replace` refuse "a disk in `host.nix`", but a Go program using only the standard library cannot read Nix. And after `replace`, integritytab and crypttab still name the dead disk until `host.nix` is edited and switched, so a reboot comes back degraded. E has no reboot. | important | design:140,151-155,199-201 | inferred | a generated JSON of the layout, and an E test that reboots after `replace` |
| 9 | "A size past a disk" has no input at evaluation: the host states device, type and set, and `report.nix` reads only CPU and RAM. So its test at the edge cannot be written. | important | design:76-86, 207; `modules/disks/report.nix:5-21` | verified | a named source for disk sizes |
| 10 | The initrd copies `dm-verity.nix:33-41` but leaves out lines 22-25, the kernel modules. Without `dm_integrity` there, no system member opens. | important | nixpkgs `dm-verity.nix:21-25` | inferred | B's VM test boots with the module missing |
| 11 | The security threshold has no number, and it needs no VM: `systemd-analyze security --offline --threshold` runs on the unit files. | minor | systemd v262.2 `systemd-analyze.xml:1445-1475` | verified | — |
| 12 | The list of readers misses `roles/workstation.nix:68-72`. | minor | `grep -n "disks" roles/workstation.nix` | verified | — |

- Runner-up: write-behind on the partner. Every acknowledged write is on the NVMe. Losing one needs the NVMe dead and the power cut before the HDD catches up, two faults, beyond R2's one. In exchange, a lone NVMe writes at NVMe speed and X keeps one rule for every shape.
- Right as it is:
  - A `check` rewrites a leg that fails to read from the good one (`md.4:760-765`; `raid1.c` process_checks writes when status is set).
  - Spares take no writes (`md.4:710-718`).
  - btrfs reads by `pid` only without `CONFIG_BTRFS_EXPERIMENTAL` (`sysfs.c:1320-1324`).
  - disko has the hooks and the `device` of `mdraid` (`lib/default.nix:477-478`, `mdraid.nix:17-21`).
  - `enable = false` masks a single instance (`systemd-unit-options.nix:62-70`).
  - Journal against bitmap is quoted faithfully (`integritytab.xml:78-86`).
  - Every disk holds a system member, so a dead btrfs disk also raises an md event for the state service.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: finding 1 | `config.c:372`, `mdopen.c:270-271`, rerun | `held:` `.claude/skills/progetta/SKILL.md` |
| 2 | Accepted: finding 4 | `dm-verity.nix:13-41`, rerun | `work:` the stage of each device not named |
| 3 | Accepted: finding 5 | `root.nix`, `home.nix` | `work:` a reader of disko's devices, not of `monad.disks` |
| 4 | Accepted: finding 6 | the spec, A1 | `held:` `.claude/skills/progetta/SKILL.md` |
| 5 | Accepted: finding 7 | `report.nix` | `held:` `claude_docs/principles.md` |
| 6 | Accepted: findings 8 and 10 | `Taskfile.yml` | `held:` `claude_docs/principles.md` |
| 7 | Accepted: finding 8 | `mdadm.8.in:1425-1431` | `work:` the deploy order of a join not traced |
| 8 | Accepted: finding 11 | the design | — |
| A1 | Accepted: finding 1 | as row 1 | `held:` `.claude/skills/progetta/SKILL.md` |
| A2 | Accepted: finding 2 | ADR 0039 | `held:` `CLAUDE.md` |
| A3 | Accepted: finding 3 | `md.4:937-944`, rerun | `held:` `.claude/skills/progetta/SKILL.md` |
| A4 | Accepted: finding 9 | ADR 0039 | `held:` `.claude/skills/progetta/SKILL.md` |
| A5 | Accepted: finding 9 | as cited | `held:` `claude_docs/principles.md` |
| A6 | Accepted: finding 6 | the plan | `held:` `.claude/skills/revisiona/checklist.md` |
| A7 | Accepted: finding 8 | as row 6 | `held:` `claude_docs/principles.md` |
| A8 | Accepted: finding 8 | the design | `work:` how the program reads the layout not designed |
| A9 | Accepted: finding 7 | as row 5 | `held:` `claude_docs/principles.md` |
| A10 | Accepted: finding 4 | as row 2 | `work:` as row 2 |
| A11 | Accepted: finding 11 | as cited | — |
| A12 | Accepted: finding 10 | the grep | — |

### Rebuttal

None: no finding was rejected.

## Sources

- mdadm `4.6`: `config.c:366-376`, `mdopen.c:268-281`; with `gh api`, 2026-12-20. The rest
  as the critics cite it, not reread.
