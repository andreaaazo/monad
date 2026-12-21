<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of secrets with sops-nix, 2026-12-21

- Skill: /implementa
- Commit: 9817809

## Agreed

Findings 1, 2 and 4 of `claude_docs/reports/reviews/2026-12-21-changes-7.md`, "ready with fixes", on increment 3 of `claude_docs/reports/designs/2026-12-20-secrets-with-sops-nix-4.md`. Level: full, the level of that review, which a run of its fixes keeps. No new review: ADR 0034.

## Points

1. Done. `modules/secrets/values.nix`: `sops` of a file holds only `age`, `lastmodified`, `mac`, `unencrypted_suffix` and `version`, the five the pinned sops writes. `testRefusesAReaderBeyondAge` and `testRefusesTheKeyOfTheVmTestInAKeyGroup` failed before it, "Expected error". Two-way door.
2. Done. `modules/secrets/tests.nix`: `testPassesTheKeyOfTheHost` and `testNeedsTheKeyFromTheRole`. In scratch, the role without its line, the role passing `null`, and the option with `null` back as its empty value each failed one of them. Two-way door.
3. Done. `values.nix`: each `user` is an account of the machine, and no value is named `sops`. `testRefusesAUserTheMachineLacks` failed before it, "Expected error"; `testRefusesAValueNamedSops` failed on the message the review found. Two-way door.

Doc: `claude_docs/code/modules/secrets.md`.

## Mutation trial

By a general-purpose subagent, M, in a scratch copy, on the lines added to `values.nix`.

| Mutant | Result |
| --- | --- |
| M1 `lastmodified` left out of the metadata | killed: `testReadsTheFileOfTheVmTest` |
| M2 `key_groups` added to it | killed: `testRefusesTheKeyOfTheVmTestInAKeyGroup` |
| M3 no assertion on the name `sops` | killed, on the message: `testRefusesAValueNamedSops` |
| M4 no assertion on the account | killed: `testRefusesAUserTheMachineLacks` |

M3 dies on its message alone: the names of the file refuse a value named `sops` too, with the message the review found.

## Surface

None: no host declares a value; the checks of the evaluation grow.

## Rollout

None: no machine changes.

## Checks

- The unit tests: 136 of 136.
- The fast checks: all pass.
- Only CI: nothing more of these fixes.

## Verified

- sops 3.13.3, `stores/stores.go`: the readers of a file beside `age`.
- Not verified: nothing more than the implementation of increment 3 says.

## Way back

Revert.

## Independent critique

- Level: full, because it keeps the level of the review it fixes.
- Critic: none; the fixes of a review "ready with fixes" are made with no new review (ADR 0034).
- Count M: 4 mutants: 4 killed. Cost: 51219 tokens, 4.8 minutes.

### Brief

> You run a mutation trial on a small change to monadOS (a NixOS flake). Read first: /home/andreaaazo/Dev/monad/.claude/worktrees/secrets-values/monados/CLAUDE.md, and the section "Subagents" of /home/andreaaazo/Dev/monad/.claude/worktrees/secrets-values/monados/claude_docs/critique.md.
>
> The work: the worktree W=/home/andreaaazo/Dev/monad/.claude/worktrees/secrets-values, project in W/monados. The change under trial is uncommitted: `git -C W diff HEAD`, in `monados/modules/secrets/values.nix` (a closed list of the metadata of sops, an assertion on the account of each value, one on the name `sops`) and `monados/modules/secrets/tests.nix`. Read both whole.
>
> The trial: make 4 small faults in the lines this change added to `values.nix` (an element added to or left out of the list, a condition inverted or dropped), one at a time, run the unit tests, then restore. Return for each mutant: its exact edit (a diff), and the test that failed with its reason, or "survived".
>
> How, exactly:
> - Never edit anything in W or in /home/andreaaazo/Dev/monad. Work only in a scratch copy: `C=/home/andreaaazo/.claude/jobs/f04e20d0/tmp/mutation-fixes2`; `mkdir -p $C && cp -a W/monados $C/` (W's working tree, with the uncommitted change), then work in `$C/monados`.
> - Run: `cd $C/monados && /nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake "path:$C/monados#lib.tests"`. Lines starting with ❌ or ☢️ name a failed test; the last line gives "N/M successful". First unmutated: all must pass.
> - For each mutant: back the file up, apply the edit, verify with grep that the fault is really in the file (an edit that did not apply proves nothing: abort and redo it), run, record, restore from the backup and verify with diff that the file is identical to before.
> - No long test, no WebFetch.
>
> Reply in at most 250 words: the baseline count, then a table: mutant | edit | result (failing test and reason, or survived).

### Reply

> All 4 mutants were killed. Before any mutant, the unit tests passed 136/136. With each mutant in place, 135/136 passed and only the test below failed.
>
> | Mutant | Edit in `values.nix` | Result |
> | --- | --- | --- |
> | M1: element left out | `-    "lastmodified"` (removed from `metadata`) | Killed: `secrets.testReadsTheFileOfTheVmTest` fails because the assertion "trial.sops.json lists a reader beyond the age keys: lastmodified" is thrown |
> | M2: element added | `+    "key_groups"` (added after `"age"`) | Killed: `secrets.testRefusesTheKeyOfTheVmTestInAKeyGroup` gets "Expected error, but no error was caught" |
> | M3: `sops`-name condition dropped | `-assertion = !(cfg.values ? sops);` `+assertion = true;` | Killed, only on the message: `secrets.testRefusesAValueNamedSops` gets "holds trial, but the values that name it are sops" |
> | M4: account condition dropped | `-assertion = config.users.users ? ${value.user};` `+assertion = true;` | Killed: `secrets.testRefusesAUserTheMachineLacks` gets "Expected error, but no error was caught" |
>
> **About M3:** even without the new assertion, a value named `sops` is still refused, by the file check. `named` then holds "sops" twice, so it never equals `held`. The new assertion only gives a clearer message, and the test pins that message, which is what kills the mutant.
>
> **How it was run:**
> - Each edit was checked with grep before the run.
> - After each run, `values.nix` was restored from the backup and compared with diff: identical to the backup and to W.
> - Nothing in W was edited. While the trial ran, W changed `claude_docs/code/modules/secrets.md` and gained one new review report; that was not my doing.
> - Tool: nix-unit 2.35.1 at `/nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit`.
>
> Everything is in `/home/andreaaazo/.claude/jobs/f04e20d0/tmp/mutation-fixes2`: the logs are `baseline.log` and `m1.log` to `m4.log`, and the backup is `values.nix.bak`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 to M4 | Killed | the reply | – |

### Rebuttal

None.

## Sources

Read on 2026-12-21: sops 3.13.3 of nixpkgs `23bf328` (`stores/stores.go`). Tools: "the unit tests" and "the fast checks" of `CLAUDE.md`, `task fmt`; nix-unit 2.35.1 for the trials in scratch.
