<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of a cloud server installed from the PC, 2026-12-30

- Budget: 2800 words without its critique (the session `manager-sessioni-claude`, which the user
  delegated, 2026-12-30)
- Skill: /progetta
- Commit: `81b372ec`

*kexec* is the call by which a running Linux starts another, with no firmware between. The *system in
memory* is the small NixOS it starts here: it lives in RAM, so the disk is free to be erased. An
*identity* is the `SHA256:` line of an SSH host key. A *credential* is a file that systemd hands to a
service. The *panel* is the provider's web page; its *console* shows the screen of the machine.

## Summary

- One command on the owner's PC checks the machine, starts a NixOS in its memory, and installs from
  there. The pieces exist; ours is what joins them.
- It lives in `installer/`: a folder `memory/` for that system, a `cmd/cloud` for the PC, and the steps
  of today. `modules/disks/virtual.nix` changes how it takes the passphrase.
- Level: full: `installer/`, `modules/disks/`, keys, a port that listens.

## Goals

Increment 12 of `claude_docs/reports/plans/2026-12-25-the-server-and-cloud-roles.md`; the requirements
are in `claude_docs/reports/specs/2026-12-25-the-cloud-role.md`.

| Goal | Met when, in `cloud-uefi` if no other is named |
| --- | --- |
| C2 by UEFI, half of C11 | virtio SCSI and DHCP: it starts from its disk, then takes one update by ADR 0087 |
| C3, written steps from the PC | the test runs the commands of `README.md`, word for word |
| C4, less than the least | Go, one test a fact; the disk keeps its bytes |
| C5, another identity | an impostor receives nothing; the system in memory refuses the panel's key |
| C6, the panel without effect | its password, key and script, still attached, do nothing after a restart |
| C10, a lost key or start | the disk opened again; the lost key refused in memory, by the new version, and after `nh os rollback` |
| C14, 256 bits in letters | Go; typed by key codes, under two layouts |
| Within 30 minutes | reckoned, no test holds it: 455 MB sent, 3 minutes at 20 Mbit/s |

The request, a tool instead of code of ours, holds for each piece; the tool that joins them all does not meet C5.

## Non-goals

- BIOS, static addresses, an enlarged disk: increment 13, with a design of its own. It finds one refusal to lift, the
  gap before partition 1 still free (ADR 0097), and a credential of systemd for an address (`network.network.*`).
- ARM, and Secure Boot turned on: refused by name.
- A home server installed this way; resuming a cut installation.

## Choices

Weights: Secure 5, Agnostic 4, Essential 4, Verifiable 3, Private 3. Choices 1 and 2 are ADR 0163; 3
and 4, ADR 0164.

### 1. What brings monadOS onto the machine

| Option | Secure: C5 | Agnostic | Essential |
| --- | --- | --- | --- |
| nixos-anywhere 1.14.0 | no: it sets `StrictHostKeyChecking=no` before our options, and ssh keeps the first (line 70; reproduced); a key of its own enters (543-566) | many providers | a patch; it retries without end (555, 834) |
| **nixpkgs' netboot system and `kexec-tools`, joined by our installer** | yes (trial) | root, or `sudo` with no password, on a Linux that allows kexec; Debian 13 tried | no new input; 200 lines with their tests |
| nixos-images' kexec system | copies every key of root, the panel's too | as above | one more input |

The status quo is no cloud server. Out at once: nixpkgs' images for providers and NixOS put over the running Linux, with no
encryption; a disk image from the rescue system, with keys born on the PC.

- **Why it wins**: Secure. It loses on Agnostic: one Linux tried.
- **The case for nixos-anywhere**: it handles `sudo`, waits, copies, mounts; the nine lines of its pull request
  740, open since 2026-11-08, never reviewed, would let ssh check. But our first defence would rest on a patch, and its
  temporary key must enter the system in memory too. It saves few lines: `Plan`, who chose it, reckoned 2950, this
  design 3650, then 5100 once 2 was written. The patched tool was not tried.
- **What would reopen it**: 740 or 760 released, C5 held with no patch of ours, and one provider on which ours does not
  start. It was refused at home since it "needs a second PC": here there is one.
- Upstream fault: the pinned nixpkgs cannot build `netbootRamdisk`. Pull request 603137, merged on 2026-12-21, mends
  it: the next update of the lock brings it, or increment 1 carries its line until then.

Taken as they are, by their path in nixpkgs:

- `nixos/modules/installer/netboot/netboot.nix`, `system.build.kexecTree`: the image, and the script `kexec-boot`;
- `pkgsStatic.kexec-tools`, 560 KB, for any Linux; `profiles/minimal.nix` and `perlless.nix`;
- `nix copy` to `?remote-store=local?root=/mnt`, `nixos-install`; of disko, `diskoScript` and `mountScript`.

Not `append-initrd-secrets`, which wants a path of the PC fixed at the build: `cpio` makes the archive of the key.

### 2. How each identity is checked

| Option | Secure | Essential |
| --- | --- | --- |
| Status quo: ssh's own question | "yes" out of habit | nothing |
| **The provider's Linux: the owner writes what the console shows, before the command shows anything** | a wrong one stops with nothing sent | a comparison |
| The system in memory: the host keys carried over | the provider's key lives on | `cpio` there |
| **The system in memory: a key made by the PC, one a run** | ssh accepts it alone (trial) | one credential |

- The owner pastes the line or, where the console lets nothing be copied, types its last 12 characters: 70 bits.
- The key goes before the initrd as `/.extra/system_credentials/ssh.identity.cred`, which systemd trusts
  (`import-creds.c`; trial); never in the Nix store, which everyone reads.
- **Who enters it**: the keys of `person.nix`, in the image, as root; no password, no login on the console. The PC builds
  the image in 8 seconds (measured).
- **What stays open**: until kexec, whoever has the panel's password or key is root on the provider's Linux. In that minute
  they could pass for the system in memory, or change what starts and read the passphrase, as by every way through that
  Linux. The step says: create the machine right before, with only your key and no password; delete a
  machine you doubt, never repair it.

### 3. Who evaluates, builds and makes the secrets

| Option | Lightweight: 2 GB | Private |
| --- | --- | --- |
| Status quo (ADR 0087): the server builds | evaluating takes 606 MiB, beside a system in RAM | recipes alone |
| All on the PC, secrets too | yes | each private key of the machine is on the PC first |
| **The PC evaluates, builds and copies; the machine makes its secrets** | 608 MiB free at the least, in the format (trial) | the PC gets public halves |

- ADR 0087 refused builds of the PC for the key that signs them. Here root copies, with none (trial): a server
  has nothing else to trust yet. From the first update on, 0087 holds.
- `--substitute-on-destination`: the machine takes the public packages itself; the PC sends 58 MiB of 983 (measured).
- The passphrase and the password still cross the PC: shown and typed in the owner's terminal, over ssh. The screen is cleared, neither
  is written.
- Runner-up: all on the PC, already trusted. ADR 0028 has the machine make its key.

### 4. What opens the disk

| Option | Secure | Agnostic: C14 |
| --- | --- | --- |
| Status quo: disko's prompt, and a recovery key of systemd | the owner picks a weak one | dashes move between layouts |
| **64 letters of today's alphabet, drawn by the installer, no dash, one key slot** | 256 bits, one way in | the same keys everywhere |
| A second key too | two things to guard | – |

- Shown once in groups of eight, two asked back before the erase, as at home. disko reads a file in RAM (`passwordFile`);
  `enrollRecovery` goes off for this layout.
- Letters typed while the start still writes on the console were lost (trial). The text says to wait; a wrong try asks again.

### 5. How a machine is mended

| Option | Resilient | Essential |
| --- | --- | --- |
| Status quo; by hand, from the rescue system | no new key without a build | text alone |
| `installer repair` | – | made for arrays, sticks and an ISO |
| **`mend`: the system in memory, then disko's mount script** | one path, tested at each merge | no code of ours opens or mounts |

1. The owner changes `person.nix`. The command says who will enter, then builds the image: a lost key never enters it.
2. From the rescue system, or the provider's Linux: the passphrase, who enters no more, the word `repair`.
3. The new version; then `monad-boot retire`, and the old generations deleted, as `installer repair` does.

Tried but for the generations: the new key enters, the lost one is refused, the files stay. Where kexec is refused,
`README.md` says how to open the disk by hand.

### 6. How it is proved

| Option | Verifiable | Cost |
| --- | --- | --- |
| Status quo: `test:host` formats by disko images | not the installation | none |
| **`cloud-uefi`: a NixOS with cloud-init is the provider, a second machine the PC** | the real commands | each increment measures its `pieces` |
| Debian's cloud image | a Linux not ours | its site removes it |

The PC evaluates with no network, as that of `update-cloud`. Only a real server proves a provider.

## The order, and what a cut leaves

| Step | If it stops there |
| --- | --- |
| PC, reading: identity, root or `sudo`, architecture, memory, disk, UEFI, Secure Boot, kexec allowed | nothing sent |
| send, kexec, wait 3 minutes at most | a restart from the panel brings the provider's Linux back |
| PC: report through the filter, `host.nix`, evaluation, build | the same |
| machine: password, passphrase, both ends of the disk read, `erase` | the same |
| machine: format, secrets, copy, `nixos-install` | nothing starts, or the whole system: the start is written last (ADR 0130). The same command again |
| start read back, log kept, identity said, restart | installed |

- After a lost connection the first run may still write: the steps hold a lock, and a second run waits. The slice cuts the connection in
  the copy, then runs the command again.
- The least: 1800 MiB seen by Linux (2048 shows 1968, measured), a disk of 40 × 10⁹ bytes, x86_64.
  Read before the sending, and before `erase`.

## Conflicts

- Secure against easy: an identity to copy, 64 letters to type. Secure wins.
- Agnostic against Secure Boot, which refuses our kexec: named, not worked around.

## Pre-mortem

1. *A provider's Linux refuses kexec, or never comes back.* Asked before; the wait ends; the rescue system is the second way.
2. *The owner erased, then closed the laptop.* The same command finds the system in memory by the key it kept; after a restart, the
   rescue system.
3. *The image outgrows 2 GB.* The slice has 2048 MiB, a unit test holds its size.

## Doors and blast radius

| Door | Kind | Migration, backup, test |
| --- | --- | --- |
| The first real machine: an expense, a disk erased | one-way, the user's | after the cloud gate. Until then `notYet` refuses the role from the first command that names a host, `prepare` of 3d: a Go test sees it; only the slice opens it. 4 cannot be built without it |
| The owner's real key in the public repo | one-way, the user's | none: Git keeps it |
| The passphrase opens every copy of the disk forever | one-way, ADR 0084 | a leak is a new installation |

The rest is two-way. No machine is in use.

## Surface

| What | Need, threat | Test |
| --- | --- | --- |
| TCP 22 of the system in memory, root by the owner's key | the installation; the whole Internet, for minutes | the panel's key, a password, every other port refused |
| Its key, in a private file of the PC | who takes the address | removed at the end |
| Passphrase and password in the owner's terminal, `/tmp/recovery` in RAM | the format | the slice searches files, log and disk |
| The panel's key and password, until kexec | choice 2 | none: a hope |

## Data and code

Data of the host: `disk`, `repository`, `user`. The address is an argument, never in the repo (ADR 0085).

## Tests

| Test | Level, where | Confirms |
| --- | --- | --- |
| Each refusal, `notYet` too; each identity cut or wrong; the order; what each cut says | Go; PC, PR | 1, 2 |
| 64 letters, no dash, one key slot; the keys and the size of the image; `host.nix` of a new host | Go, nix-unit; PC, PR | 2 to 4 |
| `cloud-uefi`; `lando` and the installer's slices, for what is shared | VM; PR | all |

## Plan

Each is one commit, green and reverted alone.

| # | What | Files | Lines |
| --- | --- | --- | --- |
| 1 | The system in memory, its credential, its size; the slice starts it with plain commands, and a restart brings the provider's Linux back. First, its memory on 2 GB | `installer/memory/`, `flake-modules/`, `installer/vm-test/cloud.nix` | 550 |
| 2a | `look`, an action of its own that only reads: who the machine is, by its identity, and what runs there. C5, reading | `installer/program/cmd/cloud`, `internal/remote`, the slice | 800 |
| 2b | The least: `look` says whether the machine is enough, before anything is sent. C4 | `internal/remote` | 350 |
| 2c | The system in memory for each person of `people/`, with the keys to show; invented data refused | `flake-modules`, `installer/memory` | 150 |
| 2d | `reach`: the checks of `look`, sending, wait, the impostor. Before it stops the Linux that runs there, it says what it found and has its name typed, with no flag to skip it. C5. Alone, a rescue system: it writes no disk | `installer/program/cmd/cloud`, `internal/remote`, the slice | 950 |
| 3a | The passphrase of the disk, given to `test:host` by `--pre-format-files` | `modules/disks/virtual.nix`, `core/vm.nix` | 110 |
| 3b | The questions of the role: its disk by its place, who enters | `internal/{machine,interview}` | 450 |
| 3c | The programs that read the hardware, run on the server from the PC; its words made text alone | `internal/remote`, `installer/memory` | 350 |
| 3d | `prepare`: the refusal of `notYet`, with its Go test; report, `host.nix`, evaluation, build. Nothing is written on the server | `internal/installation`, `cmd/cloud`, `installer/iso`, the slice | 750 |
| 4 | Never without the `notYet` of 3d: it is the first to write a disk. `install`, its section of `README.md`, the form of the passphrase checked before the table of the disk is written, the lost connection, the first update. C2, C3, C6, C14 | `internal/installation`, `cmd/cloud`, `README.md`, `Taskfile.yml`, the slice | 900 |
| 5 | `mend` and its section. C10 | the same | 650 |

If 4 passes the limit, the first update ships alone, before 5. Docs: `installer.md` in each, `roles/cloud.md` in 3 and 4.

## Rollout

Nothing reaches a machine before the gate. The check of each merge is the slice; its red is the signal to revert.

## To decide

Answered on 2026-12-30 by the manager session, on the user's delegation.

1. The tool: ours, of nixpkgs' pieces (recommended); nixos-anywhere with a patch; or wait for its release. Answer: ours.
2. Five increments, and a design for 13 alone (recommended), or 13 drawn here, as the plan said. Answer: the first.
3. The minute before kexec stays open, less than C5 may read, with a written step (recommended); or only a rescue system. The
   one-way doors stay the user's. Answer: accepted, both.

## Independent design

- `Plan` chose nixos-anywhere, patched, with an image of ours, the provider's host key, and every secret made on the PC: choices 1
  to 3 say why not.
- Taken from it: no dash in the passphrase, the report filtered in a pipe, the least read twice.

## Independent critique

- Level: full, because of `installer/`, `modules/disks/` and keys, critical parts of `claude_docs/overview.md`.
- Critic: `.claude/agents/critic.md`, two, A and B, each with one half of the checklist.
- Count A: 8 findings: 8 accepted, 0 rejected, 0 to decide; no rebuttal: none blocking, none rejected. Cost: 152930 tokens, 3 minutes.
- Count B: 8 findings: 7 accepted, 0 rejected, 1 to decide. Cost: 150249 tokens, 2 minutes.
- Plan: 348268 tokens, 9 minutes.

| # | Gravity | Verdict and fix |
| --- | --- | --- |
| A1 | important | Accepted: `mend` settled the keys after the image that holds them. The order of choice 5 |
| A2 | important | Accepted: the old generations brought the lost key back. Deleted, and tried by a rollback |
| A3 | important | Accepted, read in disko's `luks.nix` and `make-disk-image.nix`: `passwordFile` stops `test:host`. `core/vm.nix` in 3 |
| A4, B7 | important | Accepted: an agent does work with nixos-anywhere. The false reason is gone |
| A5 | important | Accepted: the comparison now gives both totals |
| A6, B4 | important | Accepted: nothing updated what this installer leaves. One update in 4 |
| A7 | important | Accepted: the steps shipped after the goal they prove. In 4 |
| B1 | important | Accepted: the passphrase crosses the PC. Said in choice 3 and in the surface |
| B2 | important | To decide 3: the minute before kexec |
| B3 | important | Accepted: the memory of the format was not measured. Now it is |
| B5 | important | Accepted: the time had no basis. Pieces, each measured in its increment |
| B6 | important | Accepted: a second run could meet the first. The lock, and the slice that cuts the connection |

Each lesson is `held:` by `.claude/skills/progetta/SKILL.md` or `work:` of this design; none asks for a new line.

## Sources

- Trials on 2026-12-30, by hand, in a machine with 2 GiB, UEFI, virtio SCSI and DHCP:
  - from Debian 13's cloud image, its identity on the console: 831 MiB free at the least, the system in memory entered 9 seconds after
    kexec, the panel's key refused, `by-path` the same in both;
  - `lando` formatted, copied and installed in 80 seconds; started by the passphrase on the serial console, then SSH with the identity made
    at the installation;
  - choice 5; a wrong identity: what was piped to ssh never arrives.
- nixpkgs `23bf3288`, `nixos/tests/kexec.nix` too. disko `2e99380b`: `luks.nix`, `make-disk-image.nix`.
- nixos-anywhere 1.14.0, `src/nixos-anywhere.sh`; its issue 552, pull requests 740 and 760, read on 2026-12-30. nixos-images `00a22f2e`,
  `kexec-run.sh`. systemd 262.2, `import-creds.c`. OpenSSH 10.2p1, `ssh -G`.
- Not verified: `kexec-boot` (its two commands were run by hand), a real provider, another Linux, `sudo`, the time of the
  slice, an address by credential.
