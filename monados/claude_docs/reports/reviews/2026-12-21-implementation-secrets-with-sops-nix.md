<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of secrets with sops-nix, 2026-12-21

- Skill: /implementa
- Commit: 28800a8

## Agreed

Findings 1, 2 and 3 of `claude_docs/reports/reviews/2026-12-20-changes-6.md`, "ready with fixes", on increment 1 of `claude_docs/reports/designs/2026-12-20-secrets-with-sops-nix-4.md`. Level: full, the level of that review, which a run of its fixes keeps; it holds the key of each machine. No new review: ADR 0034.

## Points

1. Done. `modules/secrets/key.nix`: `sops.age.generateKey = false`. Test `testNeverMakesAMissingKey`, in `tests.nix`: an upstream default, `lib.mkDefault true`, still gives `false`. Without the line it failed, `true` against `false`; with it, it passes. Two-way door.
2. Not done: it does not hold. systemd-sysusers turns `sops.useSystemdActivation` on (sops-nix `modules/sops/default.nix`), but nixpkgs refuses it with a normal user and the `hashedPassword` of root (`nixos/modules/system/boot/systemd/sysusers.nix`), which the users slice makes on every workstation, the only role that turns secrets on: reproduced, "alice is a normal user. systemd-sysusers doesn't create normal users". A message naming it sends the reader to a machine that cannot build. The message stays; the doc of the slice says why.
3. Done. `modules/secrets/options.nix`: the description of `keyFile` says only where the key is; `docs/options.md` rewritten by the docs. No test: a description, which the check of the docs keeps in line. An open point of the doc of the slice binds the increment of the installer to write what it makes there. Two-way door.
4. Done, from the mutation trial. `tests.nix`: `testRefusesTheActivationScriptOfSops` turns `sops.useSystemdActivation` off with userborn on, the one state where the fact the slice asserts differs from userborn. It failed with the assertion removed and under M4, "Expected error, but no error was caught"; it passes on the code. Two-way door.

The doc of the slice, `claude_docs/code/modules/secrets.md`, says why `generateKey` is set (principle 6), why not systemd-sysusers, the new tests, and the open point.

## Mutation trial

By a general-purpose subagent, M, in a scratch copy, with the pinned nix-unit; each fault checked in the file, each file restored.

| Mutant | Result |
| --- | --- |
| M1 `generateKey = true` | killed: `testNeverMakesAMissingKey` |
| M2 the line of `generateKey` removed | killed: the same |
| M3 the assertion of the unit inverted | killed: `testNeedsTheSystemdUnitOfSops`, and six tests of other slices |
| M4 that assertion reads `services.userborn.enable` | survived; killed by `testRefusesTheActivationScriptOfSops`, point 4 |
| M5 the message of point 2 back to the old one | killed then; point 2 was then dropped |
| M6 `gnupg.sshKeyPaths` removed | killed: `testTakesNoSshKeyWithOpenssh` |

## Surface

None: vader's system is the same derivation before and after, `rffnmd25…-nixos-system-vader-27.05.20261216.23bf328.drv`, evaluated on 28800a8 and on the change; its `sops.age.generateKey` is `false`, as it was by default.

## Rollout

As increment 1: the release reaches each machine at its next `nh os switch` and changes nothing on it, since its system is the same. No check after it; no signal to roll back.

## Checks

- The unit tests: 109 of 109 pass.
- The fast checks: all pass.
- Only CI: nothing more of this change; the VM test of the slice comes with a secret, in a later increment.

## Verified

- sops-nix `031cadb`, the pin of `flake.lock`: `generateKey` defaults to `false` (`modules/sops/common.nix`); `useSystemdActivation` defaults to sysusers or userborn (`modules/sops/default.nix`).
- nixpkgs `23bf328`, the pin of `flake.lock`: systemd-sysusers refuses normal users and `hashedPassword` (`nixos/modules/system/boot/systemd/sysusers.nix`); reproduced on the test machine.
- nix-unit 2.35.1 matches `expectedError.msg` as a regular expression (`std::regex`, in its binary).

## Way back

Revert the change: the system of each machine is the same derivation, so nothing is kept or lost.

## Independent critique

- Level: full, because it holds the key of each machine, and a run of fixes keeps the level of its review.
- Critic: none. The fixes of a review "ready with fixes" are made with no new review (ADR 0034); the mutation trial reads them.
- Count M: 6 mutants: 5 killed, 1 survived and accepted with the test that kills it; 1 finding: accepted. Cost: 64324 tokens, 7.7 minutes.

### Brief

> You run a mutation trial on a small change to monadOS (a NixOS flake). Read first: /home/andreaaazo/Dev/monad/monados/CLAUDE.md, and the section "Subagents" of /home/andreaaazo/Dev/monad/monados/claude_docs/critique.md.
>
> The work: the worktree W=/home/andreaaazo/Dev/monad/.claude/worktrees/implement-secrets-1, project in W/monados. The change under trial is uncommitted: `git -C W diff HEAD` (files `monados/modules/secrets/key.nix`, `options.nix`, `tests.nix`, plus docs). Read it, and read `W/monados/modules/secrets/` whole.
>
> The trial: make 4 to 6 small faults in the code this change wrote or relies on in `modules/secrets/key.nix` (a value changed, a condition inverted, an element left out, a message reworded), one at a time, and for each run the unit tests, then restore. Return for each mutant: its exact edit (a diff), and the test that failed with its reason, or "survived".
>
> How, exactly:
> - Never edit anything in W or in /home/andreaaazo/Dev/monad. Work only in a scratch copy: `C=/home/andreaaazo/.claude/jobs/f04e20d0/tmp/mutation-fixes`; `mkdir -p $C && cp -a W/monados $C/` (W's working tree, with the uncommitted change), then work in `$C/monados`.
> - Run the unit tests with the pinned nix-unit, on the copy as a path flake: `cd $C/monados && /nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake "path:$C/monados#lib.tests"`. First run it unmutated: all must pass (note the count). Lines starting with ❌ name a failed test; the last line gives "N/M successful".
> - For each mutant: back the file up, apply the edit, verify with grep that the fault is really in the file (an edit that did not apply proves nothing: abort and redo it), run, record, restore from the backup and verify with diff that the file is identical to before.
> - No long test (no VM, no ISO build, no `task test`), no WebFetch.
>
> Reply in at most 300 words: the baseline count, then a table: mutant | edit | result (failing test and reason, or survived).

### Reply

> ## Mutation trial: `modules/secrets/key.nix`
>
> Five of the six mutants were killed. The survivor, M4, can't be killed by any unit test, because nothing this project can build tells it apart from the original.
>
> **Baseline:** 108/108 pass, unmutated. The runner was pinned nix-unit 2.35.1 on `path:` of a scratch copy at `/home/andreaaazo/.claude/jobs/f04e20d0/tmp/mutation-fixes/monados`. Before each run I confirmed the fault was in the file with grep. After each run I restored the file and confirmed with diff that it matched the original. Nothing in W was touched.
>
> | M | edit | result |
> | --- | --- | --- |
> | M1 | `generateKey = false;` → `generateKey = true;` | killed (107/108): `secrets.testNeverMakesAMissingKey` got `true`, expected `false` |
> | M2 | removed the line `generateKey = false;` | killed (107/108): same test, `true` vs `false` |
> | M3 | `assertion = config.sops.useSystemdActivation;` → `assertion = !config.sops.useSystemdActivation;` | killed (101/108): `secrets.testNeedsTheSystemdUnitOfSops` got only the nixpkgs etc-overlay error. Six more tests errored on the secrets assertion (`contract.testExampleEvaluates`, two core, graphics, persistence, users) |
> | M4 | `assertion = config.sops.useSystemdActivation;` → `assertion = config.services.userborn.enable;` | **survived** (108/108) |
> | M5 | message back to the old text: "…which userborn turns on: turn on services.userborn.enable." | killed (107/108): `testNeedsTheSystemdUnitOfSops`, message pattern does not match |
> | M6 | removed the line `gnupg.sshKeyPaths = [ ];` | killed (107/108): `testTakesNoSshKeyWithOpenssh` got `gnupg = [ "/etc/ssh/ssh_host_rsa_key" ]` |
>
> **About M4:**
> - **No killing test exists.** I tried a test in scratch with userborn off and `systemd.sysusers.enable = true`. It fails even on the unmutated code, from nixpkgs' sysusers assertions: "alice is a normal user. systemd-sysusers doesn't create normal users" and "user 'root' uses password or hashedPassword".
> - **Forcing `monad.users.enable` off doesn't help.** The test is then refused by the persistence, nix, home and audio slices instead.
> - **Why the path can't be reached:** only `roles/workstation.nix` turns secrets on, and it always turns users on (`modules/users/account.nix` sets `root.hashedPassword = "!"`).
> - **Finding for the change:** the new message tells the reader to turn on `systemd.sysusers.enable`, which cannot work on any host that turns secrets on.
>
> Logs are in `/home/andreaaazo/.claude/jobs/f04e20d0/tmp/mutation-fixes/M1.log` to `M6.log`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1, M2, M3, M5, M6 | Killed | the reply | – |
| M4a | Accepted, survivor: `testRefusesTheActivationScriptOfSops`, point 4 | in scratch: "Expected error, but no error was caught" under M4; it passes on the code. "No killing test exists" is refuted: `sops.useSystemdActivation = false` with userborn on | – |
| M4b | Accepted: point 2 not done | `sysusers.nix:104-113` of nixpkgs `23bf328`; in scratch, the machine with sysusers refused for `alice` and for root | held: `claude_docs/critique.md`, "The verdicts": an accepted finding gives "the fix, and its proof"; the review gave none for its fix 2 |

### Rebuttal

None: no finding was rejected.

## Sources

Read on 2026-12-21: nixpkgs `23bf3288d87fd6d46b0f2ef6e7050b770839f5d6` at `/nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source` (`nixos/modules/system/boot/systemd/sysusers.nix`); sops-nix `031cadb3ecf121a36c6808fd920bc7475e4215e7` at `/nix/store/6pddldj0snfb7dzqiqv35i30m0hlrym7-source` (`modules/sops/common.nix`, `modules/sops/default.nix`); nix-unit 2.35.1 at `/nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1`. Tools: Task with "the unit tests", "the fast checks" and "the docs" of `CLAUDE.md`; `nix eval` of the machine.
