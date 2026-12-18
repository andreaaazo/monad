<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of changes-3, 2026-12-18

- Skill: /implementa
- Commit: `5f34b26d69371d4d316de1d7eedfe91e966cb1eb`, with the changes not yet committed
  of the reviews below. Not part of this change, from another session: ADRs 0004 to 0008
  and 0010 and their lines in the register, `graphics.md`, `power.md`, `tests.md`,
  `flake-modules.md`, `flake-modules/vm-tests.nix`, `staff-pianifica`, `reports/plans/`,
  and `modules/power/vm-test/`, untracked.

## Agreed

- The report: `claude_docs/reports/reviews/2026-12-18-changes-3.md`, findings 1, 2, 4, 5,
  6, 7 and 8, with the fixes it chose. Finding 3 was fixed in that review. One review, so
  one run.
- Level: full. `installer/` is a critical part (`claude_docs/overview.md`), and the
  critical parts set the full level of `claude_docs/critique.md`. `/revisiona` attacks
  the diff next.
- The user, at the start of this run: "I critici sempre con effort medio". Recorded in
  "Subagents" of `claude_docs/critique.md`: "A critic runs at medium effort (the user
  decided)". The mutation trial is no critic: it ran at its usual effort.

## Points

Every point is a two-way door: the installer reaches only the next installation from a
new ISO, and a revert gives the code before back.

1. Done, finding 1.
   - Code: `prepare.go:39` and `:114-116`: `evaluate` refuses a plan whose `LogFolder`
     or `LogParents` is 0 with `errNoLogMode`, "read the evaluation: it gives no mode for
     the folders of the log", at "check the host", before the erase.
   - `TestInstallStopsWhenThePlanGivesNoMode` (`installation_test.go:250`), one subtest
     for each key, which it removes from the answer of `nix eval` (helper `without`,
     `:428`). It failed before the code: both subtests, `:262: Install() did not stop at
     the host: <nil>`. In scratch copies, it fails with no check (both), with only
     `LogFolder` checked (`logParents`), and with only `LogParents` checked (`logFolder`).
2. Done, finding 2.
   - Schema: `plan.nix:10-29`. The plan throws, at "check the host", when no entry is
     `/var/log`, when an entry lies inside `/var/log`, and when the entries inside `/var`
     do not share one `defaultPerms.mode`. In every configuration it accepts, its two
     modes are those impermanence applies, whatever the order of its entries.
   - Tests (`tests.nix`): the fixture is now `entry` and `persisting` (`:13-21`).
     - `testReadsTheModesOfTheEntryOfTheLog` (`:85`): both entries share 0711, the entry
       of `/var/lib/nixos` has the mode 0700; 488 and 457.
     - `testRefusesTwoModesForTheParentOfTheLog` (`:140`) fails when the check of the
       shared mode is left out.
     - `testLooksOnlyInsideTheFolderOfTheLogAndItsParent` (`:102`), at the edge of the
       rule: `/variable` with other parents, and `/var/logs`, are accepted. It alone
       fails when `inside` matches a prefix without the `/`.
   - Docs: `installer.md`, `claude_docs/code/modules/persistence.md`, and ADR 0009: its
     decision, its risks, its confirmation, its critique and "Revisit when".
3. Done, finding 4: ADR 0009, a row of "Rejected" for the mode owned by
   `monad.persistence`. It loses on driver 2, since the parents keep the internal
   `defaultPerms` of impermanence, unless the slice sets an internal option.
4. Done, finding 5: `testRefusesAConfigurationThatKeepsNoLog` (`tests.nix:120`) checks the
   message "The installer needs /var/log among the folders kept under /persist". It fails
   when the first branch of `logEntry` is left out.
   - `testRefusesAFolderKeptInsideTheLog` (`:128`) fails when the second branch is left
     out.
5. Done, finding 6: one binding, `logDirectory` (`plan.nix:10`), for the filter, the log
   and the message of `octal`. `logParent` is its `dirOf`, the one folder `keepLog` makes
   above it.
6. Done, finding 7: `TestInstallLeavesThePasswordAndTheRepository` reads both folders
   (`installation_test.go:213-217`) through the helper `modeOf` (`:357`), which calls
   `t.Fatal` on an error. It fails when `keepLog` sets the mode of an existing
   `/persist/var`: `:215: /persist/var has mode -rwxrwxr-x`.
   - `TestInstallMakesTheFoldersOfTheLogWithTheModesOfThePlan` uses the helper too.
   - Both helpers keep cyclop and gocognit under their limits.
7. Done, finding 8: `installer.md` says that `os.Mkdir` and `os.Chmod` map, besides
   `Perm()`, only the setuid, setgid and sticky flags of Go, so the bit of Unix would be
   lost.

## Mutation trial

By a general-purpose subagent, on the final diff: 6 mutants, all killed, none to rerun.

| # | Mutant | Result |
| --- | --- | --- |
| M1 | `plan.nix:33`, `[0-7]?` for `0?` | killed: `testRefusesASpecialBitThatGoWouldDrop` |
| M2 | `plan.nix:26`, the shared mode checked inside `/var/log` | killed: `testRefusesTwoModesForTheParentOfTheLog` |
| M3 | `plan.nix:49`, `logParents` from `mode` | killed: two tests on the value, and the special bit |
| M4 | `plan.nix:21-22`, the refusal of an entry inside `/var/log` left out | killed: `testRefusesAFolderKeptInsideTheLog` |
| M5 | `prepare.go:114`, `&&` for `\|\|` | killed: both subtests of `TestInstallStopsWhenThePlanGivesNoMode` |
| M6 | `prepare.go:114`, `LogParents` not checked | killed: its subtest `logParents` |

## Surface

None. On every host of the flake, `vader` alone today, the plan gives 493 and 493
(0755), evaluated as the installer does, and no refusal applies. The new refusals and
the check of the modes only stop an installation before the erase.

## Rollout

- The installer reaches its users only inside an ISO. monadOS tests each commit merged
  into `main`, `test:iso` among the tests. monadOS Release publishes the last commit green
  in CI and in monadOS (`claude_docs/topics/release.md`, "monadOS Release").
- It takes effect at the next installation from that ISO; machines already installed are
  untouched.
- After the merge, the owner checks the job ISO of monadOS on the merge commit: `install`
  waits for "Done" (`installer/vm-test/steps.py:151-153`), `check` expects the log
  `root 600` (`:56`, `:180`). The host it installs, `trial`, is made with the role
  workstation, so its entries are those of `vader` (inferred). Then #79, rebased by
  Renovate, must pass Checks whole.
- The signal to roll back: the job ISO red at "check the host" or at "keep the log".
  `stable` does not move to that commit. Revert it, and ADR 0009 is revisited.

## Checks

- The fast checks, `task --dir .. check`: exit 201, only at `monados:flake:check`, on the
  untracked `modules/power/vm-test/machines.nix` of the other session; every other check
  passed, "0 issues." for both Go modules. On a scratch clone with this change alone,
  `scripts/flake/check`: "all checks passed!".
- The unit tests, `task --dir .. test:unit`: exit 0. The Go tests `ok`, 20 tests of the
  benchmarks OK, nix-unit 103/103.
- Out of `task`: golangci-lint 2.15.0 and 2.16.0: "0 issues.", no format diff;
  `go mod tidy -diff` empty; nixfmt 1.5.0 with the rules of the checks: no diff.
- What only CI can show: `test:iso` after the merge, and the Checks of #79.

## Verified

- On 2026-12-18, at the pins of `flake.lock`: the order of `allDirs` and the `--mode` of
  a missing folder (`nixos.nix:416-454`, `create-directories.bash:49-52` of impermanence
  `fa627f4c8b8e`); `defaultPerms` internal and shared by every entry given as a path
  (`submodule-options.nix:174,222`); `syscallMode` (`os/file_posix.go:61-74`, Go 1.27.4).
- The refusals hold whatever order the userborn fix keeps: they ask only that the modes
  impermanence could pick are one.
- Not verified: the merged forms of #223 and #334; that `trial` keeps the entries of
  `vader` (`test:iso` tells).

## Way back

Revert the commit: the next ISO is the implementation before, which accepted a plan with
no mode and gave the parent the `defaultPerms` of `/var/log`, the same value on every
host today. Nothing on a machine changes.

## Independent critique

- Level: full, because `installer/` is a critical part (`claude_docs/overview.md`). At
  the full level the critics of `/revisiona` attack the diff: no critic ran here.
- Critic: none in this run. The mutation trial: one general-purpose subagent.
- Count M: 6 mutants, 6 killed, 0 survived: 0 accepted, 0 rejected, 0 to decide; 0
  withdrawn after the rebuttal. Cost: 64600 tokens, 4 minutes.
- Trials: the author's own, before the trial, on scratch copies, as "Points" says.

### Brief

```text
You run a mutation trial on an uncommitted change of the repository at /home/andreaaazo/Dev/monad (the monorepo; the project is its folder `monados/`). Read first, only the lines you need: `/home/andreaaazo/Dev/monad/monados/CLAUDE.md`, the section "Subagents" of `/home/andreaaazo/Dev/monad/monados/claude_docs/critique.md`, and "Unit tests" of `/home/andreaaazo/Dev/monad/monados/claude_docs/code/tests.md`.

The change (see it with `git -C /home/andreaaazo/Dev/monad diff -- monados/installer`):
- `monados/installer/program/internal/installation/nix/plan.nix`: the plan gives `logFolder` and `logParents`, the `mode` and the `defaultPerms.mode` of the entry of `/var/log` in `environment.persistence.${root}.directories`, as numbers. It throws when no entry is `/var/log`, when an entry lies inside `/var/log`, when the entries inside `/var` do not share one `defaultPerms.mode`, and when a mode is not three octal digits.
- `monados/installer/program/internal/installation/prepare.go`: `evaluate` refuses a plan whose `LogFolder` or `LogParents` is 0.
- `monados/installer/program/internal/installation/install.go`: `keepLog` creates the parent of the folder of the log with `LogParents` and the folder with `LogFolder`, through `makeFolder`.
- The tests: `installation_test.go` (Go) and `monados/installer/program/tests.nix` (nix-unit).

Your task: make five or six small faults (a value changed, a condition inverted, an element left out), one at a time: three or four in `plan.nix`, and two in `evaluate` of `prepare.go`. Run the unit tests on each, and report for each mutant the test that failed, or "survived". Never mutate a test file.

Rules, by words:
- Work only in your own scratch folder `/tmp/claude-1000/s/321747731697/scratchpad/mutation4/`. Never write anything in `/home/andreaaazo/Dev/monad`. No git worktree. No WebFetch. No long test (nothing of `task test`, `task bench`, no virtual machine).
- For a mutant of `prepare.go`, the Go suite: `mkdir -p /tmp/claude-1000/s/321747731697/scratchpad/mutation4 && cp -r /home/andreaaazo/Dev/monad/monados/installer/program /tmp/claude-1000/s/321747731697/scratchpad/mutation4/program`, then in that copy `umask 022 && PATH=/home/andreaaazo/.local/share/mise/installs/go/1.27.4/bin:$PATH GOTOOLCHAIN=local GOCACHE=/tmp/claude-1000/s/321747731697/scratchpad/mutation4/gocache go test -count=1 ./...`. Run it once with no mutant first: it must pass, or stop and report that. Restore the file between mutants.
- For a mutant of `plan.nix`, and for a Go mutant that survives `go test`, nix-unit on a clone: `git clone --quiet /home/andreaaazo/Dev/monad /tmp/claude-1000/s/321747731697/scratchpad/mutation4/repo`, then `git -C /home/andreaaazo/Dev/monad diff -- monados/installer | git -C /tmp/claude-1000/s/321747731697/scratchpad/mutation4/repo apply`, apply the mutant in the clone, and run `timeout 300 /nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake "git+file:///tmp/claude-1000/s/321747731697/scratchpad/mutation4/repo?dir=monados&shallow=1#lib.tests"` (nix-unit pinned by the lock; it reads tracked files with their uncommitted edits). Run it once with no mutant first: it must report 103/103. For a Go survivor, run instead `timeout 300 /tmp/claude-1000/s/321747731697/scratchpad/mutation4/repo/monados/scripts/test/unit` once (do not run `mise trust`). Restore the file between mutants.

Report, as plain text: for each mutant, its file and line, the exact edit (before and after), the command you ran, and the result: the name of the test that failed with its message, or "survived". Then the baseline results. Give the commands so anyone can rerun them. Do not judge whether a survivor matters; only report.
```

### Reply

```text
Mutation trial M on the uncommitted installer change: I ran 6 mutants (4 in plan.nix, 2 in evaluate of prepare.go). The tests killed all 6 and none survived. I wrote nothing in /home/andreaaazo/Dev/monad. After the trial the mutated files match the originals again, and so do the working-tree files. I did not mutate any test file, and ran no long test or virtual machine.

Setup (scratch folder S=/tmp/claude-1000/s/321747731697/scratchpad/mutation4):
  mkdir -p $S && cp -r /home/andreaaazo/Dev/monad/monados/installer/program $S/program
  git clone --quiet /home/andreaaazo/Dev/monad $S/repo
  git -C /home/andreaaazo/Dev/monad diff -- monados/installer | git -C $S/repo apply

Command A, nix-unit, for the plan.nix mutants (the file mutated is $S/repo/monados/installer/program/internal/installation/nix/plan.nix):
  timeout 300 /nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake "git+file://$S/repo?dir=monados&shallow=1#lib.tests"

Command B, Go, for the prepare.go mutants (the file mutated is $S/program/internal/installation/prepare.go):
  cd $S/program && umask 022 && PATH=/home/andreaaazo/.local/share/mise/installs/go/1.27.4/bin:$PATH GOTOOLCHAIN=local GOCACHE=$S/gocache go test -count=1 ./...

Helper scripts:
- $S/nixmut.sh '<old>' '<new>' and $S/gomut.sh '<old>' '<new>' restore the file from its backup, replace one exact string (asserting it occurs once), print the diff, run command A or B, then restore the file again.
- The backups are $S/plan.nix.orig and $S/prepare.go.orig.

BASELINE (no mutant)
- Command B: every package ok (cmd/installer, internal/command, internal/installation, internal/interview, internal/machine, internal/terminal; internal/schema has no test files).
- Command A: "103/103 successful".

MUTANTS

M1. plan.nix line 33. Regex now accepts a leading special-bit digit.
  Before: if builtins.match "0?[0-7]{3}" mode == null then
  After:  if builtins.match "[0-7]?[0-7]{3}" mode == null then
  Command: A. Result: killed, 102/103.
  - installer.testRefusesASpecialBitThatGoWouldDrop: "Expected error, but no error was caught"

M2. plan.nix line 26. The defaultPerms check filters on the wrong folder.
  Before: ) (builtins.filter (inside logParent) kept)
  After:  ) (builtins.filter (inside logDirectory) kept)
  Command: A. Result: killed, 102/103.
  - installer.testRefusesTwoModesForTheParentOfTheLog: "Expected error, but no error was caught"

M3. plan.nix line 49. logParents reads the mode of the folder instead of defaultPerms.mode.
  Before: logParents = octal logEntry.defaultPerms.mode;
  After:  logParents = octal logEntry.mode;
  Command: A. Result: killed, 100/103.
  - installer.testReadsTheModesOfTheEntryOfTheLog: got { logFolder = 488; logParents = 488; }, expected logParents = 457
  - installer.testLooksOnlyInsideTheFolderOfTheLogAndItsParent: same diff, logParents 488 instead of 457
  - installer.testRefusesASpecialBitThatGoWouldDrop: "Expected error, but no error was caught"
  Fact, no judgment: installer.testGivesTheModesThatImpermanenceGivesTheFolderOfTheLog passed under this mutant.

M4. plan.nix lines 21-22 removed (element left out: the refusal of a folder kept inside /var/log).
  Removed:
    else if builtins.any (inside logDirectory) kept then
      throw "The installer needs no folder kept inside ${logDirectory}: impermanence would make ${logDirectory} with the mode of that folder."
  Command: A. Result: killed, 102/103.
  - installer.testRefusesAFolderKeptInsideTheLog: "Expected error, but no error was caught"

M5. prepare.go line 114, in evaluate. Condition changed from or to and.
  Before: if todo.plan.LogFolder == 0 || todo.plan.LogParents == 0 {
  After:  if todo.plan.LogFolder == 0 && todo.plan.LogParents == 0 {
  Command: B. Result: killed, FAIL in internal/installation.
  - TestInstallStopsWhenThePlanGivesNoMode/logParents: installation_test.go:262: "Install() did not stop at the host: <nil>"
  - TestInstallStopsWhenThePlanGivesNoMode/logFolder: installation_test.go:262: "Install() did not stop at the host: <nil>"

M6. prepare.go line 114, in evaluate. The LogParents check is left out.
  Before: if todo.plan.LogFolder == 0 || todo.plan.LogParents == 0 {
  After:  if todo.plan.LogFolder == 0 {
  Command: B. Result: killed, FAIL in internal/installation.
  - TestInstallStopsWhenThePlanGivesNoMode/logParents: installation_test.go:262: "Install() did not stop at the host: <nil>"

No Go mutant survived go test, so I did not run scripts/test/unit.
```

### Verdicts

None: no mutant survived.

### Rebuttal

None sent: no survivor.

## Sources

- The working tree at `5f34b26` with the changes above; `git diff`, 2026-12-18.
- `claude_docs/reports/reviews/2026-12-18-changes-3.md` and its sources, with `flake.lock`
  unchanged since: impermanence `fa627f4c8b8e`
  (`/nix/store/jd2n2pswc0d2b69w2i2lcjgvwmfsqrd0-source`).
- `claude_docs/principles.md`, `.claude/skills/revisiona/checklist.md`,
  `claude_docs/critique.md`, `claude_docs/code/installer.md`,
  `claude_docs/code/modules/persistence.md`, `claude_docs/topics/release.md`; ADR 0009.
- `installer/vm-test/steps.py:20,56,151-153,180`; `os/file_posix.go` of Go 1.27.4.
- Tools: Task 3.55.0 (the root `Taskfile.yml`), Go 1.27.4 by mise, golangci-lint 2.15.0
  by mise and 2.16.0 from its release, nixfmt 1.5.0 by mise, nix-unit 2.35.1 of the
  pinned nixpkgs, Nix 2.34.3.

Not verified: the merged forms of #223 and #334, and that `trial` keeps the entries of
`vader`; CI and the update of the lock tell.
