<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Spec of the options worth having, 2026-12-30

- Skill: /pm-definisci
- Commit read: `29fc00ba`
- Tables and trials: `source/2026-12-30-the-options-worth-having/options.md`

## Summary

- Problem: which facts, that only a person knows, would make the PC better?
- Scope: no new option today. One question waits for a number from a real PC; another can have none.
- The two largest gains found need no question, and neither is ready.
- Riskiest assumption: the owner accepts the wait.
- Level: normal.

## Problem

- The owner answers the installer for each PC: a useless question costs an answer.
- Searched: disks, memory, network, energy, graphics, audio, Nix, the start.
- The manager session, delegated by the user: the rule judges only what tunes the PC, not what it needs to be born.

## Press release and FAQ

**monadOS asks only what helps.** What it can read, it reads.

- Will it ask more? Yes, once a real PC gives the number.
- Internal, the cost: an hour with a real disk.

## Goals and non-goals

- G1: each question makes the PC faster, more precise or lighter.
- G2: no option proves useless once in.
- Not: changing an option of today; measuring each answer of `holds` (the user decided); a new program.

## Success metrics

| Metric | Target | Guardrail | Measured by | Read |
| --- | --- | --- | --- | --- |
| New options that pass the threshold their spec set first | all | no question without one | review | each option |

## Requirements

By expected gain, **not measured**.

- **R1** (could, G1): "May the second disk stop when nobody uses it, and make you wait when you open it again?"
  - Given "yes" and a hard disk, when nobody uses it, then it stops, and a file opens within 17 s.
  - From 5.4 to 0.75 W for 3 TB, says the maker. Cost: the wait.
- **R2** (won't, G1): "Does this laptop stay at the plug most of the time?"
  - Given "yes", when the battery charges, then it stops at 80%.
  - A study finds much wear at 100%, little under 80%; a PC shows it in months, so condition 3 fails.

No question, since the PC can know:

- **How fast the line sends.** Told, on 20 Mbit/s, a ping during uploads falls from 51 to 11 ms (trial). But the PC reads it from
  its uploads, 3 to 13% low; doing it alone wants a program.
- **Whether a server keeps databases.** Its services are in the repo: the first brings its folder, written in place, three
  times faster (trial), but see "Conflicts".

No question, since one choice in the sound settings is kept: whose microphone to use with Bluetooth headphones.

Today's: `audio`, `wifi`, `holds` and `keyboard` pass; the installer reads `battery` and the type of a disk; `desktop` has one
value; `bluetooth` and `hibernation` have no number. Change none.

## Scope

| Option | G2 | G1 |
| --- | --- | --- |
| Status quo | kept | nothing |
| **R1 on a real disk, then judged** | kept | 3 to 5 W |
| Both now | broken | both |

- It wins on G2 over both now, and on G1 over the status quo.
- For the status quo: no trial to run, and the owner may have no hard disk. Then it wins.
- Doors: two-way.

## Conflicts

- `README.md`: a server never returns a corrupted block. With two fast disks or more, a database written in place breaks it: 12
  of 24 reads of a spoiled block gave it back, with no error (trial). The work of the first database weighs it.
- The user left the disks out of the battery profile. R1 is at the plug, and asks.

## Risks

- R1: something may keep the disk awake: the trial counts it.
- Kill, proposed: under 2 W saved, over 17 s, or awake half of the unused hour.
- First: the owner, on the first real PC with a hard disk.

## Proposed spec for README.md

None.

## To decide

Open, for the user:

1. R1? Recommended: try it on the first real hard disk; until then, nothing.
2. Does a study's number satisfy condition 3, for R2? Recommended: no.
3. A PC that measures its line and holds its uploads, as its own work? Recommended: no, unless calls suffer while you upload.

## Independent critique

- Level: normal, because every door is two-way.
- Critic: `.claude/agents/critic.md`.
- Count: 11 findings: 11 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 128299 tokens, 2 minutes. None was blocking, so no rebuttal.

### Brief

You are the independent critic of a product spec of the monados project (a NixOS flake and its installer). Find what is wrong. Each finding with evidence anyone can rerun.

#### The work

- `<repo>/monados/claude_docs/reports/specs/2026-12-30-the-options-worth-having.md`: the draft. "Independent critique" is empty on purpose.
- `<repo>/monados/claude_docs/reports/specs/source/2026-12-30-the-options-worth-having/options.md`: its tables and its trials.

#### The request, as the user gave it (translated)

"An option is born when monadOS lacks a piece of information that it cannot find out by itself and that, once known, lets it configure the PC better: faster, more precise, lighter, by the design characteristics and the principles." It enters only when all four hold: 1 missing, the PC cannot read it by itself, and if it can it is done automatically with no option; 2 useful, the answer really changes the configuration; 3 measured, a trial shows the improvement with a number before and after, or it is dropped; 4 nothing more, no new program and no new feature. The model is `monad.disks.*.holds`; `bluetooth.mode` and `network.wifi` too. Later, on 3: "the important thing is that no option comes in and then proves useless"; the common cases are measured, not each answer; `holds` is right as it is.

The spec: go through every part (disks, memory, network, energy, graphics, audio, Nix, start), look for what monadOS does not know and could use; judge with the same rule the options that exist; remove and change nothing. A SHORT list, by gain: the question in plain words, what changes, the gain measured or how it would be and what is expected, said clearly to be an expectation, and the cost. "Better three true options than ten weak ones; if one passes, it is one." The ones dropped too, a line each, with why. Then stop: the user chooses. Do not propose a lock of the screen.

#### The answers

From the manager session, delegated by the user: the rule judges only the options that tune the PC, not the facts without which a machine is not born; what is unknown of the owner's PC is written as a condition; if the speed of the line can be measured by the PC, condition 1 rejects it; candidates to judge without favour: `journal.mode`, `audio.rates`, quality of Bluetooth headphones, direct scanout of Hyprland, ending a program that eats memory, `ananicy-cpp`; no work to measure `gaming`, `data` and `ai`; `bluetooth.mode` reported as it is. The report holds 800 words without this section, its tables in `source/`.

#### The evidence

`<scratch>/evidence/`: the scripts and the logs of the trials (`one`, `two`, `three`: the line; `steps`/`db` and `steps2`/`bad`: databases; `grep -a RESULT`), the disk manual, the battery study, two files of Linux 6.18.71. PipeWire 1.6.12 source: `/nix/store/1yj1d7yhvkssq1x5z80g9xw2liir2x3l-source`; WirePlumber: `/nix/store/pvmmkj27a99xyzms5l0x4c9wxbs8y50g-wireplumber-0.5.21/share/wireplumber`; TLP: `/nix/store/hpa0chi69lh5hixq94hw6qai4hx77al0-tlp-1.10.2`.

#### The bar, read before you judge

`<repo>/monados/CLAUDE.md` first; `claude_docs/principles.md`, 10, 15, 18 and 19; `README.md`, its design characteristics and "It Asks Only What It Cannot Know"; `claude_docs/decisions/0178-*.md` and the register; `.claude/skills/pm-definisci/SKILL.md`, "Role and bar" and "Report"; `.claude/skills/revisiona/checklist.md`, "Reversibility and blast radius"; the docs `claude_docs/code/modules/{disks,network,bluetooth,audio,power}.md`; `docs/benchmarks/`.

#### The question

Find what is wrong. Does the spec solve the problem it states, no less and no more? Is each requirement testable, and none a solution in disguise? Is a user missing? Can the metric be gamed? Is a verdict of the tables false, of an option of today or of a candidate dropped? Is there a fact, true and strong, that only a person knows and that the search missed, with the setting it would change and its number?

By words: no `WebFetch`, no long test (nothing that starts a virtual machine or a benchmark), nothing written in any working tree. At most 400 words, as your definition says; never drop a blocking or important finding.

### Reply

- Given: the draft, its tables, the request, the manager's answers, the evidence folder and the bar. Not given: the token or log of the sound and keyboard trials, or any real hardware. The brief states no verdict of the author. This reply runs past 400 words so that no important finding is dropped.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | R1, the recommended scope, rests on a false claim, "Today only a USB microphone does that": choosing the PC's microphone once as default outranks the headphones at every later connection and is kept across reboots, so the option may prove useless. | important | WirePlumber `find-selected-default-node.lua` (30000 + priority) and `state-default-nodes.lua` (20001 - i), against 2010 in `create-loopback-node.lua`; `modules/audio/volumes.nix` persists the state; `audio.md` says the chosen output is kept | verified in source, not run | headphones that still leave the music profile in a call after `wpctl set-default` on the PC's microphone |
| 2 | The line's "the PC reads it from its uploads" leaves out the fifth measured row: once the PC holds its uploads at 19 on a 40 Mbit/s line it reads 18.2, its own limit, so it cannot see that the line is faster. | important | `grep -a RESULT three.log`, last row; absent from `options.md` | verified | a trial where a PC already holding its uploads finds the 40 |
| 3 | "One too high does nothing" is false by the draft's own table: told 40, the ping is worse than today, 25.0 against 20.0 ms (`bbr`) and 73.5 against 52.9 (`cubic`). | important | `options.md`, "The line"; `one.log`, `two.log` | verified, one run each | repeated runs with no difference |
| 4 | R2 proposes again what the user rejected, stopping the disks on battery, without citing it or saying what changed (at the plug, by consent). | important | `claude_docs/code/modules/power.md:129`, "the disks ... on battery", "(the user decided)"; `CLAUDE.md`, "Where to look", 3 | verified | a line of the draft that names it |
| 5 | A fact only a person knows was missed: "Do you play with Bluetooth headphones, and prefer less delay to quality?" sets `bluetooth.profile-preference = "latency"`; the manager asked to judge headphone quality, and no row does. Its number is still to be measured. | important | `audio.md`, "When another setting is worth it"; `wireplumber.conf:986`; `grep profile-preference` on both files finds nothing | verified | a row that judges it |
| 6 | The metric and the kill can be gamed: "all new options with a number" is true with zero options or a useless number, and "no clear number" has no threshold for R1 or R2. | important | "Success metrics", "Risks" | verified | a minimum gain for each option |
| 7 | "Only under 50 Mbit/s", asked of the user, has no source: holding the upload was tried on a 20 Mbit/s line only. | important | "To decide" 3; `one.py`, `two.py` | verified | a trial or source for 50 |
| 8 | "The two largest gains found need no question" oversells: one needs a new program (condition 4), the other breaks "a corrupted block is never returned" on two fast disks, which the reader learns only later. | important | "Summary" against "No question" and "Conflicts" | verified | a Summary that says neither is ready |
| 9 | `hibernation` "passes" with no before and after for its answer: the cited table compares NixOS with monadOS, not yes with no. | minor | `docs/benchmarks/memory.md`, "With a swap disk" | verified | a number of yes against no |
| 10 | R2's figures are of one three-platter disk: a 1 TB one goes from 3.36 to 0.63 W and is ready in 10 s typical, 12 at most; "600,000" stops is not in the manual, which gives 300,000 load cycles. | minor | `seagate-manual.txt:383`, `:658`, Tables 3 and 5 | verified | the source of 600,000 |
| 11 | ADR 0172 is cited as if in force; it is absent at `3681e8f8`, and is "Proposed" on the branch `perf/firmware-nobody-loads`. | minor | `git show 40dd3946` | verified | its merge |

Minor findings left out: 2 (the sound and keyboard trials have no log in the evidence; `people.*.keyboards` is not judged).

- Runner-up: no new option at all. It keeps G2, costs no trial, and finding 1 suggests that a choice made once in the sound settings already gives R1's gain; a first trial should compare the option with that choice, not with the default.
- Right as it is:
  - The line, database and spoiled-block tables match their logs, but for the row of finding 2.
  - The numbers of `audio`, `wifi` and `holds` match `docs/benchmarks/`.
  - `bluetooth` is reported with no number, as asked.
  - R3 fails condition 3: the study does say large at 100%, small below 80%.
  - With autoswitch off, WirePlumber removes the headphones' microphone in the music profile, so R1's setting would work.
  - The report holds 800 words without the critique; no lock of the screen is proposed.

### Verdicts

Each evidence was rerun on 2026-12-30. In the draft that the critic read, R1 was the microphone in calls, R2 the hard disk and R3 the
laptop; they are now a row of the tables, R1 and R2.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: the microphone is no longer a requirement, but a candidate left out; the scope changed | both files of WirePlumber: 30000 or 20001 against 2010; `modules/audio/volumes.nix` keeps them | `held:` `.claude/skills/pm-definisci/SKILL.md`, "how they solve it today" |
| 2 | Accepted: the row is in the table, with what it means | `three.log`, last row: 18207328 | `held:` `claude_docs/principles.md`, 15 |
| 3 | Accepted: "no better than today, or worse" | the table itself, 25.0 and 73.5 ms | `work:` a sentence against its own table |
| 4 | Accepted: "Conflicts" and the tables name it, and what changed | `claude_docs/code/modules/power.md:129` | `held:` `.claude/skills/pm-definisci/SKILL.md`, "Precedence" |
| 5 | Accepted: judged and left out, since a profile chosen once is kept | `state-profile.lua`, which restores the stored profile | `held:` `claude_docs/code/modules/audio.md`, "When another setting is worth it" |
| 6 | Accepted: the metric reads a threshold set first, and R1 has three | "Success metrics" and "Risks" | `held:` `.claude/skills/pm-definisci/SKILL.md`, "a metric that can be gamed has its counter-metric" |
| 7 | Accepted: the number is gone | `one.py`: one line, 20 Mbit/s | `held:` `claude_docs/principles.md`, 15 |
| 8 | Accepted: "and neither is ready" | the Summary against "Conflicts" | `work:` a line of this Summary |
| 9 | Accepted: `hibernation` has no number of yes against no | `docs/benchmarks/memory.md` | – |
| 10 | Accepted: the range of 1 to 3 TB, and 300,000 | the manual, line 383, tables 3 and 5; 600,000 is of a newer data sheet | – |
| 11 | Accepted: cited as not merged | `git branch -a --contains 40dd3946` | – |

The two left out are taken too: `keyboards` has its row. The trials of the sound and of the keys keep no log: their commands are in
the tables.

## Sources

- WirePlumber 0.5.21, `create-loopback-node.lua`, `alsa.lua`, `state-default-nodes.lua`; PipeWire 1.6.12, `hfp-codec-msbc.c`.
- Seagate, manual 100686584, rev. U.
- Werner and others, *Batteries* 2021, 7(2), 28.
- Linux 6.18.71, `fs/btrfs/inode.c`.

Read today. Not verified: real hardware; the PR/FAQ practice.
