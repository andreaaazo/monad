<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0019. The memory benchmark runs data that do not shrink only with a swap disk, and fails when the kernel kills anything but its program

- Status: Accepted
- Date: 2026-12-19
- Area: `modules/memory`
- Decided by: user

## Context

On 2026-12-19 the memory benchmark hung until its global timeout on run 50416518302, and
`monadOS Gate` went red on `main` (#125). On the machine without a swap disk and with the
slice, the program with data that do not shrink fills the RAM through a tmpfs that zram
holds. The kernel kills the program, but the tmpfs is freed only when the program exits,
up to 55 seconds later. Meanwhile the kernel killed other processes, among them the shell
of the test driver. In the 21 runs of monadOS up to 2026-12-19, other processes were
killed in 4, always after that run. The analysis:
`claude_docs/reports/incidents/2026-12-19-monados-red-on-main-memory-benchmark.md`. The
user chose "Togli il run + controllo (Consigliata)" on 2026-12-19.

## Drivers

1. The kernel kills nothing but the program, so the driver keeps its shell. From
   principle 11: a failure says what failed, not a timeout 20 minutes later. nixpkgs
   sets `vm.panic_on_oom = 2` for the same reason
   (`nixos/modules/testing/test-instrumentation.nix:205-208`).
2. Every measure that can move stays comparable with its history
   (`claude_docs/code/benchmarks.md`).
3. Essential only, from principle 10.
4. The native mechanism first, from principle 8.

## Options

| Option | 1. Only the program is killed | 2. Measures that can move | 3. Essential | 4. Native |
| --- | --- | --- | --- | --- |
| Status quo | no: other processes killed in 4 of 21 runs, the shell in 1 (the 21 job logs; verified) | kept | yes | - |
| A. `OOMScoreAdjust=-1000` on `backdoor.service` | no: it spares the shell only. In the red run the kernel killed 9 processes after the program, and only 8 others could be killed, `dbus-broker` among them, which `systemd-run --wait` needs (`src/run/run.c:1596-1601` of systemd v262.2); with none left the kernel panics (`mm/oom_kill.c:1172-1181` of Linux 6.18.68). Inferred | kept | one line | yes |
| B. A program with anonymous memory for that one run, which the kernel takes back 2 seconds after the kill (`mm/oom_kill.c:549`, `:700-709`) | yes, by the source; not tried | kept: the row is "killed \| killed" either way | a new program, or one of ours | yes |
| C. A memory limit on the unit of the program | yes | no: the limit, not the machine, decides the kill | two values to choose | yes |
| D. Drop the run with data that do not shrink on the machines without a swap disk, and fail when the kernel kills anything but the program | yes: no other process was ever killed in the 21 runs without that run; the program of the machine without the slice is killed 42 times, never another process (verified) | kept: that row is "killed \| killed" in all 21 runs, since 2560 MiB that do not shrink cannot fit in 2 GiB of RAM | one run less, one check | yes |
| E. A user-space OOM killer on the unit of the program, as `systemd-oomd` | yes | no: it kills under pressure, so it may kill the program with data that shrink, which runs today | a policy and its limits | yes |
| F. A fix in the kernel for the slow exit | not known: that each slow exit comes with failed allocations of the swap table (`mm/swapfile.c:505`, `:521`) is a correlation, not proven | kept | - | - |

## Decision

- Chosen: D.
- Why it wins: it alone wins on drivers 1, 2 and 3 together. It takes away the only run
  that left the memory full while the program exited, and checks that only the program
  is killed. It loses one row whose value cannot move: "killed | killed".
- Details: `claude_docs/code/modules/memory.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1 | a red in 1 of 21 runs, other kills in 4 | never |
| A | 1 | the red run replayed with it: `dbus-broker` killed or a panic | the kernel freed the memory of the program at the kill |
| B | 3 | a new program for a row that cannot move | that row could move |
| C | 2 | the kill set by a limit | the benchmark measured a program under a limit |
| E | 2 | the kill set by pressure | the same |
| F | 1, not known | no stack of the program in the window | the cause were proven and fixed upstream |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The machine without the slice still kills its program twice per run, so the same window can open there | there is no swap there, so the kernel has nothing to move to zram, and the program is freed at once | 42 kills in 21 runs, never another process; the check fails the benchmark if one is |
| The program with data that shrink is killed one day on the machine with the slice | the benchmark already fails then ("the program is killed again without a swap disk", `measures.py`) | that assertion, and the check |
| The shell of the driver is still killed | ADR 0020 bounds the wait | the job fails at that timeout, with the name of the command |

## Confirmation

- The check fails the benchmark when the kernel log names a killed process outside the
  unit of the program, and when the program was killed and the log does not name it; the
  run that would have shown it red, and the three before it, are in the report. Its rule
  has 8 unit tests, `modules/memory/benchmark/test_measures.py`, run by `test:unit`.

## Critique

- `claude_docs/reports/incidents/2026-12-19-monados-red-on-main-memory-benchmark.md`,
  "Independent critique". The strongest objection: protecting only the shell (A) would
  not have turned the red run green, since the kernel had to kill 9 processes and only 8
  others could be killed. Accepted, and A was dropped; the critic named D and B as the
  options that remove the window.
- `claude_docs/reports/reviews/2026-12-19-implementation-monados-red-on-main-memory-benchmark.md`,
  "Independent critique". The strongest objection to its code: the check could go blind
  without a sound, if the kernel wrote its line in another form. Accepted: it fails when
  the program was killed and no line names it.

## Consequences

- `docs/benchmarks/memory.md` loses the row "Data that does not shrink" of the table
  without a swap disk, and the history gets an entry, since the list of measures changes.
- That zram does not save a program with data that do not shrink rests on the 21 runs up
  to 2026-12-19, and on the size: 2560 MiB in 2 GiB of RAM.

## Revisit when

- The benchmark adds a machine without a swap disk, or a run whose program the kernel
  kills while its data sit in zram.
