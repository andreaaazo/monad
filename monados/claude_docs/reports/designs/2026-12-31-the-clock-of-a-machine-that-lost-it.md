<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the clock of a machine that lost it, 2026-12-31

- Skill: /progetta
- Commit read: `1b4debf2`

## Summary

- chronyd follows two operators that agree, whatever the dates of their certificates, and finds three of the four without DNS, by fixed addresses.
- In `modules/network/time.nix`, for every role.
- Level: full, for the DNS and whom the clock trusts. Weights: Resilient 4, Secure 4, Essential 3.

*NTS*: time over NTP, with keys that a TLS certificate vouches for. *Operator*: who runs a time server.

## Goals

With its battery dead, a board starts at its own date, 2001 in a trial. No certificate is valid yet: no name resolves, no time server is believed.

- G1. The clock mends from any date, every certificate of today renewed: `clock`, a new test.
- G2. One operator alone, or one that proves nothing, moves nothing: `clock`; the false clock of `task bench:network`.
- G3. Names come back with it, and so updates: `clock`.
- G4. The mark of ADR 0144 stays: `test-seal`, `start_test.go`.

One part of the request fails: the start is at the board's date, not systemd's.

## Non-goals

- A network that blocks NTS: nobody can prove the time. A server's greeting says so; on a workstation a person sees it.

## Choices

### 1. The dates

| Option | Mends, off a year | Who moves the clock |
| --- | --- | --- |
| Status quo | no (tried: 1970, 2001, 2040, 2099) | one operator alone (tried) |
| `chronyd -s`, systemd's clock file | no; may hide 0144's mark | the same |
| **`nocerttimecheck 1`, `minsources 2`** | in 6 to 13 s (tried) | the network with two operators' keys, old ones too, or an authority's |
| The same, only behind the drift file or the build, by a script | not ahead, nor after it | the same, seldom |
| An authority for each operator (`certset`) | until one changes authority | no other authority |

- It wins on G1, with no code of ours. It loses to the script on when: every machine, as long as chronyd runs. The manual says until the first
  correction, but 4.9 counts one only during a key exchange (`nts_ke_session.c`, `deinit_tls`; tried by `Plan`).
- How far: anywhere in the first three corrections, then two hours a day (`makestep`, `maxslewrate`), until chronyd starts away from who did it.
- Today one live key does the same: "none decides alone" of `network.md` becomes true.
- The script would win if such old keys leaked. Out: Roughtime, a program; plain NTP, unproved.
- `maxntsretry 10`: a silent server is asked again within 17 minutes, not up to 6 days (`nts_ntp_client.c`), or a line back late mends nothing. NixOS has
  no option for it: the `server` lines go in `extraConfig`.

### 2. The names

A constraint: every name goes to Quad9 over TLS, always (the user decided).

| Option | With no clock | Constraint | Upkeep |
| --- | --- | --- | --- |
| **`networking.hosts`, three names** | yes: resolved answers with no network (tried) | holds: no query | addresses |
| `opportunistic` on the link, four names | yes (read) | broken | each `.network`, the provider's too |
| Port 53 for chronyd alone | yes | broken | three paths bound |
| Addresses only when DNS fails | yes | holds | they rot unseen |
| A delegate of resolved | no: no TLS setting | | |

- It wins on the constraint and has no fallback: what breaks shows each day.
- It loses on upkeep: PTB once had another IPv6 address (an older list). Hence increment 2.
- Netnod, whose ten addresses change, stays by name: two others suffice.
- chronyd may take an hour to leave a dead address (`ntp_sources.c`, `next_replacement`).
- If two of three moved while a machine was off, a person sets the time once (`installer/README.md`), and Netnod's name resolves.
- `opportunistic` would win if the user let four names out, which NTS shows anyway.

### 3. The halves of ADR 0144

- Nothing changes: the number goes by the time of `/run/monad-disks-start`, written at the start, or by `keep` (`mirror.sh`), not by the clock of now.
- Mended before or after it is written: one past the highest, `clock=lost`, and the status warns. Never mended: the command too, and restarts
  wait.

## Conflicts

- In 1, Resilient wins on Secure.

## Pre-mortem

1. Addresses moved, unseen. Hence increment 2.
2. A network reaches one operator, and the time stops. Hence two, not three, and the greeting.
3. A machine off for years trusts no new authority. The four use three today; else, by hand.

## Doors and blast radius

- All two-way.
- Every machine. Wrong, the clock drifts, then names stop.

## Surface

- No port, no privilege; old certificates are believed, of two operators: `clock`.

## Data and code

- Data: `modules/network/clocks.json`, names and addresses.

## Tests

- `modules/network/tests.nix`, unit: each line of chrony and each address, literal.
- `clock`, CI: a board at 2001, certificates that start later. One operator, authenticated (`chronyc authdata`): still 2001 after a minute; red
  without `minsources`. Then all: right within a minute, and a name over TLS. Then 2105, no cookies: right again.
- The script of 2, unit: an address gone, one added, silence.

## Plan

1. `feat(monados): let a lost clock find the time by itself`, 450 lines, once the greeting is in `main`. `time.nix`, `clocks.json`, `tests.nix`, `clock`
   in `vm-test/`; the false Internet out of the benchmark (`~/.local/state/monad/false-internet.patch`), with the fixed addresses; `network.md`,
   `health.md`, `boot/turn.md`; in `installer/README.md`, the time by hand after an hour.
2. `ci(monados): tell when a time server changed its address`, 250 lines, after 1, by `/devops-implementa`. A script of `scripts/clocks/` compares
   `clocks.json` with the DNS, in a job of `settings.yml`, not `monados-release.yml`, where to ask again could publish a release; `topics/ci.md`.

## Rollout

- The next update restarts chronyd alone; then `chronyc tracking` says `Leap status : Normal`.
- Back: `nh os rollback`, when `timedatectl` says not synchronized for an hour.

## To decide

1. A line of the checklist, "Reversibility and blast radius", for 4 and B2: "A mitigation that another work brings, not yet in the default branch, is a
   prerequisite of the increment that leans on it, never of its docs alone." Its case: a design whose risk is told by a slice that only another
   branch holds. Recommended and answered yes: accepted by the manager session, on the user's delegation, written by a work of its own.

## Independent design

- `Plan` agrees on 1 and 3. On 2 it chose `opportunistic`, which changes a decision of the user; its fear of addresses is increment 2.

## Independent critique

- Level: full, because it changes the DNS and whom the clock trusts, in a critical part.
- Critic: `.claude/agents/critic.md`, two, each with a half; B is the second.
- Count: 11 findings: 11 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 231000 tokens, 3 minutes.
- Plan: `opportunistic` for four names; it changed the retries and what 1 claims. 247000 tokens, 13 minutes.
- 1: a dead address may hold chronyd for an hour. Said, and the signal waits an hour. `work:`
- 2: two of three moved while a machine was off, with no way out. By hand, in `installer/README.md`. `work:`
- 3: `certset` was not weighed. A row. `work:`
- 4, B2: the greeting that tells is not in `main`. Increment 1 waits for it. `bar:` above.
- B1: a forged correction lasts. Said, with what ends it. `held:` `claude_docs/principles.md`, 15.
- B3: one operator that never answered would pass the test. It must be heard first, and red without `minsources`. `work:`
- B4: no test held the return of the dates. They do not return in 4.9: the claim is gone. `held:` as B1.

## Sources

- chrony 4.9, systemd 262.2, nixpkgs `7xckwygy…`, pinned sources, 2026-12-31; `zeit.ptb.de/files/ptb-ntp-services.json`.
- Trials: chronyd under libfaketime against the four real servers, with no DNS, over IPv4 alone too; resolved with no network. The board at 2001:
  `monados-greeting-of-a-server`.
- Not verified: the whole chain in a virtual machine; a real board.
