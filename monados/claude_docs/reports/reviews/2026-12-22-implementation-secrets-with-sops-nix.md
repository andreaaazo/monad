<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of secrets with sops-nix, 2026-12-22

- Skill: /implementa
- Commit: 9101217

## Agreed

Findings 1 to 5 of `claude_docs/reports/reviews/2026-12-22-changes-2.md`, "ready with fixes", on increment 4 of `claude_docs/reports/designs/2026-12-20-secrets-with-sops-nix-4.md`. Level: full, the level of that review, which a run of its fixes keeps. No new review: ADR 0034.

## Points

Each is a two-way door. Each test below failed in scratch on its own fault, for the reason it names.

1. Done. `modules/secrets/check.sh`: for a missing or damaged key the message says that no reinstall is needed, and gives whole the command that makes a new key, by the store path of `age-keygen`, its folder included, then the one that prints the key to enroll. The test runs both commands as it reads them in the message, and the switch then goes on.
2. Done. `check.nix` and `check.sh` hold the script, taken out of `values.nix`; `check-test.nix`, the package `test-secrets-key` that `scripts/test/unit` builds, runs it on the declared key, another, a damaged one, an unreadable one and none, for the unit and for the switch, in two seconds. It fails on the four faults that survived the mutation trial of increment 4. The fragment of the switch became the option `--switch` of the script, so the same test sees it; `tests.nix` compares both places with the script built for the key and the path of the host. Any failure of the script itself is now 255, never the 1 that skips.
3. Done. `options.nix`, `values`: its description says what the key of the machine does at each start and before each switch; `docs/options.md` rewritten by the docs.
4. Done, changed: each message to the journal starts with its level, 4 for another key and 3 for a lost one. The review asked for it when `JOURNAL_STREAM` is set; without `--switch` instead, since that variable can reach the terminal of a person. `test:slice` looks for the warning with `--priority=warning`.
5. Done. The error of `age-keygen` is shown; the test asks for its reason in the three lost keys.

Docs: `modules/secrets.md`, `tests.md`, `flake-modules.md`; ADR 0033, "Confirmation", with the test before the merge.

## Mutation trial

By a general-purpose subagent, M, each mutant in its own scratch copy, on the test of the script and the unit tests as they were before the last four checks were added.

| Mutant | Result |
| --- | --- |
| M1 the switch and the unit exchanged | killed: `test-secrets-key`, "exits 0, not 1" |
| M2 the command to enroll makes a key instead | survived; killed by the test that runs it |
| M3 no coreutils | survived; killed by the run of `--help` |
| M4 another default path | survived; killed by the run with no `--key` |
| M5 the script compares with the trial key | survived, and `test:slice` cannot see it, since its host has that key; killed by `testChecksTheKeyBeforeTheSecretsAndASwitch`, now exact |
| M6 the switch check wired with a value not declared | killed: `testChecksNothingWithoutAValue` |

M5 would have made every real host skip its secrets. Each survivor was run again with its test, and failed.

## Surface

None on a machine of today: no host declares a value; vader is the same derivation before the work and after it. On a machine with a value the script is the one of increment 4, with coreutils beside age.

## Rollout

None: no machine changes.

## Checks

- The unit tests: 150 of 150, with `test-secrets-key`.
- The fast checks: "all checks passed!".
- Only CI, after the merge: `test:slice`, now with the level of the warning.

## Verified

- systemd 262.2: `SyslogLevelPrefix=` is true by default and reads the level of a line on stderr (`man/systemd.exec.xml`); a line with `<4>` had `PRIORITY` 4 in the review.
- nixpkgs `23bf328`: a check before a switch refuses it on any exit but 0 (`nixos/modules/system/activation/pre-switch-check.nix`); `writeShellApplication` with `inheritPath` and `runtimeEnv` (`pkgs/build-support/trivial-builders/default.nix`), as `modules/boot/seal.nix` uses it.
- Not verified: `test:slice`.

## Way back

Revert.

## Independent critique

- Level: full, because it keeps the level of the review it fixes.
- Critic: none; the fixes of a review "ready with fixes" are made with no new review (ADR 0034). The mutation trial reads them.
- Count M: 6 mutants: 2 killed, 4 survived and accepted, each with the test that kills it. Cost: 58735 tokens, 4 minutes.

### Brief

> You run a mutation trial on a change to monadOS (a NixOS flake). Read first: /home/andreaaazo/Dev/monad/.claude/worktrees/secrets-reinstall/monados/CLAUDE.md, and the section "Subagents" of /home/andreaaazo/Dev/monad/.claude/worktrees/secrets-reinstall/monados/claude_docs/critique.md.
>
> The work: the worktree W=/home/andreaaazo/Dev/monad/.claude/worktrees/secrets-reinstall, project in W/monados. The change under trial is uncommitted: `git -C W diff HEAD`. Its code: `monados/modules/secrets/check.sh`, `check.nix`, their test `check-test.nix`, and the wiring in `values.nix` (`ExecCondition=` of `sops-install-secrets`, `system.preSwitchChecks.secrets`), with its unit tests in `tests.nix`. Read these files whole.
>
> The trial: make 6 small faults in `check.sh`, `check.nix` and the wiring of `values.nix` (a value changed, a condition inverted, an element left out), never in a test, each in its own copy, and run on each the two checks below. Return for each mutant: its exact edit (a diff), and the check that failed with its reason, or "survived".
>
> How, exactly:
> - Never edit anything in W or in /home/andreaaazo/Dev/monad. Work only in scratch copies: `C=/home/andreaaazo/.claude/jobs/f04e20d0/tmp/mutation-check`; for each mutant N, `mkdir -p $C/N && cp -a W/monados $C/N/`, then work in `$C/N/monados`.
> - Check 1, about 2 seconds: `nix --extra-experimental-features 'nix-command flakes' build --no-link --print-build-logs "path:$C/N/monados#test-secrets-key"`.
> - Check 2, about a minute: `/nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake "path:$C/N/monados#lib.tests"`. Lines starting with ❌ or ☢️ name a failed test; the last line gives "N/M successful". Run it at most three at a time, and only for a mutant of the wiring or one that check 1 let pass.
> - First both checks on a copy with no fault: all must pass.
> - For each mutant: apply the edit, verify with grep that the fault is really in the file (an edit that did not apply proves nothing: abort and redo it), run, record.
> - No long test (no VM test, no `task test`), no WebFetch.
>
> Reply in at most 300 words: the baseline, then a table: mutant | edit | result (failing check and reason, or survived).

### Reply

> **Baseline** (no fault): check 1 passes (also with `--rebuild`), check 2 gives 150/150.
>
> 2 of 6 mutants were killed and 4 survived. I verified each edit by grep and diff.
>
> | Mutant | Edit | Result |
> | --- | --- | --- |
> | 1 | `check.sh:91` `-if [[ ${switch} == false ]]` `+if [[ ${switch} == true ]]` | Killed by check 1: "the another key, with [], exits 0, not 1" |
> | 2 | `check.sh:82` `-${MONAD_AGE_KEYGEN} -y ${key@Q} prints` `+${MONAD_AGE_KEYGEN} -pq ${key@Q} prints` | **Survived** (150/150) |
> | 3 | `check.nix:16` `-    pkgs.coreutils` | **Survived** (150/150) |
> | 4 | `check.nix:21` `-MONAD_KEY = keyFile;` `+MONAD_KEY = "/etc/age.txt";` | **Survived** (150/150) |
> | 5 | `values.nix:42` `-declared = key;` `+declared = trialKey;` | **Survived** (150/150) |
> | 6 | `values.nix:105` `-lib.mkIf (declared != { })` `+lib.mkIf (cfg.values != { })` | Killed by check 2: `secrets.testChecksNothingWithoutAValue`, `switch = true`, expected `false` (149/150) |
>
> **Why they survived**
> - **2:** no test runs the enroll command in the message. `age-keygen -pq FILE` exits 1 with "too many arguments".
> - **3:** no test runs `--help`. On the mutant it exits 255 with "cat: command not found"; the original exits 0.
> - **4:** check 1 always passes `--key`, and the unit tests match only the suffix of the command, so the default key path is never tested.
> - **5:** same suffix match, so the declared key is never tested. A real host would then take its own right key for another one and skip its secrets.
>
> **VM test** (read only, not run)
> - **4:** it should see this one, because it puts keys at `/persist/keys/age.txt`.
> - **5:** it cannot see this one, because its `recipient` is `vm-test/key.pub`, the same key as `trialKey`. No level catches it.
> - **2 and 3:** its steps cover neither.
>
> I also ran check 2 on mutant 1, which was not needed: 150/150. The copies and logs (`c1.log`, `c2.log`) are in `/home/andreaaazo/.claude/jobs/f04e20d0/tmp/mutation-check/<N>/`. I edited nothing in W.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M2, M3, M4 | Accepted | the same three faults, run again: `test-secrets-key` fails on each | – |
| M5 | Accepted | the same fault, and another path, run again: `testChecksTheKeyBeforeTheSecretsAndASwitch` fails on both | – |

### To decide

None.

## Sources

Read on 2026-12-22: systemd 262.2 (`man/systemd.exec.xml`); nixpkgs `23bf328` (`trivial-builders/default.nix`); `modules/boot/seal.nix`, `seal.sh` and `seal-test.nix`. Tools: "the unit tests", "the fast checks" and "the docs" of `CLAUDE.md`, `task fmt`, `nix build`.
