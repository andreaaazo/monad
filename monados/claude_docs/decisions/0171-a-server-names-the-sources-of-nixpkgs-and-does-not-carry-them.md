<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0171. A server names the sources of nixpkgs, and does not carry them

- Status: Accepted
- Date: 2026-12-30
- Area: `modules/nix`, `roles`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- NixOS keeps the sources of nixpkgs in each system, 209 MiB, for `nixpkgs#…` and `<nixpkgs>`: a
  fifth of `lando`, sent again at each new nixpkgs. Since ADR 0087 the PC evaluates.
- Two lines of ADRs in force lean on them, and this one wins there: the `sudo nix run nixpkgs#fio`
  of ADR 0113, on the first server, now **needs the network**; the reserve of ADR 0087 starts with no
  sources.
- The measures: `claude_docs/reports/performance/2026-12-30-what-ships.md`, proposal 1.

## Drivers

1. Lightweight, Bloat-free (design characteristics): nothing stays unused.
2. Secure (principles 5 and 16): what `sudo` runs is checked by a hash.
3. Reproducible (principle 5): `nixpkgs#…` is the nixpkgs of the system, never the latest.

## Options

| Option | `lando`, MiB | Secure | Reproducible |
| --- | --- | --- | --- |
| Status quo: a path in the store | 983 | the hash of `flake.lock` | yes, with no network |
| **The archive of the commit, with its hash** | 773 (built) | the same: a wrong one stops (trial) | yes |
| `github:`, with its hash | 773 | none: Nix never compares it (trial) | yes |
| No entry, as on the ISO | 773 | – | the command fails |

## Decision

- Chosen: `nixpkgs#…` leads to the archive on GitHub of the commit of the system, with its hash, by
  `monad.nix.sources = false`, which the servers set. The composition root gives commit and hash,
  from the input. A workstation keeps the sources: it evaluates.
- Why it wins: on 1 over the status quo, by 209 MiB; on 2 over `github:`; on 3 over no entry. It
  loses the use with no network, which no work of a server needs.
- Details: `claude_docs/code/modules/nix.md`.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| Status quo | 1 | a server had to work alone |
| `github:` | 2: Nix 2.35.6 compares the hash with the name typed (`getFlake`, `mountInput`) | Nix checked it there |
| `github:` with `__final` | 2: 129 MiB of memory, but a wrong hash passes; "for internal use only" (`fetchers.hh`) | Nix documented it |
| No entry | 3 | ADR 0113 had no command |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The first use takes up to 1 GiB of memory, to unpack | the least server has 2 GiB, 346 MiB in use | passes within 1000 MiB (trial), not on a real machine |
| `/root` is emptied at each start: 71 MiB come again | none: 11 to 22 s | trial |
| The PC lost, and a server with no sources | Nix takes them by the hash of `flake.lock`, 39 MiB, from `cache.nixos.org` | from an empty store it plans `r2d2` in 34 s and 935 MiB, not the 606 of ADR 0087 (trial); the build waits for its test |

## Confirmation

- `testNamesTheSourcesOfNixpkgsOnAServer`: the whole entry, on each role, against `flake.lock`.
- `left-out` of `test:host`: no path of the whole system ends in `source`.

## Critique

- Both critics: "Nix ignores the hash", as the draft said, holds only for `github:`. Accepted
  (trial).
