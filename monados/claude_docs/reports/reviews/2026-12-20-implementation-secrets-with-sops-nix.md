<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of secrets with sops-nix, 2026-12-20

- Skill: /implementa
- Commit: 488526915a167c0ee7641b1c96bea971629ef0d9

## Agreed

Increment 1, "the slice", of `claude_docs/reports/designs/2026-12-20-secrets-with-sops-nix-4.md`. Level: full, because the slice holds the key of each machine, a critical part (`claude_docs/critique.md`).

## Points

| Point | Files | Door | Proof |
| --- | --- | --- | --- |
| sops-nix, following `nixpkgs` | `flake.nix`, `flake.lock` (by `task lock`), `flake-modules/nixos-modules.nix` | two-way | `flake:check` |
| the schema: `enable`, a read-only `keyFile` | `modules/secrets/options.nix` | two-way | unit tests |
| the key, no SSH key, two assertions | `modules/secrets/key.nix`, `default.nix` | two-way | unit tests |
| on for the workstation, wired | `roles/workstation.nix`, `modules/default.nix`, `tests/default.nix` | two-way | unit tests |
| docs | `claude_docs/code/modules/secrets.md`, `modules.md`, `overview.md`, `flake.md`, `roles.md`, `docs/options.md` | two-way | `docs:check` |

Each test, failed in a scratch copy without the line it covers, then passed with it: `testReadsTheKeyUnderThePersistenceRoot` (`inherit (cfg) keyFile`), `testTakesNoSshKeyWithOpenssh` (the two empty lists), `testNeedsPersistence` and `testNeedsTheSystemdUnitOfSops` (each assertion), `testRefusesAnotherKeyPath` (`readOnly`: "Expected error, but no error was caught").

## Mutation trial

| Mutant | Result |
| --- | --- |
| the key path `age.key` | killed: `testReadsTheKeyUnderThePersistenceRoot` |
| `readOnly` removed | survived; `testRefusesAnotherKeyPath` added, then killed |
| the persistence assertion inverted | killed: `testNeedsPersistence` and six tests of the default machine |
| `mkIf cfg.enable` inverted | killed: the five tests and `slices.testSetNothingWhenOff` |
| the role's `secrets.enable` false | killed: the slice's tests |

## Surface

- Machines: none. The system of vader is the same store path before and after (`8php89l…-nixos-system-vader`): with no secret, sops-nix adds no unit, package or file.
- Build: sops-nix, a new source of code at `031cadb`, evaluated for each machine and carried by the ISO; its threat is the supply chain, for `/security-analizza`.

## Rollout

- It ships in the weekly release; machines and the ISO's system do not change.
- Check: `nix eval .#nixosConfigurations.vader.config.sops.age.keyFile` gives `/persist/keys/age.txt`.
- Roll back by reverting the pull request: nothing is kept.

## Checks

The fast checks pass ("all checks passed!"), and the unit tests 107 of 107. Only CI shows the VM tests, which this increment does not change.

## Verified

- The modules of sops-nix at `031cadb`, the pin, are those of `c60841d`, read for the design; it pins sops 3.13.3 and age 1.3.1.
- Not verified: how much the ISO grows with the source of sops-nix; `release:build` measures it.

## Way back

Revert the pull request: `flake.lock` loses the input, and no machine holds a key or a secret.

## Independent critique

- Level: full, because the slice holds the key of each machine; the critics of `/revisiona` read the change.
- Critic: none in this run.
- Trials: a mutation trial of five faults by a general-purpose subagent; four killed, one survived and killed by a new test, rerun.

## Sources

Read on 2026-12-20 with the nix of the machine and the pinned nix-unit 2.35.1: sops-nix `031cadb` (`modules/sops/default.nix`, `common.nix`, `go.mod`); nixpkgs of `flake.lock` (`lib/modules.nix`, the message of a read-only option).
