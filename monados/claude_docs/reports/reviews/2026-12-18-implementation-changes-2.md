<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of changes-2, 2026-12-18

- Skill: /implementa
- Commit: `5f34b26d69371d4d316de1d7eedfe91e966cb1eb`, with the changes not yet committed
  of the reviews below. Not part of this change, written by another session: ADRs 0004
  to 0008, their lines in `claude_docs/decisions/README.md`,
  `claude_docs/code/modules/graphics.md` and `claude_docs/code/modules/power.md`.

## Agreed

- The report: `claude_docs/reports/reviews/2026-12-18-changes-2.md`, findings 1, 2, 3, 5,
  6 and 7, with the fix the user chose there, F (ADR 0009). They are the findings of one
  review, so one run. Finding 4 was fixed in that review; finding 8 is for `/consegna`.
- Level: full. `installer/` is a critical part (`claude_docs/overview.md`), and the
  critical parts set the full level of `claude_docs/critique.md`. `/revisiona` attacks
  the diff next.

## Points

1. Done, findings 1 and 2. Door: two-way: it changes only what the next ISO does on a new
   machine, and a revert gives E back.
   - Schema first: `nix/plan.nix:9-33` gives `logFolder` and `logParents`, the `mode` and
     the `defaultPerms.mode` of the entry of `/var/log` in `environment.persistence`, as
     numbers; `prepare.go:52-53` reads them as `fs.FileMode`.
   - Code: `install.go:220-249`. `keepLog` makes `/persist/var` with `LogParents`, then
     `/persist/var/log` with `LogFolder`, through `makeFolder`: `os.Mkdir`, then
     `os.Chmod` past the umask, and nothing when the folder exists.
   - `TestInstallMakesTheFoldersOfTheLogWithTheModesOfThePlan`
     (`installation_test.go:230`), with 0o775 and 0o770 in the plan. It failed before the
     code: `:237: keep the log: open .../installer.log: no such file or directory`. In a
     scratch copy it fails with the `os.MkdirAll` of `main`
     (`:248: /persist/var/log has mode drwxr-xr-x`), and without the `chmod`
     (`/persist/var/log has mode drwxr-x---`).
   - `TestInstallLeavesThePasswordAndTheRepository` reads that an existing folder keeps
     its mode (`:213`). It fails when `makeFolder` sets the mode of an existing folder:
     `:215: the folder of the log has mode drwxrwx---, <nil>`.
   - `TestInstallStopsWhenTheLogHasNoFolder` is gone: with F a missing folder is made.
   - `testGivesTheModesThatImpermanenceGivesTheFolderOfTheLog` (`tests.nix:76`) compares
     the plan of the machine of the tests with its entry of `/var/log`, read as octal by
     `fromTOML`. With `plan.nix` of `main` it fails: "attribute 'logFolder' missing";
     with `logFolder = 448` fixed, it fails on the value.
   - `testReadsTheModesOfTheEntryOfTheLog` (`:91`), with 0750 and 0711 on that entry and
     0700 on another: it fails with the two fields swapped, and with the entry inverted.
2. Done, finding 3. Door: two-way.
   - The plan is evaluated at "check the host", before the erase: a renamed option stops
     the installer there. So does a mode that is not three octal digits, symbolic or
     with a special bit. `os.Mkdir` and `os.Chmod` keep only `Perm()` (`syscallMode` of
     Go 1.27.4), so `plan.nix:15-24` throws rather than lose a bit silently: found while
     reading the diff against the checklist, within this finding.
   - `testRefusesAModeThatIsNotOctal` (`:99`), "0789": it fails with `[0-9]` in the
     match, and with no match at all.
   - `testRefusesASpecialBitThatGoWouldDrop` (`:107`), "1755": it fails with the match
     `[0-7]{3,4}` that came first.
   - The message of a failure after "install the system" does not say the system is
     installed: an open point of `claude_docs/code/installer.md`, with its reason.
3. Done, finding 5: `installer.md` says that "0755" is the default of impermanence, since
   the slice passes paths only.
4. Done, finding 6: the fake still makes the folder at 0o700. `installer.md` says why:
   gosec v2.30.0 refuses 0o755 in a test, and the test reads that an existing folder is
   left alone.
5. Done, finding 7: `claude_docs/code/modules/persistence.md` names the installer as the
   reader of the entry of `/var/log`, and says that the slice is the only module that
   sets impermanence, no longer its only user.
6. Docs: `installer.md` rewritten for F, with the PR heads below. The open point of the
   activation in the chroot becomes the one of the first boot after the userborn fix.
   `claude_docs/topics/ci/renovate.md` names F and ADR 0009. ADR 0009, new in this
   change: its risks name `keepLog` instead of `os.MkdirAll`, the proof of an existing
   folder, and the refusal of a mode.

## Mutation trial

By a general-purpose subagent, on the match `[0-7]{3,4}` that came first. Rerun by the
author: G4 with golangci-lint; N1 again, and N5 and N6, on the final match `0?[0-7]{3}`.

| # | Mutant | Result |
| --- | --- | --- |
| G1 | `install.go:228`, the parent made with `LogFolder` | killed: `:248: /persist/var has mode drwxrwx---` |
| G2 | `install.go:248`, no `os.Chmod` | killed: `/persist/var has mode drwxr-xr-x`, `/persist/var/log has mode drwxr-x---` |
| G3 | `install.go:242`, `os.Chmod` of an existing folder | killed: `:215: the folder of the log has mode drwxrwx---, <nil>` |
| G4 | `install.go:241`, every error taken as "exists" | survived `go test` and `scripts/test/unit`; rerun by the author: nilerr and govet with golangci-lint 2.16.0 |
| N1 | `plan.nix:12`, `!=` for `==` | killed: `testReadsTheModesOfTheEntryOfTheLog`, 448 for 488 and 457; again on the final match |
| N2 | `plan.nix:17`, `[0-9]` in the first match | survived, 98/98; fixed by the test of "0789" |
| N5 | the final match with `[0-9]` | killed by `testRefusesAModeThatIsNotOctal` |
| N6 | the final match back to `[0-7]{3,4}` | killed by `testRefusesASpecialBitThatGoWouldDrop` |

## Surface

None. On a real installation `/persist/var` and `/persist/var/log` are 0755 before and
after: made today by the activation in the chroot, left alone by "keep the log"; made by
the installer, at the modes of the plan, when missing. The log stays `root 600`. The two
new values of the plan come from the configuration of the repo, checked in Nix.

## Rollout

- The installer reaches its users only inside an ISO. monadOS tests each commit merged
  into `main`, `test:iso` among the tests. monadOS Release publishes the last commit green
  in CI and in monadOS, on Sunday at 20:17 and Monday at 08:17, Europe/Zurich
  (`claude_docs/topics/release.md`, "monadOS Release").
- It takes effect at the next installation from that ISO. Machines already installed are
  untouched: `nh os switch` does not run the installer (`claude_docs/code/installer.md`).
- After the merge, the owner checks the run of monadOS on the merge commit. In the job
  ISO, `install` waits for "Done" (`installer/vm-test/steps.py:151-153`). `check` then
  expects the log `root 600` (`:56`, `:180`). Then #79, rebased by Renovate, must pass
  Checks whole.
- The signal to roll back: the job ISO red at "keep the log", or `check` red on the log.
  `stable` does not move to that commit (`claude_docs/topics/release.md`). Revert it,
  and ADR 0009 is revisited.

## Checks

- The fast checks, `task --dir .. check`: exit 0, "all checks passed!", "0 issues." for
  both Go modules with golangci-lint 2.15.0. A first run failed on the format of
  `plan.nix` and `tests.nix`; nixfmt 1.5.0 with the rules of `tools/checks/scripts/nix/fmt`
  fixed them.
- The unit tests, `task --dir .. test:unit`: exit 0. The Go tests in the build of
  `installer` are `ok`, the 20 tests of the history of the benchmarks OK, nix-unit 99/99.
- Out of `task`: golangci-lint 2.16.0, the version of #79: "0 issues.", no format diff;
  `go mod tidy -diff` empty.
- What only CI can show: the Checks of #79 with every tool of its group; `test:iso` in
  the job ISO of monadOS after the merge.

## Verified

- On 2026-12-18, at the pins of `flake.lock`:
  - the plan of vader gives `logFolder` 493 and `logParents` 493, evaluated as the
    installer does;
  - impermanence `fa627f4c8b8e`: `defaultPerms` "0755" (`nixos.nix:108-112`), and
    `mkParentDirs` (`:416-430`), which gives the parents `defaultPerms.mode`;
  - `mkdir --mode 0755` of coreutils 9.12 under umask 077 makes 755, and a plain
    `mkdir` 700;
  - `syscallMode` in `os/file_posix.go` of Go 1.27.4 keeps `Perm()` and the Go bits of
    setuid, setgid and sticky, never the Unix ones.
- The open pull requests of the userborn fix keep `mode` and `defaultPerms`: #223 at
  `32b1094d` (`nixos.nix:302,358`) and #334 at `4234f8d0`
  (`submodule-options.nix:99,174`).
- Not verified: the merged forms of #223 and #334; that the first boot after that fix
  binds `/var/log` from the folder the installer made (inferred, an open point of
  `installer.md`).

## Way back

Revert the commit: the next ISO is E again, which works today through the activation in
the chroot and passes golangci-lint 2.15.0 and 2.16.0. Nothing on a machine changes. The
ISO of the release before stays on GitHub.

## Independent critique

- Level: full, because `installer/` is a critical part (`claude_docs/overview.md`). At
  the full level the critics of `/revisiona` attack the diff: no critic ran here.
- Critic: none in this run. The mutation trial: one general-purpose subagent.
- Count M: 6 mutants, 4 killed, 2 survived: 1 accepted, 1 rejected, 0 to decide; 0
  withdrawn after the rebuttal. Cost: 71253 tokens, 5 minutes.
- Trials: G4 rerun by the author with golangci-lint 2.16.0 in a scratch copy; N1, N5 and
  N6 with nix-unit on a scratch clone with the final diff.

### Brief

```text
You run a mutation trial on an uncommitted change of the repository at /home/andreaaazo/Dev/monad (the monorepo; the project is its folder `monados/`). Read first, only the lines you need: `/home/andreaaazo/Dev/monad/monados/CLAUDE.md`, the section "Subagents" of `/home/andreaaazo/Dev/monad/monados/claude_docs/critique.md`, and "Unit tests" of `/home/andreaaazo/Dev/monad/monados/claude_docs/code/tests.md`.

The change (see it with `git -C /home/andreaaazo/Dev/monad diff -- monados/installer`):
- `monados/installer/program/internal/installation/nix/plan.nix`: the plan gains `logFolder` and `logParents`, the `mode` and the `defaultPerms.mode` of the entry of `/var/log` in `environment.persistence.${root}.directories`, converted from an octal string to a number; a mode that is not octal throws.
- `monados/installer/program/internal/installation/prepare.go`: the struct `plan` gains `LogFolder` and `LogParents`, of type `fs.FileMode`.
- `monados/installer/program/internal/installation/install.go`: `keepLog` creates the parent of the folder of the log with `LogParents` and the folder with `LogFolder`, through the new `makeFolder`, which does nothing when the folder exists and otherwise runs `os.Mkdir` then `os.Chmod`.
- The tests: `installation_test.go` (Go) and `monados/installer/program/tests.nix` (nix-unit).

Your task: make five or six small faults (a value changed, a condition inverted, an element left out), one at a time: three or four in `keepLog` and `makeFolder` of `install.go`, and two in `plan.nix`. Run the unit tests on each, and report for each mutant the test that failed, or "survived". Never mutate a test file.

Rules, by words:
- Work only in your own scratch folder `/tmp/claude-1000/s/321747731697/scratchpad/mutation3/`. Never write anything in `/home/andreaaazo/Dev/monad`. No git worktree. No WebFetch. No long test (nothing of `task test`, `task bench`, no virtual machine).
- For a mutant of `install.go`, the Go suite: `mkdir -p /tmp/claude-1000/s/321747731697/scratchpad/mutation3 && cp -r /home/andreaaazo/Dev/monad/monados/installer/program /tmp/claude-1000/s/321747731697/scratchpad/mutation3/program`, then in that copy `umask 022 && PATH=/home/andreaaazo/.local/share/mise/installs/go/1.27.4/bin:$PATH GOTOOLCHAIN=local GOCACHE=/tmp/claude-1000/s/321747731697/scratchpad/mutation3/gocache go test -count=1 ./...`. Run it once with no mutant first: it must pass, or stop and report that. Restore the file between mutants.
- For a mutant of `plan.nix`, and for a Go mutant that survives `go test`, nix-unit on a clone: `git clone --quiet /home/andreaaazo/Dev/monad /tmp/claude-1000/s/321747731697/scratchpad/mutation3/repo`, then `git -C /home/andreaaazo/Dev/monad diff -- monados/installer | git -C /tmp/claude-1000/s/321747731697/scratchpad/mutation3/repo apply`, apply the mutant in the clone, and run `timeout 300 /nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake "git+file:///tmp/claude-1000/s/321747731697/scratchpad/mutation3/repo?dir=monados&shallow=1#lib.tests"` (nix-unit pinned by the lock; it reads tracked files with their uncommitted edits). Run it once with no mutant first: it must report 98/98. For a Go survivor, run instead `timeout 300 /tmp/claude-1000/s/321747731697/scratchpad/mutation3/repo/monados/scripts/test/unit` once (do not run `mise trust`). Restore the file between mutants.

Report, as plain text: for each mutant, its file and line, the exact edit (before and after), the command you ran, and the result: the name of the test that failed with its message, or "survived". Then the baseline results. Give the commands so anyone can rerun them. Do not judge whether a survivor matters; only report.
```

### Reply

```text
Mutation trial on the uncommitted installer change (installer/program). 6 mutants: 4 killed, 2 survived (G4, N2). Never mutated a test file, wrote nothing in /home/andreaaazo/Dev/monad, no worktree, no VM, no long test. All work is in /tmp/claude-1000/s/321747731697/scratchpad/mutation3/.

BASELINES
- Go, no mutant: `go test -count=1 ./...` passes. Every package is ok; internal/schema has no test files.
- nix-unit, no mutant: 98/98 successful. Run twice, before and after the change below.
- scripts/test/unit was run only with G4 applied. Its benchmark suite: "Ran 20 tests ... OK".
- Note: while I worked, someone else reformatted monados/installer/program/internal/installation/nix/plan.nix and monados/installer/program/tests.nix in the real tree. The diff showed only line wrapping; the Go files were unchanged; plan.nix lines 12 and 17 have the same text. I applied the current diff to the clone again and reran the nix baseline (98/98) and both nix mutants: same results. The Go runs and the G4 scripts/test/unit run used the older wrapping of those two nix files.

MUTANTS (file:line, before -> after, command, result)

G1. monados/installer/program/internal/installation/install.go:228
  before: makeFolder(filepath.Dir(folder), todo.plan.LogParents)
  after:  makeFolder(filepath.Dir(folder), todo.plan.LogFolder)
  command: Go suite
  result: KILLED by TestInstallMakesTheFoldersOfTheLogWithTheModesOfThePlan: "installation_test.go:248: /persist/var has mode drwxrwx---"

G2. install.go:248
  before: return os.Chmod(name, mode)
  after:  return nil
  command: Go suite
  result: KILLED by TestInstallMakesTheFoldersOfTheLogWithTheModesOfThePlan: "installation_test.go:248: /persist/var has mode drwxr-xr-x" and "installation_test.go:248: /persist/var/log has mode drwxr-x---"

G3. install.go:242 (the branch for an existing folder)
  before: return nil
  after:  return os.Chmod(name, mode)
  command: Go suite
  result: KILLED by TestInstallLeavesThePasswordAndTheRepository: "installation_test.go:215: the folder of the log has mode drwxrwx---, <nil>"

G4. install.go:241
  before: if errors.Is(folderErr, fs.ErrExist) {
  after:  if folderErr != nil {
  commands: Go suite, then scripts/test/unit on the clone with the mutant applied
  result: SURVIVED both. go test all ok. In scripts/test/unit the Go tests run while building installer all report ok, and nix-unit gives 98/98.

N1. monados/installer/program/internal/installation/nix/plan.nix:12
  before: entry: entry.directory == "/var/log"
  after:  entry: entry.directory != "/var/log"
  command: nix-unit
  result: KILLED, 96/98.
    - installer.testReadsTheModesOfTheEntryOfTheLog fails: got { logFolder = 448; logParents = 448; }, expected { logFolder = 488; logParents = 457; }.
    - installer.testRefusesAModeThatIsNotOctal fails: "Expected error, but no error was caught".
    - installer.testGivesTheModesThatImpermanenceGivesTheFolderOfTheLog still passed under this mutant.

N2. plan.nix:17
  before: builtins.match "[0-7]{3,4}" mode
  after:  builtins.match "[0-9]{3,4}" mode
  command: nix-unit
  result: SURVIVED, 98/98.

COMMANDS TO RERUN
- Setup: mkdir -p /tmp/claude-1000/s/321747731697/scratchpad/mutation3 && cp -r /home/andreaaazo/Dev/monad/monados/installer/program /tmp/claude-1000/s/321747731697/scratchpad/mutation3/program
- Go suite, run in /tmp/claude-1000/s/321747731697/scratchpad/mutation3/program: umask 022 && PATH=/home/andreaaazo/.local/share/mise/installs/go/1.27.4/bin:$PATH GOTOOLCHAIN=local GOCACHE=/tmp/claude-1000/s/321747731697/scratchpad/mutation3/gocache go test -count=1 ./...
- Clone: git clone --quiet /home/andreaaazo/Dev/monad /tmp/claude-1000/s/321747731697/scratchpad/mutation3/repo && git -C /home/andreaaazo/Dev/monad diff -- monados/installer | git -C /tmp/claude-1000/s/321747731697/scratchpad/mutation3/repo apply
- nix-unit: timeout 300 /nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake "git+file:///tmp/claude-1000/s/321747731697/scratchpad/mutation3/repo?dir=monados&shallow=1#lib.tests"
- Full unit script, for G4, with the mutant applied in the clone's install.go: timeout 300 /tmp/claude-1000/s/321747731697/scratchpad/mutation3/repo/monados/scripts/test/unit (mise trust was not run)

Each mutant was applied by an exact replacement that must match once, and the file was restored and checked with cmp after each run. The helpers repeat these steps; give them the before and after strings as two arguments:
- /tmp/claude-1000/s/321747731697/scratchpad/mutation3/tools/gomutant.sh
- /tmp/claude-1000/s/321747731697/scratchpad/mutation3/tools/nixmutant.sh
- /tmp/claude-1000/s/321747731697/scratchpad/mutation3/tools/mutate.py
Full output of the G4 run: /tmp/claude-1000/s/321747731697/scratchpad/mutation3/g4-unit.log
```

The "someone else" of the reply is the author, who ran nixfmt during the trial.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| G4 | Rejected: the job Checks sees it | golangci-lint 2.16.0 on the mutant, rerun by the author: `install.go:242:3: error is not nil (line 240) but it returns nil (nilerr)` and `install.go:244:15: nilness: impossible condition: nil != nil (govet)` | none: rejected |
| N2 | Accepted: no test tried a digit 8 or 9 | `testRefusesAModeThatIsNotOctal` now uses "0789", and kills N5 on the final match | a refusal is tested at the edge of its rule, not only far from it |

### Rebuttal

None sent: a mutation trial gives no gravity, and its survivors go back to no critic.

### To decide

- The proposal of N2, by "The proposal" of `claude_docs/skills/learning.md`: in "Tests"
  of `.claude/skills/revisiona/checklist.md`, the line "- A refusal or a check of a value
  is tested with a value just past its edge, not only with one far from it." It would
  have caught N2 before the trial. A case of `claude_docs/evals/` can be seeded with the
  patch of N2. The user: "Aggiungila (Consigliata)"; written in this run.

## Sources

- The working tree at `5f34b26` with the changes above; `git diff`, 2026-12-18.
- `claude_docs/reports/reviews/2026-12-18-changes-2.md` and its sources, with `flake.lock`
  unchanged since: impermanence `fa627f4c8b8e` (`/nix/store/jd2n2pswc0d2b69w2i2lcjgvwmfsqrd0-source`).
- `claude_docs/principles.md`, `.claude/skills/revisiona/checklist.md`,
  `claude_docs/code/installer.md`, `claude_docs/code/modules/persistence.md`,
  `claude_docs/code/tests.md`, `claude_docs/topics/release.md`,
  `claude_docs/topics/ci/checks.md`, `claude_docs/critique.md`; ADRs 0001, 0002, 0003
  and 0009.
- impermanence #223 at `32b1094d` and #334 at `4234f8d0`, read with `gh api` on
  2026-12-18.
- `os/file_posix.go` of Go 1.27.4; coreutils 9.12 of the pinned nixpkgs.
- Tools: Task 3.55.0 (the root `Taskfile.yml`), Go 1.27.4 by mise, golangci-lint 2.15.0
  by mise and 2.16.0 from its release, nixfmt 1.5.0 by mise, nix-unit 2.35.1 of the
  pinned nixpkgs, Nix 2.34.3, `gh` 2.107.0.

Not verified: the merged forms of #223 and #334, and the first boot after that fix; the
Checks of #79 with the rest of its tools. CI and the update of the lock tell.
