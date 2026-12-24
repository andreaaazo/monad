<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Spec of the server role, 2026-12-24

- Budget: 2700 words (the manager session, delegated by the user, 2026-12-24)
- Skill: /pm-definisci
- Commit read: `61256d5f`

## Summary

- Problem: the disks of a server are done, but no server can be installed or reached.
- Scope: up to a server the owner installs from the ISO, enters from another machine and
  adds a first service to.
- Riskiest assumption: the whole chain, from power on to the owner logged in, works with
  nobody at the machine. No test has ever started it whole.
- Level: full: users, what listens, `installer/`, `modules/boot/`, and a one-way door.

## Problem

The user is the owner, who wants for a homelab "un setup pulito e pronto dove poterci
iniziare a costruire cose" (2026-12-24). No issue, usage data or server host exists: the
homelab waits.

What separates today from it, tried on a scratch copy:

- The role sets nothing. The network wants a Wi-Fi mode, and GRUB `/boot` where a server
  has `/boot/esp-<n>`: refused at evaluation. With one ESP chosen by hand it evaluates, and
  starts from that disk alone.
- Nobody gets in: no port, no SSH. Its identity would be lost: SSH keeps it in `/etc/ssh`,
  read-only here. Only its screen tells its address.
- It stops for a person: emergency mode is on with `root` locked, and a closed lid
  suspends it (systemd 262, `logind.conf.xml:248`).
- The installer reads one main disk and cannot ask for a list: with one in the role, the
  ISO no longer evaluates (`schema.nix:49`). Nothing makes the key stick of ADR 0037. The
  ISO holds the programs of a workstation only, and the written repair opens only one.
- An invented disk stops no install: another is offered (`interview/facts.go`, `device`).
- Its new files reach the repository through Git, which only the home has (`install.go`).
- `test:host` expects a desktop, and attaches no stick.

Answered on 2026-12-24 by the manager session, delegated by the user; each is an
assumption the user confirms before the installation:

- x86_64 with UEFI, a cable, a screen and a keyboard for the installation; the real machine
  is not known;
- only the owner gets in, with their keys, and a password to administer, from the home
  network; from outside once a VPN exists;
- the owner starts the updates, from another machine: the user rejected updates alone but
  "for a server nobody looks after" (`claude_docs/code/modules/nix.md`).

## Press release and FAQ

**Your homelab starts from a clean server.** For its owner. Until today monadOS kept the
data of a server, and could not be one. Now you start the ISO, choose the disks and a USB
stick, and restart. From then on you work from your PC: the server comes back alone after
a power cut, starts from any of its disks, and lets in only you. "I installed it on
Saturday, and on Sunday wrote my first service." Start: `installer/README.md`.

- An update locks me out? It undoes itself, unless you confirm it.
- When do I need its screen? To install it, for a version that does not start, without
  the stick, and for updates until S8 ships.
- Internal: one more installation in CI, whose ISO job takes 32 to 41 minutes; the risk is
  a machine nobody can reach.

## Goals and non-goals

- G1: the owner installs it alone, from the ISO, then works on it from another machine.
- G2: it is reachable after any restart, one disk dead included.
- G3: only the owner gets in, and nothing else listens.
- G4: it runs only what a server uses, and a service adds without changing the base.

Not, each with its reason:

- the services, the VPN, the binary cache: they come on top;
- unlock from afar, BIOS, a fixed address in the host: the spec of the cloud role;
- an installation with no screen, or a way back alone from a version that does not start:
  the owner has a screen at home;
- alerts, the offsite copy: the owner's scope; the monthly checks, `replace`: other works;
- the restart after a hang, power: `/sre-analizza prr`, `/perf-analizza`.

## Success metrics

| Metric | Target | Guardrail | Measured by | Read |
| --- | --- | --- | --- | --- |
| Owner in, from another machine, after an unattended restart | every run, within 2 minutes (proposed) | one door, no password taken | test of every host | each merge |
| The same with each disk out in turn | every run, within 3 minutes (proposed) | the data unmounted (ADR 0035) | VM test | each merge |
| Steps at its console after the first restart | 0 | nothing erased without the word | ISO test | each merge |
| Changes to the base for the first service | 0 | no service in the base | its diff | its merge |
| The first real install ends in a login, by the steps alone | yes | no other disk erased | not measured: the owner | that day |

## Requirements

Each reads: given; when; then. The cloud cites the shared ones by number.

- **S1** (must, G2 G3): the person its host names, with one of their keys; connects from
  another machine; is in, and administers with their password. Any password, `root`,
  another person or key: refused.
- **S2** (must, G2): a host that names nobody, or a person with no key; is evaluated; an
  error names the fact.
- **S3** (must, G3): an installed machine; the owner connects the first time; compares its
  identity with the one given at the installation, off the network. Restarts and updates
  keep it.
- **S4** (must, G3): a flood of wrong attempts from one address; goes on; it is refused for
  a while, and the owner gets in from another.
- **S5** (must, G3): the base with no service; a machine of its network scans it; one port
  answers.
- **S6** (must, G4): any server; runs; no Wi-Fi, Bluetooth, sound, splash or desktop, and
  its host is asked nothing about them.
- **S7** (must, G1): a release that holds the host; the owner runs one command from another
  machine; the server runs it, also after a restart.
- **S8** (must, G2): a new version, switched to or restarted into, that shuts the owner
  out; 10 minutes (proposed) pass; the server goes back alone to the one before, and S1
  holds.
  - Shut out: no command run as administrator, over a new connection from another machine,
    in that time. One run in time keeps the new version.
  - It may restart the server at home, never the cloud's, which would wait closed for its
    passphrase: there the owner picks the version before at the provider's console.
  - A VM test breaks the network by a switch, then by a restart, and once `sudo`.
- **S9** (must, G4): a trial service in a test, with state, a secret and a port; is added
  with no change to the base, and the server restarts; all three are there. Removed, the
  port is closed.
- **S10** (must, G1 G3): a placeholder host, name and disks invented; CI evaluates and
  starts it as every host; the installer refuses it before it asks or erases anything, and
  says why. No key whose private half is public opens any host.
- **S11** (should, G2): a server with its lid closed or its sleep key pressed;
  nobody is logged in; it answers.
- **S12** (must, G2): a disk or a service that is not the system's; fails at the start;
  nothing waits for a console, and S1 holds.

Homelab only:

- **H1** (must, G2): two or more disks, any one out; is turned on; starts, and S1 holds. A
  disk that replaced another can begin the start too.
- **H2** (must, G2): one disk dead; an update; every living disk starts the new version,
  and the command names the one left out.
- **H3** (must, G2): the stick in, nobody present; the power comes back; S1 holds and the
  data are mounted. Without the stick, the console asks for the recovery passphrase.
- **H4** (must, G1): disks of any count and kind, no network; the owner installs from the
  ISO; it installs, or names the fact it refuses before it erases a disk.
  - It asks the time zone, the repository, who gets in and their password, the disks, what
    they hold and the stick; never an identifier or a size to work out.
- **H5** (must, G1): a stick the owner chooses; the installation; it becomes the key,
  erased after the same word as the disks. The stick of the ISO and a chosen disk are
  never offered.
- **H6** (must, G1): an installed server; starts; its screen shows the identity of S3, the
  address, and the one of the network card, to reserve on the router.
- **H7** (must, G1 G3): the new files of the host; the owner follows the last message; they
  reach a pull request from the owner's PC, with no key of the forge on the server.
- **H8** (must, G2): Secure Boot on; H1 to H3 are tried; they hold.
- **H9** (must, G1): the steps of `installer/README.md`; a person follows them; S1 holds.
  - Only the owner, in person, says yes to erasing the disks of a real server.
  - Until S8, an update is made with a screen and a keyboard at hand.
- **H10** (should, G2): a disk dead; the owner logs in; the state of the disks is shown.
- **H11** (should, G2): the firmware lost the keys; `installer enroll` on a server; adds
  them.
- **H12** (must, G3): a client whose address is not on a network the server is wired to;
  connects; gets no answer, whatever the router lets through.
- **H13** (must, G2): a server that does not start, or a lost password, one disk dead or
  none; the ISO, the recovery passphrase and the written steps; the owner opens its system
  and its data, and sets the password again.

The spec of the disks still holds: 99.9% a month, and its R1, whose installer is H4.

## Scope

Drivers, in order: Secure and Resilient, Essential, what CI verifies (principle 4); the
owner's words are a constraint.

| Option | Reachable, closed | A disk dead | Installable |
| --- | --- | --- | --- |
| Status quo | no | no | no |
| Proof: the chain started whole in one VM | no | yes | no |
| One disk, installed by hand | yes | no | by hand |
| Complete: the proof, the role, the installer, S8 | yes | yes | yes |
| Wide: also updates alone, alerts | yes | yes | yes; no present use |

- Chosen: the complete one, the proof first. It loses on effort: the installer.
- For the runner-up, one disk by hand: one server, not known yet, does not repay an
  installer. Kept out: a person errs typing sizes before a format, and ADR 0039 asks for
  the installer.
- Wrong if the real machine breaks a fact of A3.
- The order that brings first to a server installed and reachable (the manager session):
  1. the start from any disk, proven whole in a VM with the stick: H1, H2, H3, H8;
  2. the shared base: S1 to S6, S11, S12, H12, after the work on the person, which holds
     the keys;
  3. the role and its placeholder, started in CI: S10. The installer learns lists of disks
     here, or the ISO stops evaluating;
  4. the installer: H4 to H7, H9, H13, S7. Then `/security-analizza`, `/sre-analizza prr`
     and **the first real server**;
  5. S8, which the cloud needs before its first server; then S9, H10, H11.
- One `/progetta` draws the start for both roles: one or more ESPs; BIOS for the cloud
  only; its identity before the disk opens, though `boot.initrd.secrets` is refused today;
  the wait of the menu, set by the role.
- Door, one-way: the format of the first real server. Blast radius: every disk it lists.
  H1 to H5 tell first. The rest is two-way.

## Conflicts

1. ADR 0069, "a server has no person": the user set the person apart from the host on
   2026-12-24; the ADR of that work settles the line.
2. One more installation may pass the 60 minutes of the ISO test (inferred): for
   `/devops-analizza`.

## Risks

- The machine stolen with its stick: `/security-analizza` (ADR 0037).
- A1, riskiest: the chain works unattended. Test: step 1.
- A2: a person enters by their keys with no home. Test: S1, in step 2.
- A3: the machine is the one assumed. The owner checks, before the installation:
  - UEFI, not only BIOS: else H1, H2 and H8 fall, and it waits for the cloud's BIOS start;
  - two disks or more: one alone loses all when it dies, and H1, H2 do not apply;
  - a network card by cable that the ISO sees (`installer prepare` erases nothing): else no
    way in;
  - a router that reserves an address: else only the screen tells a new one;
  - a USB port free for good: else each restart waits for a person;
  - a screen and a keyboard for a day: else an installation from afar, another spec.
- Kill: the chain fails, for a cause of its own, in the run of monadOS at the merge of
  step 1 or in one of the next four: stop, and back to the owner with ADR 0037. So too if
  step 1 is not merged by 2027-01-31.
- First: CI, then the owner.

## Proposed spec for README.md

Under "Operating System > Specs", after "Server disks", for S1, S5, S6, S8, S9, H1, H3
and H4:

```markdown
###### Server

- Installed from the ISO by its owner; from then on, worked on from another machine.
- Only its owner gets in, by key; nothing else listens.
- Back alone after a power cut, from any of its disks.
- An update that shuts the owner out undoes itself.
- Nothing it does not use, and a service adds without changing the base.
```

Answer of the manager session: add it; added.

## To decide

Answered on 2026-12-24 by the manager session, delegated by the user: each time the
recommendation, which comes first, but for the last.

1. One-way: the yes to formatting the first real server is asked once every must of steps
   1 to 4 is green and `/security-analizza` and `/sre-analizza prr` have answered; or once
   the ISO test is green. The yes itself is the user's, in person.
2. S8 confirmed by an administrator's command, shipped after the first server; or before
   it: ADR 0078.
3. A placeholder says it is one, `vader` is none; or `vader` too; or only a warning: ADR
   0079.
4. No access from outside without a VPN, updates never alone: go on, the user confirms
   before the installation; or wait.
5. A line at the end of "Requirements" in `.claude/skills/pm-definisci/SKILL.md`, for
   findings 2 to 5, with no case, since only `/revisiona` has an evaluation. **Open**: it
   wants the yes of the user in person.

   ```markdown
     - read together, none makes another impossible, and each promise of the press release
       has the requirement that holds it;
   ```

## Independent critique

- Level: full, because it reaches critical parts of `claude_docs/overview.md` and holds a
  one-way door.
- Critic: `.claude/agents/critic.md`, on the draft at `045a47d0`.
- Plan: options it found that the author did not: one disk installed by hand, and the way
  back split in two, lost access first. Choices it changed: the start of the whole chain is
  step 1, before the shared base; S12, since a failure at the start waits for a console.
- Count: 12 findings: 12 accepted, 0 rejected, 0 to decide; 0 withdrawn after the
  rebuttal. Cost: 128595 tokens, 2 minutes.
- Count A: Plan, no findings. Cost: 180674 tokens, 3 minutes.

### Brief

You are the independent critic of a product spec of the monados project (a NixOS flake). Find what is wrong. Each finding with evidence anyone can rerun.

#### The work, whole

- The draft of the spec: `/home/andreaaazo/Dev/monad/.claude/worktrees/server-role/monados/claude_docs/reports/specs/2026-12-24-the-server-role.md`. Its "Independent critique" and "Sources" are empty on purpose, and so are the answers of its "To decide", which are asked after you have read their premises and options.

#### The request, as it was given

The owner of the project, on 2026-12-24, word for word: «La cosa importante e concludere il ruolo server, mi serve per il mio homelab e la parte mancante. Quindi avere un setup pulito e pronto dove poterci iniziare a costruire cose. Ho fatto solo i dischi per ora ma manca il resto.» The owner delegated the choices to a manager session («Ora vai gestisci tutto tu, fai valutare e decidi tu.»), which asked for this: define everything that separates today from a server installed and reachable, with the least that is needed: no services of the homelab, only the base that holds them. ADR 0039, the owner's, says what is missing before a server host: remote access, network, boot and users adapted, then the role, GRUB on every ESP, the installer and a server in `test:iso`. It includes a placeholder server host, asked by the owner: name and disks invented, evaluated in CI as the others, that nobody can install by mistake. The parts shared with a cloud role (remote access, users with no desktop, updates, network with no Wi-Fi) are defined here, and the cloud role reuses them by number. Being done elsewhere, not to be redone: the repair of `monad-disks replace`, and the monthly checks of the disks (increment D). End with a spec that `/staff-pianifica` can split in increments.

#### The answers of the interview (the manager session, for the owner)

1. Hardware: x86_64 with UEFI, a cable, a screen and a keyboard only on the day of the installation; the real machine is not known, so write which facts would change the spec.
2. Who gets in: the owner alone, with all their keys, who administers with sudo and a password. The person (name, SSH keys) is data apart from the host, defined by another work; the host says only who gets in.
3. From where: SSH by key only, never a password, from the home network; the spec says how the server enforces it by itself, without counting on the router.
4. Updates: by the owner from afar, by one command. The automatic return to the version before holds for the cloud too: defined here once; the requirement says what counts as shut out and after how long, and a test in a virtual machine proves it by breaking the network for real.
5. Put among the requirements the order of the increments that brings first to a server that can be installed and reached.

#### The evidence the author holds

- A scratch copy of the repo at commit `61256d5f`, outside the working tree: `/home/andreaaazo/.claude/jobs/23394aa0/tmp/scratch`, with a trial role in `roles/server.nix` and a trial host in `hosts/trial/`. `/home/andreaaazo/.claude/jobs/23394aa0/tmp/ev.sh <attribute> [--raw|--json]` evaluates it, e.g. `ev.sh nixosConfigurations.trial.config.system.build.toplevel.drvPath --raw`, or `ev.sh packages.x86_64-linux.iso.drvPath --raw`. The trial role forces one ESP by hand (its `boot.loader` line); without that line the evaluation stops on the assertion of `modules/boot/loader.nix`, and without `wifi = "saving"` it stops on `monad.network.wifi`. You may evaluate it; do not edit it, and make no other copy: the disk is nearly full.
- Durations of the jobs, from `gh run view` of the last green runs of `monados.yml`: ISO 32, 40 and 41 minutes; VM (hosts) 4 to 5.

#### The bar, read each before you judge

- `CLAUDE.md` of the worktree first (`/home/andreaaazo/Dev/monad/.claude/worktrees/server-role/monados/CLAUDE.md`).
- `.claude/skills/pm-definisci/SKILL.md` there: "Role and bar", "Boundaries", "Precedence", "Report".
- `claude_docs/principles.md`; `README.md` (design characteristics and the specs it lists); the register `claude_docs/decisions/README.md` and, of its ADRs, 0035, 0037, 0039, 0041, 0048, 0068, 0069.
- `.claude/skills/revisiona/checklist.md`, "Reversibility and blast radius"; `claude_docs/critique.md`, "The level of a run".
- As you need: `claude_docs/code/modules/{disks,boot,network,users,nix}.md`, `claude_docs/code/{installer,tests,hosts,roles}.md`, and the spec `claude_docs/reports/specs/2026-12-19-the-disks-of-the-server-2.md`.

#### The question

Find what is wrong. Each finding with evidence anyone can rerun. Also: does the spec solve the problem it states, no less and no more? What separates today from a server installed and reachable that the table "Gap" misses? Is each requirement testable as written? Is any requirement a solution in disguise? Is a user missing? Can a metric be gamed? Does S8 hold in every case it claims, and does any requirement contradict another? Does the order of the increments really bring first to a server that can be installed and reached? Are the premises and the options of "To decide" right and complete?

By words: no `WebFetch`, no long test (nothing that starts a virtual machine or a benchmark), nothing written in any working tree. At most 400 words, as your definition says; never drop a blocking or important finding.

### Reply

- Given: the draft, the request, the interview answers, the scratch copy and the bar. Not given: the author's verdict, the still-empty answers and Sources, or proof of the CI durations (not rerun). I also read the draft cloud spec in the `cloud-role` worktree. This runs past 400 words, because no important finding may be dropped.
- Tools: Read, Bash, WebSearch, SubagentHandback (used: Bash and SubagentHandback).

No finding is blocking. In the evidence, "spec" is the draft.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | S8 confirms a version on a login alone, so one that breaks `sudo` or the password is kept, and with `root` locked and no `su` the owner can enter but not repair it. A "new session" can also be multiplexed over an old connection, while new connections are refused. Require a new connection plus administration. | important | spec:112 against S1, spec:105; `modules/users/account.nix`, `privileges.nix`; `man ssh_config`, ControlMaster | verified; multiplexed case inferred | a VM test where broken `sudo` goes back |
| 2 | S8 is declared shared with the cloud but cannot hold there as written. Going back from a version restarted into (a new kernel, say) needs another restart. The cloud's C15 forbids the machine restarting itself, and C9 makes each restart wait for a passphrase, so it is not "back alone". | important | spec:101,112; `/home/andreaaazo/Dev/monad/.claude/worktrees/cloud-role/monados/claude_docs/reports/specs/2026-12-24-the-cloud-role.md`, C9, C10, C15 | verified in the texts; kernel case inferred | S8 split by role, or a way back with no restart for every version |
| 3 | The order puts the first real server at step 4, and S7, S8 and S11 at step 5. The update that brings the way back is itself unprotected, after "put the screen away". The cloud must have S8 before its first real server; no reason is given why home need not. A version that does not start also needs the screen, against G1 "never". | important | spec:62,73,84,164-166 | verified | S8 before the first server, or the screen kept until S8, said in G1 |
| 4 | Nothing lets the owner find the server after its address changes. The cable sends no host name, mDNS is off, a fixed address is a non-goal, and H6 shows the address only at the first start. G1 and G2 fail on a new lease, and no metric names this case. | important | `modules/network/addresses.nix`, `dns.nix`; spec:81,126 | verified; the lease change inferred | a requirement to find it with no screen, or a stated reliance on the router |
| 5 | H4 cannot pass as written: the owner "is asked only which disks, what they hold and who gets in". Yet S1 needs a password, H5 a stick and the erase word, and the contract a time zone with no default. | important | spec:105,124,125; `contracts/host/` options, `timeZone`; `claude_docs/code/installer.md`, steps 7-8 | verified | a full list of what is asked |
| 6 | H1, "starts from the new one alone", is impossible when the replaced disk is a spare, since a spare holds no copy of the system. If it means only the boot files, it must say so. | important | spec:121; ADR 0041, Decision; `claude_docs/code/modules/disks.md`, "a spare on every other" | verified; wording ambiguous | a VM started with only a former spare attached |
| 7 | "Updates alone: rejected by the user before" misreads its source. That row rejects `system.autoUpgrade` here but calls it "for a server nobody looks after". So the one answer marked as already confirmed is not, and it backs a non-goal. The other assumptions "the user still confirms" (machine, sole owner) have no row in "To decide". | important | `claude_docs/code/modules/nix.md:92`; spec:46-54,83,216-224 | verified | a user record rejecting it for servers |
| 8 | "Gap" misses two pieces of work. The offline ISO carries only a workstation's system, so a server lacks its programs there. The VM that starts every host attaches the disks but no key stick, which the format and start of a server need. | important | `installer/iso/reference.nix`, `offline.nix`; `ev.sh nixosConfigurations.trial.config.system.build.vm.text --raw` shows only `disk-0` and `disk-1`; `modules/disks/server.nix:41,262` | contents verified; failures inferred | an offline server build from today's ISO, and the trial VM starting |
| 9 | No requirement covers repairing a server from the ISO, though that is the user's recovery path for a lost password. The written steps open a workstation's partition, and mounting from an ISO stops with a system disk dead. H9 covers only installation; H11 only firmware keys. | important | `claude_docs/code/modules/users.md`; `installer/README.md`, "Does Not Start"; `disks.md`, Open points | verified | a requirement and test for opening a server from the ISO |
| 10 | "To decide" 1 waits for H1 to H4 only. H5 (which stick is erased), H7, H8 and S8 may be red when the one-way format is approved. | important | spec:220 | verified | a gate naming every must the first server needs |
| 11 | The report is about 2,900 words against a budget of 800, with no line recording a raise. | important | `awk '/^## Independent critique/{s=1} /^## Sources/{s=0} !s' <spec> \| wc -w` gives 2905; `claude_docs/README.md`, "Limits" | reproduced | the user's raise, recorded |
| 12 | The kill criterion may never fire: "one of five runs" has no one who makes five, and no result exists on 2027-01-31 if the placeholder has not merged. | minor | spec:201-203 | verified | a named job, and a rule for "not merged" |

Four minor findings were left out: S4 names no threat, S9 prescribes the folder layout, S6's "home of a person" is ambiguous, and H12 cannot see a router that rewrites source addresses.

- Runner-up: the smallest scope tests the riskiest assumption with no installer. With one server and unknown hardware, it defers most of the effort until the machine is known. It loses because hand-made layouts are error-prone on a one-way format, and because ADR 0039 asks for the installer.
- Right as it is:
  - The trial host evaluates, with SSH off, no open port and Plymouth on, as the table implies.
  - The installer's plan does read `monad.disks.main`, and its schema refuses a list of groups.
  - Metric 2 agrees with ADR 0035: reachable, data unmounted.
  - S10 does not block the ISO test, which brings its own hosts.
  - The full level is right.
  - Placeholder before installer is the right order for the riskiest assumption.

### Verdicts

Each evidence was rerun on 2026-12-24, on the scratch copy at `61256d5f` where it evaluates.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: S8 wants a command as administrator over a new connection, and its test breaks `sudo` once | `root` is locked (`modules/users/account.nix`); `man ssh_config`: a session may share an open connection | `work:` what a login proves here |
| 2 | Accepted: S8 never restarts the cloud's server (the manager session) | C9, C10 and C15 of the draft of the cloud role | `bar:` read together; no case, only `/revisiona` has an evaluation |
| 3 | Accepted: the order stays, by the manager session; H9 and the FAQ ask for a screen and a keyboard at hand until S8 | the draft promised "put the screen away" at step 4, S8 at step 5 | `bar:` the same line |
| 4 | Accepted: H6 shows the address of the network card, to reserve on the router, and A3 names the router | no host name sent, mDNS off (`modules/network/`) | `bar:` the same line |
| 5 | Accepted: H4 lists all that is asked | S1 and H5 of the draft against its H4 | `bar:` the same line |
| 6 | Accepted: H1 says a disk that replaced another can begin the start, no more | ADR 0041: "a system spare on every other disk" | `held:` `.claude/skills/pm-definisci/SKILL.md`, each kind named |
| 7 | Accepted: the report quotes the line, and every answer is to be confirmed, "To decide" 4 | `claude_docs/code/modules/nix.md:92` | `held:` `claude_docs/principles.md`, 15 |
| 8 | Accepted: both are in "Problem"; the stick is proven at step 1, the offline ISO at step 4 | the start script of the trial attaches `disk-0` and `disk-1` only | `work:` parts of this repo |
| 9 | Accepted: H13 | `installer/README.md` opens `disk-main-system`; `disks.md:274` | `work:` a use of this spec |
| 10 | Accepted: the yes waits for every must of steps 1 to 4, "To decide" 1 | the draft named H1 to H4 | `work:` a gate of this spec |
| 11 | Accepted: cut, and the budget raised to 2700 by the manager session | `wc -w`: 2905 | `held:` `claude_docs/README.md`, "Limits" |
| 12 | Accepted: the run is named, and not merged by the date stops it too | the draft | – |

### Rebuttal

None: no finding is blocking, and none was rejected.

### Brief A

You look for every product scope that would meet the goals below, for the monados project (a NixOS flake), at `/home/andreaaazo/Dev/monad/.claude/worktrees/server-role/monados`. Read first, there: `CLAUDE.md`, `README.md` (its design characteristics and specs), `claude_docs/principles.md`, `claude_docs/sources.md`; then, as you need, `claude_docs/overview.md`, `claude_docs/code/installer.md`, `claude_docs/code/tests.md`, `claude_docs/code/modules/{disks,boot,network,users,nix}.md`, and the ADRs 0035, 0037, 0039, 0041, 0069 in `claude_docs/decisions/`. Do not read `claude_docs/reports/specs/2026-12-24-the-server-role.md`: it is another author's answer, and yours must be independent.

Rules, by words: no `WebFetch`; nothing written in any working tree; no copy of the repo (the disk is nearly full); no long test (nothing that starts a virtual machine or a benchmark). A call to a forge only reads.

#### The problem

The owner wants a homelab. In their words, 2026-12-24: «La cosa importante e concludere il ruolo server, mi serve per il mio homelab e la parte mancante. Quindi avere un setup pulito e pronto dove poterci iniziare a costruire cose. Ho fatto solo i dischi per ora ma manca il resto.» Today `roles/server.nix` sets nothing and `hosts/` holds only a workstation. ADR 0039 (the owner's) lists what comes before a server host: remote access, network, boot and users adapted, then the role, GRUB on every ESP, the installer and a server in the test from the ISO. A placeholder server host is wanted too: name and disks invented, evaluated in CI as the others, that nobody can install by mistake. No services of the homelab: only the base that holds them. A cloud role, defined by another work, will reuse the parts that both share.

#### The user and the constraints

- One user, the owner: alone gets in, with all their SSH keys, and administers with sudo and a password. SSH by key only, from the home network, enforced by the server and not by the router.
- x86_64 with UEFI, a cable; a screen and a keyboard only on the day of the installation. The real machine is not known: any count and kind of disks.
- The system unlocks alone with a key on a USB stick left in the machine (ADR 0037); a reboot with a dead disk is reachable with its data unmounted (ADR 0035).
- Updates started by the owner from afar; a version that shuts the owner out goes back by itself.
- Long tests run only in CI.

#### Evidence

- With the slices of today, a server host stops the evaluation on the Wi-Fi mode, then on GRUB, which wants `/boot` while a server has `/boot/esp-<n>`; with one ESP chosen by hand it evaluates. No port is open and SSH is off. The plan of the installer reads one main disk; its questions know no list of disks, so the ISO stops evaluating once the role has one. Nothing makes the key stick. The disk tests of a server start the kernel directly: GRUB, the stick, the disks and the login were never started together.
- The ISO job of CI takes 32 to 41 minutes, `test:host` 4 to 5.
- No issue on the forge, no usage data: one owner's word.

#### The drivers, in order

Secure and Resilient, then Essential (principle 10), then what CI verifies (principle 4). The owner's words are a constraint.

#### The question

Every scope that would meet these goals, from the smallest that tests the riskiest assumption to the complete one, with its evidence (`file:line`), what it leaves out, what it costs, and its one-way doors; and the one you would choose, with the order of its steps that brings first to a server the owner can install and reach. Name each need of a server installed and reachable that the evidence above does not list. Product scope, not the technical design. At most 500 words.

### Reply A

Paths are under `/home/andreaaazo/Dev/monad/.claude/worktrees/server-role/monados/`. I only read code, docs and CI runs; no test was run.

#### Needs your evidence does not list

1. **Address.** The machine sends no host name (`modules/network/addresses.nix:16-17`) and mDNS is off (`dns.nix:23`), so only its screen tells where it is.
2. **Identity.** SSH host keys default to `/etc/ssh` (pinned nixpkgs, `sshd.nix:377-385`), read-only here and refused by persistence (`modules/persistence/state.nix:12,22`). They must survive reboots, with a fingerprint shown at install.
3. **No stop that waits for a console.** Emergency mode is on by default, root is locked (`modules/users/account.nix:21`), and nothing restarts after a panic.
4. **Dead disk.** Its replacement needs a deploy, which meets the dead ESP (`claude_docs/code/modules/disks.md`, "Open points").
5. **Placeholder.** For a missing disk the installer offers another (`installer/program/internal/interview/facts.go:82-97`), so invented disks stop nobody. `test:host` runs every host (`flake-modules/vm-tests.nix:19-24`) and expects a workstation's kept folder (`core/vm-test/machines.nix:25`) and no open port (`steps.py:47`).
6. **Security analysis.** ADR 0037 wants it before the first real server; `claude_docs/reports/security/` is empty.
7. **First update.** It works only once the host's files are in a release (`claude_docs/code/modules/nix.md`).
8. **For the owner.** "Home network only" means no access from outside the house without a VPN. Is that what "from afar" means?

#### Scopes

| Scope | Leaves out | Cost | One-way doors |
| --- | --- | --- | --- |
| **S1. Start proof:** GRUB on every ESP, stick, disks and login in one VM; unattended reboot, whole and with a disk missing | anything installable | one slice test | none |
| **S2. One disk, by hand:** role, SSH, network, users. The installer is optional (`installer.md`); a second disk can join (`disks.md`, `joined.nix`) | installer, surviving a dead disk | least usable; the owner erases by hand | disk format, `systemSize` |
| **S3. Installer:** S1 and S2, any disks, placeholder, server test from the ISO | automatic return, a stated constraint | largest step; about one more 32-41 minute ISO job (inferred) | S2's, plus the server fields of `host.nix` |
| **S4. S3 plus automatic return** | alerts, outside access, services | boot work and its VM test | S3's |
| **S5. Complete:** S4, disk state at login, monthly full check (R9 and R10 of the second disks spec; no timer exists) | alerts, offsite copy, services | two small increments (inferred) | S3's |

Supporting only one known machine would be cheaper than S3, but the machine is unknown.

#### Choice: S4

S3 breaks the owner's constraint on updates. S5's extras are already owed by the disks spec, and neither installing nor reaching the server needs them.

1. **S1.** It tests the riskiest assumption; if it fails, the boot or disk design changes first.
2. **SSH, network without Wi-Fi, users.** The cloud role reuses these; can run beside step 1.
3. **Role, placeholder, `test:host` for servers.** Today the installer's plan stops on a server (`installer/program/internal/installation/nix/plan.nix:18`); step 4 removes that, so it must add an explicit refusal.
4. **Security analysis, then the installer:** disk list, key stick, ISO test. **First server installable and reachable**, after the owner's yes on formatting (ADR 0041).
5. **Automatic return,** first for lost access, then for a version that does not start. The second is harder: with Secure Boot on, GRUB refuses a one-time start (`claude_docs/code/modules/boot.md:122`, inferred there). Until then, update with a screen attached.

#### Critical Files for Implementation
- `roles/server.nix`
- `modules/boot/loader.nix`
- `modules/network/options.nix`
- `installer/program/internal/installation/nix/plan.nix`
- `core/vm-test/machines.nix`

## Sources

Read on 2026-12-24, with `gh`, `curl` and `nix`:

- nixpkgs `23bf3288`: `grub.nix`, `sshd.nix`, `getty.nix`; systemd 262, `logind.conf.xml`.
- OpenSSH 10.6p2, `sshd_config.5`: a penalty for each source, on by default (S4).
- srvos `bcaa6266`: no sleep, no emergency mode, keys only.
- deploy-rs `0ce0cab9`, `README.md`: a version not confirmed goes back (S8).
- Proxmox VE, "Host Bootloader", 2026-11-25; Fedora CoreOS docs `68923087`,
  `storage.adoc`: start files on every disk (H1).
- Working Backwards, allthingsdistributed.com, 2006: the press release, then the FAQ.
- The last green runs of monadOS.

Not verified: the real machine; a server built offline from the ISO; a whole server
started.
