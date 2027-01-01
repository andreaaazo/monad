<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0272. A copy of a server is taken back only when the person says that nobody else had a PC of theirs

- Status: Accepted
- Date: 2027-01-01
- Area: `modules/folder`
- Decided by: the session `manager-monados`, by delegation of the user; its form by Claude

## Context

- `restore` took the newest copy that counts, of the stick or of a server (ADRs 0236, 0242). A signature says which PC made a change, not
  who sat at it.
- It wins on "no more to type that day" of ADR 0242, driver 2.

## Drivers

1. Secure (principle 16): what comes back is built as root on each machine.
2. Resilient: an honest owner loses as little as can be.
3. Essential (principle 10): what is asked that day.

## Options

| Option | Secure | Resilient | Essential |
| --- | --- | --- | --- |
| Status quo: the newest | no: each signature is good | all comes back | nothing |
| The stick alone, always | yes | the changes since are lost | nothing |
| Ask of each device that signed or came in since | no: a name can be changed, a change passed on by an honest PC | as the third | a list to judge |
| **Ask whether someone else may have had a PC since that day** | yes, by the word of the person | all with "no", else it says what stays | one question |

## Decision

- Chosen: the fourth. Only the word "no", typed on a terminal, takes the one of a server. Any other answer, or none, takes the stick's.
- It asks of the time since the two parted, and holds the names of the list that the passphrase closes alone. Of the files that change it
  names those that the stick has, `flake.nix` first, twenty at most, and counts the others.
- After a "no" another `flake.lock` asks for `nix flake update monad`: GitHub serves the commit of an open pull request under the name of
  the repository (trial).
- After the stick's it says what stays on the servers, for how long, and where to put the lost PC out.
- Why it wins: driver 1 over the first and third, 2 over the second.
- Details: `claude_docs/code/modules/folder/restore.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| The newest | driver 1 | reproduced | a chip held the key behind a touch |
| The stick alone | driver 2 | read | servers kept no folder |
| By device | driver 1 | four roads round it, reproduced by two critics | names were of the owner alone |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A "no" typed by habit | "no" is the word of who is sure; the files are named | none: a hope |
| The servers drop what stays | said with its day | Go test |
| Two copies of the stick apart | nothing is taken without the word | Go test |

## Confirmation

- `servers_test.go` of `restore`, `cmd/restore`; `folder-carry`, in CI.

## Critique

- The first form asked of each device by name: a PC took the name of another, and a change passed on by an honest one named the wrong PC.
  Accepted, reproduced: the question holds no name that came in since.

## Consequences

- With no terminal a restore takes the stick's.
