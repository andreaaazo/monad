<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0026. Flakes without channels or registry, and Nix for `wheel` only

- Status: Accepted
- Date: 2026-12-13
- Area: `modules/nix`
- Decided by: Claude, approved by user

## Context

Nix must use only pinned inputs, and its daemon is a way to root.

## Decision

- Flakes are on for the commands typed by hand; channels are off; `flake-registry = ""`.
  The registry of NixOS stays, so `nixpkgs#…` is the nixpkgs of the system.
- `allowed-users = [ "@wheel" ]`, and nobody is in `trusted-users`.
- Details: `claude_docs/code/modules/nix.md`.

## Rejected

| Option | Why not |
| --- | --- |
| The user in `trusted-users` | it is the same as giving root |
