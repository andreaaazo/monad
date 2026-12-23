<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the dependencies between the slices, 2026-12-23

- Skill: /progetta
- Commit read: `ef248d1`

## Summary

A slice asserts only what it breaks without, or without which it does nothing, and uses the
rest while it is on. `nix` and `audio` stop asking for `users`; `home` keeps its two
assertions; every machine uses persistence (the user decided), so `users`, `boot`, `secrets`
and `disks` keep asking for it. One increment, in `modules/`. Level: full, a change in a
critical part (`modules/nix/`), with `users`, `boot` and `secrets` in the request.

## Goals

`claude_docs/code/modules.md` says "A slice that uses another asserts that it is on". The
request, part by part:

- users, boot and secrets ask that their files survive, not for the switch: designed and
  tried, then withdrawn by the user ("To decide" 1): the only role with slices turns
  persistence on, and `disks` empties `/` in both its layouts.
- nix uses the repo only with `users`: holds; its rule is already behind `mkIf`.
- A machine that empties `/` without persistence stays refused, with a test: holds; the layout
  of the server has none today.

Met when (each tried in a scratch copy):

- G1, `nix` and `audio` evaluate without a person:
  `testLeavesTheRepositoryToRootWithoutThePerson`, `testPlaysWithoutThePerson`.
- G2, a machine that empties `/` without persistence is refused: `testNeedsPersistence` and a
  new `testNeedsPersistenceOnAServer`, where `disks` alone refuses.
- G3, the workstation does not change: `vader`, `test-host`, `test-slice` and the audio and
  boot benchmarks have the same derivation before and after.
- G4, the rule of `claude_docs/code/modules.md` gives each verdict below. No test holds it.

Weights: Resilient, Modular, Minimal.

## Non-goals

- The assertion of `disks`, and every role (the request).
- A machine without persistence (the user's answer).

## Choices

### 1. What `users`, `boot` and `secrets` ask

| Option | Resilient | Modular | Minimal |
| --- | --- | --- | --- |
| **Status quo, `persistence.enable`** | each refuses, however `/` is emptied | names the slice, against principle 1 | nothing |
| No assertion, `disks` refuses | `/` on tmpfs passes (reproduced) | yes | less |
| A read-only fact of persistence: is this file kept? | a script that empties `/` passes (reproduced) | yes | an option, and a check of `users` |
| The fact, and who empties `/` declares it | an author can forget | yes | two options, a line in `disks` |
| Persistence in `core/`, with no switch | yes | the slice tests take `modules/` without `core/` | its own design |

- Why it wins: the user decided. The better practice is the fact, by principle 1; it serves a
  machine nobody plans, against principle 10.
- For whoever reopens it (trial): `userborn` reads the hash of the password
  without waiting for `local-fs.target` (`userborn.nix:207`), a missing file is an error
  (`password.rs:43`) and `root` is locked. So `users` also needs the `neededForBoot` that
  persistence sets on `/persist`.
- Runner-up: the fact. It wins the day a machine keeps its `/`.
- Confirmation: `testNeedsPersistence` of `users` and `secrets`,
  `testRefusesAMachineWithoutPersistence` of `boot`.

### 2. `nix`, `audio`, `home`

| Assertion | Without the other slice | Verdict |
| --- | --- | --- |
| `nix` → `users` | cleanup, flakes and updates work; `/persist/monad` is of `root` | dropped |
| `audio` → `users` | the sound works for any account; no volumes are kept | dropped |
| `home` → `users` | on, and doing nothing | kept (the user decided) |
| `home` → `keyboard` | no layout, which has no default | kept (the user decided) |

- Runner-up for the keyboard: read `services.xserver.xkb.layout`. A desktop without the slice
  would be `us` in silence (principle 11).
- What the two dropped assertions proved: the repo has an owner and the volumes are kept. With
  a person, `testGivesTheRepositoryToThePerson` and a new `testKeepsTheVolumesOfThePerson`
  prove it; without one, both are given up, and the descriptions of `monad.nix.repository` and
  `monad.audio.enable` say so.
- Risk: a role forgets `users`. `home` refuses it where there is a desktop; elsewhere NixOS
  refuses a machine with fixed accounts where nobody can log in (`users-groups.nix`).

### 3. The rule

In `claude_docs/code/modules.md`, in place of "A slice that uses another asserts that it is
on":

- "A slice asserts only what it breaks without, or without which it does nothing, in the file
  that needs it, with a message that names the option to turn on. What else another slice
  gives, it uses while that one is on, and the description of its option says what is lost."
- "Every machine uses persistence (the user decided): a slice that empties `/`, or that breaks
  when a reboot loses its files, asserts `monad.persistence.enable`."

`network` and `bluetooth` work without their kept folders, so they assert nothing, as today.
ADR 0068 records the rule.

## Conflicts

- Modular against Minimal: Minimal wins in choice 1, by the user.

## Pre-mortem

1. A machine that keeps its `/` arrives, and three slices refuse it: choice 1 keeps what the
   trial found.
2. A new slice empties `/` and asserts nothing: `users`, `boot` and `secrets` still refuse.
3. The volumes are lost and nobody knows why: the description of the option.

## Doors and blast radius

Two-way doors: no data, key or path moves. No deployment changes; a mistake shows in
`flake:check`.

## Surface

None.

## Data and code

One deployment.

## Tests

Unit tests, on the PC and in CI: the four new ones above, and those of today. Seven seeded
faults each fail one, as an assertion back, a `mkIf` cut, or the one of `disks` moved to the
workstation alone (scratch). No slice test runs before the merge: none changes.

## Plan

1. `feat(monados): let nix and audio run without the person`, about 100 lines:
   - `modules/nix/repository.nix`, `modules/audio/volumes.nix`: the assertion goes, the `mkIf`
     stays;
   - `modules/nix/options.nix`, `modules/audio/options.nix`: the two descriptions, then
     `docs/options.md` by the docs;
   - `tests.nix` of `nix` and `audio`: `testNeedsTheUsers` goes, the new ones come; `tests.nix`
     of `disks`: the server;
   - `claude_docs/code/modules.md`, `modules/nix.md`, `modules/audio.md`.

## Rollout

It ships with the next release; `nh os switch` finds the same system but for its revision.
Before the merge, `nix eval --raw
path:.#nixosConfigurations.vader.config.system.build.toplevel.drvPath` gives one path on `main`
and on the branch. Back: revert the commit.

## To decide

1. How to refuse a `/` emptied by a script. Recommended: who empties it asserts persistence.
   Answer: keep the assertions of persistence for all, since every module will use
   impermanence. Checked: true of every role, layout and test machine.
2. The assertions of `home`: "Tienile entrambe (Recommended)".
3. A line in `.claude/skills/progetta/SKILL.md`: "Aggiungila (Recommended)"; written.

## Independent design

It chose the fact too, and dropped the same two assertions. Taken from it: the server in the
tests of `disks`. It read the keyboard from NixOS: the user chose otherwise.

## Independent critique

The critics read the draft with the fact of choice 1; the answer of the user then removed it,
and no critic read what is left.

- Level: full, because a critical part changes.
- Critic: `.claude/agents/critic.md`.
- Count A: 5 findings: 5 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal.
  Cost: 101696 tokens, 3 minutes.
- Count B: 4 findings: 3 accepted, 0 rejected, 1 to decide; 0 withdrawn after the rebuttal.
  Cost: 123602 tokens, 5 minutes.
- Plan: it found the keyboard of NixOS, and changed the tests of `disks`. Cost: 286880 tokens,
  9 minutes.
- A1, important: the fact missed a file system mounted below `/persist`. Accepted: asked for
  each file (tried), then gone with the fact. held: `.claude/skills/revisiona/checklist.md`,
  "each form of the opposite of each fact the code reads".
- A2, important: the message sent to a step that hides the fault. Accepted, gone with the fact.
  held: the same file, "by the step its message names".
- A3 and B3, important: the rule contradicted the verdict on `home`. Accepted: "or without
  which it does nothing". bar: "To decide" 3; no case, since the evaluations measure only
  `/revisiona`.
- B1, important: a script that empties `/` passed. To decide 1. work: the fact of this design.
- B2, important: two layouts that lose the same state got two verdicts. Accepted, gone with the
  fact. work: as B1.

## Sources

- nixpkgs `23bf328`, sops-nix `031cadb`, userborn 1.0.1, in the Nix store; systemd v262.2, by
  `gh api`; read on 2026-12-23. Trials with the `nix` of the machine and the pinned nix-unit.
- Not verified: the fast checks and the docs on the change, left to the increment.
