<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of secure boot, 2026-12-22

- Skill: /implementa
- Commit read: `3bc9f34`, the branch `worktree-secure-boot-enroll`, in
  `.claude/worktrees/secure-boot-enroll`.
- Renamed since: ADR 0050 is 0061, 0051 is 0062, `2026-12-22-changes-6.md` is `-8`.

## Agreed

- `claude_docs/reports/reviews/2026-12-22-changes-6.md`, findings 1 to 12, all of them.
- Level: full, as its review; a one-way door: the keys of the firmware.

## Points

Paths under `installer/`. "Go" and "nix-unit" failed on the revert of the change.

| # | Done | Door | Proof |
| --- | --- | --- | --- |
| 1 | `installer enroll <host>`: opens the disk, checks its host, enrolls as `install` does, closes it (`installed.go`, `iso/program.nix`) | one-way | Go: 7 reverts; nix-unit; VM |
| 2 | `become_root` pauses, then waits for `id --user` | two-way | VM |
| 3, 4 | `repair` pauses, then mounts in the command it waits for | two-way | VM |
| 5 | `go_back` waits for each removal | two-way | VM |
| 6 | the release says `sudo sbctl status`; `test:iso` runs it at each start | two-way | VM, Secure Boot off |
| 7 | db, KEK and PK are added one by one, a key already there is skipped | one-way | Go: 2 reverts; VM, after half an enrollment |
| 8 | a list sbctl cannot keep is said before the erase | two-way | Go: 6 reverts |
| 9 | a failed enrollment keeps the log, and names `installer enroll` | two-way | Go: 3 reverts |
| 10 | only "Database Key" and "Key Exchange Key" mark a former monadOS | two-way | Go: 1 revert |
| 11 | the release says to turn Secure Boot off otherwise | two-way | read as printed |
| 12 | the last wait names the entry `monadOS` | two-way | OVMF, on an unsigned entry |

- Otherwise than agreed, in 8: the review let lists of external management through. sbctl
  0.18 reads one, 45 bytes, and writes back 28 (trial): it is refused too.
- Needed by 1: each backup has its own number, or the second would replace the first.
- Migration plan: steps 3 to 5 of the release; backup: `backup/<number>/`; test: `test:iso`.
- Red in `ISO`: `root=[0]`, `opened=[1]` or `without db=[removed]` never printed, or "the
  firmware holds …, not …".

## Mutation trial

All six survived; each now fails this test, rerun by the author.

| # | Fault | Killed by |
| --- | --- | --- |
| M1 | the last list alone says whether sbctl keeps them | `TestReadSaysWhenSbctlCannotKeepAList`, now in both orders |
| M2 | an endless loop when the backup cannot be made | `TestEnrollStopsWhenItCannotKeepABackup` |
| M3 | "already holds the keys", in Setup Mode with no dbx | `TestEnrollStopsWhereTheInstallationAsks` |
| M4 | the reason is not in the kept log | `TestInstallKeepsTheLogWhenAKeyIsNotEnrolled` |
| M5 | `installer enroll` runs `install` | `TestEachActionStartsWithItsOwnStep` |
| M6 | no `sbctl` in the ISO | `testCarriesTheProgramsThatMakeAndEnrollTheKeys` |

## Surface

- An installed machine: none; no file under `modules/`, `core/` or `roles/` changed.
- The ISO: one more command of `root`, for finding 1; it opens a disk only with its
  passphrase.

## Rollout

- By the ISO of the next release. No machine runs monadOS today.
- After it: `sudo sbctl status` says "Secure Boot: Enabled" (`status.go`, sbctl 0.18).
- Signal to roll back: "Access Denied" at the start: Secure Boot off, then the steps.

## Checks

- Fast checks: exit 0. Unit tests: exit 0, nix-unit 172/172; the package builds.
- Only CI: job `ISO` of `monados.yml`. Its test took 15 minutes of its 60; this adds
  two starts.

## Verified

- In a small VM with OVMF, sudo-rs, the real program and steps, twice: `installer enroll` on
  a clean firmware, after half an enrollment, after the way back, with nothing to add; the
  way back; a power cut. A link stood for the installed system, that VM for the stick.
- A hibernated machine: the ISO clears its mark at the start (command run, unit read).
- Not verified: `test:iso` whole; "Enabled" printed by sbctl; real firmware.
- `main` took the number 0050 for another ADR: `/consegna` renumbers ours, and its links.

## Way back

- Before a machine is installed: revert the commit. After: the steps of the release take our
  keys out; Microsoft's KEK 2023 stays (ADR 0046), and stops no new install (ADR 0051).

## Independent critique

- Level: full, because it changes the keys of the firmware; the critics of `/revisiona` read
  it next.
- Mutation trial: general-purpose. Count: 6 mutants: 0 killed, 6 survived: 6 accepted, 0 rejected. Cost: 128,902 tokens, 4 minutes.
- A usage limit stopped it after its baseline; the second message of the brief resumed it.

### Brief

You run a mutation trial on a change of the monadOS project, and report which faults its unit tests miss.

Read first, in the worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/secure-boot-enroll/monados` (read only: write NOTHING there): `CLAUDE.md`; "Subagents" of `claude_docs/critique.md`; the changed code: `git diff HEAD -- installer` plus the new files `installer/program/internal/installation/installed.go` and `installed_test.go` (the change is not committed yet).

The change: a new command `installer enroll HOST` that opens the disk of an installed machine and adds its Secure Boot keys to the firmware; the enrollment now goes list by list (db, KEK, PK) and skips a list that already holds the key of the machine; each enrollment keeps a numbered backup; a firmware with a list sbctl cannot keep is told before the disk is erased; a failed enrollment no longer skips the log; the ISO says in `/etc/installer.json` where an installed machine keeps its keys.

What to do:
1. Copy the needed part to a scratch folder of your own: `mkdir -p /home/andreaaazo/.claude/jobs/85673138/tmp/mutants && cp -r /home/andreaaazo/Dev/monad/.claude/worktrees/secure-boot-enroll/monados/installer/program /home/andreaaazo/.claude/jobs/85673138/tmp/mutants/program` and one copy per mutant, so they can run in parallel.
2. Make SIX small faults, one per copy, each a plausible mistake (a value changed, a condition inverted, an element left out, an order swapped), spread over: `internal/firmware/firmware.go`, `internal/installation/enroll.go`, `installed.go`, `installation.go` (the `follow` loop and `late`), `cmd/installer/main.go` (the `choose` function), and one in the Nix part `installer/iso/program.nix` (for that one, reason from `installer/iso/tests.nix`, or evaluate it in a scratch copy of the whole repo made with `git worktree`-free `cp -r`; do not run the whole suite if it takes more than two minutes). Choose the faults you think are MOST likely to survive, never the obvious ones.
3. Run the Go tests on each: `cd <copy> && PATH=/home/andreaaazo/.local/share/mise/installs/go/1.27.5/bin:$PATH CGO_ENABLED=0 GOTOOLCHAIN=local go test ./...` (a few seconds each). Check first that the unchanged copy passes.
4. For each fault: the file and line, the exact change as a small diff, and the name of the test that failed with its message, or "survived". For a survivor, say in one sentence what would go wrong on a real machine, and what test would kill it.

Rules: no `WebFetch`; no virtual machine and no long test; never run `sbctl enroll-keys` or `sbctl reset`, nor write under `/sys`; never touch other processes; write only under `/home/andreaaazo/.claude/jobs/85673138/tmp/mutants`. This is a zsh shell: unquoted globs that match nothing fail. Finish in about five minutes. Reply with the table of the six faults, at most 400 words.

Then, after the usage limit:

You were stopped by a usage limit after the baseline: go on with the mutation trial from there, with the same task and rules.
State of your scratch folder `/home/andreaaazo/.claude/jobs/85673138/tmp/mutants`: `program/` is your copy. Check first with `diff -r` that it equals `/home/andreaaazo/Dev/monad/.claude/worktrees/secure-boot-enroll/monados/installer/program`, and copy it again if not. The folder `monados/`, `mutate.py`, `kill.py`, `gotest.sh`, `restore.sh` and the `nix-*.log` files belong to an older trial of another version of the code: do not use them, and leave them there.
Make the six faults, one copy each (`m1` to `m6`), run them in parallel, and for the Nix one evaluate `installer/iso/tests.nix` in a scratch copy of the current worktree, or reason from it and say so. These faults were already tried and killed, so choose others: ignoring lists sbctl cannot keep; the size of a hash or the header of a list ignored; not skipping a key already held; the machine's own key counted as another monadOS; the backup number fixed at 1; the disk not closed, or closed with the cancelled context; the host of the disk not checked; one key held taken as both; `late` removed, or its error dropped; the repair not named in the error.
Reply with the table of the six faults (file and line, the change, the test that failed or "survived", and for a survivor the harm on a real machine and the test that would kill it), at most 400 words.

### Reply

**All six faults survived.** The unchanged copy passes the Go tests and the five ISO tests. For each fault I wrote a killing test in scratch: it passes on the clean code and fails on the fault, so none is equivalent. Only the ISO tests ran for M6. The worktree was not touched.

| # | Place (`installer/`) | Change | Harm on a real machine | Test that kills it |
| --- | --- | --- | --- | --- |
| M1 | `program/internal/firmware/firmware.go:197` | `if !known \|\| size(lists, 1) != 0 { return false }` → `kept = known && size(lists, 1) == 0`, with `return kept` at the end: the last list decides | A db with an unkeepable list before a normal one reads Ready: sbctl refuses or cuts that list after the erase | The foreign list **before** the shipped db gives `Foreign`; today's tests only append it |
| M2 | `program/internal/installation/enroll.go:203` | `!errors.Is(makeErr, fs.ErrExist)` → `makeErr == nil` | `backup/` exists and the disk is full or read-only: endless loop, and Ctrl-C does nothing (the loop ignores the context) | `backup/` with mode 0500: `Enroll` gives `fs.ErrPermission` |
| M3 | `program/internal/installation/installed.go:105` | `State == firmware.Locked` → `State != firmware.Ready` | Setup Mode, both own keys held, dbx lost: it says "already holds the keys" and exits 0, but no PK is enrolled | dbx deleted, both own keys held: `errUnchanged` |
| M4 | `program/internal/installation/installation.go:214` | `todo.log.ErrorContext(ctx, "late", …)` removed | The kept log lacks the reason when no program failed (backup not written); program errors are logged elsewhere | A real log handler on `paths.Log`, `enroll-keys` refused: the kept `installer.log` holds "starts with Secure Boot off" |
| M5 | `program/cmd/installer/main.go:157` | `case enrollAction: return installer.Enroll` removed | **`installer enroll HOST` runs `Install`**: only the typed confirmation stands before the erase | `choose(…, enrollAction)` with a person whose `Say` fails: the error starts with "open the disk: " |
| M6 | `iso/program.nix:57` | `pkgs.sbctl` removed | `install` fails at the keys of the boot, **after the erase**; `enroll` fails too | As for age: `lib.elem iso.pkgs.sbctl (program null).environment.systemPackages` |

**Seen before the merge?** No unit test sees any. By reading `vm-test/steps.py` (not run), the VM test would catch M5 and M6, but it runs after the merge. I saw nothing there for M1 to M4.

**Notes**
- By harm, first M5, M6 and M1.
- M6 is not in this diff: the line dates from #161, but `enroll` needs it. The new `installed` values are pinned exactly by their test.
- M1 is close to the "lists ignored" fault already killed, but differs: only the order of the lists reveals it.
- I picked the faults by reading the tests for gaps, so six of six is not a survival rate for the suite.

The killing tests are `k_*.go.txt` in `/home/andreaaazo/.claude/jobs/85673138/tmp/mutants`: drafts, not linted.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 | Accepted | rerun: three cases of the test fail | `held:` `.claude/skills/revisiona/checklist.md`, "A fixture never gives the value that the fault would give" |
| M2 | Accepted | rerun: the test never ends, stopped at 10 seconds | `held:` `claude_docs/principles.md`, 5, "Every failure is handled and reported" |
| M3 | Accepted | rerun: the new case fails | `held:` `.claude/skills/implementa/SKILL.md`, "Each check that stands before a step with no way back" |
| M4 | Accepted | rerun: the test fails | `held:` `.claude/skills/revisiona/checklist.md`, "Which test fails when the change is reverted?" |
| M5 | Accepted | rerun: `enroll` fails, since it starts with the first step of `install` | `held:` the same line |
| M6 | Accepted | evaluated: `["sbctl"]`, not `[]` | `held:` the same line |

## Sources

- sbctl 0.18, `cmd/sbctl/enroll-keys.go`, `status.go`, `certs/certs.go`, and go-uefi,
  `efi/signature/`; systemd 262.2, `systemd-hibernate-clear.service`; the test driver of
  nixpkgs `23bf3288`; OVMF 202611; cryptsetup 2.8.8: read or run on 2026-12-22.
- Runs of `monados.yml` on `main`, 2026-12-22, for the time of `ISO`.
- Not verified: the firmware of a real PC.
