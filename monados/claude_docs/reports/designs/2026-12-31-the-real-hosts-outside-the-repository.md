<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the real hosts outside the repository, 2026-12-31

- Skill: /progetta
- Commit read: `f6d3eb8a` (ADR 0193, #508)

## Summary

- The owner's machines and people live in a folder of their PC: `hosts/`, `people/` and a `flake.nix` that calls `lib.machines` of
  monad. Its lock pins monad, which pins the rest.
- Each machine carries its own *part*, what it is built from (its host, its person, `flake.nix`, `flake.lock`), so it updates alone
  the day the PC is lost. The whole, encrypted, is on a stick away from home.
- Level: full, for critical parts and an interface. Weights: Private 5, Resilient 4, Secure 3, Essential 3.

## Goals

A public repository never forgets.

- G1. No real datum in it: `.gitignore` keeps a new folder of `hosts/` or `people/` out of a commit (trial); a unit test holds the
  invented files by their hash; `cloud` refuses the folder of the code.
- G2. The folder makes the machine it says: unit tests of `lib.machines`.
- G3. Server and cloud are whole with it: "Tests".
- G4. The PC lost, a server updates alone: `update-alone`.
- G5. A server holds no other machine or person: `update-remote`.

One part of the request does not hold, the encrypted whole on each server: to update alone, it would need the key of everything.

## Non-goals

- `notYet`, a release, a real disk.
- ADRs 0085 and 0107 stay: parts are on servers.
- A Git history of the folder: no private repository, says the user.
- Two workstations kept alike.

## Choices

1. **A folder whose flake calls `lib.machines`**, as the repository does for its own hosts (ADR 0194). Runner-up:
   `--override-input`, typed each time.
2. **The part in each system**, `/etc/monad`; on a server without email, Git author and keyboards (ADR 0195). Runner-up: the
   encrypted whole on each server, stale, and a step each.
3. **`/persist/monad` of a workstation holds the folder** (ADR 0196). Runner-up: the code there too, two places.
4. **The ISO is built from the folder**, with the people and no host, or one, `iso-<host>` (ADR 0196). Runner-up: the whole in clear
   on that stick.
5. **The machine reports monad's commit; `repository` leaves the host.** Runner-up: the hash of the folder, by which each edit
   changes each machine.

- From its part a machine has the `.drv` of the PC; another host's change leaves it as it was (trials).
- The ISO evaluates offline, by `--override-input` with a `rev` (trial).
- Each command names `path:.`: in a Git folder, Nix hides what is not added (trial). nh takes it, `--update` too (trial).
- The folder says when it changed after its last copy, by a hash that the copy leaves there (trial).

## Conflicts

- Private wins over tried by CI: the PC evaluates the owner's machines, and a version nobody confirms goes back.

## Pre-mortem

1. The owner commits a real host by habit: G1.
2. A release renames a field, and nothing evaluates: the lock keeps the last good version, the error names the file.
3. The old stick brings a lost key back: the parts win over it.

## Doors and blast radius

- One-way from the first real machine: `lib.machines` with `hosts/<name>/` and `people/<name>/`. Migration: a line of `flake.nix`;
  backup: the lock; test: the template, in `test:unit`.
- The rest two-way. If wrong, nothing evaluates, and each machine goes on.

## Surface

- Each machine: `/etc/monad`, read by its users, to update alone. Disks, hardware, public halves of keys; no key. Test: the part
  whole, for each role.
- The ISO's stick: the people, their email too, and one host, to install. It lets nobody in. Test: its files, whole.
- The stick away: the copy, by `age --passphrase`, guessed as the SSH key beside it. Test: made, opened, compared; a wrong
  passphrase refused.

## Data and code

- Data: the folder. Fixed: the rest.

## Tests

- Prepare, install: `iso`, `installer-*`, `cloud-*`.
- An update, `nh os test --update path:.`, then `nh os switch path:.`: `update-remote`, `cloud-uefi`. A `switch` of what `test` did
  not run is refused (`confirm.md`).
- A new key, repair, mend: `installer-repair`, `cloud-uefi`.
- The PC lost, on a server just installed too, then the new PC: `update-alone`; the lost key stays out.
- A workstation's update in halves: its flake by a unit test, the commands by `update-alone`.
- Those run in CI; on the PC the unit, Go and Python tests. By none: a real machine.

## Plan

1. **`lib.machines`, the template, invented data alone.** `flake-modules/hosts.nix`, `template/`, `people/vader/`, `.gitignore`,
   `contracts/*/tests.nix`, `tests/`, `modules/{ssh,home}/options.nix`, the warning on top of `installer/README.md`. Unit, Python.
2. **The installer works where `hosts/` and `people/` are**, its filter from the image. `internal/installation/`, `cmd/`,
   `questions.nix`, `iso/program.nix`. Go.
3. **The part.** `modules/nix/`, `flake-modules/hosts.nix`. Unit.
4. **`cloud` in the folder.** `cmd/cloud`, `cloud*.go`, `internal/remote/`, `modules/disks/options.nix`, `vm-test/cloud*`; guide:
   install and mend in the cloud. Go, `cloud-*`.
5. **The ISO, `/persist/monad`.** `install.go`, `server.go`, `repair.go`, `facts.go`, `nix/plan.nix`, `installer/iso/`,
   `modules/nix/updates.nix`, `modules/disks/missing.nix`; guide: its warning on top goes, "Install", "Install a Server", "The PC Does Not Find Its Disk",
   "Give a Server a New SSH Key". Go, `iso`, `installer-*`.
6. **Update from the folder.** `README.md`, `modules/boot/vm-test/remote.*`, `installer/vm-test/cloud.*`, which types it too, `tests/typed.py`.
   `update-*`, `cloud-uefi`.
7. **The PC lost, the copy, a stolen server, no menu.** Those sections, `takeHost`, `lib.machines`. `update-alone`, Python. An older
   monad for one server is in a copy of the folder; a first part lacks `key.pub`, which the server prints; a cloud server that does
   not start gives its part from the rescue system.
8. **The secrets of the folder, a command of it.** `scripts/secrets/`, `flake-modules/secrets.nix`, `modules/secrets/`. Python, unit. A
   key inside the folder is refused.
9. **`repository` leaves the host.** `roles/host.nix`, `modules/nix/`, `core/placeholder.nix`, `internal/interview/`, `hosts/`. Go, unit,
   `iso`.

- Side by side: 1, 2; then 3, 4, 5, 8; then 6; then 7, 9.
- 4 and 5 drop `task secrets:check` from the last screens: nothing reads a secret yet.

## Rollout

- No machine is installed. `notYet` holds server and cloud until 1 to 9 are in `stable`, so that no question has a false answer, and a warning on top of the guide, true
  in any release, every machine until 5: no guide is followed half new.
- The owner reads monad's commit by `nix flake metadata path:.` and `nixos-version --json`.
- Back: `nix flake lock --override-input monad 'github:andreaaazo/monad/<tag>?dir=monados' path:.`, until the next update (trial). A
  `flake.lock` left empty by a power cut: delete it.

## To decide

As recommended, brought by the session `manager-monados`.

- The parts and the stick, not the whole on each server: the user, "Solo i suoi file + chiavetta".
- The folder in `/persist/monad`: the user, "Si, ci stanno i dati".
- The interface, one-way: the user, yes.
- No whole folder in clear on the ISO's stick: that session, by delegation.

## Independent design

- `Plan` chose the same, but for encrypted copies on the servers, from which it mended the lost PC: the user chose otherwise, and
  an update would wait for the stick. Taken from it: `path:.`, no key inside the folder.

## Independent critique

- Level: full, because it changes critical parts and a published interface.
- Critic: `.claude/agents/critic.md`.
- Plan: no option the author lacked; it changed the name of the folder in each command, and the refusal of a key inside it.
- Count A: 9 findings: 9 accepted, 0 rejected, 0 to decide; 0 withdrawn.
- Count B: 12 findings: 10 accepted, 1 rejected, 1 to decide; both sent back withdrawn after the rebuttal.

| # | Verdict | Fix |
| --- | --- | --- |
| A1 | accepted | the lost key leaves the folder first, and the parts win over the stick: `update-alone`, increment 7. `bar:` proposed: "A copy that a restore takes back undoes each revocation made after it: the steps say which one wins, and a test shows that what was revoked stays out" |
| A2, B11 | accepted | `notYet` holds both roles until 1 to 9 are in `stable` |
| A3 | accepted | 4 and 5 drop the command, 8 gives it to the folder, 7 follows 8 |
| A4 | accepted | increment 7: a copy of the folder for one server, and which tag |
| A5 | accepted | `update-alone` starts from a server just installed; the server prints its `key.pub` (trial: it evaluates without) |
| A6 | accepted | increment 7: the part taken from the rescue system |
| A7, A8 | accepted | the sections and the texts have their rows |
| B1 | to decide, answered | the ISO holds the people, and one host at most |
| B2 | accepted | the copy is made, opened and compared by a Python test with the pinned `age` (trial) |
| B3a | accepted | the step opens the copy as soon as it is made |
| B3b | rejected | one passphrase for both files: who guesses the one of the SSH key enters every server, and the folder adds no way in |
| B4 | accepted | the invented files are held by their hash, and `vader` loses the owner's name and email |
| B5 | accepted | `.gitignore`, before the commit (trial) |
| B6 | accepted | ADR 0194 wins on that line of ADR 0088 |
| B7 | accepted | the part of a server leaves out what only a workstation reads (trial: the same `.drv`) |
| B8 | accepted | increment 8 checks the readers of the folder's secrets, as CI did |
| B9 | accepted | increment 8 |
| B10 | accepted | in halves, and "Tests" says so |

## Sources

- monad at `f6d3eb8a`; nixpkgs `0a961f2b`: `version.nix`, `top-level.nix`, `nh.nix`; nh 4.5.2: `update.rs`, `nixos.rs`; age 1.4.0.
- Trials of today, Nix 2.34.4, by evaluation; the copy with age and tar. Not verified: a build, a start, `nh` towards a server.
