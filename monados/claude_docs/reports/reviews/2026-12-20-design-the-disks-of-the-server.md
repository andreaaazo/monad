<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of design-the-disks-of-the-server, 2026-12-20

- Skill: /revisiona
- Commit read: `a2a46b1`, with the design
  `claude_docs/reports/designs/2026-12-19-the-disks-of-the-server.md`, its specs and ADRs
  0035 to 0039, not yet committed, in the worktree `server-disks-spec`.

## Verdict

Not ready: finding 1 is blocking, and ten more stand. The tiers by kind break R2 and R5
of the spec, and the system set does not repair every block. Level: full, a one-way door
of `modules/disks/`.

## Findings

"Critic" is the one of the first half of the checklist, "critic A" of the second.

1. Blocking, verified; critic and critic A. design:69-73, 187-191: with 1 NVMe and HDDs,
   the system and the fast data sit on one disk (R2); a faster disk added moves every
   tier (R5); A1 has no test.
   - Fix: the system md on every disk, slower members write-mostly, and A1 in the VM
     test; `/progetta` weighs it.
2. Important, verified; critic A. design:90: md `check` only counts mismatches and
   `repair` picks a leg (`md.4:756-790`, mdadm 4.6), and a scrub through md reads one leg:
   R3 and R10 fail on the system.
   - Fix: S2 weighed again, or another system stack.
3. Important, reproduced; critic and critic A. design:133: `mdcheck_start.service` runs
   `/usr/share/mdadm/mdcheck` (`Makefile:165`), which nixpkgs does not install
   (`package.nix:31-49`).
   - Fix: a timer of the slice. Proposal 1: "Aggiungila (Recommended)", added.
4. Important, verified; me, critic and critic A. design:196-198: increment 2 joins the
   workstation's refactor and the server layout, and misses the readers of `monad.disks`
   and the ISO.
   - Readers: `root.nix:12`, `home.nix:7`, `crypttab.nix:14`, `roles/workstation.nix:25-32`,
     `plan.nix:16,20`, `installer/program/tests.nix:56`.
   - Fix: split it, list them, place `hibernation`, `battery`, `reservedSize`. Proposal
     2: "Aggiungila (Recommended)", added.
5. Important, verified; me, critic and critic A. design:133-138, 174: R7 needs root
   (`fs/btrfs/ioctl.c:3203`, v6.18), so R9 fails at login; the program is md's `PROGRAM`
   and partitions disks too.
   - Fix: a root service writes the state for the login; events on a read-only path; the
     join refuses a disk in use.
6. Important, verified; me, critic and critic A. design:194: the benchmark cannot be
   built (no dm-integrity in disko), is unpriced in CI, prices S2 on `null_blk` in memory,
   keeps the losers, and sets X after the costs.
   - Fix: X set by `/progetta`; a device with a real write cost; the losers removed.
7. Important, verified; me and critic. NOCOW, given to `vms` (`layout.nix:101-106`),
   turns off checksums (`ch-scrub-intro.rst:20-24`, btrfs-progs 7.3): R3 fails there.
   - Fix: refused on the server, with a unit test.
8. Important, verified; me. design:187: "vader's `disko.devices` as before" is the saved
   copy that `claude_docs/code/tests.md:71` rejects.
   - Fix: the workstation's tests as they are.
9. Important, verified; me and critic. design:227, 253-254: DUP repair, `password-cache`
   and disko adding no member are not read at the pinned source; files "written into
   `/`" on a missing ESP is refuted, `install-grub.pl:776-787` stops on failure.
   - Fix: read each; the ESP goes to the boot slice's design.
10. Minor, verified; me and critic A. design:136: the warning is `swraid.nix:59-63`, and
    `PROGRAM` is a need of mdmonitor, not a silenced warning.
11. Minor, inferred; critic A. ADR 0035 stops the services while the data wait, with no
    mechanism and no test.

## Doors

- The layout of a formatted server, one-way. ADR 0038 approved a shape that finding 1
  breaks: `/progetta` changes it, and the owner says yes again.
- The rest is two-way until the first install.

## Since the last review

None: no earlier review of this design.

## Checks

Not applicable: a design, no code changed.

## Independent critique

- Level: full, because the design is a one-way door of `modules/disks/`, a critical part
  of `claude_docs/overview.md`.
- Critic: `.claude/agents/critic.md`, twice: the first half of the checklist (rows 1 to
  10), the second (rows A1 to A9). My own findings were written before either returned.
- Count: 10 findings: 10 accepted, 0 rejected, 0 to decide; 0 withdrawn after the
  rebuttal. Cost: 100566 tokens, 8 minutes.
- Count A: 9 findings: 9 accepted, 0 rejected, 0 to decide; 0 withdrawn after the
  rebuttal. Cost: 87372 tokens, 4 minutes.
- No case of `claude_docs/evals/` is seeded for proposal 1: its fault lies in the output
  of a pinned package, which a patch of the repo cannot hold. The bar of `/revisiona`
  changed: `/revisiona eval` measures it again.

### Brief

You are an independent critic of a design of the monados project (a NixOS flake), in a design review before any code exists. Find what is wrong. Each finding with evidence anyone can rerun.

#### The work

Everything is in the git worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-spec/monados` (uncommitted work; read it there, not in `/home/andreaaazo/Dev/monad/monados`):
- The design, read whole: `claude_docs/reports/designs/2026-12-19-the-disks-of-the-server.md`.
- The spec it serves, whose requirements and non-goals join the bar: `claude_docs/reports/specs/2026-12-19-the-disks-of-the-server-2.md`.
- Its ADRs: `claude_docs/decisions/0035-*.md` to `0039-*.md`.
- The code and docs of every path its plan touches: `modules/disks/` with `claude_docs/code/modules/disks.md`; `roles/` with `claude_docs/code/roles.md`; `installer/` with `claude_docs/code/installer.md`; `claude_docs/code/modules/boot.md`, `claude_docs/code/modules/persistence.md`, `claude_docs/code/tests.md`, `claude_docs/code/benchmarks.md`.

#### The bar

- `CLAUDE.md` of the worktree first, then `claude_docs/principles.md`, whole, and the "Design characteristics" of `README.md`.
- From `.claude/skills/revisiona/checklist.md`: the "Scale of gravity", and your sections only: "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update".
- Sources at the versions the project pins, as `claude_docs/sources.md` says (store paths from `nix --extra-experimental-features 'nix-command flakes' flake archive --json --dry-run path:.` run in `monados/`; GitHub with `gh api 'repos/<o>/<r>/contents/<path>?ref=<tag>' -H 'Accept: application/vnd.github.raw'`: systemd v262.2, btrfs-progs v7.3, mdadm-4.6, linux v6.18).

#### The question

Find what is wrong. Each finding with evidence anyone can rerun. For this design: does it do what was asked, no less and no more? Is every option verified on its source, the runner-up argued, each one-way door given its plan, each non-goal sound, each goal with its measure, each test at the lowest level, and the plan complete, cut into increments that ship apart, in order for `/implementa`? Walk each of your sections over what the design will write.

By words: no `WebFetch`, no long test (nothing that starts a virtual machine or a benchmark), nothing written in any working tree.

### Reply

- I was given the design, the spec `-2`, ADRs 0035 to 0039, and the code and docs of the paths the plan touches, all in the `server-disks-spec` worktree. I was not given the author's verdict. This reply runs past 400 words because it has one blocking finding and several important ones.
- Tools: Read, Bash, WebSearch, SubagentHandback. I used Read and Bash only. I wrote nothing to any working tree, and the only temporary files went to `/tmp`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | The rule "tiers by kind" breaks R2 and R5. With 1 NVMe and N HDDs, the system and the fast data each sit on one disk, so the host must state `alone` and one dead NVMe loses them. Adding a faster disk later changes "the fastest kind present", so the role of every disk changes and the disks must be formatted again. That is the spec's kill test A1, and no increment runs it. | blocking | design:69-73, 187-191; spec R2, R5, "Risks" A1; first spec:304 ("mirroring must take priority") | verified on the design's own rule | a VM test where an NVMe joins two HDDs with no reformat, and 1 NVMe with 2 HDDs survives the NVMe pulled |
| 2 | R10 on the system md cannot run. The pinned mdadm 4.6 unit runs `/usr/share/mdadm/mdcheck`, and that file does not exist in the store output. | important | `grep ExecStart /nix/store/b8f6vkqzm2xx6vn7j53g0mdi05d6n7zg-mdadm-4.6/lib/systemd/system/mdcheck_start.service` gives `/usr/share/mdadm/mdcheck`; `find` on that output finds no `mdcheck`; this path is the `mdadm.outPath` of nixpkgs `23bf3288` | reproduced | a `mdcheck` that the pinned package installs |
| 3 | The plan is incomplete. Increment 2 names only `options.nix` and `layout.nix`, but six other files read the current `monad.disks` paths and break with the new layout. The blast radius names vader only and leaves out the ISO. | important | `modules/disks/root.nix:12-13`, `home.nix:7-8`, `crypttab.nix:14`; `roles/workstation.nix:25-32`; `installer/program/internal/installation/nix/plan.nix:16,20`; `installer/program/tests.nix:56` | verified | an increment 2 that lists these files |
| 4 | The design never says where `hibernation`, `battery` and the read-only `reservedSize` go under the `attrTag`, nor what the installer reads for a server. | important | `options.nix:86-101` | verified | a schema in the design for these three |
| 5 | Increment 2 holds two steps that ship apart: the workstation schema refactor, which reaches vader and the ISO, and the new server layout. | important | checklist, "One change, one increment" | verified | the two as separate increments |
| 6 | R3 fails for NOCOW files: NOCOW turns off checksums, so btrfs RAID1 cannot tell the good copy and may return corrupted data. The shared code marks `vms` (VMs and databases) NOCOW, and the design never says that the "services" data on the server avoid it. | important | btrfs-progs v7.3 `Documentation/ch-scrub-intro.rst:20-30`; `layout.nix:101-106,131-133` | verified on source, inferred for the design | a refusal of NOCOW on the server, with its unit test |
| 7 | The benchmark that settles a one-way door cannot price S1 against S2 on NVMe. Its NVMe is `null_blk` in memory, where the cipher is the limit. DUP sits above LUKS and doubles the cipher work. dm-integrity sits below LUKS, so its extra writes go to memory at almost no cost. | important | `claude_docs/code/modules/disks.md:161` | inferred | a benchmark device with a real write cost |
| 8 | R9 runs the R7 program at login as the owner, but reading the scrub progress needs `CAP_SYS_ADMIN`. The "Surface" names no privilege for this. The same program also formats disks (R5) and runs as root as mdmonitor's `PROGRAM`. | important | Linux v6.18 `fs/btrfs/ioctl.c:3203`; design:133-138, 174 | verified | a design of the privilege and a read-only event path |
| 9 | Nothing supports the claim that a write to an unmounted ESP "lands in `/`". `install-grub.pl` stops when `grub-install` fails, and GRUB 2.14 has a "doesn't look like an EFI partition" error. A rebuild with a dead fast disk may then fail. | important | nixpkgs `install-grub.pl:776-787`; `strings` on the GRUB 2.14 `grub-install` binary of the store | inferred | a switch run against an unmounted `mirroredBoots` path |
| 10 | Several claims of the one-way door were never reread at the pinned versions: "disko adds no member", `password-cache`, and DUP repair (the scrub doc names RAID1 only). This goes against principle 15. | important | design:253-254 | verified | each claim read at its pinned source |

Four minor findings did not fit and are dropped.

- Runner-up: put the system md RAID1 on every disk, with the slower members marked write-mostly. It keeps R2 for 1 NVMe with N HDDs, and a faster disk added later simply joins. Its cost is one `mdadm --manage` step, which the R5 program needs anyway: disko does mark every member, because it passes its extra arguments before all the devices (`lib/types/mdadm.nix:66-73`).
- Right as it is:
  - The assertion against an md RAID1 ESP is real (`grub.nix:880-883`).
  - `keyFileTimeout` becomes `keyfile-timeout` in the systemd initrd (`luksroot.nix:47`).
  - The mdadm units, the last-resort timer among them, are in the initrd (`swraid.nix:82-87`), and disko turns on `boot.swraid`.
  - The `attrTag` over a new slice is sound.
  - The non-goals of ADR 0039 are consistent.

### Brief A

You are an independent critic of a design of the monados project (a NixOS flake), in a design review before any code exists. Find what is wrong. Each finding with evidence anyone can rerun.

#### The work

Everything is in the git worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-spec/monados` (uncommitted work; read it there, not in `/home/andreaaazo/Dev/monad/monados`):
- The design, read whole: `claude_docs/reports/designs/2026-12-19-the-disks-of-the-server.md`.
- The spec it serves, whose requirements and non-goals join the bar: `claude_docs/reports/specs/2026-12-19-the-disks-of-the-server-2.md`.
- Its ADRs: `claude_docs/decisions/0035-*.md` to `0039-*.md`.
- The code and docs of every path its plan touches: `modules/disks/` with `claude_docs/code/modules/disks.md`; `roles/` with `claude_docs/code/roles.md`; `installer/` with `claude_docs/code/installer.md`; `claude_docs/code/modules/boot.md`, `claude_docs/code/modules/persistence.md`, `claude_docs/code/modules/users.md`, `claude_docs/code/tests.md`, `claude_docs/code/benchmarks.md`.

#### The bar

- `CLAUDE.md` of the worktree first, then `claude_docs/principles.md`, whole, and the "Design characteristics" of `README.md`.
- From `.claude/skills/revisiona/checklist.md`: the "Scale of gravity", and your sections only: "Services", "Security", "Dependencies and cost", "Tests".
- Sources at the versions the project pins, as `claude_docs/sources.md` says (store paths from `nix --extra-experimental-features 'nix-command flakes' flake archive --json --dry-run path:.` run in `monados/`; GitHub with `gh api 'repos/<o>/<r>/contents/<path>?ref=<tag>' -H 'Accept: application/vnd.github.raw'`: systemd v262.2, btrfs-progs v7.3, mdadm-4.6, linux v6.18; cryptsetup v2.8.8 is on GitLab, raw files through `curl`).

#### The question

Find what is wrong. Each finding with evidence anyone can rerun. For this design: does it do what was asked, no less and no more? Is every option verified on its source, the runner-up argued, each one-way door given its plan, each non-goal sound, each goal with its measure, each test at the lowest level, and the plan complete, cut into increments that ship apart, in order for `/implementa`? Walk each of your sections over what the design will write.

By words: no `WebFetch`, no long test (nothing that starts a virtual machine or a benchmark), nothing written in any working tree.

### Reply A

- I was given the design, its spec, ADRs 0035 to 0039, the code and docs of the paths it touches, and the bar. I was not given the author's verdict, and the brief suggested none. This reply runs past 400 words because none of its important findings can be dropped. I changed nothing in any working tree.
- Tools available in this run: Read, Bash, WebSearch, SubagentHandback. I used Read and Bash (`gh api`, `nix eval`, `grep`, `sed`) and did not use WebSearch.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | Tiers by kind leave any kind with one disk unmirrored, so a common mix such as 1 NVMe with 1 or 2 HDDs needs `alone` and loses data when that disk dies, which breaks R2 and G2. The spec allows `alone` only for a machine with one disk. | blocking | design:69-73; spec:38 (FAQ), spec:68 (R2), spec:100-101 ("per ogni caso") | verified | a layout for 1 NVMe and 1 HDD that keeps R2 without `alone` |
| 2 | The tiers are derived from the kinds in `host.nix`, so adding a disk of a faster kind moves the fast tier, and the declared layout no longer matches the formatted disks. R5 does not say which set a new disk joins, and the Tests table has no test for A1, the spec's riskiest assumption. | important | design:69-70, 137-138, 180-181, 185-191; spec:113-114 | inferred | a rule that pins the tiers at format time, and the A1 VM test in the plan |
| 3 | `mdcheck_start` is not native: in the pinned mdadm its `ExecStart=/usr/share/mdadm/mdcheck` points to a file the package does not ship. NixOS also ignores `[Install]`, and no NixOS module mentions mdcheck, so the check for R10 never runs. | important | `nix eval …#legacyPackages.x86_64-linux.mdadm.outPath` gives `/nix/store/b8f6…-mdadm-4.6`; its `mdcheck_start.service` has that ExecStart, and `find` finds no `mdcheck`; mdadm-4.6 `Makefile:165,320-323`; `grep -rn mdcheck nixos/modules` is empty | reproduced | a NixOS option or patch that installs and enables mdcheck |
| 4 | On S1, R3 and R10 do not hold for every block. btrfs scrub reads each block through md from one leg only. md `check` only counts mismatches, a count md.4 says cannot be read reliably on RAID1, and `repair` overwrites with an arbitrary leg. A bad block on the leg not read stays hidden until a rebuild. | important | mdadm-4.6 `md.4:756-790, 812-840`; design:90 ("inferred") | verified (md), inferred (btrfs leg choice) | a VM test that corrupts each leg in turn and sees a scrub repair it |
| 5 | The R7 program needs root, so R9 ("the login runs it") fails for a normal account, and the privilege it would need is not in Surface. | important | linux v6.18 `fs/btrfs/ioctl.c:3203-3204` (scrub progress needs CAP_SYS_ADMIN); design:133-136, 170-176 | verified | a design of how an unprivileged login reads the state |
| 6 | Setting the R7 program as md's `PROGRAM` only silences a warning, a workaround under principle 8. mdadm calls `PROGRAM` as root with event arguments, and the same program also partitions disks and runs `replace`. The design also cites the warning at the wrong lines. | important | nixpkgs `swraid.nix:15-16, 59-63` (design says 36-38); design:134-138 | verified | the program's interface keeping mdadm's events apart from the destructive commands |
| 7 | Increment 2 does not list everything the move to `monad.disks.layout` breaks: the installer's unit test, the installer's plan, the workstation role and its doc. | important | `installer/program/tests.nix:56`; `installer/program/internal/installation/nix/plan.nix:16,20`; `roles/workstation.nix:25-32`; design:197-198 | verified | those files in increment 2 |
| 8 | Increment 1 cannot be built as written, and its CI time is not priced. disko has no dm-integrity type, and the harness compares two disko scripts on one disk, so bare multi-disk runs, S2 and D2 need a new harness on top of today's ~30 minutes. | important | disko `a4a30114` `lib/types/` (no integrity); `modules/disks/benchmark/machines.nix:99-137`; `disks.md` "Benchmark" | verified | a plan for that harness, with its CI minutes |
| 9 | ADR 0035 promises that the services stay stopped while the data are unmounted, but this design gives no mechanism for it and its R8 test does not check it. | minor | ADR 0035 "Decision"; design:190 | inferred | an interface for services to depend on the data mounts, with its test |

One minor finding was dropped: Goals (design:37) leaves out that R7, R9 and R10 wait for increment 4.

- Runner-up: S2 (md RAID1 on dm-integrity) for the system set. A bad block becomes a read error, and md rewrites it from the other leg during its check. That fixes finding 4 natively, with 2 to 4 writes instead of DUP's 4. Writing to both members of a mirror across kinds, or `--write-mostly`, would keep R2 for a lone fast disk (finding 1).
- Right as it is:
  - `efiInstallAsRemovable` asserts against `canTouchEfiVariables` (`grub.nix:881`).
  - TPM2 binds no PCR by default (`systemd-cryptenroll.xml:656-665`, v262.2).
  - `keyFile` and `keyFileTimeout` exist and become `keyfile-timeout=` in the initrd's crypttab (`luksroot.nix:47,168-196`).
  - `autoScrub` runs monthly by default (`btrfs.nix:55-56`).
  - disko puts `extraArgs` before every member (`mdadm.nix:66-73`), so `--write-mostly` would mark them all.
  - The last-resort timer starts an md array with a disk less after 30 seconds (`OnActiveSec=30`, mdadm 4.6).

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: finding 1 | the design's own rule | `held:` `.claude/skills/progetta/SKILL.md` |
| 2 | Accepted: finding 3 | `Makefile:165`, `package.nix:31-49`, rerun | `bar:` proposal 1 |
| 3 | Accepted: finding 4 | `plan.nix:16`, rerun | `bar:` proposal 2 |
| 4 | Accepted: finding 4 | `options.nix:86-101` | `held:` `claude_docs/principles.md` |
| 5 | Accepted: finding 4 | the checklist | `held:` `.claude/skills/revisiona/checklist.md` |
| 6 | Accepted: finding 7 | `ch-scrub-intro.rst:20-24`, rerun | `work:` the kinds of the workstation not read for the server |
| 7 | Accepted: finding 6 | `claude_docs/code/modules/disks.md`, "Benchmark" | `work:` the benchmark's devices not read before it was named the measure |
| 8 | Accepted: finding 5 | `ioctl.c:3203` | `held:` `.claude/skills/progetta/SKILL.md` |
| 9 | Accepted: finding 9 | `install-grub.pl:776-787`, not rerun | `held:` `.claude/skills/progetta/SKILL.md` |
| 10 | Accepted: finding 9 | the design's Sources | `held:` `claude_docs/principles.md` |
| A1 | Accepted: finding 1 | the spec, R2 | `held:` `.claude/skills/progetta/SKILL.md` |
| A2 | Accepted: finding 1 | the spec, A1 | `held:` `.claude/skills/progetta/SKILL.md` |
| A3 | Accepted: finding 3 | as row 2 | `bar:` proposal 1 |
| A4 | Accepted: finding 2 | `md.4`, mdadm 4.6 | `work:` md's read path marked inferred, not read |
| A5 | Accepted: finding 5 | as row 8 | `held:` `.claude/skills/progetta/SKILL.md` |
| A6 | Accepted: findings 5 and 10 | `swraid.nix:55-63`, rerun | `held:` `claude_docs/principles.md` |
| A7 | Accepted: finding 4 | as row 3 | `bar:` proposal 2 |
| A8 | Accepted: finding 6 | `disks.md`, "Benchmark" | `held:` `claude_docs/principles.md` |
| A9 | Accepted: finding 11 | ADR 0035 | — |

### Rebuttal

None: no finding was rejected.

## Sources

- systemd `v262.2`; btrfs-progs `v7.3`: `ch-scrub-intro.rst:13-28`; mdadm `4.6`:
  `Makefile:120-165,307-326`, `systemd/mdcheck_start.service`, `md.4`; Linux `v6.18`:
  `fs/btrfs/ioctl.c`; all with `gh api`, 2026-12-20.
- nixpkgs `23bf3288`: `pkgs/by-name/md/mdadm4/package.nix:28-49`, `swraid.nix:55-63`,
  `install-grub.pl` (critic A); from the store, with nix.
- The repo: `installer/program/internal/installation/nix/plan.nix:16,20`,
  `claude_docs/code/tests.md:71`, `modules/disks/layout.nix`.
- Tools: `gh` 2.107.0, nix, `wc -w`. Not verified by me: the line numbers of critic A in
  `install-grub.pl` and the GRUB binary.
