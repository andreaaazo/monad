<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0237. A new machine is offered what the other machines of its person chose

- Status: Accepted
- Date: 2026-12-31
- Area: `installer`, `flake-modules`
- Decided by: the session `manager-monados`, on the user's delegation; that each setting is stated in its host, the user

## Context

- The user wants a configuration of the person, not of PCs. A second machine asked again the sound, Bluetooth, desktop,
  keyboard, Wi-Fi and time zone.
- ADR 0196 says "`iso` holds the people and no host": this one wins on that line, for these six values and the battery.

## Drivers

1. A person says a thing once (principle 19).
2. A setting is stated in its host alone (principle 9).
3. The stick is in clear (principle 16).

## Options

| Option | Told once | One source | Private |
| --- | --- | --- | --- |
| Status quo: ask all | six questions again | yes | nothing of a host |
| Defaults in `person.nix` | yes, in the cloud too | a setting in two places | the same values |
| Every `host.nix` on the ISO | yes | yes | serial numbers of disks |
| **The values, computed as the ISO is built** | yes | yes | the values, no name |

## Decision

- Chosen: `installer/iso/choices.nix` takes them from `monad.host` of each host that is no placeholder, equal sets once, by
  person; the installer offers them in one list, "ask me each" last.
- The rule: what can change later with no reinstall, as the role says, and the time zone. Disks and hibernation are always
  asked; the battery only orders the list.
- A value in `host.nix` stays. A set with a value unknown to this version is not offered: a host that lacks a value, or
  has a wrong one, is left out as the ISO is built, with a warning.
- When only a text is missing, as the time zone of a server, Enter alone takes it in its own question.
- Why it wins: driver 1 over the status quo, 2 over `person.nix`, 3 over the whole hosts. It loses to `person.nix` in that
  each ISO evaluates every host.
- Details: `claude_docs/code/installer/program/internal/interview.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | six questions of sixteen (`answers.py`) | nobody had a second machine |
| `person.nix` | driver 2 | the user refused it | a setting were of the person alone |
| Every `host.nix` | driver 3 | `device` holds a serial number | the stick were encrypted |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| One unfinished host stops every ISO | it is left out, with a warning | `scripts/test_folder.py` |
| The ISO tells more of a host | what is taken is a written list | a marker in every disk, stick, key and name is not in `installer.json` |
| A new field of the role is forgotten | two lists, offered or not | red in `choices-test.nix` |

## Confirmation

- `choices-test.nix`, `choices_test.go`, `answers.py`: with one other machine, five questions fewer.

## Critique

- Both critics: one unfinished host stopped every ISO of its folder. Blocking, accepted: the warning above.

## Consequences

- Who finds the stick reads these values, beside the name and email already there.
