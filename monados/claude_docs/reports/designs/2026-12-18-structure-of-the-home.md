<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of structure-of-the-home, 2026-12-18

- Skill: /progetta
- Commit read: `e0fc8a1`, with the uncommitted changes of other sessions (the installer,
  the docs of persistence and power, ADRs 0003, 0009 and 0011), which this design does
  not touch.
- Request, as the owner gave it: "la struttura di modules/home/ per molti programmi della
  persona (git, terminale, shell, editor, browser…), ognuno con le sue impostazioni e il
  suo stato da tenere: come organizzare file e cartelle perché resti scalabile e facile da
  cambiare quando i programmi saranno decine, e dove passa il confine tra gli slice della
  macchina e la home".

## Summary

`modules/home/` keeps one file per topic, a job of the person, each with its programs,
their settings in Nix and the state they keep; a topic with a file that is not a module
becomes a folder. What home-manager can set for a program goes in the home, what only
NixOS can set goes in a slice of the machine, and three unit tests guard that line. No
file moves: the rules are in `claude_docs/code/modules/home.md` and ADR 0012, and one
increment adds the tests in `modules/home/tests.nix`. Level: normal.

## Goals

Terms:

- home-manager: the framework that writes the files and the programs of one home; here a
  NixOS module, so the home is part of each version of the system.
- A NixOS option acts on the machine: a service, the kernel, `/etc`, every account. A
  home-manager option acts in one home.
- A topic: a job the person does on the machine (the terminal, the shell, the editor),
  and the file of the home slice that holds it.
- A function module: a module written as `{ config, ... }: { … }`, which receives the
  configuration it is part of.
- A freeform type: lets an evaluation accept settings that no option declares, as
  `tests/slices.nix` does. The fixture of a test: the values it gives to what it checks.

The problem, in the owner's words: "come faccio ad installare i pacchetti per utente?
[…] dove li mettero? dobbiamo avere una struttura scalabile e facile perche saranno tanti
pacchetti ognuno con le sue impostazioni", then "un file per argomento ma poi diventa
pieno di file quindi no ne scalabile no?".

- G1. Each program has one place, found from the job it serves. Met: the rule of choice 2,
  in `home.md`, read in review.
- G2. Adding or removing a program touches one file, or one file and one line of import;
  the files grow with the jobs, not with the programs. Met: seen in the diff of each
  program.
- G3. The settings of a program and the state it keeps live in the same file. Met: the
  rule of choice 1.
- G4. For a program, anyone can tell what goes to the machine and what to the home, and a
  test fails when the code crosses the line. Met: the three tests of choice 4, green.
- G5. A tool keeps one configuration when a second role uses it with other settings. Met:
  choice 5 adds options and moves no file.
- G6. No machine changes today. Met: the derivation of the toplevel of vader is the same
  before and after the increment.

The questions asked before the options, with the answers:

1. How to write the settings. "In Nix (Recommended)": through home-manager; a native file
   only where it has no module, or where the configuration is code.
2. Whether another machine will have the home. "Per ora sono collegati a workstation. Pero
   saranno collegati per server in futuro. Quindi una sola configurazione di un tool. Ma
   poi viene utilizzato anche a server ma con impostazioni diverse chiaramente. Se
   necessario. per dire docker, che serve sia ad entrambi, docker per workstation con
   impostazioni diverse da docker server. Il programma rimane uguale pero. Ma era un
   esempio per farti capire non mettere docker."
3. Whether the source of the programs the owner writes lives in the home. "Fuori dalla
   home (Recommended)".

The request as a hypothesis:

- "The programs of the person need a place": holds, and it exists: `modules/home/`, with
  `useUserPackages`, puts them in `/etc/profiles/per-user` (`home.md`).
- "One file per topic fills the folder, so it does not scale": does not hold as said.
  home-manager keeps 409 files and 29 folders side by side in `modules/programs/`. What
  does not scale is elsewhere: a topic that takes anything (choice 2), a topic with a
  file that has no place (choice 3), a line left to judgment (choice 4), and a tool that
  two roles set differently (choice 5).
- "Each with its state": holds for directories. `monad.persistence.users` takes no single
  file (`modules/persistence/options.nix`), so a program that keeps one needs the rule of
  choice 1.
- "Where the line passes": `desktop.md` says that the slice holds only what the system
  must do (the user decided), with no criterion and no check. Choice 4 gives both.

## Non-goals

- No program is added: kitty was an example, and so was the tool of answer 2.
- No switch per topic and no setting per role: only the workstation turns the home on
  (principle 10).
- Where the source of the owner's programs lives: decided with the first one.
- The theme switcher, the monitors of each host, the look: each a design of its own.
- A single file in `monad.persistence.users`: the persistence slice is a critical part,
  and the option of the program is enough until one has none.
- The time and the size of each program: measured with it, as `home.md` does.

## Choices

Weights, from the design characteristics of `README.md`: Modular and Orthogonal 3;
Transparent and Verifiable 3; Essential, and consistent with the other slices, 2;
Reversible 2; Minimal 1.

Constraints, choices of the user: the person in one place, `modules/home/`; home-manager
as a NixOS module; the layout of a slice, with one file per topic (`modules.md`); the
slices side by side; answers 1 to 3.

### 1. The shape of a topic: a NixOS module that sets the home and its state

| Option | Modular: one file per tool | Transparent: one way in | Consistent | Minimal |
| --- | --- | --- | --- | --- |
| Status quo: a NixOS module that sets `home-manager.users.${users.name}` | settings, state and the options of a role in one file, as `audio/volumes.nix` does for its state (verified) | one `config` (verified) | as every file of `modules/` (verified) | `git.nix`: 27 lines for 8 of settings (verified) |
| Modules of home-manager, imported in `home-manager.users.<name>` | the state and the options of a role need a second way into the home (inferred) | two | a second class of module, `homeManager` (`nixos/common.nix:27`, verified) | about 10 lines less (inferred) |
| The same through `home-manager.sharedModules` (`nixos/common.nix:144`) | the same, for every user | two | the same | the same |
| One file per feature with its NixOS and home halves, with `flake.modules` of flake-parts (`extras/modules.nix:32`) | yes | one for each class | breaks "the person in one place" | not measured |

- Chosen: the status quo. Its rules, in `home.md`: it waits for `cfg.enable &&
  users.enable`, and for a narrower condition when it depends on a choice of the machine,
  as the keys of Hyprland on `monad.desktop.compositor`; it keeps the state of its
  programs, and points a program that keeps a single file to a kept directory by its own
  option, as `programs.bash.historyFile` (`modules/programs/bash.nix:72`); it reads a
  value of another topic through a function module (reproduced on vader: such a module
  read `git-minimal` from `programs.git.package`); a line of `extras.nix` that a topic
  turns on leaves `extras.nix`.
- Why it wins: on Modular, Transparent and consistent. It loses on Minimal, about 10 lines
  per topic, accepted: they are the lines of every file of `modules/`.
- Rejected: the modules of home-manager lose on one way in, and would win if home-manager
  ran without NixOS, which the user rejected. One file per feature loses on the
  constraint.
- The strongest case for the runner-up: each topic would read as the docs of home-manager.
  What would prove the choice wrong: topics with no state and no setting per role; answer
  2 says they will have some.
- Risks: a topic that forgets the switch of the home: `testSetsNothingWhenOff`. A topic
  that reads `osConfig`: a hope, held by review, since it cannot be made an error:
  home-manager reads it itself (`modules/misc/nix/default.nix:370`).
- Confirmation: the three tests of choice 4.

### 2. The unit: one file per topic, side by side (the user decided, ADR 0012)

| Option | Modular: the files grow with | Transparent: found by | Consistent |
| --- | --- | --- | --- |
| Status quo: one file per topic | the jobs, 15 to 25 for the programs of `README.md` (inferred) | the job; a program between two needs a choice | the layout of a slice |
| One file per program | the programs: dozens of files of a few lines (inferred) | the name, with no choice | against the name of the topic |
| Folders by area | the jobs, on two levels | two choices: an editor fits two areas | a level no slice has |
| One folder per program | the programs | the name | home-manager makes one for 29 of 438 only (verified) |
| The topics found by folder, with `readDir` | the jobs, one line less each | the folder | against principle 6: home-manager does so (`modules/modules.nix:88-99`), where each program is off until enabled; here every file is on |

- Chosen: the status quo. A topic is a job, never a kind (`tools`, `cli`, `packages`). A
  program with no setting goes there too, with `programs.<name>` when home-manager has
  the module, `home.packages` otherwise. A program of the terminal and one of the screen
  never share a topic, so the server takes whole topics.
- Why it wins: fewer files, and the layout of every slice. It loses on finding a program
  that fits two topics, accepted by the owner.
- The strongest case for one file per program: no judgment at all, one file for each
  `programs.<name>` and its docs, and the split between terminal and screen for free. It
  would win if topics came to hold programs with no job in common.
- Risks: a topic that takes anything; a hope, read in review.
- Confirmation: none: a job is a judgment.

### 3. A topic with a file that is not a module is a folder (the user decided, ADR 0012)

| Option | Modular: removed by | Consistent | Present use |
| --- | --- | --- | --- |
| Status quo: one file, always | a file of Lua or an image has no place | yes | yes |
| A folder for a topic with a file that is not a module | one folder and one line | one exception to the layout | the rule now, the folder with its first case |
| A folder past a number of lines | one folder and one line | no such rule in the project | none |

- Chosen: the folder, `modules/home/<topic>/`, whose `default.nix` is the module of the
  topic, with the file beside it. It changes "one file per topic", so the owner was asked.
- Why it wins: the file goes with its topic. It loses on consistent: one exception.
- Rejected: the number of lines says nothing of what a topic holds.
- Risks: none beyond the exception. Confirmation: none; the review reads the layout.

### 4. The line: what home-manager can set is in the home, what only NixOS can is in a slice

| Option | Transparent: decided by | Verifiable | Consistent with the layers |
| --- | --- | --- | --- |
| Status quo: "only what the system must do" | judgment | no | by review |
| For a program the person uses, home-manager first; NixOS for what only it can set | the options of the two, at their pinned versions | three unit tests (reproduced) | the home reaches the machine only through `monad.persistence.users` |
| Everything the person starts in the home, its NixOS options too | who starts it | no | services and firewall in the folder of the person |
| The settings of the person in each slice | the slice | no | rejected by the user (`home.md`) |

- Chosen: home-manager first. It decides when both declare the program, as for Git,
  Firefox and zsh (`nixos/modules/programs/`, verified). A login shell other than bash
  has two halves: NixOS asserts `programs.<shell>.enable` (`users-groups.nix:1206`), so
  that half goes in the users slice, which owns the account. Hyprland: in the desktop
  slice, its keys in a topic (`desktop.md`). The state follows the slice that runs the
  program: WirePlumber's is kept by the audio slice.
- The tests, in `modules/home/tests.nix`. The first two evaluate the home slice alone,
  with `lib.evalModules`, a freeform type, and a fixture: the options of other slices it
  reads or sets (`monad.users`, `monad.persistence.users`) and the values of NixOS it
  reads (`system.stateVersion`, `xdg.mime.enable`). They leave out the values of the
  fixture and the `null` of a false condition, then compare names with literals. A topic
  that reads something new adds it to the fixture; what is expected stays.
  - `testSetsNothingOfTheMachine`: the home sets `assertions` and `home-manager`, and
    under `monad` only `persistence.users`. Reproduced: true today; it fails with
    `environment.systemPackages`, `xdg.portal.enable`, `monad.audio.mode` or
    `monad.persistence.directories` added.
  - `testSetsNothingWhenOff`: the home off and the users on: nothing is set. Reproduced:
    true today; it fails with a topic that waits for `users.enable` only, which
    `tests/slices.nix` does not see, since it turns the users off too.
  - `testOnlyTheHomeSetsAHome`: the files that define `home-manager.users`
    (`options.home-manager.users.files`) and lie outside `modules/home/`: `[ ]`, on two
    machines: the example host, and one with the opposite of each of its choices (audio,
    Bluetooth and Wi-Fi `fast`, a battery, hibernation, a bulk disk). Reproduced: a slice
    that sets a home only with the audio on `fast`, or only with a battery, is seen on
    the second and not on the first. Not seen: a condition on the hardware, or on two
    choices the two hosts do not combine.
- Why it wins: on Transparent and Verifiable. It loses on Minimal: a fixture to keep.
- Rejected: the status quo loses on Verifiable. Also rejected: reading every option of a
  machine to find the files of the home, since one of `hardware.nvidia` stops the
  evaluation of vader (reproduced).
- Risks: a fixture that drifts from the real options; `flake:check` evaluates every host
  with the real ones.
- Confirmation: the three tests.

### 5. One tool in two roles: options of the home, with the second role

| Option | One configuration per tool (answer 2) | Layers | Present use |
| --- | --- | --- | --- |
| Options of the home, `monad.home.<topic>.enable` and what differs, set by each role | yes, as every slice (`roles.md`) | kept | with the second role |
| One slice per tool | yes | breaks "the person in one place" | none |
| Each role sets `home-manager.users` | no | a role sets only `monad.*` (`overview.md`) | none |
| The host lists its programs | no | the host chooses nothing in the home (`home.md`) | none |

- Chosen: options of the home, added when the server turns it on, not before.
- Why it wins: the way the project already works, with no file moved. It loses on nothing
  weighed.
- Risks: a topic the server cannot take whole; the rule of choice 2, a hope until then.
- Confirmation: none today.

## Conflicts

- Modular against Minimal: about 10 lines of wrapper per topic. Modular wins.
- Verifiable against Minimal: a fixture to keep. Verifiable wins.
- Explicit against Minimal: a line of import per topic. Explicit wins.
- Minimal against Transparent: fewer files against a place found with no choice. The owner
  chose fewer files.

## Pre-mortem

1. A topic took anything, and nobody found a program in it. Changed: a job, never a kind;
   "would win if" of choice 2 names the way out.
2. The server came, and topics had to be split by hand. Changed: the terminal and the
   screen never share a topic.
3. A program lost its data at a reboot. Changed: the topic keeps its state, and the rule
   for a single file. No test sees a state nobody declared: each program says in its own
   change what it keeps.

## Doors and blast radius

- Every choice is a two-way door. The increment adds tests, and reaches no machine.
- Blast radius: `test:unit`, on the PC and in CI. A wrong test fails there at once.

## Surface

None.

## Data and code

One home, the same on every machine that turns it on. When the server comes, what differs
is in the role, never in `host.nix`.

## Tests

| Test | Level | Where | Confirms |
| --- | --- | --- | --- |
| `testSetsNothingOfTheMachine` | unit | `test:unit`, the PC and CI | choices 1 and 4 |
| `testSetsNothingWhenOff` | unit | the same | choice 1 |
| `testOnlyTheHomeSetsAHome` | unit | the same | choice 4 |
| the derivation of vader, before and after | evaluation, by hand | the PC | G6 |

Each test is seen to fail once with the faults of choice 4. Nothing is left to CI only.

## Plan

The rules are already in `home.md`, `modules.md` and ADR 0012, written in this run on the
owner's answers.

1. **The tests of the line between the machine and the home.**
   - `modules/home/tests.nix`: the three tests of choice 4; `lib`, `machine` and
     `workstation` are already among the arguments of `tests/default.nix`.
   - `claude_docs/code/modules/home.md`: the row of `tests.nix` in "Files", and the open
     point on the missing tests deleted.
   - `claude_docs/code/tests.md`: the count of the nix-unit tests, read from the run.
   - Checks: the fast checks, the unit tests, and the derivation of vader.

## Rollout

Nothing reaches a machine. After the merge CI runs `test:unit`. The owner compares, before
and after, `nix eval .#nixosConfigurations.vader.config.system.build.toplevel.drvPath`
with both trees at the same commit state, since the commit is part of the system
(`system.configurationRevision`, `flake-modules.md`): through `path:`, where it is `null`.
A wrong test is undone by reverting the commit.

## To decide

1. One file per topic (recommended), one per program, or folders by area. Answer: "Un file
   per argomento (Recommended)". ADR 0012.
2. A folder for a topic with a file that is not a module (recommended), or decided with
   the first case. Answer: "Sì, solo in quel caso (Recommended)". ADR 0012.
3. The proposal of finding 2, for "Tests" of `.claude/skills/revisiona/checklist.md`: "A
   test that evaluates a configuration sees only the conditions its fixture meets: it runs
   on each value of the settings that gate what it checks, or names the ones it does not
   see." Answer: "Aggiungila (Recommended)"; written in this run. No case in
   `claude_docs/evals/`: there is no corpus yet, and the fault needs the tests of
   increment 1.

## Independent critique

- Level: normal, because the change is a two-way door that reaches the pipeline (three
  unit tests), changes no critical part of `claude_docs/overview.md`, and sets the rules
  of every later change of the home.
- Critic: `.claude/agents/critic.md`.
- Count: 10 findings, 12 rows once 3 and 7 are split: 9 accepted, 2 rejected, 1 to decide; 1 withdrawn after the rebuttal. Cost: 100954 tokens, 5 minutes.

### Brief

```text
You are the independent critic of a design written by the skill `/progetta`, in the repository at `/home/andreaaazo/Dev/monad/monados` (paths below are from there).

## The work

- The draft of the design, whole: `claude_docs/reports/designs/2026-12-18-structure-of-the-home.md` (its "Independent critique" is not written yet; its "To decide" is not answered yet).
- The code it is about: `modules/home/` (every file), and what it uses: `modules/persistence/options.nix`, `modules/persistence/home.nix`, `modules/audio/volumes.nix`, `modules/users/options.nix`, `roles/workstation.nix`, `tests/default.nix`, `tests/slices.nix`, `tests/host.nix`, `flake-modules/nixos-modules.nix`.

## The request, as the owner gave it

`/progetta la struttura di modules/home/ per molti programmi della persona (git, terminale, shell, editor, browser…), ognuno con le sue impostazioni e il suo stato da tenere: come organizzare file e cartelle perché resti scalabile e facile da cambiare quando i programmi saranno decine, e dove passa il confine tra gli slice della macchina e la home`

Before it, the owner had asked, word for word: "come faccio ad installare i pacchetti per utente? quindi quelli che installero come git, kitty ecc...? dove li mettero? dobbiamo avere una struttura scalabile e facile perche saranno tanti pacchetti ognuno con le sue impostazioni. Per workstation dico per use." and then "si un file per argomento ma poi diventa pieno di file quindi no ne scalabile no? [...] no per ora kitty era un esempio bisogna interrogarsi sulla struttura".

The owner's answers to the three questions the design asked are in its "Goals", word for word.

## The bar, read each whole before you judge

`CLAUDE.md`; `README.md` (the design characteristics); `claude_docs/principles.md`; `.claude/skills/revisiona/checklist.md`; `claude_docs/README.md` (above all "An argued choice" and "Reports"); `claude_docs/sources.md`; `claude_docs/critique.md`; the register `claude_docs/decisions/README.md` (no ADR of the area `modules/home` exists; 0001 and 0002 hold for `claude_docs`); the skill `.claude/skills/progetta/SKILL.md` (its "Report"); the docs `claude_docs/overview.md`, `claude_docs/code/modules.md`, `claude_docs/code/modules/home.md`, `claude_docs/code/modules/desktop.md`, `claude_docs/code/modules/users.md`, `claude_docs/code/modules/persistence.md`, `claude_docs/code/roles.md`, `claude_docs/code/tests.md`.

Pinned sources (from `flake.lock`): home-manager at `/nix/store/9rv70frj74yh3ykbvsjzjx3cai7ikav1-source` (rev `e101d9a9c6366e12006d2e540d8491b6396fe568`); nixpkgs at `/nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source` (rev `23bf3288d87fd6d46b0f2ef6e7050b770839f5d6`); flake-parts at `/nix/store/p1p1anj46zd0kmrpn4pa1l89qzxxs07n-source`. The machine has nix 2.34.3; an evaluation can be run read-only, for example `nix --extra-experimental-features 'nix-command flakes' eval --impure --json --expr '... builtins.getFlake "path:/home/andreaaazo/Dev/monad/monados" ...'`, which copies the tree to the store and writes nothing in it.

## The question

Find what is wrong. Each finding with evidence anyone can rerun. For a design: does it do what was asked, no less and no more? Judge it by the bar above: each choice argued as "An argued choice" says, each claim with its source at the pinned version, the tests it proposes (would each one fail when its rule is removed, does it compare with literals, would it break on an intended change), the rules it writes against the choices of the user marked "(the user decided)", and the report against the "Report" of the skill. Give each finding a gravity by the "Scale of gravity" of the checklist, and how sure it is.

By words: no `WebFetch`, no long test (no virtual machine, no build of a host), nothing written in the working tree.
```

### Reply

```text
- What I had: the draft design `claude_docs/reports/designs/2026-12-18-structure-of-the-home.md`, the code of `modules/home/` and the files it uses, the bar files the brief listed, and the pinned home-manager, nixpkgs and flake-parts sources. What I did not have: the author's verdict (the brief gave none), the transcript of the author's trials, and the owner's answer to "To decide". I wrote nothing in the working tree. Every trial ran in `/tmp/critic-home`, which I have deleted.
- Tools: Read, Bash, WebSearch, SubagentHandback. I did not use WebSearch.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **Choice 3 changes a layout the user decided, without asking, and nothing needs it today.** `claude_docs/code/modules.md` says a slice keeps "one file per topic ... (the user decided)". Choice 3 writes a new rule into that doc: a topic becomes the folder `modules/home/<topic>/`, with an ADR. The Plan says this ADR is "written in this run on the owner's answer", but "To decide" asks only question 1, so the owner is never asked about folders. No topic needs a folder today: the Non-goals say "No file moves", and the design adds no Lua file or image. That makes it a rule, plus an ADR, with no present use (principle 10). By the checklist's "Scale of gravity", breaking a decision of the user is blocking. | blocking | `claude_docs/code/modules.md` lines 51-54 ("(the user decided)"); design lines 107-121 (Non-goals), 210-224 (choice 3), 357-363 (Plan), 373-375 (To decide); `claude_docs/principles.md` 10 and 14 | verified | A record (ADR or "(the user decided)") where the owner already allows a topic to be a folder; or a topic today that needs a non-Nix file |
| 2 | **`testOnlyTheHomeSetsAHome` misses any leak behind a condition the example host does not take.** `.files` is built from `defsFinal`, which comes after `mkIf` is resolved. A machine slice that sets `home-manager.users` under another audio, Bluetooth or Wi-Fi mode, `battery = true`, a bulk disk, a second compositor or a second role never shows up, because `tests/host.nix` fixes all of these. So the test proves the rule for one setting of the workstation only. | important | `lib/modules.nix:1259` `files = catFiles res.defsFinal` (nixpkgs `23bf3288`). Trial: `evalModules` with `{ _file = "/modules/audio/leak.nix"; home-manager.users = lib.mkIf false { alice.b = 1; }; }` gives `.files` = `["/modules/home/git.nix"]`, so the leak is not listed | reproduced | A trial where `.files` lists a definition whose condition is false |
| 3 | **`testSetsNothingWhenOff`, as written, fails on today's code, and most of it repeats a test that already exists.** Under the freeform type `lazyAttrsOf (nullOr anything)` that the design borrows from `tests/slices.nix`, a definition whose condition is false keeps its name, with the value `null`. With the home off, the evaluation still has the names `assertions` and `home-manager`, so "no home-manager, no assertions" is false unless nulls are filtered out first, as `tests/slices.nix` does. The design marks test 1 as reproduced, but not this one. Separately, `tests/slices.nix` `testSetNothingWhenOff` already fails when anything outside `monad` is set with the switch off. So the only new check here is that `monad.persistence.users` is empty, and choice 1's Risks credits this new test with a catch that the existing one already makes. | important | Trial: slice alone, stubs declared as options, home off. Names: `["assertions","home-manager","monad","system","xdg"]`; values: `{"as":null,"hm":null,"pu":{}}`. `tests/slices.nix:447-452` | reproduced | The same evaluation with the home off returning no `home-manager` name |
| 4 | **The rule "the kind of the option" does not decide the case that will come up most often: a program declared by both NixOS and home-manager.** The pinned NixOS has `programs.{git,firefox,chromium,neovim,tmux,gnupg,zsh,fish,bash,direnv,starship,foot}`, and home-manager has each of them too. "Where the option is declared" gives two answers. Also, a login shell other than bash cannot live in one topic: NixOS asserts `programs.${shell}.enable` for `users.users.<name>.shell`, so the shell topic splits between a machine slice (which one, and through which option of its schema?) and the home. G4's claim that "anyone can tell" is not met, and the Pre-mortem does not name this case. | important | `ls nixos/modules/programs/` (nixpkgs `23bf3288`); `nixos/modules/config/users-groups.nix:1206-1212`; design lines 226-241 | verified | A sentence in the rule that picks a side when both declare the program, and names the slice that owns the login shell |
| 5 | **"Each with its state: holds" is false for state that is a single file.** `monad.persistence.users.<name>` declares only `directories`. A program whose state is one file in the home, such as `~/.bash_history` of the existing `shell.nix`, cannot be kept by "the file that installs it" (G3). It needs either moving the file into a kept directory (`programs.bash.historyFile`, home-manager `modules/programs/bash.nix:72`) or a new option in the persistence schema, which is a change outside the home. The design names neither. | important | `modules/persistence/options.nix:34-46`; design lines 57-58 and 97-98 | verified | A `files` option under `monad.persistence.users` in the schema |
| 6 | **The rules contradict the first topic the docs already plan.** Choice 1 fixes every topic's condition as `lib.mkIf (cfg.enable && users.enable)`, and choices 2 and 5 call "a topic that reads the desktop" a risk. But the keys of Hyprland (choice 4's own example, and the plan in `desktop.md`) must depend on `monad.desktop.compositor`, or they get written on a workstation running another compositor. `modules.md` allows a narrower condition; the rule written in the design leaves it out. In test 1, each new `monad.*` read also needs a new stub and changes the literal names under `monad`, so the first intended topic breaks the test until someone edits it by hand. | important | design lines 146-148, 235-237, 288-289; `claude_docs/code/modules/desktop.md` (the person's part, "the settings of Hyprland"); `claude_docs/code/modules.md` lines 77-80 | inferred | A rule that names how a topic gates on a machine choice, plus the stub it adds to test 1 |
| 7 | **The evidence for "osConfig cannot be made an error" cites the wrong argument.** `modules/misc/fontconfig.nix:186-192` reads `nixosConfig`, which is a different argument from `osConfig`. `osConfig` could even be overridden: `specialArgs = {... osConfig = config;} // cfg.extraSpecialArgs`. The real reason the override cannot be used is that home-manager's own modules read `osConfig` (`modules/misc/xdg/portal.nix:142-144`, `modules/misc/nix/default.nix`). The line numbers are also off by one: `class` is at `nixos/common.nix:26`, `osConfig` at `:29`. The conclusion still holds. | minor | home-manager `e101d9a9`, `nixos/common.nix:24-33`; `grep -rn osConfig modules` | verified | — |
| 8 | **Choice 3 rests on the wrong principle and gives two criteria.** It cites principle 12, "data apart from code", but that principle is about what differs between deployments, and a Lua file is not deployment data. Its title says "more than one file", while its table says "a file that is not a module, or parts removed alone". A topic made of several modules works against one file per topic. | minor | `claude_docs/principles.md` 12; design lines 209-218 | verified | — |
| 9 | **The rules use Docker as an example after the owner said not to.** Choice 4 uses "the owner's example of Docker", and the Plan copies the rules of choices 1 to 5 into `home.md`. The owner said: "Ma era un esempio per farti capire non mettere docker." | minor | design lines 76-78, 237-238, 355 | inferred (whether the owner meant the code only) | The owner reading "non mettere docker" as the code only |
| 10 | **Two smaller problems in test 1.** The design says it stubs `monad.persistence.users` as an option the home "reads", but the home sets it and never reads it. And under the freeform type, a topic written as the function module choice 1 prescribes cannot merge with the others: forcing `home-manager.users.alice` fails with "conflicting option types". Test 1 passes only because it reads `attrNames` and nothing more. A later test that looks inside `home-manager` in that evaluation will fail. | minor | Trial: added `home/editor.nix` with `home-manager.users.${users.name} = { config, ... }: { ... }`; forcing it gives "The option `home-manager.users.alice' has conflicting option types in ... editor.nix and ... shell.nix ..."; names are unchanged | reproduced | — |

- **Runner-up, one file per program, at its strongest:**
  - The design's own evidence argues for it. home-manager keeps 409 flat `.nix` files in `modules/programs/`, one per program, and that has not stopped anyone from reading the folder, which answers the owner's worry about the number of files better than 15 to 25 topics do.
  - It needs no judgment: one file maps to one `programs.<name>` and its docs.
  - Findings 4 and 5 get simpler. Each file says exactly which state its program keeps, and which half it puts in a machine slice.
  - The split between terminal and screen that a second role needs falls out for free, with no rule to enforce it.
  - What it costs: it goes against "named after the topic, not the program" (the user decided), which is why it belongs in "To decide", where the design put it.
- **Right as it is (points I tried to break and could not):**
  - The report has the sections of the Report of `/progetta`, in order. Leaving out "Independent design" is correct at the normal level.
  - Level normal follows from its rule: a two-way door that reaches the pipeline, with no one-way door.
  - Discovery by `readDir` is rejected on principle 6, rightly, because every topic is on. home-manager does use `readDir`, verified at `modules/modules.nix:88-99`.
  - The counts hold: 409 `.nix` files and 29 folders in `modules/programs`.
  - `users-groups.nix:432` is `users.users.<name>.packages`.
  - The flake-parts rev `63bf28d1` matches `flake.lock`. `extras/modules.nix:32` is `flake.modules`.
  - Test 1's top-level names are exactly as claimed: `["assertions","home-manager","monad","system","xdg"]`, and under `monad`: `home`, `persistence`, `users`.
  - Keeping topics as NixOS modules matches `audio/volumes.nix` and every slice. A role setting `monad.home.*` follows `roles.md`.
  - Leaving choice 5 unbuilt until a second role exists respects principle 10.
  - G6, checked by the vader `drvPath` before and after, is a sound check for a change made only of tests and docs.
```

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | To decide: "To decide" 2 | `modules.md`, "one file per topic" (the user decided); the request asks for "file e cartelle", so the rule has its use, but the choice is the owner's, who said yes | held: `claude_docs/principles.md`, principle 14, "let the user decide" |
| 2 | Accepted: the test runs on two opposite hosts, and its blind spots are named | rerun: a file under `mkIf` on the audio `fast`, or on the battery, is not listed on the example host, and is on the opposite one | bar: the line of "To decide" 3, written on the yes of the user |
| 3a | Accepted: the `null` of a false condition is left out | rerun: with the home off the names are `assertions`, `home-manager`, `monad`, `system`, `xdg`; none is left without the fixture and the nulls | held: `.claude/skills/progetta/SKILL.md`, "Each claim says how sure it is" |
| 3b | Rejected: the test does not repeat `tests/slices.nix` | a topic that waits for `users.enable` only gives `{}` in the evaluation of `tests/slices.nix`, and `["home-manager"]` in the new one | |
| 4 | Accepted: home-manager first, and the users slice for a login shell | `programs.git`, `firefox` and `zsh` are in both; `users-groups.nix:1206` | work: the rule was tried on Hyprland only, where each half has its own option |
| 5 | Accepted: the rule for a single file, and a non-goal | `modules/persistence/options.nix`, `users` has `directories` only; `bash.nix:72` | work: the state was read from its example, a directory |
| 6 | Accepted: the narrower condition, and a fixture that grows without changing what is expected | `modules.md`, "or of the switch and a narrower condition" | held: `claude_docs/code/modules.md` |
| 7a | Accepted: the evidence is now `modules/misc/nix/default.nix:370` | `grep -n osConfig` of that file | |
| 7b | Rejected: the line numbers were right | `grep -n` of `nixos/common.nix`: `27: class = "homeManager";`, `30: osConfig = config;` | |
| 8 | Accepted: one criterion, a file that is not a module, and no principle 12 | principle 12 speaks of deployments | |
| 9 | Accepted: the example is only in the owner's answer, and in no doc | answer 2 | |
| 10 | Accepted: "reads or sets", and the tests compare names only | rerun: with a function module added, the names are unchanged | |

### Rebuttal

Sent to the critic, on 3b:

```text
Rebuttal on one half of your finding 3; every other blocking or important finding is accepted or goes to the owner.

Accepted (3a): the test as written fails on today's code, since the freeform type keeps the names with the value `null`. The nulls are now filtered out first.

Rejected (3b): "`tests/slices.nix` `testSetNothingWhenOff` already fails when anything outside `monad` is set with the switch off. So the only new check here is that `monad.persistence.users` is empty, and choice 1's Risks credits this new test with a catch that the existing one already makes."

Counter-evidence: `tests/slices.nix` evaluates with every slice off, so `monad.users.enable` is false too. A topic that forgets the switch of the home and waits only for `users.enable`, the fault that Risks names, sets nothing there. Rerun:

nix --extra-experimental-features 'nix-command flakes' eval --impure --json --expr '
let
  f = builtins.getFlake "path:/home/andreaaazo/Dev/monad/monados";
  lib = f.inputs.nixpkgs.lib;
  inherit (lib.types) anything lazyAttrsOf nullOr;
  slices = extra: lib.filterAttrs (_: v: v != null) (removeAttrs (lib.evalModules { modules = [ "${f}/modules" { _module.freeformType = lazyAttrsOf (nullOr anything); } extra ]; }).config [ "monad" ]);
in slices ({ config, lib, ... }: { config = lib.mkIf config.monad.users.enable { home-manager.users.alice.x = 1; }; })'

Output: `{}`, so the existing test stays green. The slice alone, with the home off, `monad.users.enable = true` and the same topic added, gives `["home-manager"]` once the nulls are filtered, so the new test fails on it.

Withdraw 3b, or keep it with new evidence. Answer in a few lines: no new finding, no `WebFetch`, nothing written in the working tree.
```

Its answer:

```text
**3b: withdrawn.** I reran your evidence, and it holds.

- `tests/slices.nix` shape (every slice off), with a topic that waits only for `monad.users.enable`: `{}`, so the existing test stays green.
- The home slice alone, home off, `monad.users.enable = true`, same topic, nulls filtered: `["home-manager"]`, so the new test fails on it, as it should.
- Control, same evaluation without the faulty topic: `[]`, so the new test with the nulls filtered passes on today's code.

My mistake was to treat "the switch off" as one state. `tests/slices.nix` also turns the users slice off, which hides a topic that forgets only the switch of the home. It catches only a topic with no condition at all (also rerun: it reports `home-manager`). The Risks of choice 1 therefore credit the new test correctly, and it is not a repeat.

3a stands as you accepted it. I ran this with nix 2.34.3 and wrote nothing in the working tree; the one scratch file in `/tmp` is deleted.
```

## Sources

Read on 2026-12-18, in the store paths that `nix flake archive --json --dry-run path:.`
gives, with nix 2.34.3.

- home-manager `e101d9a9c6366e12006d2e540d8491b6396fe568`: `modules/modules.nix:88-99`;
  `modules/programs/` (409 files and 29 folders, with `find`); `modules/programs/kitty.nix:121`
  (`settings`); `modules/programs/bash.nix:72`; `modules/misc/nix/default.nix:370`;
  `modules/services/window-managers/hyprland/default.nix:54`; `nixos/common.nix:25-34,144`.
- nixpkgs `23bf3288d87fd6d46b0f2ef6e7050b770839f5d6`: `lib/modules.nix:1259`;
  `nixos/modules/programs/`; `nixos/modules/config/users-groups.nix:432,1206`.
- flake-parts `63bf28d1422cb81de4e64a29cb4c7b92ca5d97fc`: `extras/modules.nix:32`.
- The trials: `nix eval --impure` on `builtins.getFlake "path:<monados>"`, with nothing
  written in the working tree. The six machines of the last one took about a second.
- The docs: `claude_docs/overview.md`, and in `claude_docs/code/`: `modules.md`, `roles.md`,
  `tests.md`, `flake-modules.md`, and `home.md`, `desktop.md`, `users.md`,
  `persistence.md` of `modules/`.
- Not verified: the time the three tests add to `test:unit`, to measure in `/implementa`;
  and what the community does outside the pinned stack, which was not read.
