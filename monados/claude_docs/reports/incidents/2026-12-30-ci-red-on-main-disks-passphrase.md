<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Incident CI red on main, no passphrase opens a workstation, 2026-12-30

- Skill: /sre-indaga
- Commit: `9efd5bb1`, red; read at `7b450f42`.
- Severity: SEV 2: `Gate` red on `main`, issues #486 and #487; no system was hurt.

## Summary

- `disks` typed the right passphrase 22 times with no keyboard: Linux had refused it.
- Root cause: the test types from the power on, not once asked. Who waits for the question gets in.
- The cure waits for the user's yes.

## Impact

CI of `9efd5bb1`, a page of a benchmark.

## Way back

None needed: `stable` is on `9a113e2f`.

## Timeline

UTC (git, `gh`).

- 2026-12-27 00:12: `dfdf49b9` drops the wait for the question.
- 2026-12-30 12:40: `disks` green on `4557a01f`.
- 12:57: red on `9efd5bb1` (job 163276900051). 13:16: #486 and #487.

## Root cause

1. No key arrives: the third start says `i8042: No controller found` (log, line 7827); the two before found the keyboard
   (verified).
2. Linux says it only when a PS/2 keyboard still has a byte after the 16 read as its driver loads, and does not load it
   again (`i8042_flush`, `i8042_init`, 6.18.71; the same in 6.18.68 and master).
3. It refused 0.1 s after an attempt began (log).
4. Keys pressed all the while: on the machine of the test, 2 starts of 3 refused, neither opened; on a bench with
   6.18.71, 26 of 30, none heard after (reproduced).
5. **Inferred**: whence those bytes. QEMU holds 16, so a key came during the read. An attempt is 12, or 18 when SeaBIOS
   left the keyboard, after a whole attempt before it (`ps2_keyboard_setup`): 1 local start of 4. Two attempts were then
   refused 4 times of 153, else 0 of 157 (bench).
6. Until `dfdf49b9` the step waited for the question and typed once.

- Trigger: the driver loaded during an attempt. Cause: 6. Not #335: Plymouth, systemd and QEMU did not change.
- The skill: `/implementa`, whose bar has the line on timing.

Who is touched:

- `installer-workstation`, `cloud-uefi` and `test:host` type blind too (inferred); the tests of a server's disks wait.
- A person who types many keys before the question might lose a PS/2 keyboard, not a USB one, until a restart, server
  too: **not tried on a real PC**.

## Detection

#487, 19 minutes later. A unit test should have.

## Fix

The permissions refused a change to the three waits that try again: it waits for the user's yes (the manager session).
Drivers, by weight: 1, the passphrase always arrives; 2, types as a person; 3, a unit test sees it; 4, small.

| Option | 1 | 2 | 3 | 4 |
| --- | --- | --- | --- | --- |
| **A** wait for the question first | 3 of 3 (machine), 300 of 300 (bench) | yes | yes | four files |
| B `virtio_input` in the test's initrd | 16 of 16 (bench) | no | no | one |
| C QEMU's `kbd-throttle` | 0 of 56 (bench) | no | no | one |
| D a USB keyboard | 2 of 3 (machine): a key stuck | no | no | one |
| E nothing | by chance | no | no | none |

- A loses on 4. The runner-up, B, opens with PS/2 refused, but types blind.
- The 300 loads, one attempt each, prove A: unforced, today's test was not refused in 4 starts.
- With no such limit A still wins: no loop at all loses on 1, as the keyboard may come after the question (not tried).
- Searched: no parameter of `i8042` skips the check. Replayed: the red start asks after the driver. Door: two-way.

| Risk | Proof |
| --- | --- |
| The kernel cuts the question | `asks` reads past it; the unit test |
| The question comes before the keyboard | the loop types again |

Confirmation: the unit test.

Actions:

1. Apply `source/2026-12-30-ci-red-on-main-disks-passphrase/cure.patch`.

To decide:

- Action 1 **waits for the user's yes**, recommended.
- The other three tests: an open point; no line in a skill (the manager session, for the user).

## Regression test

Unit, `test_machines.py`: nothing is typed before the question, whole or cut, or if it never comes. Red on `main`, green
with the cure. Left to CI: `disks`, and the tests that use `asks`.

## Lessons

- Badly: trying again hid a machine that heard nothing.

## Independent critique

- Level: full, because the fix touches `modules/disks/`, a critical part.
- Critic: `.claude/agents/critic.md`.
- Count: 5 findings: 5 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 158514 tokens, 3 minutes.
- The brief calls the three waits a constraint of the user: wrong, the user never said so ("Fix").

### Brief

You are given the draft of a postmortem of the project monados, a NixOS flake, and the cure it proposes. Work from `<repo>/monados`, a git worktree; change nothing in it. The work: `claude_docs/reports/incidents/2026-12-30-ci-red-on-main-disks-passphrase.md` (its section "Independent critique" is PENDING: it is yours), the files beside it in `claude_docs/reports/incidents/source/2026-12-30-ci-red-on-main-disks-passphrase/` (`cure.patch`, not applied; `trial.patch`, the trials with their results; `comment.md`, a comment for a GitHub issue), and `git diff` of `claude_docs/` there.

Read first, whole: `CLAUDE.md`; `claude_docs/principles.md`; `.claude/skills/revisiona/checklist.md`, its "Scale of gravity" and "Tests"; `claude_docs/sources.md`; "Reports", "Limits" and "An argued choice" of `claude_docs/README.md`; "Role and bar", "Phase 4" and "Report" of `.claude/skills/sre-indaga/SKILL.md`; `claude_docs/code/tests/vm.md`; `claude_docs/code/modules/disks/workstation.md`; `modules/disks/vm-test/machines.py` and `machines.nix`.

What was asked: the test `disks` was red on `main` at `9efd5bb1` with "no passphrase opens the system" (run 52753073065, job 163276900051). Is it the test that types too early or in the wrong place, or the product, that is a person before a PC that no longer takes the right passphrase? If it is Plymouth or the forwarding of the question, say so with the source and its version. Say who is touched, workstation or server. A constraint of the user: the three loops that try the passphrase again (`ATTEMPTS`, `ATTEMPT` in `modules/disks/vm-test/machines.py`, `unlock` in `installer/vm-test/steps.py`, `log_in` in `core/vm-test/steps.py`) stay as they are without the user's yes; the report must bring the change to the user, not make it.

The evidence is in `<scratch>/critic/`: `disks.log`, the log of the red job; `logs/`, the consoles of the trials on the machine of the test (`asis`, `forced`, `forced-usb`, `asked`, `cured`, `install`) and `asis.trace`, the trace of QEMU of the last start of `asis`; `sources/`, `i8042.c` of Linux 6.18.71 and of master, QEMU 11.1.2 and master, `ps2port.c` of SeaBIOS 1.17.0; `trial/`, the scripts of the trials and `results.txt`.

Questions: Find what is wrong. Each finding with evidence anyone can rerun. In particular: is the cause that the postmortem names the root, or a symptom? Does each claim marked verified, reproduced or inferred hold in those files, with the right mark? Do the numbers of `results.txt` match the logs that are there, and do the words of the report match the numbers? Replay the red start with the cure, line by line: would it end green, and what could make the cured step red by itself? Does the new unit test fail for the reason it names, and what does it not see? Is the choice between the options right on the drivers as written? Do the docs say what is true today, with the cure not applied? Does `comment.md` name anything of `claude_docs/`, or say more than was proved?

Python with `-I` when it reads the logs. Start no virtual machine, no build and no long test, nothing over two minutes: other sessions queue for them. For a trial of the unit test make your own copy under `<scratch>/critic/own/`; `ls -d /nix/store/*-python3-3.14.*/bin/python3` gives a Python that reads the steps. No `WebFetch`. The line of internet of this PC is slow: read what is on the disk. Delete nothing that you did not make.

Write `### Reply`, number your findings, and count them on a line `- Count:`. Reply in English, in at most 400 words, in the shape your definition gives, minor findings dropped first.

### Reply

- Given: the draft, both patches, the comment, the docs diff, logs and sources. Not given: the `boot-halves` log, the raw bench logs, `sources/driver/` (empty). No author's verdict to ignore. This reply runs past 400 words, to keep every important finding.
- Tools: Read, Bash, WebSearch (unused), SubagentHandback.
- Count: 5 (4 important, 1 minor); 2 more minor dropped.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | "The tests of the servers wait" is false, so the reach is understated and the open point in `tests/vm.md` omits the cloud test. | important | `installer/vm-test/cloud.py`, `unlock`: sleeps 10 s, then types, 12 times. `core/vm-test/steps.py`: `stay_locked` types `wrong` for 180 s across a restart, and `unlock` types whenever `host.asks`. | verified | A wait for the question in those steps |
| 2 | A's "8 of 8" does not show that the cure works: the uncured control was never refused either. `comment.md` sets 8 of 8 against starts with forced keys. `results.txt` omits that `asis` opened 3 of 4 (the fourth was cut while opening). | important | `logs/asis.txt`: `TOTAL asis: 4 starts, refused 0, opened 3` | verified | An uncured, unforced series that is refused |
| 3 | The cure waits once, on a raw line, though `tests/vm.md` says the kernel cuts sentences. A cut line reds `main` after 2 minutes with no retry. The same folder's `steps.py` already has `CUT` and `asks` for this; the report does not name them. The 1.5% and "2814 lines" carry no command. | important | `cure.patch`, `ASKED`; `modules/disks/vm-test/steps.py`, `CUT`, `QUERY`, `asks` | verified; the red inferred | A unit test with a cut `QUESTION` that passes |
| 4 | `comment.md` says more than was proved. "The product is right" hides the report's own untried risk of a person losing a PS/2 keyboard. "The queue can hold more than that" is false: QEMU stops keys at 16, so a 17th byte must arrive while Linux drains. Root cause 2 and `tests/vm.md` repeat "more than 16 waiting". | important | QEMU 11.1.2 `ps2.c`, `PS2_QUEUE_SIZE 16`, `ps2_queue`; `i8042.c`, `i8042_flush` | verified | A key path that queues past 16 |
| 5 | "The passphrase always arrives" is unproved for the first attempt: all 8 starts opened only after a second or third was sent. Nothing shown makes the question wait for `i8042`; it waits for the disk, whose driver loads about 10 to 45 ms later. The risk table omits both, and the unit test cannot see them. | minor | `logs/asked.txt`, `logs/cured.txt`: `sending keys`, `i8042: PNP`, `virtio_blk virtio2` | verified; the missing order inferred | One attempt that opens alone; a unit ordering |

- Runner-up: B keeps the keyboard heard even when PS/2 is refused (16 of 16, bench), whatever the order of the drivers. It needs no console line, so finding 3 disappears, and one line each could cover the other blind tests. It loses on typing as a person does, and has no trial on the real machine.

- Right as it is:
  - Root, not symptom: line 7827 has one source, `i8042_controller_check`. Blind typing is the root; the link to the red run's bytes is rightly marked inferred.
  - Replay: the question (line 7900) follows the refusal point (7827). With nothing typed before, the driver finds an empty queue, so that start should end green, unless the line is cut.
  - "0.1 s after an attempt began" holds, once the offset between the journal and kernel clocks is allowed for.
  - `forced`: 2 of 3 refused is right. The script's own total says 1, but the console shows two refusals.
  - The other bench and machine numbers in the report match `results.txt`; the bench ones I could not check against logs.
  - Unit test, rerun in my copy: 2 failures without the cure, each for its named reason; 2 passes with it.
  - `dfdf49b9` did replace the wait for the question with the loop.
  - The three loops are untouched, and the change is left to the user.
  - Apart from findings 1 and 4, the docs describe today's uncured state.
  - `comment.md` names nothing of `claude_docs/`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: the report and the open point of `tests/vm.md` name `cloud-uefi`. | `unlock` of `cloud.py`: `send_chars` after `time.sleep`, read again. | `work:` which tests type before the question. |
| 2 | Accepted: the proof is now the 300 loads with one attempt each; the control is named, in the report and in `results.txt`. | `worst.py`, `sweep.py`, `fine.py`: 53, 90 and 157 loads, none refused. | `held:` "a control trial runs the very command that failed" of `.claude/skills/sre-indaga/SKILL.md`. |
| 3 | Accepted: the cure now waits by `asks`, which reads past a cut and names what is missing. My count was wrong too, and left the report. | The unit test with a cut question: green with it, red with `CUT` empty. On the machine, 3 starts of 3. | `held:` `claude_docs/code/tests/vm.md`, "only `hear` of `boot` and `asks` of `disks` read past them". |
| 4 | Accepted: `comment.md`, cause 2 and `tests/vm.md` say it as `i8042_flush` does, and the comment names the untried PC. | `ps2_queue` returns once 16 wait. | `held:` "how sure it is: verified, reproduced or inferred" of `.claude/skills/sre-indaga/SKILL.md`. |
| 5 | Accepted for the order: a row of the risks. The first attempt is heard: cryptsetup has the passphrase 8.0 to 8.4 s after Plymouth starts, the wait of `claude_docs/code/modules/boot.md`, as in the red run. | `Started Show Plymouth Boot Screen` and `Set cipher` of each start. | none: minor. |

### Rebuttal

None: no blocking finding, none rejected.

## Sources

- The log of the job. Linux 6.18.71, 6.18.68, master: `i8042.c`. QEMU 11.1.2: `ps2.c`, `pckbd.c`, `input.c`, `hid.c`.
  SeaBIOS 1.17.0: `ps2port.c`.
- `nixos-test-driver`; Plymouth 26.134.222, its units; `trial.patch`, the machine at `00bdbedb`.
- Not verified: a real PS/2 keyboard, the other three tests.
