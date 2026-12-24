<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Spec of the server role, 2026-12-25

- Budget: 2700 words (the manager session, delegated by the user, 2026-12-24)
- Skill: /pm-definisci
- Commit read: `6559d93b`, which holds the study
  `2026-12-24-the-best-server-and-cloud-roles.md`; the first spec is
  `2026-12-24-the-server-role.md`.

## Summary

- Problem: unchanged. The study compared the first spec with the best server systems, and
  the user wants both roles whole, by the design characteristics.
- Scope: the same server, whose update is tried before it stays, and which holds only what
  it uses. What is not here stands as in the first spec.
- Riskiest assumption: unchanged, the start with nobody there; then A4, the way back from a
  version that lost its own.
- Level: full: what listens, keys and the start change, with a second one-way door.

## Problem

As in the first spec, with what the study measured on a trial server, built and never
started:

- One address that opens 150 connections and never logs in keeps the owner out: in 0 times
  of 8. Wrong attempts are refused by default.
- Two sockets for SSH listen inside the machine, unseen by a scan.
- The third wrong passphrase ends the unlock; a panic stops the machine for good.
- Whoever evaluates the flake keeps the whole repo in its store, and the installer copies
  it too (`install.go`).
- It holds 2111 MiB at home, 1223 in the cloud, and does not use hundreds.

The answers of the interview stand, still to be confirmed by the user.

## Press release and FAQ

The press release stands. In the FAQ:

- An update locks me out? It undoes itself: a new version stays only after you confirmed
  it twice, once running and once restarted.
- When do I need its screen? To install it, without the stick, or until S8 ships. A kernel
  that hangs wants only someone to turn the machine off and on.
- I lose my PC? A written way updates and repairs the server from another machine.
- Internal: each update asks two commands and a restart, and the second trial of S8 has no
  design yet.

## Goals and non-goals

G1 to G4 stand. The non-goals too, but one: a version that does not start is now undone
alone (S8). New ones, each with its reason in the study: whole tools of others for
installing or updating, two system partitions, lists of algorithms, a watchdog.

## Success metrics

Those of the first spec, and:

| Metric | Target | Guardrail | Measured by | Read |
| --- | --- | --- | --- | --- |
| Faults of S8 after which S1 holds with nobody there, at home | all of its list | a confirmed version is never undone | VM test | each merge |
| Size of the system | 1500 MiB at home, 950 in the cloud, at most (proposed) | S1 to S14 hold | test of every host | each merge |
| Memory at rest | not measured: set at step 3 | – | the same test | step 3 |

## Requirements

Each reads: given; when; then. The numbers are those of the first spec, and the cloud cites
the shared ones. In force as the first spec writes them: S2, S9, S11, H1, H5 to H8 and H10
to H12. Here are the ones changed, and the new.

- **S1** (must, G2 G3), changed: the person its host names, with one of their keys;
  connects from another machine; is in, and administers with their password. Refused: any
  password, asked in any way, `root`, another person or key, and a key put in the home.
- **S3** (must, G3), changed: an installed machine; the owner connects the first time;
  compares its one identity with the one given at the installation, off the network.
  Restarts and updates keep it; a missing one is never remade alone.
- **S4** (must, G2 G3), changed: one address that floods wrong attempts, or holds open
  connections with no login; goes on; the owner gets in from another, every time of 8.
- **S5** (must, G3), changed: the base with no service; its sockets are read on the machine,
  and scanned from its network; one port answers, and SSH listens nowhere else.
- **S6** (must, G4), changed: any server; runs; no Wi-Fi, Bluetooth, sound, splash or
  desktop, and its host is asked nothing about them. A test holds its size, its sockets,
  its programs with raised privileges and its kept paths to a list, and fails on one more.
- **S7** (must, G1 G3), changed: a release that holds the host; the owner names one commit
  from their PC; the PC evaluates it, the server downloads or builds it, then runs it,
  also after a restart, by S8 once it ships (ADR 0087).
  - The PC lost: from another machine with one of the owner's keys, by the written way, the
    server evaluates alone, tested with no sources of nixpkgs there. With no key left: H13.
- **S8** (must, G2), changed: until the owner confirms it, a new version is not the one that
  starts (ADR 0078).
  - First trial: it runs, and any restart starts the version before. Second trial, once
    confirmed: its first restart starts it once, and the next starts the version before,
    until it is confirmed again. Then it is the one that starts.
  - Confirmed: a command as administrator, for the same commit, over a new connection from
    another machine, within 10 minutes (proposed). At home they count from the start, a
    wait for the passphrase included; in the cloud, from the unlock.
  - Not confirmed, at home: the version before is back alone, by a restart when needed, and
    S1 holds, with a disk dead and with Secure Boot on too.
  - Not confirmed, in the cloud: the same, with no restart but that of S12. What only a
    restart undoes, a new kernel or a start that waits before the unlock, the next one
    undoes: the owner asks for it at the provider's console, and types the passphrase.
  - The way back needs nothing of the new version, no PC, and no evaluation on the server.
    The journal says that it went back, and why.
  - Faults the tests make: the power cut before each confirmation; the network broken by a
    version with no way back of its own, switched to, then restarted into; `sudo` broken; a
    start that fails before the unlock, and, at home, one that waits there for ever; the PC
    gone halfway.
  - Its limits, in the steps: a kernel that hangs goes back when someone turns the machine
    off and on; the program that starts both versions, once broken, wants the ISO (H13).
- **S10** (must, G1 G3), changed: a placeholder host, name and disks invented; CI evaluates
  and starts it as every host; the installer refuses it before it asks or erases anything,
  and says why (ADR 0079). The repo holds one key, invented, and no real one before the
  first real server; a test gets in with its own, added in the virtual machine alone.
- **S12** (must, G2), changed: a disk or a service that is not the system's; fails at the
  start; nothing waits for a console, and S1 holds. A panic, or a start that fails before
  the unlock, restarts the machine; a wrong passphrase never does.
- **S13** (must, G3 G4), new: a machine just installed, then one updated; all its files are
  listed, the store of Nix included; the only encrypted secrets are those its host
  declares, and no folder of another person or host is there.
  - The PC lost: the written way may bring the whole repo; the last of its steps removes it,
    and keeps the version to go back to. A test checks both.
  - Why: nothing unused, and a fork may be private.
- **S14** (must, G2 G3), new: a server that ran for long; its journal is read; it is on the
  encrypted disk, survives a restart, and stays under 1 GiB and 90 days (proposed), which a
  test reads.

Homelab only:

- **H2** (must, G2), changed: one disk dead; an update; every living disk starts the new
  version, by S8 once it ships, and the command names the one left out.
- **H3** (must, G2), changed: the stick in, nobody present; the power comes back; S1 holds
  and the data are mounted. Without the stick, the console asks for the recovery passphrase
  with no limit: after four wrong ones, the right one opens.
- **H4** (must, G1), changed: disks of any count and kind, no network; the owner installs
  from the ISO; it installs, or names the fact it refuses before it erases a disk.
  - It asks the time zone, the repository, who gets in, among the people of the ISO, and
    their password, the disks, what they hold and the stick; never an identifier or a size
    to work out.
- **H9** (must, G1), changed: the steps of `installer/README.md`; a person follows them; S1
  holds. They hold the way of S7 and S13 for a lost PC, a second key off it, and:
  - only the owner, in person, says yes to erasing the disks of a real server;
  - until S8, an update is made with a screen and a keyboard at hand.
- **H13** (must, G2), changed: a server that does not start, a lost password, or no key
  left, one disk dead or none; the ISO, the recovery passphrase and the written steps; the
  owner opens its system and its data, sets the password again, and S1 holds with a new key
  and refuses the lost one.

The spec of the disks still holds.

## Scope

The options and the choice of the first spec stand. S8 was one confirmation there: ADR 0078
weighs it against two, and the study two system partitions.

- For one confirmation: at home a screen is near, and the second trial has no design yet.
  Kept out: the cloud needs the second one, and both share S8.
- Wrong if A4 falls.
- The order, approved by the manager session:
  1. the start from any disk, proven whole in a VM with the stick: H1, H2, H3, H8; its
     design draws the second trial of S8 too;
  2. the shared base: S1 to S5, S11, S12 after H3, S14, H12, after the work on the person;
  3. the role and its placeholder, started in CI: S6, S10; the installer learns lists of
     disks here;
  4. the installer: H4 to H7, H9, H13, S7, S13; then `/security-analizza`,
     `/sre-analizza prr` and **the first real server**;
  5. S8, which the cloud needs before its first server; then S9, H10, H11.
- For the one `/progetta` of the start, beside what the first spec lists: a trial that
  every disk knows, that Secure Boot accepts, and that spares the program which starts both
  versions, replaced today when its script changes (`modules/boot/seal.sh`, `step_image`).
- Doors, both one-way: the format of the first real server, as before; and the owner's real
  key in the public repo. Git keeps it, and whoever reads it can find the machine by a scan
  of the Internet: sshd says that it takes that key. At home H12 hides it.

## Conflicts

1. `README.md`, "Volatile Logs", keeps the journal in memory only, and S14 on the disk: "To
   decide" 3.
2. `claude_docs/code/modules/nix.md` keeps the sources of nixpkgs on every machine: S6 leaves
   it on servers alone.
3. The same doc: "The repo is in `/persist/monad` (the user decided)". For servers alone, S13
   leaves it out: changed by the manager session, which the user delegated, to be confirmed
   by the user, "To decide" 4. On workstations it stays.
4. The two of the first spec stand.

## Risks

Those of the first spec, its kill criterion and its first users stand, and:

- A4: the version before can end the trial of one that starts, then keeps the owner out with
  no way back of its own. The study leaves it to design. Test: the first thing the design of
  step 1 tries, small, before the rest of it is written; if it fails, back to the manager
  session before step 1 is built.
- The update between two machines was never run whole. Test: that of S7.
- A good version goes back after a power cut at night, unconfirmed: the owner reads it in
  the journal, and runs it again.
- The numbers of S6 come from a system never started: read again at step 3.

## Proposed spec for README.md

None for the server: its text, added by the first spec, stands. The study proposes one for
"Volatile Logs": "To decide" 3.

## To decide

The manager session, delegated by the user, took on 2026-12-25 the first table of the study
whole, two confirmations for S8, S13 with the store included, and S14. Open, each for the
user in person; none holds the design back:

1. One-way: the yes to formatting the first real server, asked as the first spec says.
2. One-way: the owner's real key, after `/security-analizza`, just before the ISO of the
   first real server:
   - the key in the public repo, made for the servers alone: recommended at home, where H12
     hides the server; the cloud's is for its own spec;
   - an authority in the repo that signs the keys: tells nothing, one more key to keep;
   - the key given at the installation, never in Git: S2 can no longer refuse a person with
     none, and each server changes it by hand.
3. The text of `README.md` for S14, to be confirmed: "Volatile Logs: on a workstation,
   configure journald with `Storage=volatile` to keep logs exclusively in RAM."
   Recommended: add it.
4. Before the installation: the four assumptions of the interview, and that a server keeps
   no repo in `/persist/monad`. Recommended: yes.
5. The line for `.claude/skills/pm-definisci/SKILL.md` of the first spec, "read together,
   none makes another impossible": findings 1 and 2 here are of its class again.
   Recommended: add it.

## Independent critique

- Level: full, because what listens, keys and the start change, with a one-way door.
- Critic: `.claude/agents/critic.md`, on the parts changed at `5902983f`.
- Plan: none ran. The manager session asked for one critic on the changed parts alone, since
  the study had just looked for the missing scopes, with a critic of its own.
- Count: 10 findings: 10 accepted, 0 rejected, 0 to decide; 2 withdrawn after the
  rebuttal, both blocking, since their fixes hold. Cost: 102579 tokens, 2 minutes; the
  rebuttal, 115797 tokens, less than a minute.

### Brief

You are the independent critic of the second product spec of the server role of the monados project (a NixOS flake). Find what is wrong. Each finding with evidence anyone can rerun.

#### The work

All paths start from `/home/andreaaazo/Dev/monad/.claude/worktrees/server-role/monados/`.

- `claude_docs/reports/specs/2026-12-25-the-server-role.md`: the draft. Its "Independent critique" is empty on purpose.
- `claude_docs/decisions/0078-a-new-version-of-a-server-stays-only-once-its-owner-administers-it-from-another-machine.md`, rewritten with it (it is not on the default branch yet).
- The first spec, closed and already read by a critic: `claude_docs/reports/specs/2026-12-24-the-server-role.md`. Judge only what changed from it: `git diff --no-index claude_docs/reports/specs/2026-12-24-the-server-role.md claude_docs/reports/specs/2026-12-25-the-server-role.md`, and what the changes now break in the parts that stayed.

#### The request, as it was given

- The owner, 2026-12-24: «La cosa importante e concludere il ruolo server, mi serve per il mio homelab e la parte mancante. Quindi avere un setup pulito e pronto dove poterci iniziare a costruire cose.» Then, for the server and the cloud role, that they be implemented completely, «fatti bene non a caso veloce, proprio rispettando le design characteristics».
- The manager session, to which the owner delegated the choices, after a study compared the two roles with the best servers: take the first table of its proposals whole, for what is shared or of the server; S8 with two confirmations; the journal on the encrypted disk, with a limit of space and of days that a test reads; in the repo only an invented SSH key, the real one put by the user after `/security-analizza`; the text "Volatile Logs" of `README.md` stays a proposal to be confirmed by the user; the owner's PC evaluates and the server builds (ADR 0087). S13: only what the machine needs is on it, and no secret it does not read, the store of Nix included; with the PC lost, the written way may bring the whole repo, its last step removes it and keeps the version to go back to. The machine must still update and go back.
- The form: a second report, since a closed one is never rewritten; every requirement in force in it, with the numbers of the first; what does not change points to the first; at most 2700 words without the critique. The cloud role cites the S requirements by number; its server never restarts by itself while it works, and waits closed for a passphrase at each restart.

#### The evidence

- The study and ADR 0087: `git show 2a2df2d9:monados/claude_docs/reports/studies/2026-12-24-the-best-server-and-cloud-roles.md`, and `git show 2a2df2d9:monados/claude_docs/decisions/0087-the-pc-of-the-owner-evaluates-a-new-version-and-the-server-builds-it.md`.
- The spec of the cloud role: `git show b329dc7b:monados/claude_docs/reports/specs/2026-12-24-the-cloud-role.md`.
- A scratch copy with a trial server, not to be edited: `/home/andreaaazo/.claude/jobs/23394aa0/tmp/scratch`, evaluated by `/home/andreaaazo/.claude/jobs/23394aa0/tmp/ev.sh <attribute> [--raw|--json]`, e.g. `ev.sh nixosConfigurations.trial.config.boot.kernelParams --json`. Make no other copy: the disk is nearly full.

#### The bar, read each before you judge

- `CLAUDE.md` first; `.claude/skills/pm-definisci/SKILL.md`: "Role and bar", "Boundaries", "Precedence", "Report"; `claude_docs/principles.md`; `README.md`, its design characteristics and specs; the register `claude_docs/decisions/README.md` and the ADRs 0035, 0037, 0039, 0041, 0045, 0048; `.claude/skills/revisiona/checklist.md`, "Reversibility and blast radius"; `claude_docs/critique.md`, "The level of a run"; `claude_docs/code/modules/{boot,nix,persistence}.md`.

#### The question

Find what is wrong. Each finding with evidence anyone can rerun. Also: does the draft carry every choice listed above, no less and no more? Is each changed requirement testable as written, and none a solution in disguise? Read together, does any requirement make another impossible, S7, S8, S12, S13, H2, H3 and H8 above all, at home and in the cloud? Does any promise of `README.md`, of the press release or of the FAQ have no requirement that holds it? Does the order still bring first to a server installed and reachable? Are the open choices of "To decide" right and complete? Does ADR 0078 say what S8 says?

By words: no `WebFetch`, no long test (nothing that starts a virtual machine or a benchmark), nothing written in any working tree. At most 400 words, as your definition says; never drop a blocking or important finding.

### Reply

- Given: the draft, ADR 0078, the first spec, the study, ADR 0087, the cloud spec, the trial copy and the bar. Not given: any proof of A4 or of the update between two machines. The brief named no conclusion.
- Tools: Read, Bash, WebSearch, SubagentHandback (used: Bash, SubagentHandback).
- Past 400 words: no blocking or important finding was dropped; 3 minor ones were.

"draft" is `claude_docs/reports/specs/2026-12-25-the-server-role.md`; "first" is the closed spec of 2026-12-24.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | The order deadlocks. H2 and H8 are musts of step 1 but now require S8's trials, which ship at step 5. The yes to the first real server (step 4) waits for every must of steps 1 to 4, so it can never come before S8. | blocking | draft:137, 154, 186, 193; To decide 1 there points to first:247 | verified | H2 and H8 split, their S8 half at step 5 |
| 2 | S8 is impossible in the cloud when a fault needs a restart to undo, such as a new kernel or initrd that breaks the network, or a start stuck before the unlock. It promises the version before "back alone, and S1 holds", "never by" a restart. The first spec's exit, the owner picking the old version at the provider's console, was dropped, and ADR 0078 lacks it too. S12 also restarts a failed start, against that "never". | blocking | draft:92-109, 119-121; first:119-120; ADR 0078:45; cloud C8, C9, C13 | text verified; kernel case inferred | a way back from a kernel with no restart, or the cloud cases written apart |
| 3 | Losing the PC may lock the owner out. S1 takes only keys and S2 accepts a person with one. The FAQ promises repair "from another machine", but nothing requires a second key off the PC, or a way to add one and revoke the lost one. H13 resets only the password. | important | draft:47, S1, S2, S7, 164-166 | verified | a requirement for a second key, or H13 replacing keys |
| 4 | S13 forbids other hosts' folders on an installed server, but the installer copies the whole repo to `/persist/monad`, a place marked "(the user decided)". "Conflicts" omits it, so a choice of the user is overturned unsaid. | important | draft:122-124, 200-205; `code/modules/nix.md:52`; `code/installer.md:142,149`; `ev.sh nixosConfigurations.trial.config.fileSystems` lists `/persist/monad` | verified | that choice limited to workstations |
| 5 | "The way back needs nothing of the new version" fails when an update changes the seal: it replaces the one GRUB image, at both paths, which must start either version. The stated limit names only a hung kernel. | important | `modules/boot/seal.sh:333-363`; draft:102, 108 | replacement verified; failure inferred | a VM test with a broken new image going back, or the limit widened |
| 6 | S10's key has a private half that "exists nowhere", yet the first metric logs the owner in on every host in CI. Nobody can log in to the placeholder as shipped, and nonexistence is untestable. | important | draft:113-116; first, "Success metrics", row 1 | verified in text | S10 saying the test adds its own key, only in the VM |
| 7 | S7 lost "also after a restart", and S8 never says that a twice-confirmed version is the one that starts. Between steps 4 and 5 nothing makes an update survive a restart. | important | draft:87-91, 92-101; first, S7 | verified | that outcome stated |
| 8 | The level should be full: the draft names a new one-way door, the owner's key in public Git, and changes what listens, keys and the start. So no `Plan` looked for missed scopes. | important | draft:22, 196-198; `critique.md:18`; `pm-definisci/SKILL.md:126-127, 154` | verified | the key's door moved wholly to another spec |
| 9 | "To decide" 2 omits an option: keys given at the installation, never in Git, as ADR 0085 does for the address. The study accepted deciding among three options; the draft offers two. | important | study, critic finding 4 and its verdict (line 211); draft:232-236 | verified | that option rejected on a named criterion |
| 10 | S14's limits have no number, not even "proposed", so any value passes. | minor | draft, S14 | verified | – |

- Runner-up: one confirmation. At home a screen is near, and the second trial has no proven mechanism (A4), touches the signed menu, and costs a restart for each update. It could ship before the first real server, leaving the second trial as a cloud requirement.
- Right as it is:
  - The delegated choices are all carried: two confirmations, journal, invented key, S13 with the store, PC evaluates and server builds, README text left to the user.
  - ADR 0078 says what S8 says on both trials, the command, the 10 minutes and the restart rule; it shares finding 2.
  - S12 and H3 agree: unlimited tries remove the restart after a wrong passphrase.
  - S7's reserve and S13 agree: the repo may come, then goes.
  - The draft is within budget: 2595 words by `wc -w`.

### Verdicts

Each evidence was rerun on 2026-12-25.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: H2 and H8 lose the trials of S8, which holds them itself at step 5 | the order and the first item of "To decide", read together | `bar:` "read together, none makes another impossible", proposed by the first spec; no case, only `/revisiona` has an evaluation |
| 2 | Accepted: S8 has the cloud apart, and ADR 0078 too | C8, C9 and C13 at `b329dc7b`; the critic of the cloud role found the same | `bar:` the same line |
| 3 | Accepted: S7 asks for another machine with a key; H13 puts a new key in and the lost one out; H9 a second key | S1 and S2 of the draft | `work:` a use of this spec |
| 4 | Accepted: "Conflicts" 3, and the user confirms it, "To decide" 4 | `claude_docs/code/modules/nix.md:52` | `held:` `.claude/skills/pm-definisci/SKILL.md`, "Conflicts found now" |
| 5 | Accepted: a limit of S8, and a constraint of the design | `seal.sh`, `step_image`: one image, copied to both paths | `work:` a part of this repo |
| 6 | Accepted: the test adds its own key, in the virtual machine alone | the first metric against S10 | `bar:` the same line |
| 7 | Accepted: S7 says "also after a restart", S8 which version starts in the end | S7 of the first spec | `work:` words lost in a rewrite |
| 8 | Accepted: the level is full; no `Plan`, by the manager session | `claude_docs/critique.md`, "The level of a run" | `held:` `claude_docs/critique.md` |
| 9 | Accepted: the third option is in "To decide" 2 | the study, verdict 4 | `held:` `claude_docs/README.md`, "An argued choice" |
| 10 | Accepted: 1 GiB and 90 days, proposed | S14 of the draft | – |

### Rebuttal

Your two blocking findings are accepted, and fixed in the commit after the one you read: `git diff 5902983f HEAD -- claude_docs` in `/home/andreaaazo/Dev/monad/.claude/worktrees/server-role/monados`.

- Finding 1: H2 and H8 are those of the first spec again, with no trial of S8, so step 1 closes without step 5. S8, at step 5, now says that it holds with a disk dead and with Secure Boot on. S7, at step 4, no longer waits for S8 either: "also after a restart, by S8 once it ships".
- Finding 2: S8 has the cloud apart. The version before is back with no restart; what only a restart undoes, a new kernel or a start that stops before the unlock, the next restart undoes, with nothing to pick, since the version before is the one that starts: the owner asks for it at the provider's console, and types the passphrase. ADR 0078 says the same, and its "Critique" names your objection.

No finding is rejected. The others are accepted too, each fixed in the same diff.

Does each of the two fixes hold? Does the diff break anything that held before? Withdraw each of the two, or keep it with new evidence. At most 200 words; nothing written in any working tree, no long test, no `WebFetch`.

The reply:

Answer to the rebuttal, on `git diff 5902983f HEAD -- claude_docs` (HEAD `8d131999`), read whole. No test was run.

- Finding 1: withdrawn. H2 and H8 are the first spec's text again, S7 waits for S8 only "once it ships", and I found no other must of steps 1 to 4 that needs step 5.
- Finding 2: withdrawn. The version before stays the default, so in the cloud the owner's next restart undoes a new kernel or a stuck start. ADR 0078 agrees. Verified in the text only; the mechanism is still A4.

What the diff leaves out of line, all minor:

1. The first success metric still wants S1 to hold "with nobody there" after "all of its list" of S8's faults. In the cloud that is now false by design: limit it to the home, or list the cloud's exceptions.
2. S8 in the cloud says "with no restart", and ADR 0078 "never", while S12, which the cloud shares, restarts a start that fails before the unlock by itself. Both lead to the version before; the text should except it.
3. H2, "every living disk starts the new version", holds after S8 ships only for a confirmed version: add S7's words, "by S8 once it ships".
4. The level is now full, for which `pm-definisci`, Phase 5, also asks for a `Plan`. The diff shows none: record its run, or why it is missing.

Its four minor points are fixed: the metric is the home's, S8 names S12, H2 names S8, and the
line "Plan" above says why none ran.

## Sources

- The study and ADR 0087, at `6559d93b`, with their own sources; its trials were not rerun.
- systemd 262.2, `man/crypttab.xml`, read on 2026-12-25: three tries by default, 0 for no
  limit (H3).
- OpenSSH 10.6p2, `sshd_config.5`, the same day: no limit of connections for each source by
  default (S4).
- nixpkgs `23bf3288`, `headless.nix`: a restart after a panic or a failed start (S12).
- The spec of the cloud role at `b329dc7b`, not yet merged.

Not verified: A4; the update between two machines; the numbers of S6 on a system started.
