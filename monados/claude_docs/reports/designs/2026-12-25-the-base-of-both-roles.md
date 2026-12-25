<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the base of both roles, 2026-12-25

- Skill: /progetta
- Commit: 6a699603
- Budget: 1800 words (the session `manager-sessioni-claude`, which the user delegated, 2026-12-25)

## Summary

- One way in, SSH by key for the one person of the host; at home nothing answers a client off
  the wired networks, not even a ping. The machine never sleeps; its journal has limits.
- Three new slices, `ssh`, `awake`, `journal`; one setting in `network`; `user` and the base in
  the server role; `sshKeys` in the person.
- Level: full (what listens, keys, `modules/network`).

## Goals

Increment 2 of `claude_docs/reports/plans/2026-12-25-the-server-and-cloud-roles.md`: S1 to S5,
S11, S14 and H12, as the specs of the day write them. Each is met when the VM test `ssh` is
green; S2, and every value, by the unit tests. Not all of it ran here: "Tests" says what is left.

What did not hold in the request:

- "90 days" as `MaxRetentionSec=90day` keeps a line longer: journald deletes only when it
  rotates, monthly by default (`journald-manager.c`, read).
- About 1400 lines, not 900: two increments.

## Non-goals

- The rest of the server role, Wi-Fi off, a host: increment 5; `cloud`: 10.
- Making the identity, showing it, keeping a copy: 6, 9. Starting sshd again after it gave up: 3.
- The real key: the owner, after `/security-analizza`.
- The workstation's journal: `README.md` wants it in RAM.
- A VPN that ends on the server: H12 silences its clients, who come by another card. A port of a
  container is forwarded, not hidden: an open point of `modules/network`; no server runs one.

## Choices

Drivers, in order: **closed** (principle 16); **the owner never locked out** (resilient);
**native and least** (8, 10).

### H12: who gets an answer

| Option | Closed | Owner never out | Least |
| --- | --- | --- | --- |
| Status quo: the port answers all | no | yes | yes |
| **nftables asks if the source has a route by the wired card it came from; the default route lives in a table the question skips** | reproduced: SSH and ping silent from afar and by another card, also after a forged redirect and "Packet Too Big" | no state to lose; reproduced after a switch of the firewall | 1 rule, 1 chain |
| The same question, the default route ignored by its length (`SuppressPrefixLength`) | no: "Packet Too Big" opens it on IPv6 (reproduced) | as above | 2 rules |
| `NFTSet=prefix`, documented for this | yes | no: a switch that changes the firewall empties the set (reproduced) | a set |
| Private ranges | no: other private networks | not by IPv6 | 1 rule |
| Replies with TTL 1 | yes | no: containers of their PC | 1 rule |

- Why the table: Linux keeps what "Packet Too Big" teaches as a `/128` copy of the default
  route (`net/ipv6/route.c`, 6.18). Any host the server spoke to can send one. The copy stays in the
  table of its route, which the question never reads.
- `monad.network.clients`, `wired` or `anywhere`, has no default. The workstation says
  `anywhere`: the derivation of `vader` stays the same.
- Refused, for they would make a far client near: routes pushed by DHCP and IPv6, redirects, the
  routes to DNS and NTP.
- The wired cards get a group; any other gets no answer: Wi-Fi, a tunnel, a bridge.
- It fails closed (read): with the rule gone the server has no way out; near clients still enter.
- Runner-up: `NFTSet=prefix`. It wins once networkd fills the set again after a reload.
- Risk: a router that marks no prefix as on the link: IPv6 answers only link-local addresses, IPv4
  as before (`networkd-ndisc.c`, read; no test).

### The others

| Chosen | Why | Rejected; wins if | Risk; proof |
| --- | --- | --- | --- |
| `services.openssh`: `AllowUsers` the person; no password, no keyboard-interactive, no key in the home | nixpkgs allows all three | socket activation; if limits per source survived it | a value dropped; unit, VM |
| systemd's own SSH sockets masked | one on vsock, one local (`ssh-generator.c`) | `systemd.ssh_auto=no`; a credential still opens one | VM lists sockets |
| One Ed25519 identity, `/persist/keys/ssh_host_ed25519_key`, never generated | one to compare | `mldsa44-ed25519`; once every client has OpenSSH 10.6 | it goes missing and sshd stops (reproduced): each switch checks it first, and says how to make another |
| `sshKeys`: device to Ed25519 key, no comment or option (ADR 0099) | a lost PC goes out by name; the installer refuses lists | a list, as nixpkgs | a wrong key; unit |
| `PerSourceMaxStartups 4`; `/64` in the cloud | a machine with IPv4 and IPv6 is two sources: 8, under the 10 of `MaxStartups` | 5; it reaches 10 | three sources fill it; `/security-analizza` |
| `awake`: no suspend, no hibernation | one place for lid, key, program | logind's keys; `systemctl suspend` still works | VM presses each |
| `journal`: 1 GiB, files of 7 days kept 83 | 90 in all | in `persistence`; changes the workstation | VM moves the clock |

`ssh` refuses to run without `persistence` and `users`, and from increment 2 without `network`,
which then closes its port; the role turns all on.

## Conflicts

- Closed against reachable: closed wins; a PC on another network of the house stays out.
- Private against current: the identity is not post-quantum; a recorded login reveals nothing later.

## Pre-mortem

1. An update shut the owner out. No state in the way; the identity checked before the switch;
   the file of the password, whose loss shuts SSH too (reproduced), by increment 4 of the person.
2. H12 opened in silence: a forged message, a pushed route, a second card, a role with no network.
   Each has its test.
3. The VM test failed at random. Each wait is on a condition.

## Doors and blast radius

All two-way. No machine changes. The real key in the public repo is one-way; the
tests read the invented pair of nixpkgs.

## Surface

- TCP 22, sshd as root: S1; scans and floods. VM.
- The keys of the person: S1; a stolen PC. Unit.
- The identity, a private key in `/persist/keys`: S3; an impostor. VM.

Threat model: `/security-analizza`, before the home gate.

## Data and code

Data: `role.server.user`, and `sshKeys` of the person. The rest is fixed by the role.

## Tests

- Unit, here and in CI: each value and refusal, and the server role read whole.
- VM `ssh`, CI only, 2 machines, 7 minutes at most.
  - Ran here, green: near clients in, far ones and another card silent, before and after the two
    forged messages and a switch of the firewall; the way out; the lid and the sleep key, each
    alone. Red with the length of the default route ignored, and with `/128` for each source.
  - Not tried here: a flood from IPv4 and IPv6 at once.
- Increment 2 tries red before its merge: `UseRedirect`, each pushed route, the group. Its journal
  step passes also with files of a month and with 90 days: it is written again.

## Plan

Lines with tests, docs out.

1. **One way in, by key**: S1 to S3, S5, S4 by address; 940 lines.
   - `modules/ssh/`: `options`, `login`, `identity`, `limits`, `key` with its test, `tests`,
     `vm-test/`; its line in `modules/default.nix`, `tests/default.nix`,
     `flake-modules/vm-tests.nix`, `flake-modules/tests.nix`, `scripts/test/unit`.
   - `roles/`: `user`, network, persistence, users and ssh in `server.nix`; its type in
     `user.nix`, shared with `workstation.nix`; `sshKeys` in `people.nix`; the role read whole
     in `tests.nix`.
   - `sshKeys = { }` in `people/vader/person.nix`, `tests/person.nix`; the field in `installer/iso/tests.nix` and
     `installer/program/tests.nix`.
   - `modules/disks/tests.nix`: its four servers name `alice`, and one forces persistence off.
   - Docs: `modules/ssh.md`; `modules`, `roles`, `people`, `installer`, `overview`.
2. **Only the wire, awake, a bounded journal**: H12, S4 by `/64`, S11, S14; 550 lines.
   - `modules/network/`: `clients.nix`, `options.nix`, `tests.nix`; `limits.nix`; both roles.
   - `modules/awake/`, `modules/journal/`, with their tests; the VM test, longer.
   - Docs: `modules/awake.md`, `modules/journal.md`; `network`, `modules`, `roles`, `overview`.

For the plan: 5 turns the Wi-Fi off, gives `test:host` an identity, the installer the `user` of a
server (`userOf`), and the home tests a server if it has a home; 6 writes the identity before
`nixos-install`, whose switch checks it. No server host enters between 1 and 2.

## Rollout

- No machine takes either; the next ISO writes an empty `sshKeys` for a new person. Back: revert.
- On the first server: `systemctl status sshd`; `ip rule`, row 32767; `ip route show table 100`,
  the default route; `journalctl --disk-usage`.

## To decide

None is a one-way door. `manager-sessioni-claude`, which the user delegated, answered each as
recommended, on 2026-12-25:

1. Two pull requests, not one: yes; one more merge.
2. `role.server.user` and `sshKeys` now, with the base on in the server role: yes; four lines of
   `modules/disks/tests.nix`.
3. Keys Ed25519 only, no hardware key: yes; ADR 0099, which says what reopens it.
4. `/progetta`, "Phase 4", the line on a moved or renamed option: changed, word for word, by the
   one work on the skills:

   > A new, moved or renamed option names every reader of its path, found by a search of the code
   > and by every unit test run on the scratch copy, in the files of its increment.
5. `checklist.md`, "Tests", two lines from increment 1: added, word for word, by the same work:

   > A type or an assertion that refuses has a test of a right configuration evaluated to its end,
   > at the edge of what is allowed: with refusals alone, a rule made too strict passes.

   > A step that must go on in the background, as a flood, is checked still running when the step
   > that relies on it ends: a loop dead at its first failure proves nothing.

## Independent design

`Plan` agreed on the slices, the type of the keys, the limits, `clients`. It differed on:

- H12 by a mark and `fib` in nftables: taken, once the critics broke the draft.
- The check before the switch: taken.
- sshd tried again for ever: 3 decides.
- The journal's limits in `persistence`: rejected; they reach the workstation.
- The role empty until 5: S2 needs the role.

## Independent critique

Level: full. Count: 16 findings: 15 accepted, 1 in part; both blocking ones withdrawn after the
rebuttal. Cost: 273k tokens, 7 minutes, then one rebuttal each.

First half:

- Blocking, `installer/iso/tests.nix` goes red with `sshKeys` (reproduced): accepted; it joins
  increment 1, and every group was run. `bar:` To decide 4.
- Important, the server role never enabled `network`, so H12 had no rule: accepted; `ssh` refuses
  to run without it, the role enables it, a unit test reads the role whole. `held:`
  `.claude/skills/progetta/SKILL.md`, a test for each value.
- Important, a network on another card counted as wired: accepted; a group for the wired cards, a
  step of the VM test. `work:` the rules looked at the route, never at its card.
- Important, a far client still got a ping: accepted; the question is asked on input, before any
  port. `held:` H12, "no answer".
- Important, a lost identity had no way back: accepted; the message says how to make another; its
  copy, to 6 and 9. `work:` no step of the plan made a copy.
- Minor, accepted: `emptyValue` for `sshKeys`; a server in the home tests, to 5; the words.

Second half:

- Blocking, a far IPv6 client opens H12 with "Packet Too Big": accepted; the default route in a
  table of its own. Withdrawn on the source of Linux, then reproduced: with the length ignored the
  far client gets in, with the table it does not. `work:` a fact of Linux.
- Important, an ICMPv6 redirect writes a `/128` route: accepted; `UseRedirect=false`, the same
  step. `work:` a default of networkd.
- Important, a published port of a container is not hidden, and `trustedInterfaces` or
  `extraInputRules` open unseen ports: accepted in part. The question comes before the firewall,
  so neither opens anything; the container is an open point. `work:` no server runs one.
- Important, `network` off in the role: the second finding of the first half.
- Important, S4 tried no wrong key: accepted; a step that goes on while the owner enters.
  `held:` S4, "wrong attempts".
- Important, one machine with IPv4 and IPv6 reaches `MaxStartups`: accepted; 4 for each source,
  and the flood of the cloud comes from both. `work:` 2 × 5 is 10.
- Important, the sleep key was not proven apart from the lid: accepted; one check for each.
  `held:` as the role.
- Important, two refusals of `wired` had no test: accepted; no refusal is left. `held:` as the
  role.

## Sources

- nixpkgs `23bf3288`: `sshd.nix`, `nftables.nix`, `firewall-nftables.nix`, `networkd.nix`,
  `pre-switch-check.nix`.
- systemd 262.2: networkd, journald, logind, `ssh-generator.c`, `sleep-config.c`, manuals.
- Linux 6.18: `net/ipv6/route.c`, `fib6_rules.c`, `nft_fib_ipv4.c`, `nft_fib_ipv6.c`,
  `nf_conntrack_proto_icmpv6.c`.
- OpenSSH 10.6p2: `sshd_config(5)`, `srclimit.c`, release notes 10.4 and 10.6.
- `claude_docs/reports/studies/2026-12-24-the-best-server-and-cloud-roles.md`.
- Not verified: a real router, card, lid or sleep key; minutes of CI.
