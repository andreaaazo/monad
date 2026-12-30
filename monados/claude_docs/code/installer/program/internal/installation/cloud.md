<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How a cloud server is prepared from the PC

`cloud prepare HOST ADDRESS`, run in `monados/` of the owner's repository after `cloud reach`: `PrepareCloud`
(`internal/installation/cloud.go`) runs the steps of the ISO that write the files of a host, with its programs
divided between two machines. It writes nothing on the server: `install`, not built yet, will be the first.

## The steps

1. It refuses the role unless the questions hold it, before it reads or asks anything: today, by `notYet`, always. Only
   the slice opens it (`cloud.override { schema = …; }`). The real server is the owner's to open.
2. It refuses an existing host that is not a cloud, or whose data are invented.
3. The disks of the server, by their place (`machine.md`), then its hardware report, filtered by `redact.nix` in a
   pipe: never whole on the PC's disk.
4. `host.nix`: a new one starts from the role `cloud`, so the role is not asked (`interview.md`).
5. `git add --intent-to-add` of `host.nix`, `facter.json` and the `person.nix` of who enters: Nix reads no untracked
   file of a repository, and reads these with no content staged (trial). No other file of those folders: what Git knows
   goes into the Nix store, that everyone reads. From then on `git commit` leaves them out and `git stash` refuses (trial),
   so each ending gives the `git add` to run. The commit stays the owner's.
6. The evaluation, by the path of the repository and not by `path:` as on the ISO, which would copy each untracked file
   into that store. Then the system and the format script are built on the PC.

Each failure says that no disk was touched, and the command to run again. The files of a stopped run stay, and the
next asks only what is missing.

## What the command knows

- Which programs run on the server, and what becomes of its words: `remote/inside.md`.
- `installer/program/questions.nix` is what the ISO's `installer.json` and the PC's command share: the questions, the
  release, nixpkgs. `cloud.nix` gives its path by `MONADOS_QUESTIONS`.

## Its test

- Go: each refusal, the order of the steps, the words of each failure. nix-unit: the command refuses the same roles as the ISO.
- `cloud-uefi`: the PC, with no network, prepares a server in memory from a repository in Git, and builds its system.
  `installer/iso/closure.nix` gives it what a system needs to be built offline, as to the ISO.

## Open points

- The build prints nothing until it ends: a first one downloads for minutes.
- Not tried: a real provider.
