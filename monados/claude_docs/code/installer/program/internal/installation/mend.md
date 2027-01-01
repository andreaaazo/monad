<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How a cloud server is mended from the PC

`cloud mend HOST ADDRESS`, run in the owner's folder after `cloud reach`: a lost SSH key, a forgotten
password, a start that fails. `MendCloud` (`cloud_mend.go`) works on the PC, `Unlock` and `Mend` (`mend.go`) on the
server, as `cloud-server`. It writes a new version of monadOS, and erases nothing. The owner's steps:
`installer/README.md`.

## Why the steps of home

It uses the steps of `installer repair` (`repair.md`), not the mount script of disko (ADR 0180): one way for the same loss, and
each step that opens knows what to close. `enter` and `mounts` of the plan are of both roles, and two steps ask whether the
host has arrays. Without them the start of a cloud disk is not mounted, or the screen looks for a disk that is out: a Go
test sees each.

## A lost key

The rescue system of DigitalOcean knows only the keys the server was made with (its page "Recovery ISO"), the lost one too.
So the steps have the PC write the new key there by a password, in place of every other, before `cloud reach`. Until then
the lost key enters: the steps close port 22 to other networks first, where the provider can, then look who entered.
With no firewall an intruder can hide it: then a new server.

## The order

1. PC: the host has its files here, or the guide takes them from the disk (`claude_docs/code/installer/steps/lost-pc.md`),
   and the role cloud. It evaluates and builds the system alone:
   the script that erases is neither built nor sent.
2. Server, `unlock`: it reads who enters the system in memory. One older than the change of `person.nix` lets the lost key in
   as root while the disk is open, so it stops. What an earlier run left open is closed. The disk is found by the labels of
   its two partitions, one of each and on one disk, or it stops: a rescue system may show it at another place (trial).
3. The passphrase, asked again when it opens nothing; whose disk it is; the keys of each version on it; the new password,
   of 15 characters as at the installation. The SSH identity and the key of its secrets (`key.md`) are read too. Then the network, when the file of the disk is not the one that `cloud reach`
   made: it shows both, with what each asks of DHCP and the routers, and asks, `keep` or `change`, since a rescue system
   that hides an address looks like a server that has changed. `keep` is refused when no card here has the MAC of the
   file, as after a copy. A disk with no file takes the one found, and it says so.
4. The screen says which keys enter, a device of the folder too, and which no more, and takes the word `repair`. Then the
   password is written, beside the old one first.
5. PC: the system is copied into the store of the disk, which stays open.
6. Server, `mend`: `nixos-install`, the start read back, and only then, when a key leaves, `monad-boot retire` and the old
   generations deleted. The keys are read again: it is another process.
7. The PC says what comes next, and restarts the server.

## What it says when it stops

| When | What it says of the server |
| --- | --- |
| before the disk is opened | this run touched no disk |
| up to the word `repair` | no file changed |
| from there to the end, or the connection lost in between | its files are whole; it may not start, and the old keys may still enter |
| after it | installed: restart it |

What fails closes the disk (`obey`), and so does a lost connection. Lost while the PC copies, when nothing of ours runs on
the server, it stays open for the next run, which closes it first (`cloud-mended`).

## Never after an intruder

It keeps what `root` left there, as `installer repair`: delete that server, and install another.

## Its test

- Go: `mend_test.go`, a fault at each step and what is closed after it; `cloud_mend_test.go`, the order and each state said.
- nix-unit: how the disk of a cloud is opened, by the plan.
- `cloud-uefi`: `claude_docs/code/installer/vm-test/cloud.md`. `cloud-mended`, cut in the copy and in the last step:
  `cloud-mended.md` beside it.

## Open points

- A disk whose table of partitions is lost, or whose LUKS header is: nothing here mends it.
- With a full store `nixos-install` stops for lack of room, as at home.
- No real provider tried.
