<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of secure boot, 2026-12-22

- Skill: /implementa
- Commit read: `23856ed`, the branch `worktree-secure-boot-enroll`, in
  `.claude/worktrees/secure-boot-enroll`.
- Renamed since: ADR 0050 is 0061, 0051 is 0062, `2026-12-22-changes-6.md` is `-8`.

## Agreed

- `claude_docs/reports/reviews/2026-12-22-changes-7.md`, findings 1 to 6, all of them.
- Level: full, as its review: the keys of the firmware.

## Points

Paths under `installer/`. "Go" and "nix-unit" failed on the revert of the change.

| # | Done | Door | Proof |
| --- | --- | --- | --- |
| 1 | the steps for a former monadOS: the PK alone once its two keys are out; the factory keys only when it no longer starts, with what they drop (`enroll.go`) | two-way | Go: 2 reverts |
| 2 | `enroll` says the layout of the stick, from `keyMap` of `installer.json`, and `loadkeys`; the release too, where the disk is opened by hand | two-way | Go: 1 revert; nix-unit: 1; VM |
| 3 | "is lost when the machine turns off" only when no log is on the disk (`ErrLogKept`, `main.go`) | two-way | Go: 3 reverts |
| 4 | a new state, `Enrolled`, before a list sbctl refuses (`firmware.go`) | two-way | Go: 3 reverts |
| 5 | the release: a monadOS that starts with Secure Boot off may lack its keys in the firmware, "see below" | two-way | read as printed |
| 6 | `test:iso` runs `sudo sbctl status` as the person, with the password | two-way | VM: without `sudo` it is not seen |

- Otherwise than the review said, in 1: the `cmp` is gone, not made to read dbx too. With
  the keys of the former monadOS still in db, it always differs from `dbDefault`, so it warned
  of nothing. The text says the loss instead.
- In 2, a first text said "stop with Ctrl+C": in the VM it left the terminal with no echo. The
  text now lets cryptsetup refuse three times, which ends it cleanly.
- Red in `ISO`: `status=[1]` never printed.
- Each of the 45 changed lines of the program undone alone: a test fails for 12, the build
  for 31, one is the same as before. `main.go:163`, which ties the hint to a real failure, no
  test holds: `execute` starts from `/etc/installer.json`.

## Mutation trial

| # | Fault | Result |
| --- | --- | --- |
| M1 | another name for `keyMap` in the program | survived; killed by `TestEnrollReadsWhatTheISOWrites` |
| M2 | no hint on the log | survived; killed by `TestOnlyALogThatIsNotKeptIsLost`, on the whole error |
| M3 | an emptied firmware before a refused list | survived; killed by `TestReadPutsAListSbctlRefusesBeforeTheKeysOfTheMakerThatAreLost` |
| M4 | the layout said after the passphrase | killed, by chance; now by `TestEnrollClosesWhatItOpened` too |
| M5 | the layout of the reference, not of the ISO | killed by `testSaysOnWhichLayoutItTypes` |
| M6 | a failed `enroll` says that its log is kept | survived; killed by `TestEnrollClosesWhatItOpened` |

## Surface

- None: no file under `modules/`, `core/` or `roles/` changed. `installer.json`, on the ISO,
  gains the name of a layout.

## Rollout

- By the ISO and the text of the next release. No machine runs monadOS today.
- After it: `sudo sbctl status` says "Secure Boot: Enabled".
- Signal to roll back: "Access Denied" at the start: Secure Boot off, then the steps.

## Checks

- Fast checks: exit 0. Unit tests: exit 0, nix-unit 173/173; the package builds.
- Only CI: job `ISO` of `monados.yml`, the whole installation; this adds about 30 seconds.

## Verified

- In the small VM, 74 seconds, with the real program, sudo-rs, cryptsetup and OVMF: `status`
  as the person; `root` asked again for the password; three refusals, the echo still on,
  `loadkeys it` and `de_CH-latin1`; then `enroll`, and the keys in the firmware. Secure Boot
  was off there, so it read "Disabled".
- Not verified: `test:iso` whole; a real keyboard and firmware.
- Open point, new, in `installer.md`: Ctrl+C at any passphrase, `install` included, leaves the
  echo off: the program kills cryptsetup at once.
- For `/consegna`: `main` holds another ADR 0050 and another `2026-12-22-changes-6.md`, and
  conflicts in `claude_docs/code/tests.md` and in the register of the ADRs.

## Way back

- Revert the commit: texts, an order of checks and tests; no data and no key changes.

## Independent critique

- Level: full, because it changes the keys of the firmware; it makes the fixes of a review
  "ready with fixes", so no critic of `/revisiona` reads it next.
- Mutation trial: general-purpose. Count: 6 mutants: 2 killed, 4 survived: 4 accepted, 0 rejected. Cost: 124,925 tokens, 2 minutes.

### Brief

A mutation trial, as "Subagents" of `/home/andreaaazo/Dev/monad/.claude/worktrees/secure-boot-enroll/monados/claude_docs/critique.md` says. Read first, in that worktree, `monados/CLAUDE.md` and that section.

The work: the uncommitted change of the worktree, read with `git -C /home/andreaaazo/Dev/monad/.claude/worktrees/secure-boot-enroll diff HEAD` (new files are in it). It answers the six findings of `monados/claude_docs/reports/reviews/2026-12-22-changes-7.md` (section "Findings"): the installer of monadOS, a Go program run from a NixOS ISO, adds the keys of a machine to its Secure Boot firmware. The code is in `monados/installer/program/` (`internal/firmware/firmware.go`, `internal/installation/{enroll,installed,installation,image}.go`, `cmd/installer/main.go`) and `monados/installer/iso/program.nix`.

What to do: in your own scratch copies, make four to six small faults in the lines this change adds or changes (a value changed, a condition inverted, an element left out), one fault per copy, each one that a real mistake could make and that would harm a person at a real PC; run the unit tests on each; say which test failed, or "survived". Choose the faults most likely to survive: read the tests for gaps first. These are already tried, so choose others: the case `Enrolled` removed or put after the refused list; the layout left out of the text; the hint printed always; `ErrLogKept` never joined; the old text on the factory keys.

How: copy `monados/installer/program` to `/home/andreaaazo/.claude/jobs/85673138/tmp/mutants2/m1` … `m6`, and run in each `PATH=/home/andreaaazo/.local/share/mise/installs/go/1.27.5/bin:$PATH CGO_ENABLED=0 GOTOOLCHAIN=local go test -timeout 20s ./...`, in parallel; first run it on an unchanged copy. For a fault in Nix, copy `monados/installer` and evaluate the attribute of `iso/tests.nix` that covers it: that file is a function of `lib`, `machine` and `nixosSystem`; a flake to take them from is `git+file:///home/andreaaazo/Dev/monad/.claude/worktrees/secure-boot-enroll?dir=monados` (`inputs.nixpkgs.lib`, `nixosModules.default`), `machine` being `_: lib.nixosSystem { modules = [ flake.nixosModules.default <the copy>/iso/reference.nix ]; }`; Nix needs `--extra-experimental-features 'nix-command flakes'` and `--impure`.

Rules: nothing written in the worktree or in `/home/andreaaazo/Dev/monad`; no virtual machine, no test past a minute; nothing that touches the firmware or the disks of this PC (never run `sbctl`, `cryptsetup` or `mount` on it); no WebFetch; do not enter a copy of the whole repo (mise refuses its untrusted file).

Reply with a table of the faults: number M1…, file and line, the change, the test that failed or "survived", and for a survivor the harm on a real machine and the test that would kill it. At most 400 words.

### Reply

Six faults: four survived, two were killed. The unchanged copy passes. Each survivor also passes `golangci-lint` 2.16.0 with the repo's config, and nothing in `steps.py` checks these texts. Go paths are under `monados/installer/program/`.

| # | File and line | Change | Result |
| --- | --- | --- | --- |
| M1 | `internal/installation/image.go:20` | tag `json:"keyMap"` → `json:"layout"` | **survived** |
| M2 | `cmd/installer/main.go:146` | `hintFor(actionErr)` left out of the error | **survived** |
| M3 | `internal/firmware/firmware.go:150-153` | case `Emptied` put before `Foreign` | **survived** |
| M4 | `internal/installation/installed.go:43` | layout said after `cryptsetup open` | killed: `TestEachActionStartsWithItsOwnStep/enroll` |
| M5 | `monados/installer/iso/program.nix:31` | `config.console` → `reference.config.console` | killed: `testSaysOnWhichLayoutItTypes` (got a store path, not `us`) |
| M6 | `internal/installation/installation.go:134` | `late: true` on the enroll step of `Enroll`, as in `Install` | **survived** |

M6 is on a line the diff does not touch, but the diff makes it harmful: `follow` now adds `ErrLogKept` to every late failure.

**Harm, and the test that kills it.** I ran each test in scratch: it fails on its fault and passes on the unchanged code.

- **M1:** the stick says it types as a `""` keyboard, so finding 2 is back: a right passphrase is refused with no useful hint. No Go test calls `Decode`; the tests fill `Image.KeyMap` by hand. Test: `Decode([]byte(`{"keyMap": "us"}`))` gives `KeyMap == "us"`.
- **M2:** after any failure, nobody is told that the log exists and is lost at power-off. `hintFor` is tested, its only call is not: `execute` stops at `/etc/installer.json`. Test: move the line into a function, such as `stopped(arguments, actionErr)`, and check that its text ends with `logHint`. This needs a small change to the code.
- **M3:** in Setup Mode, with no dbx and a list sbctl refuses, the person is told to restore the factory keys, delete the PK and start again. If the list is still there, the next run says that Secure Boot can only stay off. No key is written. Test: a row in `TestReadSaysWhetherTheFirmwareTakesAKey`, dbx deleted and `Kind("k"×16, "a key")` added to db, wants `Foreign`.
- **M6:** a failed `installer enroll` says "the log is kept on the disk" and drops the hint, but that log is lost: finding 3 reversed. Test: in `TestEnrollClosesWhatItOpened`, fail if `errors.Is(machine.failure, ErrLogKept)`.

**M4 is killed by accident.** The test panics because `mute` has no `Talk`; every test in `internal/installation` passes. No assertion says that the layout comes before the passphrase. By reading, a `Talk` on `mute` that returns `errMute` would let M4 survive. A direct test: in the case "the passphrase is wrong", also check that the layout was said (not run).

Nothing was written in the worktree. Copies and logs: `/home/andreaaazo/.claude/jobs/85673138/tmp/mutants2/`; the tests that kill are in `killers/`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 | Accepted | rerun: the new test fails | `held:` `.claude/skills/revisiona/checklist.md`, "Which test fails when the change is reverted?" |
| M2 | Accepted | rerun: the test, now on the whole error, fails | `held:` the same line |
| M3 | Accepted | rerun: the new test fails | `held:` `.claude/skills/implementa/SKILL.md`, "has a test for each state that must stop it" |
| M6 | Accepted | rerun: its case "a key is not added" fails | `held:` `.claude/skills/revisiona/checklist.md`, as M1 |

- That line was `held:` in four earlier reports, so it asks the next rung. Proposal, for
  `/implementa`, "Write and prove": "Each line of code the change adds or edits is undone alone
  in a scratch copy: a test fails for each, or the report names the line." The user:
  "Aggiungila (Recommended)". Written, and followed in this run.

## Sources

- sudo-rs 0.2.16, `sudo.8`, `--reset-timestamp`; cryptsetup 2.8.8, `src/utils_password.c`;
  `console.nix` of nixpkgs `23bf3288`; kbd 2.9.0: read or run on 2026-12-22.
- Not verified: what a real firmware does with dbx when it restores its keys.
