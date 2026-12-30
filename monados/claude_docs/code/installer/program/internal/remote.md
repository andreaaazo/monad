<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# A cloud server, reached from the PC

The command `cloud` (`cmd/cloud/`) works on a machine of a provider from the PC of its owner, by
`internal/remote/` (ADR 0163). `packages.cloud` wraps it with our OpenSSH: `nix run .#cloud`, in
`monados/`. So far it only reads: `cloud look [USER@]ADDRESS` says what runs there, and whether the
machine can become a server.

## Who the machine is (`identity.go`)

- The owner writes the identity that the provider's console shows **before** the command shows one:
  whole, or its last 12 characters, 70 bits, where a console lets nothing be copied.
- `ssh-keyscan` then asks the machine for its ed25519 key. Another key stops the command: nothing is
  sent, and it does not log in. No flag skips it. `cloud-uefi` tries the right one and
  12 wrong letters, by the real command.
- The key goes alone into `provider`, in `$XDG_RUNTIME_DIR/monados-cloud/<address>/`, in RAM and for
  the owner only. `ssh` accepts that one alone and reads no configuration of the PC (`-F none`): a
  key of the owner with another name, or a passphrase, must be in an agent. Never by `sudo`, which has
  no such folder.

## What it finds (`facts.go`)

- One script, by `sh` as root or by `sudo` with no password, prints a fact a line; Go judges.
- It shows the name, for how long it runs and the mounted disks, but snap's loops, which hid them on
  an Ubuntu (trial). The machine writes on the owner's terminal as text alone: the facts are quoted,
  and `plain` of `cmd/cloud/` drops the rest from a failure, which holds the words of the machine.
- What a program prints is read up to 1 MiB, then it is killed: a hostile machine cannot fill the memory
  of the PC. The limit is of `cloud` alone (`AtMost` of `internal/command`): the installer has none.
- cloud-init ends a login as `root` with status 142: the command asks for the user of that Linux.

## What it must have (`needs.go`)

- The least: x86_64, 1800 MiB seen by Linux, a disk of 40 GB that is not removable, UEFI, Secure Boot
  off, a Linux that lets `kexec` start another (`kexec_load_disabled`, lockdown). It names all that
  is missing at once.
- A fact the machine does not say is refused, never guessed. Not mounted is not "off": Secure Boot and
  lockdown count as absent only where their folder is there and holds none.

## Open points

- `cloud reach`, which starts the system in memory, is 2d of
  `claude_docs/reports/designs/2026-12-30-a-cloud-server-installed-from-the-pc.md`.
- `sshd` on a port other than 22 is not reached. Not tried: a real provider.
