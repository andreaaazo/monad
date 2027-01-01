<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The coverage of `modules/`, 2027-01-01

- Report: `claude_docs/reports/studies/2027-01-01-modules.md`, whose numbers stand in brackets here. What it leaves out is left out here too.
- Commit read: `312be0a7`. Made by one reader, from the code, its tests and the evaluation of the three hosts; no machine was started.

## Slices

S home server, C cloud, W workstation. "Base" is `roles/base.nix`. "RO" is read-only. Every slice with an `enable` gets it from `roles/`. U unit, P program, V machine, B benchmark; "host" is `test:host`. "Open" is the promise with no test. Files are in the folder of the slice.

| Slice, on | Options: who sets them | Asserts | Uses | Outlives a reboot | Runs | Tests; open | Breaks |
| --- | --- | --- | --- | --- | --- | --- | --- |
| boot SCW | `server.choice`, `partitions`: base; `menu`, `wayBack`: role; `minutes`: tests only; `keys`, `startNotes`, `versions`: RO | persistence; start partition mounted, first; no initrd secret | persistence; `monad-disks` by path | sbctl keys, `/var/lib/monad-boot`, roots of Nix, ESPs | SC guard, `restarts`, one `align` a disk; W Plymouth | U P V B | 1 `disks.go:82`; 9 `menu.nix:128`; 10 `image-modules.nix`; 19 `options.nix:53` |
| disks SCW | `server`, `virtual`, `main`, `bulk`, `hibernation`, `battery`: role; `startNotes`: base; six RO | persistence; RAM known; no swap file on a mirror; one layout | persistence, nix; boot by path, unit, words | the layout, data keys, `/var/lib/{btrfs,monad-disks}` | S monthly scrub, check, stick, with `return`, `read`, `replace`, `unlock`; C repart; W `lock-data-folders` | U P V B; most of `holds` (E1) | 1 `greeting.nix:7`; 3 `options.nix:229`; 6 `server.nix:97`; 10 `system.nix:31`; 11 `layout.nix:195`; 18 `shared.nix:37`; 19 `options.nix:288` |
| network SCW | `clients`: role; `wifi`: W | none | persistence | chrony, W iwd, C the provider's address | networkd, resolved, chronyd, nftables; W iwd | U V B; the cable hides the name (E1) | 3 `options.nix:20`; 11 `wifi.nix:14`; 16 `addresses.nix:26` |
| ssh SC | `keys`: base; `hostKey`: RO | persistence, network, users, a key | the same three | the host key | sshd | U P V; who enters (S14) | 3 `options.nix:11` |
| users SCW | `name`: `host.nix` | persistence | persistence | the password's hash | userborn | U P; V in `ssh`; uid 1000 | 3 `options.nix:11`, silent on `su`, `mount`, `passwd`; 4 `account.nix:31`; 11 `password.nix:22` |
| persistence SCW | `directories`, `users`: slices, W; `files`: nobody; `root`: RO | resolvconf off, a time zone, fixed accounts, a mounted root | none | `/var/lib/{nixos,systemd}`, `/var/log`, machine id | none | U V; "nothing of a crash" (E4) | 10 `options.nix:33`; 16 `state.nix:38`, `crashes.nix:11` |
| nix SCW | `folder`, `leftovers`, `sources`, `tools`: base; `part`, `nixpkgs`: composition; `repository`: RO | GRUB | boot, disks, persistence, users | `/persist/monad`, `flushed` | weekly `nh-clean`; SC `nix-leftovers` | U, host; "nothing is deleted" (S1), the retention (E1) | 3 `options.nix:13`; 4 `cleanup.nix:22`; 9 `options.nix:24`; 11 `leftovers.nix:49` |
| secrets SCW | `recipient`: `host.nix`; `values`: nobody; `keyFile`: RO | persistence, sops by systemd, each value | persistence | the age key | nothing today | U P V; none | 9 `plan.nix:32`; 10 `options.nix:24` |
| folder W, carried SC | `carry`: base; `others`, `signers`, `copy`: composition; `key`, `state`: RO | W nix, persistence, users, firewall; SC sshd, persistence | nix, ssh, users, persistence; `scripts/copy` by its words | its state, three keys; SC `sealed/` | W a timer each minute, the agent's socket, two paths, six services; SC none, but a whole login at each visit (S6) | U P V; the cost on a battery | 1 `stick.nix:51`; 6 `key.nix:19`; 7 1320 lines in Go; 9 `key.nix:62`; 10 (F4, F5); 18 `look.nix:164`, (F5) |
| health SC | switch | chrony runs | none | none | at each login | U P V; "nine hours" | 1 `login.nix:28`; 9, 18 `login.nix:33` |
| journal SC | switch | persistence | persistence | the journal | journald | U; V in `ssh`; 1 GiB only as a word | 4 `ssh/vm-test/steps.py:538`; 10 `limits.nix:22` |
| memory SCW | `compressed`: base | none | none | none | zram | U B; none | 19 `options.nix:8` |
| firmware S, W | two switches | none | none | none | none | U P; "without ARM" (E11) | 8 `server.nix:13`; 10 `unused.nix:14`; 13 `server.nix:22` |
| power S, W | `server.enable`: S; `battery`: W | not both | none | none | W TLP | U V; the gain on mains | 3 `options.nix:12`; 9 `options.nix:8`; 18 `profiles.nix:22` |
| awake SC | switch | none | none | none | none | U; V in `ssh`; "a program" | 4 `ssh/vm-test/steps.py:470`; 11 (E11) |
| headless SC | switch | none | none | none | none | U, roles; "drivers still load" | none found |
| audio W | `mode` | none | users, persistence | volumes | rtkit, PipeWire | U B host; the limits of B (E11) | 4 `benchmark/measures.py:211` |
| bluetooth W | `mode` | none | persistence | pairings | BlueZ | U; pairings (E1) | 4 `adapter.nix:11`; 19 `options.nix:8` |
| desktop W | `compositor` | the portal, by throw | none | none | polkit | U, host; a desktop with no home (E11) | 11 `hyprland.nix:10`; 19 `options.nix:9` |
| graphics W | `battery` | a card in the report | none | none | `nvidia-powerd`, with a battery | U, host; `acpid` off (E1) | 4 `nvidia.nix:31`; 9 `options.nix:8` |
| home W | `git`, `keyboards`: the person | users, keyboard, names | users, desktop, keyboard, persistence | home-manager's state | home-manager | U V; no manuals (E1) | 4 `extras.nix:14`; 6 `desktop.nix:55`; 11 `desktop.nix:71` |
| keyboard W | `layout` | none | none | none | none | U; the layout itself (E1) | 4 `layout.nix:11` |

## Principles

| # | Checks see | They cannot see | By hand, on 22 |
| --- | --- | --- | --- |
| 1 | `tests/slices.nix`: an off slice sets nothing | literals, commands, words; imports until ADR 0245 is built | all literals listed: boot, disks, folder, health |
| 2 | nothing | a layer crossed | no slice reads a role |
| 3 | `docs:check`, type tests | a loose type, a false text | all options read: S14, E11 |
| 4 | `test_slice.py`: no test forgotten | a promise with no test | column "open" |
| 5 | deadnix, Ruff, golangci-lint, `lock:check` | TODO in Nix and Bash | none found |
| 6 | the Nix parser | PATH, short options, overrides | E11; of nine overrides, two have no reason in the docs: `folder/server.nix:99`, `enter.nix:43` |
| 7 | nothing: Go's linters ask for comments | every comment | Nix, Bash, Python clean; Go 1746 lines |
| 8 | nothing | a workaround | firmware's import |
| 9 | `docs:check`, dupl, goconst | copies in Nix | the login thrice, `battery` thrice, keys |
| 10 | deadnix, unused | an option nobody sets | three, and two subvolumes |
| 11 | types, assertions, warnings as errors, ShellCheck | Bash outside it; a false message | S15, E11 |
| 12 | the closed contract, `invented.nix` | data in code | clocks are data, the addresses of Quad9 are code; no text patched |
| 13 | formatters | two ways for one thing | S15, E11; "on a server" said four ways |
| 14 | `lock:check`, `test_unit.py` | the cost of a wiring | settled by ADR 0245 |
| 15 | `flake:check` on warnings, staticcheck | a better option | not done again |
| 16 | tests of wrappers, ports, accounts; gosec, zizmor | what logs keep; a unit's sandbox | S13; `nix-leftovers` and `unlock-*` run unconfined |
| 17 | kept paths, server alone | a format changed | all kept state is in the table: S13, S17 |
| 18 | seven benchmarks with limits | a setting with no measure | power, swappiness, the ESP, each look |
| 19 | nothing | a useless option | `minutes`, `alone`, `battery`, `compressed`, `compositor`, `mode` |

## Characteristics

| Name | Checks see | They cannot see | By hand |
| --- | --- | --- | --- |
| Fast | benchmarks | a wait nobody measured | the login (S5) |
| Extreme | benchmark limits | what was never tried | swappiness (not measured) |
| Minimal | `test:host`: size within 5% | growth under 5% | E2 |
| Up-to-date | Renovate, `lock:check` | a stale README | (For the user) |
| New | deprecation warnings | newer ways upstream | not looked at |
| Essential | deadnix | an unused option | three |
| Indispensable | nothing | what nobody needs | `secrets.values`, `files`, `@cache` |
| Private | radio benchmark, DNS test | what logs keep | S13; the real MAC (E3) |
| Protected | `test:host`: sudo, `/etc`, firewall | a privilege with no need | S12 |
| Secure | tests of ports and wrappers | a false text | S14 |
| Cutting-edge | nothing | a newer branch | NVIDIA's (For the user) |
| Agnostic | `parts-test.nix`, `roles/tests.nix` | files off its list | `folder/server.nix` (R1 of the base) |
| Modular | `slices.nix` | literals | boot, disks |
| Bloat-free | `test:host`: size, five names | small leftovers | ARM firmware, modules of GRUB |
| Declarative | the closed contract | state made by hand | keys, password |
| Reproducible | locks, sandbox | – | nothing found |
| Deterministic | `docs:check` | names by place | (E11) |
| Immutable | `test:host`: `/etc` | – | nothing found |
| Resilient | V: cuts, dead disks | an answer added later | (W2), (S1) |
| Reversible | V: the way back | formats kept | S17 |
| Optimized | benchmarks | a gain given to some | (W3) |
| Lightweight | `bench:server`, at home | cloud, workstation | E2 |
| Transparent | `docs:check` | silence in a text | S14; `nix.enable` (E11) |
| Verifiable | every level in CI | a list not held | E2 |
| Rigorous | linters at their strictest | Bash in Nix | S15 |
| Rational | nothing | a choice with no reason | the overrides above |
| Orthogonal | nothing | one thing in many slices | the login rules |
