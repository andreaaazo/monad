<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of secrets with sops-nix, 2026-12-21

- Skill: /implementa
- Commit: be2d3da

## Agreed

Increment 3, "values", of `claude_docs/reports/designs/2026-12-20-secrets-with-sops-nix-4.md`. Level: full: keys and secrets are critical parts.

## Points

1. Done. `modules/secrets/options.nix`: `values.<name>`, with `file`, `user` and a read-only `path`, and `recipient`, required as `monad.host.recipient` is. Changed from the design, which did not say how the slice reads the key: `roles/workstation.nix` passes it, since a slice reads no other namespace (principle 1). Two-way door.
2. Done. `modules/secrets/values.nix`: a value declares a secret of sops-nix, JSON, owned by its `user`, only when its file lists the key; another key warns; four assertions on each file. Six tests failed before it, each for its reason; `testReadsTheFileOfTheVmTest` failed without the exemption of the file of the test. Two-way door.
3. Done. `modules/secrets/vm-test/`: the key of the test, made by the pinned age 1.4.0, and `trial.sops.json`, encrypted by the pinned sops 3.13.3 with `--indent 2` and decrypted back; `machines.nix` with userborn and the slices alone; `steps.py` gives the key, reboots and reads the value: `alice 400`. Wired in `flake-modules/vm-tests.nix`. Only CI runs it; the fast checks evaluate it.
4. Done. `../tools/checks/scripts/json/{fmt,lint}` skip `*.sops.json`; `../REUSE.toml` licenses it and the two keys of the test.
5. Done, from the mutation trial: `testRefusesAValueItsFileDoesNotHold`, and the `path` of a value passed to sops-nix, so the option is the one source of it; sops-nix makes no link when it is its default (`pkgs/sops-install-secrets/main.go:259`).
6. Done, changed: the warning names no task, since `task secrets:sync` comes with increment 5; an open point binds it.

Docs: `modules/secrets.md`, `topics/ci/checks.md`; `docs/options.md` rewritten by the docs.

## Mutation trial

By a general-purpose subagent, M, in a scratch copy.

| Mutant | Result |
| --- | --- |
| M1 `sops` left out of the names of a file | killed: `testReadsTheFileOfTheVmTest` |
| M2 the names of a file only within its values | survived; killed by point 5 |
| M3 the prefix `ENC[` alone | killed: `testRefusesAValueSopsDidNotEncrypt` |
| M4 no exemption for the file of the test | killed: `testReadsTheFileOfTheVmTest` |
| M5 the warning inverted | killed: `testDeclaresNothingAndWarnsOnlyForAnotherKey` |
| M6 the `path` of a value changed | survived; killed by point 5 |

## Surface

| System | Entry | Need | Threat | Test |
| --- | --- | --- | --- | --- |
| repo | a private age key, for the VM test | a value in `test:slice` | a real file encrypted to it | `testRefusesTheKeyOfTheVmTestInAnotherFile` |
| CI | `sops-install-secrets`, built from Go source in `test:slice` | the VM test | the time of the job | not measured |
| machines | none: no host declares a value; vader's system is the same derivation, `5zn0684w…` | – | – | – |

## Rollout

No machine changes. CI runs `test:slice` after the merge; the first value reaches a machine with the keyboards.

## Checks

- The unit tests: 130 of 130.
- The fast checks: all pass, with the evaluation of `test-slice`.
- Only CI: `test:slice` of the secrets, in the job of the slices; red, it names `/run/secrets/trial` or stops at its five minutes.

## Verified

- sops 3.13.3 and age 1.4.0, of the pinned nixpkgs: a value encrypted to a post-quantum key and decrypted back, `--indent 2` kept.
- sops-nix `031cadb` (`modules/sops/common.nix`): a secret is 0o400 at `/run/secrets/<name>` by default.
- `copy_from_host` of the test driver of the pinned nixpkgs.
- Not verified: the VM test; whether GitGuardian flags the key of the test, which it lists no detector for.

## Way back

Revert: no machine holds a value.

## Independent critique

- Level: full, because keys and secrets are critical parts.
- Critic: none in this run; at the full level the critics of `/revisiona` read the change next.
- Count M: 6 mutants: 4 killed, 2 survived, both accepted with the test that kills them. Cost: 55305 tokens, 6.8 minutes.

### Brief

> You run a mutation trial on a change to monadOS (a NixOS flake). Read first: /home/andreaaazo/Dev/monad/.claude/worktrees/secrets-values/monados/CLAUDE.md, and the section "Subagents" of /home/andreaaazo/Dev/monad/.claude/worktrees/secrets-values/monados/claude_docs/critique.md.
>
> The work: the worktree W=/home/andreaaazo/Dev/monad/.claude/worktrees/secrets-values, project in W/monados. The change under trial is uncommitted: `git -C W diff HEAD` plus its new files under `monados/modules/secrets/` (`values.nix`, `vm-test/`). Read `monados/modules/secrets/values.nix`, `options.nix`, `tests.nix` and `monados/roles/workstation.nix` whole.
>
> The trial: make 6 small faults in `values.nix` and in the new options of `options.nix` (a condition inverted or dropped, a prefix changed, an element left out, a value changed), one at a time, run the unit tests, then restore. Return for each mutant: its exact edit (a diff), and the test that failed with its reason, or "survived".
>
> How, exactly:
> - Never edit anything in W or in /home/andreaaazo/Dev/monad. Work only in a scratch copy: `C=/home/andreaaazo/.claude/jobs/f04e20d0/tmp/mutation-values`; `mkdir -p $C && cp -a W/monados $C/` (W's working tree, with the uncommitted change), then work in `$C/monados`.
> - Run: `cd $C/monados && /nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake "path:$C/monados#lib.tests"`. Lines starting with ❌ or ☢️ name a failed test; the last line gives "N/M successful". First unmutated: all must pass.
> - For each mutant: back the file up, apply the edit, verify with grep that the fault is really in the file (an edit that did not apply proves nothing: abort and redo it), run, record, restore from the backup and verify with diff that the file is identical to before.
> - No long test (no VM test, no `task test`), no WebFetch.
>
> Reply in at most 300 words: the baseline count, then a table: mutant | edit | result (failing test and reason, or survived).

### Reply

> Two of the six mutants survived: M2 and M6. Unmutated, the unit tests passed 129/129. Each mutant was made in the scratch copy `/home/andreaaazo/.claude/jobs/f04e20d0/tmp/mutation-values/monados`, checked with grep, run, then restored and diffed equal to the backup and to W. Nothing in W was edited. The only difference between scratch and W afterwards is the review report `claude_docs/reports/reviews/2026-12-21-implementation-secrets-with-sops-nix-4.md`, which appeared in W after my copy; I didn't write it. The logs are `$C/M1.log` … `$C/M6.log`.
>
> | Mutant | Edit | Result |
> | --- | --- | --- |
> | M1 (element left out) | values.nix:38 `named = namesOf file ++ [ "sops" ];` → `named = namesOf file;` | Killed: `testReadsTheFileOfTheVmTest` fails on the assertion "trial.sops.json holds trial, but the values that name it are trial" |
> | M2 (half a condition dropped) | values.nix:42 `held == lib.sort lib.lessThan named` → `lib.all (name: lib.elem name named) held` | **Survived** 129/129 |
> | M3 (prefix changed) | values.nix:47 `"ENC[AES256_GCM,"` → `"ENC["` | Killed: `testRefusesAValueSopsDidNotEncrypt` gets "Expected error, but no error was caught" |
> | M4 (condition dropped) | values.nix:56 `file == trial \|\| !lib.elem …` → `!lib.elem …` | Killed: `testReadsTheFileOfTheVmTest` fails on the assertion "lists the key of the VM test" |
> | M5 (condition inverted) | values.nix:72 `!listed value` → `listed value` | Killed: `testDeclaresNothingAndWarnsOnlyForAnotherKey`, third case `warned` 0, expected 1 |
> | M6 (value changed) | options.nix:43 `"/run/secrets/${name}"` → `"/run/secret/${name}"` | **Survived** 129/129 |
>
> What the survivors mean:
> - **M2:** no test covers a value whose name is missing from its file. Only the opposite direction is tested (the file holds a name no value gives). A test like `file { names = [ "other" ]; }` read as `values.trial` would kill it.
> - **M6:** `values.nix` never passes `value.path` into `sops.secrets.<name>.path`. The option only repeats the sops-nix default, so a wrong value goes unseen. `testDeclaresTheValuesOfAFileThatListsTheKey` checks the sops path, not `monad.secrets.values.trial.path`. Wiring `path = value.path;` or asserting the option equals the sops path would kill it.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1, M3, M4, M5 | Killed | the reply | – |
| M2 | Accepted: point 5 | rerun on the new code: `testRefusesAValueItsFileDoesNotHold` fails | – |
| M6 | Accepted: point 5 | rerun on the new code: `testDeclaresTheValuesOfAFileThatListsTheKey` fails | – |

### Rebuttal

None.

## Sources

Read on 2026-12-21: nixpkgs `23bf328` (`nixos/lib/test-driver/src/test_driver/machine/__init__.py`); sops-nix `031cadb` (`modules/sops/common.nix`); age 1.4.0 and sops 3.13.3 of nixpkgs; `modules/persistence/vm-test/`; ADR 0044; GitGuardian, "Generic encryption key", docs.gitguardian.com, read on 2026-12-21. Tools: "the unit tests", "the fast checks", "the docs" of `CLAUDE.md`, `task fmt`, `nix eval`.
