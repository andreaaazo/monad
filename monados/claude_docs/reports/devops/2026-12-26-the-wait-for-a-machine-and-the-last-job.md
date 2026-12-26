<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# DevOps audit of the wait for a machine and the last job, 2026-12-26

- Skill: /devops-analizza
- Commit read: `d4cda23f`; runs up to 19:43 UTC, and #443.
- Simulations, matrices: `source/2026-12-26-the-wait-for-a-machine-and-the-last-job/measures.md`.

## Summary

The request took the wait for a machine as the cause: wrong, it costs 5 s. The tests are long, and no route asked surely takes
60 s off: that line closes. The queue loses more when a benchmark merges and throws away the CI in progress, 32 minutes today.
Worth most: 1, then 2.

## Current map

A pull request starts Checks, Commits, Lockfiles, Test and List, which starts a job for each slice test and host: `(true, …)`
when its derivation (the hash of all that builds it) changed, else `(false, …)`, 3 s. A merge starts CI and monadOS, whose
benchmarks open pull requests that merge alone.

## Metrics

| Metric | Value | Window | Latest |
| --- | --- | --- | --- |
| Jobs at once | 40, the limit of Pro | 10,431 jobs since the 25th | 49, with reruns twice |
| Last job, with long tests | median 895 s | last 15 green | 13.4 min |
| What the wait costs it | median 5 s, worst 369 | the same | none |
| Who held the machines then | monadOS 51%, CI of `main` 39%, bots 0 | the same | none |
| Bot merges that threw a CI away | 16 of 66 | since the 19th | none |
| CI on a pull request | 10.2 min, p90 15.7 | last 100 green | 9.0, 14.5 |

## Threat model

That of 23 December stands.

## Target architecture

ADR 0023 holds.

## Scorecard

1 Feedback speed: 3, as before. The others: not assessed.

## Proposals

### 1. The merge of a benchmark gives way to the pull request of a person

- Problem: a branch must be up to date, and the CI of a result (8 minutes) ends before that of a person (15): it merges
  first, the other starts again. 10 of 44 results did: 16 s for each merge of a person in eight days, 100 since 14:00.
- Choice (70): `../scripts/ci/auto-merge` looks once the result is green: with a person's pull request up to date, its CI
  running or green, it closes the result, saying that the next monadOS opens it again; else it merges. Replayed: it closes
  those 10 and one more, and adds no wait.
- The alarm never waits: a loss past its limits already turns monadOS red. One within them shows only in its pull request, so
  Measure must warn.
- Runner-up (59): one merge of the results a day: a workflow more.
- Risk: in a queue a result enters last, with a later commit. Not tried: what the token of `monad-bench` reads.
- Effort M; back: the old script. Its test, `tools/maps`, `monados-benchmarks.yml`, `../CONTRIBUTING.md`,
  `claude_docs/topics/release.md`. Worth nothing if branches may be behind.

### 2. The installer's test does not start for the tests of a slice

- Problem: its source holds them. 3 of its 14 runs changed nothing it installs; in two it was last, by 366 and 370 s.
- Choice (72): leave `tests.nix`, `*-test.nix`, `vm-test/` and `benchmark/` out. Tried: without those 85 files the
  installed system has the same derivation. A change to `flake-modules/`, as #433, still starts it.
- Gain: about 20 s at the mean, none at the median.
- Runner-up (67): run it only on `main`: a broken install shows later.
- Effort S; back: one line of `installer/vm-test/workstation.nix`.

## Next

Closed, with the simulated seconds off the median last job, over 15 runs and 30:

- `disks-mute` and `disks-halves` in two pieces, no NVIDIA driver built in the installer's test: 42 and 73, from -1 to 125 by
  the draw. With `main` that skips a tree already tested: 68 and 94.
- No `(false, …)` jobs 15; the longest first 14, in an order GitHub does not keep; `main` that yields -1.
- Renovate did 6 of the 16: GitHub merges its own, not our script.

## Already the best

- Benchmarks: their pull requests start no long test.

## To decide

Answered by `manager-sessioni-claude`, for the user, each as recommended.

1. Proposal 1? Yes; the alarm never gives way, no result stays open.
2. Proposal 2? Yes, in the same pull request.
3. Close the rest? Yes, until the user changes the rule of the branch up to date: 25 pull requests take 5.7 hours with it,
   1.2 without (simulated).

## Independent critique

- Level: normal, because an audit with a focus.
- Critic: `.claude/agents/critic.md`.
- Count: 13 findings: 13 accepted, 0 rejected, 0 to decide; 1 withdrawn after the rebuttal. Cost: 122248 and 157831 tokens, 4 minutes.

### Brief

The work: the draft of an audit of why the last job of a pull request of monados ends late. Read it whole, with its measures:
- `/home/andreaaazo/Dev/monad/.claude/worktrees/the-wait-for-a-machine-in-ci/monados/claude_docs/reports/devops/2026-12-26-the-wait-for-a-machine-and-the-last-job.md` ("To decide" and "Independent critique" are still PENDING: not a finding)
- `/home/andreaaazo/Dev/monad/.claude/worktrees/the-wait-for-a-machine-in-ci/monados/claude_docs/reports/devops/source/2026-12-26-the-wait-for-a-machine-and-the-last-job/measures.md`

The repository is that git worktree, at `d4cda23f` (the project is in `monados/`); its forge is GitHub, `andreaaazo/monad`, public, on a personal account.

The request it answers, in short: why the last job of a pull request of monados ends after 14 to 16 minutes: the wait for a machine, `disks-mute` and `disks-halves`. 25 ready pull requests enter one at a time, so each minute counts 25 times. (1) How many jobs at once GitHub really gives this repo, from the official docs and real runs; what the wait costs the last job in the last 15 runs of pull requests, and how much of it comes from `main` and from the automatic pull requests. (2) The routes, each with its gain as an estimate: do not start the `(false, …)` jobs; the longest tests first; runs of `main` that give way to a pull request without losing a check; a pull request of benchmark numbers alone that runs no test in a machine; split or shorten `disks-mute` and `disks-halves`. (3) Constraints: no test lost, the names the rules of `main` require stay, no money, no setting of GitHub changed; two choices already open for the user (a branch need not be up to date; the rule of the events) are not proposed again, only what the first is worth is said. (4) Simulate each route on the real runs, the wait included. If no route takes at least 60 seconds at the median off the last job, say so and close.

The bar, read each first, whole:
- `monados/CLAUDE.md`
- `monados/claude_docs/principles.md`
- "Design characteristics" of `monados/README.md`
- `monados/claude_docs/topics/ci.md` and `monados/claude_docs/topics/ci/slices.md`
- the ADRs in force of the areas `ci` and `release`, by the register `monados/claude_docs/decisions/README.md`: at least 0023, 0054, 0056, 0057, 0114, 0127, 0128, 0140, 0148
- "An argued choice" of `monados/claude_docs/README.md`
- the files the proposals touch: `monados/installer/vm-test/workstation.nix` and `steps.py`, `monados/installer/iso/offline.nix`, `reference.nix`, `program.nix`, `monados/flake-modules/vm-tests.nix` and `installer.nix`, `monados/modules/disks/vm-test/mute.nix`, `halves.nix`, `server.py`, `monados/tests/pieces.nix`, `monados/scripts/test/slice` and `changed`, `.github/workflows/ci.yml`

The records behind the numbers, to rerun them: `gh`, read only, on `andreaaazo/monad`; and the data already downloaded, with the scripts that read it, in `/home/andreaaazo/.claude/jobs/e224b92d/tmp/last`: `runs.jsonl`, `jobs/*.jsonl`, `load.py`, `wait.py` (cost of the wait), `occ.py` (who held the machines), `drop.py` (the copies of a second attempt), `sim.py` (the simulator), `today.py`, `routes.py N SEEDS` (the routes; `ONLY=a,b`, `TEST=s`, `SCALE=x` in the environment), `iw.py` (runs of the installer's test), `calib.py`, `nv.py` and `logs/`, `strict.py`, `light.drv` and `iw.drv` with their `.req`, `narrow/a` and `narrow/b` (the two evaluated copies). Run them from that folder, for example `cd /home/andreaaazo/.claude/jobs/e224b92d/tmp/last && ONLY=light,cut75 timeout 100 python3 routes.py 15 8`. Write nothing there.

The question: Find what is wrong. Each finding with evidence anyone can rerun.

Limits: change no file of the repository and delete nothing anywhere; no WebFetch; no long test, no virtual machine, no `task check`, `task verify` or `task test:unit`; on GitHub only read: never rerun, cancel, comment or change a setting. A trial goes in the scratch clone `/home/andreaaazo/.claude/jobs/e224b92d/tmp/critic-wait` (at `d4cda23f`), and one that may not end runs under `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice <command>`, one at a time. If a command asks for a permission, leave it. Reply in at most 400 words, in the shape of your definition.

### Reply

- Given: the draft, its measures, the records and scripts, the bar. Not given: any verdict of the author. "To decide" and "Independent critique" are skipped, as told. This runs past 400 words, to keep every important finding.
- Tools: Read, Bash, WebSearch, SubagentHandback.

`last/` is `/home/andreaaazo/.claude/jobs/e224b92d/tmp/last`. My two scripts are in `/home/andreaaazo/.claude/jobs/e224b92d/tmp/critic-scratch`, outside the clone you named.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | The "about 63" is the median of paired gains; the median last job falls only 41 s, under the user's 60 s bar, and the report never says so. | blocking | `ONLY="cut75 light" python3 routes.py 15 8`: today 782, then 741; `w30.txt`: 840 to 764, so 76 on 30 runs | reproduced | The user meaning the paired median |
| 2 | "From 34 to 71" varies only the driver's silence; the choice of runs and the cut can each take 63 below 60. | important | `per.py`: per-seed medians 38 to 77; resampling the 15 runs gives 44 to 72 (5-95%), 42% under 60 | reproduced | A window whose whole range stays over 60 |
| 3 | The 75% cut is assumed and no cut point is named: at 85% the gain is 54, at 90% it is 50. | important | `r2.py` with `cut85`, `cut90`; `calib.py`: `boot-server` kept 94%, where ADR 0140 expected 70 to 80 | reproduced | Phase times of both tests, or a trial in CI |
| 4 | `disks-mute` resists an even cut: the hashes taken in its first phase are compared in the third, so a cut between them loses the proof that no start wrote on the disk left out. | important | `server.py:1758`, `:1770`; proposal 2 names neither this nor a test of it | verified; its effect on the time inferred | A named cut that keeps the comparison |
| 5 | The order "then 3" contradicts the simulation: after 1 and 2, proposal 3 adds 2 s at the median, while the routes left to "Next" add 6 to 12. | important | `routes.py`: `narrow` 65, mean 72; `sametree` 75, mean 92; `longest` 75, mean 89; those two have no matrix | reproduced | A driver on which they lose, with evidence |
| 6 | Proposals 1 and 2 each score 4 on speed, yet alone gain 1 s and 0 s at the median; at 2 they score 66 and 65, against 65 for the status quo. | important | "The matrices" and "The routes" of `measures.md`; no cell carries its evidence, as "An argued choice" asks | verified | Speed defined there as the joint or mean gain |
| 7 | Proposal 3 does not do what its title says: `flake-modules/` stays in the source, so #433, the 895 s run, would still run the test. | important | `git show --name-only` of #433 and #423: in that source, only `flake-modules/` files and, in #423, `vm-test/` ones; `iw.py` marks both "keeps" | verified; that no host reads them, inferred | A trial derivation that changes with those files |
| 8 | The entry of proposal 1 has no design: `test:slice` runs `bin/nixos-test-driver` of each entry, so a bare system fails, and the simulation leaves its job out. | important | `scripts/test/slice`, the loop of `main`; `variant()` in `routes.py` | verified by reading | A trial entry, green, then red on a broken system |

- One minor finding left out.
- Runner-up: `main` skips a tree that a pull request already tested. With 1 and 2 it gives the best mean (92 s) and 70% of runs over 60 s. It cuts no test, and CI of `main` held 39% of the machines during the waits. Against it: ADR 0128 expects the branch rule to go loose, and then the trees differ.
- Right as it is:
  - The wait: median 5 s, worst 369, and the shares 51, 39 and 10%, all reproduced.
  - 40 jobs at once for 747 s, and 20 on Free, 40 on Pro at `4810584f`.
  - The sums of the matrices.
  - No NVIDIA derivation is left in `light.req`; 7,065 requisites from 8,480.
  - The silences of 49 to 81 s in the seven logs.
  - The same `trial` derivation in both copies of `narrow/`.
- My slip: one command tried `ln -sf` onto `/dev/null`; it failed, and `/dev/null` is still the device. The repository is unchanged.

### Verdicts

The draft it read proposed the pair now under "Next"; proposal 1 came after its first reply, so 9 to 13 are of the second.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: both medians are given, and the pair is closed | rerun with 16 draws: 787 to 745 s, and 838 to 765 | `work:` a bar that two medians answer in two ways |
| 2 | Accepted: each route has its range by the draw | the pair: -1 to 125 | `held:` `claude_docs/README.md`, "how sure it is" |
| 3 | Accepted: a cut at 90% is simulated too | 24 s off the median, from 42 | `work:` a share assumed, not measured |
| 4 | Accepted: the two phases stay in one piece | the stamps of a red log, run 52002561262: 78% of the job | `work:` two phases that share a hash |
| 5 | Accepted: "Next" says why the others wait | the order of GitHub: 0.49 with the matrix; a tree already tested needs branches up to date | `held:` `.claude/skills/devops-analizza/SKILL.md`, "ordered by value over effort" |
| 6 | Accepted: speed is scored as measured | the pair 66, the status quo 65 | `held:` `claude_docs/README.md`, "each cell with its evidence" |
| 7 | Accepted: the title and its bound | #433 changes `flake-modules/benchmarks.nix` | `work:` a title wider than its proof |
| 8 | Accepted: the entry is simulated, a job of 230 s | it is never last | `work:` a job left out of its own simulation |
| 9 | Accepted: no wait of 25 minutes, one look when the result is green | from its opening to the merge of the person, 15 to 36 minutes | `work:` a wait counted from the wrong moment |
| 10 | Accepted: the auto-merge comes after the look | `../scripts/ci/auto-merge`: `gh pr merge --auto` before the loop | `held:` `.claude/skills/devops-analizza/SKILL.md`, "Evidence before opinion" |
| 11 | Accepted: nothing waits longer than today | `claude_docs/topics/release.md`: the gate and the next run wait for it | `work:` a cost on the next run |
| 12 | Accepted: both numbers are in the proposal | 55.8 minutes over 204 merges: 16 s | `work:` the best window alone |
| 13 | Accepted: the files are named | "A Result That Cannot Merge" of `../CONTRIBUTING.md` | |

### Rebuttal

Sent:

The draft is corrected, in the same two files of the worktree (the first ones are `draft-1.md` and `measures-1.md` in `/home/andreaaazo/.claude/jobs/e224b92d/tmp/last`; the new ones also `draft-2.md` and `measures-2.md`: compare them with `diff`). All eight findings are accepted; none is rejected.

- Finding 1, blocking: the report now gives the fall of the median last job, with the range by the draw, beside the median of the gains of each run. With 16 draws: 42 s over the last 15 runs, 73 over the last 30 (`fin-d.txt`, `fin-f.txt`, drawn by `table.py`). So the pair is no longer proposed: the line on the last job closes, by the bar of the request, and the pair is under "Next". Read that fix again, and say whether you withdraw the finding or keep it, with new evidence.
- Findings 2, 3, 5, 6, 7, 8 are answered in the text and in the measures: ranges by the draw, a cut at 90%, the reason the other routes wait, speed scored as measured, the title and the bound of the proposal on the installer's test, the entry simulated as a job of 230 s. Finding 4: the inner times come from the stamps of a red log (`logs/mute-red.log`), and the two phases that share the hash stay in one piece.

One proposal is new, from facts that came after your reading: proposal 1, the merge of a benchmark that gives way to the pull request of a person. Its evidence: `/usr/bin/python3 -I bots.py` in the same folder (it reads `merged.jsonl` and `prruns.json`), `scripts/ci/auto-merge`, `.github/workflows/monados-benchmarks.yml`, `monados/claude_docs/topics/release.md` ("monadOS"), `monados/claude_docs/code/benchmarks.md` ("The history"). Find what is wrong in it, with evidence anyone can rerun.

Same limits as before: nothing written in the repository or in that folder, nothing deleted, GitHub read only. Reply in at most 250 words.

Received:

- Given: the corrected draft, its measures, `bots.py`. Not given: a design of proposal 1.
- Tools: Read, Bash, WebSearch, SubagentHandback.
- **Finding 1: withdrawn.** The report now gives the fall of the median last job, 42 and 73 s, with its range; `fin-d.txt` and `fin-f.txt` say the same, and the line closes.

Proposal 1:

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | In half the hits the result closes, not waits: from its opening to the person's merge took over 25 minutes in 5 of 10, about 7 once its own CI runs again. | important | `WAIT_SECONDS=1500`; `c` of the result to `m` of the person in `merged.jsonl`: #327 31, #345 27, #380 26, #439 34, #444 36 | reproduced; the 7 inferred | A replay from the opening; `bots.py` counts from the bot's merge |
| 2 | The script cannot give way as it is: it turns on GitHub's auto-merge first, and in 9 of 10 hits the person's run began 2 to 10 minutes later. | important | `gh pr merge --auto` precedes the loop; `prruns.json` | verified | A design that turns auto-merge on, or merges, only after a last check |
| 3 | The wait holds `monadOS Gate` and the next monadOS, and Propose runs one at a time; the report names neither cost. | important | `release.md:69-70`; group `benchmarks-propose` | verified | A simulation of that delay |
| 4 | "100 s" is the best window: over all 204 merges of people, benchmarks cost 16 s each. | important | 55.8 minutes from `bots.py`, over 204 | reproduced | A reason that only today counts |
| 5 | Files are missing: `CONTRIBUTING.md` says no later result replaces one. | minor | "A Result That Cannot Merge" | verified | None |

- Runner-up: fix the branch rule first; the report itself says this is then worth nothing.
- Right: 10 of 44, 6 of 22, 32 minutes, all reproduced.

## Sources

- github/docs `4810584f`, 2026-12-23: `content/actions/reference/limits.md`.
- Not verified: the proposals on GitHub; the plan of the account.
