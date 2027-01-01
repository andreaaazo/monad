<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How a new device comes in

`sudo monad-folder let-in`, on a device that is in, near a PC that an ISO of its folder installed (ADR 0238). `enter.nix` holds the command and
the port, `guest.nix` their names.

| Part | What it does |
| --- | --- |
| `cmd/monad-folder/letin.go` | the command, as root: its order, the question, what the owner reads |
| `internal/tunnel/door.go`, `guest.go` | the door on the PC that is in; the errand behind it; the key of a guest |
| `internal/device/entrant.go` | what a new device says of itself, and the identity that the owner compares |
| `internal/meet/guest.go` | the new PC: how it waits, what it gives, when it is in |
| `internal/look/word.go`, `came.go` | a change that leaves by its command; who came in |

## The new PC

- It is a guest while its folder names other devices and has no history (`claude_docs/code/modules/folder/joining.md`). Its interface holds the
  guest key of the first of them, in order of name; the port is the one of its visits, for the link alone. It calls nobody.
- Its terminal says on which device to type the command, and the identity to compare there.
- To who connects inside the tunnel it gives its name and its `devices/` file, then waits 15 seconds for the word `in`. Only the private key
  of a device that is in reaches it. No sshd starts until then, and nothing else is given.
- Told `in`, it takes its own key, on the same interface, whose number the socket of the visits is bound to, and visits the others. The note
  is in `/run`: after a start with no visit yet it is a guest again, since the word may have come before the other opened its port. Then
  `let-in` is typed again, and asks nothing.

## The PC that is in

1. Root asks the person's side how the folder stands: on a branch, in a merge, with a key in it or with no history, it stops before it looks.
2. The door: the interface is made in the network of another program of ours, which ends with it. `systemd` and the folder never see it.
3. It calls the guest of each device of the folder on each link, cables first, five times: 0.6 s when one is there, 5 s for nobody (trial). It
   waits half a second more, for a second one that answers. The port takes an answer of WireGuard alone, by its size and first bytes, and a
   chain before the firewall counts who sends one: after it, conntrack would hide who answered a minute ago (trial).
4. The door shuts, then the owner reads and types: nothing is open while a person thinks.
5. The change is signed as the person, by a unit of a moment that holds the agent (`systemd-run`), confined as the look: root reads no file
   of theirs. Its job replaces the stop that the word before left on the socket of the agent, else systemd refuses it (`folder-put-out`).
6. The door opens again, and says `in` to who gives the same as before, letter by letter.

- What was found is dropped when the machine slept meanwhile: the minute of the port stops in a sleep, so it may wake on another network.
- With no other device in the folder the port of the visits is closed until `nh os switch`, so the command ends with it.

## A change that leaves by its command

- `Look.Tells` makes one change on the last one given, with its files alone, judges every machine with it, and brings it into the folder as
  an arrival: what the owner is writing stays, and waits as before. A commit by hand that waits comes after it.
- Refused, it changes nothing: a machine that does not evaluate, no network for a new lock, an edit on the same file.

## Who came in, went, or changed

- `came.json`: each file of `devices/`, a server and a stick too, that came, went, or has another key or address. Each look says it, 1440
  times, a day of use, until it is as before the first change of that day.
- By whose word, `hands.go` reads from the graph and the signatures: all those whose change has a thing otherwise than every change before it,
  by the key that they had then. A thief chooses the order, the words and the names of now, and none of these.
- No line says which of two it was, nor gives a machine back a key that it may have changed itself. Its own file a PC writes again at the
  next look, untold.

## Open points

- Not tested: a real Wi-Fi, two cards on one network at both PCs, a true suspend.
- Who is on the link can fake an answer, and so stop each `let-in`, with nobody let in: the words then say to use a cable.
- A PC with a history of its own is never a guest: only a new installation makes it one.
