<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of changes-5, 2026-12-18

- Skill: /implementa
- Commit: `19019f8e`, with the changes not yet committed of the reviews below. Not part
  of this change, from another session writing at the same time: `modules/power/`,
  `docs/options.md`, `modules.md`, `graphics.md` and `power.md` of `claude_docs/code/`.

## Agreed

- The report: `claude_docs/reports/reviews/2026-12-18-changes-5.md`, findings 1 to 7,
  with the fixes it chose. One review, so one run.
- Level: full. `installer/` is a critical part (`claude_docs/overview.md`), and the
  critical parts set the full level of `claude_docs/critique.md`. `/revisiona` attacks
  the diff next.

## Points

Every point is a two-way door: the installer and its test reach only the next
installation from a new ISO, and a revert gives the code before back.

1. Done, finding 1.
   - `installer.md`: "keep the log" creates no folder, so a missing folder of the log
     fails the step. The root exists because the script of disko mounts `@persist` at
     "format the disks".
   - A new open point: the `os.MkdirAll` of "write the password" would create a missing
     `/persist` on `@root` without a word.
   - ADR 0011: G's cell of driver 5 and "Confirmation" say the same. "Critique" names
     `changes-5` and this report.
2. Done, finding 2. `installation_test.go:203` compares the mode of the log with 0o600,
   written as a literal. With `logFile = 0o644` the test failed nothing before;
   now it fails: `:204: the log has mode -rw-r--r--`. golangci-lint 2.15.0 and 2.16.0:
   "0 issues.".
3. Done, finding 3.
   - `installer/vm-test/steps.py`: the check `bound` runs
     `test "$(stat --format %d:%i /var/log)" = "$(stat --format %d:%i /persist/var/log)"
     && echo bound`, and expects `bound`. A bind shows the device and inode of its
     source.
   - Tried in bash, with the line `check` types: the same folder by two paths gives
     `bound=[bound]`, another folder `bound=[]`.
   - Only CI runs it, in the job ISO of monadOS after the merge. Its red: the console
     shows `bound=[]`, and the wait for `bound=[bound]` ends at its time limit.
   - `installer.md`, the open point on the first boot, now says three things. The pinned
     impermanence binds `/persist/var/log` and `/persist/var/lib/nixos` with no `mkdir`
     (`nixos.nix:269-288`). Today only the activation in the chroot creates them. #334
     turns that activation off.
   - The doc of the test of the ISO names the check. In ADR 0011, the third risk and
     "Confirmation" give `bound` as the proof.
4. Done, finding 4: the register line of 0011, not yet committed, ends "it supersedes
   0009".
5. Done, finding 5: the "Consequences" of ADR 0011 say what changes against `19019f8`.
6. Done, finding 6: `critique.md` says that an `effort` given at a launch, or
   `CLAUDE_CODE_EFFORT_LEVEL`, overrides the frontmatter.
7. Done, finding 7. `installer.md` says the log is one file kept for good, and that a
   machine installed from an earlier ISO keeps it at `/persist/var/log/installer.log`.

## Mutation trial

By a general-purpose subagent, on the final diff: 6 mutants, 4 killed, 2 survived, both
rejected as equivalent. The author reran both survivors: G2 with `go test` (`ok`), N2
with nix-unit ("96/96 successful").

| # | Mutant | Result |
| --- | --- | --- |
| G1 | `install.go:21`, `logFile = 0o644` | killed: `TestInstallLeavesThePasswordAndTheRepository` |
| G2 | `install.go:21`, `logFile = 0o620` | survived; rejected below |
| G3 | `keepLog`, `os.MkdirAll` of the folder put back | killed: `TestInstallCreatesNoFolderForTheLog` |
| G4 | `keepLog`, the error of the write dropped | killed: `TestInstallCreatesNoFolderForTheLog` |
| N1 | `plan.nix:15`, the log back under `/var/log` | killed: `testPutsTheLogAtTheRootOfThePersistence` |
| N2 | `plan.nix:15`, `/persist/installer.log` written out | survived; rejected below |

## Surface

None on a system: the change moves no file and opens nothing. `test:iso` gains the
check `bound`.

## Rollout

- The installer reaches its users only inside an ISO. monadOS tests each commit merged
  into `main`, `test:iso` among the tests. monadOS Release publishes the last commit
  green in CI and in monadOS (`claude_docs/topics/release.md`, "monadOS Release").
- It takes effect at the next installation from that ISO; machines already installed
  are untouched.
- After the merge, the owner checks the job ISO of monadOS on the merge commit. Its
  `check` expects `root 600` for `/persist/installer.log`, and `bound` for `/var/log`
  (`installer/vm-test/steps.py`, `CHECKS` and `check`). Then #79, rebased by Renovate,
  must pass Checks whole.
- The signal to roll back: the job ISO red at "keep the log", or at the checks `log` or
  `bound`. `stable` does not move to that commit.

## Checks

- The fast checks, `task --dir .. check`: exit 0, with the Python check of `steps.py`,
  "0 issues." for both Go modules, and "all checks passed!" for the flake.
- The unit tests, `task --dir .. test:unit`: exit 0, the Go tests built and `ok`,
  nix-unit 96/96.
- What only CI can show: `test:iso` after the merge, with its check `bound`, and the
  Checks of #79.

## Verified

- On 2026-12-18: `monad.persistence.root` is read-only, "/persist"
  (`modules/persistence/options.nix:17-22`); login.defs of the pinned nixpkgs gives
  `UMASK` "077" by default (`nixos/modules/programs/shadow.nix:149-152`).
- Not verified: that a bind mount of btrfs shows the device and inode of its source on
  the installed machine (inferred; `test:iso` tells); the umask of the session that runs
  the installer on the ISO.

## Way back

Revert the commit: the next ISO goes back to the test and the docs before, and `test:iso`
loses its check `bound`. Nothing on a machine changes.

## Independent critique

- Level: full, because `installer/` is a critical part (`claude_docs/overview.md`). At
  the full level the critics of `/revisiona` attack the diff: no critic ran here.
- Critic: none in this run. The mutation trial: one general-purpose subagent, at its
  usual effort, since it is no critic.
- Count M: 6 mutants: 0 accepted, 2 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 59534 tokens, 3 minutes.
- Trials: the author's own, on scratch copies, as "Points" says.

### Brief

```text
You run a mutation trial on an uncommitted change of the repository at /home/andreaaazo/Dev/monad (the monorepo; the project is its folder `monados/`). Read first, only the lines you need: `/home/andreaaazo/Dev/monad/monados/CLAUDE.md`, the section "Subagents" of `/home/andreaaazo/Dev/monad/monados/claude_docs/critique.md`, and "Unit tests" of `/home/andreaaazo/Dev/monad/monados/claude_docs/code/tests.md`.

The change (see it with `git -C /home/andreaaazo/Dev/monad diff -- monados/installer`):
- `monados/installer/program/internal/installation/nix/plan.nix`: the plan puts the log of the installer at `${config.monad.persistence.root}/installer.log`.
- `monados/installer/program/internal/installation/install.go`: `keepLog` writes the log at that path with the constant `logFile` (0o600), and creates no folder.
- The tests: `installation_test.go` (Go; the mode of the log is now compared with 0o600 written as a literal) and `monados/installer/program/tests.nix` (nix-unit). The long test `monados/installer/vm-test/steps.py` is not yours to run.

Your task: make four to six small faults (a value changed, a condition inverted, an element left out), one at a time, in `install.go` (the constant `logFile`, `keepLog`) and in `plan.nix`. Run the unit tests on each, and report for each mutant the test that failed, or "survived". Never mutate a test file.

Rules, by words:
- Work only in your own scratch folder `/tmp/claude-1000/s/321747731697/scratchpad/mutation6/`. Never write anything in `/home/andreaaazo/Dev/monad`. No git worktree. No WebFetch. No long test (nothing of `task test`, `task bench`, no virtual machine).
- For a mutant of `install.go`, the Go suite: `mkdir -p /tmp/claude-1000/s/321747731697/scratchpad/mutation6 && cp -r /home/andreaaazo/Dev/monad/monados/installer/program /tmp/claude-1000/s/321747731697/scratchpad/mutation6/program`, then in that copy `umask 022 && PATH=/home/andreaaazo/.local/share/mise/installs/go/1.27.4/bin:$PATH GOTOOLCHAIN=local GOCACHE=/tmp/claude-1000/s/321747731697/scratchpad/mutation6/gocache go test -count=1 ./...`. Run it once with no mutant first: it must pass, or stop and report that. Restore the file between mutants.
- For a mutant of `plan.nix`, and for a Go mutant that survives `go test`, nix-unit on a clone: `git clone --quiet /home/andreaaazo/Dev/monad /tmp/claude-1000/s/321747731697/scratchpad/mutation6/repo`, then `git -C /home/andreaaazo/Dev/monad diff -- monados/installer | git -C /tmp/claude-1000/s/321747731697/scratchpad/mutation6/repo apply`, apply the mutant in the clone, and run `timeout 300 /nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake "git+file:///tmp/claude-1000/s/321747731697/scratchpad/mutation6/repo?dir=monados&shallow=1#lib.tests"` (nix-unit pinned by the lock; it reads tracked files with their uncommitted edits). Run it once with no mutant first: it must report 96/96. For a Go survivor, run instead `timeout 300 /tmp/claude-1000/s/321747731697/scratchpad/mutation6/repo/monados/scripts/test/unit` once (do not run `mise trust`). Restore the file between mutants.

Report, as plain text: for each mutant, its file and line, the exact edit (before and after), the command you ran, and the result: the name of the test that failed with its message, or "survived". Then the baseline results. Give the commands so anyone can rerun them. Do not judge whether a survivor matters; only report.
```

### Reply

````text
Mutation trial of the uncommitted installer change (the log at `${persistence.root}/installer.log`, mode 0o600, no folder created). I made six mutants: four in Go and two in Nix. Four were killed and two survived. Nothing was written in /home/andreaaazo/Dev/monad: the repo's installer status is unchanged, and the scratch copy of install.go matches the repo byte for byte. No test file was mutated. No long test or virtual machine was run, and I did not run `mise trust`.

Scratch folder: /tmp/claude-1000/s/321747731697/scratchpad/mutation6/ (`program/` is the Go copy, `repo/` is the clone with the diff applied). Each file was restored between mutants and checked with `cmp`.

COMMANDS (S=/tmp/claude-1000/s/321747731697/scratchpad/mutation6)
- GO: `cd $S/program && umask 022 && PATH=/home/andreaaazo/.local/share/mise/installs/go/1.27.4/bin:$PATH GOTOOLCHAIN=local GOCACHE=$S/gocache go test -count=1 ./...`
- NIX: `timeout 300 /nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake "git+file://$S/repo?dir=monados&shallow=1#lib.tests"`
- UNIT (for the Go survivor, in the clone): `timeout 300 $S/repo/monados/scripts/test/unit`
- Setup: the clone is `git clone --quiet /home/andreaaazo/Dev/monad $S/repo`, then `git -C /home/andreaaazo/Dev/monad diff -- monados/installer | git -C $S/repo apply`.

BASELINES (no mutant)
- GO: every package ok (cmd/installer, command, installation, interview, machine, terminal; schema has no test files).
- NIX: "96/96 successful", exit 0, and `installer.testPutsTheLogAtTheRootOfThePersistence` passes.

MUTANTS

G1. `monados/installer/program/internal/installation/install.go`, line 21 (constant `logFile`)
- Before: `logFile         = 0o600`
- After: `logFile         = 0o644`
- Command: GO
- Result: **killed** by `TestInstallLeavesThePasswordAndTheRepository`, with `installation_test.go:204: the log has mode -rw-r--r--`

G2. install.go, line 21 (constant `logFile`)
- Before: `logFile         = 0o600`
- After: `logFile         = 0o620`
- Command: GO, then UNIT in the clone with the same edit
- Result: **survived** both.
  - GO: all packages ok.
  - UNIT: the benchmark history ran 20 tests, OK; the `#installer` build ran its checkPhase and every Go package was ok; nix-unit gave 96/96, exit 0.
  - Observed cause: under umask 022 the group-write bit is masked off, so the file is created with mode 600 and the comparison with 0o600 passes. The nix build sandbox gave the same result.

G3. install.go, `keepLog`, inserted before line 226 (`//nolint:gosec ...` then `return os.WriteFile(...)`). This puts back the creation of the folder that the change removed.
- Before: (nothing)
- After:
```
	if folderErr := os.MkdirAll(filepath.Dir(filepath.Join(todo.paths.Target, todo.plan.Log)), 0o755); folderErr != nil {
		return folderErr
	}
```
- Command: GO
- Result: **killed** by `TestInstallCreatesNoFolderForTheLog`, with `installation_test.go:229: Install() did not stop at the log: <nil>`

G4. install.go, `keepLog`, line 227 (the write error is dropped)
- Before: `return os.WriteFile(filepath.Join(todo.paths.Target, todo.plan.Log), content, logFile)`
- After: `_ = os.WriteFile(filepath.Join(todo.paths.Target, todo.plan.Log), content, logFile)` followed by `return nil`
- Command: GO
- Result: **killed** by `TestInstallCreatesNoFolderForTheLog`, with `installation_test.go:229: Install() did not stop at the log: <nil>`

N1. `monados/installer/program/internal/installation/nix/plan.nix`, line 15
- Before: `log = "${config.monad.persistence.root}/installer.log";`
- After: `log = "${config.monad.persistence.root}/var/log/installer.log";`
- Command: NIX (in the clone)
- Result: **killed** by `installer.testPutsTheLogAtTheRootOfThePersistence` (expected `"/persist/installer.log"`, got `"/persist/var/log/installer.log"`), "95/96 successful", "error: Tests failed", exit 1

N2. plan.nix, line 15 (the path no longer comes from the persistence root)
- Before: `log = "${config.monad.persistence.root}/installer.log";`
- After: `log = "/persist/installer.log";`
- Command: NIX (in the clone)
- Result: **survived**, "96/96 successful", exit 0. The test machine's persistence root is `/persist`, so the hardcoded value is equal to the expected one.

Logs are in /tmp/claude-1000/s/321747731697/scratchpad/mutation6/: `nix-baseline.log`, `nix-N1.log`, `nix-N2.log` and `unit-G2.log`.
````

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| G2 | Rejected: equivalent where the umask masks the write bit of the group, so the file is 0o600 either way | 022 in the unit tests and the sandbox of Nix (the reply); "077" by default in login.defs (`shadow.nix:149-152`). Under another umask, `test:iso`, which expects `root 600`, sees it | none: an equivalent mutant |
| N2 | Rejected: equivalent on every host | `monad.persistence.root` is read-only, "/persist" (`modules/persistence/options.nix:17-22`) | none: an equivalent mutant |

### Rebuttal

None sent: the rejected survivors are minor, and a mutation trial gets no rebuttal.

## Sources

- The working tree at `19019f8e` with the changes above; `git diff`, 2026-12-18.
- `claude_docs/reports/reviews/2026-12-18-changes-5.md` and its sources; ADR 0011.
- impermanence `fa627f4c8b8e`, `nixos.nix:269-288`; nixpkgs `5q9z4gxi…`,
  `nixos/modules/programs/shadow.nix:146-156`; `modules/persistence/options.nix:15-22`;
  `installer/vm-test/steps.py`; `claude_docs/topics/release.md`.
- Tools: Task (the root `Taskfile.yml`), Go 1.27.4 by mise, golangci-lint 2.15.0 by
  mise and 2.16.0 from its release, nix-unit 2.35.1, Nix 2.34.3, bash for the trial of
  the check.

Not verified: the device and inode of a bind of btrfs on the installed machine, and the
umask of the session of the installer on the ISO; `test:iso` tells.
