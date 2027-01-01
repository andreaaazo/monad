<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0246. Who evaluates keeps the sources of nixpkgs, and no machine has nixos-rebuild

- Status: Accepted
- Date: 2027-01-01
- Area: `modules/nix`, `modules/persistence`, `roles`
- Decided by: the session `manager-monados`, by delegation of the user

## Context

- `sources` and `nixpkgs.rev` said again what `folder` and NixOS say, and `tools` kept on a workstation three commands that
  nothing there calls. A role that forgot `folder` or `leftovers` got the value of a workstation in silence.
- It wins on two lines of ADR 0171, `monad.nix.sources = false` and the commit given by the composition root, and on the
  default of the option of ADR 0208. What both do stays.
- `monad.persistence.files` was set by tests alone.

## Drivers

1. Essential (principles 10 and 19): no option with no fact of its own.
2. Single source of truth (principle 9): who evaluates is said once.
3. Fail loud (principles 3 and 11): what has no right default has none.

## Options

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo | four options too many | `folder`, `sources` and `tools` say it | no |
| `sources` and `tools` take their default from `folder` | they stay, and nobody sets them | once, and a module may say otherwise | yes |
| **They go; `folder` and `leftovers` have no default** | none left | once | yes: the evaluation stops |
| The same, and `leftovers` follows `folder` | one fewer | once | yes, but `server-wide` breaks |

## Decision

- Gone: `monad.nix.sources`, `monad.nix.tools`, `monad.nix.nixpkgs.rev`, `monad.persistence.files`. One still
  set stops the evaluation: no alias.
- `monad.nix.folder` decides where `nixpkgs#…` leads, and who gets `dix`: nh on another PC runs it there, and holds its
  own for the machine it runs on (nh 4.5.2, `nh-diff`).
- `nixos-rebuild`, `nixos-option` and `nixos-build-vms` leave every machine: nh calls none.
- The commit is `system.nixos.revision`, which the flake of nixpkgs sets from its own `rev`. An assertion stops a server
  with none.
- Why it wins: on 1 and 2 over the status quo and the derived defaults; `vader` weighs 11.65 MiB less (built), and on `r2d2` and
  `lando` one message alone changes (evaluated). It loses the three commands on a workstation.
- Details: `claude_docs/code/modules/nix.md`.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| Derived defaults | 1 | a machine evaluated without the sources |
| `leftovers` follows `folder` | `server-wide`, a server on the store of its PC, would delete it (`tests/nodes.nix`) | that test had a store of its own |
| `system.disableInstallerTools` | it takes `nixos-enter`, `nixos-install` and `nixos-version` too | those went |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A test's machine gets a constant for the commit (`nixos-test-base.nix`) | `remote.nix` puts the commit back | `update-alone` |
| `system.nixos.revision` is internal in NixOS, which may change it | the whole address is compared with `flake.lock` | `testNamesTheSourcesOfNixpkgsOnAServer` |
| A commit of another form fails only when `nixpkgs#…` is used | the flake of nixpkgs gives it, its hash guards what comes | the same |
| A workstation misses `nixos-option`, which nh does not replace | `nix run nixpkgs#nixos-option` | a hope |

## Confirmation

- `testLeavesOnlyNhToUpdateAMachine`, `testNamesTheSourcesOfNixpkgsOnAServer`,
  `testRefusesAServerOfNixpkgsWithNoCommit`, and the two `testNeedsEveryRoleToSayWhether…`.

## Critique

- "The check on the form of the commit is gone undeclared": accepted, the third risk: a check would stop each test machine, which has a
  constant there.
