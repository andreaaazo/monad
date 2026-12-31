<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# A cloud server, reached from the PC

The command `cloud` (`cmd/cloud/`) works on a machine of a provider from the PC of its owner, by
`internal/remote/` (ADR 0163). `packages.cloud` wraps it with our OpenSSH: `nix shell path:.#cloud`, in the
owner's folder. `cloud look [USER@]ADDRESS` only reads: what runs there, and whether the machine can become a
server. `cloud reach PERSON [USER@]ADDRESS` does the same, then starts the system in memory of
`installer/memory/` in place of its Linux: alone, a rescue system. None of these
writes a disk. `cloud prepare` and `cloud install` then: `installation/cloud.md`. `cloud mend`:
`installation/mend.md`. Which programs run on the server: `remote/inside.md`.

## Who the machine is (`identity.go`)

- The owner writes the identity that the provider's console shows **before** the command shows one:
  whole, or its last 12 characters, 70 bits, where a console copies nothing.
- `ssh-keyscan` then asks the machine for its ed25519 key. Another key stops the command before it logs in or sends.
  No flag skips it. `cloud-uefi` tries the right one and an impostor.
- The key goes alone into `provider`, in `$XDG_RUNTIME_DIR/monados-cloud/<address>/`, in RAM and for
  the owner only. `ssh` accepts that one alone and reads no configuration of the PC (`-F none`): a
  key of the owner with another name, or a passphrase, must be in an agent. Never by `sudo`, which has
  no such folder.

## What it finds (`facts.go`)

- One script, by `sh` as root or by `sudo` with no password, prints a fact a line; Go judges.
- It shows the name, its uptime, BIOS or UEFI, its static addresses, what it still asks the network, and the mounted
  disks but snap's loops.
  The machine writes on the owner's terminal as text alone (`Plain`).
- What a program prints is read up to 1 MiB, then it is killed (`AtMost` of `internal/command`): the PC's memory is safe.
- cloud-init ends a login as `root` with status 142: it asks for the user of that Linux.

## What it must have (`needs.go`)

- The least: x86_64, 1800 MiB seen by Linux, a disk of 40 GB, not removable, BIOS, or UEFI with Secure
  Boot off, a Linux that lets `kexec` start another (`kexec_load_disabled`, lockdown). It names all it lacks at once.
- Its network, read by `ip -json`: `network.go`, in `claude_docs/code/installer/memory.md`.
- A fact the machine does not say is refused, never guessed. Not mounted is not "off": BIOS, Secure Boot and
  lockdown count as absent only where their folder is there and holds none.

## How it takes the place of a Linux (`reach.go`, `start.go`)

1. In the owner's folder alone (`CheckFolder`, `installation/cloud.md`), it builds `path:.#lib.inMemory.<person>`,
   by the `nix` of the PC, before it asks anything: a mistake in `people/` stops nothing.
2. The checks of `look`. Then it says that the Linux stops as when the power goes, since `kexec` shuts
   nothing down, and shows the keys that will enter. It has the name of the machine typed; its address,
   when the name is empty, `localhost` or odd. No flag skips it (the manager decided).
3. `ssh-keygen` makes the identity of the system in memory, one a run, in the private folder; `cpio` packs
   it with the file of its addresses, and the folder loses both at once. Its public half is `memory`, beside `provider`.
4. The four files go to `/dev/shm/monados`, for root alone: the archive with the identity before the
   initrd, as `claude_docs/code/installer/memory.md` says.
5. `kexec-boot`. When it works the ssh dies, by `ServerAliveInterval`. A script that ends started nothing, nor
   did a lost ssh after which the old identity still enters: the Linux runs (`errStayed`).
6. It tries the new identity for 3 minutes. Each failure has its words: the way back is a restart.
7. A Linux that stays is cleaned of what was sent, after Ctrl+C too, or it says what is left.

Run again while the system in memory runs, `look` and `reach` know its identity by `memory`, and say how to enter it.

## Two runs, and a machine that stands still

- One `look` or `reach` of this PC at a time on a machine (`lock.go`), since they share files here and in `/dev/shm`: a
  second is refused at once. The lock ends with the program. Not two PCs or addresses.
- A command that stands still where `sshd` answers is left after 2 minutes, a sending 2 minutes after ssh took its last
  piece (`limit.go`; trial): the person restarts the machine. What the others read there has the limit too,
  with their own words of what to do.

## Open points

- `/dev/shm` mounted `noexec` reads as a missing `kexec` (inferred).
- `sshd` on a port other than 22 is not reached. Not tried: a real provider.
