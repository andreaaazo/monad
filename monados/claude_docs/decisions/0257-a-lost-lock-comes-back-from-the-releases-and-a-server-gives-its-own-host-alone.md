<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0257. A lost lock comes back from the releases, and a server gives the files of its own host alone

- Status: Accepted
- Date: 2027-01-01
- Area: `README.md`, `installer/README.md`, `modules/boot`
- Decided by: the session `manager-monados`, by delegation of the user

## Context

- ADR 0225 takes back from a server the lock that is empty, and that of the version that works. This wins on that line: who was
  `root` on one server could choose what every machine runs.
- The two `tar` of `installer/README.md` took all of `hosts` and the secrets from one server, the first the lock too.

## Drivers

1. Secure (principle 16): a server decides for no other machine.
2. Essential (principle 10): what the owner reads and types.
3. Reversible (principle 17): the release that worked comes back.

## Options

| Option | Secure | Essential | Reversible |
| --- | --- | --- | --- |
| Status quo | no | one command each | yes |
| **Empty: delete it, then the first step** | yes | one command | the newest, tried |
| Empty: delete it, then the tag | yes | a tag to find | undone by `--update` |
| **Did not stay: the tag of its release** | yes: one app makes them | two commands | yes |
| Did not stay: the commit that the server prints | a fork's may pass (not verified) | 40 letters | yes |
| `tar`: `hosts/<host>` | no: a link leads elsewhere (test) | as before | yes |
| **`tar`: its plain files, by `--to-command`** | yes | a longer line | yes |

## Decision

- Chosen: the three in bold. On a PC with monadOS that runs that version too, `git restore flake.lock`: its history holds the lock
  that it keeps.
- Why it wins: driver 1, for a page to open when a version did not stay. The tag is in one row only: Nix refuses an empty lock
  with `--override-input` too (trial), so it is deleted in any case, and the first step writes the newest. 0225 refused that for
  driver 3, yet says that a lock moved by `--update` is as good as deleted.
- Details: `claude_docs/code/modules/boot/remote.md`, `claude_docs/code/installer/steps/lost-pc.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1 | trial | nobody could enter a server |
| The tag for an empty lock | 2 | step 4 | without `--update` |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The server lies on its commit | no tag, or an older release, which `nh` shows | trial |
| The lock is lost while a version waits | the first step tries it again | `guard.go` |
| A fork has no releases | a commit that its own list shows | trial |
| A secret is only on a server | no role reads one | `monad.secrets.values` |
| A false `host.nix` reads another file | that server alone gets it; no secret is in clear | inferred |

## Confirmation

- `installer/test_lost_pc.py`: what is read of a server, and false archives. `update-cut`: the lock deleted, and by the tag.

## Critique

- A link inside `hosts/<host>` still led elsewhere at the second `tar`. Accepted: no link is extracted.

## Revisit when

- A server reads a secret.
