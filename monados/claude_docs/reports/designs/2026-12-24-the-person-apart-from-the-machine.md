<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the person apart from the machine, 2026-12-24

- Skill: /progetta
- Commit: 61256d5f4cf7e8e2fa3589d0041cae69fdfdc258

## Summary

- `people/<name>/` holds a person once: `person.nix`, `owner.pub`, their `*.sops.json`. The `user` of a host names the folder, which is the login name.
- `hosts/<name>/` keeps only the machine.
- Level: full, by the critical parts it changes.

## Goals

The user: a person with several machines "does not write it every time in each"; what identifies the person goes to the person, the rest stays in the host.

- G1: two hosts of one person get one Git identity and one list of keyboards.
- G2: a wrong name fails at evaluation, and names the file of the host.
- G3: `vader` keeps its derivation (reproduced).
- G4: for a known person, the installer asks nothing of them.
- G5: a new host reads no secret of its person until the owner adds it.

The request holds, but for the SSH keys now: nothing reads one yet (principle 10).

## Non-goals

- `sshKeys`: the first increment of the server adds it.
- The copy of the whole repository on a machine, other people included (`install.go:193`): open, for the first exposed machine. The system holds only its person.

## Choices

Weights: One source 3 (principle 9), Strict 3 (11), Secure 3 (16), Essential 2 (10).

### 1. Where a person is written

| Option | One source | Strict |
| --- | --- | --- |
| Status quo, in each host | a copy a machine | yes |
| `people/`, in `monad.people` | yes | yes (reproduced) |
| `hosts/<person>/<host>/`, the runner-up | not for a server of several people | yes |
| An import in `host.nix` | the installer writes the values back (`write.nix`) | yes |

- `contracts/person/` declares a map of empty records; `roles/people.nix` adds the fields, with the types of the slices (reproduced). A missing field fails only when a role reads it.
- An assertion reads every field stated, also of a person nobody uses, where a wrong one would pass (reproduced).

### 2. How a host names its person

- `user`, there today, with a type that refuses a name with no folder: its error gives `host.nix`, the value and the pattern (reproduced).
- Rejected: an `enum`, since the ISO would offer only its reference; a field of the contract, until every role has one person.

### 3. The login name is the folder

- Risk: renamed after an install, the person gets no account, since `/var/lib/nixos` keeps the old one on uid 1000 (userborn, not tried), and `root` is locked. `installer/README.md` and `user` say how: before the first install, `git mv people/<old> people/<new>` and `user` in each host; later, a new install. Increment 4 refuses the switch.

### 4. The secrets

- `owner.pub` and the files in `people/<name>/`: the plan keeps its rules (44 unit tests, on a prototype).
- Readers are the hosts whose values name a file. The host chooses the secret; its person only says where it lies.
- Rejected: the files in the host, whose owner would follow `user`.

### 5. The repository stays in the host

- It says where root's code comes from. The installer shows each value of the person's other hosts, with its host, and one to type: nothing is taken without an answer.

### 6. The installer

- For a workstation it offers the people of its copy, or a new one, then completes `host.nix` and `people/<user>/person.nix`. Stopped between the two, it asks the rest. Another role takes a person who exists, and asks nothing of them.
- `schema.nix` takes the pattern from the type, not from the description, which `user` replaces (reproduced).

### Checks dropped

- One owner in two hosts, and the names of the other `owner.pub`: there is one copy, and one key for two people is refused.
- The refusals of a login now pass for want of a folder: its type is tried by itself.

## Conflicts

One source against independent folders: the first wins, by the user's words.

## Pre-mortem

1. A person renamed on an installed machine: choice 3.
2. A stick older than the person asks again, and its empty list of keyboards wins the merge: the README says to build a new ISO first.
3. A fork deletes `people/vader` and keeps `hosts/vader`: red, with the name.

## Doors and blast radius

- The increments are two-way: no machine, `owner.pub`, secret or fork exists (`git ls-files`, `forks_count` 0). They reach every host.
- One-way from the first install, as `user` today: the login name. Plan: choice 3. Backup: the older version in the menu of GRUB. Test: increment 4.

## Surface

- None on a machine. In the repo, one `owner.pub` for all the hosts of a person.

## Data and code

- Data: `people/`, `hosts/`. Fixed: the types.

## Tests

- nix-unit, tried: seven of `contracts/person`, one with three people, each named by a host; the login type; a secret read by one of two hosts.
- nix-unit, to write: the questions of both files; `modules/home` without each field.
- Go: a new person; a known one, and one of a server, asked nothing; stopped between the two; two repositories that differ, and one refused.
- Python: the scripts.
- CI only: `test:iso`, with the Git email of the installed person; `test:host`.

## Plan

1. The person, about 800 lines: `contracts/person/`, `people/vader/`, `roles/{people,workstation}.nix`, `hosts/vader/`, `flake-modules/{hosts,nixos-modules}.nix`, `tests/`, the tests of `modules/{home,users}`, the messages of `modules/home/desktop.nix`, the description of `keyboards`, `installer/`, `docs/options.md`; their docs, `overview.md`, the map of `CLAUDE.md`. ADR 0075.
2. The secrets, about 450: `modules/secrets/`, `flake-modules/secrets.nix`, `scripts/secrets/`, `Taskfile.yml`, `../REUSE.toml`; their docs. ADR 0076.
3. The repository offered, about 200: `installer/program/internal/`; its doc.
4. The password before a switch, about 40: `modules/users/`, by `system.preSwitchChecks`. Its message names the missing file, the changed name and the way back. Its test: refused with a new name, passed on a fresh install, whose password is written before `nixos-install` runs the check. The ISO never switches.

## Rollout

- After 1, 2 and 3 the `drvPath` of `vader`, through `path:`, is the one before; 4 changes it. Red `test:iso`: revert.

## To decide

Answered by `manager-sessioni-claude`, which the user delegated:

1. The login name is the folder. Yes.
2. The secrets with the person. Yes, if no new host reads one unasked.
3. The repository in the host, offered and confirmed. Yes.
4. ADR 0070, now that hosts share a list of keyboards. It stays; the description says to leave out a built-in keyboard, whose name other laptops may share.
5. The one-way login name: a check before the switch. Yes, as increment 4.

## Independent design

- `Plan` chose the same, but for:
- Taken: `roles/people.nix`; the choice among known people; the old stick.
- Not taken: `person` for `user`, a rename with no gain; the keyboards in their own increment.

## Independent critique

- Level: full, because it changes the contract, the secrets and the installer, critical parts.
- Critic: `.claude/agents/critic.md`.
- Count A: 7 findings: 7 accepted, 0 rejected, 0 to decide.
- Count B: 4 findings: 4 accepted, 0 rejected, 0 to decide. No rebuttal. Cost of both: 279000 tokens, 11 minutes.
- Plan: two options the author did not have, `roles/people.nix` and the choice among known people; both taken. 249000 tokens, 8 minutes.
- A1, important, accepted: a risk of ADR 0076 made every host of a person a reader. The host chooses the secret.
- A2, important, accepted: the installer asked the person of a server for Git. Only a workstation completes a person.
- A3, important, accepted: `sshKeys` was put off unsaid. It is in the Goals and the Non-goals; the session that leads the works knows it, and the server's design takes it.
- A4, important, accepted: a "Revisit when" of ADR 0070 came true, and the draft said only that it holds. Asked: "To decide" 4. `bar:` proposal 2.
- A5, important, accepted: the login name was called two-way, and its guard was a text. "Doors", increment 4.
- B1, important, accepted: "only the data of the people it names" is true of the system, not of the copied repository. The claim is narrower, the copy an open point.
- B2, important, accepted: the test of another person's data stayed green with the first person of the repo read (rerun). Three people, each named by a host: red with the first and with the last.
- B3, important, accepted: with any login name allowed, the tests of 32 characters and of a capital stayed green (rerun). The type is tried by itself: red. `bar:` proposal 1.
- B4, important, accepted: no rule for two hosts with two repositories. Each is shown with its host; a Go test.

Two lines proposed, waiting for the yes of the user:

1. In "Tests" of `.claude/skills/revisiona/checklist.md`, last: "- A refusal added in front of another one, on the same value, leaves the tests of the second green for the wrong reason: each refusal is tried with a value that only it refuses." It would have caught B3. With it, the same case among those to seed, in "Open points" of `claude_docs/skills.md`.
2. In Phase 4 of `.claude/skills/progetta/SKILL.md`, after "A moved or renamed option names every reader": "- A change that makes true a "Revisit when" of an ADR in force puts that ADR to the user in "To decide", with what it costs now." It would have caught A4.

## Sources

Read on 2026-12-24 with `nix` 2.34.3, `git` and `gh`: nixpkgs 23bf3288 (`lib/types.nix`, `pre-switch-check.nix`, `switch-to-configuration-ng`, `nixos-install.sh`); userborn 1.0.1. By trial: nix-unit 2.35.1.

Not verified: a rename on a machine; the Go and Python changes.
