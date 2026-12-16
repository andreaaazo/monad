<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0005. A host is data: one `host.nix` with every choice

- Status: Accepted
- Date: 2026-12-11
- Area: `hosts`
- Decided by: user

## Context

A host must choose only through its role, and the installer must be able to write it
without breaking it.

## Decision

- `host.nix` is the value of `monad.host`, not a NixOS module, and holds every choice of
  the machine; `facter.json` holds the facts (the user decided: one file of choices, no
  `install.json`).
- A program never patches its text: the installer rewrites it whole from its value,
  through `lib.generators.toPretty` and nixfmt (principle 12).
- Details: `claude_docs/code/hosts.md`.

## Rejected

| Option | Why not |
| --- | --- |
| Host files as NixOS modules | they could set any option and bypass the roles |
| `default.nix` for the data of a host | everywhere else it is code; `host.nix` says what it holds, as `tests/host.nix` does |
| `install.json` for the facts of the installation | it splits the choices across two files; the user wants every choice in `host.nix` |
| The installer patching the text of `host.nix`, or writing Nix from Bash | fragile; it rewrites the whole file from its value through `lib.generators.toPretty` and nixfmt |
| Install-time settings such as `hibernation` in a separate file | it splits the choices; the description of the option warns instead |
