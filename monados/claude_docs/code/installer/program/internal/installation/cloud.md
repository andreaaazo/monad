<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How a cloud server is installed from the PC

`cloud prepare HOST ADDRESS`, run in `monados/` of the owner's repository after `cloud reach`: `PrepareCloud`
(`internal/installation/cloud.go`) runs the steps of the ISO that write the files of a host, their programs
divided between two machines, and writes nothing on the server. `cloud install` (`InstallCloud`) then erases the
disk of the server and installs the host. The owner's steps: `installer/README.md`.

## The files and the build, on the PC

1. It refuses a folder with no `flake.nix`, before it writes there; then the role unless the questions hold it: today, by
   `notYet`, always but in the slice.
2. It refuses an existing host that is not a cloud, or whose data are invented.
3. The disks of the server, by their place (`machine.md`), then its hardware report, filtered by `redact.nix` in a
   pipe: never whole on the PC's disk.
4. `host.nix`: a new one starts from the role `cloud`, so the role is not asked (`interview.md`).
5. `git add --intent-to-add` of `host.nix`, `facter.json` and the `person.nix` of who enters: Nix reads no untracked
   file of a repository, and reads these with no content staged (trial). No other file: what Git knows goes into the Nix
   store, that everyone reads. From then on `git commit` leaves them out and `git stash` refuses (trial), so each ending
   gives the `git add` to run.
6. The evaluation, by the path of the repository and not by `path:` as on the ISO, which would copy each untracked file
   into that store. Then the system and the format script are built on the PC.

`install` first asks what `look` does. Each failure up to here says that no disk was touched, and what to run
again. The files of a stopped run stay, and the next asks only what is missing.

## The installation, on the server (`cloud_install.go`, `order.go`)

The secrets are made where they stay (ADR 0164), so the steps of the ISO run there: `packages.cloud-server`, sent with the
script of the format into the store in memory, reads its order in `/run/monados-cloud/order.json`.

1. `cloud-server begin`, on the PC's terminal (`ssh -t`): it finds the disk by its place, stops on sectors not of
   512 bytes, or one that stays and shares its data (`spare`), reads both ends, asks a password of 15 characters, as a
   web console stops no guess (not at home: the user decided, 2026-12-31), shows the 64 letters and asks two groups. The
   last screen names what is erased, and takes the host's name.
2. It formats, writes the password, the key of the machine, the identity and the boot's keys. The PC reads back
   two public things: `key.pub`, which replaces that of the host only now, and the identity.
3. The PC copies the system into the new disk's store: what the public cache holds, the server takes from there.
4. `cloud-server finish`: `nixos-install`, which writes the start last (ADR 0130), the start read back, the log kept.
5. The PC says what comes next, restarts the server in two seconds, and once it answers forgets the identity of the
   system in memory.

- No key goes into the provider's firmware, no copy of the repository on the server.
- `cloud-server` holds a lock that its children inherit: a second run waits for what a lost first one still does.

## What it says when it stops

`cloud-server` ends with 1 before the erase, 3 after it began; any other ending, as a lost connection, is unknown:

| When | What it says of the disk |
| --- | --- |
| up to the name typed | this run left it as it was |
| the connection lost while the server asks or formats | the same if the name was not typed yet, else lost |
| from the format to the end of the copy | what it held is lost, and nothing starts from it |
| while the start is written | whole or not: how to see it, by the console and the identity |
| after it | installed: restart it |

A long step says each minute that it goes on (`still.go`). Every row but the last gives the command that begins again.
The last passphrase shown before the name was typed opens the disk, also if a later run stopped sooner.

What runs there, and its words: `remote/inside.md`. Questions and filter come from
`installer/program/questions.nix`, as the ISO's.

## Its test

- Go: each refusal, the order, the words of each failure. nix-unit: the roles refused. `test-cloud-server`: the lock.
- `test-installer-letters`: seven layouts have the letters on the same keys.
- `cloud-uefi`: `claude_docs/code/installer/vm-test/cloud.md`.

## Open points

- No real provider tried.
