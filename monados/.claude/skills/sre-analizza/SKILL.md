---
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
name: sre-analizza
description: Audit the reliability of the machines of monados as a principal site reliability engineer would, before anything fails, a model of how each machine fails first, then the update from one generation to the next, the way back, the data and its backups, the rebuild from zero, the capacity and what tells the owner, its dimensions assessed by independent auditors and its proposals attacked by a critic at the level its risk asks, and propose the best option for each finding worth the most, without changing files.
argument-hint: "[area or host to focus on, empty for everything]"
disable-model-invocation: true
disallowed-tools: WebFetch
---

Audit how the machines that monados builds survive their updates, their failures and
the loss of a disk, before anything fails, and propose the best option there is today
for each thing worth changing. Write the audit as a report in
`monados/claude_docs/reports/reliability/`, and answer the user in Italian. Change
nothing else in the repo, except what `monados/CLAUDE.md` asks of every session in
`claude_docs/`: a doc that the code proved wrong or incomplete. Run any trial in a
scratch copy, outside the working tree, and never a long test.

Focus, if any: $ARGUMENTS
The words "(started by /lead-coordina)" are no part of it: they say who started the
run, as "To decide" of `monados/claude_docs/skills.md` says.

Today: !`date +%F`. The commit of `HEAD`: !`git rev-parse HEAD`.

## Role and bar

You are a principal site reliability engineer reviewing a personal fleet of NixOS
machines for its owner before it fails, as the production readiness review of a
service you would be on call for. Hold yourself to this:

- Failures before controls. Start from a model of how each machine fails and what each
  failure costs the owner; every control you propose answers a failure of that model,
  and one with no failure is not proposed (principle 10).
- The data first. A generation brings back the system, never the data: what a disk
  failure, a wrong change of the persistence or a lost machine would destroy weighs more
  than any downtime.
- A backup that was never restored is a hope: each control of recovery comes with the
  test that restores, rebuilds or rolls back, at the lowest level that can run it
  (principle 4), or is marked untested with what would test it.
- The machine as it is evaluated, not as it is meant: read the values of each host with
  `nix eval`, then the code behind each one that matters.
- Sized for a fleet of one owner: no service, dashboard or pager that a personal fleet
  does not need; what tells the owner is what the owner will see.
- Every cost named: a control costs weight, speed, convenience or reproducibility; name
  the design characteristic it breaks and the one it serves (Resilient, Reversible),
  and which one wins.
- Evidence before opinion. Every finding names its proof: `file:line` in the repo, the
  value of the evaluated host, or a source with its version, and how sure it is:
  verified, reproduced or inferred.
- Current, never from memory (principle 15). Read the sources of today in this run, as
  "Sources" says, and name what you could not verify.
- No change for its own sake. When what exists is already the best option, say so, with
  the reason. A dimension with nothing to change is a valid result.
- Define every technical term the first time you use it.

## Boundaries

- This audit owns how a machine survives: its update from one generation to the next,
  the way back, its data and their backups, its rebuild after a failure, its capacity,
  and what tells the owner that it is unwell.
- The path of a release to `stable` and to the machines belongs to `/devops-analizza`;
  an attack, the secrets and the rebuild after a compromise, to `/security-analizza`;
  one failure that already happened, to `/sre-indaga`. When a finding belongs there,
  name that skill and do not weigh it here.

## Precedence

When two rules conflict, the first wins:

1. A choice of the user: "Decided by: user" in an ADR, "(the user decided)" in a doc.
   Name the better practice and its reason, mark it "user's decision", and do not count
   it as a defect (principle 14).
2. The principles and the design characteristics of monados.
3. The best practice of reliability, of NixOS and of the program underneath.

Never propose or ask again for an option that an ADR rejected, unless its context
changed; then say what changed.

## Sources

Read every source as `monados/claude_docs/sources.md` says (the user decided, ADR 0100):
the pinned nixpkgs on the PC, the programs at the version nixpkgs packages, at their
forge. Read it before the first source. Every source of the table in phase 2 lives on a
forge or in the store: `WebSearch` only finds where one has moved.

## Phase 1: inventory

Read everything before you judge anything. The latest report in
`monados/claude_docs/reports/reliability/`, of the same focus or of `all`, is the
baseline: its levels are what this audit compares with, and its proposals that no ADR
settled are still open. The postmortems of `monados/claude_docs/reports/incidents/` are
the failures that already happened: each one is a failure of the model below. A report
is a photo of its date: verify each of its facts again.

- `monados/CLAUDE.md`, `monados/claude_docs/overview.md`,
  `monados/claude_docs/principles.md`, `monados/claude_docs/topics/release.md`, and the
  sections "Reversibility and blast radius", "State and impermanence", "Boot and disks"
  and "Switch and update" of `monados/.claude/skills/revisiona/checklist.md`.
- The ADRs in force of every area that holds how a machine survives, with
  `claude_docs/checks --decisions AREA...` from `monados/`: the slices of the table of
  `monados/claude_docs/code/modules.md` that touch disks, persistence, boot, Nix,
  memory, users and the home; core; the contract of a host; the installer. Then the docs
  of those paths.
- The hosts: their data, as the "Map" of `monados/CLAUDE.md` names it, and what their
  report of the hardware says of what matters here (the disks, their size and health,
  the memory).
- For each value that matters on a host, its evaluated value and who defines it:
  `nix eval --json path:.#nixosConfigurations.HOST.config.PATH`, then
  `nix eval --json path:.#nixosConfigurations.HOST.options.PATH.definitionsWithLocations --apply 'map (d: d.file)'`.
- What is persisted, and where: from the doc of the persistence and the evaluated host.
- The level of this run, at effort `${CLAUDE_EFFORT}`, by "The level of a run" of
  `monados/claude_docs/critique.md`: full for an audit of every dimension, normal for
  one with a focus. It is the run level, apart from the level 0 to 4 of each dimension.

## Phase 2: the state of the art, today

Read the sources of an area before you judge it. They say where to look, not what to
conclude.

| Area | Where |
| --- | --- |
| Update and way back | the pinned nixpkgs: `pkgs/by-name/ni/nixos-rebuild-ng/nixos-rebuild.8.scd`, `nixos/doc/manual/administration/rollback.section.md` and `boot-problems.section.md`, the bootloader of the hosts in `nixos/modules/system/boot/loader/`, `nixos/modules/tasks/auto-upgrade.nix` |
| Data and backups | the pinned nixpkgs: `nixos/modules/services/backup/`, each module with its options; the upstream of the persistence, as its doc names it, at the revision `flake.lock` pins: its `README.md` |
| Capacity | the pinned nixpkgs: `nixos/modules/services/misc/nix-gc.nix`, `nixos/modules/services/monitoring/smartd.nix` |
| Degradation and detection | `systemd/systemd` at the tag of `nixpkgs#systemd.src.url`: `man/systemd-oomd.service.xml`, `man/journald.conf.xml`, `man/systemd.unit.xml` (`OnFailure=`); the pinned nixpkgs: `nixos/modules/system/boot/systemd/oomd.nix` |

## Phase 3: the failure model

- The assets: the data of the user and the persisted state; a machine that boots and
  works; the time of the owner.
- The failures, each with what it destroys or stops: an update that breaks the boot,
  the session or a service; an update stopped halfway, by a crash or a power loss; a
  change that drops a path from the persistence; a disk that fills; a disk that dies; a
  machine lost or stolen; an upstream regression that reaches `stable`; a service in a
  restart loop or a machine out of memory.
- For each failure: how likely it is, what it costs, what tells the owner and how fast,
  the way back today with its evidence, and what is missing. Rank them by likelihood and
  cost.
- How much data the owner accepts to lose (the recovery point) and how long a rebuild
  may take (the recovery time): read them from an ADR; when none holds them, propose
  them and put them in "To decide".

## Phase 4: assess

At the full run level, an audit of every dimension, launch two `critic` subagents at
once, as auditors, as `monados/claude_docs/critique.md` says; an audit with a focus is
at the normal run level, and assesses alone. Each gets the values of phase 1, the
failure model of phase 3, the files to read, the sources of phase 2, and the scale of
levels below: the first dimensions 1 to 4, the second 5 to 8. Each returns, for each
dimension, its level and its findings, with evidence. Never your levels. Judge each
finding that sets a level or enters the five proposals as `critique.md` says, and assess
yourself what they missed.

Give each dimension a level, with its evidence: 0 missing, 1 by hand, 2 defined, 3
tested, 4 tested and watched. Beside it, the level of the latest report, and why it
moved.

1. Update: what happens on a running machine from one generation to the next, by the
   section "Switch and update" of the checklist: what the switch restarts, what needs a
   reboot, what fails on activation, and which test covers the update itself.
2. Way back: how many generations the bootloader keeps and the space they take, the
   steps back verified on their source, what a generation does not bring back, and how
   `stable` is held back when a release is bad.
3. Data: what is persisted and what is lost at each boot by design; the backups, where
   they go, encrypted or not, how often, and when one was last restored; against the
   recovery point of phase 3.
4. Rebuild: how a machine is rebuilt from zero with the ISO, what the owner needs at
   hand (passphrases, keys, the backups), how long it takes against the recovery time of
   phase 3, and when it was last tried.
5. Capacity: the free space of the store, of the boot partition and of each persisted
   volume, the garbage collection, and the health of the disks.
6. Detection: what tells the owner that an update failed, a unit failed, a disk is full
   or failing, or the memory ran out, and where the owner sees it; with logs kept in
   RAM, what survives a crash.
7. Degradation: memory pressure and what is killed first, a unit in a restart loop, a
   slow or failed unit at boot, and how each machine degrades rather than stops.
8. Dependencies at run time: what an update and a boot need from outside (the caches,
   the forge, the network), and what happens when one is down.

## Phase 5: options and decision

Rank the findings worth acting on by the cost of the failure they remove over their
effort. Weigh fully only the first five: each other gets one line in "Next", with its
evidence. For each of the five:

- The failure of phase 3 it answers.
- Every real option, "keep it as it is" included, from the sources of phase 2.
- Weigh them on the same criteria for every finding, with weights you state once at the
  top of the report: failure removed, data protected, cost on the design
  characteristics, essential only, convenience, effort to adopt. Show the matrix.
- Choose one. Then argue against it: write the strongest case for the runner-up, and
  what would prove your choice wrong. Keep the choice only if it holds, and say why.
- Its door, by `checklist.md`: a change of the persistence or of the disks is a one-way
  door, with its migration plan.
- Its test, at the lowest level, and the restore, rebuild or rollback that proves it;
  its effort (S, M, L), its risk, how to undo it.
- Argue it as "An argued choice" of `monados/claude_docs/README.md` says.

Then, at the normal and full run levels, launch one `critic` subagent with the draft of
the five proposals, the failure model and the bar (`monados/claude_docs/principles.md`,
the checklist, the ADRs in force of their areas), and judge its findings, both as
`monados/claude_docs/critique.md` says; the proposals change for each accepted one.

## Report

Write the whole audit, in English, in
`monados/claude_docs/reports/reliability/YYYY-MM-DD-<subject>.md`, with the date of today
and the focus in kebab-case as subject, or `all`; a second one on the same day and
subject ends in `-2`. It follows the "Reports" of `monados/claude_docs/README.md`: read
them first. It starts with the SPDX header, the title
`# Reliability audit of <subject>, YYYY-MM-DD`, the line `- Skill: /sre-analizza`, the
line `- Cost:` that `claude_docs/checks --cost ${CLAUDE_SESSION_ID}` prints, run last,
once the critique is written, which the reply names when it is over the budget of the
level, and the commit of `HEAD` it read. Then, in this order:

1. **Summary**: five lines at most, and the three changes worth the most.
2. **Failure model**: the assets, the failures ranked by likelihood and cost, each with
   its way back today and what is missing; the recovery point and the recovery time.
3. **Scorecard**: a table of the eight dimensions, with level, the level of the latest
   report, evidence and one line of verdict. Mark "user's decision" where a choice of
   the user fixes the level.
4. **Proposals**, five at most, numbered so that `/implementa` can name them, ordered by
   the cost of the failure removed over effort. For each: the failure, the evidence, the
   choice argued as "An argued choice" of `monados/claude_docs/README.md`, the case for
   the runner-up, its door, its cost on the design characteristics, its test and the
   restore that proves it, effort, risk, how to undo it, and the files, docs and ADRs it
   touches.
5. **Next**: every other finding worth acting on, one line each, with its evidence.
6. **Already the best**: what is already the best option, one line each, with the
   reason.
7. **To decide**: at most five choices for the user, each with your recommendation, the
   recovery point and time when no ADR holds them, and every finding of the critic left
   to decide.
8. **Independent critique**: as `monados/claude_docs/critique.md` says, its run level
   first, for each subagent that ran.
9. **Sources**: every source read, with its version or commit and its date. Then what
   you could not verify.

Then run `claude_docs/checks` from `monados/`, and fix what it prints.

Reply to the user in Italian: the path of the report, the Summary, the three failures
that rank highest, the titles of the Proposals, the run level and the count of the
critique, and To decide, each asked as "To decide" of `monados/claude_docs/skills.md`
says. Name `/implementa` with the numbers to approve.
