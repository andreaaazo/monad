<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of secrets with sops-nix, 2026-12-21

- Skill: /implementa
- Commit: bbd4ad8

## Agreed

Increment 2, "the key", of `claude_docs/reports/designs/2026-12-20-secrets-with-sops-nix-4.md`. Level: full: keys, the installer and the persistence are critical parts, and a machine key is a one-way door.

## Points

1. Done. `monad.host.recipient`: `hosts.nix` gives `hosts/<name>/key.pub`, the test module and the reference `null`; the schema of the installer skips it. Changed from the design: its `nullOr` drops its empty value, which the module system returns for an option nobody defines (`lib/modules.nix:1444`, reproduced on vader). Each of its three tests failed before its line. Two-way door.
2. Done. `nix/plan.nix` exports `key` and `persistence`; its test failed before, "attribute 'key' missing".
3. Done. The installer: `install` removes the copy's `key.pub` first; after disko it checks `/proc/self/mountinfo`, then writes the key as the design says; `prepare` makes none. Each Go test failed in a scratch copy without its line: the key step, the removal, the mount check, `os.MkdirAll`, `prepare` removing the key, no `chmod`, no `-pq`, the old message. One-way door: each machine installed from now has a key, never overwritten; its plan is the design's (ADR 0028).
4. Done, changed: the last message asks to send `key.pub`; `task secrets:sync` waits for increment 5, which adds the task. An open point of `claude_docs/code/modules/secrets.md` binds it.
5. Done. `age` on the ISO, `installer/iso/program.nix`: `testCarriesAgeForTheKeyOfTheMachine` failed without it.
6. Done. `test:iso` checks the key before the reboot. Its command ran on a copy of the repo with a real key: "andreaaazo 400 andreaaazo 700"; with another key, nothing, so the wait times out red.
7. Done. `hosts/vader/key.pub`, a post-quantum key whose private half only crossed a pipe; `../REUSE.toml` licenses `hosts/*/key.pub`.
8. Done, from the mutation trial: `TestThePlanReadsTheNamesThatNixGives` ties the JSON names of the plan in Go to the attributes `nix/plan.nix` gives, both ways; a renamed `persistence` on either side failed it. Two-way door.
9. Done. The description of `monad.secrets.keyFile` says what the installer writes, as the open point of increment 1 asked; `docs/options.md` rewritten by the docs.

Docs: `installer.md` (its open point of `os.MkdirAll` closed), `hosts.md`, `contracts.md` (two asides of a trial dropped to fit 800 words), `flake-modules.md`, `modules/secrets.md`, the map of `CLAUDE.md`.

## Mutation trial

By a general-purpose subagent, M, in a scratch copy taken before the formatting and the lint fixes, which change no behaviour.

| Mutant | Result |
| --- | --- |
| N2 the empty value of `recipient` back | killed: `testNeedsEveryHostToSayItsKey` |
| N3 `recipient` asked by the schema | killed: `testAsksOnlyWhatAHostFileMaySay` |
| N4 `recipient` not given by `hosts.nix` | survived the unit tests; the fast checks refuse vader: "was accessed but has no value defined" (rerun); `test:iso` reads the value |
| G1 the mount check after the password | killed: `TestInstallRefusesAPersistenceThatIsNotMounted` |
| G2 the JSON name of `persistence` changed in Go | survived: the mount check read `/mnt` and passed; killed by point 8 |
| G3 `os.MkdirAll` for `keys/` | killed: `TestInstallNeverReplacesAKey` |

## Surface

| System | Entry | Need | Threat | Test |
| --- | --- | --- | --- | --- |
| ISO | `age` and `age-keygen` | make the key offline | none listens; pinned nixpkgs | `testCarriesAgeForTheKeyOfTheMachine` |
| machine installed | `/persist/keys/age.txt`, `root` 0o400 in 0o700, on LUKS | decrypt its secrets | another account; the log, which gets only "Public key:" (age `keygen.go:153-158`) | Go tests; `test:iso` |
| repo | `key.pub` | the recipients | none: a public half | `test:iso` |

vader's system is the same derivation before and after, `5zn0684w…-nixos-system-vader-27.05.20261216.23bf328.drv`.

## Rollout

The weekly release brings a new ISO; a machine gets its key at its next install. No running machine changes. After an install: `sudo stat --format '%U %a' /persist/keys/age.txt` gives `root 400`. Back: the ISO of the release before, when an install stops at the mount check or the key.

## Checks

- The unit tests: 113 of 113, and the Go tests of the installer, 14.
- The fast checks: all pass.
- Only CI: `test:iso`, after the merge; a red one waits 15 minutes on `key=[root 400 root 700]`. The size of the ISO, under 2 GiB.

## Verified

- age 1.4.0, the pinned one: `-pq` true by default, `--output` with `O_EXCL` at 0o600 (`cmd/age-keygen/keygen.go:70,112`).
- `nix eval --raw` of `monad.host.recipient` gives the store path of `key.pub` (reproduced on vader).
- Not verified: a real machine; the growth of the ISO.

## Way back

Revert: the keys of machines installed meanwhile stay, unused, since no secret is declared.

## Independent critique

- Level: full, because it holds keys and the installer, critical parts, and a key is a one-way door.
- Critic: none in this run; at the full level the critics of `/revisiona` read the change next.
- Count M: 6 mutants: 4 killed, 2 survived: 1 accepted with the test that kills it, 1 rejected with the check that sees it. Cost: 73775 tokens, 5.1 minutes.

### Brief

> You run a mutation trial on a change to monadOS (a NixOS flake with a Go installer). Read first: /home/andreaaazo/Dev/monad/.claude/worktrees/secrets-machine-key/monados/CLAUDE.md, and the section "Subagents" of /home/andreaaazo/Dev/monad/.claude/worktrees/secrets-machine-key/monados/claude_docs/critique.md.
>
> The work: the worktree W=/home/andreaaazo/Dev/monad/.claude/worktrees/secrets-machine-key, project in W/monados. The change under trial is uncommitted: `git -C W diff HEAD` plus the new file `monados/hosts/vader/key.pub`. Read the diff whole. Its code: `contracts/host/default.nix` (the field `recipient`), `flake-modules/hosts.nix`, `tests/default.nix`, `installer/iso/reference.nix`, `installer/program/schema.nix`, `installer/program/internal/installation/nix/plan.nix`, `installer/iso/program.nix`, and the Go files `installer/program/internal/installation/{install.go,installation.go,prepare.go}`.
>
> The trial: make 4 to 6 small faults in that code (a value changed, a condition inverted, an element left out, a step moved), one at a time, spread over the Nix and the Go parts, and for each run the unit tests of its part, then restore. Return for each mutant: its exact edit (a diff), and the test that failed with its reason, or "survived".
>
> How, exactly:
> - Never edit anything in W or in /home/andreaaazo/Dev/monad. Work only in a scratch copy: `C=/home/andreaaazo/.claude/jobs/f04e20d0/tmp/mutation-key`; `mkdir -p $C && cp -a W/monados $C/` (W's working tree, with the uncommitted change), then work in `$C/monados`.
> - The Nix unit tests: `cd $C/monados && /nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake "path:$C/monados#lib.tests"`. Lines starting with ❌ or ☢️ name a failed test; the last line gives "N/M successful".
> - The Go tests: `cd $C/monados/installer/program && go test ./internal/installation/`.
> - First run both unmutated: all must pass (note the counts).
> - For each mutant: back the file up, apply the edit, verify with grep that the fault is really in the file (an edit that did not apply proves nothing: abort and redo it), run, record, restore from the backup and verify with diff that the file is identical to before.
> - No long test (no VM, no ISO build, no `task test`), no WebFetch.
>
> Reply in at most 300 words: the baseline counts, then a table: mutant | edit | result (failing test and reason, or survived).

### Reply

> I ran 6 mutants: 4 were killed and 2 survived. Every file was restored and checked with diff against its backup. I edited nothing in W.
>
> **Baseline:** nix-unit 113/113 successful. `go test ./internal/installation/` ok (13 tests).
>
> W was changed after I copied it, with formatting and lint edits only: line wraps, an `ageKeygen` const in `install.go`, and the tests. The trial ran on my copy, which behaves the same.
>
> | Mutant | Edit | Result |
> | --- | --- | --- |
> | N2 | `contracts/host/default.nix`: `uniq (nullOr path // { emptyValue = { }; })` → `uniq (nullOr path)` | Killed: `contract.testNeedsEveryHostToSayItsKey`, "Expected error, but no error was caught" |
> | N3 | `installer/program/schema.nix`: `"recipient"` removed from the `removeAttrs` list | Killed: `installer.testAsksOnlyWhatAHostFileMaySay`, `recipient` now in the field names |
> | N4 | `flake-modules/hosts.nix`: line `recipient = dir + "/key.pub";` deleted | Survived (113/113) |
> | G1 | `installation.go`: step `checkMounted` moved after `writePassword` | Killed: `TestInstallRefusesAPersistenceThatIsNotMounted`, "something was written under the persistence root" |
> | G2 | `prepare.go`: `` `json:"persistence"` `` → `` `json:"persistenceRoot"` `` | Survived |
> | G3 | `install.go` `writeKey`: `os.Mkdir` → `os.MkdirAll` | Killed: `TestInstallNeverReplacesAKey`, "Install() did not stop at the key: <nil>" |
>
> **Survivors:**
> - **N4:** nothing in Nix reads a real host's `recipient`, so the host evaluation in the fast checks passes too. Only the installer VM test sees it, in CI: `steps.py` `KEY` runs `nix eval …config.monad.host.recipient`, which fails with "accessed but has no value defined". A unit test that would kill it: assert that `nixosConfigurations.vader.config.monad.host.recipient` is `hosts/vader/key.pub`.
> - **G2:** `trial()` builds the plan JSON with `json.Marshal(plan{…})`, so the Go tags always match themselves, and nothing checks them against the names `plan.nix` emits. With the fault, `json.Unmarshal` ignores the `persistence` field. `Persistence` then becomes `""` and the checked root becomes `Target`, which is always mounted after formatting. The mount guard passes without a word. No job sees this, the VM test included, because the persistence is mounted there. A test that would kill it: have `trial()` answer `nix eval` with a JSON literal that uses `plan.nix`'s key names. The installer should also refuse unknown or empty plan fields.
>
> Scratch copy: `/home/andreaaazo/.claude/jobs/f04e20d0/tmp/mutation-key/monados`, backups in `../backup/`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| N2, N3, G1, G3 | Killed | the reply | – |
| N4 | Rejected: the fast checks see it | vader evaluated in scratch without the line: "The option `monad.host.recipient' was accessed but has no value defined"; "passes too" is refuted by the `deepSeq` of the contract. A unit test on vader would read `hosts/`, which unit tests never do | – |
| G2 | Accepted: point 8 | the test failed with the name changed in Go and in `nix/plan.nix`; a literal in `trial()` would drift from `plan.nix` | – |

### Rebuttal

None: the trial grades no finding.

### To decide

- Proposal, for the checklist of `/revisiona`, "Configuration and composition": "An option that each of its givers must set fails when one does not: a type with an empty value, as `nullOr`, gives that value without a word." It would have caught the type of `recipient`, which passed the design and its four reviews (point 1). Answer: add it (the user's yes, 2026-12-21); written with its source, as the checklist asks. Its case of `claude_docs/evals/` can be seeded, an option that one giver leaves out; not listed, since `claude_docs/skills.md` is past its budget and may not grow.

## Sources

Read on 2026-12-21: nixpkgs `23bf328` (`lib/modules.nix`, `lib/types.nix`); age 1.4.0 at `/nix/store/w7bdlrnznrds6bw7w3aaq2yyl9z0wd23-source`; nix-unit 2.35.1; Go 1.27.5 of `mise.toml`. Tools: "the unit tests", "the fast checks", "the docs" of `CLAUDE.md`, `task fmt`, `go test`, `nix eval`.
