<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Performance audit of the cloud role, 2027-01-01

- Skill: /perf-analizza
- Commits: `465466c9`, before, and `0fece583`, after

## Summary

- At rest the role, never measured before, holds 31 MiB more than an equal NixOS, and 57 this morning.
- In one pair, from beside the server, SSH always answered, in 0.87 s at worst under a build.
- An update of our programs downloads 79 MiB less (#640); a start is 1.5 s shorter (#845).
- Worth doing: 1.

## Environment and method

- The role beside an equal NixOS (LUKS2, btrfs, SSH by key) and a minimal one, 2 GiB and 2 processors, by monadOS Compare: no figure
  is compared across runs. Trial, samples, measures to keep: `source/2027-01-01-the-cloud-role/`.
- Noise, the equal one against itself: memory 0.5 MiB, login and start 7%, build 11%.

## Budgets, read or proposed

- Read: the passphrase within 60 s, a build that kills nobody and lets the owner in (C17; `update-cloud`); size, 5% (`sizes.json`).
- Proposed: memory at rest (1).

## Baseline

Medians; too few samples for a tail.

| Path | Before | After | Equal | Pairs |
| --- | --- | --- | --- | --- |
| Memory at rest, MiB | 286.5 | 260.1 | 229 | 1 |
| Processor at rest, % | 0.27 | 0.23 | 0.20 | 1 |
| Worst login, build, one processor shared, s | 0.87 | – | 0.45 | 1 |
| Left beside a job of 1300 MiB, MiB | 78-83 | – | 138-161 | 1 |
| Power to passphrase, 30 s of menu left out, s | 5.4 | 5.3 | 4.5 | 3 |
| Passphrase to SSH, #845, s | 9.1 | 7.5 | 12.5 | 1 |
| Downloaded only to build, MiB | 73-220 | 73-142 | – | exact |
| Size, MiB | 759 | 678, `main` | 933 | exact |

- A login, 157 ms, did not change; from 200 ms away, 1.6 s in both.
- Not measured: a whole `nh os switch`, a first login, the SFTP of `monad-folder`, a provider.

## Profiles

- The 31 MiB: resolved 9, zram's table 8, the guard 7, chronyd 7, networkd 2, less 2 of timesyncd.
- The start: 0.8 s more before the kernel, by our signed GRUB; why, not isolated.

## Scorecard

- 1 Latency, 2 Throughput, 3 Efficiency: 1, by hand.
- 4 Start: 2, held on the slice. 5 Size: 3.
- 8 Guard: 2, its memory has no limit.
- 6, 7, 9: not applicable, no database, client or provider yet.

## Proposals

Weights: gain 3, security, readability, characteristics 2, effort 1.

### 1. A limit of the memory at rest, in `test:host`

- `test:host` reads the memory of `lando` after three minutes with nobody in, before any other step. Red, it names the largest programs.

| Option | Sees 26 MiB more of | When | Minutes |
| --- | --- | --- | --- |
| Status quo: `bench:server`, 136 over plain | ours | after the merge | 0 |
| The same, and an absolute limit | ours, NixOS's | after | 0 |
| **In `test:host`** | ours, NixOS's | before | 3.3 |
| `bench:cloud`, rest alone | ours | after | 15 |

- Runner-up, an absolute limit in `bench:server`: free. It loses because `main` is already red when it speaks, as today for six runs.
- Limit: the worst of six readings there, and 7 MiB. 260 is of another machine.
- Two-way, S: `core/vm-test/`, `tests/rest.py`.

### 2. Python, upstream

- Each update takes it, 54 MiB, for one script of NixOS; the minimal one writes the same bytes: a comment for NixOS/nixpkgs#529425 is
  ready.

## Next

- What is not measured, on the first real server.

## Already the best, or left

- Builds that give way: a busy service keeps 80% of its work, not 49, but an update ends 3.5 times later (two builds), or never: for
  when there is a service.
- No queues for the encryption: small writes +8 and +4%, the rule asked 10; synced ones −38 to −51% in 4 of 12 machines.
- A PC that sends what it built: a key worth `root` (ADR 0087).
- GRUB's 0.8 s and the menu: once a restart, with a person there.

## To decide

- 1: build it? Recommended. Yes (the manager session, for the user).
- 2: send the comment? Recommended. Open.

## Independent critique

- Level: full, because the audit holds every dimension.
- Critic: `.claude/agents/critic.md`, three times: two auditors, A and B, then the critic of the proposals, C.
- Count A: 10 findings: 10 accepted, 0 rejected, 0 to decide.
- Count B: 4 findings: 4 accepted, 0 rejected, 0 to decide.
- Count C: 12 findings: 11 accepted, 1 rejected, 0 to decide; 1 withdrawn after the rebuttal. Cost of the three: 495000 tokens, 10
  minutes.

### Brief A

You are an auditor of performance, independent of its author, of the `cloud` role of monadOS, a NixOS flake: a server on a rented virtual machine of 2 GiB, one virtual disk. Judge dimensions 1 to 5 of the nine named in the inventory; another auditor has 6 to 9.

Read first, in this order: `/home/Andrea/.local/state/monad/perf-cloud/inventory.md` (budgets, critical paths, the scale of levels, what was changed), `/home/Andrea/.local/state/monad/perf-cloud/rows.md` (every measure, with its run, samples and spread; some say "one pair": those are signs, not claims). Then, in /home/Andrea/Home/dev/monad/.claude/worktrees/perf-cloud/monados: `CLAUDE.md`, `claude_docs/principles.md` (10, 16, 18, 19), `README.md` ("Design Characteristics", "Server", "Cloud"), `claude_docs/code/roles/cloud.md`, `claude_docs/code/modules/boot/compile.md`, `claude_docs/code/modules/nix.md`, `claude_docs/code/modules/memory.md`, `roles/cloud.nix`, `roles/base.nix`, `roles/host.nix`, `modules/disks/virtual.nix`. The raw samples of the last runs: /home/Andrea/.claude/jobs/6a4a6bed/tmp/r6/ and r7/ (lines "RAW" of the logs; `/home/Andrea/.claude/jobs/6a4a6bed/tmp/rawread.py` reads them). Pinned nixpkgs: /nix/store/7xckwygydd441bm4sqg2m5s8rxhsj0zy-source.

For each of dimensions 1 to 5 return: its level from 0 to 4, or "not applicable" with the reason; its evidence; and its findings, each with evidence anyone can rerun (a file and line, a sample, a command), its gravity and how sure you are. Look above all for: a figure of rows.md that its samples do not bear out, or a cause named with no proof; a path users care about that nobody measured; a cost at rest or under load that is large and that no cure or decision names; a gain that was paid with a guarantee. If what exists is already the best, say so: a dimension with nothing to change is a valid answer.

By words: no WebFetch, nothing that starts a virtual machine, builds a system or evaluates a whole host, nothing written in any working tree; git only inside that worktree. You are not told the author's levels: do not ask. At most 450 words; never drop a blocking or important finding.

### Brief B

You are an auditor of performance, independent of its author, of the `cloud` role of monadOS, a NixOS flake: a server on a rented virtual machine of 2 GiB, one virtual disk. Judge dimensions 6 to 9 of the nine named in the inventory; another auditor has 1 to 5.

Read first, in this order: `/home/Andrea/.local/state/monad/perf-cloud/inventory.md` (budgets, critical paths, the scale of levels, what was changed), `/home/Andrea/.local/state/monad/perf-cloud/rows.md` (every measure, with its run, samples and spread; some say "one pair": those are signs, not claims). Then, in /home/Andrea/Home/dev/monad/.claude/worktrees/perf-cloud/monados: `CLAUDE.md`, `claude_docs/principles.md` (4, 14, 18), `README.md` ("Design Characteristics", "Server", "Cloud"), `claude_docs/code/benchmarks.md`, `claude_docs/code/roles/server.md`, `claude_docs/code/roles/cloud.md`, `claude_docs/topics/ci.md`, `roles/benchmark/measures.py`, `tests/sizes.json`. The trial that took the measures, not merged: `git show test/bench-cloud-head:monados/roles/benchmark/cloud.py` and `cloud.nix`, `load.c`, `another.py`, `plain.nix` beside it, from inside that worktree. Four readings of it by another session: /home/Andrea/.local/state/monad/benchmarks-truth/cloud-draft-*.md and cloud-runs-*.md.

The heart of your half is dimension 8, the guard: today no benchmark of CI runs this role at rest or at work, and another session will soon turn parts of the trial into benchmarks of the project. So say: which of its measures deserve to be kept, each for the setting or the promise that would be lost in silence without it; the limit you would give each, from a budget or from its noise in rows.md, never a round number; which an existing benchmark could hold in place of a new one (`bench:server`, `bench:disks`, `bench:memory`, `bench:network`, `test:host`); and which are not worth their minutes of CI. A request that stands: an absolute limit of the memory in use at rest, since a comparison with a plain NixOS cannot see what both gain.

For each of dimensions 6 to 9 return: its level from 0 to 4, or "not applicable" with the reason; its evidence; and its findings, each with evidence anyone can rerun, its gravity and how sure you are. If what exists is already the best, say so.

By words: no WebFetch, nothing that starts a virtual machine, builds a system or evaluates a whole host, nothing written in any working tree; git only inside that worktree. You are not told the author's levels: do not ask. At most 500 words; never drop a blocking or important finding.

### Brief C

You are the independent critic of a performance audit of the monados project (a NixOS flake). Find what is wrong. Each finding with evidence anyone can rerun.

The work, whole: the draft `/home/Andrea/Home/dev/monad/.claude/worktrees/perf-cloud/monados/claude_docs/reports/performance/2027-01-01-the-cloud-role.md`, its `source/2027-01-01-the-cloud-role/rows.md` (every measure, with its run, samples and spread) and `trial.patch` beside it (the trial that took them), and the row "Builds that give way" that the same branch adds to `claude_docs/code/modules/nix.md`. "To decide" and "Independent critique" are PENDING on purpose; six pairs of some measures are still running, and rows that say "one pair" are signs by the author's own word.

The bar, read before you judge, in that `monados/`: `CLAUDE.md` first; `claude_docs/principles.md` (4, 10, 14, 15, 16, 17, 18, 19); `.claude/skills/revisiona/checklist.md`; `claude_docs/README.md` ("Limits", "Reports", "An argued choice"); `.claude/skills/perf-analizza/SKILL.md` ("Role and bar", "Phase 5", "Report"); ADRs 0087, 0120, 0178, 0231 in `claude_docs/decisions/`; the docs of what the proposals touch: `claude_docs/code/tests/vm.md`, `claude_docs/code/tests/size.md` if it exists, `claude_docs/code/benchmarks.md`, `claude_docs/code/roles/server.md`, and the code `core/vm-test/`, `tests/sizes.py`, `roles/benchmark/measures.py`.
Raw samples, when you doubt a figure: /home/Andrea/.claude/jobs/6a4a6bed/tmp/r6/ and r7/, lines "RAW", read by /home/Andrea/.claude/jobs/6a4a6bed/tmp/rawread.py.

The questions:
1. Proposal 1: would a limit of 267 MiB in `test:host` of `lando` catch what it says, and only that? Is its machine the one where 260 was measured (memory, processors, firmware, network, what the test did before the reading)? What makes it red for no fault of ours, and how often? Is a real alternative missing, or misjudged?
2. Is any figure of the report other than its samples say, or said more strongly than its pairs allow?
3. Is anything under "Already the best" left for a reason that its evidence does not bear?
4. Does the report leave out something that the owner should act on, which its own rows show?

By words: no WebFetch, nothing that starts a virtual machine, builds a system or evaluates a whole host, nothing written in any working tree; git only inside that worktree. At most 400 words; number the findings, each with its gravity, its evidence and how sure you are; never drop a blocking or important one.

### Reply A

- Given: the inventory, `rows.md`, the raw logs, code and docs. Not given: the author's levels, or any run on main after #793. I ran no VM, build or evaluation. This runs past 450 words because no important finding is dropped.
- Tools: Read, Bash, WebSearch (unused), SubagentHandback.

Paths: `T` = `/home/Andrea/.claude/jobs/6a4a6bed/tmp`; `cloud.py` and `plain.nix` are in `test/bench-cloud-head:monados/roles/benchmark/`.

| Dimension | Level | Evidence |
| --- | --- | --- |
| 1 Latency | 1 | Login and update are measured by hand, with no budget of their own. |
| 2 Throughput, concurrency | 1 | One synthetic job, and dm-crypt. Only the shared network slice has limits on uploads. |
| 3 Efficiency | 1 | The cloud has no budget of its own; the 256 MiB and 1% are the home server's. |
| 4 Start | 2 | The 60 s budget is met (about 35 s with the menu), but no benchmark guards it. |
| 5 Size | 3 | `tests/sizes.json`, 5%. What an update downloads has no limit. |

| # | Dim. | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | 1, 2 | No real update is timed: the trial times a download and `go build net/http`, not the initrd, the ~300 small recipes, the signing or the switch. | important | `cloud.py` `downloads`, `compiles`; `compile.md`, "Open points" | verified | a timed `nh os switch` |
| 2 | all | "Machine of every CI row: EPYC 9V74" is false for three runs: 53173814395 is a Xeon 6975P-C, 53155857561 a 9V45, 53155863671 a 7763. I found no model in the logs of the start and queue runs. | important | `"processor"` in `T/r7` and `T/r4` `*.json*` | verified | other result files |
| 3 | 4 | The 0.8 s before the passphrase is blamed on GRUB's signature check, and "Left as it is" states it as fact. B uses systemd-boot, and ours also runs `systemd-repart` before `cryptsetup`, so three causes are mixed. | important | `plain.nix`; `modules/disks/virtual.nix`, `repart.before` | cause unproven: verified; repart's share: inferred | the same system with the check off, then with repart off |
| 4 | 5 | The size rows are stale: 759.3 MiB, and "the best takes 12.6 MiB off". #793 has since taken `sizes.json` from 757 to 690. The 73 and 142 MiB of an update also predate it. | important | `git show 040ead4b7 -- monados/tests/sizes.json` | verified; effect on downloads not measured | a recount on main |
| 5 | 1 | "None over 1 s" holds on loopback only. At 200 ms of round trip an idle login takes 1.64-1.65 s, in B too; at 50 ms, 0.46 against 0.44. Measured, and missing from the rows. | important | `far` in `T/r4/cloud-host-*.txt` | verified | - |
| 6 | 4 | "Within 1.5% of itself" is false: pair 5 goes from 14.40 to 15.28 s, +6%. SSH times fall in steps of about 0.5 s, so smaller changes are invisible. The worst start, 12.09 s to SSH against a median of 8.5, is not told. | important | `python3 T/start.py`; `answers()` | verified | - |
| 7 | 3 | "The processor idle" during a download is false: idle is 46-76% on the head, and 11% in one of B's. Ours waits for the disk 1.3-1.5 s in total, B 0.02-0.04: no row or cause names it. | important | `T/r7`, `idle`, `io some` × `span` | verified, one pair | six pairs |
| 8 | 1 | The "cold" login is not cold: it is a login after 15 s of pause, with no cache dropped. The first login after a start has no row. | minor | `cloud.py`, `logins(server, COLD, 15)` | verified | - |
| 9 | 3 | The +31 MiB left over B has no profile: the one given predates the cures. | minor | inventory, "Profile at rest" | verified | a profile of the head |
| 10 | 2 | SFTP of `monad-folder`, the one service the role offers, has no measure here of speed or of several PCs at once. | minor | `roles/base.nix`, `folder.carry` | verified for the files given | an existing run |

- No gain I checked was paid with a guarantee.
- Runner-up: bypassing the queues of dm-crypt gives +8% small writes for 8-10% less processor, which suits a service that seldom syncs. It still misses the author's +10% rule.

Right as it is:
- The queue verdict: recomputed from 24 machines, with synced writes at -38 to -51% in four of twelve.
- Memory, processor and switches at rest match their samples, and are rightly called one pair.
- No login refused and nobody killed, in every sample I read.
- 78 and 83 MiB left with a job of 1300 MiB: correct, and measured before the cures.
- The kernel reaches the initrd equally fast in ours and B (0.46-0.58 s), so the kernel is not the 0.8 s.
- Dimension 5 needs no new cure, only fresh figures.

### Reply B

- Given: the inventory, rows, trial, four readings and repo docs. Not given: the author's levels, or the raw samples of the runs. `gh` is absent, so I did not recheck any run on GitHub.
- Tools: Read, Bash, WebSearch (unused), SubagentHandback.
- Over 500 words, to keep the important findings. Paths are under `monados/`; `cloud.py` is the trial's, on `test/bench-cloud-head`.

**Levels**

| Dimension | Level | Evidence |
| --- | --- | --- |
| 6 Data access | Not applicable | No database or query. Disk work belongs to 3. Reopen with the first service that keeps data |
| 7 Client | Not applicable | No interface is shipped. A login belongs to 1 |
| 8 Guard | 2 | Several budgets are guarded; the role's own rest is not |
| 9 Production | Not applicable | No provider was ever tried |

**Findings**

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | Nothing limits this role's memory at rest: a new daemon or a larger one passes in silence. `bench:server` measures the home server, and its limit of 136 MiB over plain is four times the cloud's gap of 31. | important | `roles/benchmark/measures.py:38`; `rows.md`, first row; no memory-in-use check in `core/vm-test/steps.py` | verified | a check that reads memory in use on `lando` |
| 2 | Moved in as it is, the trial guards no speed or memory: it gives `record` no limits, and `SPEED` has `least` 1e9. It goes red only for faults of the trial itself. | important | `cloud.py:888`; `benchmarks/history.py:437`; `cloud-draft-4.md`, b | verified | a limit passed to `record` |
| 3 | The inventory hides guards that exist, so the next session may build them twice (list below). | important | files below | verified | those assertions removed |
| 4 | The inventory lists #752 among the cures of this role. It lowers a cap from 32 to 16 GiB; at 2 GiB zram is 2 GiB either way, so it gave nothing here. | minor | `git show 296809be6 -- monados/roles/base.nix`; `modules/memory/tests.nix`, 9 MiB at 2 GiB | verified in code | a different `zram-size` at 2 GiB |

**Already held: add no benchmark**

- Passphrase within 60 s, menu included: `modules/boot/vm-test/cloud.py:227`, on the slice and not the whole role. Measured: 35.3 s.
- Installation within 30 minutes: `installer/vm-test/cloud.py:309`.
- C17, nobody killed and logins enter during a build: `update-cloud`, `compiles`.
- chronyd, at most 16 MiB: `modules/network/vm-test/clock.py:90`.
- The guard's 30 s: `guard_test.go`, `TestASwitchThatHangs…`.
- No C compiler in an update: `tests/recipe.nix`; new local builds: `tests/test_cached.py`.
- Size, 5%: `test:host`. Compression: `modules/disks/tests/virtual.nix:133`.

**Worth keeping**

| Measure | Lost without it | Limit | Where |
| --- | --- | --- | --- |
| Memory in use at rest, absolute | "next to nothing at rest" | **267 MiB**: 260.1 measured, plus 7, the smallest program in the profile. The noise is 1. The old 286.5 would be red | `test:host`, `lando` |
| The same, home server | what plain and ours both gain | **351 MiB**: 343.8 plus 7 | `bench:server`, no added minutes |
| Processor at rest | the same promise | the existing 1%, and 0.2 over plain | `bench:server`; cloud's 0.23% needs no second one |

- Both memory limits are provisional. 260.1 is one pair on one processor model, in the trial's machine; 343.8 is one run. Take the first again inside `test:host`, then set worst run plus 7.
- When red, it should name the largest programs and the entry to rewrite, as `tests/sizes.py` does: a nixpkgs update can trip it.
- Cost: about 3 minutes of settling, on `lando` alone. Its 16-minute limit has room (4.5 minutes a host).
- It will not replace the chronyd test: I did not verify that names resolve in `test:host`.

**Not worth their minutes**

- The whole `cloud` part: 33 minutes a run without its downloads, 46 to 58 with them (estimated), against a 90-minute job that holds `stable`. Keep it on a branch for monadOS Compare.
- Switches of task: the 30 s is unit-tested.
- Logins, idle or under load: no budget exists. "None over 1 s" is an observation; the nearest was 0.87 s. Ask the owner for a budget first.
- Passphrase to SSH: the key work is forced, and the gain is networkd against dhcpcd.
- Download time, by the rows' own words; synced-write p99, which moves in steps of two; dm-crypt queues and build weights, both decided.
- Memory left during a build: `oom_kill 0` holds the promise. Its margin, about 1.1 GiB, can shrink unseen; print it in `update-cloud`, with no limit yet.

**Dimension 9, for the first server (minor, inferred):** the greeting tells services, clock, space and disk, not memory or steal. One reading by hand of memory, steal and `fio` is enough; telemetry would break principle 16.

- Runner-up: a `bench:cloud` of rest alone, beside plain, separates our growth from nixpkgs's. It loses on a second installed machine and one more job, for a gap `bench:server` mostly shows.
- Right as it is: guards at the lowest level for each cure; `rows.md` marks single pairs as signs; the discarded rows deserve it.

### Reply C

- Given: the draft, `rows.md`, `trial.patch`, the `nix.md` row, the bar, and the raw samples (I also read `r3`-`r5` beside `r6`, `r7`). Not given: the six pairs still running. Past 400 words, to keep every important finding.
- Tools: Read, Bash, WebSearch, SubagentHandback.

No blocking finding.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | Proposal 1's "Status quo: sees 26 MiB more: no" is false for the case that produced it, so its proof ("this morning's role is red") only repeats guards that exist. | important | `r7` `units`, PSS of chronyd: 36.2 to 8.8 MiB, the whole gain. #598 added `HELD_MIB = 16` (`modules/network/vm-test/clock.py:32`). `bench:server` went red on it six times (`reports/incidents/2027-01-01-monados-red-on-main-server-memory-at-rest.md`). | verified | a 26 MiB growth in `cloud` that both miss |
| 2 | The matrix omits the real rival, `bench:server`: it has plain NixOS beside it and shares `roles/base.nix`. A tighter limit there, or the cloud role added, is not weighed. | important | `measures.py`: `MEMORY_LIMIT = 136`, near 120 in `server.md` | verified as missing | a reason it cannot see cloud growth |
| 3 | 267 comes from another machine, and the risk line admits only "one pair, one processor". `test:host` has 4 processors, virtio VGA and a sound card; the trial had 2, std VGA and none. | important | `core/vm.nix` (`-smp 4`, `-vga virtio`, `intel-hda`); `cloud.py`, `Server.__init__` | differences verified, effect inferred | six reads on `lando` near 260 |
| 4 | The proposal does not say when it reads: the test's own checks and builds wake `nix-daemon` first. | important | `steps.py`, `main`: `compare(always)`, then `builds('spare')` | inferred | a read placed before them |
| 5 | The 7 MiB margin is not "the smallest program of the profile": networkd is 2. At 2.7%, a nixpkgs update can turn it red; how often is not estimated. | important | report, "Profiles"; size allows 5% | verified; the red inferred | growth over past updates |
| 6 | "Builds that give way" hides its benefit: at weight 20 the busy service keeps about 79% of its work, not 48%. Report and `nix.md` give only costs. | important | `r5/53146648635`, `weighed`, 2 processors: `work` 49-50k against 29-32k, alone 61-63k | verified | – |
| 7 | "3.5 times longer" is the best case: three of five builds took 154-156 s against 24, 6.3 times, with twice the processor time, unexplained; one processor, 4.8. | important | same samples, `took`, `cpu` | verified | a reason to discard those three |
| 8 | "SSH always answers" is too strong: one pair, before the cures, from beside the server. | important | `rows.md`: "After" open; 1.6 s from 200 ms away | verified | the six pairs |
| 9 | Left out: with a job of 1300 MiB, 78-83 MiB stay free, against 138-161 on the equal one. The owner should see it beside "nobody was killed". | important | `rows.md`; `r4` cloud-host | verified, one pair | – |
| 10 | "Power to passphrase 5.4 s" omits that the menu is left out: a real restart adds 30 s, against a 60 s budget. | important | `rows.md`; `cloud.nix` forces `menu = 5`, `cloud.py` subtracts it | verified | – |
| 11 | "Synced ones −8% (24 machines)" holds for the 12 with two processors; the others show +1%. The stronger reason, −38 to −51% in four, is missing. | minor | `rows.md`; recomputed from `r6` | verified | – |
| 12 | GRUB's 0.8 s is "already the best" with its cause not isolated: it is accepted, not best. | minor | report, "Profiles" | verified | – |

Two minor ones dropped: the profile sums to 33, not 31; the report is 803 words, past 800.

- Runner-up: `bench:cloud`, or the role inside `bench:server`. A difference from plain NixOS cancels kernel, systemd and machine, so a red means our growth. An absolute limit mixes both.
- Right as it is:
  - Memory: 286.5, 260.1 and 229 match the samples; "before" read 287 in an earlier run, the equal one 228-230 in all.
  - Processor at rest and warm login match `r7`.
  - Room for three minutes: a host takes 6.8 of its 16 (`limits.md`).
  - Encryption queues: my medians also miss the 10% rule.
  - The PC that sends its build: ADR 0087 still holds.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | accepted | "Not measured" and `rows.md` name the whole update | work: a download and one build stand for no update |
| A2 | accepted | `processor` of each JSON; `rows.md` names it by run | work: the machine was written once, and the runs had four |
| A3 | accepted | from the kernel to the question both take 2.2 to 2.7 s, so all is before it; the cause is now "not isolated" | held: `.claude/skills/perf-analizza/SKILL.md` |
| A4 | accepted | `tests/sizes.json` on `main` says 678 | work: #793 entered while the rows were written |
| A5 | accepted | the line under "Baseline" | work: measured, and left out of the rows |
| A6 | accepted | three pairs: −1, +6, 0%; the worst of 45 starts 12.1 s to SSH | work: the median of medians hid a pair |
| A7 | accepted | idle from 11 to 94%; `rows.md` says so, and the wait for the disk, unexplained | work: one run was read for all |
| A8 | accepted | `rows.md`: "after 15 s of pause" | |
| A9 | accepted | the profile is now of the head | |
| A10 | accepted | "Not measured" names it | |
| B1 | accepted | proposal 1 | work: the role is new |
| B2 | accepted | the trial stays on a branch; proposal 1 takes one of its measures, with a limit | work: no limit was due in a trial |
| B3 | accepted | proposal 1 counts `clock` and `bench:server`; `rows.md` lists the guards | held: `.claude/skills/perf-analizza/SKILL.md` |
| B4 | accepted | at 2 GiB zram is 2 GiB with and without #752: it is no more a cure of this role | |
| C1 | accepted | ours of 26 MiB is seen, after the merge: what nothing sees is a growth of NixOS in both. The 40 MiB of the rebuttal were an inference, and false: the gap of the server is 124 to 127 (53173563973, 53173572106, 53178304953) | work: the fault that I had at hand had its guard already |
| C2 | accepted | `bench:server` with an absolute limit is the runner-up; lowering 136 has no room | held: `.claude/skills/perf-analizza/SKILL.md` |
| C3 | accepted | the limit comes from six readings of `test:host` | work: two machines, one number |
| C4 | accepted | `rests` comes first in `main`, and a unit test holds it | work: the order was not said |
| C5 | accepted | 7 MiB is called a margin | work: a name taken for a reason |
| C6 | accepted | "keeps 80% of its work, not 49", here and in `nix.md` | work: only the cost was told |
| C7 | rejected, withdrawn | each slow build starts after a hole of 900 s, with a build of `idle` still alive and twice the processor | |
| C8 | accepted | "in one pair, from beside the server" | work: a sign told as a rule |
| C9 | accepted | its row in "Baseline" | work: measured, and left out |
| C10 | accepted | the row says "30 s of menu left out" | work: the menu was only in `rows.md` |
| C11 | accepted | the line of the queues | |
| C12 | accepted | "or left" in the title, and the reason | |

### Rebuttal C

Sent:

Your findings are accepted but 7, whose counter-evidence is here; withdraw it or keep it, with new evidence, in at most 120 words.

Finding 7, "3.5 times longer is the best case": the builds at weight 20 that took 154 to 156 s (and 366 s on one processor) had another build of ours alive beside them, in the same slice. In r5/53146648635 order the samples of `weighed` by `begin`: each of the four starts right after a hole of about 900 s, 1192 to 2103 in base.log and 124 to 1035 and 143 to 1054 in head.log, which is the trial of `idle` giving up at its limit of 15 minutes; killing its client does not stop the build that nix-daemon runs (KillMode=process). Each used twice the processor time, 48 s against 22 to 26, since both builds count in that slice. The two that followed an ordinary build, at 2334 in base.log and 1198 in head.log, took 88 and 83 s with 26 and 25 s of processor, against 24: 3.5 times. On one processor there is no clean sample, so no figure is given for it. The report will say that the other three are left out, and why.

What the others changed: 1 and 2, the proof of proposal 1 is now a growth that `clock` and bench:server's 136 both let in, about 40 MiB with the gap of today (inferred from the cloud, not read on the server), and bench:server with a tighter or an absolute limit is an option of the matrix; 3 and 5, the limit to keep is the worst of six readings of test:host itself and 7, and 7 is called a margin, not a program; 4, it reads before any other step; 6, 8 to 12, as you wrote them.

Reply:

Finding 7: withdrawn. I reran it. Sorted by `begin`, the three slow builds on two processors and the one on a single processor each start after a hole of 911 s or more, with 48-57 s of processor. The two clean ones took 88 and 83 s, with 26 and 25 s. nix 2.35.6 ships `KillMode=process`, and the earlier trial commits (`28c976188`, `18b42b56d`) lack the `--kill-whom=all` that the later ones have.

Three details for the text:
- 3.5 rests on two builds only: say so.
- The 83 s build followed the 154 s one at weight 20, not an ordinary build.
- `trial.patch` holds the version with the kill, so a rerun will not show the overlap: say that too.

Finding 6 stands on the clean samples alone: `work` 50.1k and 49.0k, about 80% of alone.

I have not reread the other changes.

## Sources

- Linux, systemd, Nix and nixpkgs at their pins; the pages of DigitalOcean and of GitHub runners: 2027-01-01.
- Not verified: any provider; Intel in the cloud, only read.
