<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How two devices of a folder meet

WireGuard outside, SSH inside, each takes and nobody writes on another (ADR 0235). A device not in yet: `let-in.md`. `meet.nix` holds the units, `wire.nix` the name, the
network and the port of the tunnel, `program/internal/tunnel/` who is found, `program/internal/meet/` what is taken.

## Alone, and with another

- `monad.folder.others`: `lib.machines` finds in `devices/` another file with `meets`. The port opens at the `nh os switch` that lets the
  first other device in. The interface goes at the next start once none is left.
- `devices.nix` reads each file by its text, so one cut short stops no machine, and only when flat: words and numbers, no escape, each
  name once, under 8 KiB. **A field added later is flat too, or the version goes up**: Nix leaves another file out with no word. A look takes
  no other file either (`isPlain` of `internal/device/`).
- `monad-folder-meets.service` makes `/persist/keys/folder_wireguard`, root's alone, also on a PC alone: the ISO of the next one carries its
  public half, in `devices/`. Root writes it in a folder of its own, where nobody puts a link.
- `devices/<name>.json` holds `meets`, that key, and `person`, the login name: an sshd that is not root lets in its own user alone.

## The way of a visit

1. The look asks for one, in `/run/monad-folder/meeting.json`: a change was not told, a card found a network where a device was not looked
   for, or an hour passed, ten minutes while one of them gets nothing here (`joining.md`).
2. `monad-folder-visit.path` starts it. The visit deletes the request first, or it would start for ever.
3. `monad-folder-call.service` finds the others. It is a system user with `CAP_NET_ADMIN` and no right on any file: it follows no link and
   takes keys of the right form alone. The tunnel gets its key last: a call cut before that is made whole by the next.
4. `monad-folder-visit.service`, the person, takes `refs/monad/folder` of each one found into `refs/devices/<name>`, by `git fetch`. It
   talks to the tunnel alone (`IPAddressDeny`). 1 GiB memory, 256 MiB a file and 1 GiB of history hold a device turned bad.
5. The other hears it at `monad-folder-hear.socket`, bound to the tunnel and out of `sockets.target`, or a switch stands 300 s (CI).
   With no tunnel it waits 90 s, and stays inactive (`unit.c`, `device.c`). One sshd for each visit, as the person, with no network. A visitor
   with a change that this one never saw is visited back, once.
6. `monad-folder-news.path` starts a look when something came: one after each visit ran for ever (VM).

## Who is found

- A packet goes to `ff02::1`, all the machines of the link: the right one answers, in 13 ms (trial).
- Five packets when a card finds a network, spread among the cards, the cables first; two where it was last heard. The kernel repeats one each
  5.2 to 5.7 s (trial): the call counts them, and only changes their address.
- The call reads the kernel after each address: who answered before it gets back the link of its packet.
- Then its address is `[::1]:9`, so nothing leaves, and no hour looks for it again: it is found when it calls, or when a card finds its
  network again. A peer is never removed and added: the kernel would forget which of its packets are old,
  and answer a stranger who recorded one (trial).
- `/run/monad-folder-call/called.json`: who is here, and who was looked for, by card and by how many times it found a network
  (`carrier_up_count`).
- A device heard less than three minutes ago is left alone, or a new search cuts what it is taking for 26 s (trial).
- The address in the tunnel is from the SHA-256 of the public key: WireGuard lets no other device have it.
- The rule of the port asks for a socket (`socket wildcard`), or the kernel answers "port unreachable" before the first call.

## What is given

- `ForceCommand` for every key: `git upload-pack`, with every name but `refs/monad/folder` hidden. sshd passes on no `GIT_PROTOCOL`, so Git
  speaks version 0, which refuses a draft even to who knows its hash; version 2 gives it.
- The host key is the one of the device, held by the agent. `StrictModes=no`: systemd makes the folder of those keys for that visit.
- `mlkem768x25519-sha256` alone: what is recorded today stays closed.
- A cut changes no name; the next visit deletes its `tmp_pack_*`.

## What the owner reads

In `notices.json`: a device never heard, since some Wi-Fi keep their machines apart; one not heard for
a week; one that gives nothing, why; a tunnel that does not open.

## Open points

- ADR 0235, "Not held". In a flood WireGuard also sends a cookie to who knows the public key (`receive.c`).
- A file of `devices/` with a zero byte stops every machine: Nix refuses to read it. Left so.
- Not tested: a real Wi-Fi, a battery, a suspend.
