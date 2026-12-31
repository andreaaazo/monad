<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the folder kept alike, 2026-12-31

- Skill: /progetta
- Commit read: `6e295d2f`, and `f6d3eb8a` for what came before ADR 0194
- State: draft, before its critics

## Summary

- The owner's folder gets a history in Git, signed by the device that writes. Each minute a workstation signs what changed and takes
  what the others signed: over the cable or the Wi-Fi of the house, or through a server that carries it sealed. Nobody types anything.
- It is a new slice, `modules/folder/`, with one program in Go, on workstations; a server gets an account that only moves sealed files.
- Level: full, for keys, what listens and a stored format. Weights: Resilient 5, Private 5, Secure 5, Essential 3.
- Two rows of the public repository are not whole: no virtual machine starts a real host before its owner does, and a browser alone
  changes nothing. Worse than today: one more slice, interface and key on each workstation.

## Goals

The user: "due pc fissi che non si allineano da soli e un grosso problema", then "gli stessi vantaggi [...] SOPRATTUTTO MIGLIORI".

### What the public repository gave

| It gave | Now | Test |
| --- | --- | --- |
| One change reaches every machine: branch, commit, push, pull request, merge, then "an hour or two" (`installer/README.md`), and the week of `stable` | nothing typed; one to two minutes after the last save (trial: 0.8 s to find the other PC and take 18 MB) | VM, two PCs |
| A history: what, when, who | the same, and which device, by its signature; `git log` in the folder | Go |
| The way back: `git restore` of any file | the same command; what it brings back is signed and travels | Go |
| A copy that outlives the PC, at GitHub | one on each workstation, server and stick; lost: the last two minutes | VM, a disk wiped |
| A broken change stopped before the machines, by CI in minutes | before it leaves the PC, in 3 s and 630 MiB for each machine (measured) | Go |
| Two who write: a conflict is seen | joined alone; the same line on both: each keeps its own, one question | Go (trial) |
| Always on: GitHub | the server at home or in the cloud, sealed | VM, two PCs never on together |
| PC lost: a server updates alone | as ADR 0195; and the newest folder, no longer the last stick | `update-alone` |
| A new PC takes all by one address and an account | one command on the old PC and one yes | VM |
| A key or a stray secret stopped by CI | refused before it is signed | Go |
| Who writes: whoever holds the account of GitHub | only a device let in by another | Go: eight lies (trial) |
| **Not whole**: `test:host` started each real host | each machine is evaluated; then the way back of a server, the menu of a workstation | none |
| **Not whole**: any browser could change it | any computer with Nix and the stick, by its passphrase | VM |

### What it could not give

| New | Test |
| --- | --- |
| Nobody else reads it: not a forge, a provider, a stolen server | VM: the server searched for clear words |
| It works with no Internet | VM |
| An edit half made never leaves | Go (trial) |
| An empty `flake.lock` after a power cut comes back by itself, today an `scp` | Go |
| A lost device goes out of every PC at once | VM |
| Quantum-safe where others keep it | the file names `mlkem768x25519` (trial) |

Questions asked, with their answers by `manager-monados`: may a workstation listen? Yes, within four limits, each with its test. Is nh
wrapped? Not unless the units miss a case.

## Non-goals

- Documents and photos (the user).
- Two owners of one folder.
- A server at home that reads the whole.
- A merge of values, by field: lines are enough until a false question shows otherwise.

## Choices

### 1. The history: Git, beside the folder

`/var/lib/monad-folder` holds it, by `monad.persistence.directories`; the folder has a `.git` file of one line that names it. SHA-256.

| Option | Resilient | Private | Essential |
| --- | --- | --- | --- |
| Status quo, no history | no way back | yes | nothing |
| **Git, beside** | tried, cut at 14 points | yes | on every workstation already |
| Git, inside | the same | each `path:` copies it whole into the store, which all read (trial) | the same |
| jj 0.48 | the same | the same | one program more, over Git |
| Syncthing 2.2 | a conflict becomes a second file; its history is copies | untrusted devices are "beta / testing only" (its docs) | a daemon and a port |
| Radicle 1.11 | the same | private repositories by a list of peers | a daemon, an identity, a network of nodes |

- Loses on nothing weighed; costs a format, one-way.
- The program adds with `--force`, since `template/.gitignore` refuses all.
- Runner-up: `git+file:`, if Nix stopped hiding what is not added.

### 2. When a change is signed

- At a look, once a minute: the files are the same as at the look before, no key is among them, and every machine of the folder
  evaluates. So a file being written waits, and half an edit that does not evaluate never leaves: the terminal says which file and why.
- No unit follows single files: `PathChanged` does not go into folders (`systemd.path(5)`), and a look with nothing new costs 10 ms.
- Once signed, it visits the others, and a visit from one with news is returned, so both are alike in seconds, and it stops by itself
  (trial: three devices, three changes at once, one look).
- nh stays as it is: it has no hook (4.5.2), and `nh os switch` finds the folder new. The one case missed: saved on one PC and
  switched on the other within two minutes. The second then runs what it had, takes the change a minute later, and its terminal says
  that the folder has more than the machine runs. Runner-up: nh wrapped, if that case proves common.

### 3. What a device takes

- Only what a device that its own folder knows has signed. It looks for the newest such change, takes it, and looks again with what
  it now knows: so a new device is known through who let it in (trial).
- It joins in memory (`git merge-tree`), evaluates all the machines on the result, and only then writes. What does not evaluate is not
  taken: the folder stays as it was, and its own updates go on.
- It writes the new state in a ref, then each file by a synced copy and a rename, then moves the branch. Cut anywhere, the next look
  ends the work; a file edited meanwhile is kept, and is a new change (trial).
- Two devices that join the same two changes make two joins: the lower name wins, as their content and parents are the same (trial).
- `flake.lock` on both sides: the newer release, no question.
- A PC with no history that knows other devices starts none: at its first visit it takes theirs, puts its own machine over it, and
  keeps what it held as a parent (trial: an older copy undoes nothing).

### 4. How two PCs meet

WireGuard outside, SSH inside, each PC takes and nobody writes on another.

| Option | Private | Secure | Essential |
| --- | --- | --- | --- |
| Status quo: no port | yes | yes | two PCs never meet |
| SSH alone on the house's network | shows its host key on every network, which undoes the hidden MAC | yes | no tunnel |
| **WireGuard, then SSH** | a stranger who knows even the public key gets no packet (trial) | two keys to pass | in the kernel; an interface |
| WireGuard alone, `git daemon` | the same | not quantum-safe | no sshd |
| mDNS to find each other | tells names to all | | refused by the user |

- To find a PC, its peer's address is all the machines of the link, `ff02::1`: the right one answers in 2 ms, from its own address (trial).
- The port is open only when the folder holds another device, by evaluation, and for `fe80::/10` alone, which no router passes on.
- sshd starts at a visit, as the person, never root: no idle process. One forced command, `git upload-pack`, read-only; a shell, a
  terminal, a forward, a push and another key are refused (trial).
- Runner-up: SSH alone, if the multicast of a real Wi-Fi fails.

### 5. A server carries it sealed

- Each workstation leaves on it one file, its history (`git bundle`) sealed by age for the workstations and the stick, and takes those
  of the others. 2000 changes: 2.4 MB, 23 ms to pack, seal and open (measured).
- By the port 22 it has, on an account of its own: `internal-sftp` in a folder of its own, and no program of ours.
- A server that lies may keep back, delete or go back: an old history is an ancestor, and changes nothing; the terminal says since when a
  device is silent. It cannot read or forge (trial: cut, forged, another key).
- The key that opens is the device's, not `/persist/keys/age.txt`, which opens the secrets of root.
- Its address and identity are in `devices/<server>.json`, written by what installs it; they win over ADR 0085, whose reason was the public
  repository. Its part (ADR 0195) carries the public halves of the workstations, and no name.
- Refused: git-remote-gcrypt 1.5, where "every git push effectively has `--force`" (its README): one PC would drop what another left; the
  folder in clear at home (the user's limit).

### 6. Devices

- `devices/<name>.json` holds the public halves of one device: it signs and enters by an Ed25519 key, opens by a post-quantum age key,
  meets by a WireGuard key. The program makes them at its first look.
- In: `monad-folder let-in` on a PC that is in, near the new one. It shows the name and the identity that the new one shows, and asks yes.
- Out: `monad-folder put-out <name>` takes it out of `devices/` and `sshKeys`, then updates each server in turn, asking its password.
- The stick is a device too, its keys under its passphrase: with it any computer with Nix opens the newest copy on a server.

### 7. The extras

| Extra | |
| --- | --- |
| Sealed on a server; signed; in and out; one question | in: 5, 3, 6, 3 |
| A warning | in: one line in each new terminal, only when there is something to do |
| The stick written by itself | in: when it is plugged in, sealed for its own key, so the passphrase is typed once, not at each copy |
| What another PC has built | in, last: harmonia inside the tunnel, trusted by the keys of the workstations, which can already change what each runs. A PC that is off costs 1 s with `connect-timeout = 1`, over 40 s without (measured). A server signs nothing |

## Conflicts

- Private wins over tried by CI: no real host starts at GitHub.
- Resilient wins over Minimal: a slice, a program, an interface.
- Secure wins over fewer keys: three, each for one use.

## The 27 characteristics

| | What it does |
| --- | --- |
| Fast | a change in minutes, not hours |
| Extreme | three machines alike after one look |
| Minimal, Lightweight | **worse**: a slice, a program, an interface; nothing runs between two looks |
| Up-to-date, New, Cutting-edge | Git with SHA-256, post-quantum age, WireGuard |
| Essential, Bloat-free | Git, OpenSSH and WireGuard are there; age is added |
| Indispensable | without it two PCs drift apart |
| Private, Protected | nobody outside reads; a stranger hears nothing |
| Secure | a change needs a key of a device that was in |
| Agnostic | any network with IPv6 on the link; any server with SSH |
| Modular, Orthogonal | one slice; the others know only its switch |
| Declarative | the folder stays the one source; **worse**: peers are read while it runs |
| Reproducible, Deterministic | the same folder makes the same machine: the history never enters the build |
| Immutable | history is only added to |
| Resilient | each workstation is whole; cut anywhere, whole |
| Reversible | any change goes back by one command |
| Optimized | 148 bytes each minute for each device; its share of a battery is not measured |
| Transparent, Verifiable | `git log`, signatures that `ssh-keygen` checks |
| Rigorous, Rational | each limit has its test |

## The principles it leans on

| | |
| --- | --- |
| 10 | no daemon; no code on a server |
| 11 | what is not shared or not taken is said, with its reason |
| 16 | "Surface" |
| 17 | one format is one-way |
| 18 | the numbers above; the battery is not measured |
| 19 | no option: whether to listen, where the others are and which release is newer are read; only who comes in, and which of two edits, are asked |

## Pre-mortem

1. A power cut left half a folder, signed and sent. Changed: the ref, the synced rename.
2. Two PCs joined each other's joins for ever. Changed: the lower name wins.
3. A Wi-Fi that keeps its devices apart, no server, and months of silence. Changed: the terminal names a device not heard for a week.

## Doors and blast radius

- One-way: the format of the history, and `devices/<name>.json`. Migration: both start new, as no machine is installed. Backup: the folder
  itself, which stays plain files. Test: the story of three devices, in `test:unit`, before the release.
- One-way: a key let in, or a secret once in the history. Hence the yes, and the refusal of keys.
- The rest is two-way: with the slice off, the folder is what it is today.
- If wrong: the folder is not alike, or an edit waits. No machine changes until its owner types `nh os switch`.

## Surface

| Added | Need | Threat, and what holds it | Test |
| --- | --- | --- | --- |
| UDP 41741 on a workstation with another device | to be found | a stranger: silence | VM |
| sshd in the tunnel, as the person | to give the history | a device put out: its key is refused | VM |
| `CAP_NET_ADMIN` for the unit of the tunnel | to call | its input is keys, checked | Go |
| Three keys on each workstation | "Devices" | a stolen PC: its disk is sealed; put out | VM |
| An account on each server, SFTP alone | the meeting point | it fills the disk, or deletes: the others write again | VM |
| A key of a workstation trusted for builds | the last extra | none that it had not | VM |

Not held: a program that runs as the owner edits the folder, and the device signs it. So it is today; now it reaches the other PC too, at
its next `nh os switch`. `/security-analizza` after increment 3.

## Data and code

Data: the folder, with `devices/`. Fixed: the rest.

## Tests

- Go, with the pinned Git and ssh-keygen: three devices, lies, conflicts, cuts at each point. On the PC and in CI.
- Nix: the port, by devices and role; the units, whole.
- VM, in CI alone: two PCs and a stranger; an address that changes; the plug pulled while files arrive; a server searched.
- By none: a real Wi-Fi, a battery.

## Plan

| # | Increment | Files | After |
| --- | --- | --- | --- |
| 1 | **The folder keeps a signed history, and joins that of another**: looks, signs, judges, joins, writes, on each workstation; ADR 0234 | `modules/folder/`, `roles/workstation.nix`, `scripts/folder.bash`, `flake-modules/copy.nix`, `template/` | - |
| 2 | **Two PCs meet**: tunnel, visit, return; introduced by hand with the stick; ADR 0235 | `modules/folder/`, `modules/network/`, `installer/README.md` | 1 |
| 3 | A server carries it sealed; ADR 0236 | `modules/folder/`, `modules/ssh/`, `roles/base.nix` | 2 |
| 4 | A device in, a device out; ADR 0238 | `modules/folder/`, `installer/README.md` | 2; the servers of "out", 3 |
| 5 | The choices of another machine; ADR 0237 | started | - |
| 6 | One question on a conflict | `modules/folder/` | 1 |
| 7 | The line in the terminal; the stick by itself; ADR 0239 | `modules/folder/`, `scripts/copy` | 1 |
| 8 | What another PC has built; ADR 0240 | `modules/folder/`, `modules/nix/` | 2 |

- In parallel: 5 now; 2, 6 and 7 after 1; 3, 4 and 8 after 2. Two PCs are alike at 2.

## Rollout

- With `stable`, at `nh os switch`. The first look makes the keys and the first change. No machine is installed, so nothing old and new
  live together; later, a device of an older version refuses what it cannot read, and says so.
- It works when `git log` in the folder names both devices. Back: the version before, or the slice off.

## To decide

Sent to `manager-monados`, each with yes as the recommendation:

1. The two one-way doors.
2. The two rows that are not whole.
3. The stick opens the newest copy on a server, not only the one it holds: whoever has it and its passphrase reads the folder of today.
4. A server's address in the folder, and the public halves of the workstations on each server.

## Independent design

- `Plan` chose the same history, place, tunnel, finding, order of writing and rule of two joins, on its own.
- It gave one sealed file everywhere, between PCs too: one path, but the whole at each visit, and a PC would let others write on it.
  Kept: `git fetch`. It signs by a unit that follows folders: refused in choice 2. It checks an update before a switch and stops it:
  refused, as the machine would say "type it again".
- Taken from it: `/var/lib/monad-folder`, SFTP alone on a server, the folder that heals its lock.

## Independent critique

- PENDING: the critics read this draft.

## Sources

- monad at `6e295d2f` and `f6d3eb8a`; nixpkgs `0a961f2b`; Nix 2.35.6 `path.cc`; Git 2.56.1; OpenSSH 10.6p2; age 1.4.0; nh 4.5.2, its
  crates; wireguard-tools 1.0.20260223.
- Trials of today, in network namespaces on Linux 7.3.11 with Nix 2.34.4: not yet in a virtual machine, nor with the kernel of monadOS.
- Read today with curl: git-remote-gcrypt 1.5, jj 0.48.0 and colmena 0.6.0, their docs at the tag; Syncthing, Radicle and clan, at `main`.
- Not verified: a real Wi-Fi, sshd in the sandbox of systemd, harmonia.
