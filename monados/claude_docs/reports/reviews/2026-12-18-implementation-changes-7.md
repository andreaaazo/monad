<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of changes-7, 2026-12-18

- Skill: /implementa
- Commit: `e0fc8a1c`, with the changes not yet committed of the reviews before. Not part
  of this change, from another session: two lines of `claude_docs/code/modules/power.md`.

## Agreed

- The report: `claude_docs/reports/reviews/2026-12-18-changes-7.md`, findings 1, 2 and
  3, with the fixes it chose. One review, so one run.
- Level: full. `installer/` is a critical part (`claude_docs/overview.md`), and the level
  is never lower than the one of the report it implements. `/revisiona` attacks the diff
  next.

## Points

Every point is a two-way door: docs, and one line the installer prints, which reaches
only the next installation from a new ISO. A revert gives back what was there before.

1. Done, finding 1, as the user decided ("Al passo 5").
   - Step 5 of the note of `../README.md` asks to add to `CHECKS` of
     `monados/installer/vm-test/steps.py`, with the update of impermanence, a check that
     `journalctl --boot --unit sysroot-var-log.mount --unit sysroot-var-lib-nixos.mount
     --output cat | grep --count '^Mounted'` gives `2`. The note says why: no test sees
     a bind of the initrd that failed. It names no file of `claude_docs/` (ADR 0002).
   - `installer.md`, "Open points", and the third risk of ADR 0011 name that check as
     inferred, and as left to the update by the user.
2. Done, finding 2. ADR 0011: "Why it wins" says H ties on 2, 3 and 4 and loses on 1
   and 5, and "Rejected" gives it 1 and 5, with its evidence.
3. Done, finding 3.
   - `install.go`: `nextFormat` has a new line, "The log of this installation is kept at
     %s.", and `sayNext` fills it with the path of the plan.
   - Test: `TestInstallLeavesThePasswordAndTheRepository` expects the line with
     `/persist/installer.log`, written as a literal.
     - The scratch folder of the session was gone, so the test was written first, in
       place, and seen to fail: `installation_test.go:208: "The log of this installation
       is kept at /persist/installer.log." is not in ...`. Then the code was written, and
       it passed.
   - `installer.md`, step 10 of what it does, says the program prints where the log is
     kept.

ADR 0011, "Critique": `changes-7` with its strongest objection, withdrawn, and `PENDING`
for the next review.

## Mutation trial

By a general-purpose subagent, on the final code, in `/tmp/claude-monad-mutation`, which
the user allowed: 6 mutants, 6 killed, none survived.

| # | Mutant | Result |
| --- | --- | --- |
| M1 | `install.go:30`, "kept at" becomes "kept in" | killed: `TestInstallLeavesThePasswordAndTheRepository` |
| M2 | `install.go:30`, the line left out | killed by `go vet`: 2 args needed, 3 given |
| M3 | `install.go:262`, the log and the repository swapped | killed: `TestInstallLeavesThePasswordAndTheRepository` |
| M4 | `install.go:262`, the log left out | killed by `go vet`: `%s` reads arg #3 |
| M5 | `install.go:228`, `keepLog` writes at `privateFile`, 0o400 | killed: `TestInstallLeavesThePasswordAndTheRepository` |
| M6 | `install.go:227`, `os.MkdirAll` of the folder put back | killed: `TestInstallCreatesNoFolderForTheLog` |

## Surface

None on a system. The installer prints one more line, on the ISO, with a path that
`installer.md` already names and no secret.

## Rollout

- The line reaches its readers with the next ISO. `monadOS` tests each merge, with
  `test:iso` in its job ISO, and `monadOS Release` publishes only a commit that passed it
  (`claude_docs/topics/release.md`).
- `test:iso` waits for "Done" at the end of the installation, which the message still
  begins with (`installer/vm-test/steps.py`, `install`).
- After the merge, the owner checks the job ISO of `monadOS` on the merge commit. It
  prints the new line on its console.
- The signal to roll back: that job red at the wait for "Done", or at the checks `log` or
  `bound`.

## Checks

- The fast checks, `task --dir .. check`: exit 0, "0 issues." for both Go modules, the
  Markdown of `../README.md` among them.
- The unit tests, `task --dir .. test:unit`: exit 0, the Go tests of the installer built
  and `ok` inside Nix, nix-unit "96/96 successful".
- What only CI can show: `test:iso` after the merge, with its checks `log` and `bound`, and
  the new line on its console; the Checks of #79 after its rebase.

## Verified

- On 2026-12-18: journald runs in the initrd (`initrd.nix:103-106,614` of nixpkgs
  `5q9z4gxi…`); the person is in `wheel` (`modules/users/account.nix:25`); `plan.log` is
  the path on the machine, `/persist/installer.log` (`nix/plan.nix`).
- Not verified: that the journal of the initrd reaches the booted system and the person
  may read it, as the note says the check needs; the first run of the check in `test:iso`
  with the update will show it.

## Way back

Revert the commit: the note, the docs and ADR 0011 go back to their text before, and the
installer prints its old message. Nothing on a machine changes.

## Independent critique

- Level: full, because `installer/` is a critical part (`claude_docs/overview.md`). At
  the full level the critics of `/revisiona` attack the diff: no critic ran here.
- Critic: none in this run. The mutation trial: one general-purpose subagent, at its
  usual effort, since it is no critic.
- Count M: 6 mutants: 0 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 63381 tokens; the time is not known, since the session stopped in between.

### Brief

```text
You run a mutation trial on an uncommitted change of the repository at /home/andreaaazo/Dev/monad (the monorepo; the project is its folder `monados/`). Read first, only the lines you need: `/home/andreaaazo/Dev/monad/monados/CLAUDE.md`, the section "Subagents" of `/home/andreaaazo/Dev/monad/monados/claude_docs/critique.md`, and "Unit tests" of `/home/andreaaazo/Dev/monad/monados/claude_docs/code/tests.md`.

The change (see it with `git -C /home/andreaaazo/Dev/monad diff -- monados/installer/program`):
- `monados/installer/program/internal/installation/install.go`: the message at the end, `nextFormat`, now says "The log of this installation is kept at %s.", and `sayNext` fills it with `todo.plan.Log`, before the repository and `revisionSetting`. `keepLog` writes the log at `todo.plan.Log` under the target with the constant `logFile` (0o600), and creates no folder.
- `monados/installer/program/internal/installation/nix/plan.nix`: the plan puts the log at `${config.monad.persistence.root}/installer.log`.
- The tests: `installation_test.go` (Go) and `monados/installer/program/tests.nix` (nix-unit).

Your task: make four to six small faults, one at a time (a value changed, an argument swapped or left out, a line left out), in `install.go`: the new line of `nextFormat`, the arguments of `fmt.Sprintf` in `sayNext`, and `keepLog`. Run the Go suite on each, and report for each mutant the test that failed, or "survived". Never mutate a test file.

Rules, by words:
- Work only in `/tmp/claude-monad-mutation/` (the user allowed this folder for this trial). Never write anything in `/home/andreaaazo/Dev/monad`. No git worktree. No WebFetch. No long test (nothing of `task test`, `task bench`, no virtual machine).
- Setup: `mkdir -p /tmp/claude-monad-mutation && cp -r /home/andreaaazo/Dev/monad/monados/installer/program /tmp/claude-monad-mutation/program`. Then in that copy: `umask 022 && PATH=/home/andreaaazo/.local/share/mise/installs/go/1.27.4/bin:$PATH GOTOOLCHAIN=local GOCACHE=/tmp/claude-monad-mutation/gocache go test -count=1 ./...`. Run it once with no mutant first: it must pass, or stop and report that. Restore the file between mutants, and check it with `cmp` against the original.
- A mutant that changes the arguments of `fmt.Sprintf` may be refused by `go vet`, which `go test` runs: report that as killed by vet, with its message.

Report, as plain text: for each mutant, its file and line, the exact edit (before and after), the command you ran, and the result: the name of the test that failed with its message, or "survived". Then the baseline result. Give the commands so anyone can rerun them. Do not judge whether a survivor matters; only report.
```

### Reply

The corrected report, which replaces a first one with the same six results.

`````text
Mutation trial M, Go suite, on the uncommitted change to `monados/installer/program/internal/installation/install.go`. I made 6 mutants and all 6 were killed: 4 by a test and 2 by vet. None survived. I changed no test file and wrote nothing in /home/andreaaazo/Dev/monad. I ran no long test and no virtual machine.

(An earlier send of this report returned success, but I was then told it had not arrived. If you have both, this one replaces it: it corrects the baseline exit code and the reason under "Scope".)

## Setup (rerunnable)
```
mkdir -p /tmp/claude-monad-mutation
cp -r /home/andreaaazo/Dev/monad/monados/installer/program /tmp/claude-monad-mutation/program
cp /tmp/claude-monad-mutation/program/internal/installation/install.go /tmp/claude-monad-mutation/install.go.orig
F=/tmp/claude-monad-mutation/program/internal/installation/install.go
```
The suite, which /tmp/claude-monad-mutation/gotest.sh runs before printing the exit code:
```
cd /tmp/claude-monad-mutation/program && umask 022 && PATH=/home/andreaaazo/.local/share/mise/installs/go/1.27.4/bin:$PATH GOTOOLCHAIN=local GOCACHE=/tmp/claude-monad-mutation/gocache go test -count=1 ./...
```
- **Each mutant:** the sed edit below, then `diff /tmp/claude-monad-mutation/install.go.orig $F`, then the suite. Every mutant run ended with exit 1.
- **Restore after each:** `cp /tmp/claude-monad-mutation/install.go.orig $F && cmp /tmp/claude-monad-mutation/install.go.orig $F`. `cmp` found no difference each time.

## Baseline, with no mutant
- **Before the mutants:** every package was `ok`; `internal/schema` has no test files. I piped this run through `tail`, so I did not see its exit code.
- **After the last restore:** the same result, exit 0. `diff -r` showed the scratch copy identical to the working tree.

## Mutants

**M1: wording of the new line of `nextFormat`** (install.go:30)
- Before: `The log of this installation is kept at %s.`
- After: `The log of this installation is kept in %s.`
- Command: `sed -i '30s/The log of this installation is kept at %s\./The log of this installation is kept in %s./' $F`
- Result: killed by `TestInstallLeavesThePasswordAndTheRepository`.
  - Message (shortened): `installation_test.go:208: "The log of this installation is kept at /persist/installer.log." is not in "...The log of this installation is kept in /persist/installer.log...."`

**M2: new line of `nextFormat` left out** (install.go:30)
- Before: `The log of this installation is kept at %s.`
- After: the line is deleted.
- Command: `sed -i '30d' $F`
- Result: killed by vet; `internal/installation` reports `[build failed]`.
  - Message: `internal/installation/install.go:261:3: fmt.Sprintf call needs 2 args but has 3 args`

**M3: log and repository swapped in `sayNext`** (install.go:262)
- Before: `fmt.Sprintf(nextFormat, todo.plan.Log, todo.plan.Repository, revisionSetting),`
- After: `fmt.Sprintf(nextFormat, todo.plan.Repository, todo.plan.Log, revisionSetting),`
- Command: `sed -i '262s/fmt.Sprintf(nextFormat, todo.plan.Log, todo.plan.Repository, revisionSetting)/fmt.Sprintf(nextFormat, todo.plan.Repository, todo.plan.Log, revisionSetting)/' $F`
- Result: killed by `TestInstallLeavesThePasswordAndTheRepository`.
  - Message (shortened): `installation_test.go:208: "The log of this installation is kept at /persist/installer.log." is not in "...The log of this installation is kept at /persist/monad....cd /persist/installer.log..."`

**M4: log argument left out of `sayNext`** (install.go:262)
- Before: `fmt.Sprintf(nextFormat, todo.plan.Log, todo.plan.Repository, revisionSetting),`
- After: `fmt.Sprintf(nextFormat, todo.plan.Repository, revisionSetting),`
- Command: `sed -i '262s/fmt.Sprintf(nextFormat, todo.plan.Log, todo.plan.Repository, revisionSetting)/fmt.Sprintf(nextFormat, todo.plan.Repository, revisionSetting)/' $F`
- Result: killed by vet; `internal/installation` reports `[build failed]`.
  - Message: `internal/installation/install.go:262:15: fmt.Sprintf format %s reads arg #3, but call has 2 args`

**M5: mode of the log changed in `keepLog`** (install.go:228)
- Before: `return os.WriteFile(filepath.Join(todo.paths.Target, todo.plan.Log), content, logFile)`
- After: `return os.WriteFile(filepath.Join(todo.paths.Target, todo.plan.Log), content, privateFile)` (`privateFile` is 0o400)
- Command: `sed -i '228s/content, logFile)/content, privateFile)/' $F`
- Result: killed by `TestInstallLeavesThePasswordAndTheRepository`.
  - Message: `installation_test.go:204: the log has mode -r--------`

**M6: the folder of the log created again in `keepLog`** (inserted at install.go:227, before the `//nolint:gosec` line)
- Before: no `MkdirAll` before `os.WriteFile`.
- After, inserted (`publicFolder` is 0o755, from prepare.go:29):
  ```
  	if folderErr := os.MkdirAll(filepath.Dir(filepath.Join(todo.paths.Target, todo.plan.Log)), publicFolder); folderErr != nil {
  		return folderErr
  	}
  ```
- Command: `sed -i '227i\	if folderErr := os.MkdirAll(filepath.Dir(filepath.Join(todo.paths.Target, todo.plan.Log)), publicFolder); folderErr != nil {\n\t\treturn folderErr\n\t}' $F`
- Result: killed by `TestInstallCreatesNoFolderForTheLog`.
  - Message: `installation_test.go:233: Install() did not stop at the log: <nil>`

## Scope
- I ran the Go suite only. I did not run nix-unit (`monados/installer/program/tests.nix`), and I did not mutate `plan.nix`.
- I did not mutate the `todo.paths.Target` part of the `filepath.Join` in `keepLog`. Without it, the test would try to write to `/persist/installer.log` on the real machine, outside the folder allowed for this trial. So this trial does not show whether a test catches that fault.

Left in /tmp/claude-monad-mutation/: `program` (the restored copy), `install.go.orig`, `gotest.sh` and `gocache`.
`````

### Verdicts

No survivor, so no verdict is owed. `plan.nix` is unchanged since
`2026-12-18-implementation-changes-5.md`, whose trial mutated it.

The mutant the trial left out, `keepLog` without `todo.paths.Target`, was not run, so
that no test writes outside its folder. `TestInstallLeavesThePasswordAndTheRepository`
would catch it (inferred): it reads the log under the target, where nothing would be.

### Rebuttal

None sent.

## Sources

- `claude_docs/reports/reviews/2026-12-18-changes-7.md` and its sources; ADR 0011.
- `installer/program/internal/installation/install.go:28-40,255-265` and
  `installation_test.go`; `installer/vm-test/steps.py`; `../README.md:63-76`.
- nixpkgs `5q9z4gxi…`, `nixos/modules/system/boot/systemd/initrd.nix:100-108,612-616`, as
  read in `2026-12-18-changes-7.md`.
- Tools: Task (the root `Taskfile.yml`), Go 1.27.4 by mise, golangci-lint 2.15.0 by
  mise, nix-unit 2.35.1, Nix 2.34.3.
