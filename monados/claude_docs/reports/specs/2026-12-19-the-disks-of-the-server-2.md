<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Spec of the disks of the server, 2026-12-19

- Budget: 1400 words (the user decided, 2026-12-19)
- Skill: /pm-definisci
- Commit read: `a2a46b1`, with the first report,
  `claude_docs/reports/specs/2026-12-19-the-disks-of-the-server.md`, not yet committed.

## Summary

No server host can exist: the server role has no disk layout. Scope, narrowed by the
owner: every count and kind of disk, each choice a format fixes made at the first one.
Riskiest assumption: one layout serves every count and mix with no reformat. Changed:
R7 a must naming the disk to swap, a full check (R10), a speed ceiling and rule, the
machine stolen whole, the offsite copy apart. Level: full, the layout is a one-way door.

## Problem

- The owner installs and manages the server remotely, and swaps a dead disk on site;
  the guests feel it. A server host has no root file system (`claude_docs/code/roles.md`).
- No issue on the forge, no usage data: the owner's word.
- The owner's answers of 2026-12-19 are in the first report; "never lose data" is read
  as a constraint.

## Press release and FAQ

**A monadOS server keeps its data through a dead disk.** For the owner of a monadOS
server. The installer now lays out the disks of any server: one can die while it runs
and nothing is lost; after a power cut it comes back alone, and a disk taken out reads
as noise. "A disk died on Sunday; I swapped it
Monday, and nobody on the game server noticed." Start: the installer, role server.

- One disk? It installs once the host states that its death loses all.
- A new disk later? It joins with no reformat.

## Goals and non-goals

- G1: installs on every hardware, and grows with no reformat. G2: no data lost to one
  dead disk or a corrupted block. G3: unattended at boot, unreadable off the machine.
  G4: the most speed, then the most space, each measured.
- Not: alerts, services, network, updates, by the owner's scope; a second machine, as
  99.9% fits one. The offsite copy is a spec of its own, ordered by `/staff-pianifica`:
  without it, G2 covers disk faults, not deletion, theft or fire.

## Success metrics

| Metric | Target | Guardrail | Measure | Read |
| --- | --- | --- | --- | --- |
| Synced writes lost, a disk pulled | 0 | writes go on | VM test | CI |
| Wrong data returned | 0 | an error | VM test | CI |
| Unattended boot | data mounted | a disk read elsewhere is noise | VM test | CI |
| Cases accepted | 1 to 4 disks, each kind, a mix | a refusal names its fact | VM test | CI |
| Redundant space | half the raw; more with parity (ADR 0036) | rows 1 and 2 | VM test | CI |
| Dead disk shown | in one command, data unmounted too | never "whole" with a disk gone | VM test | CI |
| Speed cost against bare disks, per kind | at most X%, X set by `/progetta` before the code, above the 10% noise | rows 1 and 2 | not measured: the benchmark has no bare disks of several | each merge |
| Speed rank | the fastest option that keeps the data; space breaks ties within 10% | rows 1 and 2 | `task bench:disks`, server scenarios | at `/progetta` |

## Requirements

| # | Priority, goal | Given, when, then |
| --- | --- | --- |
| R1 | must, G1 | any count and kind; the installer runs; it lays them out, or refuses naming the fact |
| R2 | must, G2 | two or more disks, one pulled under writes; no synced write lost; a new disk restores redundancy with no stop |
| R3 | must, G2 | a block changed on one disk; read; right data with two or more, else an error |
| R4 | must, G3 | nobody present; a reboot; data mounted. A disk read elsewhere: unreadable |
| R5 | must, G1 | a disk added while running; it joins, no reformat, no loss |
| R6 | must, G4 | mixed kinds; builds, services and games on the fastest, archives on the largest |
| R7 | must, G2 | one disk dead, data mounted or not; one command; it names the disk to swap, the repair under way, the last full check |
| R8 | must, G2 | one of two or more disks dead; a reboot; the system reachable, the data unmounted until the owner acts (ADR 0035) |
| R9 | should, G2 | one disk dead; the owner logs in; the state is shown |
| R10 | must, G2 | two or more disks; a month passes; every block was read and checked, the result in R7 (a month proposed) |

- R6 is a must: tiers added later reformat (Plan, inferred).
- Qualities: 99.9% a month; a disk swap adds no downtime. The latency of the game during
  a rebuild: not measured, for `/perf-analizza`; the time to restore redundancy, for
  `/sre-analizza`.
- R10: a bad block on the disk left is seen only when read; without a full check, at the
  rebuild, too late (Plan, inferred).
- Constraints: disko, the root emptied at boot (README "Tools").
- R4 needs `/security-analizza` before the first real server: unattended, the key sits
  near the disks, so a machine stolen whole may boot unlocked.

## Scope

- Drivers: never lose data, a constraint; then always on, speed, space, and what CI
  verifies (principle 4).

| Option | Speed, space | Verifiable | Formats again |
| --- | --- | --- | --- |
| Status quo | none | nothing | no server |
| Two disks first | no mix | one case | for a mix (inferred) |
| The owner's case only | its case | its case | at each new case |
| Every case at the first format | mix, growth | 1–4 disks, each kind | never (A1) |

- The last wins on the one-way doors, and loses on effort. Two disks first would win with
  known, equal disks; the owner: "per ogni caso".
- Door: one-way. A layout is read only when formatted (`roles.md`); blast radius: every
  server and its data; the VM test of R2 tells first.

## Conflicts

All settled: every hardware against unattended encryption, by a key kept apart from the
disk (`crypttab.xml:99`, systemd 262.2); a reboot with a dead disk, by ADR 0035 and R8; space
against data, by ADR 0036.

## Risks

- A1, riskiest: one layout fits every count and mix. Test: two disks, a third of another
  kind added, in a VM.
- A3: a machine stolen whole stays unreadable, or the owner accepts it. Test: the threat
  model of `/security-analizza`.
- Revisit: a dead disk found late brings the alerts back to the owner.
- Kill: a synced write lost, or A1 needing a reformat, in the VM test of the first
  increment, read on the date of its `/revisiona`: stop, back to the owner.

## Proposed spec for README.md

Unchanged: `###### Server disks` of `README.md`, added with the first report.

## To decide

| # | Choice | Recommendation | Answer |
| --- | --- | --- | --- |
| 1 | The layout, a one-way door | every case at the first format; its yes with the migration plan | open: at `/progetta` |
| 2 | The proposal, for finding 5: "Words are counted with `wc -w`, the critique left out for a report." in "Limits" of `claude_docs/README.md` | add it | "Aggiungila (Recommended)": added |

The answers of the first report stand. The changes: "okay cambia queste cose", 2026-12-19.

## Independent critique

- Level: full, because the layout is a one-way door of `modules/disks/`, a critical part
  of `claude_docs/overview.md`; first set to normal, raised by finding 4.
- Critic: `.claude/agents/critic.md`.
- Plan: options it found that the author did not: four scopes for a dead disk shown
  (healthy or not; the disk to swap and the repair; repaired blocks and the last full
  check; the state at login), five for speed (a guard, a cost against bare disks, the
  fastest option, speed felt over the network, speed while rebuilding). Choices it
  changed: R7 names the disk to swap and the last full check, R9 at login, R10 a full
  check, the speed rank, the revisit of alerts.
- Count: 8 findings: 8 accepted, 0 rejected, 0 to decide; 0 withdrawn after the
  rebuttal. Cost: 54353 tokens, 1 minute.
- Count A: Plan, no findings. Cost: 75053 tokens, 2 minutes.

### Brief

You are the independent critic of a revised product spec of the monados project (a NixOS flake). Find what is wrong. Each finding with evidence anyone can rerun.

#### The work, whole

- The new report, a draft outside the working tree: `/home/andreaaazo/.claude/jobs/5bcfe155/tmp/spec2-draft.md`. Its "Independent critique" is empty on purpose.
- It changes the first report of the same spec, in the worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-spec/monados`: `claude_docs/reports/specs/2026-12-19-the-disks-of-the-server.md` (with ADRs 0035 and 0036 in `claude_docs/decisions/` there, not yet committed). Compare the two.

#### The request, as the owner gave it

The owner asked whether the choices of the first report fully reflect the design characteristics of `README.md`. The answer proposed four changes, word for word (Italian):

1. "R7 diventa "must": leggere lo stato dei dischi con un comando costa poco e chiude il buco del server che gira degradato senza che nessuno lo sappia."
2. "Un tetto vero alla velocità: "la ridondanza costa al massimo X% rispetto ai dischi nudi", con X fissato da /progetta sui numeri del benchmark. Così "Fast" diventa un obiettivo, non solo una protezione."
3. "Lo sblocco senza persona a /security-analizza prima del primo server vero, per decidere se la macchina rubata intera è un rischio che accetti."
4. "La copia fuori casa come prossima spec: senza, "mai perdere dati" vale solo contro i guasti dei dischi."

The owner answered: "okay cambia queste cose poi faccio il prossimo skill. O non so."

#### The bar, read each whole before you judge

- `CLAUDE.md` of the worktree first (`/home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-spec/monados/CLAUDE.md`).
- `.claude/skills/pm-definisci/SKILL.md` there: "Role and bar", "Boundaries", "Precedence", "Report" (a changed spec is a new report of the same subject).
- `claude_docs/principles.md`, `README.md` (design characteristics), `claude_docs/decisions/README.md`.
- `claude_docs/README.md`: "Limits" (this spec's budget, 1200 words without "Independent critique", the user decided), "Reports".
- `claude_docs/critique.md`: "The level of a run".

#### The question

Find what is wrong. Each finding with evidence anyone can rerun. Also: does the new report make the four changes the owner said yes to, no less and no more, and does any change differ from what was proposed without saying why? Is each changed requirement and metric testable, and can a new metric be gamed? Is anything of the first report lost or contradicted? Is the level of the run right?

By words: no `WebFetch`, no long test (nothing that starts a virtual machine or a benchmark), nothing written in any working tree.

### Reply

- I was given the draft of the second report (`/home/andreaaazo/.claude/jobs/5bcfe155/tmp/spec2-draft.md`), the first report and ADRs 0035 and 0036 in the worktree, the four proposals and the owner's answer, and the bar. I was not given the author's verdict, and the brief did not suggest one. This reply runs past 400 words because none of its important findings can be dropped.
- Tools: Read, Bash, WebSearch, SubagentHandback. I used only Read and Bash, to read, diff and `wc`, and wrote nothing in any working tree.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | Change 2 is not the change the owner approved, and the report does not say why. The owner said yes to "costa al massimo X% rispetto ai dischi nudi, con X fissato da /progetta"; the draft writes "the least cost ... among the options meeting R2 and R3; never worse after", which has no X, no ceiling and no number. | important | draft line 72 against proposal 2 | verified | a line in the draft that gives the reason and the owner's yes to it |
| 2 | The new speed metric cannot be tested and can be gamed. "Least among the options" depends on which options `/progetta` chooses to weigh, and a benchmark after each merge only measures the layout that shipped. `bench:disks` compares the layout against "disko with LUKS and btrfs and no options", not against bare disks, and only on single-disk workstation scenarios. "Never worse" ignores the 10% noise floor. The metric is not marked "not measured", as the skill requires. | important | `claude_docs/code/modules/disks.md:142-167`; `pm-definisci/SKILL.md`, Success metrics | verified | a bare multi-disk baseline in `scripts/bench/disks`, or the row marked not measured with its tolerance |
| 3 | "To decide: None open" loses the first report's open item 3, where the owner's yes on the one-way layout door "waits for the design". The draft still says "Door: one-way" (line 107), and the skill puts every product one-way door in To decide. | important | first report line 304; draft lines 107, 145; SKILL, Report item 11 | verified | the owner's yes on the layout, given after the first report |
| 4 | The level should be full, not normal. `modules/disks/` is a critical part, the draft itself names a one-way door, and a run that fixes a full run's findings keeps its level. So the draft owes a `Plan` as well as the critic. | important | `claude_docs/overview.md:59`; `claude_docs/critique.md`, "The level of a run", rows full and "at least the level"; draft line 20 | verified | a rule that lets the level of a changed spec fall |
| 5 | The report is over its budget: 1408 words without the critique, against 1200. | important | `awk '/^## Independent critique/{s=1} /^## Sources/{s=0} !s' spec2-draft.md \| wc -w` gives 1408 | reproduced | a budget the user raised above 1408 |
| 6 | Change 1 goes beyond "R7 a must" without saying so. The acceptance criterion changed from "reads it" to "it names the dead disk", and a metric row was added. Both are arguably right, but neither is flagged as a change. | minor | draft lines 71, 84 against first report line 242 | verified | — |
| 7 | "Offsite copy, alerts \| ...; not important now" now reads as if the offsite copy is unimportant too. That contradicts "the next spec" and the owner's answer about alerts. | minor | draft line 37 against first report line 197 | verified | — |
| 8 | "The next spec" sets an order among specs, which belongs to `/staff-pianifica` by Boundaries; the report should name that skill, even with the owner's yes. | minor | SKILL, Boundaries | inferred | — |

Two minor findings were dropped: the budget line departs from the format in `claude_docs/README.md:42`, and the Door line no longer says "the VM test of R2 tells first".

- Runner-up (the change as proposed): a fixed X% ceiling set by `/progetta` is one number that a benchmark checks on every run and that nobody can widen after the fact. "The least among options" can be argued but cannot be failed.
- Right as it is:
  - Change 3 matches the proposal: the note on R4 plus A3 sends the case of the machine stolen whole to `/security-analizza` before the first real server.
  - Change 4 matches the proposal: the non-goal now says that G2 covers disk faults only.
  - R7 as a must agrees with ADR 0035, which already relied on it (`0035-...md:36-38`).
  - R1 to R6, R8, the conflicts, the sources and the README text carry over unchanged.

### Brief A

You look for every product scope that would meet the goals below, for the monados project (a NixOS flake), at `/home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-spec/monados`. Read first: `CLAUDE.md`, `README.md` (its design characteristics), `claude_docs/principles.md`, `claude_docs/sources.md`; then, as you need, `claude_docs/code/modules/disks.md` (its "Benchmark" section), `claude_docs/code/benchmarks.md`, and the first report of this spec, `claude_docs/reports/specs/2026-12-19-the-disks-of-the-server.md`, with ADRs 0035 and 0036 in `claude_docs/decisions/`.

Rules, by words: no `WebFetch`; nothing written in any working tree; no long test (nothing that starts a virtual machine or a benchmark).

#### The problem

The spec of the disks of the server role was written. The owner then asked whether its choices fully reflect the design characteristics of `README.md`, and said yes to four changes: (1) the owner can see a dead disk with one command, as a must, so the server does not run degraded unseen (no alerts: the owner said they are not important now); (2) a real target for speed, so "Fast", "Extreme" and "Optimized" are a goal and not only a guard against getting worse; (3) the unattended unlock of encrypted disks goes to a threat analysis before the first real server, since a key near the disks may let a machine stolen whole boot unlocked; (4) the offsite copy is a spec of its own, since without it "never lose data" covers only disk faults.

#### Evidence

- The disk benchmark, `task bench:disks`, measures a layout against disko with LUKS and btrfs and no options, on single-disk workstation scenarios; a difference counts only at 10% with all three runs better or worse (`claude_docs/code/modules/disks.md`, "Benchmark").
- Redundancy will be in the kernel: mirrors, or md parity over a check of each block, which costs writes (ADR 0036).
- No issue on the forge; no usage data.

#### Drivers, in order

Never lose data (a constraint of the owner); then always on; speed; space; what CI can verify (principle 18: a setting chosen for speed names the benchmark that fails when it loses it; principle 4).

#### The question

For changes (1) and (2) above, and anything else the owner's question exposes that the four changes miss, list every way to scope them as requirements and success metrics — what is measured, against what baseline, with what target, and who sets it when — each with its evidence and what it costs or risks, and which one you would choose and why. Product scope, not the technical design. Keep the reply under 400 words.

### Reply A

I read the files in the brief, plus `docs/benchmarks/disks.md` and `modules/disks/benchmark/measures.py:67-78`. I only read files, with Read and Bash (grep, sed, git). Nothing was written and nothing was run.

**(1) A dead disk seen in one command.** There is no baseline, since no server exists yet. A VM test measures it on each CI run, and the owner sets the scope now, in the spec.

| Scope | Target | Cost, risk |
| --- | --- | --- |
| A. Healthy or degraded | disk pulled: non-zero exit, state named | on site, the wrong disk pulled from a degraded mirror loses everything |
| B. A + the dead disk by serial, rebuild progress | named serial = pulled one | a serial in a VM: inferred |
| C. B + repaired blocks, last full check | a changed block shows as repaired | SMART left out: no VM shows it (inferred) |
| D. C, shown at every login | same | no push; shortens "unseen" without alerts |

**Choice: C as a must, D as a should.** A person on site swaps the disk by hand (spec, "Problem"), and "never lose data" is the first driver.

**(2) Speed as a goal.** `task bench:disks` measures it with server scenarios, after each merge.

| Scope | Baseline | Target, set by | Cost, risk |
| --- | --- | --- | --- |
| S1. Guard (today) | disko, no options | none 10% worse; first run | not a goal |
| S2. Overhead | same disk, no encryption or redundancy | ≥X% of it; owner, after /perf-analizza's first run | X is a guess until then |
| S3. Best candidate | each layout weighed (ADR 0036) | fastest that keeps the data; space breaks ties within 10%; /progetta | CI time beyond today's 30 min |
| S4. Felt by users | owner's hardware, network link | the disk never slower than the link | CI has no real hardware (`benchmarks.md`) |
| S5. While rebuilding | same layout, healthy | 4 KiB p99 ≤ k×; /perf-analizza | the spec marks it not measured |

**Choice: S3 plus S2, with S1 kept as the guard.** S3 turns the README order ("the most speed, then the most space") into a rule for choosing. S2 shows how far the layout is from the raw disk.
- Evidence: on NVMe the workstation layout writes programs 34% slower than disko, a trade accepted for space (`docs/benchmarks/disks.md`). On the server speed comes first, so under S3 that trade loses.
- Guardrail: R2 and R3 still pass.
- Limit: VM numbers mean something only relative to each other (the page header), so a gap under 10% cannot be read.

**What the four changes miss**
- The command must work while the data are unmounted (ADR 0035), and must tell a missing disk from a failed unlock.
- A bad block on the surviving disk only shows up during a rebuild, because R3 covers only blocks that are read. It needs a periodic full check, with its result in C (inferred).
- Nothing limits how long the server runs degraded without anyone seeing it; ADR 0035 calls its mitigation "a hope". A trigger for revisiting: if a degraded state is found more than N days late, the alerts come back. The owner sets N.
- The time to restore redundancy has no target; that is for `/sre-analizza`.

##### Critical Files for Implementation
- /home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-spec/monados/claude_docs/reports/specs/2026-12-19-the-disks-of-the-server.md
- /home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-spec/monados/claude_docs/decisions/0035-a-server-with-a-dead-disk-boots-reachable-with-its-data-unmounted.md
- /home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-spec/monados/modules/disks/benchmark/measures.py
- /home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-spec/monados/claude_docs/code/modules/disks.md

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: the ceiling as approved; the rank of Plan as its own row, named in the Summary | "Success metrics" | `work:` an approved change rewritten without a word |
| 2 | Accepted: marked not measured, above the 10% noise | `claude_docs/code/modules/disks.md`, "Benchmark", rerun | `held:` `.claude/skills/pm-definisci/SKILL.md` |
| 3 | Accepted: the door stays open in "To decide" | "To decide" | `held:` `.claude/skills/pm-definisci/SKILL.md` |
| 4 | Accepted: full; Plan ran | `claude_docs/critique.md` | `held:` `claude_docs/critique.md` |
| 5 | Accepted: counted with `wc -w`; the user raised the budget to 1400; the first report is 1447 | `wc -w`, rerun | `bar:` To decide 2 |
| 6 | Accepted: the Summary names it | "Summary" | — |
| 7 | Accepted: the answers left to the first report | "Problem" | — |
| 8 | Accepted: `/staff-pianifica` named | "Goals and non-goals" | — |

### Rebuttal

None: no finding was rejected.

## Sources

- systemd `v262.2`: `man/crypttab.xml:99`; the rest is in the first report and in ADRs
  0035 and 0036.
- `claude_docs/code/modules/disks.md`, "Benchmark".
  Tools: `gh` 2.107.0, `wc -w`; read 2026-12-19.
- Not read: the PR/FAQ of Amazon at its origin.
