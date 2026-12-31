<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the folder kept alike, 2026-12-31

- Budget: 2600 words (the session `manager-monados`, by delegation, 2026-12-31)
- Skill: /progetta
- Commit read: `6e295d2f`, and `f6d3eb8a` for what came before ADR 0194

## Summary

- The owner's folder gets a history in Git, signed by the device that writes. A change leaves a workstation once that machine keeps it
  (`nh os switch`), and the others take it by themselves: over the network of the house, or through a server that carries it sealed.
- It is a new slice, `modules/folder/`, with one program in Go, on workstations; a server gets an account that only moves sealed files.
- Level: full, for keys, what listens and a stored format. Weights: Resilient 5, Private 5, Secure 5, Essential 3.
- Not whole beside the public repository: a browser alone changes nothing; with one PC and no server the only other copy is the stick;
  two PCs never on together need a server. Worse than today: one more slice, interface and key on each workstation.

## Goals

The user: "due pc fissi che non si allineano da soli e un grosso problema", then "gli stessi vantaggi [...] SOPRATTUTTO MIGLIORI".

### What the public repository gave

| It gave | Now | Test |
| --- | --- | --- |
| One change reaches every machine: branch, commit, push, pull request, merge, "an hour or two", then `nh os switch` on each | `nh os switch` on each; the folder follows in one or two minutes (trial: 0.8 s to find the other PC and take 18 MB) | VM, two PCs |
| A draft on a branch | an edit for this machine stays here until it keeps it (trial); on another branch of Git nothing leaves or arrives | Go |
| A history: what, when, who, why | which device too; the subject names the files; a `git commit` by hand keeps its sentence | Go |
| The way back | `git restore --source=<change> .`, then `nh os switch`; only looking changes nothing (trial) | Go |
| A copy that outlives the PC | on each workstation, server and stick. **One PC alone: the stick** | VM, a disk wiped |
| A broken change stopped by CI | before it leaves the PC: 3 s and 630 MiB for each machine (measured) | Go |
| A release tried before the others take it | the lock leaves with the switch of the first PC | Go |
| Two who write: a conflict is seen | joined alone; the same line: each keeps its own, one question | Go (trial) |
| Always on | **with a server**, sealed | VM, two PCs never on together |
| PC lost: a server updates alone | as ADR 0195, with the newest folder and not the last stick | `update-alone` |
| A new PC takes all by an address and an account | one command on the old PC and one yes | VM |
| A key in the folder stopped by CI | refused before it is signed | Go |
| Who writes: whoever holds the account of GitHub | a device let in by another | Go (trial) |
| `test:host` starts each host | the invented ones still; it never started a real one, since the repository never held any (ADR 0192), and its two catches were of the code. A server tries a version ten minutes on its own hardware | `test:host` |
| **Not whole**: any browser changes it | any computer with Nix and the stick, by its passphrase | VM |

### What it could not give

| New | Test |
| --- | --- |
| Nobody else reads it: a forge, a provider, a stolen server | VM: the server searched for clear words |
| It works with no Internet | VM |
| An empty `flake.lock` after a power cut comes back by itself, today an `scp` | Go |
| A lost device goes out of every PC at once, with what it wrote after (trial) | Go |
| Quantum-safe where others keep it (trial: `mlkem768x25519`) | VM |

Questions asked, with their answers by `manager-monados`: may a workstation listen? Yes, within four limits, each with its test. Is nh
wrapped? Not unless the units miss a case.

## Non-goals

- Documents and photos (the user).
- Two owners of one folder; a server at home that reads the whole.
- A PC that switches by itself (the user refused it, `modules/nix.md`).
- A merge by field: lines are enough until a false question shows otherwise.

## Choices

### 1. The history: Git, beside the folder

`/var/lib/monad-folder` holds it, by `monad.persistence.directories`; a `.git` file of one line in the folder names it. SHA-256.

| Option | Resilient | Private | Essential |
| --- | --- | --- | --- |
| Status quo, no history | no way back | yes | nothing |
| **Git, beside** | cut at each point, whole (trial) | yes | on every workstation already |
| Git, inside | the same | each `path:` copies it whole into the store, which all read (trial) | the same |
| jj 0.48 | the same | the same | one program more, over Git |
| Syncthing | a conflict is a second file | untrusted devices are "beta / testing only" (its docs) | a daemon, a port |
| Radicle | the same | a list of peers | a daemon, a network of nodes |

- Costs a format, one-way. Runner-up: `git+file:`, if Nix stopped hiding what is not added.

### 2. When a change leaves

- **When the folder makes, for this machine, the one it keeps, or one no other than before.** So an edit for this machine waits for its
  `nh os switch`; one for another machine leaves after two looks, a minute apart, that find the same content. A trial with `nh os test`,
  half an edit, an old version only looked at and a release not yet run all stay (trial).
- A unit compares the two systems by `nix eval`, only when a file changed. No clock says when: `OnUnitActiveSec` counts from the start.
- Before it signs, every machine of the folder evaluates. A key in the folder, a machine or a person that disappears: not signed, and said.
- On another branch, or an old change checked out, it does nothing and says so: so a trial for another machine is held as before.
- A change of `devices/` leaves by its command alone.
- Once signed, it visits the others, and a visit from one with news is returned: alike in seconds, then silence (trial: three devices,
  three changes at once, one look).
- nh stays as it is: it has no hook (4.5.2). Missed: an edit for PC two, made on PC one less than two minutes before the switch on two.
  Its terminal then says that the folder has more than the machine runs. Runner-up: nh wrapped, if that proves common.

### 3. What a device takes

- Only what a device that its own folder knows has signed: the newest such change, then again with what it now knows (trial).
- It joins in memory (`git merge-tree`), under the owner's edit if there is one, and evaluates all the machines. What does not evaluate,
  or lacks this machine, is not taken. When the sources of a new lock cannot be fetched, it cannot judge yet: said apart, tried again.
- It writes the new state in a ref, prepares each file synced, then puts each in place by a rename that overwrites nothing
  (`renameat2`), and reads what came out. An edit made meanwhile is joined; on the same lines the arrival stops, and is a question (trial:
  43 edits at each step, none lost). Cut anywhere, the next look ends the work.
- Two joins of the same two changes: the lower name wins (trial).
- `flake.lock` moved on both sides: the newer release; when one of them went back, a question.
- **Out wins.** A key put out comes back by no join, nor by what it signs after. What that device signed without knowing it is out is
  taken back everywhere, with whom it let in; a device waits for one that has not heard yet (trial: both orders). Two that put each other
  out: a question, and the answer takes back what the other did (trial).
- A PC with no history that knows other devices starts none: at its first visit it takes theirs, adds what they never had, and keeps
  what it held as a parent (trial, but for the adding).

### 4. How two PCs meet

WireGuard outside, SSH inside, each PC takes and nobody writes on another.

| Option | Private | Secure | Essential |
| --- | --- | --- | --- |
| Status quo: no port | yes | yes | two PCs never meet |
| SSH alone | shows its host key on every network, which undoes the hidden MAC | yes | no tunnel |
| **WireGuard, then SSH** | a stranger who knows even the public key gets no packet (trial) | two keys to pass | in the kernel; an interface |
| WireGuard alone, `git daemon` | the same | not quantum-safe | no sshd |
| mDNS | tells names to all | the same | refused by the user |

- The address of a peer is all the machines of the link, `ff02::1`: the right one answers in 2 ms, from its own (trial).
- **Who comes calls, who is there listens**: five looks when a link comes up, then only where another answered. So a PC finds the one
  that was on before, and a laptop in a bar is silent after five packets.
- The port is open when the folder holds another device, by evaluation, and for `fe80::/10` alone, which no router passes on. `let-in`
  opens it for ten minutes on a PC that had none.
- sshd starts at a visit, as the person: no idle process. One forced command, `git upload-pack`; a shell, a terminal, a forward, a push
  and another key are refused (trial).
- Runner-up: SSH alone, if the multicast of a real Wi-Fi fails.

### 5. A server carries it sealed

- Each workstation leaves on it one file, its history (`git bundle`) sealed by age for the workstations and the stick, and takes those
  of the others. 2000 changes: 2.4 MB, 23 ms to pack, seal and open (measured).
- By the port 22 it has, on an account of its own: `internal-sftp` in a folder of its own, no program of ours.
- One that lies may keep back, delete or go back: an old history is an ancestor, and changes nothing; the terminal says who is silent. It
  cannot read or forge (trial). It holds no key to seal for the workstations, and a file has a limit, its content too, before it is opened.
- Its address and identity are in `devices/<server>.json`, written by what installs it. Its part (ADR 0195) carries the keys by which the
  workstations enter, with no name, and not those of the tunnel.
- Refused: git-remote-gcrypt 1.5, where "every git push effectively has `--force`" (its README): one PC would drop what another left.

### 6. Devices

- `devices/<name>.json`, with its version: the public halves of one device. It signs and enters by an Ed25519 key, opens by a
  post-quantum age key, meets by a WireGuard key. A version it does not know is refused by name, and the folder stays.
- The first is root's, held by `ssh-agent`, which signs for the person and gives it to nobody (trial).
- In: `sudo monad-folder let-in`, near the new PC, whose ISO carries the devices. It shows the name and identity that the new screen shows,
  and asks yes. When the two do not hear each other, it says so then, and to use a cable. Every terminal says who came in, and through whom.
- Out: `sudo monad-folder put-out <name>`, the stick too: `devices/`, `sshKeys`, then `secrets sync` with the list of the values to write
  anew, then the update of each server, by its password.
- The stick is a device: with it any computer with Nix opens the newest copy on a server.

### 7. The extras

| Extra | |
| --- | --- |
| Sealed on a server; signed; in and out; one question | in: 5, 3, 6, 3 |
| A warning | in: a line in each new terminal, only when there is something to do |
| The stick written by itself | in: when it is plugged in, for its own key: the passphrase is typed once, not at each copy |
| What another PC has built | in, last: harmonia inside the tunnel, trusted by the keys of the workstations, which already change what each runs. A PC that is off costs 1 s with `connect-timeout = 1`, over 40 s without (measured). A server signs nothing |

### What reads a clock

The silence of a week, and WireGuard: a peer refuses a call dated before the last (`noise.c`, read), so a PC back at 2001 cannot call
until its clock is right, but can be called. The order of changes, the two looks, and the signatures read none (trial: one of 2001).

## Conflicts

- Private wins over a change from any browser.
- Resilient wins over Minimal: a slice, a program, an interface.
- Secure wins over fewer keys: three, each for one use.

## The 27 characteristics

| | What it does |
| --- | --- |
| Fast | a change in minutes, not hours |
| Extreme | three machines alike after one look |
| Minimal, Lightweight | **worse**: a slice, a program, an interface; between two looks only `ssh-agent` stays |
| Up-to-date, New, Cutting-edge | Git with SHA-256, post-quantum age, WireGuard |
| Essential, Bloat-free | Git, OpenSSH and WireGuard are there; age is added |
| Indispensable | without it two PCs drift apart |
| Private, Protected | nobody outside reads |
| Secure | a change needs a device that was in |
| Agnostic | any network with IPv6 on the link; any server with SSH |
| Modular, Orthogonal | one slice; the others know only its switch |
| Declarative | the folder stays the one source; **worse**: peers are read while it runs |
| Reproducible, Deterministic | the history never enters the build |
| Immutable | history is only added to |
| Resilient | each workstation is whole; cut anywhere, whole |
| Reversible | any change goes back |
| Optimized | nothing sent where nobody answers; the battery is not measured |
| Transparent, Verifiable | `git log`; signatures that `ssh-keygen` checks |
| Rigorous, Rational | each limit has its test |

## The principles it leans on

| | |
| --- | --- |
| 10 | no code on a server; one small daemon, of OpenSSH |
| 11 | what does not leave or is not taken is said, with its reason |
| 16 | "Surface" |
| 17 | one format is one-way |
| 18 | the numbers above |
| 19 | no option: whether to listen, where the others are, when a change is ready are read; asked: who comes in, which of two edits, whether a machine goes |

## Pre-mortem

1. A power cut left half a folder, signed and sent. Changed: the ref, the exchange.
2. A stolen PC came back through the one that had not heard. Changed: out wins.
3. A Wi-Fi that keeps its devices apart, and months of silence. Changed: `let-in` says it at once, then the terminal after a week.

## Doors and blast radius

- One-way: the format of the history, and `devices/<name>.json`. Migration: both start new, as no machine is installed. Backup: the folder
  stays plain files. Test: the story of three devices, in `test:unit`, and a version unknown.
- One-way: a secret once in the history. Hence the refusal of keys.
- The rest is two-way: with the slice off, the folder is what it is today. If wrong, the folder is not alike, or an edit waits; no
  machine changes until its owner types `nh os switch`.

## Surface

| Added | Need | Threat, and what holds it | Test |
| --- | --- | --- | --- |
| The look, each minute, as the person | to keep alike | reads what others sent, only once signed; 2 GiB, idle, writes in two folders | Go, Nix |
| `ssh-agent`, one key | to sign | a program of the owner cannot take the key away | VM |
| UDP 51820 on a workstation with another device | to be found | a stranger: silence | VM |
| Five packets when a link comes up | to find | a stranger hears that a WireGuard looks for someone; for whom, only who holds that PC's key, which no server has | VM |
| A unit with `CAP_NET_ADMIN` | to call | its input is keys, checked | Go |
| sshd in the tunnel, as the person | to give the history | a device put out: refused | VM |
| An account on each server, SFTP alone | the meeting point | it deletes: the others write again; it fills the disk: put out | VM |
| A key of a workstation trusted for builds | the last extra | none that it had not | VM |

Not held: a program that runs as the owner can ask the agent to sign, so let in a device, from that PC while it runs. Before, it changed
that PC alone. Every terminal says it, and `put-out` takes it back. `/security-analizza` after increment 3.

A switch typed in the instant of an arrival may read some files old and some new: the terminal then says that the folder has more.

## Data and code

Data: the folder, with `devices/`. Fixed: the rest.

## Tests

- Go, with the pinned Git and OpenSSH: three devices, lies, conflicts, drafts, put-outs, an edit and a cut at each step, a first meeting
  with a person only the new PC has and a file that differs. PC and CI.
- Nix: the port, by devices and role; the units, whole.
- VM, in CI alone: two PCs that start closed, and a stranger; an address that changes; no Internet and a new lock; the plug pulled.
- By none: a real Wi-Fi, a battery.

## Plan

| # | Increment | Files | After |
| --- | --- | --- | --- |
| 1 | **The folder keeps a signed history, and joins that of another**; ADR 0234 | `modules/folder/`, `roles/workstation.nix`, `modules/default.nix`, `flake-modules/tests.nix`, `scripts/folder.bash` and `copy`, `flake-modules/copy.nix` | - |
| 6 | One question | `modules/folder/` | 1 |
| 7 | The line in the terminal; then the stick by itself; ADR 0239 | `modules/folder/`, `scripts/copy` | 1 |
| 2 | **Two PCs meet**; introduced by hand with the stick; ADR 0235 | `modules/folder/`, `installer/iso/data.nix`, `installer/README.md` | 1, 6, the line of 7 |
| 3 | A server carries it sealed; ADR 0236 | `modules/folder/`, `modules/nix/part.nix`, `roles/base.nix`, `cmd/cloud` | 2 |
| 4 | A device in, a device out; ADR 0238 | `modules/folder/`, `scripts/secrets/`, `installer/README.md` | 2; the servers of "out", 3 |
| 5 | The choices of another machine; ADR 0237 | started | - |
| 8 | What another PC has built; ADR 0240 | `modules/folder/`, `modules/nix/` | 2 |

- In parallel: 5 now; 6, 7 and 2 once the files of 1 stand, 2 merged after both; then 3, 4 and 8.
- ADR 0234 wins on: 0194, "no Git repository" and "the data on one device"; 0195, the whole "on no server" ("Solo i suoi file +
  chiavetta", 16:25 UTC; then "la trasportano senza poterla leggere", 19:32); 0196, "one device writes". 0236 on 0085, whose reason was the
  public repository.

## Rollout

- With `stable`, at `nh os switch`. The first look makes the keys and the first change. No machine is installed: old and new never meet.
- It works when `git log` in the folder names both devices. Back: the version before, or the slice off.

## To decide

Asked of `manager-monados`; all as recommended:

1. The two one-way doors: yes; Git is the user's own, "la cartella diventa un archivio Git solo tuo". With a version in the second.
2. What is not whole: the browser, yes; `test:host`, "do not leave it at none": answered in the first table.
3. The stick opens the newest copy on a server: yes, and is put out as any device.
4. A server's address in the folder, and the keys that enter on each server: yes.
5. `put-out` asks each server's password: yes.
6. Three lines for `checklist.md`, waiting: "A write over a file that a person may be editing is tried with an edit at each of its steps";
   "A revocation is tried with a member that has not heard of it, and with the revoked one acting first"; "A gain over what was there is
   walked as its user, act by act, counting what is typed, awaited and lost".

## Independent design

- `Plan` chose the same history, place, tunnel, finding, order of writing and rule of two joins, on its own.
- It gave one sealed file everywhere, between PCs too: one path, one parser, no sshd. Refused: the whole at each visit, and a PC on which
  others write. It checks an update before a switch and stops it: refused, as the owner would type it again.
- Taken from it: `/var/lib/monad-folder`, SFTP alone on a server, the lock that heals.

## Independent critique

- Level: full, because it adds keys, what listens and a stored format; a third critic, D, on the everyday alone, by `manager-monados`.
- Critic: `.claude/agents/critic.md`.
- Plan: no option the author lacked; it changed the place of the history, the account on a server, the lock that heals.
- Count A: 10 findings: 10 accepted, 0 rejected, 0 to decide; 2 withdrawn after the rebuttal, 1 kept and settled by a trial.
- Count B: 9 findings: 9 accepted; both blocking ones kept, narrowed, and settled by a trial.
- Count D: 8 findings: 8 accepted; 3 withdrawn after the rebuttal, 1 kept and settled.
- Trials: each case of A and B, rerun on the cured prototype: nothing lost, nobody back.

| # | Fix |
| --- | --- |
| A1, B2 | choice 3: a rename that overwrites nothing, and an arrival that stops on a clash. `bar:` proposed, 1 |
| A2, B1 | choice 3: out wins. `bar:` proposed, 2 |
| A3 | choice 3: the first meeting adds a person the others never had; a Go test |
| A4, D6 | "Plan": 6 and the line of 7 before 2; the first table says who types |
| A5, B6 | choice 4: who comes calls; no server has the key of the tunnel |
| A6, D5 | the index follows, a commit by hand is signed as it is; the way back in one command, tried |
| A7 | choice 2: a machine or a person that goes is asked; choice 3: a folder without this machine is not taken |
| A8, D7 | choice 2: the lock leaves with the switch; choice 3: one that goes back is a question |
| A9, B7 | choice 3: "cannot judge yet" |
| A10 | "Plan": each line that an ADR loses |
| B3 | the key in `ssh-agent`, `devices/` by its command, who came in on every terminal; the rest under "Not held" |
| B4 | choice 6: `secrets sync`, and the values to write anew |
| B5 | choice 4: the port of ten minutes; the ISO carries the devices |
| B8 | choice 5: a limit before a file is opened, and no key to seal on a server |
| B9 | "Surface" lists the units; an arrival that meets a switch is said |
| D1, D2 | choice 2: a change leaves when its machine keeps it; a branch of Git for the others. `bar:` proposed, 3 |
| D3 | the subject names the files, a sentence by hand stays |
| D4 | the summary and two rows say it |

## Sources

- monad at `6e295d2f` and `f6d3eb8a`; nixpkgs `0a961f2b`; Nix 2.35.6 `path.cc`; Git 2.56.1; OpenSSH 10.6p2, and `ssh-agent.c` at 10.0; age
  1.4.0; nh 4.5.2, its crates; wireguard-tools 1.0.20260223; Linux 7.0 `drivers/net/wireguard/`.
- With curl: git-remote-gcrypt 1.5, jj 0.48.0, colmena 0.6.0, their docs at the tag; Syncthing, Radicle, clan, at `main`.
- Trials of today, a prototype in network namespaces on Linux 7.3.11, Nix 2.34.4: not in a virtual machine, nor on the kernel of monadOS.
- Not verified: a real Wi-Fi, sshd in the sandbox of systemd, harmonia.
