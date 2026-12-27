<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0087. The PC of the owner evaluates a new version, and the server builds it

- Status: Accepted
- Date: 2026-12-25
- Area: `modules/nix`, `roles`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- A server is updated from another machine. One that evaluates the flake keeps the whole repo
  in its store, and for a private fork holds a key of the forge.
- The first idea was a system already built by the PC. The analysis:
  `claude_docs/reports/studies/2026-12-24-the-best-server-and-cloud-roles.md`.

## Drivers

1. Secure (principle 16): no new key that is worth `root`.
2. Private (principle 16): the server holds only what it runs.
3. Essential (principle 10): no code of ours.

## Options

| Option | Secure | Private | Essential |
| --- | --- | --- | --- |
| Status quo: the server evaluates | who moves `stable`, when the owner updates | the repo, 189 MB | yes |
| The PC evaluates, the server builds | the same, and who holds the PC | recipes, 16 MiB, beside the sources of nixpkgs that it holds today | yes: nh 4.5.2 |
| The PC builds too | a signing key: a daemon refuses unsigned builds (tried; Nix 2.35.6, `daemon.cc:502`) | about 30 MiB | a key |
| comin, `system.autoUpgrade` | who writes the branch, with no owner | the repo | a daemon |
| A cache signed by CI | a key in CI | the system | a cache |

## Decision

- Chosen: from the PC, `nh os test`, then `nh os switch`, with `--hostname <host>`, and
  `--build-host` and `--target-host` both the server. Both name the same commit, since the
  branch may move between them. The recipes need no signature (tried).
- The reserve, with the PC lost: the server evaluates by itself, a written step used only
  then, which leaves the repo in its store.
- Why it wins: on driver 1 over the first idea, which fell on the signing key; on driver 2
  over the status quo.
- Details: `claude_docs/code/modules/boot/remote.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 2 | the repo stays in the store (tried by the session of the cloud role) | the owner had no PC |
| The PC builds | driver 1 | the refusal, tried | the server could not build |
| comin, `system.autoUpgrade` | driver 1 | their options | nobody looked after the server |
| A cache of CI | driver 3 | none exists | the homelab had one |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The whole update between two machines was never run | if its test fails, this opens again | the test of S7, not yet written |
| Building fills 2 GB of memory | zram | none: a hope; evaluating alone takes 606 MiB |

## Confirmation

- None until S7 ships; then its test: no repo in the store of the server, and the reserve works
  with no sources of nixpkgs there.

## Critique

- Strongest objection: the two commands follow a branch, so the second may confirm a version
  never tried. Accepted: both name the commit.

## Consequences

- The server keeps Nix and nh.

## Revisit when

- A server should compile a kernel, or the homelab has a signed cache.
