<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of structure-of-the-home, 2026-12-19

- Skill: /implementa
- Commit read: `e0fc8a1`, with the uncommitted changes of other sessions (the installer,
  the power slice, `.claude/`, other docs and ADRs), which this change does not touch.

## Agreed

- `claude_docs/reports/designs/2026-12-18-structure-of-the-home.md`, increment 1, its only
  one: the three unit tests of the line between the machine and the home.
- Level: normal, the level of the design: a two-way door that reaches the pipeline, with
  no critical part of `claude_docs/overview.md`.
- Verified again before the code: `options.<name>.files` holds the files of the
  definitions left once the conditions are resolved (`lib/modules.nix:1259` of the pinned
  nixpkgs); `example`, `machine` and `workstation` are arguments of every `tests.nix`
  (`tests/default.nix`). Each holds.

## Points

| Point | Done | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| `testSetsNothingOfTheMachine` | yes | `modules/home/tests.nix` | two-way | fails on 10 of the faults below |
| `testSetsNothingWhenOff` | yes | the same | two-way | fails on 2 |
| `testOnlyTheHomeSetsAHome` | yes | the same | two-way | fails on 10 |
| The docs | yes | `claude_docs/code/modules/home.md`, `claude_docs/code/tests.md` | two-way | read against the code; the count read from a run |

- Each fault was seeded alone, in a copy of the project, and the tests of the home run on
  it. None passed. The copy with no fault passes 6 of 6.
  - Seen by `testSetsNothingOfTheMachine`, a file of the home that sets:
    `environment.systemPackages`, also with an empty list; `xdg.portal.enable`;
    `system.autoUpgrade.enable`; `monad.audio.mode`; `monad.persistence.directories`;
    `monad.users.shell`, which does not exist and fails other tests too; `xdg.mime.enable`
    and `monad.users.enable`, with the value the fixture gives; and a setting behind a
    choice of another slice read with `or null`.
  - Seen by `testSetsNothingWhenOff`: a topic that waits for `users.enable` only;
    `person.nix` with the users slice on and the home off.
  - Seen by `testOnlyTheHomeSetsAHome`, another slice that sets `home-manager.users`
    always, or only with the audio on `fast`, on `saving`, a battery, hibernation, a bulk
    disk, Bluetooth or Wi-Fi on `fast`; or `home-manager.sharedModules`, always or only
    with a battery.
- An intended change passes: a new topic with a function module and a kept directory, that
  waits for `monad.desktop.compositor`, passes once the fixture has that value, with
  nothing else changed. Without it the first test stops on "The option `monad.desktop'
  was accessed but has no value defined".
- Two things differ from choice 4 of the design, after the critique: the first test asks
  which file defines an option, where the design compared values; the third reads
  `home-manager.sharedModules` too. What each test must prove is unchanged.

## Surface

None: only tests and docs.

## Rollout

- Nothing reaches a machine. After the merge CI runs `test:unit`.
- The check of the owner: `task --dir .. test:unit`, where the three tests are green.
- No signal to roll back from a machine; a wrong test fails there.

## Checks

- The fast checks, `task --dir .. check`: "all checks passed!".
- The unit tests, `task --dir .. test:unit`: 99 of 99 in the working tree, one of them the
  test of the installer that another session has not committed; 98 of 98 on `e0fc8a1` with
  this change alone, the number in `tests.md`.
- The tests of the home take 1.7 seconds, against 1.6 before (three runs each).
- Nothing is left to CI only.

## Verified

- Verified: the derivation of the toplevel of vader is the one of `e0fc8a1`
  (`s4n2lq9knhm28dpw9z07ac01r014w3i1`), read through `path:` (G6 of the design).
- Not seen by the tests, and written in "Open points" of `home.md`: a home set by another
  slice for a layout of the keyboard, a kind of main disk or what a disk holds, a piece of
  hardware, two choices the hosts do not combine, or the server role.

## Way back

Revert the commit. Nothing is kept anywhere.

## Independent critique

- Level: normal, because it is a two-way door that reaches the pipeline.
- Critic: `.claude/agents/critic.md`.
- Count: 6 findings: 6 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 88130 tokens, 3 minutes.

### Brief

```text
You are the independent critic of a change written by the skill `/implementa`, in the repository at `/home/andreaaazo/Dev/monad/monados` (paths below are from there).

## The work

The changes not yet committed, at commit `e0fc8a1`, on these paths only. Other sessions have changes in the same tree (the installer, the power slice, `.claude/`, other docs and ADRs): they are not part of this work.

- `modules/home/tests.nix`: `git diff HEAD -- modules/home/tests.nix`.
- `claude_docs/code/modules/home.md`: the row of `tests.nix` in "Files", the bullet "Three unit tests hold this line" of "Where a program goes", and the first of "Open points". The rest of the diff of that file, with `claude_docs/code/modules.md`, ADR 0012 and its line in the register, was written with the design below and already had its critic.
- `claude_docs/code/tests.md`: the count of the unit tests. The run in this tree gives 99; one of them is a test of the installer that another session has not committed yet.

## The request

`/implementa claude_docs/reports/designs/2026-12-18-structure-of-the-home.md 1`: increment 1 of that design, whose text is, word for word:

"1. **The tests of the line between the machine and the home.**
   - `modules/home/tests.nix`: the three tests of choice 4; `lib`, `machine` and `workstation` are already among the arguments of `tests/default.nix`.
   - `claude_docs/code/modules/home.md`: the row of `tests.nix` in "Files", and the open point on the missing tests deleted.
   - `claude_docs/code/tests.md`: the count of the nix-unit tests, read from the run.
   - Checks: the fast checks, the unit tests, and the derivation of vader."

Choice 4 of the design, section "### 4." of its "Choices", says what each test must prove. The design is agreed with the owner, and its report is never changed.

## The bar, read each whole before you judge

`CLAUDE.md`; `README.md` (the design characteristics); `claude_docs/principles.md`; `.claude/skills/revisiona/checklist.md`; `claude_docs/README.md`; `claude_docs/sources.md`; `claude_docs/critique.md`; the ADRs in force of the area, by `claude_docs/decisions/README.md` (0012); the docs `claude_docs/code/modules/home.md`, `claude_docs/code/modules.md`, `claude_docs/code/tests.md`; the code they speak of: `modules/home/`, `tests/default.nix`, `tests/slices.nix`, `tests/host.nix`.

Pinned sources (from `flake.lock`): nixpkgs at `/nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source` (rev `23bf3288d87fd6d46b0f2ef6e7050b770839f5d6`, `lib/modules.nix` and `lib/types.nix` above all); home-manager at `/nix/store/9rv70frj74yh3ykbvsjzjx3cai7ikav1-source` (rev `e101d9a9c6366e12006d2e540d8491b6396fe568`).

To run the tests of the home in a copy you change: copy the folder `monados/` to a new folder outside the working tree, then
`/nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake "path:<copy>#lib.tests.home"` (about two seconds).

## The question

Find what is wrong. Each finding with evidence anyone can rerun. First read the doc of each path and write what it says the change does, then find where the code does otherwise. Does the change do what was agreed, no less and no more? For each test: which fault passes it unseen, which intended change breaks it, and does its failure tell the developer what to do. Give each finding a gravity by the "Scale of gravity" of the checklist, and how sure it is.

By words: no `WebFetch`, no long test (no virtual machine, no build of a host), nothing written in the working tree.
```

### Reply

```text
- Given: the uncommitted diff of `modules/home/tests.nix`, the named parts of `claude_docs/code/modules/home.md` and `claude_docs/code/tests.md`, the design and the bar. Not given: the trials behind "each was seen to fail", the results of the fast checks, and the derivation of vader before and after. I evaluated no host derivation and did not run the fast checks. The brief gave no verdict of the author.
- Tools: Read, Bash, WebSearch, SubagentHandback. Read and WebSearch were not used. Every trial ran in a scratch copy under `/tmp`, now deleted; nothing was written in the working tree.

How to rerun a trial: copy `monados/`, add `modules/home/x.nix` (or `modules/audio/x.nix`) and its line in that folder's `default.nix`, then run the nix-unit command of the brief. `G` below is `lib.mkIf (cfg.enable && users.enable)`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **`testOnlyTheHomeSetsAHome` misses the other way a slice can set a home.** It reads only `options.home-manager.users.files`. A machine slice that writes `home-manager.sharedModules` sets the programs of every home, and all the tests of the home stay green. The doc says "no file outside `modules/home/` sets a home", and neither it nor the open point names this gap: the open point lists only conditions of the hosts. The test does what the design says, so the gap is in the design too. Fix: check `sharedModules` too, or name the gap in the open point. A plain `++ sharedModules.files` fails on today's code, because the list also holds a definition reached through `flake-modules/nixos-modules.nix`; that one must be left out. | important | `tests.nix:97-100`; `home.md:87-91`, `:144`. home-manager `e101d9a`, `nixos/common.nix:47`: `++ cfg.sharedModules`. Trial: `modules/audio/x.nix` with `home-manager.sharedModules = [ { programs.htop.enable = true; } ];` under `mkIf config.monad.audio.enable` gives 6/6 successful. With `sharedModules.files` added to the test, `modules/audio/x.nix` is listed. | reproduced | A run where that slice makes a test of the home fail |
| 2 | **`testSetsNothingOfTheMachine` cannot see the home set a value equal to the fixture's.** `namesNotIn` drops each name whose value equals the fixture, so it cannot tell "the fixture gave it" from "the home set it too". The fixture holds the values a home would most likely set: `monad.users.enable = true` (the home turns on another slice, against principle 1) and `xdg.mime.enable = true` (a NixOS option). Both pass every test of the home, and `tests/slices.nix` gives `{}` for both. `testNeedsTheUsers` misses the first because its `mkForce false` wins. So "and nothing else" in the doc is false for the fixture's own names, and the open point does not say so. Fix: for the declared options, also check who defines them (`options.monad.users.files`); for the two NixOS values, do the same or name the gap. I did not try this fix. | important | `tests.nix:21-31`, `:43-47`, `:79-81`; `home.md:87-88`. Trials: `lib.mkIf cfg.enable { monad.users.enable = true; }` gives 6/6; `G { xdg.mime.enable = true; }` gives 6/6. | reproduced | A test of the suite that fails on either fault |
| 3 | **The sentence about the fixture promises a stop that often does not come.** The doc says a topic that reads something new adds it to `fixture` "or the first test stops on that topic". It stops only when a condition forces the read. A value read inside the home passes, which is harmless. A condition written with `or null` is silently false, so what it guards is never checked. | minor | `home.md:90-91`. Trials: `home.sessionVariables.H = config.networking.hostName` gives 6/6. `G (lib.mkIf ((config.monad.desktop.compositor or null) == "hyprland") { environment.systemPackages = [ ]; })` gives 6/6, though it sets an option of the machine. | reproduced | Either trial failing |
| 4 | **On the first intended topic, the failure does not say what to do.** A topic gated on `monad.desktop.compositor`, the example the doc itself gives, fails with `expected a set but found null`. The visible trace names the file `x.nix`, but not `monad.desktop`, the line, or the fixture. The cause is the `default = null` given to every other slice. The remedy is only in `home.md`. For a NixOS value the message is good: `attribute 'networking' missing`, with its line. Principle 14 asks what a failure tells the developer to do next. | minor | `tests.nix:57-64`. Trial: `G (lib.mkIf (config.monad.desktop.compositor == "hyprland") { … })`. | reproduced | The same trial printing the missing option |
| 5 | **The open point leaves out the server role.** It lists what the two hosts do not cover, but both are workstations. A home set by `roles/server.nix`, or by a slice only a server turns on, is not seen. The role is empty today, so nothing escapes yet. | minor | `home.md:144-148`; `tests.nix:83-95`, `:119-122`; `roles/server.nix` | verified by reading | A server host among those the test evaluates |
| 6 | **The count of 99 is right only if the installer's test ships first or together.** This change adds three tests. The fourth, `testPutsTheLogAtTheRootOfThePersistence`, belongs to another session. Merged alone, this change gives 98 and the doc is wrong. | minor | `tests.md:66`; `git diff HEAD -- installer/program/tests.nix` adds one test; the whole suite in a copy gives `99/99 successful` | verified (99 reproduced, 98 by subtraction) | The installer's test being committed before or with this one |

- Runner-up: the design weighed no other way to write these tests, except reading every option of a machine, which it rejected. The strongest alternative is to ask who defines each option, not which values differ. On the real machine, `options.<path>.files` filtered by `modules/home/` needs no fixture and has no blind spot for equal values, so finding 2 disappears. It loses because it covers only the paths someone lists, while the freeform evaluation catches any new name. Using both, with `files` only for the names of the fixture, closes finding 2 at little cost.
- Right as it is:
  - The three tests of choice 4 are there with the agreed names and literals, and only the agreed files changed. The extra open point is what the checklist asks for.
  - `testSetsNothingOfTheMachine` fails, with a clear diff, on each of the four faults of the design: `environment.systemPackages`, `xdg.portal.enable`, `monad.audio.mode`, `monad.persistence.directories`.
  - `testSetsNothingWhenOff` fails on a topic that waits for `users.enable` only, and names `home-manager`.
  - `testOnlyTheHomeSetsAHome` fails on a slice that sets `home-manager.users`, also when it does so only with a battery, and prints the file at fault.
  - The function module that the doc prescribes (`{ config, ... }: { … }`) passes beside the other topics.
  - I tried to remove `otherSlices` as more than needed. It earns its place: without it, `monad.audio.mode` set by the home gives an evaluation error, not a readable diff. With no declared options at all, the evaluation recurses without end.
  - The prefix check ends with `/`, so a sibling such as `modules/home-x/` would not be taken for the home (by reading).
  - No comments in the code beyond the license header, and the tests of the home run in about 1.6 seconds.
```

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: the test reads `home-manager.sharedModules` too, but for what the composition root brings in | its one definition today is of impermanence (`nixos.nix:225-226` at its pin), under the name of `flake-modules/nixos-modules.nix`; a slice that sets it, always or only with a battery, now fails the test | held: `.claude/skills/revisiona/checklist.md`, "A claim that nothing does something" |
| 2 | Accepted: the test asks which file defines an option, so the values of the fixture hide nothing | `xdg.mime.enable = true` and `monad.users.enable = true` in the home now fail it, as `xdg` and `users` | bar: the line of "To decide" below, written on the yes of the user |
| 3 | Accepted: the sentence speaks of conditions, and of `or` | `or null` on an option of a slice now stops the test; on a value of NixOS it still hides, and `home.md` says so | |
| 4 | Accepted: the options of the other slices have no default | the message is "The option `monad.desktop' was accessed but has no value defined" | |
| 5 | Accepted: named in "Open points" of `home.md`, with what closes it | `roles/server.nix` turns on no slice | |
| 6 | Accepted: the doc says 98 | the suite on `e0fc8a1` with this change alone: 98 of 98 | |

### Rebuttal

None: no finding was rejected.

### To decide

1. The proposal of finding 2, for "Tests" of `.claude/skills/revisiona/checklist.md`: "A
   fixture never gives the value that the fault would give: a test that compares results
   cannot tell them apart, so it asks who set the value, or uses another one." Answer:
   "Aggiungila (Recommended)"; written in this run. No case in `claude_docs/evals/`: there
   is no corpus yet.

## Sources

- nixpkgs `23bf3288d87fd6d46b0f2ef6e7050b770839f5d6`: `lib/modules.nix:1259,1450`, and
  `anything` in `lib/types.nix`.
- home-manager `e101d9a9c6366e12006d2e540d8491b6396fe568`: `nixos/common.nix:47,144`.
- impermanence, at the pin of `flake.lock`: `nixos.nix:225-226`.
- Read on 2026-12-18 and 2026-12-19 in their store paths, with nix 2.34.3; the tests ran
  with nix-unit 2.35.1 of the pinned nixpkgs.
