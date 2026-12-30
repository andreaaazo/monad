<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Plan of the server and cloud roles, 2026-12-25

- Budget: 2800 words (the manager session, delegated by the user, 2026-12-25)
- Skill: /staff-pianifica
- Commit read: `933f2e1e`.
- Area: `claude_docs/reports/specs/2026-12-25-the-server-role.md` (S1 to S14, H1 to H13),
  `2026-12-25-the-server-role-on-every-hardware.md` (S15 to S19, H14 to H20) and
  `2026-12-25-the-cloud-role.md` (C1 to C19), beside it. What stands from the first spec of the
  server is in `2026-12-24-the-server-role.md`.

## Summary

- Today only the disks of a server exist: no role, no way in, a start from one disk, no installer.
- Thirteen increments, each one pull request, lead to where only the owner can go on: the server at
  home after 9, the cloud after 13; 14, BIOS at home, is optional.
- First: 4, the disks of a server measured, today; 1, the start of both roles; 2, the base they
  share.
- Settled: S8 ships before the first real server, S15 allows one list of drivers, each role has
  its own audits.

## What to launch, and when

`P` is `claude_docs/reports/plans/2026-12-25-the-server-and-cloud-roles.md`. Each number starts in
a new worktree from the default branch and ends with `/consegna`; a design ships with its first
increment, in the same worktree. A row starts once what it names is merged; "beside" is what may
run at the same time.

| Once merged | Launch | Beside |
| --- | --- | --- |
| nothing: today | 4: `/implementa claude_docs/reports/designs/2026-12-20-the-disks-of-the-server-4.md E, with S19 for the disks` | 1, 2 |
| this plan | 2: `/progetta P 2` | 1, 4 |
| this plan, #286 | 1: `/progetta P 1` | 2, 4 |
| the monthly check | 1: `/implementa <design of 1> 1` | 2, 4 |
| person 3 and 4 | 2: `/implementa <design of 2> 1` | 1, 4 |
| 1, 2 | 3: `/implementa <design of 1> 2` | 4 |
| 3, and proposals 2 and 3 of the audit of the tests | 5: `/implementa P 5` | 4 |
| 4, 5 | 6: `/progetta P 6`, then `/implementa <design of 6> 1` | 7, 8, 10 |
| 5 | 7: `/implementa <design of 1> 3` | 6, 8, 10 |
| 5 | 8: `/implementa P 8` | 6, 7, 10 |
| 5 | 10: `/implementa P 10` | 6, 7, 8 |
| 6, 7 | 9: `/implementa <design of 6> 2` | 8, 10, 11 |
| 7, 10 | 11: `/implementa <design of 1> 4` | 8, 9 |
| 1 to 9 | home gate: `/security-analizza the server role and what both roles share`, its fixes, `/sre-analizza prr the first server at home` | 11 to 13 |
| 11 | 12: `/progetta P 12`, then `/implementa <design of 12> 1` to `5` | 9 |
| 12 | 13: `/progetta P 13`, then `/implementa <design of 13> 1` | 9 |
| 10 to 13 | cloud gate: `/security-analizza the cloud role`, its fixes, `/sre-analizza prr the first cloud server` | – |
| 6, 13 | 14: `/progetta P 14`, then `/implementa <design of 14> 1` | – |

- `/progetta` where a critical part has more than one real solution and no ADR settles it: 1, the
  start; 2, what listens; 6, many disks erased; 12, another way to install; 14, "to design" in ADR
  0089. ADRs 0079 and 0088 settle 5; 0083 to 0086, 10.

## Gap

An *ESP* is the partition a firmware starts from; the *seal* signs what GRUB, the program of the
menu, reads. A *placeholder* is a host with invented data.

| Spec | State | Evidence |
| --- | --- | --- |
| "Server disks": any disks, one dead, a corrupted block | done in VMs, but the monthly check, in flight, and the benchmark, never written | `modules/disks/server.nix`; four tests in `modules/disks/vm-test/` (verified) |
| Installed from the ISO: H4 to H7, H9, H13, H14, S13 | missing: the installer knows one main disk and no list of groups | `installer/program/schema.nix`, `listOf`; `internal/machine/machine.go:141` (verified) |
| Only its owner gets in: S1 to S5, H12 | missing | no `openssh` in `modules/`, `core/`, `roles/` (verified) |
| Back alone: H1 to H3, H8, S11, S12, H15 | partial: the stick opens the disks; one ESP is signed; three wrong passphrases end the start | `modules/boot/loader.nix:31`; the first spec, "Problem" (verified) |
| An update undoes itself: S7, S8, C9 | missing; a start tried once works on one ESP, with Secure Boot on | `modules/boot/vm-test/steps.py:240`; `claude_docs/code/modules/boot.md`, "Open points" (verified) |
| Nothing it does not use: S6, S9, S10, S14 | missing: the role is empty | `roles/server.nix:12` (verified) |
| Any hardware: S15 to S19, H16 to H20 | missing, but the cipher of H17, in #286 | the spec of the hardware, "Problem" (reproduced) |
| "Cloud": C1 to C19 | missing: no role | `roles/default.nix` (verified) |

## Conflicts

1. **ADR 0078 ships S8 after the first real server**; the manager session puts the audits, so that
   server too, after S8. S8 touches `modules/boot` and `modules/nix`, the installer neither: both
   are built at once. Recommended: S8 first, so no update of a real server needs a screen at
   hand. "To decide" 1.
2. **S15 against H17.** S15 refuses a slice that names a driver. H17 wants a server to start with a
   new disk card before its report is written again, so with drivers the report does not name;
   the list of nixpkgs has no SAS card of today, neither `mpt3sas` nor `megaraid_sas`
   (`nixos/modules/hardware/all-hardware.nix`, read). Recommended: S15 allows one list of the
   drivers of disk cards, the same on every server, since it is no value of a machine. "To
   decide" 2.
3. **The benchmark of the server's disks is in none of the three specs.** It can still choose
   parity for the large data (ADR 0036) or another journal (ADR 0041, "Risks"): the format of the
   first real server, a one-way door. So it is increment 4.
4. The merge gate waits for the longest test of a changed slice, 13 to 15 minutes today (#282,
   #286). Each new one here holds 12, or is split, or every later change of `modules/boot` and
   `modules/disks` pays for it.

## Dependencies

```text
1 start, 2 base -> 3 faults and other parts -> 5 server role
4 disks measured, 5 -> 6 installer;  5 -> 7 update;  5 -> 8 any hardware;  6, 7 -> 9 after it
1 to 9 -> home gate -> the first real server
5 -> 10 cloud role;  7, 10 -> 11 cloud update -> 12 cloud installation -> 13 BIOS
10 to 13 -> cloud gate -> the first real cloud server;  6, 13 -> 14 BIOS at home
```

| Together | Files of each |
| --- | --- |
| 1, 2, 4 | 1 `modules/boot`, `modules/disks/server.nix`; 2 new slices, `modules/users`, `modules/network/firewall.nix`, `roles/people.nix`; 4 `modules/disks/benchmark`, `scripts/bench` |
| 6, 7, 8, 10 | 6 `installer`; 7 `modules/boot`, `modules/nix`; 8 a new test and a benchmark; 10 `roles`, `hosts`, `contracts/host`, `modules/disks` |
| 9, 11 | 9 `installer`; 11 `modules/boot`, `modules/nix` |

- All share lists (`modules/default.nix`, `tests/default.nix`, `flake-modules/vm-tests.nix`), the
  generated `docs/options.md` and the register, which `/consegna` merges; nothing else was found.
- The monthly check changes no format (its diff of `modules/disks/server.nix`), so 4 does not wait
  for it; 4 keeps it from running while it measures.
- When 4 changes the format, that change is a work of its own, after 1 and before 6.
- 1 proves a start as far as the login. "S1 holds", which H1, H2 and H8 ask too, is read by 3, in
  the same test, since S1 is in 2.

## Plan

Lines are an estimate, tests and docs included, from the merged works: `replace` 1900, the seal
1800, `join` 1100, the state of the sets 1000, the person 1150. "CI" is what each run of monadOS
gains, in minutes of runners. Level: full, but 8, normal.

| # | Delivers by itself | Door | Lines | CI |
| --- | --- | --- | --- | --- |
| 1 | A server starts from any of its disks, one dead, Secure Boot on: H1, H2, H8; the room for BIOS. Holds the one design of the start | one-way once a real disk is formatted | 950 | slice `boot-server`, 12 |
| 2 | The base of both roles: one way in, by key, no sleep, a journal with limits: S1 to S5, S11, S14, H12 | two-way; the real key is the owner's | 900 | slice `ssh`, 7 |
| 3 | It comes back alone after a fault, or with other parts inside: H3, S12, H15 to H17, S17 | two-way | 850 | `boot-server`, 4; slice `network`, 4 |
| 4 | The disks of a server measured, parity too, their format confirmed or changed by an ADR: S19 for the disks | one-way, as 1 | 700 | a benchmark of its own, 35 |
| 5 | The server role and its placeholder, evaluated, started, refused by the installer: S6, S10, S15, S16, the reports of H19 | two-way | 950 | `test:host`, 6 |
| 6 | A server installed from the ISO, on the least machine: H4, H5, H14 but its update, S13, K7, "Least" of H19 | one-way on a real disk: the owner's | 1000 | a job of its own, 38 |
| 7 | An update from the PC, that undoes itself unless confirmed twice: S7, S8, H14 and S13 once updated | two-way | 850 | slice `update-home`, 12 |
| 8 | The proof on any hardware: S9, S18, the rest of S19, "Wide" of H19 | two-way | 800 | slice `server-wide`, 12; a benchmark, 5 |
| 9 | What follows an installation: identity on the screen, files in a pull request, repair, a lost PC, the steps: H6, H7, H9 to H11, H13, H20 | two-way | 800 | in the job of 6, 5 |
| 10 | The cloud role and its placeholder, by UEFI and DHCP: C1, C7, C8, C12, C18, K6, K8 | the name `cloud` (ADR 0083) | 900 | `test:host`, 6 |
| 11 | The update in the cloud, with no restart, at 2 GB: C9, C13, C17 | two-way | 450 | slice `update-cloud`, 12 |
| 12 | A cloud server installed from the PC, with no ISO: C2 by UEFI, C3 to C6, C10, C14, half of C11 | two-way; a real machine is the owner's; 4 of its design, which writes a disk, needs the `notYet` of 3d | 5100, in 11: 2 is `look`, which only reads, in two, then `reach`, in two; 3 is in three | slice `cloud-uefi`, 12 |
| 13 | The same by BIOS, with static addresses: C2, C11, C16; C15 and C19 are of its gate | two-way | 800 | slice `cloud-bios`, 12 |
| 14 | A PC with BIOS alone at home: H18, a should | two-way | 500 | an installation, 20 or more |

- Thirteen pull requests take `main` about 3 hours and a quarter. No other two neighbours stay
  under 1000 lines: 11, the only short one, would make 1300 with 7, 1350 with 10, 1400 with 12.
- 5 of the 8 past works on the disks and the start passed 1000 lines, so some may be cut: 1, H8 to
  3; 5, S15 to 8; 6, S13 to 9; 7, S7 and S8 apart; 12, C10 to 13.
- About 180 minutes of runners more, on 198 today; the longest job stays near 42. That of 6 builds
  the ISO again, 18 minutes, for an installation of about 20 (log of run 51689207228). To try in 6,
  not promised: an image handed from one job to the other, if it arrives sooner than it is built.
- The benchmark of 4 has its own row in the matrix of `monados.yml`: in `bench:disks`, 42 minutes
  today, it would pass its limit of 80 (`modules/disks/benchmark/machines.nix:262`).

### Why this order

Drivers, in order: the homelab first (the user, 2026-12-24); what others wait for; one-way doors
early; few merges, one at a time.

| Option | Homelab | Others wait | Doors early |
| --- | --- | --- | --- |
| The order given, one by one | after both roles | each for the one before | the benchmark missing |
| **This one** | after 9, no cloud work before it | three start together, then four | the format settled by 4, before 6 |
| The cloud first: 1, 2, 3, 5, 7, 10, 11, 12 | after 12 at least | the same | a paid machine is the owner's |

- It changes the order given in two points: the cloud role may start with the installer but holds
  back nothing of the home; S8 is built beside the installer.
- 1: the riskiest assumption of the server, a start with nobody there, and A4, the way back of a
  version that lost its own. The design tries A4 first; if it fails, back to the manager session
  before a line is written. Stop too if 1 is not merged by 2027-01-31, as the first spec says.
- 2: both roles need it.
- 3 after 1, for its machine with many disks, and after 2, for S1.
- 4: a format changed before a real server is a line in an ADR; after, a reinstall.
- The strongest case for another order, the cloud first: eight increments against nine, no stick, no
  set of disks, no ISO. Kept out: the first driver, and a machine only the owner can rent.
- Wrong if the audit of the tests is not merged when 5 starts: 5 and 6 then wait or conflict.

### What is left to the owner

In person, and only these; every increment ships without them:

1. The machine: its facts by `installer prepare`, which erases nothing, and a USB port for the
   stick.
2. The yes to erasing its disks, after the home gate.
3. Their real SSH key in the public repo, after `/security-analizza`, or an authority that signs
   it.
4. Renting a machine in the cloud, with the yes to the unlock at the console, to what the provider
   sees and to the cost (C19).
5. To confirm: the four assumptions of the first spec, no repo in `/persist/monad` on a server, BIOS
   at home (ADR 0089), the lines of `README.md` on "Tailored Build", "Volatile Logs" and "Mount
   Options".

## To decide

Answered on 2026-12-25 by the manager session, which the user delegated.

1. When does S8 ship? Before the first real server, beside the installer (recommended); or after
   it, as ADR 0078 says, with a screen at hand for each update. Answer: before, ADR 0091.
2. S15 against H17: S15 allows one list of the drivers of disk cards, the same on every server
   (recommended); H17 leaves out a changed card; or the report is written again before the card is
   changed. Answer: the one list. S15's test allows that file alone, from 5.
3. The audits: one pair for each gate (recommended), or one after 13. Answer: one for each.
4. The second installation from the ISO: in the job of today, 42 minutes to about 67 (recommended),
   or in its own. Answer: its own. The run on `main` ends with its longest job and holds the merges
   (ADR 0051); 18 minutes of runners in parallel hold nobody.
5. The proposal for `.claude/skills/staff-pianifica/SKILL.md`, "Phase 4", after the first point:
   "Trace each increment through the ones it needs: every criterion it claims can be met with those
   alone, no gate waits for work it does not use, and each count of increments is read from that
   column." It would have caught findings 1, 2, 5, 7 and 8. Recommended: add it. Open: the manager
   session weighs it with the others; it holds nothing back.

## Independent critique

- Level: normal, since its order decides what the owner builds next.
- Critic: `.claude/agents/critic.md`.
- Count: 9 findings: 9 accepted, 0 rejected, 0 to decide. Cost: 162707 tokens, 2 minutes.

### Brief

Find what is wrong. Each finding with evidence anyone can rerun.

The work: a draft plan, `claude_docs/reports/plans/2026-12-25-the-server-and-cloud-roles.md`, in the worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/roles-plan/monados` (work from there; paths below start from it). It is not committed. "PENDING" marks what is written after you: the budget, the answers, this critique.

The request, as given: one plan for the server and cloud roles, from three specs. The user wants both roles implemented completely and well, respecting the design characteristics, with one placeholder host each, a clean setup ready to build a homelab on; the server works on any hardware. An order was given, to change only if the evidence says otherwise: one design of the start of both roles; the shared base; the two roles and two placeholder hosts; the installer and its test from the ISO; the automatic return to the previous version; at the end `/security-analizza` and `/sre-analizza prr`. For each step: what it delivers by itself, what it depends on, which steps can go in parallel in different worktrees without touching the same files, estimated lines (under 1000 with tests), new CI tests with their minutes, the exact command. `main` takes one pull request at a time, about 15 minutes each: fewer pull requests, each useful by itself. One-way doors that are the user's alone: formatting the disks of a real server, creating or paying for cloud machines, their real SSH key in the public repo; the plan goes as far as it can without them and says what is left to them. In flight: #286 (the cipher of H17); the person work, increments 2 to 4, before the code of the roles; the monthly checks of the server's disks; an audit of the tests that will change the installer and the protections of the accounts.

Read first:
- `CLAUDE.md`, `README.md` (whole), `claude_docs/principles.md`
- `claude_docs/reports/specs/2026-12-25-the-server-role.md`, `2026-12-25-the-server-role-on-every-hardware.md`, `2026-12-25-the-cloud-role.md`, and what they keep of `2026-12-24-the-server-role.md`
- `.claude/skills/staff-pianifica/SKILL.md`, what a plan must hold, and the flow in `claude_docs/skills.md`

The bar:
- `claude_docs/principles.md`
- the design characteristics and specs of `README.md`
- the register `claude_docs/decisions/README.md` and the ADRs in force it names, above all 0036, 0039, 0041, 0051, 0054, 0078, 0079 and 0083 to 0089
- `.claude/skills/revisiona/checklist.md`, "Reversibility and blast radius" first

Beside the bar: does the plan read the `README.md` as it is, no less and no more, and does its order hold? Is every requirement S1 to S19, H1 to H20 and C1 to C19 carried by one increment, in an order its spec and the ADRs allow? Do the increments said to be parallel really touch different files? Do the commands name skills that would accept them as the flow says? Do the numbers follow from what they cite?

Works in flight are readable with `git show <branch>:monados/<path>`: branches `worktree-person-and-machine`, `worktree-server-disks-checks`, `worktree-quality-audit`, `fix/open-adiantum-with-aes`. The forge is read only, with `gh`.

Rules: no `WebFetch`; no long test, no build of a system, no virtual machine; nothing written in the working tree (scratch files only in a new folder of `/home/andreaaazo/.claude/jobs/26cb4113/tmp`); git reads only, inside this worktree.

Reply in at most 400 words: the findings ranked, each with its severity (blocking, important, minor), the evidence (`file:line` or the command and what it prints), how sure you are (verified, reproduced, inferred), and what would fix it. Say what you checked and found right in one line. Do not pad: if little is wrong, say so.

### Reply

- Given: the draft plan, the specs, the ADRs, the skills, the four branches and read-only `gh`. Not given: the budget, the answers and this critique (PENDING). The brief named no conclusion.
- Tools: Read, Bash, WebSearch (unused), SubagentHandback.
- Past 400 words: no important finding was dropped; 2 minor ones were (the cuts already expected make "thirteen pull requests" low; 13 is in the design of 1 in one table, of 12 in the other).

"plan" is the draft; "server" and "hardware" are the specs of 2026-12-25.

| # | Finding, and its fix | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | The home server waits for the cloud role: the home gate needs 1 to 11, and 9 and 11 both need 7. "To decide" 3 is asked on the opposite premise. Fix: split off the cloud halves of 9 and 11, or correct the premise. | important | plan:98, 100, 101 against plan:180 | verified | 9 and 11 startable without 7 |
| 2 | Increments 8 and 10 cannot close what they claim, because both may ship before 9. S13 needs a machine "then one updated" and the lost-PC way of S7. H14 needs an update at 4 GiB; 9 names only C17, at 2 GB. H9's steps hold the way of S7. Fix: move those parts to 9, or put 10 after 9. | important | plan:78, 97-99; server:120-123, 142-143; hardware:111 | verified | an update path existing before 9 |
| 3 | Some commands start `/implementa` where it must stop for want of a design. For 14, ADR 0089 itself says the BIOS ISO is "to design". 8 formats many disks in a critical part, with no design named. Fix: `/progetta` first for 14 and 8, and check 2, 6, 7 and 10. | important | plan:122-132; `implementa/SKILL.md:23-24`; ADR 0089:58; `overview.md:62-69` | 14 verified; 8 inferred | a design or ADR settling each |
| 4 | No increment names its door, which the skill asks for twice. The table hides the partition room (1), the disk format (4, 8) and the name `cloud` (7). Fix: a "Door" column. | important | plan:88; `staff-pianifica/SKILL.md:124, 156` | verified | – |
| 5 | S19 sits in 4, before the server's other slices exist. It covers every slice of a server, and its spec puts it at step 3. The command also runs only design increment E, which never mentions S19. Fix: 4 takes the disks' part, 11 the rest, and the command says so. | important | plan:93, 123; hardware:94, 177; `designs/2026-12-20-the-disks-of-the-server-4.md:253` | verified | – |
| 6 | "The longest job becomes the ISO, about 67" is wrong. ADR 0036 puts the server scenarios in `task bench:disks`: 42.5 + 35 is about 78 minutes, against a test limit of 80 and a job limit of 90. Row 14 then adds 20 to the ISO: about 87. Fix: a benchmark job of its own; recount. | important | `gh run view 51689207228 --json jobs`; `modules/disks/benchmark/machines.nix:262`; `monados-benchmarks.yml:60`; ADR 0036:70; plan:105-109 | limits verified; sum inferred | E in its own job |
| 7 | "Four start today" is false: 1, 2 and 4 wait for open work, so only 3 can start. This is the first driver of the chosen order. | important | plan:23, 142 against plan:65, 90-93 | verified | those works merged |
| 8 | The cloud-first option is miscounted. It lists five increments, but by the plan's own "After" column 12 needs ten: 1, 2, 3, 5 to 10 and 12. Fix: recount, or show which dependencies fall away. | important | plan:143 against plan:90-102 | verified | – |
| 9 | "Each pair shares only lists" is doubtful. 1 changes the partitions in `modules/disks/server.nix`, whose format 4 may change. H12 (2) and H15 (3) both concern `modules/network`. Fix: name the files of each; hold any format change of 4 until 1 merges. | important | plan:78-80; `modules/disks/server.nix:494-530`; `modules/network/{firewall,addresses}.nix` | inferred | file lists that do not meet |

- Runner-up: a home-only path, 1 to 6, 8, the home half of 9, then 10 and 11, with 7 after the gate. It reaches the homelab sooner, which is the plan's own reason for refusing the cloud first.
- Right as it is:
  - Every S, H and C number is assigned to an increment or a gate; the faults are in the order.
  - S8 before the first real server is rightly put as a conflict with ADR 0078.
  - S15 against H17 is real: `all-hardware.nix` has no SAS driver.
  - The CI baseline holds: 25 jobs, about 198 minutes, longest 42.8.
  - The ISO build takes about 18 minutes and its test about 20, by the log.
  - The one-way doors left to the owner match the request.
  - The audits come before each real machine, as C19 asks.

### Verdicts

The reply numbers the increments of the draft. In the plan 3 is split in 2 and 3; 5 is in 3; 6 is 5;
7 is 10; 8 is 6; 9 is split in 7 and 11; 10 is 9; 11 is 8. After the verdicts, as the manager
session asked: 3 and 5 of the draft joined their neighbours, and the table of what to launch went to
the top. No critic read those two changes.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: the update is split, home in 7 and cloud in 11; the home gate needs 1 to 9 and no cloud work; the runner-up of the critic is now the order | the "After" column of the draft, reread | `bar:` the line of "To decide", 5 |
| 2 | Accepted: S13 and H14 "once updated" are in 7; 9, with the steps and the lost PC, waits for 7 | S7, S13 and H14 of the specs, reread | `bar:` the same line |
| 3 | Accepted: `/progetta` for 2, 6, 12 and 14; for 5 and 10 the ADRs that settle them are named, 9 follows the design of 6 | `implementa/SKILL.md`, the list of "Stop"; ADR 0089, "Risks": "to design" | `held:` `.claude/skills/implementa/SKILL.md` |
| 4 | Accepted: the column "Door" | the draft had none | `held:` `.claude/skills/staff-pianifica/SKILL.md`, "Phase 4" |
| 5 | Accepted: S19 for the disks in 4, named in its command, the rest in 8 | increment E of the design does not name S19 | `bar:` the same line |
| 6 | Accepted: a row of its own in the matrix; the times counted again; the ISO of 6 has its own job | run 51689207228: disks 42 minutes; `machines.nix:262`: 80 minutes; `monados-benchmarks.yml:60`: 90 | `work:` two limits, one of the test and one of the job |
| 7 | Accepted: each increment waits in the table for what it needs; 4 alone starts today, the designs of 1 and 2 once this plan is merged | `gh pr list`: #286 open; the diff of the monthly check, which changes no format | `bar:` the same line |
| 8 | Accepted: eight increments, against nine for the home; the dependencies that fall away are named | the "After" column, counted | `bar:` the same line |
| 9 | Accepted: the files of each increment that goes with others; H12 and H15 no longer go together; a change of format is a work after 1 | `modules/network/`: `firewall.nix` and `addresses.nix` are two files; the partitions are in `modules/disks/server.nix` | `work:` the files of four slices |

The two minor findings the reply names are in the plan: some increments may be cut, so more than
thirteen pull requests; 13 has one design, that of 12.

### Rebuttal

None: no finding is blocking, and none is rejected.

## Sources

- The three specs, the first spec of the server, the study
  `claude_docs/reports/studies/2026-12-24-the-best-server-and-cloud-roles.md`, the design
  `claude_docs/reports/designs/2026-12-20-the-disks-of-the-server-4.md`; ADRs 0036, 0039, 0041,
  0051, 0054, 0078, 0079, 0083 to 0089, and 0091, written here; the docs of `modules/`, `core/`, `roles/`, `hosts/`,
  `people/`, the installer and the tests, at `933f2e1e`.
- The works not yet merged, read on 2026-12-25 with `git show`: `person-and-machine` at `7bb7c578`,
  `server-disks-checks` at `99103a86`, #286 at `28695665`, `quality-audit` at `b2980bf4`.
- CI, with `gh`: run 51689207228 of monadOS, its jobs and the log of its ISO; the checks of #282,
  #284, #285, #286 and #289.
- nixpkgs `23bf3288`: `nixos/modules/hardware/all-hardware.nix`, `facter/disk.nix`.
- Not verified: every estimate of lines and minutes; how many jobs GitHub runs at once for this
  account, now that a run has about ten more; A4.
