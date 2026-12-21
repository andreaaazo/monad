<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Spec of the disks of the server, 2026-12-19

- Budget: 1200 words (the user decided, 2026-12-19)
- Skill: /pm-definisci
- Commit read: `a2a46b1`, with uncommitted changes of other sessions, untouched here.

## Summary

No server host can exist: the server role has no disk layout, and the owner's hardware
stands idle. Scope, narrowed by the owner to the disks: every count and kind of disk,
each choice a format fixes made at the first one. Riskiest assumption: one layout serves
every count and mix with no later reformat. Level: full, a formatted layout is one-way.

## Problem

- The owner installs and manages the server remotely, and swaps a dead disk on site;
  the guests feel it.
- A server host has no root file system (`claude_docs/code/roles.md`, verified).
- No issue on the forge, no usage data: the owner's word.

| Question | Answer, 2026-12-19 |
| --- | --- |
| Its data | builds and cache, game worlds, archives and backups, services |
| Hardware | every hardware, managed remotely |
| After a reboot | back alone, encrypted |
| Priorities | always on, speed, space; never lose data, read as a constraint |
| One of two or more disks dies | keeps running, nothing lost |
| Downtime | 99.9% a month |
| Offsite copy, alerts | one hour lost at most; alerts not important now |

## Press release and FAQ

**A monadOS server keeps its data through a dead disk.** For the owner of a monadOS
server, which until today could not be installed. The installer now lays out the disks of
any server: with two or more, one can die while it runs and nothing is lost; after a
power cut it comes back alone, and a disk taken out reads as noise. "A disk died on
Sunday; I swapped it Monday, and nobody on the game server noticed." Start: the
installer, role server.

- One disk? It installs once the host states that its death loses all.
- A new disk later? It joins with no reformat.
- Cost? VM tests and benchmarks in CI; the installer learns to ask for a list of disks
  (`installer/program/schema.nix:46-51`).

## Goals and non-goals

- G1: installs on every hardware, and grows with no reformat. G2: no data lost to one
  dead disk or a corrupted block. G3: unattended at boot, unreadable off the machine.
  G4: the most speed, then the most space, each measured.
- Not: the offsite copy, alerts, services, network, updates, by the owner's scope; a second
  machine, as 99.9% fits one.

## Success metrics

| Metric | Target | Guardrail | Measure | Read |
| --- | --- | --- | --- | --- |
| Synced writes lost, a disk pulled under writes | 0 | writes go on | VM test | each CI run |
| Wrong data returned | 0 | an error, not silence | VM test | each CI run |
| Unattended boot | data mounted | a disk read elsewhere is noise | VM test | each CI run |
| Cases accepted | 1 to 4 disks, each kind, a mix | a refusal names its fact | VM test | each CI run |
| Redundant space | half the raw; more with parity (ADR 0036) | the first two rows | VM test | each CI run |
| Speed, per kind | set by the first run, then none worse | the rows above | `task bench:disks` | each merge |

## Requirements

| # | Priority, goal | Given, when, then |
| --- | --- | --- |
| R1 | must, G1 | any count and kind; the installer runs; it lays them out, or refuses naming the fact |
| R2 | must, G2 | two or more disks, one pulled under writes; data writable, no synced write lost; a new disk restores redundancy with no stop |
| R3 | must, G2 | a block changed on one disk; read; right data with two or more, else an error |
| R4 | must, G3 | nobody present; a reboot; data mounted. A disk read elsewhere: unreadable |
| R5 | must, G1 | a disk added to a running server; it joins, no reformat, no loss |
| R6 | must, G4 | mixed kinds; builds, services and games on the fastest, archives on the largest |
| R7 | should, G2 | one disk dead; the owner reads it in one command |
| R8 | must, G2 | two or more disks, one dead; a reboot; the system is reachable, the data unmounted until the owner acts (ADR 0035) |

- R6 is a must: tiers added later reformat (Plan, inferred).
- Qualities: 99.9% a month: a disk swap adds no downtime. The latency of the game
  during a rebuild: not measured, for `/perf-analizza`.
- Constraints: disko, the root emptied at boot (README "Tools"). The machine stolen whole:
  `/security-analizza`.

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

1. Every hardware against unattended encryption: settled, a key kept apart from the disk
   unlocks it anywhere (`crypttab.xml:99`, systemd 262.2).
2. A reboot with a dead disk: a stop is out of remote reach, coming back reduced is
   unseen without alerts (`local-fs.target`, systemd 262.2). Settled: R8, ADR 0035.
3. Space against data: btrfs parity is not for production (btrfs-progs 7.3); md parity
   over a check of each block repairs (Linux 6.18, mdadm-4.4). Settled: ADR 0036.

## Risks

- A1, riskiest: one layout fits every count and mix. Test: two disks, a third of another
  kind added, in a VM.
- A2: a disk pulled under writes loses nothing. Test: R2 in a VM.
- Kill: a synced write lost, or A1 needing a reformat, in the VM test of the first
  increment, read on the date of its `/revisiona`: stop, back to the owner. First: CI,
  then the owner's server.

## Proposed spec for README.md

Under "Operating System > Specs", after "Filesystem, RAM & I/O", `###### Server disks`:

- Every server hardware, one disk or many, of any kind; a disk added joins.
- One dead disk loses nothing, and stops nothing while it runs.
- A corrupted block is never returned.
- Back alone after a reboot; a disk taken out reads as noise.
- The most speed, then the most space, each measured.

Answer: "Aggiungila (Recommended)": added.

## To decide

| # | Choice | Recommendation | Answer |
| --- | --- | --- | --- |
| 1 | A reboot with a dead disk: reachable with data unmounted, or stopped | reachable | "Acceso, dati smontati (Recommended)", after a stop was shown unreachable: ADR 0035 |
| 2 | Space: in the kernel, out of it too, or mirrors only | in the kernel | "Solo nel kernel (Recommended)", after a false premise was corrected: ADR 0036 |
| 3 | The layout, a one-way door | every case at the first format; its yes with the migration plan at `/progetta` | "dobbiamo sviluppare per ogni caso"; the yes waits for the design |
| 4 | The proposal, for B1 and B5: "Each "To decide" is asked only after a critic has read its premise and its options." | add it | "Aggiungila (Recommended)": added to "Report" of the skill |

## Independent critique

- Level: full, because a formatted layout is a one-way door and `modules/disks/` is a
  critical part of `claude_docs/overview.md`.
- Critic: `.claude/agents/critic.md`, on the draft; critic B on ADRs 0035 and 0036.
- Plan: options it found that the author did not: a passphrase at boot, a degraded boot
  at once, tiers by kind, md parity under encryption, one case at a time. Choices it
  changed: every case at the first format instead of two disks first, R6 a must, R8 and
  its conflict.
- Count: 10 findings: 10 accepted, 0 rejected, 0 to decide; 0 withdrawn after the
  rebuttal. Cost: 62323 tokens, 2 minutes.
- Count A: Plan, no findings. Cost: 88137 tokens, 3 minutes.
- Count B: 8 findings: 8 accepted, 0 rejected, 0 to decide; 0 withdrawn after the
  rebuttal. Cost: 55513 tokens, 2 minutes.

### Brief

You are the independent critic of a product spec of the monados project (a NixOS flake), at `/home/andreaaazo/Dev/monad/monados`. Find what is wrong. Each finding with evidence anyone can rerun.

#### The work

The draft spec, whole: `/home/andreaaazo/.claude/jobs/5bcfe155/tmp/spec-draft.md` (outside the working tree). Its sections "To decide" and "Independent critique" are empty on purpose: they are filled after you.

#### The request, as the owner gave it

1. First message (Italian): "Ho bisogno che mi crei dei layout Disko per il setup da server. Ho bisogno veramente un server da corporate. Dei setup veramente perfetti per il server. Massimizzati per il server. Proprio da dev migliore al mondo."
2. The skill run with: "il ruolo server di monadOS: un server da corporate, con dischi pensati e ottimizzati solo per il server".
3. Mid-run correction (Italian): "ti ho chiesto di farmi solo i layout di disko non di progettare tutto il server" — only the disk layouts, not the whole server.

#### The answers of the interview (2026-12-19)

- What the server runs: builds and their cache, a game server, archives and backups, personal services (all four chosen).
- Today: "I already have the hardware but no system to run it; we develop the system so I load it on my hardware."
- Disks: every hardware (the role adapts to any server, 1 to N disks).
- After a blackout or a reboot: back in service alone, encrypted (a stolen disk unreadable).
- Priorities when they clash: "Tutto questo sempre acceso, massima velocita, massimo spazio. Mai perdere dati".
- With two or more disks, one dies: keeps serving, nothing lost.
- If the whole server is lost: a copy outside the home, encrypted.
- The hardware: "Non ti serve saperlo dobbiamo sviluppare per ogni caso non credo che cambi la cosa. La gestione e remota chiaramente."
- Users: the owner and whom the owner invites.
- Downtime: ~45 min a month, 99.9%.
- Data lost if the server vanishes: one hour at most.
- Alerts of a dying disk or a failed offsite copy: "Non e importante ora".

#### Evidence gathered

- No issue on the forge about a server, homelab, disko or RAID (`gh issue list --repo andreaaazo/monad --state all --search ...`); no usage data kept.
- `claude_docs/code/roles.md`: the server role has no setting, no slice and no layout; a server host does not evaluate.
- `claude_docs/code/contracts.md`: the server will have a disk structure of its own (the user decided).
- `claude_docs/code/modules/disks.md`: the workstation layout and its "Rejected" table (ZFS or bcachefs for `/`, the user decided; `/` emptied at every boot, the user decided).
- Pinned sources: store paths from `nix --extra-experimental-features 'nix-command flakes' flake archive --json --dry-run path:.` run in `monados/`; the draft's "Sources" names each file and line.

#### The bar, read each whole before you judge

- `/home/andreaaazo/Dev/monad/monados/CLAUDE.md` first.
- `.claude/skills/pm-definisci/SKILL.md`: the bar of the skill ("Role and bar", "Boundaries", "Precedence", the "Report" items).
- `claude_docs/principles.md`.
- `README.md`: its design characteristics and specs.
- `claude_docs/decisions/README.md`, the register of the ADRs, and any ADR it points to that bears on disks or the server.
- `.claude/skills/revisiona/checklist.md`, section "Reversibility and blast radius".
- `claude_docs/README.md`: "Limits" (a report holds 800 words without its "Independent critique") and "An argued choice".
- `claude_docs/code/modules/disks.md`, `claude_docs/code/roles.md`, `claude_docs/code/contracts.md`, `claude_docs/code/installer.md`.

#### The question

Find what is wrong. Each finding with evidence anyone can rerun. Also: does the spec solve the problem it states, no less and no more, given that the owner narrowed it to the disk layouts? Is each requirement testable? Is any requirement a solution in disguise, or does the spec name a technology it should leave to the design? Is a user missing? Can a metric be gamed? Is any claim unsourced, or any source misread (rerun them)? Is a conflict with a choice of the user, a principle or a design characteristic missed?

By words: no `WebFetch`, no long test (nothing that starts a virtual machine or a benchmark), nothing written in the working tree.

### Reply

- I was given the draft spec (`/home/andreaaazo/.claude/jobs/5bcfe155/tmp/spec-draft.md`), the request, the answers of the interview, the evidence and the bar. I was not given the author's verdict or the output of the `Plan` agent. "To decide" and "Independent critique" are empty on purpose. Because no finding is blocking or important to drop, this reply runs past 400 words.
- Tools: Read, Bash, WebSearch, SubagentHandback. Only Bash ran: `git`, `nix flake archive --dry-run`, `sed`/`grep` on the pinned store paths, `gh api` read-only on the upstream tags.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | The owner narrowed the work to the disk layouts, but the spec still holds the server: the metrics say "in service" and "0 s of service lost", R2 and R6 say "services run" and "in service", R8 needs a remote command while network is a non-goal, and R7 serves the offsite copy that the spec itself puts out of scope. | important | draft lines for R2, R6, R7, R8 and the non-goals; owner correction 3 | verified | the owner extending the scope again |
| 2 | The scope argument contradicts itself: the riskiest assumption it names is the unattended encrypted boot (R6), which one disk tests just as well, so "two disks first" does not test it "soonest". | important | draft "Scope" and "Risks A1" | verified | an argument that R6 needs two disks |
| 3 | Growing the server from two disks to N is missing as a requirement, so a server installed from increment 1 may need a reformat with its data on it, a one-way door the spec does not name. | important | draft Scope: "loses space until N follows"; checklist "Reversibility" lines 38-45 | inferred | a requirement "a disk added to a running server joins without a reformat" |
| 4 | Conflict 1 is overstated and the matrix misses an option: an unattended unlock also works with a key on a removable medium, or a FIDO2 token without user presence, so "TPM2 or a second machine" is incomplete. | important | `gh api ...systemd/contents/man/crypttab.xml?ref=v262.2` lines 99, 261, 1090; `systemd-cryptenroll.xml?ref=v262.2:549` | verified | none |
| 5 | Metrics can be gamed: R1 passes a layout that refuses everything but two disks; G4 "most speed" is only a guard of "none 10% worse", set right at the benchmark's 10% noise floor, against a "plain disko" with no meaning for N disks; "0 bytes lost" with no stated workload passes on static data while in-flight writes are lost. | important | draft metrics table; `claude_docs/code/modules/disks.md`, the Benchmark section on the 10% rule | verified | a counter-metric for each |
| 6 | Solutions in disguise and named technology: the space target "(N−1)/N" is single parity; the metrics, Risks and Conflicts name TPM, btrfs, ZFS, mirror and `virtualisation.tpm`; R5 dictates where each workload sits. The skill bar says "names no technology". | important | `pm-definisci/SKILL.md` "Role and bar"; draft | verified | owner constraints with sources (disko is one, from the README Tools list) |
| 7 | The (N−1)/N target loses data on a second failure during a rebuild of a large array, which breaks the driver the spec ranks first, "never lose data". | important | draft Scope drivers; btrfs-progs v7.3 `btrfs-man5.rst:463-470` | inferred | the target bounded by N, or double parity |
| 8 | The report has 1316 words before "To decide" is filled, against a budget of 800. | important | `claude_docs/README.md:37-38`; `wc -w` | reproduced | a budget the user raised |
| 9 | Goals are mapped wrong: R9 (immutable root) is tagged G1 and R7 (instant copy) G2, though neither serves that goal. | minor | draft Requirements table | verified | — |
| 10 | Users and qualities are missing: the person on site who swaps a disk when management is remote, and the latency the game players feel while a disk is rebuilt. | minor | interview answers; SKILL "qualities users feel" | inferred | — |

Minor findings dropped: 3. The kill criteria have no date; the commit read, `a721a69`, is not HEAD (`a2a46b1`) and is on no branch; the matrix cells carry no evidence and no measure of how sure they are.

- **Runner-up ("All at once"):** the owner's disk count is unknown, and asking for it is cheap. Settling the N-disk and mixed-kind requirement first avoids installing a mirror that must later be reshaped or reformatted with data on it. The disk schema of the server role is set once, before any host exists.
- **Right as it is:**
  - Every cited source line is correct: clevis `22-43`, `tpm2.nix:25`, `qemu-vm.nix:1016`, the disko examples, btrfs RAID56 "should not be used in production" (`Status.rst` marks it unstable), and cryptenroll `581-592`.
  - The rejected ZFS option is handled by the precedence rules, not proposed again.
  - Alerts are correctly kept as a conflict, not ignored.
  - The layout is named as a one-way door.
  - The single-disk case refuses unless the host states the risk.

### Brief A

You look for every product scope that would meet the goals below, for the monados project (a NixOS flake with flake-parts, disko, impermanence), at `/home/andreaaazo/Dev/monad/monados`. Read first: `CLAUDE.md`, `README.md`, `claude_docs/principles.md`, `claude_docs/sources.md`; then `claude_docs/code/modules/disks.md`, `claude_docs/code/roles.md`, `claude_docs/code/contracts.md`, `claude_docs/code/installer.md`, `claude_docs/code/benchmarks.md` as you need.

Rules, by words: no `WebFetch`; nothing written in the working tree (no file created or changed under `/home/andreaaazo/Dev/monad`); no long test (nothing that starts a virtual machine or a benchmark). Pinned sources are read as `claude_docs/sources.md` says: store paths from `nix --extra-experimental-features 'nix-command flakes' flake archive --json --dry-run path:.` run in `monados/`; GitHub with `gh api` at a pinned tag.

#### The problem

The monados server role exists only as an empty variant: no setting, no slice, no disk layout, so no server host evaluates (`claude_docs/code/roles.md`). The owner has server hardware and no system for it. The owner asked for the disk layouts of the server only ("only the disko layouts, not the whole server"), "corporate grade", "maximized for the server". The owner decided earlier that the server has a disk structure of its own, not the workstation's (`claude_docs/code/contracts.md`).

#### The users

The owner, who installs and manages the server remotely; indirectly, the people the owner invites to its services.

#### What the owner answered (2026-12-19)

- The server will run: builds and their cache, a game server, archives and backups of the workstations, personal services.
- Every hardware: the role adapts to any server, one to N disks, of any kind.
- After a reboot or a blackout: back in service alone, with the disks encrypted (a stolen disk unreadable).
- Priorities: always on, maximum speed, maximum space; never lose data.
- With two or more disks, one dies: keeps serving, nothing lost.
- An encrypted copy outside the home, one hour of data lost at most — but the owner scoped this request to the disk layouts only.
- Downtime: 99.9% a month. Alerts: not important now.

#### Evidence

- No issue on the forge; no usage data kept.
- The pinned btrfs-progs 7.3 says its RAID56 "should not be used in production" (`Documentation/btrfs-man5.rst`, tag v7.3 of kdave/btrfs-progs).
- The pinned nixpkgs has `boot.initrd.clevis` (TPM2, Tang, SSS pins), `boot.initrd.systemd.tpm2`, and `virtualisation.tpm` (swtpm) for VM tests.
- The pinned disko has examples for multi-disk layouts (`example/` of its source).

#### Drivers, in order

Never lose data (a constraint of the owner); then always on; speed; space; what CI can verify (every value chosen by a benchmark, principle 18; tests in CI, principle 4). Also the design characteristics of `README.md`.

#### The question

List every scope that would meet these goals — what the first deliverable covers and what follows, as product scope (which hardware cases, which guarantees, in which order), not the technical design — each with its evidence and what it costs or risks. Then say which one you would choose and why. Keep the reply under 500 words.

### Reply A

#### Scopes for the server disk layouts

I'd choose B (below): every disk count from 1 to N, encrypted disks, TPM2 unlock at boot, and a mirror that survives a disk dying while the server runs. The six scopes, A to F, follow the facts that limit all of them. I ran no VM and wrote nothing. Sources are the pinned store paths and `gh api` at tag v7.3 of btrfs-progs.

**Facts that limit every scope**
- **One disk:** no layout keeps the data when it dies; only the off-site copy does. DUP data costs half the space and only protects against bad sectors.
- **No parity RAID:** btrfs RAID5/6 "should not be used in production" (btrfs-man5.rst l.466-470). Redundant space is therefore 50% (raid1 or raid10) or 33% (raid1c3) (mkfs.btrfs.rst l.513-535). ZFS and bcachefs stay rejected ("not in the kernel", the user decided, `disks.md`), and nothing about that has changed.
- **A dead disk stops the boot:** systemd 262.2 `64-btrfs.rules` keeps a btrfs device unready until every member is present. Mounting without a member needs `degraded` (ch-mount-options.rst l.163).
- **TPM2 is not in disko:** pinned disko enrolls FIDO2 and a recovery key, not TPM2 (`lib/types/luks.nix` l.134-149, 277-288). TPM2 needs `boot.initrd.clevis` or systemd-cryptenroll. CI can test it with `virtualisation.tpm` (`qemu-vm.nix` l.1016), as the nixpkgs installer test does with swtpm.
- **One-way vs two-way:**
  - One-way: the partitions, an ESP on each disk, LUKS on each disk vs mdadm.
  - Two-way: the btrfs profile (balance `convert`, ch-balance-filters.rst l.84), a TPM keyslot added later, the degraded mount.
- **Installer:** it cannot ask for a list of disks (in `schema.nix`, `listOf` reads only an enum's values). The ISO also holds only a workstation system.

**Scopes**
- **A. Layouts only, passphrase typed at boot.** The cheapest, and the literal request. It fails "back in service alone": after a blackout at night the server stays down until the owner types. The 99.9% target allows only 43 minutes down a month.
- **B. Layouts for 1 to N disks of any kind**, with LUKS2, TPM2 unlock and a recovery key.
  - btrfs raid1, with raid1c3 metadata from three disks, and an ESP on every disk.
  - A disk that dies while running loses nothing. A reboot with a dead disk stops in the initrd, with the data safe.
  - Cost: TPM2 set up outside disko, the installer asking for a list of disks, and VM tests with 1 to 3 disks, swtpm, and a disk pulled out (`send_monitor_command`, test driver l.1194).
- **C. B plus booting with a dead disk, all at once.** It meets every answer of the owner, but it is the largest change. With no alerts ("not important now"), the server would run degraded unseen, and a second dead disk loses data. Here "always on" works against "never lose data".
- **D. Two tiers:** a fast pool for the system, builds, cache and game, and a bulk pool for archives and backups. It gains speed and space, but each value needs a multi-disk benchmark (principle 18), about 30 minutes in CI. Risk: a tier with one disk has no mirror, so mirroring must take priority until each tier has two disks.
- **E. mdadm RAID5/6 under LUKS** (disko `mdadm-raid5-args.nix`, `luks-on-mdadm.nix`). It gives (N-1)/N of the space. But btrfs then sees one copy, so it detects corruption without repairing it. There is a write hole, and the RAID level is fixed when the disks are formatted.
- **F. One hardware case at a time, the owner's first.** The smallest first step, but a later case may need other partitions, which means formatting the disks again.

**Choice: B**, then the boot with a dead disk together with the first alert, then D with its benchmark, then the off-site copy.
- B makes every one-way choice when the disks are first formatted and leaves only reversible choices for later.
- It meets "back in service alone", "a stolen disk unreadable" and "one disk dies, nothing lost", and the server never runs degraded unseen.
- A fails "always on", E gives up "never lose data" for space, and C ships the riskiest part without the alert that would show it.

**Question for the owner:** which disks does the server have? If it mixes NVMe, SSD and HDD, the tier rule has to be part of B, because splitting into tiers later means formatting the disks again.

##### Critical Files for Implementation
- /home/andreaaazo/Dev/monad/monados/roles/server.nix
- /home/andreaaazo/Dev/monad/monados/modules/disks/layout.nix
- /home/andreaaazo/Dev/monad/monados/modules/disks/options.nix
- /home/andreaaazo/Dev/monad/monados/installer/program/schema.nix
- /home/andreaaazo/Dev/monad/monados/modules/disks/vm-test/steps.py

### Brief B

You are the independent critic of two new ADRs of the monados project (a NixOS flake). Find what is wrong. Each finding with evidence anyone can rerun.

#### The work, whole

In the worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-spec/monados` (it holds the change; it is not yet committed):
- `claude_docs/decisions/0035-a-server-with-a-dead-disk-waits-for-its-owner-at-boot.md`
- `claude_docs/decisions/0036-a-file-system-out-of-the-kernel-may-be-weighed-for-the-data-of-the-server.md`
- their two lines at the end of `claude_docs/decisions/README.md`.

They record decisions the owner took while a product spec of the disks of the server role was written. The draft of that spec, before its "To decide" was filled: `/home/andreaaazo/.claude/jobs/5bcfe155/tmp/spec-draft.md`.

#### What the owner was asked and answered, word for word (2026-12-19, in Italian)

1. Question: "Un server di monadOS con un disco morto si riavvia (blackout, aggiornamento). Di default l'avvio aspetta tutti i dischi. Cosa deve fare?" Options: "Aspetta, dati salvi (Recommended)": "Non riparte finché non intervieni tu: senza avvisi, è il fermo stesso a farti accorgere. Costa il fermo fino al tuo intervento."; "Riparte ridotto da solo": "Torna in servizio con un disco in meno: sempre acceso, ma nessuno lo sa, e un secondo guasto perde i dati." Answer: "Aspetta, dati salvi (Recommended)".
2. Question: "Spazio dei dischi del server: con ridondanza e riparazione dei blocchi corrotti, nel kernel si tiene metà dello spazio grezzo. Per averne di più serve un file system fuori dal kernel, che hai già rifiutato per `/` della workstation. Cosa scegli per il server?" Options: "Metà, nel kernel (Recommended)": "Tieni il rifiuto: un modulo fuori dal kernel deve seguire ogni kernel che il progetto installa."; "Riapri per il server": "/progetta valuta un file system fuori dal kernel solo per i dati del server: più spazio, con riparazione."; "Parità senza riparazione": "Più spazio, ma un blocco corrotto viene solo trovato, non riparato: va contro 'mai perdere dati'." Answer (free text): "Non lo so credo che sia meglio riaprire per il server no?"
3. Earlier answers: the server comes back alone after a reboot, encrypted; priorities "sempre acceso, massima velocita, massimo spazio. Mai perdere dati"; with two or more disks, one dies: keeps serving, nothing lost; 99.9% a month; alerts "Non e importante ora"; every hardware.

#### The bar, read each whole before you judge

- `CLAUDE.md` of the worktree first.
- `claude_docs/templates/adr.md`, and `claude_docs/README.md` ("Limits": an ADR holds 600 words; "An argued choice"; "When to write what"; "The register").
- `claude_docs/principles.md`.
- `README.md` of monados: its design characteristics.
- `claude_docs/decisions/README.md` and one or two existing ADRs for their shape (as 0019).
- `claude_docs/code/modules/disks.md` ("Rejected") and `claude_docs/code/roles.md`.
- Pinned sources as `claude_docs/sources.md` says; btrfs-progs at tag v7.3 and systemd at tag v262.2 with `gh api 'repos/<owner>/<repo>/contents/<path>?ref=<tag>' -H 'Accept: application/vnd.github.raw'`.

#### The question

Find what is wrong. Each finding with evidence anyone can rerun. Also: does each ADR record what the owner decided, no less and no more? Does it pass the bar of an ADR, and keep the shape of an argued choice? Is each source cited right (rerun it)? Does either ADR contradict a choice of the user, a principle, or another ADR in force?

By words: no `WebFetch`, no long test (nothing that starts a virtual machine or a benchmark), nothing written in any working tree.

### Reply B

- I was given ADRs 0035 and 0036, their two lines in the register, the spec draft, the owner's answers word for word, and the bar. I was not given the author's verdict. The spec report, `claude_docs/reports/specs/2026-12-19-the-disks-of-the-server.md`, appeared while I worked, and I read it too.
- Tools: Read, Bash, WebSearch, SubagentHandback. I used only Read and Bash, and wrote nothing in the worktree.
- This reply runs past 400 words because none of the important findings could be dropped.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | 0035 does not say whether "waits" means the boot stops or the machine boots with its data unmounted, as R8 says. If the boot stops, the server is unreachable by SSH, root is locked, and the owner, who manages it remotely, must be at the console. The owner was never told this cost. | important | systemd v262.2 `units/local-fs.target`: `OnFailure=emergency.target`, `OnFailureJobMode=replace-irreversibly`; `modules/users/account.nix:21` `root.hashedPassword = "!"`; report R8, "data stay unmounted" | inferred (a VM test would show it; not run, by the no-long-test rule) | a VM boot with a disk pulled that stays reachable by SSH |
| 2 | 0035 says that by default the boot waits for every disk, but that is true only of btrfs. md starts a degraded array alone after 30 s, so with md (or another file system that 0036 reopens) the default comes back reduced. The decision has to bind whichever file system is chosen, and the Risks row "mounts with a disk less anyway" is then the default case. | important | mdadm-4.4 `systemd/mdadm-last-resort@.timer` `OnActiveSec=30`, and `.service` `mdadm --run` (version in the nixpkgs pin not checked) | verified upstream | the pinned mdadm not shipping these units |
| 3 | The options of 0035 leave out "boot, data unmounted (`nofail`), reachable": it fails loudly and keeps remote action. The project already does this for the workstation's bulk disk. | important | `modules/disks/layout.nix:281`, `modules/disks/crypttab.nix:14` | verified | a criterion on which `nofail` loses |
| 4 | Driver 1 of 0035 says a server running one disk short with no alert hides that the next failure loses the data. Yet the same decision keeps the server running silently when a disk dies while it runs, perhaps for months. The ADR does not say why driver 1 does not apply there, and the matrix has no row for it. | important | 0035 "Drivers" 1 and "Decision", first bullet | verified | a line naming answer 3 as the constraint that overrides driver 1 at runtime |
| 5 | Question 2, and the context of 0036, rest on the claim that more than half the space with repair needs a file system out of the kernel. That is false: dm-integrity under md RAID5/6 is in the kernel, turns a corrupted block into an I/O error, and md rewrites the block from parity. That option is missing (it costs speed and needs a journal against the write hole), and the owner answered on a false premise. | important | Linux v6.18 `dm-integrity.rst:20,25-26`; mdadm-4.4 `md.4:760-762`; Linux v6.18 `dm-raid.rst:202-206` | verified | a source showing md does not repair a block on which dm-integrity raised an I/O error |
| 6 | "Non lo so … no?" is a question back to Claude, yet 0036 records it as "Decided by: user", Accepted. The ADR quotes it honestly, but the question was never answered, and given finding 5 it should be asked again. | important | the owner's answer 2 | verified | a later clear yes from the owner |
| 7 | The proof for 0036's only risk ("the evaluation of every host in the fast checks") runs `nix flake check --no-build`, which compiles no kernel module. No server host exists yet, so nothing is evaluated for the server. | important | `scripts/flake/check:132-133`; `hosts/` holds only `vader` | verified | a check that builds the module against the pinned CachyOS kernel |
| 8 | Both "Critique" sections point to an "Independent critique" section that the report does not have yet, and neither names the strongest objection, as the template requires. They should read PENDING or be filled in. | minor | the report's headings, read with `grep -n '^## '` | verified | that section added with the objection |

One minor finding was dropped: 0036 cites `btrfs-man5.rst:466-470`, while the quote is at lines 468-469.

- Runner-up (for 0035): `nofail` with SSH up. A server with no data cannot serve, so it still fails loudly, and the owner can act from wherever they are. For 0036: keep the rejection, as recommended. Finding 5 opens an in-kernel route to more space, so no out-of-tree module has to follow the custom kernel.
- Right as it is:
  - The other citations reran correctly: `ch-mount-options.rst:163` (degraded, off by default), `64-btrfs.rules.in` (`SYSTEMD_READY=0` until the file system is complete), and the profile table in `mkfs.btrfs.rst` (RAID1 50%, RAID5 (N-1)/N).
  - Both ADRs are under 600 words (552 and 492 by `wc -w`, header included).
  - The register lines are added at the end, in the right shape.
  - 0036 does not override the user's rejection for `/` (`disks.md:188` scopes it to `/`) and says what changed.
  - 0035 records answer 1 faithfully, alerts are left out of scope as the owner said, and the risk with no mitigation is honestly called "a hope".

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: "in service" became "data mounted" and "data writable"; the instant copy cut; R7 one command | the spec, R2, R4, R7 | `work:` the owner narrowed the scope after the interview |
| 2 | Accepted: the riskiest assumption is now A1, which the chosen scope tests | the spec, "Scope", "Risks" | `work:` the argument named a risk its option did not test first |
| 3 | Accepted: R5, a disk added joins, a must | the spec, R5 | `held:` `.claude/skills/revisiona/checklist.md` |
| 4 | Accepted: conflict 1 settled by a key kept apart | `crypttab.xml:99-100,1090`, `systemd-cryptenroll.xml:549-553` at v262.2, rerun | `held:` `.claude/skills/pm-definisci/SKILL.md` |
| 5 | Accepted: synced writes under load, cases 1 to 4 disks, speed set by the first run | the spec, "Success metrics" | `held:` `.claude/skills/pm-definisci/SKILL.md` |
| 6 | Accepted: no technology in goals, requirements or metrics; it stays as evidence | the spec | `held:` `.claude/skills/pm-definisci/SKILL.md` |
| 7 | Accepted: the space target is half, more with parity weighed by ADR 0036 | `mkfs.btrfs.rst:512-531` at v7.3, rerun | `work:` the target followed one source, not the constraint |
| 8 | Accepted: the user raised the budget to 1200 | the user's answer, 2026-12-19 | `held:` `claude_docs/README.md` |
| 9 | Accepted: R7 cut, R9 moved to the constraints | the spec | — |
| 10 | Accepted: the swap on site in "Problem"; the latency for `/perf-analizza` | the spec | — |
| B1 | Accepted: asked again; the system boots reachable, data unmounted | `local-fs.target` at v262.2 and `modules/users/account.nix:21`, rerun; ADR 0035 | `bar:` To decide 4 |
| B2 | Accepted: ADR 0035 binds any file system | `mdadm-last-resort@.timer` at mdadm-4.4, rerun; nixpkgs pins 4.6 with `install-systemd` | `work:` one file system's default read as every one's |
| B3 | Accepted: the option added, and chosen | ADR 0035, "Options" | `held:` `claude_docs/README.md` |
| B4 | Accepted: the constraint that wins at runtime is named | ADR 0035, "Drivers" | `work:` the decision split by time, the drivers not |
| B5 | Accepted: asked again on the right premise; in the kernel | `dm-integrity.rst:18-26` at v6.18, `md.4:759-762` at mdadm-4.4, rerun; ADR 0036 | `bar:` To decide 4 |
| B6 | Accepted: the user answered again, plainly | the answer "Solo nel kernel (Recommended)" | `work:` an answer that asks back is answered, then asked again |
| B7 | Accepted: the risk now proved by the benchmark and a VM test | ADR 0036, "Risks" | `work:` a proof named a check that builds nothing |
| B8 | Accepted: both name their strongest objection | ADRs 0035 and 0036, "Critique" | — |

### Rebuttal

None: no finding was rejected.

## Sources

- nixpkgs `23bf3288`: `clevis.nix:22-43`, `systemd/tpm2.nix:25`, `qemu-vm.nix:1016`.
- disko `a4a30114`: `example/` (`boot-raid1`, `luks-btrfs-raid`, `mdadm-raid5-args`).
- btrfs-progs `v7.3`: `btrfs-man5.rst:463-470`, `Status.rst:223-226`,
  `mkfs.btrfs.rst:512-531`, `ch-mount-options.rst:163`.
- systemd `v262.2`: `crypttab.xml:99,1090`, `systemd-cryptenroll.xml:549,581-592`,
  `rules.d/64-btrfs.rules.in`, `units/local-fs.target`.
- Linux `v6.18`: `dm-integrity.rst:18-26`; mdadm `4.4`: `md.4:759-762`,
  `systemd/mdadm-last-resort@.timer`.
- `installer/program/schema.nix:46-51`. Tools: `gh` 2.107.0, nix; read 2026-12-19.
- Not read: the PR/FAQ of Amazon at its origin.
