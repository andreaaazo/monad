<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Incident CI red on main, update-shut-out cuts the wrong card, 2026-12-26

- Skill: /sre-indaga
- Commit: `bfc65e43` and `c07096a6`, the red runs; read at `ae5ccf2a`.
- Severity: SEV 2: `Gate` of CI red on `main` twice, #435. No machine at risk.

## Summary

- Nobody entered who should not. The test cuts a server off the network to keep its owner out; it cut the wrong
  card.
- Root cause: with #428 a server finds its cards in an order left to chance, and the test names one by it, `eth1`.
- Red in 2 of 7 runs with #428, in none of 21 before. The fix waits.

## Impact

About one merge in three red; `stable` takes only a green one.

## Way back

None needed.

## Timeline

UTC (`gh`): 17:36, #428 merged. 17:44:55, run 51983605150 red. 18:12:26, #435. 18:18:58, run 51987705960 red.

## Can a password open a real server when it should not?

Not by this fault. Job 160726041817, the clock of `monados`:

| Second | Line |
| --- | --- |
| 4.75 | `eth0: Failed to rename network interface 2 from 'eth0' to 'eth1': File exists` |
| 18.63 | `eth1` takes 10.0.2.15, of QEMU; at 18.65 `eth0` 192.0.2.84, of the client's network |
| 124.51 | `eth1: Link DOWN` |
| 125.91 | the client enters from 192.0.2.1 |

- The version on trial, `cable`, takes only the network away: `alice` stays in `wheel`, so `sudo` was right. Only
  green runs reached the versions with another key or no `sudo`.
- Refuted: a look too early (1.4 s after the cut); a card back up (no `Link UP`).
- No real machine trusts the name of a card (the three hosts, evaluated; `installer/`).
- Known apart (`confirm.md`), and no password opens: an open connection outlives its key; any new session keeps a
  version whose `sudo` is broken, which `925afc86` cures.

## Root cause

1. `cable` cuts `eth1` (`shut-out.nix:31`), which was the card of QEMU.
2. The framework names the client's card `eth1`, by its MAC address; the other had that name already.
3. The client's card was found first, though second on the bus: `module.async_probe=1`, of #428, starts each device
   in its own thread (`dd.c`, `__driver_attach`).
4. Root: a name given by an order nothing guarantees. #431 cured the disks of the tests, not the cards.

- Seen in both logs; the effect of `async_probe` is reproduced: two virtio cards on the pinned kernel swap in 99
  loads of 200, never without it.
- No other of the 25 tests and 6 benchmarks is reached.
- The skill: `/implementa`, #428. Proposed for "Write and prove", waits for the yes of the user: "A change that
  leaves an order to chance, as that of the disks or of the network cards: each name given by an order is
  searched, in the code and in every test, for each kind of device."

## Detection

The alert, after 27 minutes: it waited for Checks, stopped at 30. Why is not known.

## Fix

Drivers: 1, the client's card is cut at every start (5); 2, the mechanism of the framework (8).

| Option | 1 | 2 |
| --- | --- | --- |
| Status quo | 2 of 7 red | |
| No `module.async_probe=1` | yes (trial) | yes, against ADR 0133 |
| A script finds the card of 192.0.2.0/24 | yes (inferred) | no |
| **A name of its own, `cable`** | yes (trial) | yes |

- **Chosen**: the last, by `virtualisation.interfaces` of nixpkgs. In 94 swaps `eth1` was refused 94 times, `cable`
  never. It loses on none.
- **Runner-up**: the script: it asks what the test means.
- **Risk**: no such card: action 2 stops, `Device "cable" does not exist` (trial).
- **Confirmation**: action 3; ten green runs in CI. **Door**: two-way.
- **Replayed**: `cable` goes down at 124.51: the test is green (inferred), `Gate` still red by Checks.

Actions, in `source/2026-12-26-ci-red-on-main-update-shut-out/cure.patch`:

1. `shut-out.nix`: the card is `cable`, cut by that name.
2. `steps.py`: `cable` must hold the server's address; a client that enters fails with "cable shuts nobody out as it
   should".
3. `tests/nodes.nix`: no server of a test names a card by order.

Decided by the manager session, for the user: all three. The branch `join-waits-for-a-trial` (`84aebdec`) keeps
the fault, and a swap there ends in a bare timeout: it must take action 2.

## Regression test

Unit, `testNoServerOfATestNamesACardByItsOrder`: always red on `ae5ccf2a`, green with the fix (scratch copy).

## Lessons

A green test prints no journal, so no order of cards.

## Independent critique

- Level: full, because the fix touches `modules/boot/`, a critical part; with one critic, as the skill says.
- Critic: `.claude/agents/critic.md`.
- Count: 7 findings: 6 accepted, 1 rejected, 0 to decide; 1 withdrawn after the rebuttal. Cost: 121000 tokens, 3 minutes.

### Brief

Find what is wrong. Each finding with evidence anyone can rerun. Is the cause named here the root cause, or a symptom?

The work, in the worktree /home/andreaaazo/Dev/monad/.claude/worktrees/update-shut-out-red-on-main (commit ae5ccf2a plus uncommitted files; run your commands from its folder monados/):

- the draft of a postmortem: claude_docs/reports/incidents/2026-12-26-ci-red-on-main-update-shut-out.md (its section "Independent critique" is yours, and not there yet);
- the fix it proposes, not applied: claude_docs/reports/incidents/source/2026-12-26-ci-red-on-main-update-shut-out/cure.patch;
- two lines of docs: `git diff` (claude_docs/code/modules/disks/mute.md, claude_docs/skills.md).

What was asked, by the owner's delegate: (1) first, with evidence: does the test only look at the wrong moment, or is there a moment when, on a real server, a password opens what it should not? (2) what changes between the red run and the green ones; (3) does the branch join-waits-for-a-trial (commits 925afc86 and 84aebdec, readable with `git show` from this worktree) cure this fault, leave it, or make it worse; (4) does any code of a real machine, in modules/ or installer/, trust the name of a network card, and how many other tests have the same fault; (5) why Checks of the same run was red, or "not known"; (6) the fix chooses the card by something that does not change, and the test stops with a clear message when it does not find the right one. The report must be short.

The raw evidence, to read and not to change, in /home/andreaaazo/.claude/jobs/41549d47/tmp:

- logs/red.txt and logs/red2.txt, the whole logs of the two red jobs (160726041817 and 160739295401); logs/g-*.txt, those of 25 green jobs; logs/jobs.tsv, every job of the test;
- cards.nix, real.nix, bench.nix: evaluations of the test machines, the hosts and the benchmarks; reg.nix with copy2/: the regression test on a scratch copy with the fix;
- cards/initrd.nix, cards/rename.nix, cards/run.sh: the minimal machine; cards/out-0.txt, out-1.txt, out-rename.txt: what it printed;
- src/: the kernel sources read.

The pinned nixpkgs: /nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source. CI: `gh` in read only.

The bar, read whole before you judge: CLAUDE.md; claude_docs/principles.md; claude_docs/critique.md ("The level of a run", "The verdicts"); "Limits", "Reports" and "An argued choice" of claude_docs/README.md; "Role and bar", "Phase 4" and "Report" of .claude/skills/sre-indaga/SKILL.md; claude_docs/code/modules/boot/confirm.md; claude_docs/code/modules/disks/mute.md; the ADRs 0078, 0096 and 0133 in claude_docs/decisions/.

Limits: change nothing in the worktree or in those folders; a trial goes in a new folder of your own under /home/andreaaazo/.claude/jobs/41549d47/tmp/critic. Start no virtual machine and no long test, never evaluate the whole flake (nix flake check, task check, test:unit): the PC is shared. A single small nix eval is fine, under `systemd-run --user --scope -q -p MemoryMax=8G -p MemorySwapMax=0 timeout 120`. Run git only in this worktree. No WebFetch, no raised privilege, no message to other sessions. Do not delete files.

Your reply holds 400 words at most: drop the minor findings first, never a blocking or important one. Number each finding, give its gravity (blocking, important, minor), its evidence and what would fix it.

### Reply

- Given: the draft, `cure.patch`, two doc lines, raw logs and trials. Not given: the whole test run with the fix.
- Tools: Read, Bash, WebSearch, SubagentHandback.

The cause is the root, not a symptom: `async_probe` is the trigger, and a name taken from the kernel's own `ethN` is the cause.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | "Why is not known" ignores a strong lead: Checks hung for lack of memory, cured by #433. Fix: write "most likely memory (inferred)" and link that report. | important | `2026-12-26-checks-hang-out-of-memory.md`: 16.6 GB on a 16 GB runner; `bfc65e43` precedes #433; on `c07096a6` Checks passed | inferred for this run | a log with another cause |
| 2 | Run 51983605150 had two causes: with this fix its Gate stays red. "Replayed: green" holds for the test alone. Fix: say so in Severity and Replayed. | important | `gh run view 51983605150`: Checks cancelled at 30m0s, besides `update-shut-out` | verified | Gate accepting a cancelled job |
| 3 | A missing card gets no clear message, as asked in (6): `ip` fails, the client enters, and the test says "cable shuts nobody out as it should: 0", as a real hole would. "Action 2 names the fault" overclaims. Fix: assert before the attempt that `cable` exists and holds the server's address, naming the card. | important | `cure.patch`, `steps.py` hunk; `update_whole` joins commands by `;`, so a failed unit stops nothing | inferred | a run without the card that names it |
| 4 | The branch is worse than "leaves the fault": it deletes the lines action 2 edits, and a swap then ends in a bare 30 s timeout. Fix: say so, and state the message to carry over there. | important | `git show 925afc86 -- monados/modules/boot/vm-test/steps.py`, last hunk; `eth1` stays in `84aebdec:…/shut-out.nix:31` | verified by reading | a message naming the fault there |
| 5 | Question 1 is answered only "not by this fault". Known moments are left out: an open connection outlives its key, and any new session keeps a version with broken `sudo`. Fix: one line naming both as known, and separate. | important | `confirm.md`, "The rule" and "Before the first real server" | verified | the owner limiting the question to this fault |
| 6 | The options omit reverting `async_probe` and a fix in nixpkgs, which Phase 4 asks for. Fix: a row each. | minor | "Fix" matrix; `SKILL.md`, Phase 4 | verified | |
| 7 | 807 words, limit 800. | minor | `wc -w` | verified | |

One minor finding dropped: the trial renamed with `ip`, not udev.

- Runner-up: a script finding the card of 192.0.2.0/24 tests what the fault means, and fails by itself when none matches.
- Right as it is:
  - Wrong card cut: both logs show the failed rename, `eth1` on 10.0.2.15, and entry after `Link DOWN`.
  - Not a look too early: no `Link UP` follows.
  - 2 of 7 against 0 of 21: recounted.
  - Trial: 99 of 200 swaps with the word, 0 without.
  - Real hosts: reevaluated, none matches a card by name; only `update-shut-out` has a named card with `async_probe`.
  - Regression test: reevaluated, empty with the fix; the patch applies.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Rejected | `bb89e7ab`, before #433, passed Checks too (run 51985667114, 7 min 20 s), so the pass on `c07096a6` tells nothing; no log is left | none owed |
| 2 | Accepted: "Replayed" | the annotation of job 160725502491: 30m0s | held: `.claude/skills/sre-indaga/SKILL.md`, "or only failed in another way" |
| 3 | Accepted: action 2 asks for the card first | the command, with the pinned `ip` and no such card, exits 1 and says `Device "cable" does not exist` | work: the request asked for it |
| 4 | Accepted: "Fix" | `git show 84aebdec`: `wait_until_succeeds` on the text, 30 s | work: a branch not merged |
| 5 | Accepted: "Known apart" | `confirm.md` | held: `.claude/skills/sre-indaga/SKILL.md`, "what else the same cause reaches" |
| 6 | Accepted: a row for `async_probe`; for nixpkgs none, as its option already does it | `guest-networking-options.nix` | none owed |
| 7 | Accepted: cut | `wc -w` without this section | none owed |

### Rebuttal

To the critic:

Findings 2 to 7 are accepted; no finding was blocking. Finding 1 is rejected, with this counter-evidence. Withdraw it, or keep it with new evidence, in 80 words at most.

- `c07096a6` passing Checks does not tell the two causes apart: `bb89e7ab`, which is before #433 (`git merge-base --is-ancestor bb89e7ab c07096a6`), passed Checks too, in 7 min 20 s, on the same day (run 51985667114, 17:53:49 to 18:01:09 UTC). The commit of the red run itself passed Checks in its pull request.
- The only facts left of this job are the annotation "exceeded the maximum execution time of 30m0s" and the step it was in; the log is gone (BlobNotFound).
- The earlier report itself calls memory "inferred for the hung runs".
- The owner's delegate asked, in the request, not to attribute it to the memory cured in #433 without a proof, and to write "not known" otherwise.

From the critic:

Finding 1: withdrawn.

I reran the evidence. `bb89e7ab`, an ancestor of `c07096a6`, passed Checks (17:53:49 to 18:01:09 UTC), and so did `f0272014`, the pull request of #428 (17:21:06 to 17:28:22). So the pass on `c07096a6`, my only evidence from the runs, proves nothing. The earlier report marks memory "Inferred for the hung runs" (line 39). An intermittent hang still fits memory, but I have no proof for this job, and the request asks for "not known" without one. The draft's wording stands.

## Sources

- 28 jobs, `gh`; `gregkh/linux` v6.18.68, `dd.c`; nixpkgs `23bf3288`, `testing/network.nix`,
  `guest-networking-options.nix`; 2026-12-26.
- Not verified: the whole test with the fix (CI).
