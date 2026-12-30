<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Spec of the next options of a workstation, 2026-12-30

- Skill: /pm-definisci
- Commit read: `26ed654b`

## Summary

The screen locks: a slice, off by default; two more options, outlined. Riskiest assumption: no fault
opens it; two tried held, one way is open (R6). Level: normal.

## Problem

The owner's PC, on Ubuntu, locks after 5 minutes; monadOS never does (`vader`, evaluated). That it
is left near others: an assumption.

Not today: `ananicy-cpp`, no gain in a trial; profiles, without their kernel (ADR 0005). Done:
keyboards, other systems (ADRs 0070, 0030).

## Press release and FAQ

**Walk away: your PC closes behind you.** After five minutes, at a key, or before it sleeps; your
password opens it, with everything as you left it.

During a film? It stays open. If the lock crashes? It stays closed, and says how to come back.

## Goals and non-goals

- G1: left alone or asleep, it opens only to its person.
- G2: no fault opens it.
- G3: it never disturbs who is using it.

Not: its look; a face, which no VM proves; a console with no desktop, where work may run; servers.

## Success metrics

- Ways of R3, R5, R6 found open: 0, today all; guardrail: the password opens. VM test, each merge.
- Closed by R1, opened within 10 seconds: 1 in 30 days at most (proposed); guardrail: R1. Read by R9
  after 30 days.

## Requirements

All must. *Open*: a desktop, with a terminal that writes what is typed. *Closed*: a picture shows
nothing of the desktop, notices included, and a typed word is not in that terminal.

- **R1** (G1, G3): open; nothing touched for 5 minutes; closed. At 4:30, open.
- **R2** (G1): open; the key of the lock; closed within 1 second (proposed).
- **R3** (G1): open; suspension or hibernation, by command or lid; closed before it and at the
  return.
- **R4** (G1, G3): closed; ten wrong passwords, an empty one, the right one; only the last opens,
  with the same programs. Each keyboard keeps its layout.
- **R5** (G2), no crash opens it: closed; the test kills the lock and, apart, the desktop; still
  closed. The person sees a page: the lock died, and the steps back. The test follows them, by a
  login at another console: after the lock, the same programs, on
  the screen.
- **R6** (G1, G2): the desktop exits, or its starter is killed; the console asks for a login. Today it
  answers, logged in (trial).
- **R7** (G3): open; a film plays for 6 minutes in a program that keeps the screen on; closed 5
  minutes after it stops, not before.
- **R8** (G2): what the lock needs is missing or wrong; the build fails.
- **R9** (G3): it closes or opens; the journal says when, and which of R1 to R3 closed it.
- **R10**: off; nothing outside `monad` is set. On without a desktop; the evaluation fails.

Other threats: `/security-analizza`.

## Scope

- Status quo: open. All three at once: past 1000 lines (inferred).
- **The lock**: serves Protected, costs Minimal (2 MiB, measured); no one-way door; at worst, a
  restart to get in.
- Runner-up, the memory: Ubuntu's guard closed three of the owner's terminals on 2026-12-25. It wins
  once a rule works.

**2, the memory** (Resilient): a program that eats it ends alone, soon.
To study: today the PC stops for a minute; the rules tried were slow, or closed the browser.
Decides: the manager; after the lock.

**3, the journal in memory**: nothing on the disk.
To study: a PC that froze then leaves no trace.
Decides: the user. **A one-way door**: what is not kept is lost.

## Conflicts

Option 3 against Transparent.

## Risks

- A notice shows over the lock (trial): R2 fails.
- Test first: R6, R7, R3.
- Kill criteria: at the first run in CI, a way of R5 or R6 that nothing supported closes: stop. The
  second metric past its target: R1 goes.
- First user: the owner.
- For `monados-qualita`: `modules/firmware/` has no test.

## Proposed spec for README.md

Under "Hyprland", for R1 to R7:

> - Lock: the screen closes when nobody is there, at a key, and before each sleep, and no crash
>   opens it.

Waiting for the user.

## To decide

1. Lock, memory, journal, in this order: yes (the manager, on the user's delegation).
2. After 5 minutes: yes (the same).
3. Option 3: waiting for the user; nothing is built.
4. The `bar:` of verdict 1a, for `/pm-definisci`: waiting for the user.

## Independent critique

- Level: normal, because the work it defines opens no product one-way door.
- Critic: `.claude/agents/critic.md`.
- Count: 10 findings, the first of the reply split in two: 9 accepted, 1 rejected, 0 to decide; 1 withdrawn after the rebuttal. Cost: 100k tokens, 2 minutes.

### Brief

Two paths of this PC are replaced; the rest is word for word.

> You are the independent critic of a product spec of monados, a NixOS flake. Find what is wrong. Each finding with evidence anyone can rerun.
>
> Paths start from <repo> = <path of the worktree>. The trials are in <scratch> = <path of the evidence>. In your reply write <repo> and <scratch>, never the real paths.
>
> The work: `claude_docs/reports/specs/2026-12-30-the-next-options-of-a-workstation.md`, a draft. Its "Budget", its "Answer"s, its "Independent critique" and its "Sources" are PENDING on purpose.
>
> The request, as it was given (the manager session, for the owner, translated): "The new options. The user wants options like those they already have (bluetooth, audio, power, memory), but effective: each verified by a test that fails if the option does not do what it promises. Start from the specs of the README of monados against what the slices of modules/ already do (for example ananicy-cpp, the volatile journal, the profiles, the layout for each keyboard, the discovery of other systems at the start) and say what is missing, what is already done and what today is not worth it, with the reason. Choose at most three, in order of value for the PC of the user, and define the first down to criteria that a test can verify. Nothing that cannot be proved in a virtual machine or with a measure. The yardstick is one: the Design Characteristics of README.md and the 18 principles. Each proposal names the characteristic it serves, the one it costs, the measure before and the one expected. Do not propose again what is in or was rejected. Each under 1000 lines. The README is the user's: do not touch it. Short report."
>
> No interview was held: the answers are asked after your reply, in "To decide".
>
> The evidence:
> - <scratch>/lock.nix, lock.log (lines RESULT), locked.png: the trial of a lock on the desktop slice.
> - <scratch>/trial.nix, hog.py, hold.py, terminal.sh and today-one.log, today-many.log, fedora-many.log, each-many.log (lines after RESULT), today-many-uncut.log (an earlier run with no cut at 30 s, whose reading command then failed on a missing file): the trials of the memory. The third column of a holder's line is how late it woke, in seconds.
> - <scratch>/ananicy.nix, wake.c, ananicy.log: the trial of ananicy-cpp.
> - The journal of this PC, read only: `journalctl -q -t systemd-oomd --since 2026-12-20`, and `journalctl -q -g "Failed with result 'oom-kill'" --since 2026-12-15`. Do not copy names of programs or of the host from it beyond what the draft says.
>
> The bar, read each before you judge: `CLAUDE.md` first; `.claude/skills/pm-definisci/SKILL.md`, "Role and bar", "Boundaries", "Precedence", "Report"; `claude_docs/principles.md`; `README.md`, its design characteristics and specs; the register `claude_docs/decisions/README.md` and the ADRs 0005, 0007, 0030, 0070; `.claude/skills/revisiona/checklist.md`, "Reversibility and blast radius"; `claude_docs/code/modules.md` and, in `claude_docs/code/modules/`, `desktop.md`, `home.md`, `memory.md`, `journal.md`, `persistence.md`, `users.md`. The pinned nixpkgs is /nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source.
>
> The questions, beside the first: does the spec solve the problem it states, no less and no more? Is each requirement testable as written, in a virtual machine? Is any requirement a solution in disguise? Is a user missing? Can a metric be gamed? Do the numbers of the draft match the logs? Is the state of each README spec in the table true? Read together, does a requirement make another impossible? Is the order argued on the evidence?
>
> By words: no WebFetch, no long test, nothing that starts a virtual machine or a benchmark, nothing written in any working tree. At most 400 words, as your definition says; never drop a blocking or important finding.

### Reply

> - Given: the draft spec, the request, the trial files and logs, this PC's journal, the bar. Not given: the interview answers (none held). The brief passed no verdict of the author. Past 400 words, because no important finding is dropped.
> - Tools: Read, Bash, WebSearch (not used), SubagentHandback.
>
> | # | Finding | Gravity | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- |
> | 1 | The memory is ranked second because "no rule tried passed", but the "stricter" row mixes two changes: the kernel's kill ended the runaway in its own group, and `systemd-oomd` acted only 4 s later, on the browser. The group with no oomd rule was never tried. | important | `<scratch>/each-many.log:1397,1404` (kernel kill, scope fails), `:1417` (oomd marks the browser); `trial.nix` ties both to `rule == "each"` | verified; that the group alone passes is inferred | a run with the group and no oomd rule that fails |
> | 2 | The draft understates the runner-up: oomd closed three terminal windows on 2026-12-25 (53.3, 54.9 and 48.9 GB), not one. | important | `journalctl -q -t systemd-oomd --since 2026-12-20`: kills at 01:04, 05:35, 05:47 | verified | two of those windows shown not to be the owner's |
> | 3 | "monadOS loses no work today" is unproven for workers: the trial itself killed that runaway at 30 s, before any kernel kill, and the uncut run failed before reporting who survived. | important | `terminal.sh` (`timeout --signal=KILL 30`); `today-many.log` has no `oom-kill`; `today-many-uncut.log:1523` | verified | an uncut run that ends with every program alive |
> | 4 | "None one-way" is wrong for option 3: it stops keeping the journal, which a revert does not bring back. | important | `checklist.md`, "Reversibility": "stops keeping it, is a one-way door"; principle 17 | verified | a plan that keeps the old journal |
> | 5 | A kill criterion reads "closed while in use" over 30 days, a metric marked "not measured", so the stop cannot fire. | important | draft, "Success metrics" and "Risks"; `SKILL.md`: "its measure is a requirement, a must" | verified | a must that records each closure |
> | 6 | "It held" is thinner than told: after both kills no picture was taken and no way back was tried, which R5 demands; the only locked picture shows a desktop notice, which *Closed* forbids. | important | `lock.nix` (one `screenshot`, no login after `pkill`); `locked.png`, top banner | verified | a trial that gets back in after each kill, with pictures |
> | 7 | G1 misses a state: `SUPER+M` leaves a logged-in console, and every requirement starts from an open desktop, so a PC left there stays open with all tests green. | important | `desktop.md`: "starts from the console", "the exit to the console"; R1 to R3 | verified in the docs, not run | a requirement or non-goal that covers the console |
> | 8 | The README table silently omits specs the request asked to sort: Instant Boot, Zero Bloat, Intel video acceleration, Audio Settings, Bitwarden, "stop input for cleaning", Minecraft, cheat sheets, NPU. | important | `README.md`, "Boot & Base System", "List of other things", "Audio Settings" | verified | a line that names them |
> | 9 | R6 cannot be tested as written: it names no kind of film source, and a player that does not hold the idle count would fail it. | minor | R6; the trial has no film | inferred | the kinds of player covered, named |
>
> Two minor ones cut: R3's lid is never exercised by the first user (`vader` has `battery = false`); the lock has no "serves, costs" line, as the request asks of each proposal.
>
> - Runner-up: the memory first. It closed the owner's sessions three times in one day, they cap tests by hand since, and the log suggests a small cure not yet tried alone; the lock's harm is, by the draft's own words, an assumption.
> - Right as it is:
>   - The times and longest stops in the memory table match the logs.
>   - The ananicy numbers match, and "no gain seen" is fair: the runs overlap.
>   - 40 capped runs ended since 2026-12-25: the journal shows 40.
>   - The PC's lock: 300 s, on, no delay (`gsettings`).
>   - The trial's `OOMPolicy=continue` is no artefact: kitty 0.51.1 carries that setting.
>   - Keyboards, profiles, `intel_pstate`, Gen3 and Windows match ADRs 0070, 0005, 0007, 0030 and `people/`.
>   - The shell left open when the starter dies is reproduced in `lock.log:1252` and disclosed.
>   - I found no two requirements that exclude each other.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1a | Accepted: the group alone is tried | `each-many.log`: the kernel ended the group, the guard acted 4 s later | `bar:` "A trial that compares cures changes one thing at a time, and the smallest cure is tried alone before it is said not to pass.", in "Role and bar" |
| 1b | Rejected: the group alone is no cure that passes | `again/log-group-1` to `-3`: ended 62, 41 and 77 s after its start, the target is 30 | |
| 2 | Accepted: three windows | the journal of the PC: 01:04, 05:35 and 05:47 of 2026-12-25 | `work:` the count of one day |
| 3 | Accepted: the claim is gone; tried for 58 s | `again/log-long`: four kills, all in the runaway, the rest alive | `held:` `claude_docs/principles.md`, 18 |
| 4 | Accepted: option 3 is named one-way, and waits for the owner | the checklist, "Reversibility and blast radius" | `held:` `.claude/skills/revisiona/checklist.md` |
| 5 | Accepted: R9 records each closing, the metric reads it | the draft: "not measured" beside a kill criterion | `held:` `.claude/skills/pm-definisci/SKILL.md` |
| 6 | Accepted: tried again, with a picture and a new login after each kill: both held; the notice is a risk | `again/log-lock`, `lock-killed.png`, `desktop-killed.png` | `held:` `claude_docs/principles.md`, 18 |
| 7 | Accepted: R6; a console with no desktop is a non-goal, with its reason | `again/log-lock`: "shell of the console reached" | `work:` how this desktop starts |
| 8 | Accepted, every spec sorted; then the table went, for the 800 words | `vader` evaluated: no default package, no `xterm`; `graphics.md` | `work:` the table of this request |
| 9 | Accepted: R7 names the kind of program | the draft | |

The two minor ones it cut: accepted, in R3 and in "Scope".

The steps of the page that shows when the lock is killed were then followed once (`again/log-back`,
`back.png`): the terminal gets the typed words again, but the picture still showed that page. R5 asks
for the programs on the screen; why is for `/progetta`.

After the reply the manager session kept the 800 words of a report: the draft it read was longer.

### Rebuttal

To the critic:

> One round back, on finding 1 only; every other finding is accepted.
>
> 1a, accepted: the row "stricter" mixed two changes, and the group alone was never tried. It is tried now, with no rule of `systemd-oomd`: `<scratch>/again/trial.nix`, `rule = "group"`, three runs, `log-group-1`, `log-group-2`, `log-group-3` (<scratch> is the same folder as before).
>
> 1b, rejected: that the group alone is a cure that passes. The runaway started at 42.37, 30.61 and 19.51 seconds of uptime (second line after RESULT), and its group ended at 104.34, 71.73 and 96.23 (`Failed with result 'oom-kill'`): 62, 41 and 77 seconds later, against the 30 the draft proposes. Meanwhile the machine stopped answering: `log-group-3` ends its `timeout --signal=KILL 60` 16 seconds late. What the group does give: the whole runaway ends at the first kill, and nothing else was closed in the three runs.
>
> Also, for finding 3, `log-long` is today's rule with the cut at 58 seconds: four kernel kills, all in the runaway, which was still running at the cut; the desktop, the browser and the five sessions alive; longest stop 10.4 s.
>
> Do you withdraw 1b, or keep it with new evidence? Read only, no virtual machine, nothing written. At most 120 words.

Its answer, whose three limits the text keeps:

> **1b: withdrawn.** Reread in the logs, not rerun: the group ended 62, 41 and 77 s after the start, so it fails the 30 s in all three runs; the 16 s delay holds too.
>
> Three limits on what you write:
>
> - "Ends at the first kill" holds only in run 1. `log-group-2` has two kernel kills (lines 1363, 1540); in `log-group-3` the trial's own cut landed (1444) before the group failed (1447).
> - "Nothing else closed" holds only up to the end of each log, not for the minute after. The group runs' longest stops were sampled before the runaway ended: do not quote them.
> - `log-long` supports finding 3, for 58 s. Today's longest stop is then 10.4 s, not 5.3: the "half of today's" target needs a baseline from several runs.

## Sources

Read on 2026-12-30: the owner's PC; nixpkgs `23bf3288`; systemd v262.2; Hyprland v0.57.2 and its wiki;
kitty v0.51.1. Not verified: sleep, a film, real hardware.
