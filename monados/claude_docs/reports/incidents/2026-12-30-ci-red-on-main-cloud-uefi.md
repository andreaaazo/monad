<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Incident CI red on main, cloud-uefi, 2026-12-30

- Skill: /sre-indaga
- Commit: `da1af392`, red; read on `7b450f42`, the same test.
- Severity: SEV 2: `Gate` red on `main`.

## Summary

- `cloud-uefi` stood on an ssh until its 900 seconds. That ssh had ended well, after 0.2.
- It had taken the driver's next command, whose terminal is its input.
- `cloud` cannot hang so: it gives ssh its own input.
- Cure: `ssh -n`, held by a unit test.

## Impact

`da1af392` cannot be released. 1 job in 20 fell.

## Way back

None needed: `00bdbedb` and `4557a01f` are green.

## Timeline

UTC, from git, `gh` and the log.

- 2026-12-27 02:41: `7bec1f71` writes `ssh -n` for `modules/boot`, with no reason.
- 2026-12-30 06:05: `5fb6f037` adds `cloud.py` without it.
- 12:20:24: the last ssh starts; 0.2 seconds later the server reads "disconnected by user", its last word.
- 12:33:11: "timeout reached". 12:34:47: #482.

## Root cause

1. The driver sends a command, reads a newline, sends `echo ${PIPESTATUS[0]}`, reads the status, with no limit on the
   host (`_execute`, pinned nixpkgs).
2. The command has the driver's terminal as its input (`test-instrumentation.nix`).
3. ssh closes its output at the server's end of file, and still reads its input until the session closes (`ssh.c:2220`,
   `:2328-2333`, OpenSSH 10.6p2).
4. `succeed` runs `bash -c`, which becomes ssh: nobody else holds the pipe, so the newline leaves while ssh still reads.
   In `execute`, `timeout` holds it.
5. Root: a command of a test can read the driver's next line. One slice had the cure, no doc the rule.

Trigger: chance, more often with a busy server (trial).

Reproduced with the driver and the ssh of the red run; for the run, inferred.

| `ssh … true`, hung | As today | `ssh -n` |
| --- | --- | --- |
| the two virtual machines, the server busy | 4 of 6 | 0 of 36 |

The lost line sent again, the shell answers 0. Not excluded: a newline lost by the console, a frozen PC.

**A person**: not by this cause: `cloud` gives ssh a pipe that ends, or a file (`internal/command/command.go`). A silent
server stops it after 15 seconds (`packet.c`); one that answers while its command stands still, only Ctrl+C (trial): an
open point of `remote.md`.

The skill: `/implementa`, a row in "Escapes".

## Detection

CI, 14 minutes later.

## Fix

Drivers, by weight: 1, no test hangs so (Deterministic); 2, the supported way (principle 8); 3, Minimal.

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo | no | – | yes |
| **A `ssh -n`, and a unit test** | for ssh (trial) | yes, as nixpkgs' tests | 11 lines |
| B `</dev/null` in the driver | for all (trial) | upstream, or a patch | one word |
| C a limit on its socket (ADR 0020) | no: red sooner | no | yes |

- **A** loses to B on 1: another program that closes its output early is not seen.
- **B**, the runner-up, cures the root: it goes upstream. A patch of ours wins if every test needs it (ADR 0020); three
  slices do.
- Searched: the driver has no option for it, nor on master; nixpkgs' own test has `ssh -n` (`2dd1c084`).
- Replayed: the driver reads that status, then two steps of the green runs: green (inferred).
- Risks: a step that needs its input: `cloud-uefi` and `ssh` on `main` tell. The test does not see an ssh from a printed
  line: `</dev/null` there.
- Two-way door. Confirmation: the unit test.

Actions (1, 2: `source/2026-12-30-ci-red-on-main-cloud-uefi/trial.patch`):

1. `installer/vm-test/cloud.py`: `ssh -n`, and `</dev/null` after the printed command. `modules/ssh/vm-test/steps.py`:
   `ssh -n`, twice.
2. `scripts/test/test_slice.py`: the test below.
3. The user opens the issue, `issue.md` of that folder.

Decided by the manager session, for the user: 1, 2, 3. Left out, as the test holds more, this line of `/implementa`:
"A command that a test hands to the shell of the driver gets no input from it: `ssh -n`, or `</dev/null` for any other
that may read."

## Regression test

Unit: no `vm-test/*.py` writes for the driver an ssh whose first word is not `-n`. Red on `da1af392`, naming both files;
green with action 1; red without each `-n` of `modules/boot`, and on four more forms.

## Lessons

- Badly: nobody wrote why `modules/boot` has it.

## Independent critique

- Level: full, because the fix touches `installer/` and `modules/ssh/`, critical parts; one critic, as the skill says.
- Critic: `.claude/agents/critic.md`.
- Count: 6 findings: 6 accepted, 0 rejected, 0 to decide; half of 5 withdrawn after the rebuttal. Cost: 132039 tokens, 18 minutes.

### Brief

Find what is wrong. Each finding with evidence anyone can rerun. Is the cause named here the root cause, or a symptom?

The work, in the worktree `<repo>/monados` (work from there; change nothing in it; `git diff` shows it all):
- the draft of a postmortem: claude_docs/reports/incidents/2026-12-30-ci-red-on-main-cloud-uefi.md (its section "Independent critique" is PENDING: it is yours);
- the fix it proposes, not applied, and the text of an issue for upstream: trial.patch and issue.md in claude_docs/reports/incidents/source/2026-12-30-ci-red-on-main-cloud-uefi/;
- a fact added to claude_docs/code/tests/vm.md ("The driver and the machines"), and a row changed in claude_docs/skills.md ("Escapes").

What was asked: why the test cloud-uefi stood on its last ssh for 13 minutes on da1af392, and whether the same ssh of the program `cloud` can hang in front of a person, in the middle of an installation.

The evidence, in `<scratch>`: the whole log of the red job is `<scratch>/cloud-uefi.log` (the last ssh is line 7808; the provider's journal follows it); vm/script.py and vm/log.txt (lines RESULT), the trial on the two virtual machines; trial/trial.py, the trials on a pseudo-terminal (modes sure, limit, holds, upstream, and the loop with a busy server), with a.txt, b.txt, c.txt, d.txt beside it; ossh/openssh-10.6p2, the source of ssh; timeout.c, of coreutils 9.12; copy/monados, a scratch copy with the fix applied. The driver of the red run: /nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source/nixos/lib/test-driver/src/test_driver/machine/__init__.py, and nixos/modules/testing/test-instrumentation.nix in the same source.

The bar, read whole before you judge: CLAUDE.md; claude_docs/principles.md; claude_docs/sources.md; claude_docs/critique.md ("The level of a run", "The verdicts"); "Limits", "Reports" and "An argued choice" of claude_docs/README.md; "Scale of gravity" and "Tests" of .claude/skills/revisiona/checklist.md; "Role and bar", "Phase 4" and "Report" of .claude/skills/sre-indaga/SKILL.md; ADR 0020 in claude_docs/decisions/. Then the code: installer/vm-test/cloud.py, modules/ssh/vm-test/steps.py, modules/boot/vm-test/{steps,cloud,wide}.py, scripts/test/test_slice.py, installer/program/internal/remote/*.go, installer/program/internal/command/command.go.

Limits: write nothing in the worktree; a trial goes in a new folder of your own under `<scratch>/critic`. Any trial that may not end starts as `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 nice timeout 60 <command>`, one at a time; no virtual machine, no build, no download, no `task check` or `test:unit` of the whole repo; for Python use /usr/bin/python3 (the one of mise refuses the scratch copy). No WebFetch, no raised privilege, `gh` only to read, delete no file.

Your reply holds 400 words at most: drop the minor findings first, never a blocking or important one.

### Reply

- Given: the draft, patch, issue text, two doc edits, evidence and bar. Not given: the user's answers to "To decide", or saved output of modes `holds` and `sure`, or of `up.py` (I reran all three). This reply runs past 400 words, to keep every important finding.
- Tools: Read, Bash, WebSearch (unused), SubagentHandback. I wrote only in `<scratch>/critic`.

**Root or symptom?** The named root, a command that shares the driver's input, is the root. `ssh -n` cures only its ssh instances; the root stays open until upstream acts.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | Option C, the only cure of the root, is dismissed as "upstream only (ADR 0020)", but that ADR says a patched driver would win if "the change were needed by every test", which this root cause suggests. | important | ADR 0020, "Rejected", last row; its area is `modules/memory` | verified | a reason why this condition is not met |
| 2 | A host-side timeout on the driver's shell, already in the repo, is missing from the options, so the next lost line of any other command again waits for `globalTimeout`; neither report nor issue names the related open NixOS/nixpkgs#604564. | important | `modules/memory/benchmark/measures.py:131`; the report's "Detection" has no action | verified | a driver on which this option loses |
| 3 | The answer on a person is too narrow: `cloud` cannot hang by this cause, but when sshd answers and the remote command stalls, ssh waits with no limit, and the report names only the silent server. | important | `cmd/cloud/main.go:89` sets no deadline, `remote/machine.go:63` adds none; ssh with `cloud`'s keepalive options and a remote `sleep 45` was still waiting at 35 s (`critic/trial/alive.py`) | reproduced with ssh, inferred for `cloud` | a deadline around `look` and `send` |
| 4 | The regression test does not assert what the report says: five unsafe forms stay green, and a correct `ssh -F none -n` goes red. | important | Patched copy, `python3 -m unittest test_slice`: OK without the new `</dev/null` (the report admits printed lines), and with `"ssh -F…"` not an f-string, `f"ssh root@…"`, `; ssh -F`, `SSH + f"…"` | reproduced | those mutants going red |
| 5 | The choices are "Decided by the manager session, for the user", and the escape gets "no line" with no wording shown, while the bar asks for a worded proposal and the user's choice. | important | report, end of "Fix"; `sre-indaga/SKILL.md`, "Report"; `CLAUDE.md`, last bullet | verified on the text | the user's recorded delegation or answer |
| 6 | The trigger, "slow to close", has no support in the red log: the failing session lasted 51 ms from opening to disconnect, against 54 ms or more for the other root sessions I compared. | minor | log lines 7814 and 7817, against 6070 and 6073 | verified; the closing window itself is not logged | a trace of that window |

Three minor findings dropped.

- Runner-up: C is one redirect in one place. It covers every program and every way to write ssh, needs no regex, and returned 0 where today's driver hangs (`up.py`, rerun). Its cost is a nixpkgs patch to carry until upstream merges.
- Right as it is:
  - The mechanism: ssh alone hung 2 of 2, with bash kept beside it 0 of 3; `-n`, `</dev/null` and `timeout` each 0 of 3.
  - The failing run stays marked inferred, as the bar asks.
  - The patch applies; its test is red without `-n` in `cloud.py` and in each of the three `modules/boot` files.
  - `00bdbedb`: `cloud-uefi` green at 12:35:16, `Gate` green.
  - The other `vm-test` ssh calls I found have `-n` or a pipe.
- Not checked: "1 job in 20", since GitHub calls failed during my count.

### Verdicts

The reply's option C is B above.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: the condition is written, and why it is not met | `grep` of `vm-test/*.py`: only `cloud.py` and the steps of `modules/boot` and `modules/ssh` give the driver an ssh | held: `claude_docs/README.md`, "what would make it win" |
| 2 | Accepted: it is option C, and the issue names #604564 | ADR 0020: it ends the wait, and the job is still red | held: `claude_docs/README.md`, "each other one, the driver it loses on" |
| 3 | Accepted: said, and an open point of `remote.md` | `alive.py` rerun: still waiting after 35 s | work: a limit of `cloud`, beside this cause |
| 4 | Accepted: the rule is wider, `-n` always first | rerun: `"ssh -F…"`, `f"ssh root@…"`, `; ssh -F`, `&& ssh -F` red; a piped ssh and `ssh -n` green; `SSH + f"…"` still unseen, as no file writes it | held: `.claude/skills/sre-indaga/SKILL.md`, "what it asserts, and its proof" |
| 5a | Accepted: the line is written word for word | end of "Fix" | held: `claude_docs/skills/learning.md`, "The proposal" |
| 5b | Rejected: the choices are the user's, by delegation | the request of this run: "le risposte registrale come decise dalla sessione manager su delega dell'utente" | – |
| 6 | Accepted: the trigger is chance | rerun on the log: 51 ms, and 54 to 9469 for the others | – |

### Rebuttal

Sent: the changes, and the counter-evidence of 5b. Answer:

> Finding 5, delegation half: withdrawn. ADRs 0084 and 0085 on `main` record "Decided by: the manager session, on the user's delegation", quoting the user ("fai valutare e decidi tu"), so the form is established. The `/implementa` line is now in the report, word for word. I did not see this run's request or its "1a 2a 3a" answer myself.

## Sources

- Job 163243703983 of run 52741623914, its whole log; the jobs of the 91 runs of the day.
- nixpkgs `23bf3288` (red), `c4761e97` (today), `d6788d86` (master); OpenSSH 10.6p2; read on 2026-12-30.
- Tools: `gh`, the driver and machines of the Nix store.
