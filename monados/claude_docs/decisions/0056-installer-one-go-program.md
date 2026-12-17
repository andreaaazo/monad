<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0056. The installer is one Go program in the ISO

- Status: Accepted
- Date: 2026-12-14
- Area: `installer`
- Decided by: user

## Context

The installer asks questions, checks a host and erases disks: it needs types, data
structures and tests.

## Decision

- One program in Go, with no library but the standard one, built in the ISO (the user
  decided).
- It builds the system and the script of disko before it formats, then runs
  `nixos-install --system`.
- Details: `claude_docs/code/installer.md`.

## Rejected

| Option | Why not |
| --- | --- |
| `disko-install` | it downloads the whole system in the RAM before it formats |
| `nixos-anywhere` | it needs a second PC; for servers |
| The installer in Bash | no types and no data structures, and hard to test |
| The installer in Python | the types are checked by another program, and it needs its interpreter; Go gives one binary, already built in the ISO (the user decided) |
| A library for the menus of the installer | questions on one line work on every screen and over a serial line, and nothing must be kept up to date |
| `nixos-install --flake` | it builds after the format: an error would come with the disks already erased |
