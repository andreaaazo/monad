<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the fixes of the enrollment, 2026-12-22

- Skill: /implementa
- Commit: 5c1d0ba

## Agreed

Findings 1 to 11 of `claude_docs/reports/reviews/2026-12-22-changes-5.md`, "ready with fixes". Level: full, that of the review it fixes: keys and secrets.

## Points

Each is done, and a two-way door: no key of the owner exists yet. Each new test failed first on the code as it was; each other changed line was reverted in scratch and turned a test red.

1. `sync` prints `add host X, whose key ends in …`, before the passphrase; `--help` gives the two commands that print the key of the machine. Tests: `test_each_file_opens_for_its_readers_alone`, and `test_the_key_to_add_is_compared_as_the_help_says`, which runs them as printed.
2. `files.nix`, `isKey`: one key of lowercase letters and digits, in a `key.pub`, `owner.pub` and the readers of a file. Tests: two keys on a line, on two lines, in one reader; a classic key beside a good one.
3. `owner` refuses a copy in any worktree or clone. **Changed from the review**, which refused any `.git` in or above the folder: the home of the user holds an empty `.git`, which is no repo, so every copy on the PC would be refused. It now asks for a `.git` that is a file, or holds `HEAD`. Tests: a worktree outside its checkout, both ways; a subfolder; an empty `.git`.
4. `sync --file-system` of the pinned coreutils, on both copies and the draft of `owner.pub`, before `owner.pub` is written; the last message says to unmount the stick. Tests, with a pinned `strace`: the order of the writes, and `syncfs` made to fail, which exits 73 with no `owner.pub`.
5. `plan.nix` reads `monad.secrets.enable`. Test: `testPlansNoReaderWithTheSecretsOff`.
6. The test compares the ciphertext before and after: `updatekeys` in place of `rotate` is now red.
7. Both scripts read the flake as `git+file`, with `--no-warn-dirty`, or each build would warn. Test: an untracked file with a unique name is not in the store.
8. `--help`: once for each file.
9. The message on `owner.pub` names `git add` first.
10. The installer, `check.sh`, the warning and their tests say `task secrets:sync -- COPY, with a copy of the key of the owner`.
11. A broken `.sops.yaml` in the scratch repo, the whole format of a rotated file and the mode of `owner.pub` are tested; `umask 077` is gone.

Not real in the Python test: `sudo`, the path of the machine key, and the hosts, which are data.

## Mutation trial

By a general-purpose subagent, M, on the lines this work changes. All six survived; each was run again with the test added for it, M3 in its form for the final guard.

| Mutant | Killed by |
| --- | --- |
| M1 one good reader is enough in a file | `testRefusesAClassicKeyBesideTheOwnerInAFile` |
| M2 a key may span two lines | `testRefusesTwoLinesInTheKeyPubOfAHost` |
| M3 the `.git` file of a worktree is not seen | `test_a_copy_stays_out_of_a_worktree_and_of_its_checkout` |
| M4 the draft of `owner.pub` is not flushed | `test_the_copies_reach_their_disks_before_the_owner_is_written` |
| M5 `--help` compares after the passphrase | the two tests that read `--help` |
| M6 sops comes from the registry, not the lock | eight failures: the registry of the tests points nixpkgs at a folder that does not exist |

## Surface

None: `vader` is the same derivation before and after.

## Rollout

- After the merge the owner runs, in `monados/`, `task secrets:owner -- <copy on the PC> <copy on a stick>`, unmounts the stick, and commits `modules/secrets/owner.pub`.
- Check: `task secrets:check` says that every file is encrypted for its readers.
- Back, while no file is encrypted: remove both copies and `owner.pub`.

## Checks

- The fast checks pass. The unit tests pass: 187 of 187 of nix-unit, 16 of 16 of `test_secrets.py` in 35 seconds, the Go tests and `test-secrets-key`.
- Only CI: the job Test, where `strace` must be allowed to trace; `test:slice` and `test:iso` after the merge, touched in messages alone.

## Verified

- The three real tasks through a terminal, on a scratch repo under the home, with a path that holds a space.
- Not verified: a real USB stick; the runbook on a real machine.
- Left, outside this work: 20 older scripts read `path:`; a pull request that relabels a key, for `/security-analizza`; the first case of `claude_docs/evals/`, which the user approved for after the merge.

## Way back

Revert the commit.

## Independent critique

- Level: full, that of the review whose findings it fixes.
- Critic: none in this run: the review was "ready with fixes", so its author makes them with no new review.
- Count M: 6 mutants: 0 killed, 6 survived and accepted, each with the test that kills it. Cost: 101114 tokens, 7 minutes.

### Brief

> You run a mutation trial on a change to monadOS (a NixOS flake). Read first: /home/andreaaazo/Dev/monad/.claude/worktrees/secrets-enrollment/monados/CLAUDE.md, and the section "Subagents" of /home/andreaaazo/Dev/monad/.claude/worktrees/secrets-enrollment/monados/claude_docs/critique.md.
>
> The work: the worktree W=/home/andreaaazo/Dev/monad/.claude/worktrees/secrets-enrollment, project in W/monados. The change under trial is staged, not committed: `git -C W diff --cached`. Its code: `monados/modules/secrets/files.nix`, `plan.nix`, `values.nix`, `check.sh`, and the scripts `monados/scripts/secrets/owner` and `monados/scripts/secrets/sync`. Its tests: `monados/modules/secrets/tests.nix`, `monados/modules/secrets/check-test.nix` and `monados/scripts/secrets/test_secrets.py`. Read these files whole.
>
> The trial: make 6 small faults in that code (a value changed, a condition inverted, an element left out), never in a test, and only in lines that the staged diff adds or changes, the text of `--help` included: one or two in the Nix files, two in `owner`, two or three in `sync`. Choose the ones you think the tests are most likely to miss and that would hurt the owner most. Make each in its own copy, run on it the checks below, and return for each mutant: its exact edit (a diff), and the check that failed with its reason, or "survived".
>
> How, exactly:
> - Never edit anything in W or in /home/andreaaazo/Dev/monad. Work only in scratch copies: `C=$(mktemp -d /home/andreaaazo/.claude/jobs/b87f26dc/tmp/mutation-fix.XXXXXX)`; for each mutant N, `mkdir -p $C/N && cp -a W/monados $C/N/`, then work in `$C/N/monados`. Delete nothing: leave the copies there.
> - Check 1, about 10 seconds: `/nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake "path:$C/N/monados#lib.tests.secrets"`. Lines starting with ❌ or ☢️ name a failed test; the last line gives "N/M successful".
> - Check 2, about 30 seconds: `/nix/store/phzh0ymkfypfmmcgcdmj6rhd73iypiax-python3-3.14.10/bin/python3 -I -B -m unittest discover --start-directory "$C/N/monados/scripts/secrets"`.
> - Check 3, only for a mutant of `check.sh`: `nix --extra-experimental-features 'nix-command flakes' build --no-link --print-build-logs "path:$C/N/monados#test-secrets-key"`.
> - Run the checks on every mutant, at most five commands at a time in parallel, so that the whole trial takes a few minutes. Use that Python for your own scripts too: the `python3` of the PATH does not run in a scratch copy.
> - First the checks 1 and 2 on a copy with no fault: all must pass.
> - For each mutant: apply the edit, verify with grep that the fault is really in the file (an edit that did not apply proves nothing: redo it), run, record.
> - Never give sops an age key that is still encrypted, nor set `SOPS_AGE_KEY_FILE` to a copy made by `owner`: it opens a window on the desktop of the user.
> - No long test (no VM test, no `task test`), no WebFetch.
>
> Reply in at most 350 words: the baseline, then a table: mutant | edit | result (failing check and reason, or survived), then for each survivor one line on why no test sees it.

### Reply

> **Baseline** (staged version, no fault): check 1 39/39, check 2 15 tests OK. Check 3 was not needed, as no mutant touches `check.sh`.
>
> **All 6 mutants survived**: each gave 39/39 and 15 OK.
>
> | # | Edit | Result |
> | --- | --- | --- |
> | 1 | `files.nix:51` `-lib.all isKey (recipients file)` `+lib.any isKey (recipients file)` | survived |
> | 2 | `files.nix:21` `-"age1pq1[0-9a-z]+"` `+"age1pq1[^,]+"` | survived |
> | 3 | `owner:140` `-until [[ -e ${folder}/.git ]]` `+until [[ -d ${folder}/.git ]]` | survived |
> | 4 | `owner:254` `-"${copies[@]}" "${drafts[2]}" \` `+"${copies[@]}" \` | survived |
> | 5 | `sync:69`, `--help` `-Before the passphrase, compare` `+After the passphrase, compare` | survived |
> | 6 | `sync:225` `---inputs-from "${flake}" 'nixpkgs#sops'` `+'nixpkgs#sops'` | survived |
>
> **Why no test sees it**
> 1. Each test with a bad key has it as the file's only reader. A classic key beside a good one passes `check` (confirmed by eval).
> 2. The two-key tests use only a comma. Two keys on two lines pass `isKey` (confirmed by eval). I did not try what sops does with them.
> 3. The test worktree is inside its checkout, so the parent's `.git` folder refuses the copy anyway. With a worktree outside it, the mutant accepts the copy (confirmed on the function alone).
> 4. The trace test drops every `.owner.` path, so it ignores whether `owner.pub` reaches its disk.
> 5. The help test runs only the two printed commands, never the sentence around them.
> 6. No test checks that sops comes from `flake.lock`. Today the registry gives the same store path (sops 3.13.3), so nothing differs until the two drift apart.
>
> **The worktree changed during the trial.** `owner:140` and `test_secrets.py` got unstaged edits. My copies 0-6 match the index, apart from each fault. On fresh copies of the current files, the baseline passes (39/39, 16 OK). The equivalent of mutant 3, `[[ -e ${folder}/.git/HEAD ]]` without the `-f` test, **also survives** there.
>
> Copies: `/home/andreaaazo/.claude/jobs/b87f26dc/tmp/mutation-fix.5xsC9v/` (0 baseline, 1-6 mutants, 7 current baseline, 8 mutant 3 on current). There is also a small proof folder, `/tmp/mutation-fix-proof.*`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 to M6 | Accepted | run again, M3 in its form for the final guard: each fails on the test of "Mutation trial"; the clean copy passes 41 of 41 and 16 of 16 | – |

### To decide

None.

## Sources

Read on 2026-12-22 with `gh`: coreutils v9.12 (`src/sync.c`); Linux v7.0 (`fs/sync.c`, `syncfs`); Git v2.56.1 (`setup.c`, `is_git_directory`); sops 3.13.3 (`config/config.go`, `cmd/sops/main.go`). `flake-registry`, `--no-warn-dirty` and `NIX_CONFIG_HOME`: tried with Nix 2.34.3 and 2.35.6. Tools: "the fast checks" and "the unit tests" of `CLAUDE.md`, nix-unit 2.35.1, strace 7.3.
