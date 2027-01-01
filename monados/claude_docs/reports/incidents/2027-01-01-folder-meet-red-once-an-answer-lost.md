<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Incident folder-meet red once, an answer lost, 2027-01-01

- Skill: /sre-indaga
- Commit: `22febc05`, red; read and cured on `2f72ed69`.
- Severity: SEV 2: `Gate` was red on `main`, by this among others; no system hurt.

## Summary

- `folder-meet` waited 150 s for a change that never reached the laptop: its search had found nobody, with the other PC there.
- A fault of the program: an answer that comes between two commands of the search is taken for none.
- Cured in the search, with three stories of it in Go.

## Impact

One red in two runs of that commit, none in the three after. On two PCs: they do not meet on that network until a card of one
finds it again, or the other calls.

## Way back

None needed: no release holds the folder yet.

## Timeline

2027-01-01, UTC, from git and the jobs:

- 02:51: #560, the search.
- 03:16: green on `22febc05` (53078624116). 03:28: red on the same commit (53078624086).
- 03:49, 04:05, 04:53: green (53079014657, 53079014609, 53086316631).

## Root cause

1. `lap` finds its network again at 97.8 s, and searches from 162.8 to 192.9: 30.16 s (the log). Five packets with no answer
   take 23 s (`claude_docs/code/modules/folder/meet.md`): its kernel had stopped repeating, and it does that once it has a session.
2. `follow` reads the kernel, sees that a packet left, and gives the next one the address of all the machines of the link
   (`call.go`). An answer that lands between the two opens the session, and its address is written over.
3. `listedAs` left out a device with such an address, and `talks` takes one with no link for silent (`wire.go`).
4. So the search runs to its limit, 30 s with one card, and finds nobody (reproduced in Go: 30 s, one packet, nobody).

- For the red run, 2 is inferred: its log does not show the state of WireGuard.
- Trigger: a slow runner, where the two commands stand further apart. Cause: a read and a write with the kernel between them, and
  a state that the read calls impossible.
- The skill: `/implementa`, a row in "Escapes", which goes with the next change of `claude_docs/skills.md`, as #600 writes that line.
  Its checklist asks for no state between two commands. No proposal: one case.

## Detection

CI, once. A green run hid it three times.

## Fix

Drivers, by weight: 1, whoever answered is found; 2, no session is cut; 3, small.

| Option | 1 | 2 | 3 | Loses on |
| --- | --- | --- | --- | --- |
| **A take it as heard, and give it back the link of its packet** | yes | yes | ten lines | chosen |
| B take it as heard alone | yes | no: with two cards its data go to the wrong one | three lines | 2 |
| C set the address only when the card changes | with one card alone | the same | two lines | 1 |
| D search again at once | late | yes | a loop | 1 |
| E as it is | no | no | nothing | 1 |

- A loses on 3. B is the runner-up: it wins if no PC had two cards.
- Searched: WireGuard takes the address of a peer from each packet that it accepts (`receive.c`), so the first word of the other
  gives it back; `wg` has no command that sets an address only if it did not change.
- Door: two-way.
- Replayed: `lap` stops at the answer, and takes the change.

Actions, one commit: 1, A; 2, the stories.

## Regression test

- `call_test.go`: an answer just after the kernel was read, with one card and with two; a call as the search begins. Red without
  each line.
- Only CI: `folder-meet`, which shows the fault once in several runs.

## Lessons

- The time of a wait told more than its words: 30 s, not 23.

## Independent critique

PENDING

## Sources

- The log of 53078624086 and the jobs of the others, by `gh`, 2027-01-01.
- Linux 6.18.71: `drivers/net/wireguard/receive.c`.
- Not verified: two true PCs.
