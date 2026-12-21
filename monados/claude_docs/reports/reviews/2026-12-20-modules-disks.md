<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of modules-disks, 2026-12-20

- Skill: /revisiona
- Commit read: `a2a46b1`, with increment 0 of
  `claude_docs/reports/designs/2026-12-20-the-disks-of-the-server-4.md`, uncommitted, in
  the worktree `server-disks-spec`, whose files match the owner's checkout (`cmp`). The
  checkout's other uncommitted changes, of other sessions (Secure Boot, sops, TLP), do not
  belong to this change and were not read.

## Verdict

Ready with fixes: no blocking finding; two tests miss options the change rebuilds, and
the doc says two things the code does not. vader and disko's scripts are unchanged.
Level: full, `modules/disks/` being critical; the first review of this work.

## Findings

"Critic" is the one of the first half of the checklist, "critic A" of the second.

1. Important, verified; critic and critic A. The guards of `crypttab.nix` and
   `layout.nix`, in the design's plan for increment 0, were moved to A, where a test can
   see them; the plan of A does not list them.
   - To decide: "Le ho rimandate all'incremento A, dove servono e si possono provare.
     Approvi?" Answer: "Sì, in A (Recommended)".
   - Fix: an open point of `claude_docs/code/modules/disks.md` naming them for A.
2. Important, reproduced; critic A. `tests.nix` checks the flags on a host without
   hibernation only: `@swap`, still written by hand in `layout.nix:221-225`, loses
   `nosuid`, `nodev` and `noexec` with every test green.
   - Fix: the flags test also on a host with hibernation, `/.swap` among its literals.
3. Important, reproduced; critic A. The flags test filters out `noatime` and
   `compress=zstd:1`: `btrfs main false` in the `mapAttrs` of `layout.nix:213-218` keeps
   102 tests green.
   - Fix: compare each mount's whole option list, as literals.
4. Minor, verified; critic and critic A. `claude_docs/code/modules/disks.md`: the cell of
   `tests.nix` passes 25 words; `home.nix` sets `config.fileSystems`, it does not read it;
   the list of "the system subvolumes" holds `@swap`, which `system.nix` does not.
5. Minor, reproduced; critic A. Reverting `root.nix` and `home.nix` fails no test, as a
   refactor's should not; vader's `drvPath` and disko's scripts prove it (`ig8w5a4g…`,
   `hznlcdwj…`, `3sssf4j2…`, equal before and after, critic), by hand.

## Doors

None: no value of a deployment changes, and a revert takes back code only.

## Since the last review

None of this code: the reviews of this subject read its designs.

## Checks

- `task --dir .. check`: passed. `task --dir .. test:unit`: 102 passed, 0 failed.
- Only CI: `test:slice`, `test:host`, `test:iso`; no value changed.

## Independent critique

- Level: full, because `modules/disks/` is a critical part of `claude_docs/overview.md`.
- Critic: `.claude/agents/critic.md`, twice, one half of the checklist each; my findings,
  none, were written before either returned.
- Count: 5 findings: 5 accepted, 0 rejected, 0 to decide; 0 withdrawn after the
  rebuttal. Cost: 56413 tokens, 2 minutes.
- Count A: 5 findings: 5 accepted, 0 rejected, 0 to decide; 0 withdrawn after the
  rebuttal. Cost: 62159 tokens, 6 minutes.

### Brief

You are an independent critic of a code change of the monados project (a NixOS flake). Find what is wrong. Each finding with evidence anyone can rerun.

#### The work

- The diff, whole: `/home/andreaaazo/.claude/jobs/5bcfe155/tmp/increment-0-code.diff`. It applies to the git worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-spec` (commit `a2a46b1` plus uncommitted work), where the changed files are in their new state: `monados/modules/disks/system.nix` (new), `layout.nix`, `root.nix`, `home.nix`, `tests.nix`, and `monados/claude_docs/code/modules/disks.md`. Read the changed files whole there, not only the diff.
- What was agreed: increment 0 of `monados/claude_docs/reports/designs/2026-12-20-the-disks-of-the-server-4.md` (read its "Plan" and choices 1 and 2). The author's report of what it did: `monados/claude_docs/reports/reviews/2026-12-20-implementation-the-disks-of-the-server.md`.
- The doc of the path: `monados/claude_docs/code/modules/disks.md`, read before the code: write what it says the change does, then find where the code does otherwise. Also `monados/claude_docs/code/modules/persistence.md`, `monados/claude_docs/code/tests.md`.

#### The bar

- `monados/CLAUDE.md` first, then `monados/claude_docs/principles.md`, whole.
- From `monados/.claude/skills/revisiona/checklist.md`: the "Scale of gravity", and your sections only: "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update".
- Sources at the versions the project pins, as `monados/claude_docs/sources.md` says.
- You may run, in a copy outside the worktree (under `/home/andreaaazo/.claude/jobs/5bcfe155/tmp/`), `nix --extra-experimental-features 'nix-command flakes' eval` on the copy, for instance vader's `config.system.build.toplevel.drvPath`.

#### The question

Find what is wrong. Each finding with evidence anyone can rerun. For this diff, also the fidelity of its docs: does the doc say what the code does? Does the change do what was agreed for increment 0, no less and no more?

By words: no `WebFetch`, no long test (nothing that starts a virtual machine or a benchmark), nothing written in any working tree.

### Reply

- What I had: the whole diff, the worktree in its new state, design -4 (its Plan and choices 1 and 2), the author's implementation report, the bar files and the slice docs. The brief gave no verdict from the author. I did not rerun `task test:unit` or `task check`, and I ran no VM test.
- Tools: Read, Bash, WebSearch (WebSearch not used), SubagentHandback.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | The change does less than agreed: the plan puts the guards of `crypttab.nix` and `layout.nix` in increment 0, and they were left out without the user's yes. | important | Design -4 Plan "0." lists the guards; the report's "Agreed" line leaves them out; its Points table says "moved to A". | verified | The user's recorded yes to moving them to A. Choice 1 ("Guarded in A") is a partial basis, because the design contradicts itself. |
| 2 | The `tests.nix` cell of the Files table grew to about 34 words, over the 25-word limit for a table cell. | minor | `claude_docs/code/modules/disks.md:24`; `CLAUDE.md` "Writing" | verified | A word count of the cell at 25 or less. |
| 3 | The doc says `home.nix` reads `config.fileSystems`, but it only sets `neededForBoot` there. | minor | `disks.md:38-40` against `modules/disks/home.nix:17` | verified | — |
| 4 | "Subvolumes of the system" now means two sets: the doc's list includes `@swap`, but `system.nix` does not. | minor | `disks.md` "The system subvolumes (… `@swap`)" against `system.nix` | verified | — |
| 5 | The rollout proof compares only vader's toplevel, which does not contain disko's format and mount scripts, the part that writes the disk. I compared those scripts too, and they are equal. | minor | The command below with `.diskoScript`, `.formatScript` and `.mountScript`, old and new: same `ig8w5a4g…`, `hznlcdwj…` and `3sssf4j2…` | reproduced | — |

- Runner-up: keep `root.nix` and `home.nix` reading disko's `@root` and `@home`, and add `system.nix` in A together with the server layout that uses it. Principle 10 says no abstraction without a present use. In 0, the `hardened` and `noexec` fields of `system.nix` have one consumer, `layout.nix`. The author put off the guards because "no test can see them", and the same argument applies to this abstraction. The user agreed to it in the plan, so this is not a finding.
- Right as it is:
  - The vader `drvPath` is the same before and after, `s4n2lq9k…`. I compared a `git archive a2a46b1` copy with an rsync copy of the worktree under `/home/andreaaazo/.claude/jobs/5bcfe155/tmp/crit-cfg/`, using `nix --extra-experimental-features 'nix-command flakes' eval --raw path:.#nixosConfigurations.vader.config.system.build.toplevel.drvPath`.
  - The order of the mount options is unchanged: btrfs options, then `nosuid nodev`, then `noexec`.
  - A renamed subvolume fails loud: `.${root}` and `."@home"` throw when the name is missing. With `home.nix` pointed at an unmounted path, evaluation stops with "`fileSystems."/persist/homex".fsType` … has no value defined" (reproduced).
  - Reading `system.nix` under `mkIf` adds nothing on hosts where the slice is off: the dynamic attribute stays inside the discharged `mkIf`.
  - The door is two-way: no value changes on disk or at boot, and a revert brings everything back.
  - The new tests check the subvolume name in `reset-root`, `neededForBoot` on `@home`, and the flags by name, so they catch the two mutants that survived before.
  - The VM test (`vm-test/machines.nix:41-47`) still reads disko's structure, which is fine for a change to the workstation only.
  - `disks.md` stays within its budget: 2378 of 2400 words and 212 lines.

### Brief A

The same as "Brief", with these differences: no `persistence.md` among the docs; the sections "Services", "Security", "Dependencies and cost", "Tests"; the copy may run the unit tests with the pinned nix-unit and faults of its own; the question adds "and of its tests: which test fails when each part of the change is reverted?".

### Reply A

- What I was given: the diff of increment 0, the worktree in its new state, design `-4`, the author's implementation report, and the bar (CLAUDE.md, principles, the checklist sections Services, Security, Dependencies and cost, Tests). What I was not given: a verdict from the author. I ran no VM test and no fast checks.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | The flags test runs only on the fixture without hibernation, so the nosuid, nodev and noexec on `@swap` are not tested anywhere. This is the one subvolume the change left as a hand-written literal outside `system.nix`. | important | In the scratch copy I set `@swap` `mountOptions = btrfs main true;` and got 102/102 passed. | reproduced | a unit test that fails with that change |
| 2 | The diff rewrote how each system subvolume's mountOptions are built, yet no unit test checks `noatime` or `compress=zstd:1` on them; the new test filters both out. Only `bench:disks` would catch their loss, and it runs in CI after the merge. | important | Changing `btrfs main true` to `btrfs main false`, or dropping it from the mapAttrs, still gave 102/102. | reproduced | an existing test that fails on either change |
| 3 | The guards of `crypttab.nix` and `layout.nix`, which the Plan puts in increment 0, were not done. Deferring them is sound, but the design's Plan line for A still does not list them. Design-review finding 5 ("plan A guards neither file") therefore still describes the Plan text. | important | design `-4` lines 70 and 239-246; the implementation report's row "moved to A" | verified | a Plan line for A that names the guards |
| 4 | Reverting `root.nix` and `home.nix` to HEAD fails no test. For a refactor that is expected, but what proves it is the `drvPath` comparison, which is run by hand and is not a test. | minor | Both files restored from HEAD: 102/102 passed. | reproduced | — |
| 5 | Two doc mismatches. The doc says `home.nix` "reads `config.fileSystems`", but it only sets it. The doc lists `@swap` among "the system subvolumes", but `system.nix` leaves it out. | minor | `disks.md` "How it works"; `system.nix`; `home.nix:18` | verified | — |

- Runner-up: `root.nix` could read `config.fileSystems."/"` directly. "/" is the root's mount point by definition, so it would not need `system.nix`, `persistence.root` or `nix.repository`. The design says only "by mount point", and that holds either way.
- Right as it is:
  - vader is unchanged. Its toplevel `drvPath` is `s4n2lq9k…` and its `diskoScript` is `ig8w5a4g…-disko.drv`, both equal before and after. vader has both hibernation and a bulk disk, so the `@swap` and bulk code paths were evaluated.
  - A layout that loses `@home` still fails loudly: `fileSystems."/persist/home".fsType … has no value`. So reading by mount point hides no fault.
  - The new tests catch the faults they claim:
    - `@cache` hardened: flags test fails.
    - `home.nix` pointed at `@persist`: `testMountsTheHomeInTheInitrd` fails.
    - Every subvolume unhardened: flags test fails.
  - The tests compare with literals, not with the values the code reads.
  - No service, port, privilege, secret or dependency is added.
  - Full suite on the copy: 102/102.

Scratch copy (to rerun): `/home/andreaaazo/.claude/jobs/5bcfe155/tmp/critic2`. HEAD tree: `…/critic2/head`. Pinned nix-unit path: `…/critic2/nixunit`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: finding 1, answered by the user | the design's choice 1 and plan | `work:` the design contradicted itself |
| 2 | Accepted: finding 4 | the cell's words | — |
| 3 | Accepted: finding 4 | `home.nix` | — |
| 4 | Accepted: finding 4 | `system.nix` | — |
| 5 | Accepted: finding 5 | reproduced by the critic | — |
| A1 | Accepted: finding 2 | reproduced by the critic | `held:` `.claude/skills/revisiona/checklist.md` |
| A2 | Accepted: finding 3 | reproduced by the critic | `held:` `claude_docs/principles.md` |
| A3 | Accepted: finding 1 | the design | `work:` as row 1 |
| A4 | Accepted: finding 5 | reproduced by the critic | — |
| A5 | Accepted: finding 4 | as rows 3 and 4 | — |

### Rebuttal

None: no finding was rejected.

## Sources

- The repo at `a2a46b1` with the change; nix of the machine, the pinned nix-unit through
  `task --dir .. test:unit`, `cmp` against the owner's checkout; 2026-12-20. The critics'
  reruns as their replies name them.
