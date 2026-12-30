<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Production readiness review of the first server at home, 2026-12-30

- Skill: /sre-analizza
- Commit read: `4557a01f`

## Summary and verdict

**Not ready**: the owner's yes, their keys, the steps, the role in the installer and a release are missing. Nothing
found loses data past what the ADRs accept. Run level: full.

## What launches

The role `server`, on its owner's first real machine: a first release.

## The items

| Item | Evidence | Status |
| --- | --- | --- |
| 1 Objectives | ADR 0176; no measure | missing |
| 2 Detection | disks, stick: at login; a failed service, the clock, a full disk: nowhere | missing; no alerts: user's decision, ADR 0035 |
| 3 Capacity | journal 1 GiB, 90 days; no load tried | missing |
| 4 Rollout | way back green (`update-*`); role refused (`schema.nix:7`); `stable` 160 commits behind | missing, blocks |
| 5 Data | no backup, no restore | missing, blocks the first data with no other copy |
| 6 Dependencies | a failed update keeps the version; no time: untold. Another monadOS's disk can start instead, or stop the menu (QEMU) | missing |
| 7 Security | `2026-12-30-the-server-role.md`: none blocking, five important | met |
| 8 Ownership | the owner; CI's issues; `/sre-indaga` | met |
| 9 Docs | no steps to install, nor to update with the PC lost | missing, blocks |
| 10 Privacy | law: not applicable, own data (inferred); serials, key: public | the yes missing, blocks |
| 11 Tests | 551 of 611 faults caught; `disks-mute` flaky, 3 of 27; no real hardware | met |

## Blockers

1. The user's yes, in person, to each loss below.
2. The user's SSH keys in `people/`: none today, so the installer stops. By hand, after 1.
3. The steps, from `source/2026-12-30-prr-the-first-server-at-home/the-day.md`, and the security report's 1 to 3:
   `/implementa claude_docs/reports/designs/2026-12-26-a-server-installed-from-the-iso.md 7`.
4. The role leaves `notYet`, after 1 to 3:
   `/implementa claude_docs/reports/designs/2026-12-26-a-server-installed-from-the-iso.md 8`.
5. A release, `gh workflow run monados-release.yml`: once `stable` holds 2 to 4, build the ISO.

### To read before the yes

Bold: one-way.

| Loss | ADR | You see |
| --- | --- | --- |
| **Chosen disks and stick erased, layout fixed; the recovery passphrase on your paper alone** | 0130 | last screens |
| **Disk models and serials public** | 0109 | a screen |
| **Your SSH key public**: one for servers alone, a second off the PC | – | – |
| **A new stick closes older ones**; today a lost one opens the disks | – | – |
| Machine and stick stolen together: all is read; fix the stick elsewhere, on a cable | 0037 | – |
| A disk dies, the power goes at once, it returns alone; or, rarely, a disk copy is cut: newest writes | 0123, 0129 | – |
| A block that breaks unseen is erased on the old disk too | 0132, 0139 | `status` |
| `keep` erases a half; halves mounted by hand lose files; a warning can be lost | 0108, 0152 | a question |
| Once a disk came back, the other never does alone: you replace it | 0132 | `status` |
| A start failed with disks open, or three panics: off until you go there | 0112, 0137 | its screen |
| A restart with a dead disk: data closed | 0035 | login |
| Programs written 57% slower, read 38%; large files 71%; synced writes 56% fewer; small reads wait double; processor double; half the room | 0113, 0119, 0121, 0141, 0153 | slowness |
| Our start alone, two versions, UEFI; clock after 5.2 s; 100 MiB more memory | 0095, 0089 | menu |
| Updates by hand, their data not undone; no repository there; no entry from outside | – | greeting |

## To decide

`manager-sessioni-claude`, delegated, said yes to 1 to 6.

1. Objectives: ADR 0176.
2. No backup blocks the first data, not the installation.
3. The greeting names services, clock, full disks later, before the first service.
4. Another monadOS's disk: a step.
5. No watchdog until a hang.
6. One disk pulled once, before data.
7. The line of `/sre-analizza` that finding B1 proposes. PENDING: the user.

## Independent critique

- Level: full, because it is the readiness of a first launch to users.
- Critic: `.claude/agents/critic.md`, three times: items 1 to 5, A items 6 to 11, B the draft of the items, the losses and
  the day.
- Count: 7 findings: 7 accepted, 0 rejected, 0 to decide. Cost: 175k tokens, 2 minutes.
- Count A: 13 findings: 13 accepted, 0 rejected, 0 to decide. Cost: 202k tokens, 2 minutes.
- Count B: 9 findings: 9 accepted, 0 rejected, 0 to decide; its 3 blocking withdrawn after the rebuttal. Cost: 159k
  tokens, 2 minutes.
- Word for word, but for `<repo>` and `<scratch>` in place of the paths of a computer.

### Brief

> You audit five items of a production readiness review, before the first launch. The project is `<repo>/monados`.
>
> What launches: the role `server` of monadOS on one real machine, in the home of its owner, its first real install; the owner is its only user and its only operator. Reviewed at `4557a01f`, 2026-12-30.
>
> Values, evaluated on the example host `r2d2` at that commit: kernel 6.18.71, systemd 262.2, mdadm 4.6, btrfs-progs 7.3, cryptsetup 2.8.9, chrony 4.9; TCP port 22 alone; `services.smartd`, `system.autoUpgrade` and `power.ups` off; `RuntimeWatchdogSec` unset; no `hung_task_panic` nor `softlockup_panic`; `panic=10`, `boot.panic_on_fail`; journal persistent, 1 GiB, 90 days; timers: `btrfs-scrub@`, `fstrim`, `monad-disks-md-check@`, `monad-disks-try-stick`, `nh-clean`. `installer/program/schema.nix`: `notYet ? [ "cloud" "server" ]`. `stable` is at 9a113e2f, 160 commits behind. The last green run of `monados.yml` on `main` is 09682e7a (run 52730584201); that of 4557a01f is in progress.
>
> Trial, GRUB 2.14 with `modules/boot/grub/server.cfg` in QEMU, a disk of another monadOS added: with signatures off, the version of that disk starts first when its serial or its turn is higher; with signatures on, its `monados/turn`, which is not signed, leaves only the entry "Files missing or old? Start from one disk", and no timeout.
>
> Sources, read today: Google SRE book, chapter 32 "The Evolving SRE Engagement Model" and appendix E "Launch Coordination Checklist" (sre.google/sre-book); systemd v262.2 `man/systemd-system.conf.xml` (`RuntimeWatchdogSec=` is off by default); mdadm 4.6 `mdadm.8.in` (`--monitor --scan` ends with neither mail nor program set); nixpkgs c4761e97 `nixos/modules/tasks/swraid.nix`, `services/monitoring/smartd.nix`, `services/backup/`.
>
> Read first, in `<repo>/monados`: `CLAUDE.md`, `claude_docs/principles.md`, `.claude/skills/revisiona/checklist.md`, `README.md` ("Design characteristics", "Update a Server"), `installer/README.md`, `claude_docs/code/roles/server.md`, `claude_docs/code/modules/disks/` (`status.md`, `start.md`, `program.md`, `stick.md`), `claude_docs/code/modules/boot/` (`confirm.md`, `trial.md`, `turn.md`), `claude_docs/reports/specs/2026-12-25-the-server-role.md` and `2026-12-19-the-disks-of-the-server.md`, `claude_docs/reports/designs/2026-12-26-a-server-installed-from-the-iso.md`, ADRs 0035, 0087, 0091, 0095, 0113, 0130.
>
> Your items:
> 1. Service level objectives: defined, measured where users feel them, with an error budget.
> 2. Detection: alerts on the symptoms users feel, each with its runbook; where the owner sees them.
> 3. Capacity: a load test against the expected peak with a margin, in CI or staging, never on the machine of the user; the limits known (disk, memory, logs, old versions).
> 4. Rollout: in stages; a switch that turns it off; the way back tested, not only written.
> 5. Data: backups taken and one restore tested; each migration with its plan, its backup and its test before the release.
>
> For each item return: its evidence (`file:line`, a value, a command and its output), its status ("met", "missing", or "not applicable" with the reason), and whether it blocks. An item blocks when its lack can lose or expose data, leave no way back, or hurt users with no one told; a finding you read blocks by "Scale of gravity" of `.claude/skills/revisiona/checklist.md`. A choice whose ADR says "Decided by: user" is not a defect: name it as such. A rejected option of an ADR is not proposed again.
>
> Find what is wrong. Each finding with evidence anyone can rerun. No WebFetch, no long test, no virtual machine, nothing written in the working tree; any command that may not end under `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120`. Reply in 400 words at most, blocking findings first.

### Brief A

> You audit six items of a production readiness review, before the first launch. The project is `<repo>/monados`.
>
> What launches: the role `server` of monadOS on one real machine, in the home of its owner, its first real install; the owner is its only user and its only operator. Reviewed at `4557a01f`, 2026-12-30.
>
> Values, evaluated on the example host `r2d2` at that commit: kernel 6.18.71, systemd 262.2, mdadm 4.6, btrfs-progs 7.3, cryptsetup 2.8.9, chrony 4.9; TCP port 22 alone; `services.smartd`, `system.autoUpgrade` and `power.ups` off; `RuntimeWatchdogSec` unset; no `hung_task_panic` nor `softlockup_panic`; `panic=10`, `boot.panic_on_fail`; journal persistent, 1 GiB, 90 days; timers: `btrfs-scrub@`, `fstrim`, `monad-disks-md-check@`, `monad-disks-try-stick`, `nh-clean`. `installer/program/schema.nix`: `notYet ? [ "cloud" "server" ]`. `stable` is at 9a113e2f, 160 commits behind. The last green run of `monados.yml` on `main` is 09682e7a (run 52730584201); that of 4557a01f is in progress.
>
> Trial, GRUB 2.14 with `modules/boot/grub/server.cfg` in QEMU, a disk of another monadOS added: with signatures off, the version of that disk starts first when its serial or its turn is higher; with signatures on, its `monados/turn`, which is not signed, leaves only the entry "Files missing or old? Start from one disk", and no timeout.
>
> Sources, read today: Google SRE book, chapter 32 "The Evolving SRE Engagement Model" and appendix E "Launch Coordination Checklist" (sre.google/sre-book); systemd v262.2 `man/systemd-system.conf.xml` (`RuntimeWatchdogSec=` is off by default); mdadm 4.6 `mdadm.8.in` (`--monitor --scan` ends with neither mail nor program set); nixpkgs c4761e97 `nixos/modules/tasks/swraid.nix`, `services/monitoring/smartd.nix`, `services/backup/`.
>
> Read first, in `<repo>/monados`: `CLAUDE.md`, `claude_docs/principles.md`, `.claude/skills/revisiona/checklist.md`, `claude_docs/overview.md`, `README.md` ("Update a Server"), `installer/README.md`, `claude_docs/code/modules/network.md`, `claude_docs/code/modules/ssh.md`, `claude_docs/code/modules/boot/remote.md`, `claude_docs/reports/specs/2026-12-25-the-server-role.md` and `2026-12-25-the-server-role-on-every-hardware.md`, `claude_docs/reports/designs/2026-12-26-a-server-installed-from-the-iso.md`, the reports of `claude_docs/reports/security/`, `claude_docs/reports/quality/2026-12-30-disks-boot-installer-network-ssh.md`, `claude_docs/reports/performance/2026-12-30-what-ships.md`, the latest of `claude_docs/reports/incidents/`, ADRs 0035, 0037, 0087, 0089, 0099, 0109, 0113.
>
> Your items:
> 6. Dependencies: the failure of each outside dependency handled (GitHub, the caches of Nix, NTS time servers, the router and its DHCP and DNS, the power): timeouts, retries, a fallback or a clear error.
> 7. Security: a recent report of the security audit on what launches; each of its findings not done, graded; none blocking left open. An audit of the server role is being written now by another session: judge what is in the repo.
> 8. Ownership: who is told when it breaks, and how; the incident process.
> 9. Docs: the runbook of install, update and repair, and `claude_docs/overview.md` in line with what launches.
> 10. Privacy and the duties of the law, where they apply.
> 11. Performance and tests: the budgets hold; each acceptance criterion of the specs has its test; the flaky rate is known.
>
> For each item return: its evidence (`file:line`, a value, a command and its output), its status ("met", "missing", or "not applicable" with the reason), and whether it blocks. An item blocks when its lack can lose or expose data, leave no way back, or hurt users with no one told; a finding you read blocks by "Scale of gravity" of `.claude/skills/revisiona/checklist.md`. A choice whose ADR says "Decided by: user" is not a defect: name it as such. A rejected option of an ADR is not proposed again.
>
> Find what is wrong. Each finding with evidence anyone can rerun. No WebFetch, no long test, no virtual machine, nothing written in the working tree; any command that may not end under `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120`. Reply in 400 words at most, blocking findings first.

### Brief B

> You judge the draft of a production readiness review, before the first launch: the role `server` of monadOS on one real machine, in the home of its owner, its first real install; the owner is its only user and its only operator. The project is `<repo>/monados`, at `4557a01f`, 2026-12-30.
>
> The work: `<scratch>/critique/draft.md`: the eleven items with their status, the blockers in order, the losses the owner reads before saying yes, and the steps the owner follows on the day of the installation.
>
> What was asked: ready or not ready, what is missing in order, and the list the user follows on the day of the installation, in plain words. The first real disk is erased by the user alone. A loss an ADR accepted is not reopened: it is listed with its ADR in one table the user reads before saying yes.
>
> The bar, read first, in `<repo>/monados`: `CLAUDE.md`, `claude_docs/principles.md`, `.claude/skills/revisiona/checklist.md` ("Scale of gravity" above all), the section "Production readiness review" of `.claude/skills/sre-analizza/SKILL.md`, the ADRs the draft names, with 0035, 0037, 0087, 0089, 0095, 0099, 0108, 0109, 0113, 0119, 0121, 0123, 0129, 0130, 0132, 0139, 0152. Then the code and docs that each claim names: `installer/program/`, `installer/README.md`, `modules/disks/`, `modules/boot/`, `claude_docs/code/`.
>
> Judge above all: is each fact of the draft true, with the file it names? Does each item that blocks block, and does one that does not deserve to? Is the order of the blockers right, and does each command do what it says? Does the table of losses leave out one that an ADR in force accepted for a server, or say one wrongly? Can a person who is no expert follow the day as written, and does any step lose data, lock the owner out, or meet a program that behaves otherwise than the step says?
>
> Find what is wrong. Each finding with evidence anyone can rerun. A choice whose ADR says "Decided by: user" is not a defect; a rejected option of an ADR is not proposed again. No WebFetch, no long test, no virtual machine, nothing written in the working tree; any command that may not end under `systemd-run --user --scope --expand-environment=no -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120`. Reply in 400 words at most, blocking findings first, each with its gravity.

### Reply

> - Given: five items, evaluated values, a GRUB trial and the bar. Not given: the real machine, or the logs of the trial. Past 400 words, so that no important finding is dropped.
> - Tools: Read, Bash, WebSearch, SubagentHandback (only Bash and SubagentHandback used). Nothing was written in the working tree.
> - Correction to the brief: the last green `monados.yml` run on `main` is `f56cd09d` (run 52736612413), later than `09682e7a`. 53 commits separate it from `4557a01f`.
>
> | Item | Status | Blocks |
> | --- | --- | --- |
> | 1. Objectives | missing | no |
> | 2. Detection | missing: disk faults show only at login. No alerts is the owner's choice (ADR 0035, "Decided by: user") | no |
> | 3. Capacity | missing | no |
> | 4. Rollout | partly met: the way back is tested, the stages are not in the steps | not as a finding; the install waits for the release (below) |
> | 5. Data | missing. Migration not applicable: no server exists yet | **yes**, before any data the owner cannot lose |
>
> | # | Finding | Gravity | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- |
> | 1 | No backup exists and no restore was tried, so theft, fire, a mistake or a second dead disk loses everything. The owner asked for "one hour lost at most". | blocking | `specs/2026-12-19-the-disks-of-the-server.md:35`, left out of scope at `:56` and `specs/2026-12-24-the-server-role.md:81`. `installer/program/internal/layout/words.go:33` says "Two copies are no backup", but no step makes one. `open_pair` (`installer/vm-test/server.py:698`) copies only `@persist/keys` out | verified | a backup and one restore, or the owner's written yes to launch without |
> | 2 | The 99.9% a month target (about 43 minutes) has no measure and no budget. ADR 0035 accepts services "down for days", so the two conflict. | important | same spec `:34`; ADR 0035, "Risks" | verified | a measure, or a target the owner restates |
> | 3 | A kernel that hangs without a panic stays down until someone cuts the power, and nobody is told. | important | `boot/trial.md`, "Open points"; `RuntimeWatchdogSec` unset (brief). The 2026-12-25 server spec, `:56`, makes a watchdog a non-goal, while the study, `:95`, leaves it to this review | verified in text | a decision with its reason |
> | 4 | Nothing warns of a filling disk, a failed service or a failing drive. The login greeting reads only disk sets and updates. | important | `modules/disks/greeting.nix`; no free-space check in `status`; no unit of `r2d2` has `onFailure` (evaluated); `smartd` off (brief) | verified | a login line for each |
> | 5 | No load at an expected peak was tested, and use at rest was never measured. | important | `benchmarks/results/server.jsonl` is 0 bytes; `roles/server.md`, "Open points" | verified | a first `bench:server` run and a stated peak |
> | 6 | The owner's steps leave out the one real-hardware stage: `fio` before any data, whose bad result reopens a format that only a reinstall changes. | important | ADR 0113, "Confirmation"; `grep -n fio installer/README.md` is empty | verified | that step in the README |
> | 7 | A leftover disk of another monadOS can start in the server's place, or stop the menu with no timeout. The README's "unplug" advice covers only Secure Boot on. | important | `server.cfg:22,65,136`; `installer/README.md:67`; the brief's trial | code verified, trial not rerun | a server step, or a check of whose disk it is |
>
> - Release condition, a deliberate gate: `stable` also refuses the role (`notYet`, `schema.nix:7`), and the README builds the ISO from `stable`. Install only from a released commit, green in both workflows.
> - Known limits: journal 1 GiB and 90 days; two versions, plus those of the last 14 days; start partitions 4 GiB. No automatic cleanup when the store fills (`min-free` unset).
> - After an update goes back, the data stay as the new version wrote them (`README.md:255`). `/.snapshots` is mounted, but I found nothing that writes to it. This matters from the first database.
> - Runner-up, launch now: the base holds no service and no data, so a loss costs a reinstall. That holds only if finding 1 is closed before the first data arrive.
> - Right as it is:
>   - The way back is tested: `update-running`, `update-restarted`, `update-shut-out`, `update-cut` and `update-hung` ran in the green run.
>   - `installer open` writes nothing to the disks: its test compares their digests before and after.
>   - Disk faults come with their next step, at login.
>   - Load tests stay off the owner's machine (ADR 0001).

### Reply A

> Given: items 6 to 11 and your values. Not given: the security audit in progress. I did not rerun your GRUB trial, and I ran no virtual machine. This reply runs past 400 words so that no important finding is dropped; the paths start from `<repo>/monados`.
>
> Tools: Read, Bash, WebSearch (unused), SubagentHandback.
>
> | Item | Status | Blocks |
> | --- | --- | --- |
> | 6 Dependencies | missing in part (5, 6) | no |
> | 7 Security | missing (1) | yes |
> | 8 Ownership | CI met; machine partial (8) | no |
> | 9 Docs | missing (2, 3) | yes |
> | 10 Privacy, law | law not applicable: one owner, own data at home (inferred, no legal source read); privacy waits on ADR 0109 (4) | through 4 |
> | 11 Performance, tests | missing in part (9) | through 4 |
>
> | # | Finding | Gravity | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- |
> | 1 | No security audit covers the server role; ADR 0037 leaves the machine stolen with its stick to that report. | blocking | `reports/security/` holds only `redact` and `what-a-host-publishes`; ADR 0037, "Risks" | verified | the report, with no blocking finding open |
> | 2 | There is no install runbook for a server: the README says the installer refuses one. H9 and the H20 readings are missing. | blocking | `installer/README.md:97-98`; design of 2026-12-26, increments 7 and 8 | verified | those increments merged and in `stable` |
> | 3 | With the PC lost, no written way updates the server alone (S7, a must), and no step asks for a second key off the PC. `installer repair` with the recovery passphrase is still a way back in. | important | `code/modules/boot/remote.md`, "Open points"; ADR 0099, "Risks"; `grep -i "second key" installer/README.md` is empty | verified | the steps and their test |
> | 4 | One-way choices still wait for the owner's own yes: the format losses, the halves, the public serials. | blocking before the erase | ADRs 0108, 0109, 0113, 0123, 0126, 0129, 0132, 0141; `code/roles/server.md:43` | verified | the owner's recorded yes |
> | 5 | If the board's clock is lost, time may never recover: NTS servers are names, names need TLS to Quad9, and TLS needs a valid date. Updates would then fail; SSH should still work. | important | `modules/network/dns.nix`, `time.nix`; `code/modules/boot/turn.md`, "Not tried: whether NTS… mends the clock alone" | inferred | a VM test starting with an old clock |
> | 6 | "Back alone after a power cut" also needs the firmware set to power on when mains return; no step says so. | important | `README.md:121`; `grep -i power installer/README.md` is empty | verified in text | that step |
> | 7 | Another monadOS disk left inside can stop an unattended start. `turn.md` accepts the unsigned `turn` because a writer could delete files anyway, which does not cover an added disk. No server step warns of it. | important | your trial; `turn.md`, "Whose turn"; security report, "Next" | your trial, not rerun | a test with a foreign disk |
> | 8 | A failed unit that is not a disk's tells nobody, even at login; lost time sync is one case the docs admit. | important | `nix eval` of `r2d2`: no service has `onFailure`; `modules/disks/greeting.nix`; `code/modules/network.md:176-177` | verified | a failed unit shown at login |
> | 9 | The rest budget (S18) has no number: `bench:server` had never run when its doc was written, and it came after the last green commit I found, f56cd09d. | important | `code/roles/server.md`, "Open points"; 39c4760d | verified | a green run of it |
> | 10 | A swapped `key.pub` still passes `secrets:check`; harmless until the first secret. | important | `code/modules/secrets.md`, "Open points" | verified in the doc | `sync` listing every reader |
>
> Three minor findings follow:
> - `overview.md:58-61` gives the workstation's update (`nh os switch`, three versions), not the server's test, switch and confirm with a menu of 2.
> - The monthly stick check and the new-stick steps are in `main`, not in `stable`.
> - Alert #464 (Settings) is still open.
>
> **User's decisions, not defects**
> - No alerts for a dead disk (ADR 0035): the owner learns of it at login.
> - The key stick stays in the machine (ADR 0037).
> - Quad9 over TLS only.
>
> **Runner-up:** launch once 1, 2 and 4 close. The machine starts with no data, and the owner is beside it with a screen, so 3 and 5 to 10 could follow before real data goes on.
>
> **Right as it is**
> - GitHub or the cache failing: by the README, an update that errors leaves the running version or goes back alone.
> - CI reds open an issue by themselves, and `/sre-indaga` covers a hurt system.
> - Repair, reading the files and replacing the key stick each have written steps.
> - S9 and "Wide" of H19 now have `server-wide`; the quality report is out of date there.
> - Size: `test:host` fails past 1700 MiB. The spec proposed 1500; the last reported size was 1489, before the nixpkgs sources left.
> - Flakiness is measured: seven jobs in 693 runs, `disks-mute` the worst at 3 of 27, its issue since closed.

### Reply B

> - Given: the draft, the bar and the code at `4557a01f`. Not given: its "To decide", though item 5 cites "To decide 2". I read about 20 ADRs, not the whole register. The brief named no conclusion. This reply runs past 400 words, and no blocking or important finding was dropped.
> - Tools: Read, Bash, WebSearch (unused), SubagentHandback.
>
> | # | Finding | Gravity | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- |
> | 1 | Step 14 cannot end: after the first disk pulled comes back, the second one pulled is refused. It never reads `disks: whole`, and the owner is left to replace or erase a healthy disk. Fix: pull one disk, once. | blocking | ADR 0132: "Once one disk of a mirror has come back, the other no longer does: a person replaces it". `precedes` in `modules/disks/program/internal/halves/halves.go:211` wants a number under 2, but the returned disk has 2. `halves.py` pulls one disk only | verified in code, not run | a VM test that pulls A, then B, and ends whole |
> | 2 | The speed row understates a one-way loss, so the yes would not be informed. The project's own figures: programs written up to 57% slower, read 38%, a large file 71%, small synced writes 56% fewer, processor work for the disks up to double. The draft says 44, 34 and 68, and leaves out the last two. | blocking | `docs/options.md:1277-1281`. ADRs 0126 and 0141 ("On the user's list before the first server") and 0153 ask for this yes, and none is named | verified | a later ADR that withdraws those figures |
> | 3 | No blocker puts the owner's real SSH keys in the repo. Step 3 makes them on the day, after blocker 5 has built the release that must hold them. The installer then finds nobody who can enter, and stops. Fix: a blocker before 5, after the audit and the yes. | blocking | `people/vader/person.nix`: `sshKeys = { }`; `luke` is a placeholder; `errNobody` in `installer/program/internal/interview/entrant.go` | verified | a real key at the released commit |
> | 4 | The table leaves out accepted losses: after a disk has come back once, the other needs replacing (0132); after the unlock, a failed start stops the server, and so does a panic after three restarts in a row, off the network until someone goes there (0112, "to be confirmed by the user in person"; 0137); mirrored disks give about half their room (0113). | important | those ADRs | verified | rows that say it |
> | 5 | The 0129 row hides the loss: "taken as good" means that a start erases the only copy of a write. | important | ADR 0129, "What is left" | verified | – |
> | 6 | Blocker 5's command releases the last green commit, which may be older than the role or the keys. An ISO built from it still refuses the server. Fix: check that `stable` holds both before building. | important | `scripts/release/choose`, usage and `main` | verified | a commit argument in `monados-release.yml` (it has none) |
> | 7 | Step 15 leaves out that the server's files must be merged and released to `stable` before the update. | important | `reachFormat` in `installer/program/internal/installation/server.go`: "Until it is in the branch stable, no update of %[1]s works" | verified | – |
> | 8 | Step 7's `installer prepare` lacks the name of the host. | minor | usage in `installer/program/cmd/installer/main.go`: `installer prepare HOST` | verified | – |
> | 9 | The cited `modules/disks/start.md` does not exist there; it is `claude_docs/code/modules/disks/start.md`. | minor | `ls modules/disks` | verified | – |
>
> - Runner-up: make the missing backup block the installation. Its case: detection is only at login, and nothing technical enforces step 16. The draft's line, the first data with no other copy, still holds, since an empty server loses nothing.
> - Right as it is:
>   - "Not ready" holds: `notYet` refuses the role, and no audit of it exists.
>   - `stable` is 160 commits behind; `f56cd09d` is green in monadOS, with 53 commits after it.
>   - 551 of 611 and 3 of 27 match the quality report; `server.jsonl` is empty.
>   - Increments 7 and 8 of the design are what blockers 2 and 4 say, in the right order.
>   - Accepting no alerts is the user's choice (ADR 0035).
>   - `erase`, the photo at "Done", which stick to take out, and comparing the identity match the installer's texts.
> - Not checked: the GRUB trial of a foreign disk, the `time-epoch` claim, and that a full disk shows nowhere.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: item 5; it blocks the first data, not an empty server (To decide 2) | no `services.restic`, `borgbackup` or `btrbk` in the repo; `words.go:33` | `work:` a copy was left out of scope by the user |
| 2 | Accepted: ADR 0176 | the spec of 2026-12-19, line 34; ADR 0035 | `work:` numbers of one spec |
| 3 | Accepted, kept: To decide 5; the first hang settles it | `trial.md`, "Open points"; the spec of 2026-12-25, line 56 | `work:` a choice left to this review |
| 4 | Accepted: item 2, To decide 3; until then the day looks at each | `r2d2` evaluated again: no unit has `onFailure`; `greeting.nix` | `work:` this machine |
| 5 | Accepted in part of its evidence: `bench:server` has since run green, run 52745838712; no peak is stated without a service | the jobs of the run | `work:` a date |
| 6 | Accepted: `the-day.md`, "After", step 5 | `grep -n fio installer/README.md`: nothing | `held:` `claude_docs/decisions/0113-the-format-of-the-disks-of-a-server-stays-with-its-losses-accepted.md` |
| 7 | Accepted: `the-day.md`, "Before", step 6; open point of `turn.md` | the trial, seven starts in QEMU | `work:` this start |
| A1 | Accepted, met since: the audit of the role came during this run, none blocking | `2026-12-30-the-server-role.md` | `work:` two sessions side by side |
| A2 | Accepted: blocker 3 | `installer/README.md`, first lines | `work:` an increment not made |
| A3 | Accepted: blocker 3; the second key in `the-day.md` | `remote.md`, "Open points"; ADR 0099 | `held:` `claude_docs/reports/specs/2026-12-25-the-server-role.md`, H9 |
| A4 | Accepted: blocker 1, and the table | the ADRs it names | `work:` yeses that wait |
| A5 | Accepted, kept: systemd holds the clock past 2026-11-05, so only a certificate younger than that shuts it out. A start in a VM with that date settles it | nixpkgs `c4761e97`, systemd, `time-epoch` | `work:` not tried |
| A6 | Accepted: `the-day.md`, "Before", step 7 | `README.md:121` | `work:` this machine |
| A7 | Accepted, as 7 | as 7 | as 7 |
| A8 | Accepted, as 4 | as 4 | as 4 |
| A9 | Accepted, kept: the run is green, its numbers unread; `/perf-analizza` reads them | run 52745838712 | `work:` a date |
| A10 | Accepted, kept: no secret exists; the owner reads each `key.pub` that changes | `secrets.md`, "Open points" | `work:` before the first secret |
| A11 | Accepted, minor: `overview.md` says it | its diff | – |
| A12 | Accepted, minor: blocker 5 | `git log 9a113e2f..4557a01f` | – |
| A13 | Accepted, minor: it stays red while the rules of GitHub are relaxed | issue #464 | – |
| B1 | Accepted: step 8 pulls one disk, once | ADR 0132; `halves_test.go`, "a number that md gives twice", run again: it stays out | `bar:` `.claude/skills/sre-analizza/SKILL.md`, "Production readiness review", after "Each item has its evidence": "A step or a loss that the report hands to a person is checked as a finding is, against the program it names and the latest ADR of its area: what it uses up, whether it can end, and what must be there before it." Its case: this draft |
| B2 | Accepted: the figures of `docs/options.md`; 0126 left out, superseded by 0141 | `docs/options.md:1409-1411`; ADR 0141, "Consequences" | `bar:` the same line |
| B3 | Accepted: blocker 2, and "Before", steps 4 and 5 | `people/vader/person.nix`; `entrant.go`, `errNobody` | `bar:` the same line |
| B4 | Accepted: three rows | ADRs 0112, 0132, 0137 | `held:` `.claude/skills/sre-analizza/SKILL.md`, phase 1: every ADR in force |
| B5 | Accepted: "newest writes" | ADR 0129, "What is known" | `bar:` the same line |
| B6 | Accepted: blocker 5, "Before", step 5 | `scripts/release/choose` | `bar:` the same line |
| B7 | Accepted: "After", step 9 | `server.go`, `reachFormat` | `bar:` the same line |
| B8 | Accepted, minor: "The day", step 1 | `main.go:48` | – |
| B9 | Accepted, minor: the path left out | `ls modules/disks` | – |

### Rebuttal

To the critic of the draft, B:

> Your nine findings are accepted; none is rejected. The draft became three files. Read how each blocking finding was fixed, and for each say "withdrawn" or "kept", with new evidence.
>
> - 1, the second disk: `<repo>/monados/claude_docs/reports/reliability/source/2026-12-30-prr-the-first-server-at-home/the-day.md`, "After, before any file of yours", step 8: one disk, once, with what it uses up and "Do not try the second disk".
> - 2, the speed: `<scratch>/critique/head.md`, "To read before the yes": the figures of `docs/options.md`, with ADRs 0113, 0119, 0121, 0141, 0153 (0126 is superseded by 0141).
> - 3, the SSH keys: the same file, blocker 2, before the release; and `the-day.md`, "Before", steps 4 and 5.
>
> Your other findings, in the same files: 4 and 5, rows of the table; 6, blocker 5 and "Before", step 5; 7, "After", step 9; 8, "The day", step 1; 9, the path left out.
>
> Do not open new findings, unless a fix loses data or locks the owner out. Read only, no long test, no virtual machine. 150 words at most.

Its answer:

> All three blocking findings are withdrawn. I read the fixes; I ran nothing.
>
> - **1, the second disk: withdrawn.** Step 8 pulls one disk, once, says what that uses up, and forbids the second. That matches ADR 0132 and `precedes` in `halves.go:211`. `disks-halves` covers the same return, by pulling one disk while it runs.
> - **2, the speed: withdrawn.** The row now carries 57, 38, 71 and 56%, double waits and double processor work, as `docs/options.md:1277-1281` does. You are right on 0126: its status is "Superseded by 0141", so I was wrong to ask for it.
> - **3, the SSH keys: withdrawn.** Blocker 2 comes before the release. "Before", steps 4 and 5, puts both keys in `person.nix` and builds the ISO only once `stable` holds them, so `errNobody` is not met.
>
> Findings 4 to 9 are fixed too. I found no fix that loses data or locks the owner out.

## Sources

- Today: Google's SRE book, chapter 32, appendix E; systemd 262.2, mdadm 4.6, chrony 4.9, nixpkgs `c4761e97`; run
  52745838712.
- Tools: `gh`, `nix eval`, `go test`, QEMU, GRUB 2.14.

Not verified: real hardware; the numbers of the first `bench:server`, green; whether a board that lost its clock finds
the time.
