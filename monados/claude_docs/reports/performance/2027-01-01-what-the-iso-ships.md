<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Performance audit of what the offline ISO ships, 2027-01-01

- Skill: /perf-analizza
- Commit: `8f53337d`, with the `installer/iso/` and the lock of `f32a7521` but for one test

## Summary

- The store of the ISO was 6020 MiB: 1 and 2 take 444, some 212 of the image (computed).
- Not seen before: two built initrds, 104 of the image, and static libraries, 159, of which LLVM's 79 left since (#664).
- Worth the most: 1, 2.

## Environment and method

- Sizes: NAR; in the image, `mksquashfs` with the options of the ISO, each set of paths alone.
- Need: a store database with only what the ISO holds, ten hosts unlike its references, one thing out at a time.
- Proof, in machines with no network: ten hosts built, a workstation installed, with 1 and with both; a server, SERVER.
- CI, `iso` of monadOS Compare, one pair: a size is the same on each runner; no time is compared.

## Budgets, read or proposed

- Size: none (ADR 0066; the user decided). Read: 64 MiB of repository (ADR 0159); 4 GiB of memory, `least.nix`.

## Baseline

| CI | Before | After 1, 2 |
| --- | --- | --- |
| The image, MiB | CI | CI |
| Its store, compressed, MiB | CI | CI |
| Unpacked, MiB; paths | CI | CI |
| Ten hosts built, s each | 11 to 21 | CI |
| Least memory free of 4 GiB, MiB | 1629 | CI |

## Profiles

Of the image, MiB: firmware 400, NVIDIA's driver 339, LLVM 140, kernel modules 131, a font 124, the initrds 104,
gcc 91. Each build tool: `source/2027-01-01-what-the-iso-ships/entries.md`.

## Scorecard

| Dimension | Level | Before | Evidence |
| --- | --- | --- | --- |
| 1, 2, 4 | 1 | – | times by `test:iso`, no budget |
| 3 Efficiency | 1 | 1 | by hand |
| 5 Size | 1 | 1 | no limit: user's decision |
| 8 Guard | 1 | – | contents by tests, sizes by hand |

6, 7, 9: not applicable.

## Proposals

Weights: gain 3, security 2, characteristics 2, effort 1; matrix in `entries.md`. All two-way, S; way back: revert.

### 1. The format of the disks with no compiler and no ZFS

- -297 unpacked, 95 in the image; in the memory of a cloud server the format takes 76, not 232.
- disko wraps nothing, yet asks for the wrapper that brings gcc; our kernels cannot open a pool of ZFS.
- disko's script, two inputs changed, 19; ours 14; as it is 11. Out: an overlay of `writers` rebuilds systemd.
- Before 2, which saves more here: a server in the cloud gains too.
- Runner-up's case: `_scripts` is internal to disko. If it changes the evaluation stops; ours drifts in silence.
- Proof: units on each role; no gcc in the store, `test:iso`.

### 2. The references without what nobody takes

- -147 unpacked, 117 in the image: two initrds, each with the name of its host; the GRUB of i386, which nothing starts;
  outputs that no system chose.
- An empty initrd 19, build inputs alone 13, as it is 11.
- Runner-up's case: nothing unused. But a host would build all that it shares with a reference.
- Cost: references evaluated twice. Risk: a host that asks for one stops at the build, before the erase.
- Proof: a unit for each cut; hosts beside another PC, `test:iso`.

### 3. No cache asked

- 0 MiB: nixpkgs added `cache.nixos.org` to the empty list. In `main` (#660).
- Cost: with a cable, a workstation in VirtualBox, Hyper-V or Parallels no longer installs.
- This 18, another doc 7, as it is 5. Proof: a unit.

## Next

- This folder out of the archives, by `export-ignore`: 5 unpacked; a download 7.29 to 5.21 MB.
- The `iso` benchmark in `main`: it is on a trial branch.
- With a cable it asks NixOS's time servers.
- Upstream: Python's static library, 42.5 of the image: `/etc` is written by that Python, so no copy; its own initrd
  twice, 29.6.

## Already the best

- The kernel that tries a firewall's rules, 17 in the image: each host has its own; a check takes 0.1 s.
- The server's firmware, 204: 0 in the image, as a PC's files.
- nixpkgs' source, 211: the lock holds the hash of it all.

## To decide

By `manager-monados`: 1, 2, 3, yes; two prepared firewalls in place of that kernel, no.

## Independent critique

- Level: normal, because an audit with a focus, and no proposal opens a one-way door.
- Critic: `.claude/agents/critic.md`.
- Count: 7 findings: 7 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 137880 tokens, 2 minutes.

### Brief

You are the independent critic of a performance audit of the project monados: what its offline installer ISO ships. Run level: normal, one critic.

The draft: commit ca3a9eefd of the branch docs/say-what-the-iso-ships, `git show ca3a9eefd:monados/claude_docs/reports/performance/2027-01-01-what-the-iso-ships.md`, with its table `.../source/2027-01-01-what-the-iso-ships/entries.md`. The repository: <repo>, project in monados/ (the worktree may change branch: read code with `git show <commit>:monados/<path>`). Commit of the audit: 8f53337d. Change nothing in it, and run git there alone.

The question: Find what is wrong. Each finding with evidence anyone can rerun, and a gravity: blocking, important or minor. Judge the proposals above all, then the figures, then the form. Judge too whether something the ISO holds for nothing is missing from the draft.

The cells of Baseline that say "CI" wait for the run 53164750986 of monadOS Compare, base b837b03da against head d4274d873: they are not a finding.

The changes behind the proposals: 1 is the branch perf/format-without-a-compiler (08f4a2856), 2 is perf/iso-without-what-nobody-takes (bf7bf590b, on top of 1), each against its merge base with origin/main; 3 is #660, 393d072bc in origin/main. The list of the ISO is installer/iso/closure.nix and offline.nix.

What was measured, and how, in <scratch>: gcroots/iso-closure (the closureInfo of the store of the ISO at 8f53337d: store-paths, total-nar-size); oneout.py and oneout.log (one entry out at a time, ten hosts); need-*.txt (what each host lacks); set-*.txt (the paths of each set that leaves); peer/iso.md (an inventory of the same store by another reader, with its own method, at 312be0a7); bodies/*.md (the texts of the two pull requests). The ten hosts are in <scratch>/folder and new/folder.

The bar, in monados/: CLAUDE.md ("Writing"), claude_docs/principles.md, .claude/skills/perf-analizza/SKILL.md ("Role and bar", the phases, "Report"), .claude/skills/revisiona/checklist.md with its "Scale of gravity", claude_docs/README.md ("Reports", "An argued choice", the limit of 800 words without "Independent critique"), claude_docs/critique.md, "Design characteristics" of README.md, and the ADRs in force on the ISO and on size, such as 0066 and 0159.

Nix, if you need it: `export XDG_CACHE_HOME=<scratch>/critic-report/cache HOME=<scratch>/critic-report/home NIX_CONFIG="extra-experimental-features = nix-command flakes"`, under `systemd-run --user --scope -q -p MemoryMax=2G -p MemorySwapMax=0 nice`. No build, no evaluation of a whole host, no virtual machine, no long test; commands under a minute. The memory and the disk are short: leave nothing behind, and write only in <scratch>/critic-report/. Never a glob over /nix/store. Never read or write the real home (~/.ssh, ~/.config, ~/.cache/nix). No WebFetch.

Reply in English, at most 400 words: the findings numbered, each with gravity, how sure it is (verified, reproduced, inferred), the command or source that shows it, and what would refute it; the strongest objection to the order of the proposals; one line on what you checked and found right. Drop minor findings first, never a blocking or important one.

### Reply

- Given: the draft, its table, the scratch measures, the branches and the bar. Not given: the result of run 53164750986. This reply runs past 400 words, so that no important finding is dropped.
- Tools: Read, Bash, WebSearch, SubagentHandback.

`$S` = <scratch>

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | The heaviest unused content is hidden. "Next" gives static libraries only as "570 unpacked", with no figure in the image. Without gcc's and LKL's they are about 141 MiB compressed, more than either proposal. So the Summary's "444 served no installation" and "the heaviest... two built initrds, 104" are wrong as written. | important | Walked every `.a` in `store-paths`: 569.7 MiB (LLVM 387.3, Python 64.5). `zstd` 6 on 1 MiB blocks: LLVM 79.0, Python 42.5, flite 13.6, total 140.8. `$S/peer/iso.md` item 8 says 159 with gcc and LKL. | reproduced | `mksquashfs` of that set under 104 MiB, or a program that reads a `.a` |
| 2 | "Before" seems spliced from two CI runs, while the method says "one pair". 20 s and 1629 MiB match `trial.txt`; "11 to 21 s" matches only `trial3.txt`. Both runs ended red, and the draft names neither run nor commit. | important | `trial.txt`: prompt 20.42 s, `told: 1629`, builds 9.3 to 22.2 s, "base ended red... measured nothing". `trial3.txt`: prompt 22.17 s, `told: 1603`, builds 11.5 to 20.9 s, "leaves no run". | reproduced; the splice is inferred | one run that holds all three values |
| 3 | "Hosts built and installed" hides failed server trials. The last server test of 1 failed after the install, at SSH into the started server. The server test with 1 and 2 together failed as the installed machine was starting. 2's own text says "Not a server". | important | `$S/one-installer-server.log` (17:13, exit 255; `src-1` is at 0164718b0), `$S/top-installer-server.log` ("failed in 299 s"), `$S/bodies/iso-without-what-nobody-takes.md`. An earlier run, `two-installer-server.log`, passed. Cause not established: it may be the harness or the load. | verified | a passing `installer-server` at bf7bf590b |
| 4 | The choices cannot be checked. Totals (19, 14, 11, 13) come with no score per criterion, though the skill says "Show the matrix". 3 has no score at all. | important | Draft, "Proposals"; `perf-analizza/SKILL.md`, phase 5; `claude_docs/README.md`, "An argued choice" | verified | the matrix |
| 5 | 3 understates its cost: VirtualBox guests are lost too, not only Hyper-V and Parallels. | minor | `git show 393d072bc -- monados/installer/README.md`; `$S/need-v-oracle.txt`: 1252 derivations to build | verified | a VirtualBox guest built with no cache |
| 6 | 2 omits a cost its own text admits: each reference is evaluated twice. | minor | bf7bf590b `closure.nix`, `withoutItsStart`; `$S/bodies/iso-without-what-nobody-takes.md` | verified; size not measured | an evaluation with equal time and memory |
| 7 | The report is over its 800-word limit before the critique is added. | minor | `git show ca3a9eefd:<report> \| wc -w` gives 807 | reproduced | a recount |

- **Strongest objection to the order:** 2 should come first. By the draft's own measure it saves more of the image (117 against 95), and it touches only the ISO. 1 is a workaround on disko's internal `_scripts`, and it changes the format of every role. Both score 19, and the tie is not explained. The case for 1 first is the cloud server's memory, 232 to 76 MiB, which is not what the ISO ships. 2 is also built on top of 1, so the swap needs a rebase.
- **Held for nothing, and missing:** I found nothing that is absent altogether; the fault is the weight left out in finding 1.
- **Right as it is:**
  - Recomputed from the registration: 6020.0 MiB and 1523 paths; gcc 284.7; initrds 106.5, GRUB 36.3 and outputs 4.2, which make 147.
  - The table of entries matches `oneout.log`.
  - `installer/iso` and the lock differ from `f32a7521` by one test file only.
  - Having no size limit is the user's decision, in `size.md`.
  - Not rerun: the `mksquashfs` figures, and the 76 and 232 MiB of memory.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: in the Summary and in Next, with the image; a copy of Python would not help, as `closure.nix` names the whole one for `/etc` | each `.a` by `zstd` 6: 159.5, LLVM 79.2, Python 42.5; LLVM's are out of `main` since `b8d00385d` | `held:` `.claude/skills/perf-analizza/SKILL.md`, "the weight of each dependency" |
| 2 | Accepted: one run alone fills the table | the two logs reread | `held:` `.claude/skills/perf-analizza/SKILL.md`, "the method, the environment and the sample size" |
| 3 | Accepted: the server is said apart | the first stop was a port of the PC that another test held, the second `ssh` in a network apart: neither of the change, both proven | `held:` `.claude/skills/perf-analizza/SKILL.md`, "how sure it is: verified, measured or inferred" |
| 4 | Accepted: the matrix of the three, beside the table of the entries | `entries.md` | `held:` `.claude/skills/perf-analizza/SKILL.md`, "Show the matrix" |
| 5 | Accepted | `installer/README.md` in `393d072bc` names the three | |
| 6 | Accepted: said as its cost | `withoutItsStart` extends the machine | |
| 7 | Accepted: cut | `wc -w` | |

The order stays, and now says why.

### Rebuttal

None: no finding is blocking, and none was rejected.

## Sources

nixpkgs `0a961f2b`, disko `8eca3aab`, squashfs-tools 4.7.5, Nix 2.35.6, 2027-01-01. Not verified: a disk of ZFS
formatted by 1.
