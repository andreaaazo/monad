<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Incident monadOS red on main, the memory benchmark, 2026-12-19

- Skill: /sre-indaga
- Commit: `0571be449dd1476dd6f580661c2e21ca4c9693ef`, `main` and the working tree on
  2026-12-19 at 07:26 UTC.
- Severity: SEV 2. `monadOS Gate`, the gate after the merge, is red on `main` at
  `542a456` (#122), issue #125. No system was hurt and the release was not blocked
  (Impact). Level normal: the fix touches no critical part of
  `claude_docs/overview.md`.

## Summary

- Benchmark (memory) / Measure of run 50416518302 on `542a456` waited until the global
  timeout of its test, 1200 s, and failed. `monadOS Gate` went red, and Alert opened #125.
- In the machine without a swap disk and with the slice, `ram_after`, the run with data
  that do not shrink fills the RAM through a tmpfs that zram holds. The kernel killed the
  program, fio, but the tmpfs is freed only when fio exits, and fio took 54.7 s. Meanwhile
  the kernel killed nine more processes, seven of them the shell of the test driver.
- Root cause: that run leaves the memory full after the kill of its program, and the
  benchmark turned off the panic that nixpkgs sets against random kills, with nothing in
  its place. Trigger: the slow exit of fio on that run.
- Where it stands: `main` is green again on `0732893` since 01:32 UTC. The user chose to
  drop that run, check that only the program is killed, and bound the wait of the driver
  (ADR 0019, ADR 0020). NixOS/nixpkgs#604564 is open. The code is left to `/implementa`.

## Impact

- `monadOS Gate` red on `542a456` from 00:54:05Z, so `stable` could not move to it. The
  release started by hand at 01:01:23Z (run 50422299203) published `d3c1e81`, the last
  commit green in both, at 01:04:38Z (`gh release list`). `542a456` holds only docs and
  the unit tests of the home slice (`git diff --stat d3c1e81 542a456`), so nothing a
  machine runs was held back.
- The job held a runner 21 minutes (00:14:34Z to 00:35:50Z), against 6 to 7 in the four
  green runs checked. Its test ran 1200 s, against at most 335 s in the 20 green runs.
- No data lost, no machine reached.

## Way back

- None needed: no system was hurt. `main` is green in both workflows on `0732893` since
  01:32:02Z, and run 50459174391 on `0571be4` has its memory benchmark green. #125 stays
  open until the pull request of the fix closes it.

## Timeline

All times UTC. The kernel times are seconds since the boot of `ram_after`, from the log
of job 155555821025.

- 2026-12-16T04:36Z, run 49719547774, green: in `ram_after` fio exits 50.7 s after its
  kill, and the kernel kills a udev worker and nsncd meanwhile (log of its memory job).
- 2026-12-17T07:48Z and 08:39Z, runs 50004039998 and 50012205562, green: nsncd killed
  after fio (logs).
- 2026-12-19T00:14:24Z #122 merged; 00:14:27Z run 50416518302 created (`gh`).
- 00:19:59.93Z `ram_after` starts fio with data that do not shrink (41.98 s).
- 00:20:11.93Z the kernel kills fio, pid 866, oom_score_adj 1000 (54.32 s).
- 00:20:13.98Z the oom_reaper reaps fio: anon-rss 0, shmem-rss 0 (56.38 s).
- 00:20:17.48Z nsncd killed (59.88 s); 00:20:22.83Z base64 of `backdoor.service`
  (65.23 s); 00:20:30.73Z its timeout (73.13 s). Then systemd-logind, then systemd-run,
  systemd-tty-ask and bash three times, all of `backdoor.service`, the last at
  00:21:05.34Z (107.73 s).
- 00:21:06.41Z systemd kills fio, still in its unit (108.46 s); 00:21:06.96Z the unit's
  main process exits (109.01 s).
- 00:27:04Z #79 merged; 00:27:07Z run 50418113998 created.
- 00:35:44.20Z "timeout reached; test terminating..." (1200 s); 00:35:48.85Z exit 201.
- 00:53:43Z the disks benchmark ends; 00:54:05Z `monadOS Gate` fails; 00:54:26Z #125
  opened by Alert.
- 01:01:23Z monadOS Release by hand; 01:04:38Z release `monados-20261218.d3c1e8191dc4`.
- 01:32:02Z run 50418113998 on `0732893` green.
- 07:26:50Z the memory benchmark of run 50459174391 on `0571be4` green.

## Root cause

The chain of whys, each step with its evidence:

1. Why is the gate red? Benchmark (memory) / Measure failed: "timeout reached; test
   terminating..." at 1200 s, then `memory: error: the memory benchmark failed`, exit 201
   (job 155555821025; verified).
2. Why the timeout? The driver lost its shell. Between 65.2 s and 107.7 s the kernel
   killed base64, timeout, systemd-run, systemd-tty-ask and bash, all with
   `task_memcg=/system.slice/backdoor.service`, while `systemd-run --wait` waited for fio
   (log; verified). `backdoor.service` is the root shell of the driver
   (`nixos/modules/testing/test-instrumentation.nix:19-72` of the pinned nixpkgs). The
   `timeout` that was killed is the driver's own guard of 15 minutes, which runs inside
   the machine; on the host the driver reads with no timeout
   (`nixos/lib/test-driver/src/test_driver/machine/__init__.py:1205-1219`,
   `:1256-1276`). So the wait lasted until the global timeout (verified).
3. Why did the kernel choose them? It had killed fio at 54.3 s, and the oom_reaper marked
   fio's memory reaped at 56.4 s. From then on the OOM killer passes over fio
   (`mm/oom_kill.c:322-330`, `:643` of Linux v6.18.68) and kills the highest score left:
   RSS, swap entries and page tables, plus oom_score_adj (`:202-238`). The shell runs at
   0, like most services (the kernel's list of tasks in the log; no `OOMScoreAdjust` on
   `backdoor` in nixpkgs, nor in the benchmark, by `nix eval` of the four nodes; verified).
4. Why did killing fio free nothing? fio reads and writes a file on the tmpfs of its unit
   (`TemporaryFileSystem=/program:size=4G`, `measures.py:79-88`). Those pages are not
   fio's: anon-rss 16 kB, shmem-rss 0 kB at the kill, while zram held 1.75 GB, and free
   swap stayed at 239616 kB from 54 s to 73 s (log; verified). The oom_reaper frees only
   anonymous and private mappings (`oom_kill.c:549`). The tmpfs goes when the unit's
   processes exit: fio was still in its unit at 108.46 s (inferred from the logs).
5. Why did fio take 54.7 s to exit? Not proven. Over 21 runs, each exit slower than 2 s
   (7) came with a storm of failed page allocations, millions suppressed in each
   10-second window, and none of the 14 faster ones did. In the two slow runs the storm
   covers the time from kill to exit (reproduced with the critic's `storm.py`). The trace
   shows reclaim moving pages of the tmpfs to zram, `shmem_writeout → folio_alloc_swap →
   swap_table_alloc`, which needs a page with no access to the reserves
   (`mm/swapfile.c:505`, `:521`). No stack of fio in that window was read, and PID 1 was
   stalled too (no line of `systemd[1]` from 54.3 s to 106.7 s), so 54.7 s is an upper
   bound.
6. Why was nothing in its way? `machines.nix:8` sets `vm.panic_on_oom = 0` over the 2 of
   nixpkgs, which exists "rather than letting the OOM killer randomly get rid of
   processes, since this leads to failures that are hard to diagnose"
   (`test-instrumentation.nix:205-208`; verified). The doc of the slice recorded only
   that a kill is a result here, and stated that the memory of a killed program is freed
   and the machine goes on. That held on `ram_before`, where nothing goes to zram: 42
   kills in 21 runs, never another process. It did not hold on `ram_after`. Nothing read
   the kernel log, so the near misses of 2026-12-16 and 2026-12-17 stayed green.

- Trigger: the slow exit of fio on run 50416518302.
- Root cause, in the repo: the run with data that do not shrink, on the machine without a
  swap disk, leaves the memory full after its program is killed. The benchmark turned off
  the panic of nixpkgs and put no check in its place, and the driver waits with no
  timeout on the host.
- Not #122: the VM is the same derivation, `mr20ixfj…-nixos-system-ram_after-test.drv`
  with Linux 6.18.68, in the red run and in the 11 green runs since 2026-12-17 (the job
  logs; verified). Only `modules/home/tests.nix` and docs changed between `d3c1e81` and
  `542a456`.
- The skill that let it pass: none. The benchmark comes from `dca72a4` (#62,
  2026-12-14), before the skills (#98 on 2026-12-17, #108 on 2026-12-18). "Escapes" of
  `claude_docs/skills.md` gets no row.
- The critic of this run caught a fault of its draft that no line of the bar covered: a
  fix that the red run's own evidence shows would not have turned it green. The proposal,
  by "The proposal" of `claude_docs/skills/learning.md`, for the bar of `/sre-indaga`,
  phase 4, after the line of the regression test: "- The fix is replayed on the evidence
  of the failing run, step by step: say whether that run would have ended green, or only
  failed in another way." Answer of the user: "Aggiungila (Consigliata)". Written in
  `.claude/skills/sre-indaga/SKILL.md` in this run.

## Detection

- What told the owner: issue #125, opened by Alert at 00:54:26Z, 40 minutes after the
  merge and 33 after the shell was lost. Alert waits for the gate, which waits for every
  job, the disks benchmark the longest (00:53:43Z). The job failed at 00:35:48Z, saying
  only "timeout reached"; its kernel log named every kill.
- What should have told: a check of the kernel log after each run, which would have
  turned 49719547774, 50004039998 and 50012205562 red, two and three days before. And a
  timeout of the driver on the host, so a lost shell fails with the name of its command.
  Actions 2 and 3, ADR 0019 and ADR 0020, NixOS/nixpkgs#604564.

## Fix

### Drivers

1. The kernel kills nothing but the program, so the driver keeps its shell (principle
   11, and the reason nixpkgs gives for its panic).
2. Every measure that can move stays comparable with its history
   (`claude_docs/code/benchmarks.md`).
3. Essential only (principle 10).
4. The native mechanism first (principle 8).

### Options

The whole matrix, with its evidence, is in ADR 0019; in short:

| Option | 1. Only the program killed | 2. Measures that can move | 3. Essential | 4. Native |
| --- | --- | --- | --- | --- |
| Status quo | no: other kills in 4 of 21 runs, the shell in 1 | kept | yes | - |
| A. `OOMScoreAdjust=-1000` on `backdoor.service` | no: replayed on the red run, the kernel kills `dbus-broker`, which `systemd-run --wait` needs, or panics | kept | yes | yes |
| B. A program with anonymous memory for that one run | yes, by the source; not tried | kept | a new program for a row that cannot move | yes |
| C. A memory limit on the unit of the program | yes | no | two values | yes |
| D. Drop that run, and check the kernel log | yes: no other kill in 21 runs without it | kept: that row is "killed \| killed" in all 21 | yes | yes |
| E. `systemd-oomd` on the unit of the program | yes | no: it kills under pressure | a policy | yes |
| F. A kernel fix for the slow exit | not known: a correlation | kept | - | - |

### Why it wins

D alone wins on drivers 1, 2 and 3. It removes the only run that left the memory full
while its program exited, and makes any other kill a loud red. It loses one row whose
value cannot move: 2560 MiB that do not shrink cannot fit in 2 GiB of RAM.

### Rejected

- B, the runner-up. Its strongest case, by the critic: the window that kills the shell
  exists only because the memory outlives the program; anonymous memory is reaped about
  2 s after the kill, so B removes the window and keeps the row, as nixpkgs' own OOM tests
  do with `tail /dev/zero` (`nixos/tests/earlyoom.nix:23`). It loses on driver 3: a new
  program for a row whose value cannot move. It would win if that row could move.
- A, the first choice of the draft. Its unit test was red on `0571be4` and green with
  it, in a scratch copy; but replayed on the red run it only fails sooner, or otherwise
  (Independent critique, finding 1). It would win if the kernel freed the memory of the
  program at the kill.
- C and E lose on driver 2. F is not ready: the mechanism is a correlation.
- Status quo loses on driver 1.

### Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| `ram_before` still kills its program twice per run | no swap there, so nothing goes to zram and the program goes at once | 42 kills in 21 runs, never another process; the check of action 2 |
| The program with data that shrink is killed one day on `ram_after` | `lost_effects` already fails then | that assertion, and the check |
| The shell is still killed | the timeout of action 3 | the job then fails at that timeout, with the command |
| The timeout of action 3 is shorter than a command | a value well above 95.1 s, the longest command of the 20 green runs | the job in monadOS |

### Confirmation

The check of action 2 fails when the code leaves the decision. Replayed on the 21 logs, it
would have failed 4 runs as they are, and none without the dropped run. That is inferred:
every kill but the program's came after the kill of that run.

### Door

Two-way: the runs and checks of the memory benchmark, reverted by a commit. The history
in `benchmarks/results/memory.jsonl` keeps every past entry. The row dropped has the same
value in all 21 runs, so nothing that could move is lost. Blast radius: the memory
benchmark only. Only `flake-modules/benchmarks.nix:22` imports its machines.

### Actions

For `/implementa`:

1. `modules/memory/benchmark/measures.py`: the machines without a swap disk run only the
   data that shrink to a third. The table and the measures of those machines lose the
   rows of data that do not shrink, and the machines with a swap disk keep both.
2. `measures.py`: after each run of the program, read the kernel log of the current boot,
   and fail, naming the process and its unit, when a line `oom-kill:` names a
   `task_memcg` other than the unit of the program. Name that unit in `systemd-run` so the
   check knows it.
3. `measures.py`: once the machine is connected, a timeout on the socket of the driver's
   shell, `machine.shell.settimeout`, well above 95.1 s. Its note in the root `README.md`
   is written in this run, with NixOS/nixpkgs#604564, and ships with it (ADR 0020).
4. `claude_docs/code/modules/memory.md`: the runs of each machine, the check, the timeout
   and its note; its first open point removed. `docs/benchmarks/memory.md` and
   `benchmarks/results/memory.jsonl` are written by CI at the next run, never by hand.
5. The body of the pull request ends with `Closes #125`.

### To decide

1. The fix. Asked: "Incidente #125, benchmark memory. Nella VM ram_after il run con dati
   che non si comprimono riempie la RAM tramite un tmpfs finito in zram. [...] Quale
   correzione scegli?", with "Togli il run + controllo (Consigliata)", "Programma
   anonimo + controllo" and "Solo il controllo". Answer of the user: "Togli il run +
   controllo (Consigliata)". ADR 0019.
2. The line of the bar of `/sre-indaga`, in "Root cause". Answer of the user: "Aggiungila
   (Consigliata)". Written.
3. The driver's missing timeout. Asked whether to prepare the text of an issue upstream.
   Answer of the user: "Non possiamo usare un workaround nel caso metti la nota dentro
   nel README.md principale alla root come gli altri che ci sono gia. Cosi si sa che
   abbiamo fatto un workaround e nel caso poi quando viene fixato lo correggiamo".
   Asked again, with the fact that after the fix of point 1 the 21 runs show no case of
   a killed shell, and the options "Solo la issue upstream (Consigliata)", "Workaround +
   nota README" and "globalTimeout a 600 s". Answer of the user: "Apri tu stesso la
   issue e poi mettila nel README. Quindi entrambi." Claude opened
   NixOS/nixpkgs#604564 on 2026-12-19, and wrote the note in the root `README.md`; the
   workaround is action 3, ADR 0020. Better practice, named: principle 10 asks for
   nothing without a present use (the user's decision).

## Regression test

- Level: the benchmark itself, in a virtual machine, in CI only: only a whole machine
  runs out of memory. It is the check of action 2, which asserts that the kernel killed
  nothing but the program.
- Proof: replayed on the 21 job logs, it is red on 4 runs as they are (49719547774,
  50004039998, 50012205562, 50416518302; `all.py`, reproduced). Without the dropped run
  it is red on none, since each of those kills came after the kill of that run
  (inferred). The red and the green on a real run come with the first run of monadOS
  after the merge.
- What a unit test can hold: the rule that reads the kernel log, if `/implementa` makes it
  a function that the unit tests import. A word-for-word test of a setting would not
  reproduce the failure (Independent critique, finding 4).

## Lessons

- Went well: Alert opened #125 within 21 seconds of the gate. The kernel log of the job
  named every kill. Choose skipped the red commit, so the release moved to `d3c1e81` with
  nobody acting.
- Went badly: the job waited 20 minutes and said only "timeout reached". Three near
  misses went unseen, because nothing reads the kernel log of a green job. The doc stated
  a recovery seen only on the machine without zram. The first draft of this postmortem
  chose a fix that the red run's own list of tasks refuted. The critic caught it, and the
  bar of `/sre-indaga` now asks for that replay.
- Luck: the red fell on a commit with only docs and unit tests, and the next merge came
  13 minutes later, so `main` was green again 38 minutes after the red gate.

## Independent critique

- Level: normal, because an incident of SEV 2 whose fix touches no critical part of
  `claude_docs/overview.md`.
- Critic: `.claude/agents/critic.md`.
- Count: 8 findings: 8 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 133791 tokens, 7 minutes.

### Brief

```text
You are asked to attack a draft postmortem of a CI failure of the monados project (a NixOS flake in /home/andreaaazo/Dev/monad/monados). Find what is wrong. Each finding with evidence anyone can rerun. Above all: is the stated root cause the root, or a symptom? Is the chosen fix the right one by the bar, and is the runner-up argued fairly?

## The work

The draft: /home/andreaaazo/.claude/jobs/fbcbe1c1/tmp/draft.md (read it whole).

What failed, as the user reported it: issue #125, "Benchmark (memory) / Measure" red in GitHub Actions run 50416518302 on commit 542a456 (#122); in the VM `ram_after` the kernel, out of memory, kills backdoor.service and the test times out at 1200 s; the next run 50418113998 on 0732893 is green.

## Read first, whole

1. /home/andreaaazo/Dev/monad/monados/CLAUDE.md
2. The bar of the run: /home/andreaaazo/Dev/monad/monados/.claude/skills/sre-indaga/SKILL.md (role, phases, report)
3. /home/andreaaazo/Dev/monad/monados/claude_docs/principles.md
4. /home/andreaaazo/Dev/monad/monados/claude_docs/README.md, section "An argued choice"
5. /home/andreaaazo/Dev/monad/monados/.claude/skills/revisiona/checklist.md, section "Reversibility and blast radius"
6. /home/andreaaazo/Dev/monad/monados/claude_docs/critique.md
7. /home/andreaaazo/Dev/monad/monados/claude_docs/sources.md
8. The docs of the paths involved: claude_docs/code/modules/memory.md, claude_docs/code/benchmarks.md, claude_docs/code/tests.md, claude_docs/topics/release.md (sections "The three speeds" and "monadOS"), claude_docs/topics/ci/alerts.md
9. The code: monados/modules/memory/benchmark/machines.nix, monados/modules/memory/benchmark/measures.py, monados/modules/memory/tests.nix, monados/flake-modules/benchmarks.nix, monados/tests/default.nix

## The evidence the draft rests on, to rerun

- Job logs of the memory benchmark, one per monadOS run, named <run id>.log: /home/andreaaazo/.claude/jobs/fbcbe1c1/tmp/logs/ (the red one is 50416518302.log; red-memory.clean.log is the same with some escapes stripped). They were fetched with `gh run view <run> --job <job> --log`; `gh` is logged in and may only read.
- Analysis scripts that read those logs: /home/andreaaazo/.claude/jobs/fbcbe1c1/tmp/scripts/oom.py and all.py (run with `python3 -I <script> /home/andreaaazo/.claude/jobs/fbcbe1c1/tmp/logs`).
- Linux v6.18.68 sources fetched with `gh api` from gregkh/linux: /home/andreaaazo/.claude/jobs/fbcbe1c1/tmp/kernel/oom_kill.c, fork.c; systemd v262.2 man page: systemd.exec.xml in the same folder.
- The pinned nixpkgs: /nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source (nixos/modules/testing/test-instrumentation.nix, nixos/tests/earlyoom.nix, systemd-oomd.nix).
- A scratch clone of 0571be4 with the proposed fix and its test staged: /home/andreaaazo/.claude/jobs/fbcbe1c1/tmp/scratch (see `git -C <it> diff --cached`). The nix-unit binary: /nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit, run as `nix-unit --extra-experimental-features 'nix-command flakes' --flake "git+file://<clone>?dir=monados#lib.tests.memory"`. If you need to try a variant, make your own copy of that clone elsewhere under /home/andreaaazo/.claude/jobs/fbcbe1c1/tmp/, never touch the one given.

## Rules

- Read only. No WebFetch. No long test: never start a virtual machine, never run `task test`, `task bench`, or a benchmark driver; a nix eval or nix-unit run of a couple of minutes is fine. Write nothing in /home/andreaaazo/Dev/monad (the working tree is shared with other sessions) — only under /home/andreaaazo/.claude/jobs/fbcbe1c1/tmp/.
- Use `git -C` and absolute paths; do not `cd` into the scratch clone (a shell hook of mise fails there).
- Number each finding, give its gravity (blocking, important or minor), its evidence (a command and its output, or a file and line), and what would fix it.
```

### Reply

```text
- What I was given: the draft postmortem (`/home/andreaaazo/.claude/jobs/fbcbe1c1/tmp/draft.md`), the bar files, the job logs, the analysis scripts, the kernel and systemd sources, the pinned nixpkgs and a scratch clone with the fix staged. I was not given the author's verdict, and the brief does not tell me what to conclude. I did not get the memory job log of run 50459174391: the run is still in progress, and `gh run view --log` refuses it.
- Tools: Read, Bash, WebSearch, SubagentHandback.

My own files are only under `/home/andreaaazo/.claude/jobs/fbcbe1c1/tmp/critic/`:
- `storm.py`: lines up the allocation failures with the kill and the exit of fio.
- `swapfile.c`: Linux v6.18.68, read with `gh api repos/gregkh/linux/contents/mm/swapfile.c?ref=v6.18.68`.
- `run.c`: systemd v262.2, tag object 205d6abd, read with `gh api repos/systemd/systemd/contents/src/run/run.c?ref=v262.2`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **Fix A would not turn the red run green. It only makes it fail sooner, and it may not even fail with a clear message.** Look at the kernel's list of processes at the first kill (`red-memory.clean.log` lines 7651-7667). Leave out fio and the 7 processes of backdoor.service (bash 555/861/863, timeout, base64, systemd-run, systemd-tty-ask). Only 8 killable processes remain: journald (-250), systemd-oomd (-900), dbus-broker-launch (-900), dbus-broker (-900), logind, nsncd, dhcpcd and agetty (all 0). In the red window the kernel killed 9 processes after fio before fio exited (oom.py output, kills at 59.9 to 107.7 s). Replay that run with A: the kernel works through those 8 processes. Along the way it kills dbus-broker. `systemd-run --wait` always talks to PID 1 through that bus (`run.c:1596-1601`, v262.2: "If --wait is used connect via the bus, unconditionally"). So `systemd-run` fails, "result: oom-kill" is never printed, and `measures.py:91-94` raises "the program failed". If the kernel runs out of victims first, it panics with "System is deadlocked on memory" (`oom_kill.c:1172-1181`). Either way the gate is red as often as before (1 in 21). The commit is still held from `stable` until someone re-runs the job. The only gain is about 15 minutes of runner time. The draft's "Status quo loses on driver 1" applies to A almost word for word. | blocking | `python3 -I tmp/scripts/oom.py tmp/logs` (run 50416518302: 9 kills after fio); `sed -n 7650,7667p tmp/logs/red-memory.clean.log`; `tmp/critic/run.c:1596-1601`; `tmp/kernel/oom_kill.c:1172-1181` | inferred from the counts and the sources | A replay with A in CI where the slow-exit window closes with dbus-broker alive and no panic. Or kernel scoring that puts the restarted nsncd and logind ahead often enough. But PID 1 was stalled the whole window (finding 3), so those services were not restarted until 108 s. |
| 2 | **The cause stops at "not known" when the same logs hold a testable hypothesis, and the "fix upstream" option is missing.** In every run where fio took more than 2 s to exit, the kernel's allocation failures in `swap_table_alloc` keep going: millions are suppressed in each 10-second window. In none of the 15 fast runs is any failure suppressed. In the two slow runs the storm covers exactly the time from kill to exit: 42.1 to 132.1 s against an exit at 133.3 s, and 47.1 to 107.1 s against 109.0 s. The trace shows reclaim trying to move shmem pages to zram: `shmem_writeout → folio_alloc_swap → swap_table_alloc`, with the flags `__GFP_NOMEMALLOC\|GFP_KERNEL`. That code is the 6.18 swap table (`swapfile.c:505,521`), and inside reclaim it cannot use the memory reserves. This also explains "only ram_after" better than "the data sit in zram": ram_before has no swap, so reclaim gives up at once and fio exits at once. Correlation is not cause: the storm could simply be the full memory waiting for fio to exit. The postmortem should list this hypothesis with its test, using the shell that A keeps alive: capture `/proc/<fio>/stack` and `echo w > /proc/sysrq-trigger` during the window. It should also put upstream (the kernel) among the options, as the skill requires ("revert, pin a dependency back, fix in the repo, fix upstream"). | important | `python3 -I tmp/critic/storm.py tmp/logs` (prints for each run the kill time, the exit delay, the first and last failure, and the total suppressed); `red-memory.clean.log:7674-7694`; `tmp/critic/swapfile.c:437-447,505,521` | reproduced (correlation); the mechanism is inferred | A slow-exit run with no allocation-failure storm. Or a stack of fio during the window that shows it waiting on something other than reclaim. |
| 3 | **The "why" chain leaves out two causes that sit in the repo and upstream.** (a) The benchmark turns off nixpkgs' own protection. nixpkgs sets `vm.panic_on_oom = mkDefault 2` with the comment "Panic on out-of-memory conditions rather than letting the OOM killer randomly get rid of processes, since this leads to failures that are hard to diagnose" (`nixos/modules/testing/test-instrumentation.nix:203-209`). `machines.nix:8` sets 0, and `memory.md:72-73` records only "here that is a result", not the risk upstream names. That belongs under "why nothing caught it" and in the lesson. (b) The driver's 15-minute guard runs inside the VM. `execute` wraps every command as `timeout 900.0 bash -c … \| (base64 -w 0; echo)` (`test_driver/machine/__init__.py:1256-1276`), and the host-side read has no timeout (`:1205-1218`). The "timeout" killed at 73.1 s was that guard, so the hang lasted until the 1200 s global timeout instead of 900 s. Steps 2 and 6, and the Detection section, should say so. The host-side read with no timeout is upstream text worth an issue. | important | the two nixpkgs files at the paths and lines given; `grep -n "task=timeout" tmp/logs/red-memory.clean.log` | verified | A nixpkgs driver at this pin with a host-side read timeout. |
| 4 | **The regression test does not reproduce the bug, and it misses the test that would have caught it.** The nix-unit test checks one value word for word. It stays green when A fails as in finding 1. Step 6 of the draft names the real gap itself ("nothing reads the kernel log of a green job"), but no action closes it. The test that would have caught it is a check in `measures.py`: after each run, read the kernel log and fail loud on any `oom-kill:` line whose `task_memcg` is not the program's own unit. That would have turned runs 49719547774, 50004039998 and 50012205562 red, two to three days before #125. It would also keep failing under A, which makes finding 1 visible. Separately, `claude_docs/code/tests.md:76-78` allows a word-for-word check only for "a decision of the owner that breaks in silence (the user decided)". This setting is not the user's decision yet, so it belongs in To decide. | important | `python3 -I tmp/scripts/all.py tmp/logs` (kills other than fio in 49719547774, 50004039998, 50012205562, 50416518302); `claude_docs/code/tests.md:74-78`; draft lines 99-100 | verified | A rule in tests.md that accepts a value check as the reproduction of a failure seen only at runtime. |
| 5 | **Risk 1 is a hope, and its claim is unverified.** "The test then fails at once and the log names it", tested by "the next runs of monadOS". The README's "An argued choice" says a risk without the test that proves its mitigation "is called a hope". At this pin, a panic triggers `panic=1` (`test-instrumentation.nix:216`), and with `-no-reboot` (`machine/__init__.py:311-312`, `allow_reboot=False` by default at `:289`) QEMU exits. `_next_newline_closed_block_from_shell` returns "" on end of file (`:1210-1213`). `_execute` then sends `echo ${PIPESTATUS[0]}` on a closed socket and calls `int("")`. The failure is a BrokenPipeError or ValueError in the driver that names neither the panic nor the program. The panic shows only in the console log. | important | the driver file at the lines given | inferred from the source | A driver run against a VM that panics, showing a clear error. |
| 6 | **The options matrix leaves out real options and overstates what B and D cost.** Missing: (a) upstream or the kernel (finding 2); (b) a user-space OOM killer acting before the kernel's reclaim livelock. That is how nixpkgs' own OOM tests work (`nixos/tests/earlyoom.nix:13-24`), and systemd-oomd already runs in these VMs (pid 401, adj -900, in the dump). It may lose on driver 2 as C does, but it must be in the matrix with its reason. The cost of B and D on driver 2 is overstated. On the machines without a swap disk, the only run that ever kills is "does not shrink", and it records only "killed \| killed" (`docs/benchmarks/memory.md`, table "Without a swap disk"), with no 99th percentile. So B applied to that run alone, or D, changes one yes/no row whose value is fixed by design, not "every measure … a new history". | important | `docs/benchmarks/memory.md` lines 19-25; `measures.py:179-184,210-213`; the dump at line 7653 | verified | A measure in the history of the ram machines for "does not shrink" other than the yes/no row. |
| 7 | **"21 runs … verified, the 21 logs" cannot be rerun.** The evidence folder holds 20 logs (`ls tmp/logs/[0-9]*.log \| wc -l` → 20). The 21st, 50459174391, is in progress, and `gh run view --log` answers "still in progress; logs will be available when it is complete". From the 20: 17 runs exit within 3.3 s (50410671671 is 3.25 s, not at most 3.2), 1 at 6.3 s and 2 at about 50 s. The uncommitted change to `claude_docs/code/modules/memory.md` in the worktree repeats "18 of the 21 runs … within 4 seconds". | minor | `python3 -I tmp/critic/storm.py tmp/logs` | reproduced | The 21st log, read by another route (the job-log API), named as the source. |
| 8 | **"fio took 54.7 s to exit" is timed by PID 1, and PID 1 was itself stalled.** There is no `systemd[1]` line between 54.3 s and 108.4 s, and "systemd invoked oom-killer" appears at 106.67 s. The claim still holds: `systemd[1]: run-p864-i865.service: Killing process 866 (fio) with signal SIGKILL` at 108.46 s shows fio was still in its cgroup. Cite that line, and call the delay an upper bound reported by PID 1. | minor | `red-memory.clean.log`, the lines at 106.667810 and 108.462714 | verified | none |

- **Runner-up (B), the strongest case.** The window that kills the shell exists only because the memory that fills the machine outlives the program. Every other fix accepts that window. Inside it, the kernel kills whatever scores highest: logind, nsncd, udev workers, journald and, under A, dbus-broker, which `systemd-run --wait` needs. So A moves the red without removing it (finding 1). B removes the window: anonymous memory is reaped about 2 s after the kill, by the draft's own evidence. The cost on the measure is smaller than the draft says: on the machines without a swap disk, the killing run records only "killed | killed", so B can replace fio for that one run and keep fio and its history for every run that measures a wait. It matches how nixpkgs tests out-of-memory. It also makes the kernel-log check of finding 4 pass, a check A can never pass. B wins if collateral kills are counted as failures, which principle 11 suggests they are. D wins on the same argument when the "killed | killed" row is judged not worth its risk.
- **What I tried to break and could not:**
  - The kills of the red run and their times are as the timeline says (reproduced with oom.py).
  - The VM derivation `mr20ixfj` is the same in the red run and the 10 green runs since 50144902879: it is not #122 (reproduced).
  - `542a456` holds only docs and the home tests. The release d3c1e81 came out at 01:04:38Z (`git diff --stat`, `gh release list`).
  - SEV 2 at the normal level is right.
  - The oom_reaper frees nothing of the tmpfs (`shmem-rss 0`), and the tmpfs goes only with the unit's processes: this agrees with the logs, and the 108.46 s line confirms it.
  - The panic text and lines in `oom_kill.c:1172-1181` are right.
  - The nix-unit run with the fix gives 3/3 (reproduced: `nix-unit … git+file://…/scratch?dir=monados#lib.tests.memory` → "3/3 successful").
  - Fix A is a two-way door limited to the memory benchmark: `flake-modules/benchmarks.nix:22` is the only importer.

Sources: Linux v6.18.68 `mm/swapfile.c` and systemd v262.2 `src/run/run.c`, read with `gh api` on 2026-12-19. One WebSearch found no upstream report of `swap_table_alloc` failing under OOM, so no upstream fix is known to me (results: [Bug 208085](https://bugzilla.kernel.org/show_bug.cgi?id=208085), [zram __GFP_NOMEMALLOC thread](https://lore.kernel.org/all/20220616182227.c3a06b11a90657120585216b@linux-foundation.org/T/)).
```

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, blocking: A dropped, D chosen by the user | rerun: the list of tasks at 54.2 s has 8 killable processes besides fio and `backdoor`, against 9 kills after fio; `src/run/run.c:1596-1601` of systemd v262.2, fetched again: with `--wait`, `bus_connect_transport`, the bus of `dbus-broker` | `bar:` the line "The fix is replayed on the evidence of the failing run…", proposed and written in `.claude/skills/sre-indaga/SKILL.md` on the user's yes |
| 2 | Accepted, important: the hypothesis is step 5 of the chain, with its test, and option F | rerun: `storm.py` on the 21 logs, 7 slow exits all with a storm, 14 fast with none; `mm/swapfile.c:437-447`, `:505`, `:521` of v6.18.68, fetched again; the trace at log lines 7674-7700 | `held:` `.claude/skills/sre-indaga/SKILL.md` ("Hypotheses are tested", "fix upstream") |
| 3 | Accepted, important: steps 2 and 6, Detection, NixOS/nixpkgs#604564 | rerun: `test-instrumentation.nix:205-208`, `machine/__init__.py:1205-1219`, `:1256-1276` of the pinned nixpkgs and of master `14ceea29e51d` | `work:` the reason of nixpkgs for its panic, and where the driver's timeout runs, were read only after the critic |
| 4 | Accepted, important: the regression test is the check of the kernel log; the word-for-word unit test dropped with A | rerun: `all.py` on the 21 logs, other kills in 4 runs; `claude_docs/code/tests.md` "Unit tests" | `held:` `.claude/skills/sre-indaga/SKILL.md` ("Reproduce at the lowest level") and `claude_docs/code/tests.md` |
| 5 | Accepted, important: the risk left with A; the risks of D carry their proof | rerun: `panic=1` (`test-instrumentation.nix:216`), `-no-reboot` (`machine/__init__.py:311-312`), the read that returns "" at end of file (`:1210-1213`) | `held:` `claude_docs/README.md`, "An argued choice" |
| 6 | Accepted, important: options E and F added; the cost of B and D is one row "killed \| killed" | rerun: `docs/benchmarks/memory.md`, table "Without a swap disk" | `held:` `.claude/skills/sre-indaga/SKILL.md` ("every real option") |
| 7 | Accepted, minor: the 21st log fetched with `gh api --allow-escape-sequences repos/andreaaazo/monad/actions/jobs/155694539311/logs`; with it, 18 of 21 exits within 3.3 s | rerun: `oom.py` and `storm.py` on the 21 logs | |
| 8 | Accepted, minor: step 5 and the timeline cite the line at 108.46 s, and call 54.7 s an upper bound | rerun: no line of `systemd[1]` from 54.3 s to 106.7 s in the red log | |

### Rebuttal

None: no finding was rejected.

## Sources

Read on 2026-12-19, with `gh` 2.107.0, Nix 2.34.3 and Python 3.14.4 of the machine:

- GitHub, `andreaaazo/monad`: runs 50416518302, 50418113998, 50422299203, 50459174391
  and the 23 runs of monadOS (`gh run list`, `gh run view`); the 21 logs of the memory
  benchmark (`gh run view --job --log`, and `gh api …/actions/jobs/155694539311/logs`
  for the run in progress); issue #125, pull requests #122 and #79, the releases.
- The repository at `0571be4`: `modules/memory/benchmark/machines.nix`, `measures.py`,
  `modules/memory/tests.nix`, `flake-modules/benchmarks.nix`, `tests/default.nix`,
  `docs/benchmarks/memory.md`, and the docs of `claude_docs/` named above; `git diff
  --stat` of `d3c1e81..542a456` and `542a456..0732893`.
- nixpkgs `23bf3288d87fd6d46b0f2ef6e7050b770839f5d6`, the pinned one, at
  `/nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source`:
  `nixos/modules/testing/test-instrumentation.nix`,
  `nixos/lib/test-driver/src/test_driver/machine/__init__.py`, `nixos/tests/earlyoom.nix`,
  `systemd-oomd.nix`, `nohang.nix`, `swapspace.nix`. nixpkgs master
  `14ceea29e51d0a93c8c4fd332d21da99e42c74e8` (2026-12-19T07:43Z), the driver, with
  `gh api`; its issue templates; two searches of its issues, none found.
- Linux v6.18.68, `gregkh/linux`, with `gh api`: `mm/oom_kill.c`, `kernel/fork.c`,
  `mm/swapfile.c`. The patches that nixpkgs adds to that kernel were not read.
- systemd v262.2, with `gh api`: `man/systemd.exec.xml`, `src/run/run.c`.
- In a scratch clone of `0571be4`: `nix eval` of the four nodes of
  `packages.x86_64-linux.benchmark-memory`; nix-unit 2.35.1 of the pinned nixpkgs;
  nixfmt 1.5.0, statix `b4964d9`, deadnix 1.3.1 of the mise of `tools/checks`;
  `scripts/flake/check`. They checked option A, which was dropped.
- Not verified: why fio exits slowly (no stack in the window); that anonymous memory
  swapped to zram is freed by the oom_reaper (read, not tried); the reproducer of
  NixOS/nixpkgs#604564 (not run: a virtual machine); that no other process would be
  killed without the dropped run, inferred from the order of the kills.
