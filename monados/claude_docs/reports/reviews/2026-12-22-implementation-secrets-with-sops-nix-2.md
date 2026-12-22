<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of secrets with sops-nix, 2026-12-22

- Skill: /implementa
- Commit: b56de66

## Agreed

Increment 5, "Enrollment", the last of `claude_docs/reports/designs/2026-12-20-secrets-with-sops-nix-4.md`, which answers a second review. Level: full, because it handles keys and secrets and the key of the owner is a one-way door.

## Points

1. The plan. Done, two-way door. `modules/secrets/plan.nix`, `flake-modules/secrets.nix`. It reads every `*.sops.json` of monados. `files.nix` takes the reading and the checks of a file out of `values.nix`, for both. `flake-modules/lib.nix` declares `flake.lib`: flake-parts refuses it from two modules.
2. `secrets:sync` and `secrets:check`, in `check`. Done, two-way door, changed: the variables are un-exported, not unset, since `unset` stops on an inherited `BASHOPTS` (reproduced).
3. `secrets:owner`. Done, one-way door once run: two copies, a tested recovery, the user's yes in ADR 0028. Changed: it publishes with `mv --no-clobber`, since FAT and exFAT, as on a USB stick, have no hard link and `ln` fails. It also refuses a copy inside the repo.
4. The runbook. Done: in `scripts/secrets/sync --help`, which the test runs as printed.
5. The messages of the installer, of the warning and of `check.sh` name `task secrets:sync`. Done.
6. `scripts/secrets/test_secrets.py`, 10 tests in 20 seconds, so no task of its own; ADR 0050.
7. `owner.pub`. Not done: only the owner can make it, since the passphrase is theirs. The plan refuses the first real file without it; an open point says so.

Each new test failed in scratch on its own fault: 20 faults, one or more for each test, then the six below. Not real in the Python test: `sudo`, the path of the machine key, the flags that turn flakes on, and the hosts, which are data. `testPlansTheValuesOfAMachine` reads an evaluated machine instead.

## Mutation trial

By a general-purpose subagent, M, on the unit tests of the slice and the Python test. All six survived; each was run again, on the same edit, with the test added for it.

| Mutant | Killed by |
| --- | --- |
| M1 a host with the key of the owner is accepted | `testRefusesTheKeyOfTheOwnerInAHost` |
| M2 a value in clear beside an encrypted one is accepted | `testRefusesAValueInClearBesideAnEncryptedOne` |
| M3 the plan reads every `.json` | a `facter.json` in the scratch repo: seven failures |
| M4 a copy at the root of the monorepo is accepted | `test_a_copy_stays_out_of_the_repo_and_is_not_the_other` |
| M5 a refused plan exits 0 | `test_a_host_without_its_key_fails_the_check` |
| M6 `owner.pub` is written before the copies | `test_a_file_made_meanwhile_is_kept_and_no_owner_is_written` |

The last test also kills `mv` without `--no-clobber`.

## Surface

| System | What | Threat | Test |
| --- | --- | --- | --- |
| machine | none: `vader` is the same derivation before and after | – | – |
| PC | the key of the owner, decrypted for a sync, in the memory of the script and the environment of sops | a stray key; a program that inherits it | `test_sops_gets_the_key_of_the_owner_alone` |
| CI | `secrets:check`, in the job Checks, with no key | – | – |

## Rollout

- No machine changes; the tasks are on the PC after the merge.
- Then the owner runs, in `monados/`, `task secrets:owner -- <copy on the PC> <copy on a stick>`, and commits `modules/secrets/owner.pub`: before the first secret, which the keyboards bring.
- Check: the script ends with the three paths, and `task secrets:check` says that every file is encrypted for its readers.
- Back, while no file is encrypted: remove both copies and `owner.pub`.

## Checks

- The unit tests: 181 of 181 of nix-unit, with the Python, Go and script tests.
- The fast checks: "all checks passed!", `secrets:check` included.
- Only CI: the job Test, on a runner with no terminal; `test:slice` and `test:iso` after the merge, which this change does not touch but in a message.

## Verified

- Through a terminal: the tasks, with a path that holds a space; Ctrl-C at the last prompt, exit 130 and nothing left; an empty passphrase, which age makes and shows; a prompt with no answer, stopped by the limit.
- The wiring on `vader`, with a value added in scratch: the plan adds the host and the owner, and removes the other key.
- Not verified: a real USB stick; the runbook on a real machine.

## Way back

Revert. After `secrets:owner` has run, the copies stay valid for the `owner.pub` in Git.

## Independent critique

- Level: full, because it handles keys and secrets, and the key of the owner is a one-way door.
- Critic: none in this run; at the full level the two critics of `/revisiona` read the code.
- Count M: 6 mutants: 0 killed, 6 survived and accepted, each with the test that kills it. Cost: 92754 tokens, 4 minutes.

### Brief

> You run a mutation trial on a change to monadOS (a NixOS flake). Read first: /home/andreaaazo/Dev/monad/.claude/worktrees/secrets-enrollment/monados/CLAUDE.md, and the section "Subagents" of /home/andreaaazo/Dev/monad/.claude/worktrees/secrets-enrollment/monados/claude_docs/critique.md.
>
> The work: the worktree W=/home/andreaaazo/Dev/monad/.claude/worktrees/secrets-enrollment, project in W/monados. The change under trial is staged, not committed: `git -C W diff --cached`. Its code: `monados/modules/secrets/plan.nix`, `files.nix`, `values.nix`, `monados/flake-modules/secrets.nix`, and the scripts `monados/scripts/secrets/owner` and `monados/scripts/secrets/sync`. Its tests: `monados/modules/secrets/tests.nix` and `monados/scripts/secrets/test_secrets.py`. Read these files whole.
>
> The trial: make 6 small faults in that code (a value changed, a condition inverted, an element left out), never in a test: two in the Nix files, one in the wiring `flake-modules/secrets.nix`, three in the two scripts. Choose the ones you think the tests are most likely to miss and that would hurt the owner most. Make each in its own copy, run on it the checks below, and return for each mutant: its exact edit (a diff), and the check that failed with its reason, or "survived".
>
> How, exactly:
> - Never edit anything in W or in /home/andreaaazo/Dev/monad. Work only in scratch copies: `C=/home/andreaaazo/.claude/jobs/b87f26dc/tmp/mutation-enroll`; for each mutant N, `mkdir -p $C/N && cp -a W/monados $C/N/`, then work in `$C/N/monados`. Delete nothing: leave the copies there.
> - Check 1, about 10 seconds: `/nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake "path:$C/N/monados#lib.tests.secrets"`. Lines starting with ❌ or ☢️ name a failed test; the last line gives "N/M successful".
> - Check 2, about 20 seconds: `/nix/store/phzh0ymkfypfmmcgcdmj6rhd73iypiax-python3-3.14.10/bin/python3 -I -B -m unittest discover --start-directory "$C/N/monados/scripts/secrets"`.
> - Run both checks on every mutant, at most five commands at a time in parallel, so that the whole trial takes a few minutes.
> - First both checks on a copy with no fault: all must pass.
> - For each mutant: apply the edit, verify with grep that the fault is really in the file (an edit that did not apply proves nothing: redo it), run, record.
> - No long test (no VM test, no `task test`), no WebFetch.
>
> Reply in at most 350 words: the baseline, then a table: mutant | edit | result (failing check and reason, or survived), then for each survivor one line on why no test sees it.

### Reply

> **Baseline** (no fault): check 1 34/34, check 2 8/8.
>
> **All 6 mutants survived**: check 1 gave 34/34 and check 2 gave 8/8 on each. I confirmed each fault is in its file and, with a probe against the clean copy, that each changes behaviour.
>
> | # | Edit | Effect in the probe |
> | --- | --- | --- |
> | 1 | `plan.nix:51` `(lib.attrNames keys)` → `(lib.attrNames (keysOf installed))` | a host with the owner's key is accepted |
> | 2 | `files.nix:42` `lib.all (` → `lib.any (` | a file with one encrypted and one plaintext value is accepted |
> | 3 | `flake-modules/secrets.nix:8` `hasExt "sops.json"` → `hasExt "json"` | the plan refuses the real repo: `facter.json`, `reference.json` "not encrypted" |
> | 4 | `owner:200` `resolve_copies "${root_dir}"` → `"${module_dir}"` | a copy of the private key at the monorepo root passes the public-repo guard |
> | 5 | `sync:175` `die 1` → `die 0` | a refused plan exits 0, so `secrets:check` is green |
> | 6 | `owner:236-238` `publish` of `owner.pub` moved before the two copies | a copy that fails to publish leaves `owner.pub` written |
>
> **Why no test sees it**
> 1. `testRefusesOneKeyForTwoHosts` compares two hosts, never a host with the owner.
> 2. Every test file holds values that are all encrypted or all plain, never mixed.
> 3. The fixture repo has no other `.json` file. The fast checks should catch it: I evaluated `lib.secrets.plan` on the real tree and it fails, but did not run `task secrets:check`.
> 4. The only "inside" copy tried is `monados/owner.age`, never one in the repo above `monados/`.
> 5. No test runs `sync` with a plan that nix refuses (missing `key.pub`, shared key). `refusal` tests only the Nix side.
> 6. No test makes a publish fail after the prompts: `require_new` stops every existing file first.
>
> **Tests that would kill them**
> - 1: a host with key `age1pq1owner`.
> - 2: a file with one encrypted and one plain value.
> - 3: a plain `.json` in the fixture.
> - 4: a copy at `self.work / "repo/owner.age"`, expecting 73.
> - 5: `sync --check` with a host's `key.pub` removed, expecting 1.
> - 6: create the second copy during the prompt, expect 73 and no `owner.pub`.
>
> Copies, logs and probes: `/home/andreaaazo/.claude/jobs/b87f26dc/tmp/mutation-enroll` (`0` is clean). I edited nothing in the worktree.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 to M6 | Accepted | the same edits, run again: each fails on the test of "Mutation trial"; the clean copy passes 36 of 36 and 10 of 10 | – |

### To decide

None.

## Sources

Read on 2026-12-22: sops 3.13.3 (`cmd/sops/rotate.go`, `cmd/sops/main.go`, `age/keysource.go`); age 1.4.0 (`cmd/age/age.go`, `cmd/age-keygen/keygen.go`, `internal/term/term.go`); flake-parts of `flake.lock` (`modules/flake.nix`); Linux v7.0 (`fs/fat/namei_vfat.c`, `fs/exfat/namei.c`, `fs/namei.c`); coreutils 9.7 (`NEWS`), for the exit status of `mv --no-clobber`, which changes between versions. Tools: "the fast checks", "the unit tests" and "the docs" of `CLAUDE.md`, `task fmt`, nix-unit, `gh`.
