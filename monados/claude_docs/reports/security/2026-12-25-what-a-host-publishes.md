<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Security audit of what a host publishes, 2026-12-25

- Skill: /security-analizza
- Commit: 2f9bf485

## Summary

- No real disk is in the repo or its history. The first real host publishes its own, for good.
- Who reads a name gains no access. The danger: two equal disks can share the number of the maker
  (EUI, WWN) that the installer prefers, and it erases the wrong one.
- Worth the most: proposals 1, 2.

## Surface

`host.nix` (disks, login, time zone, repository), `key.pub`, `person.nix` (Git identity, keyboards,
SSH keys). No secret file yet.

## Threat model

Assets: the data on the disks; the owner's privacy; the secrets. Adversaries: any reader; who later
holds a disk; a scanner; a disk with a number not its own.

| Path, by rank | It allows | Control |
| --- | --- | --- |
| equal disks share a number | a reinstall erases the other | none |
| an old monadOS disk stays in the PC | it is opened by its label | servers only (ADR 0049) |
| a pull request swaps a `key.pub`, in the secrets too | the next rotation encrypts for a stranger | the owner's eye |
| a scanner tries a published SSH key | finds a server, no way in | at home, the firewall |
| who holds a disk looks its name up | its past owner, no data | none |
| a reader has a serial | the warranty page | other names first |

## Scorecard

No standard fits; no earlier level.

| Dimension | Level | Evidence |
| --- | --- | --- |
| 1 Surface | 2 | a serial is only marked |
| 2, 3, 5, 7 | 3 | one person, by key; LUKS; pinned |
| 4 Input | 1 | a shared number is trusted |
| 6 Secrets | 2 | a swapped key passes |
| 8 Privacy | 1 | 29 of 113 numbers hold the end of the serial |
| 9 Detect | 1 | nothing sees a swapped key |
| 10 Systems | not applicable | none runs |

## Proposals

### 1. Name every disk by its model and serial

- Threat: the first path. Linux gives a shared EUI to the disk that answers first (`core.c:4053`). On
  SATA the name moved at each event, and the installer took the twin (trials). Rare: bug 216049 of
  the kernel, none in 97 public reports.
- The choice, argued: ADR 0109. 154 of 177 disks have that name, 23 SCSI ones another; virtual
  ones may have none.
- Door: one-way at the first real host; before it, revert. Effort: S.
- Tests: `machine_test.go`, the type. Touches: `modules/disks/options.nix`,
  `installer/program/internal/{machine,interview}/`, `installer/vm-test/hosts.nix:90`.

### 2. Stop on another disk with our labels

- Threat: the second path. A workstation opens its partitions by labels that every monadOS disk has;
  they moved in the trial.

| Option | Risk removed (3) | Design cost (2) | Effort (1) |
| --- | --- | --- | --- |
| Keep | none | none | none |
| `<device>-part<k>`, as servers | all | breaks `installer enroll` (`program.nix:18`), `core/vm.nix` | M |
| **The installer stops** | all at install | one check | S |

- Just before the format it reads each partition (`lsblk`), and says: unplug the disk, or run
  `sfdisk --part-label <disk> <n> <name>` (tried), after which the old system no longer starts.
- The second also covers a disk added later.
- Door: two-way; revert. Test: a disk outside the plan with that label. Touches: `installer/`, `disks.md`.

## Next

- Before the first secret: `secrets:sync` shows every reader (trial).
- Before a cloud server: its SSH key finds it ("Door 4" of its spec).
- An old disk added later: `/boot` and the system may come from two disks (inferred).

## Already the best

- `key.pub`, the time zone, the versions open nothing.
- `specs/2026-12-19-secure-boot.md` describes the owner's PC: harmless.

## To decide

Answered as recommended by `manager-sessioni-claude`, by delegation:

1. The name; the user confirms it in person before the first real machine.
2. The old disk: the stop.
3. One pull request, about 350 lines.
4. Waits for the user, for `checklist.md`, "State and data": "A name that picks what is erased is
   tried with two devices that share it, and with the declared one missing."

## Independent critique

- Level: full, because the user named it; the disks and the installer are critical parts.
- Critic: `.claude/agents/critic.md`, three times: dimensions 1 to 5, A dimensions 6 to 10, B the
  draft of the proposals.
- Count: 7 findings: 7 accepted, 0 rejected, 0 to decide; of the 4 blocking, 2 withdrawn after the
  rebuttal and 2 kept in part. Cost: 165k tokens, 3 minutes.
- Count A: 4 findings: 4 accepted, 0 rejected, 0 to decide. Cost: 108k tokens, 2 minutes.
- Count B: 8 findings: 8 accepted, 0 rejected, 0 to decide; its 2 blocking withdrawn after the
  rebuttal. Cost: 131k tokens, 3 minutes.

### Brief

> You audit, for the monados project (a NixOS flake), what its public repository tells about a machine, before the first real server exists, and whether the name `host.nix` gives a disk always reaches that disk, on any hardware and with equal disks: a wrong one is erased. Out: `facter.json` and `redact.nix`, audited in `claude_docs/reports/security/2026-12-25-redact.md`.
>
> Read first, in `/home/andreaaazo/Dev/monad/.claude/worktrees/security-disk-names/monados`: `CLAUDE.md`; `claude_docs/principles.md`; "Design characteristics" of `README.md`; `claude_docs/code/{hosts,people,installer,contracts}.md`; `claude_docs/code/modules/{disks,secrets,ssh}.md`; the ADRs 0028, 0049, 0076, 0085, 0099, 0107 in `claude_docs/decisions/`. Then `hosts/`, `people/`, `modules/{disks,secrets,ssh}/`, `installer/program/internal/{machine,interview,installation}/`.
>
> Surface: `hosts/<name>/{host.nix,key.pub}`, `people/<name>/{person.nix,owner.pub,*.sops.json}`, all with their Git history, which is never rewritten; the names in `/dev/disk/by-id` that the installer reads and writes.
> Threat model. Assets: the data on every disk of a machine; that nobody ties a machine, a disk or an address to its owner beyond what the owner publishes; the secrets; who enters a server. Adversaries: any reader of the repository, for good; who later holds a disk (resold, stolen, returned); a scanner of the internet; and, with no malice, a disk whose maker gave it a name that is not its own.
> Sources: nixpkgs as pinned, `/nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source`; systemd 262.2, `/nix/store/cd7m9q6a5xg08vs9ppq2fxfniyplrw4j-source` (`rules.d/60-persistent-storage.rules.in`, `src/udev/`); Linux 6.18.68 `drivers/nvme/host/{core,sysfs,pci}.c` and OpenSSH `auth2-pubkey.c` in `/home/andreaaazo/.claude/jobs/2dbf5628/tmp/src/`.
>
> Give each of these dimensions a level (0 missing, 1 by hand, 2 defined, 3 enforced and tested, 4 tested and watched, or not applicable, with its reason) and its findings:
> 1. Surface. 2. Authentication. 3. Authorization. 4. Input and output handling: from the names of the disks to `host.nix` and to the erase. 5. Data at rest and in transit.
>
> Find what is wrong. Each finding with evidence anyone can rerun, its gravity (blocking, important, minor), and what it really allows: a theoretical risk is said to be one. "Nothing to change" is a valid result. Read only: write nothing in the working tree, no long test, no virtual machine. Never write the value of a real identifier, only its kind and path. At most 400 words, the minor findings dropped first.

### Brief A

> You audit, for the monados project (a NixOS flake), what its public repository tells about a machine and its owner, before the first real server exists. Out: `facter.json` and `redact.nix`, audited in `claude_docs/reports/security/2026-12-25-redact.md`.
>
> Read first, in `/home/andreaaazo/Dev/monad/.claude/worktrees/security-disk-names/monados`: `CLAUDE.md`; `claude_docs/principles.md`; "Design characteristics" of `README.md`; `claude_docs/code/{hosts,people,installer,contracts}.md`; `claude_docs/code/modules/{disks,secrets,ssh}.md`; the ADRs 0028, 0029, 0033, 0076, 0084, 0085, 0099, 0100, 0107 in `claude_docs/decisions/`. Then `hosts/`, `people/`, `roles/`, `modules/{disks,secrets,ssh,network}/`, `scripts/secrets/`, `installer/program/internal/{machine,interview,installation}/`.
>
> Surface: `hosts/<name>/{host.nix,key.pub}`, `people/<name>/{person.nix,owner.pub,*.sops.json}`, all with their Git history, which is never rewritten.
> Threat model. Assets: that nobody ties a machine, a disk or an address to its owner beyond what the owner publishes; the secrets, today and in the years an encrypted file stays public; who enters a server. Adversaries: any reader of the repository, for good; who later holds a disk (resold, stolen, returned); a scanner of the internet; a contributor who changes a public key in a pull request.
> Sources: nixpkgs as pinned, `/nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source`; systemd 262.2, `/nix/store/cd7m9q6a5xg08vs9ppq2fxfniyplrw4j-source`; Linux 6.18.68 `drivers/nvme/host/{core,sysfs,pci}.c` and OpenSSH `auth2-pubkey.c` in `/home/andreaaazo/.claude/jobs/2dbf5628/tmp/src/`.
>
> Give each of these dimensions a level (0 missing, 1 by hand, 2 defined, 3 enforced and tested, 4 tested and watched, or not applicable, with its reason) and its findings:
> 6. Secrets and keys: `key.pub`, `owner.pub`, the encrypted files and what they leave in clear. 7. Dependencies, only those that make or read these files. 8. Privacy: the names of the disks, the names of machines and people, the SSH keys, the time zone, the versions. 9. Detect and recover: a key or a name that should not be there. 10. The systems it runs: what the published data gives to who attacks one.
>
> Find what is wrong. Each finding with evidence anyone can rerun, its gravity (blocking, important, minor), and what it really allows: a theoretical risk is said to be one. "Nothing to change" is a valid result. Read only: write nothing in the working tree, no long test, no virtual machine. Never write the value of a real identifier, only its kind and path. At most 400 words, the minor findings dropped first.

### Brief B

> You attack the draft of a security audit of the monados project (a NixOS flake): `claude_docs/reports/security/2026-12-25-what-a-host-publishes.md`, in `/home/andreaaazo/Dev/monad/.claude/worktrees/security-disk-names/monados`: its surface, its threat model, its two proposals, its "Next" and its "Already the best".
>
> What was asked: before the first real server, what the public repository tells about a machine beside `facter.json`; whether the names of the disks in `host.nix` hold the serial number; what it really allows, real risk and not theory ("nothing to do" is a valid answer); the smallest remedy that holds on any hardware and with equal disks, without the installer choosing the wrong disk, since a wrong name formats a disk, and what happens to the hosts already written. Rewriting the history of Git is out. At most two pull requests.
>
> Read first, there: `CLAUDE.md`; `claude_docs/principles.md`; "Design characteristics" of `README.md`; `.claude/skills/revisiona/checklist.md`; "An argued choice" of `claude_docs/README.md`; the ADRs 0028, 0049, 0076, 0085, 0099, 0100, 0107 in `claude_docs/decisions/`; `claude_docs/code/installer.md`, `claude_docs/code/modules/disks.md`, `claude_docs/code/core.md`. Then `installer/program/internal/{machine,interview,installation}/`, `modules/disks/{options,layout,server}.nix`, `core/vm.nix`.
> Trials and sources, in `/home/andreaaazo/.claude/jobs/2dbf5628/tmp/`: `go/program/internal/machine/` (`ownNames` in `machine.go` is a prototype of proposal 1, `equal_test.go` its trial); `vm/sata.nix` and its output `vm/log2`; `src/` (Linux 6.18.68 `core.c`, `pci.c`, `sysfs.c`; OpenSSH `auth2-pubkey.c`). systemd 262.2: `/nix/store/cd7m9q6a5xg08vs9ppq2fxfniyplrw4j-source`; disko: `/nix/store/gz2vzqjg2fw3j3m1yx7c3qw697m4a3ys-source`; nixpkgs: `/nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source`.
>
> Find what is wrong: a proposal that does not remove its threat, a case where the installer still erases the wrong disk, a claim its evidence does not hold, an option left out or weighed unfairly, a cost not named. Each finding with evidence anyone can rerun, and its gravity (blocking, important, minor). Read only: write nothing in the working tree, no long test, no virtual machine. Never write the value of a real identifier. At most 400 words, the minor findings dropped first.

### Reply

> - Given: the brief, code, docs, ADRs and pinned sources. Not given: a real machine, a full facter report. No verdict of the author was in the brief. This reply runs past 400 words so that no blocking or important finding is dropped.
> - Tools: Read, Bash, WebSearch (not used), SubagentHandback.
>
> | # | Finding | Gravity | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- |
> | 1 | On a workstation the declared disk is used only for the partition table: format, boot and `crypttab` then open `/dev/disk/by-partlabel/disk-main-*` (or `disk-bulk-bulk`), the same on every monadOS disk, so a former one left plugged in can be formatted if its partition is not LUKS, or opened and written if it is. | blocking | `nix eval` of vader gives those paths in `partitions.*.device`, `boot.initrd.luks.devices.system.device` and `crypttab`; `modules/disks/layout.nix` sets no partition `device`; ADR 0049 fixed this for the server only. | paths reproduced, collision inferred | a VM with a second old monadOS disk that always stays untouched |
> | 2 | With two NVMe disks of one EUI, Linux clears the identifiers of whichever is probed second, so a `nvme-eui.…` in `host.nix` can name the other disk at the next start, and a reinstall erases it. | blocking | `core.c`, `nvme_init_ns_head`: "use of /dev/disk/by-id/ may cause data corruption"; a scratch Go test with the link swapped: `Find` accepts either disk. | kernel read, `Find` reproduced | a check that ties the link to one disk across starts |
> | 3 | Two SATA disks with one WWN share one link, which goes to the last disk udev processed; disko triggers udev after each partition, so the link can move in the middle of a format. | blocking | `udev-node.c`, end of `link_update` (equal priority takes the link); disko `gpt.nix`, `udevadm trigger`; `ata_id.c` checks only the leading 5 of the WWN. | inferred | a VM with two equal WWNs that formats one disk only |
> | 4 | Equal disks cannot be told apart: the menu shows only model, size and type, and the confirmation adds a link but no serial, from facts read before the build. | blocking | `machine.go` `String()`, `facts.go` `describe`, `install.go` `confirm`; the same scratch test prints "Same, 1024 GiB, nvme" twice. | reproduced | a menu that shows the serial on screen |
> | 5 | The installer calls EUI and WWN names public, but each is a lasting identifier of one disk, so who later holds the disk can search the repository and find its owner, for good. | important | `machine.go` `Public()`; `sysfs.c` `wwid_show`; `installer.md`: "which tell no serial". | verified | proof that these identifiers cannot be read from the disk |
> | 6 | A disk with no such name gets its serial written in `host.nix` after a mere note, and no check refuses it before a push. | important | `facts.go` `describe`; `wholeDisk` in `options.nix` accepts it, and its example is a serial name; an open point of `installer.md`. | verified | a failing `task check` on a serial name |
> | 7 | A published SSH key lets a scanner ask any server whether it accepts that key, which ties an address to its owner; theoretical today, as the server role answers only its wired network and no key is published. | minor | `auth2-pubkey.c:289-300` (PK_OK with no signature); `roles/server.nix`; ADR 0099 does not name the risk. | verified in source | sshd that answers alike for unknown keys |
>
> One minor finding left out: `timeZone` tells the region.
>
> | Dimension | Level | Findings |
> | --- | --- | --- |
> | Surface | 2 | 5, 6 |
> | Authentication | 3 | 7 |
> | Authorization | 3 | none new; a swapped `key.pub` or `owner.pub` is a known open point |
> | Input and output | 1 | 1, 2, 3, 4 |
> | Data at rest and in transit | 3 | none |
>
> - Runner-up: keep every lasting identifier out of `host.nix`. The person picks by the serial shown on screen, the installer holds that one device through the erase and stops on a shared name, and the start uses a PARTUUID made at format. It answers 1 to 6; its cost is a choice asked again at each reinstall. ADR 0085 already does much of this for the cloud role.
> - Right as it is:
>   - The history of `hosts/` and `people/` holds no real disk name, SSH key or secret: only fictitious names and QEMU's.
>   - `nvme-nvme.…`, built from the serial, is never offered.
>   - The server layout uses `<device>-part<k>`, so finding 1 does not touch it; 2 and 3 do, through the declared name.
>   - `sshKeys` refuses options, comments and private keys; sshd takes keys only, for one person.
>   - Secret files must be encrypted, to post-quantum age keys only.

### Reply A

> - Given: the brief, the project docs and code, pinned sources, Git history. Not given: a real disk, server or secret, or your own conclusions. I judged history by the shape of the values. This runs past 400 words: no important finding was dropped.
> - Tools: Read, Bash, WebSearch, SubagentHandback. WebSearch was not used.
>
> | Dimension | Level | Why |
> | --- | --- | --- |
> | 6 Secrets and keys | 3 | post-quantum keys only, plan tested; a swapped key passes (2) |
> | 7 Dependencies | 3 | nixpkgs pinned; no fault found in what I read |
> | 8 Privacy | 1 | disk names rest on a menu note (1, 3) |
> | 9 Detect and recover | 1 | nothing detects a serial or a swapped key; Git keeps both |
> | 10 Systems it runs | 2 | the home server answers only its cables; the cloud risk is open (4) |
>
> | # | Finding | Gravity | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- |
> | 1 | A disk's serial number can be published for good: the installer only marks such a disk, then writes its name, and the schema accepts it. It affects common NVMe models: Linux drops the identifiers of those it lists as bogus, so only names with the serial remain. | important; blocking before the first real host | `interview/facts.go:58,185-191`; `core.c:1495-1515,1639` with `NVME_QUIRK_BOGUS_NID` in `pci.c` (SK Hynix P31, Crucial P2, Lexar NM610); `lib.evalModules` on `modules/disks/options.nix` returned `ata-MODEL_FAKESERIAL123` unrefused; that option's example (line 58) has the serial form | schema reproduced; disks inferred from source | a check that refuses such a name |
> | 2 | A pull request that swaps a host's `key.pub`, and the same recipient in its secret file, leaves `secrets:check` green. The attacker reads nothing then, but the next `sops rotate` encrypts to their key. `sync` shows only keys to add or remove, so never this one. No real secret exists yet, and an outside pull request needs the owner to merge it. | important | `plan.nix`, `changes`; scratch trial with sops 3.13.3: encrypt to owner and host, replace the host's recipient text, rotate with the owner key: the swapped key failed before and decrypted after. Known: `secrets.md`, "Open points"; ADR 0076 calls it "a hope" | rotation reproduced; green check inferred from code | `sync` listing every reader before the passphrase |
> | 3 | `nvme-eui.`, `nvme-uuid.` and `wwn-` names hide the serial but still name one disk. `Public()` claims such a name "tells nothing of it". Who later holds the disk can read the identifier without the passphrase, and match it to the host, the owner and what the disk held. It opens no data. | important | `machine.go:95-98,153`; `sysfs.c:112-119`; `60-persistent-storage.rules.in:39,44,144`; `host.nix` has `holds` | verified in source, not on a disk | identical identifiers on two such disks |
> | 4 | A published SSH key and login let a scanner confirm which internet server is the owner's, without the private key. This undoes ADR 0085 for a cloud server. It gives no entry. At home (`clients = "wired"`) it is theoretical from the internet. ADR 0099 omits this risk; the cloud spec leaves it open as "Door 4". | important before a cloud role, minor today | `auth2-pubkey.c:289-300`; `roles/server.nix`, `clients` and `keys`; `specs/2026-12-25-the-cloud-role.md:151` | verified in source | sshd giving the same reply for unknown keys |
>
> Two minor findings dropped.
>
> - Runner-up: keep `by-id`. It names one physical disk; labels were rejected because a returning disk repeats them (ADR 0049), and a slot path can point an erase at another disk. So the fix may be to keep the identifier out of Git, not to change how disks are found. If the user accepts 3, an ADR should say so; 1 needs a refusal either way.
> - Right as it is:
>   - I found no real disk identifier, `owner.pub` or real secret file in Git; `vader`'s disks are fictitious, and the first unfiltered report shows QEMU.
>   - The author email is GitHub's no-reply address.
>   - The SSH key type accepts no comment, option or private key.
>   - An extra recipient that no host declares turns `secrets:check` red, by its code.
>   - An `owner.pub` swapped alone does not get secrets re-encrypted: `sync` changes only files whose `owner.pub` matches the owner's copy.
>   - Time zone and versions: they narrow a region and a patch level but open nothing. Nothing to change.
>   - `key.pub` identifies a machine only to someone who already has its private key or the encrypted disk open.

### Reply B

> - Given: the draft, its bar, the code and the trials. Not given: the source of the "two pairs in bug 216049" and "29 of 113" figures, which I did not check. This reply runs past 400 words because every finding is blocking or important; 2 minor ones were dropped.
> - Tools: Read, Bash, WebSearch (unused), SubagentHandback.
>
> | # | Finding | Gravity | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- |
> | 1 | Proposal 2 breaks `installer enroll` on every real machine: the ISO takes the one partition path it opens from the reference host, so it becomes `/dev/disk/by-id/nvme-reference-part2`. The draft names only `core/vm.nix` as a risk, and updating the literal in `iso/tests.nix` would hide this. | blocking | `installer/iso/program.nix:18-37` (`inherit (system) device`); `iso/reference.nix:22`; `iso/tests.nix:144` | verified in the code, break inferred | a step that gives `enroll` the path of the real host |
> | 2 | Proposal 1 still lets the installer take the wrong disk with one model. It sees a clash only when both twins are listed. With the declared disk dead or unplugged, its twin answers the EUI and is accepted with no question; only the `erase` screen is left. "All but two models with one number" is false. | blocking | the prototype's `Read` and `Find`, lone twin B holding `nvme-eui.1`: `listed=1 found=true public=true`; `interview/facts.go`, `device` | reproduced in a scratch copy, on a fake `/dev` | a check that ties `host.nix` to the disk, not to its EUI |
> | 3 | Twins that share the serial too also escape: one keeps no usable link, `readDisks` drops it before `ownNames`, and the other passes as unique. "Always the serial" does not solve this one either. | important | same trial, B holding both links and A only `nvme-nvme.0`: `listed=1 found=true public=true` | reproduced; frequency unknown | the dropped disk being named, or stopping the run |
> | 4 | Proposal 2 brings the first threat to the boot. Today a blank twin added later is harmless, since the label finds the system. With `<EUI>-part2` in `host.nix`, a twin that answers first takes the link and the system is not found. "Risk removed: all" and "design cost: none" are wrong. | important | `core.c:4053-4060` clears the IDs of the later disk; finding 2 shows such a host keeps its EUI | inferred | a VM test with a blank twin added after the install |
> | 5 | The comparison in proposal 1 is unfair to "always the serial": it scores "all" on the heaviest driver and loses on publishing a serial, which the draft ranks last ("its warranty page") and says 29 of 113 public names partly show anyway. | important | the draft: weights 3 and 2, last row of the threat table, "The runner-up" | verified | a threat in which a reader uses the serial |
> | 6 | Proposal 1 does not reach the first real server, the reason for this audit: the installer formats no server yet, so its disks are declared by hand. One twin by EUI and the other by serial pass the schema, which compares only strings. | important | `disks.md`, "Open points"; `modules/disks/options.nix`, `allUnique` | verified; effect inferred | a check in `monad-disks`, or a written step |
> | 7 | The surface misses what `claude_docs/` publishes about the owner's real PC: its maker, Secure Boot state, Windows on another disk, Ubuntu, and a game. The question was what the repository tells beside `facter.json`. | important | `claude_docs/reports/specs/2026-12-19-secure-boot.md:27-34` | verified | a line that weighs and accepts it |
> | 8 | Proposal 2 leaves the written repair on the label, so with an old monadOS disk inside, the README still opens either one. | important | `installer/README.md:61`; `installer/vm-test/steps.py:389`; neither is under "Touches" | verified | both listed |
>
> - Runner-up: always write the serial. The declared name then follows one disk, present or not, which closes findings 2 and 4 with less code. Its price is a serial that the draft itself says opens nothing.
> - Right as it is:
>   - No real disk name turned up in the tree or its history: every `by-id` name I found is a placeholder or a QEMU one.
>   - With both twins present and distinct serials, the prototype drops the shared name and the installer asks again.
>   - On SATA the link and the label move at each event (`vm/log2`).
>   - `by-path` is rightly rejected.
>   - None of the equal-model groups in the public reports mixes disks with and without a public name.
>   - An old LUKS partition is opened, not formatted (`luks.nix`, `isLuks`).

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: proposal 2 for the install; the start, kept by the critic, is in "Next" and was decided by the manager session | `nix eval` of `vader`: four paths by label; in the trial the label moved at each event | `held:` `claude_docs/decisions/0049-a-server-finds-each-member-by-the-path-of-its-declared-disk.md`, for servers only |
| 2 | Accepted: proposal 1 | `core.c:4053-4060`; `Find` rerun on two links | `bar:` the line of "To decide", 4 |
| 3 | Accepted: proposal 1; the two cases kept, SAS and no serial, are rule 2 of ADR 0109: no name that another disk claims | trial: `udevadm info --query=symlink` lists the shared WWN on both disks | `bar:` the same |
| 4 | Accepted: the name with the serial tells the two lines apart; one serial for both stops the installer | rerun: two equal lines | `bar:` the same |
| 5 | Accepted: `installer.md` corrected; ADR 0109 accepts it | 29 of 113 numbers hold the end of the serial, against 0.12 by chance | `work:` the claim was never measured |
| 6 | Accepted: no longer a mere note, but a choice said before the file is written (ADR 0109) | `facts.go`, `describe` | `work:` an open point of `installer.md` |
| 7 | Accepted: "Next" | `auth2-pubkey.c:289-300` | `work:` minor |
| A1 | Accepted, but no refusal: 154 of 177 disks would have no safe name; ADR 0109, which the user confirms in person | the count on 97 reports; `pci.c`, the disks marked `BOGUS_NID` | `work:` as 6 |
| A2 | Accepted: "Next", before the first secret; its test: a swapped key is among the readers shown | sops rerun with throwaway keys: the stranger's key reads after `rotate`, the host's no longer | `held:` `claude_docs/code/modules/secrets.md`, "Open points" |
| A3 | Accepted, as 5 | as 5 | `work:` as 5 |
| A4 | Accepted: "Next", before a cloud server | as 7 | `held:` `claude_docs/reports/specs/2026-12-25-the-cloud-role.md`, "Door 4" |
| B1 | Accepted: proposal 2 changed, the paths stay | `program.nix:18-37` | `work:` a use of the path I had not searched |
| B2 | Accepted: proposal 1 changed to the serial, always | rerun: the lone twin is found by the EUI, not by the serial | `bar:` as 2 |
| B3 | Accepted: rule 2 and 3 of ADR 0109 | rerun: one disk listed of two | `bar:` as 2 |
| B4 | Accepted: falls with the change of 2 | the paths stay | `work:` as B1 |
| B5 | Accepted: the choice changed | the draft's own table | `held:` `claude_docs/README.md`, "An argued choice" |
| B6 | Accepted: the type refuses the three prefixes | `options.nix`, `wholeDisk` | `work:` servers are written by hand |
| B7 | Accepted: "Already the best"; the manager session agreed that nothing is to be done | the lines named | `work:` a report, not a host |
| B8 | Accepted: `installer/README.md` is under `installer/` in "Touches" | line 61 | `work:` as B1 |

After the rebuttal, B added three points, all accepted: `hosts.nix:90` is in "Touches"; the message
says that the old system no longer starts; the labels are read by `lsblk`, on each partition.

### Rebuttal

> The fixes proposed for your four blocking findings are in `claude_docs/reports/security/2026-12-25-what-a-host-publishes.md`, same worktree, "Proposals". All four accepted; it is an audit, so the code changes only when the user approves them.
> 1: proposal 2: the installer stops when a disk it will not erase holds a label it is about to write, and gives the command that renames that label. The path of the disk, as on servers, is weighed and loses: `installer/iso/program.nix:18` takes the path `enroll` opens from the reference host.
> 2 and 3: proposal 1: every disk is named by its model and serial, and the type refuses EUI, UUID and WWN. Trial on SATA: link and label move at each event (`/home/andreaaazo/.claude/jobs/2dbf5628/tmp/vm/log2`), the name with the serial does not.
> 4: that name, shown in the menu and at the confirmation, tells equal disks apart on the screen.
> For each of the four: do you withdraw it, or keep it with new evidence? At most 150 words, only on these four and on what the fix itself breaks.

Reply:

> These verdicts are on the proposals: the code still has all four.
>
> 1. **Withdrawn for the install; kept, important, for the start.** An old disk added later: `/boot` and `system` resolve their labels separately (evaluated), so an update can write one disk's ESP for the other's system (inferred). "No loss" is untested. The rename also stops the old monadOS from starting: say so, or unplug. Read labels per partition, just before the format: a link shows one disk. The ISO's modules add no `sgdisk`; check `sfdisk`.
> 2. **Withdrawn**: the NVMe name with the serial does not use the EUI.
> 3. **Withdrawn for SATA with a serial**: `log2` confirms it. **Kept, important, for two cases**:
>    - SAS: `scsi-3…` is the WWN under another prefix (`scsi_serial.c:38-41,487`), so refusing `wwn-` lets it pass.
>    - No serial: the link is `ata-<model>` alone (`ata_id.c:499-503`), shared by equal disks.
> 4. **Withdrawn**, if the installer refuses a name two disks claim: twins with one serial still look the same.

### Rebuttal B

> The fixes of your two blocking findings, in the same file (`claude_docs/reports/security/2026-12-25-what-a-host-publishes.md`, rewritten).
> 1: accepted. Proposal 2 no longer changes the paths of the partitions: the installer stops when a disk it will not erase holds a label it is about to write, and gives the command that renames that label. The path as on servers is now an option, with `installer enroll` (`installer/iso/program.nix:18`) as its cost.
> 2: accepted, rerun: with the declared twin unplugged the EUI is found on the other, the serial name is not. Proposal 1 is now "model and serial, always", and the type `wholeDisk` refuses EUI, UUID and WWN, so a server declared by hand is covered (your 6), and the boot of your 4 does not arise.
> For each of the two: do you withdraw it, or keep it with new evidence? At most 120 words, only on these two and on what the fix itself breaks.

Reply:

> I read the rewritten draft and code; I reran no trial.
>
> - **1: withdrawn.** The partition paths stay, so `installer enroll` keeps its label.
> - **2: withdrawn.** A serial name does not move to a twin with another serial; the draft states the shared-serial residual.
>
> What the fixes break:
>
> - **Proposal 1, important:** `installer/vm-test/hosts.nix:90` declares `wwn-old-bulk`, so `wholeDisk` refuses that host and `task test:iso` goes red (inferred). Add it to "Touches".
> - **Proposal 2, important:** renaming the label stops the old monadOS from starting, since it opens its system by that label (disko `gpt.nix:90`). The message must say so, and offer unplugging the disk first.
> - **Proposal 2, condition:** read the labels of each partition with `lsblk`; `by-partlabel` keeps one link and hides the second disk (`vm/log2`).

## Sources

- Linux 6.18.68, `drivers/nvme/host/`; systemd 262.2, `src/udev/`, `rules.d/`; disko `2e99380b`;
  OpenSSH `auth2-pubkey.c`, `master`.
- `bugzilla.kernel.org` 216049; `rushter.com/blog/public-ssh-keys`; CVE-2016-20012.
- Trials: QEMU, Go, sops. 97 public nixos-facter reports.
- Not verified: NVMe twins (Linux ignores the numbers of QEMU's), SAS, a RAID card.
