<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of design-the-disks-of-the-server, 2026-12-20

- Skill: /revisiona
- Commit read: `a2a46b1`, with the design
  `claude_docs/reports/designs/2026-12-20-the-disks-of-the-server-3.md` and ADRs 0035 to
  0042, not yet committed, in the worktree `server-disks-spec`.

## Verdict

Not ready: finding 1 is blocking: an md data set other than the partner shape's mounts
with a member gone. The stacks and the schema hold. Level: full.

## Findings

"Critic" is the one of the first half of the checklist, "critic A" of the second.

1. Blocking, verified; critic. design:84,89-93,109-111: only `md_fast` of the partner
   shape is masked; one disk grown by its own kind, and a partner replaced by a fast
   disk, keep md data sets whose last-resort timer starts them after 30 s
   (`udev-md-raid-assembly.rules:42`, mdadm 4.6), against ADR 0035.
   - Fix: mask the timer of every md data array, by name; A's VM test reboots a grown set
     with a member gone.
2. Important, verified; critic and me. B's VM test adds an HDD as `none`, which C brings;
   C does not say that `join` and `replace` learn the partner shape.
   - Fix: `none` and spares in B, or that test in C; the join rules with each shape.
3. Important, verified; critic. disko sets `--raid-devices` to the members listed and puts
   `extraArgs` before each (`lib/types/mdadm.nix:66-73`): it creates no spare and no single
   write-mostly member, and a join that grows the array makes an HDD active.
   - Fix: the hook that adds spares named as a workaround (principle 8), and the join
     adding a slower disk as a spare.
4. Important, verified; critic and critic A. `PROGRAM logger` is run by `execl`, which
   searches no `PATH` (`mdmonitor.c:633-634`): every md event is lost without a word.
   - Fix: mdmonitor's own `--syslog`.
5. Important, verified; critic. `crypttab.nix:12` reads `cfg.bulk` and `layout.nix:159`
   reads `hibernation` whenever the disks are on: a server fails evaluation
   (`modules/disks/tests.nix:106-109`).
   - Fix: each under its option's `isDefined`, in A.
6. Important, inferred; critic. "None on vader" has no check, while A rewrites
   `root.nix`, `home.nix` and `layout.nix`.
   - Fix: vader's `drvPath` compared once in the pull request, not a saved copy
     (`claude_docs/code/tests.md:71`).
7. Important, verified; me, critic and critic A. `status` exits 2 until the first monthly
   check, while the Rollout expects 0 after the install.
   - Fix: "never checked" as its own exit, or a first check at the end of the install.
8. Important, inferred; critic. The names of arrays, partitions, integrity devices and
   subvolumes are identifiers of formatted data; a rename passes CI and breaks a server.
   - Fix: a unit test that pins them as literals.
9. Important, verified and reproduced; critic A. The check service: its
   `ProtectSystem=strict` and `ProtectHome` leave no writable mount for a repairing scrub
   (`fs/btrfs/ioctl.c:3157-3158`, v6.18), and its four settings score 6.2 against the
   threshold of 50; nixpkgs's `services.btrfs.autoScrub` is dropped with no reason
   (`btrfs.nix:157-250`); a check with data unmounted could be recorded whole; no
   `Persistent`.
   - Fix: `autoScrub`, native and hardened, and a small md oneshot with `Persistent`; a
     check with a set unmounted recorded as partial.
10. Important, verified at the source; critic A. Writes made while a btrfs set is reduced
    land in `single` chunks, which a replace leaves single (`block-group.c:87-131`;
    btrfs-man5 `:420-435`, v7.3); `status` would say whole.
    - Fix: `btrfs replace`, then a soft convert; `status` reads `allocation/*/single`; A's
      test does it.
11. Important, verified; critic A. Four VM tests of 5 to 10 minutes join a slices job of
    30 minutes run in turn (`../.github/workflows/monados.yml:141`); the plan names
    neither `flake-modules/vm-tests.nix` nor the outputs that build `monad-disks` and run
    `systemd-analyze` from `test:unit`.
    - Fix: those wirings, and the job's time, in the plan.
12. Important, inferred; critic A. X is against bare disks, but every stack has LUKS, and
    the benchmark's NVMe is bound by the cipher (`claude_docs/code/modules/disks.md`):
    every NVMe stack misses X by construction.
    - Fix: X against LUKS on one disk.
13. Important, verified; critic A. The spec's one disk, "installs once the host states
    that its death loses all", has no option since `alone` went.
    - Fix: that statement in the schema, refused when absent.
14. Important, verified; critic and critic A. Out of line: ADRs 0037 and 0041 cite old
    increments; B's docs miss `claude_docs/code/scripts.md`, `topics/ci/renovate.md`.

## Doors

- The layout of a formatted server, one-way; the yes comes with the installer; finding 8
  guards its identifiers.

## Since the last review

`…-design-the-disks-of-the-server-3.md`: nine findings fixed; 1, 6 and 9 in part
(findings 1, 2 and 9 here).

## Checks

Not applicable: a design, no code changed.

## Independent critique

- Level: full, because the design is a one-way door of `modules/disks/`.
- Critic: `.claude/agents/critic.md`, twice, one half of the checklist each; my findings
  were written before either returned.
- Count: 9 findings: 9 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal.
  Cost: 110526 tokens, 5 minutes.
- Count A: 10 findings: 10 accepted, 0 rejected, 0 to decide; 0 withdrawn after the
  rebuttal. Cost: 142204 tokens, 8 minutes.
- The briefs are those of
  `claude_docs/reports/reviews/2026-12-20-design-the-disks-of-the-server-3.md`, word for
  word, with the design `…-the-disks-of-the-server-3.md`, the review `…-3.md`, ADRs 0035
  to 0042, and the store paths of the pinned `mdadm` and `integritysetup` added; critic A
  also read `Taskfile.yml` and `scripts/test/unit`.

### Reply

- I was given the design `claude_docs/reports/designs/2026-12-20-the-disks-of-the-server-3.md` with the review it answers, its spec, ADRs 0035 to 0042, the code and docs of its paths, and the bar (my half of the checklist). I was not given the author's verdict, and the brief did not suggest one. I wrote nothing in any working tree; the upstream files went to `/tmp/critic-md`. This reply runs past 400 words because none of its important findings can be dropped.
- Tools: Read, Bash, WebSearch, SubagentHandback. WebSearch was not used.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | Only the fast data of the partner shape gets the masked timer. A one-disk set that grows by a disk of its own kind keeps md (design:89-93). So does a partner replaced by a fast disk. Each of those md data sets then starts degraded after 30 s and mounts its data, against ADR 0035. | blocking | design:84,89-93,109-111; mdadm-4.6 `udev-md-raid-assembly.rules:42` | verified | the mask on every md data array, and B's VM test rebooting the grown set with a member gone |
| 2 | B's VM test adds "an HDD as `none`", but `none` and the spares on slower disks only arrive in C. So B cannot ship before C. | important | design:207, 221-223 | verified | `none` moved into B |
| 3 | disko cannot create spares or a single write-mostly member. It sets `--raid-devices` to the number of listed members and places `extraArgs` before every device. The design also lets "join: add then grow" make an HDD's system member active. | important | disko `lib/types/mdadm.nix:66-73`; `mdadm.8.in:450-455,756-762` | verified | a named mechanism, recorded as a workaround (principle 8) |
| 4 | `PROGRAM logger` fails without a word: mdmonitor calls `execl`, which does not search PATH, so every md event is lost. Upstream's own way is `--syslog` on the service. | important | mdadm-4.6 `mdmonitor.c:633`; `systemd/mdmonitor.service` comments | verified | an absolute path, or `--syslog` |
| 5 | Two files outside the guard still read workstation options. `crypttab.nix:12` reads `cfg.bulk` whenever disks are enabled, and `layout.nix:159` reads `hibernation`. On a server either read fails evaluation, and plan A guards neither file. | important | `modules/disks/tests.nix:106-109` shows the error | verified | each file put under its option's `isDefined` |
| 6 | "None on vader" has no check behind it, yet A rewrites `root.nix`, `home.nix` and `layout.nix`, which vader evaluates. | important | design:180-181, 217-220 | inferred | a unit test that compares vader's toplevel drvPath before and after |
| 7 | `status` exits 2 while no check has run, yet Rollout expects 0 right after the first install. | important | design:142-144 vs 233-234 | verified | a first check run at install |
| 8 | The names of arrays, partitions, integrity devices and subvolumes become identifiers the formatted data depend on. Nothing freezes them, and VM tests format fresh, so a rename passes CI and breaks the boot of a formatted server. | important | checklist "State and data" | inferred | a unit test that pins the names |
| 9 | Some docs are out of line. ADR 0041 cites "increment B" and "F", which are now A and E. ADR 0037 cites "increment 2". Plan B leaves out `code/scripts.md`, `topics/ci/renovate.md` and `tests.md`. | important | ADR 0041 Risks and Confirmation; `grep -rln INSTALLER claude_docs` | verified | — |

Three minor findings were dropped: A writes the JSON before anything reads it, a check's `mismatch_cnt` is unreliable on RAID1 (`md.4:836-840`), and `swraid.nix:82` should read 83.

- Runner-up: write-behind on the partner. Every acknowledged write sits on the fast disk. Losing one takes two faults, and "a power event does both" has no source behind it. In return, X keeps a single rule and the lone fast disk writes at its own speed.
- Right as it is:
  - `CREATE names=yes` gives `md_<name>`: disko's `--homehost=any` makes the array local, so its name is used and stripped of the host (`Incremental.c:218-250`, `mdopen.c:270`).
  - `isDefined` exists (`lib/modules.nix:1492`).
  - `mdadm.conf` reaches the initrd (`swraid.nix:83`).
  - The pinned systemd 262.2 ships `sysinit.target.wants/integritysetup.target` and both integritysetup binaries.
  - `luksroot.nix:372-373` already brings the dm udev rules.
  - Each of the twelve findings has an answer; finding 6 holds only in part (row 2).

### Reply A

- **What I was given:** the design `claude_docs/reports/designs/2026-12-20-the-disks-of-the-server-3.md`, the review before it, the spec `-2`, ADRs 0035–0042, the code and docs of the paths it touches, and my half of the checklist (Services, Security, Dependencies and cost, Tests). I was not given the author's verdict, and the brief did not suggest one. I wrote nothing in any working tree. Upstream files and two scratch unit files went to `/tmp/critic-b/`. This reply runs past 400 words because none of its important findings can be dropped.
- **Tools:** Read, Bash, WebSearch, SubagentHandback. WebSearch was not used.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | The check service's hardening blocks its own scrub, and fails its own gate. A scrub that repairs needs a writable mount, but `ProtectSystem=strict` and `ProtectHome` make every mount read-only or hidden. The four settings listed score 6.2, which is above the threshold of 50. | important | linux v6.18 `fs/btrfs/ioctl.c:3157-3158` (`mnt_want_write_file`); nixpkgs `btrfs.nix:215,218,238`; reproduced with systemd-262.2 `systemd-analyze security --offline=yes --threshold=50` on `/tmp/critic-b/units/as-designed.service`: 6.2, exit 1 | verified, reproduced | the scrubbed mount points named writable, plus a listed unit that scores 5.0 or less |
| 2 | The design drops nixpkgs's `services.btrfs.autoScrub` for a scrub of its own, and gives no reason. Design 2026-12-19:130 used it. Principle 8 asks for the native mechanism first, and that mechanism already encodes the lessons that finding 1 misses. | important | `btrfs.nix:55-56,157-250`; design-3 choice 6 | verified | a rejection row naming the criterion it loses on |
| 3 | No design covers how a btrfs set restores redundancy: `replace` exists only as md's `--with`. Writes made while degraded land in single chunks, which a later replace leaves single. `status` would then say whole. Test A has no replace step, so R2's "a new disk restores redundancy" goes untested on btrfs. | important | v6.18 `block-group.c:87,104-109,129-131`; btrfs-progs v7.3 `btrfs-man5.rst:420-435`; design:150-154, 206 | verified (source), inferred (in practice) | a btrfs replace with a soft convert, a check of `allocation/*/single`, and A's test doing it |
| 4 | The new VM tests do not fit CI or the plan. The slices job allows 30 minutes and runs its tests one after another. Four new tests of 5 to 10 minutes each come on top of today's 4 minutes. The plan names neither `flake-modules/vm-tests.nix` nor a flake output that builds `monad-disks` and runs `systemd-analyze` from `test:unit`. | important | `../.github/workflows/monados.yml:141`; `scripts/test/slice:157-170`; `flake-modules/vm-tests.nix:27-29`; `scripts/test/unit:149-154` | verified | a plan step for the job and for those wirings |
| 5 | Goal X compares against bare disks, but every stack has LUKS. On the benchmark's NVMe the cipher is the limit, so every NVMe stack misses X by construction. | important | `claude_docs/code/modules/disks.md:161-162`; design:43-45 | inferred | X defined against LUKS on one disk, or measured |
| 6 | The spec's answer for one disk, "installs once the host states that its death loses all", was dropped along with `alone`. No option states it. | important | spec-2:38; design-2:82; `grep` of design-3 | verified | an option or a refusal that does it |
| 7 | The Rollout says `status` exits 0 after the first install. Yet `status` exits 2 while no check has run, so every new server reports 2 for up to a month, mixed in with a missing JSON. | important | design:142-144 against 233-234 | verified | a separate exit for "never checked" |
| 8 | Nothing defines a check that cannot read all the data. Data unmounted under ADR 0035 cannot be scrubbed, yet the result could still record a full check. The timer has no `Persistent`, so a server off at the set time skips the month (R10). | important | design:145-147; `btrfs.nix:250` | inferred | a test in D with the data unmounted |
| 9 | `PROGRAM logger` must be an absolute path: `execl` does not search `PATH`, and a failed exec exits 2 with nothing logged. `--syslog` is upstream's own option. | minor | mdadm-4.6 `mdmonitor.c:633-634`; `mdmonitor.service` comments | verified | — |
| 10 | The increment letters disagree. Pre-mortem 1 says B, but the test table puts that test in A. ADR 0041 cites "B" and "F". | minor | design:171, 206; ADR 0041 Risks and Confirmation | verified | — |

One minor finding was dropped: a `UMask=0077` on the check service would make its result unreadable to an unprivileged `status`.

- **Runner-up:** the native units. `btrfs-scrub@` from nixpkgs is already hardened as the kernel requires, has `Persistent`, and runs at idle I/O priority. For md, a small oneshot is enough. The Go program then only reads the state. That means less root code and less hardening to get right. It loses only the md-then-btrfs order, which nothing in the spec needs.
- **Right as it is:**
  - `CREATE names=yes` yields `md_<name>` (mdadm-4.6 `config.c:372`, `mdopen.c:270`).
  - disko's `--homehost=any` keeps arrays from being foreign, so udev still asks for the last-resort timer (`Incremental.c:219-224`, assembly rules `:42`).
  - md's sysfs (`md.c:5303,5416`) and btrfs's `devinfo` (`sysfs.c:76-78`) are readable by every user.
  - `--assume-clean` after zeroing is documented (`mdadm.8.in:796-810`). disko passes `--force`, so a one-member array works.
  - The threshold of 50 is the start of MEDIUM (`analyze-security.c:1762`).
  - `isDefined` is at `lib/modules.nix:1492`.
  - Each of the earlier review's twelve findings has an answer.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: finding 1 | the assembly rule | `work:` the mask tied to one shape, not to md data |
| 2 | Accepted: finding 2 | the plan | `held:` `.claude/skills/revisiona/checklist.md` |
| 3 | Accepted: finding 3 | `lib/types/mdadm.nix:66-73` | `held:` `claude_docs/principles.md` |
| 4 | Accepted: finding 4 | `mdmonitor.c:633` | `held:` `.claude/skills/progetta/SKILL.md` |
| 5 | Accepted: finding 5 | `crypttab.nix:12` | `held:` `.claude/skills/progetta/SKILL.md` |
| 6 | Accepted: finding 6, fixed without a saved copy | `claude_docs/code/tests.md:71` | `held:` `claude_docs/principles.md` |
| 7 | Accepted: finding 7 | the design | `work:` |
| 8 | Accepted: finding 8 | the checklist | `held:` `.claude/skills/revisiona/checklist.md` |
| 9 | Accepted: finding 14 | the ADRs | `work:` |
| A1 | Accepted: finding 9 | reproduced by the critic | `held:` `.claude/skills/progetta/SKILL.md` |
| A2 | Accepted: finding 9 | `btrfs.nix:157-250` | `held:` `claude_docs/principles.md` |
| A3 | Accepted: finding 10 | btrfs-man5 v7.3 | `work:` |
| A4 | Accepted: finding 11 | `monados.yml:141` | `held:` `claude_docs/principles.md` |
| A5 | Accepted: finding 12 | `disks.md` | `work:` |
| A6 | Accepted: finding 13 | the spec | `held:` `.claude/skills/progetta/SKILL.md` |
| A7 | Accepted: finding 7 | the design | — |
| A8 | Accepted: finding 9 | `btrfs.nix:250` | `work:` |
| A9 | Accepted: finding 4 | as row 4 | — |
| A10 | Accepted: finding 14 | the design | — |

### Rebuttal

None: no finding was rejected.

## Sources

- Read by the critics at the pinned versions, rerun by me for findings 1 and 4 through
  their citations; tools: `gh` 2.107.0, the pinned `mdadm` and `integritysetup`, nix;
  2026-12-20. Not reread by me: the rest of the critics' citations.
