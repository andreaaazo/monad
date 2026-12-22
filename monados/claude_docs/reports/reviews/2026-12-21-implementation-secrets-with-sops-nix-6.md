<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of secrets with sops-nix, 2026-12-21

- Skill: /implementa
- Commit: cdefc54

## Agreed

Increment 4, "the reinstall", of `claude_docs/reports/designs/2026-12-20-secrets-with-sops-nix-4.md`. Level: full: keys and secrets are critical parts, and a failed unit stops the secrets of a machine.

## Points

1. Done. `modules/secrets/values.nix`: `monad-secrets-key`, a `writeShellApplication` with age, compares `age-keygen -y` of the key with the declared one: 0 the same, 1 another with its warning, 255 a missing or damaged key with its own message. Run in scratch on the four keys: 0, 1, 255, 255. Two-way door.
2. Done. The script is `ExecCondition=` of `sops-install-secrets` and, wrapped, `system.preSwitchChecks.secrets`: 0 and 1 let the switch go on, any other code refuses it; run in scratch as `pre-switch-check.nix` wraps it: 0, 0, 1, 1 for 0, 1, 255, 2. Both only when a value is declared. `testChecksTheKeyBeforeTheSecretsAndASwitch` failed before it; `testChecksNothingWithoutAValue` failed with the wiring always on. Two-way door.
3. Done. `modules/secrets/vm-test/`: a consumer, `trial`, with `ConditionPathExists=` and `After=`; age and the switch on the machine; the steps for no key and a damaged key (the unit failed; with the damaged one the switch refused, from the mutation trial), another key (skipped with `exec-condition`, its warning in the journal and at `switch-to-configuration test`, the consumer inactive), and the key (the value at 0o400, the consumer active). `globalTimeout` 10 minutes, for four boots. Only CI runs it.
4. Done. ADR 0033, "Confirmation": where its tests are.

Doc: `claude_docs/code/modules/secrets.md`, with the fact that GitGuardian let the key of the test pass in #163.

## Mutation trial

By a general-purpose subagent, M, in a scratch copy: the unit tests, and the script and the pre-switch check of nixpkgs run on the four keys.

| Mutant | Result |
| --- | --- |
| M1 `exit 255` as 1 | survived the unit tests; `test:slice` expects `failed` without a key |
| M2 the comparison inverted | survived the unit tests; `test:slice` expects `exec-condition`, then `active` |
| M3 the condition always wired | killed: `testChecksNothingWithoutAValue` |
| M4 the pre-switch check always wired | killed: `testChecksNothingWithoutAValue` |
| M5 the switch refusing 1 | survived the unit tests; `test:slice` switches with another key |
| M6 the switch accepting every code | survived all; killed by the step added to point 3 |

## Surface

| System | Entry | Need | Threat | Test |
| --- | --- | --- | --- | --- |
| machine with a value | `monad-secrets-key`, run by root before the unit and before a switch, reading the key | the reinstall of ADR 0033 | a key read by another program: it prints only its own messages | `test:slice` |
| machines today | none: no host declares a value; vader's system is the same derivation | – | – | – |

## Rollout

No machine changes until a value is declared. CI runs `test:slice` after the merge.

## Checks

- The unit tests: 150 of 150.
- The fast checks: all pass, with the evaluation of `test-slice` and `ruff` on `steps.py`.
- Only CI: `test:slice` of the secrets; red, it names the unit or the consumer and their state, or stops at its ten minutes. The run of increment 3 was still pending when this was written.

## Verified

- systemd 262.2: `ExecCondition=` skips on 1 to 254 and fails on 255 (`man/systemd.service.xml`); a skip is `Result=exec-condition` (`src/core/service.c:6599`).
- nixpkgs `23bf328`: `pre-switch-check.nix` fails the switch on any code but 0; `switch-to-configuration-ng` runs it for every action unless `NIXOS_NO_CHECK=1` (`src/main.rs:1829-1834`).
- sops-nix `031cadb`: the unit is a `oneshot` with `RemainAfterExit`.
- Not verified: the VM test.

## Way back

Revert: no machine runs the check.

## Independent critique

- Level: full, because keys and secrets are critical parts.
- Critic: none in this run; at the full level the critics of `/revisiona` read the change next.
- Count M: 6 mutants: 2 killed, 4 survived the unit tests: 3 rejected with `test:slice`, which sees them, and 1 accepted with the step that kills it. Cost: 69417 tokens, 8.1 minutes.

### Brief

> You run a mutation trial on a change to monadOS (a NixOS flake). Read first: /home/andreaaazo/Dev/monad/.claude/worktrees/secrets-reinstall/monados/CLAUDE.md, and the section "Subagents" of /home/andreaaazo/Dev/monad/.claude/worktrees/secrets-reinstall/monados/claude_docs/critique.md.
>
> The work: the worktree W=/home/andreaaazo/Dev/monad/.claude/worktrees/secrets-reinstall, project in W/monados. The change under trial is uncommitted: `git -C W diff HEAD`. Its code: in `monados/modules/secrets/values.nix`, the script `monad-secrets-key` and where it is wired (`ExecCondition=` of `sops-install-secrets`, `system.preSwitchChecks.secrets`), and the new tests in `monados/modules/secrets/tests.nix`. Read both files whole.
>
> The trial: make 4 to 6 small faults in the lines this change added to `values.nix` (an exit code changed, a comparison inverted, a condition of the wiring dropped, the accepted codes of the pre-switch check changed), one at a time, and for each run the unit tests and, where the unit tests cannot see a fault of the script, run the script itself as below; then restore. Return for each mutant: its exact edit (a diff), and the test or the run that showed it, with its reason, or "survived".
>
> How, exactly:
> - Never edit anything in W or in /home/andreaaazo/Dev/monad. Work only in a scratch copy: `C=/home/andreaaazo/.claude/jobs/f04e20d0/tmp/mutation-reinstall`; `mkdir -p $C && cp -a W/monados $C/`, then work in `$C/monados`.
> - Unit tests: `cd $C/monados && /nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake "path:$C/monados#lib.tests"`. Lines starting with ❌ or ☢️ name a failed test; the last line gives "N/M successful". First unmutated: all must pass.
> - The script itself: the file /home/andreaaazo/.claude/jobs/f04e20d0/tmp/cond/expr.nix builds it from W with `nix --extra-experimental-features 'nix-command flakes' build --no-link --print-out-paths --impure --file <expr>`; copy that expr, point its `path:` to `$C/monados`, build, take the script (`readlink` of the result), replace `/persist/keys/age.txt` in its text with a scratch key path, and run it with the bash of its first line on four keys: `$C/monados/modules/secrets/vm-test/key.txt` (expected exit 0), another key from `/nix/store/3anqy5cfa9fqmnv93m5sqlvixrbis9m8-age-1.4.0/bin/age-keygen -pq` (1), a file holding `damaged` (255), and no file (255).
> - For each mutant: back the file up, apply the edit, verify with grep that the fault is really in the file (an edit that did not apply proves nothing: abort and redo it), run, record, restore from the backup and verify with diff that the file is identical to before.
> - No long test (no VM test, no `task test`), no WebFetch.
>
> Reply in at most 300 words: the baseline, then a table: mutant | edit | result (failing test or run and reason, or survived).

### Reply

> ## Mutation trial on `monad-secrets-key` (values.nix): 6 mutants, 2 killed by the unit tests, 4 shown only by runs
>
> M6 is the real gap. When the pre-switch check accepts every exit code, a missing or damaged key no longer blocks a switch. No unit test sees it, and the VM test would not either, because `steps.py` never runs `SWITCH` with a missing or damaged key. A step that would kill it: `machine.fail(SWITCH)` after `expect_a_damaged_key`.
>
> **Baseline:** 150/150 unit tests pass. The script exits 0/1/255/255 on the four keys (trial / other / `damaged` / none). I also built the real `system.preSwitchChecksScript`, pointed it at the patched script and ran it with action `boot`. It exits 0/0/1/1 on the same keys.
>
> Every edit was checked on the exact line before running. After each run the file was restored and `diff` showed it identical to W. Nothing in W was touched.
>
> | Mutant | Edit (values.nix) | Result |
> |---|---|---|
> | M1 | l.46 `exit 255` → `exit 1` | Survived the unit tests. Run: damaged and none exit 1, switch check 0. A lost key is skipped silently and the switch passes. |
> | M2 | l.48 `[[ $found !=` → `==` | Survived the unit tests. Run: trial exits 1, other exits 0. |
> | M3 | l.108 `systemd.services = lib.mkIf (declared != { }) {` → `systemd.services = {` | Killed by `testChecksNothingWithoutAValue`: the unit check is wired when there is no value. |
> | M4 | l.112 `system.preSwitchChecks = lib.mkIf (declared != { }) {` → `system.preSwitchChecks = {` | Killed by `testChecksNothingWithoutAValue`: switch is `true`, expected `false`. |
> | M5 | l.117 `0 \| 1) ;;` → `0) ;;` | Survived the unit tests. Run: switch check 1 with the other key, so the switch blocks a reinstalled machine. |
> | M6 | l.118 `*) exit 1 ;;` → `*) ;;` | Survived the unit tests. Run: switch check 0 with damaged and none keys. |
>
> The unit tests only check that the wiring exists. They cannot see the exit codes of the script or the accepted codes of the switch check.
>
> From reading `steps.py` (not run, as the brief said):
> - **M1:** the VM test should catch it, since it expects `failed exit-code` without a key or with a damaged one.
> - **M2:** the VM test should catch it, since it expects `inactive exec-condition` with another key and `active success` with the trial key.
> - **M5:** the VM test should catch it, since it runs `machine.succeed(SWITCH)` with another key.
>
> Everything is in `/home/andreaaazo/.claude/jobs/f04e20d0/tmp/mutation-reinstall/tools/`: `mutate.sh`, `unit.sh`, `run.sh`, `expr.nix` and `expr-switch.nix`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M3, M4 | Killed | the reply | – |
| M1, M2, M5 | Rejected: `test:slice`, in CI after the merge, sees each | `steps.py`: `failed exit-code` without a key, `inactive exec-condition` then `active success`, `machine.succeed(SWITCH)` with another key | – |
| M6 | Accepted: the step added to point 3 | `steps.py`, `expect_a_damaged_key`: `machine.fail(SWITCH)` and its message | – |

### Rebuttal

None.

## Sources

Read on 2026-12-21: systemd 262.2 of nixpkgs `23bf328` (`man/systemd.service.xml`, `src/core/service.c`); nixpkgs `23bf328` (`nixos/modules/system/activation/pre-switch-check.nix`, `pkgs/by-name/sw/switch-to-configuration-ng/src/main.rs`); sops-nix `031cadb` (`modules/sops/default.nix`). Tools: "the unit tests", "the fast checks" of `CLAUDE.md`, `task fmt`, `nix build`, `bash`.
